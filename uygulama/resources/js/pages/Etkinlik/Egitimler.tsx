import { Form, Link } from '@inertiajs/react';
import { EventErrors, management, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { TarihSaatAlani } from '../../components/TarihSaatAlani';

type InstructorItem = {
    id: number;
    user_id: number;
    public_name: string;
    role: 'instructor' | 'assistant_instructor';
};

type EligibleInstructor = {
    user_id: number;
    public_name: string;
    role: 'instructor' | 'assistant_instructor';
};

type TrainingItem = {
    id: number;
    event_id: number;
    title: string;
    description: string;
    location: string;
    starts_at: string;
    ends_at: string;
    planned_minutes: number;
    status: 'scheduled' | 'completed' | 'cancelled';
    schedule_version: number;
    instructors: InstructorItem[] | null;
};

type TrainingManagementOverview = {
    event: ManagedEvent;
    time_zone: string;
    trainings: TrainingItem[] | null;
    eligible_instructors: EligibleInstructor[] | null;
};

const trainingStatusLabel: Record<TrainingItem['status'], string> = {
    scheduled: 'Planlandı',
    completed: 'Tamamlandı',
    cancelled: 'İptal edildi',
};

const instructorRoleLabel: Record<'instructor' | 'assistant_instructor', string> = {
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', {
            dateStyle: 'medium',
            timeStyle: 'short',
            timeZone,
        }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Egitimler({ overview }: { overview: TrainingManagementOverview }) {
    const { event, time_zone: timeZone } = overview;
    const base = `${management}/${event.id}`;
    const trainingsURL = `${base}/egitimler`;
    const readOnly = event.status === 'archived';
    const trainings = overview.trainings ?? [];
    const eligible = overview.eligible_instructors ?? [];

    return (
        <Shell title={`${event.name} — Eğitim kampı yönetimi`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${event.slug}/kamp`}>Kamp takvimi</Link>
            </div>
            <EventErrors />

            <div className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                <p>
                    Eğitim kampı aralığı:{' '}
                    <strong>{formatDate(event.training_starts_at, timeZone)}</strong>
                    {' — '}
                    <strong>{formatDate(event.training_ends_at, timeZone)}</strong>
                    {' · '}Saat dilimi: <strong>{timeZone}</strong>
                </p>
                <p className="text-ikincil">
                    Zaman veya konum değişikliği ile eğitim iptalleri onaylı katılımcılara ve atanmış eğitmenlere e-posta bildirimi kuyruğuna eklenir.
                </p>
            </div>

            {!readOnly && (
                <section className="space-y-4 border-t border-cizgi pt-5">
                    <h2 className="text-lg font-semibold">Yeni eğitim ekle</h2>
                    <Form action={trainingsURL} method="post" className="max-w-3xl space-y-3" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Başlık</span>
                                    <input className={inputClass} name="title" maxLength={200} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Açıklama</span>
                                    <textarea className={inputClass} name="description" maxLength={10000} rows={3} />
                                </label>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <label className="block space-y-1">
                                        <span>Konum</span>
                                        <input className={inputClass} name="location" maxLength={250} placeholder="Salon A / Çevrimiçi" />
                                    </label>
                                    <label className="block space-y-1">
                                        <span>Planlanan süre (dakika)</span>
                                        <input className={inputClass} name="planned_minutes" type="number" min={1} max={10080} defaultValue={90} required />
                                    </label>
                                </div>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <TarihSaatAlani
                                        name="starts_at"
                                        label="Başlangıç"
                                        timeZone={timeZone}
                                        defaultValue={event.training_starts_at}
                                        required
                                    />
                                    <TarihSaatAlani
                                        name="ends_at"
                                        label="Bitiş"
                                        timeZone={timeZone}
                                        defaultValue={event.training_ends_at}
                                        required
                                    />
                                </div>
                                <Submit processing={processing}>Eğitim oluştur</Submit>
                            </>
                        )}
                    </Form>
                </section>
            )}

            <section className="space-y-6 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Planlanan eğitimler ({trainings.length})</h2>
                {trainings.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz eğitim tanımlanmamış.</p>
                ) : (
                    <div className="space-y-6">
                        {trainings.map((tr) => {
                            const instructors = tr.instructors ?? [];
                            return (
                                <article key={tr.id} className="space-y-4 rounded-lg border border-cizgi bg-kart p-4">
                                    <div className="flex flex-wrap items-center justify-between gap-3">
                                        <div>
                                            <h3 className="text-base font-semibold">
                                                {tr.title} · <span className="text-sm font-normal text-ikincil">{trainingStatusLabel[tr.status]}</span>
                                            </h3>
                                            <p className="text-sm text-ikincil">
                                                {formatDate(tr.starts_at, timeZone)} — {formatDate(tr.ends_at, timeZone)}
                                                {' · '}{tr.planned_minutes} dk
                                                {tr.location && ` · ${tr.location}`}
                                            </p>
                                        </div>
                                        <div className="flex flex-wrap items-center gap-3 text-sm">
                                            <Link className="underline" href={`/etkinlikler/${event.slug}/kamp/${tr.id}`}>
                                                Kamp detayına git
                                            </Link>
                                            {!readOnly && tr.status !== 'cancelled' && (
                                                <Form action={`${trainingsURL}/${tr.id}/iptal`} method="post">
                                                    {({ processing }) => <OnayDugmesi disabled={processing} baslik={`“${tr.title}” iptal edilsin mi?`} aciklama="Katılımcılara ve eğitmenlere iptal e-postası gider. İptal edilen eğitim yeniden açılamaz." onayMetni="Eğitimi iptal et">İptal et</OnayDugmesi>}
                                                </Form>
                                            )}
                                        </div>
                                    </div>

                                    {!readOnly && (
                                        <Form action={`${trainingsURL}/${tr.id}`} method="put" className="space-y-3 border-t border-cizgi pt-3">
                                            {({ processing }) => (
                                                <>
                                                    <div className="grid gap-3 sm:grid-cols-2">
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Başlık</span>
                                                            <input className={inputClass} name="title" defaultValue={tr.title} maxLength={200} required />
                                                        </label>
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Konum</span>
                                                            <input className={inputClass} name="location" defaultValue={tr.location} maxLength={250} />
                                                        </label>
                                                    </div>
                                                    <label className="block space-y-1 text-sm">
                                                        <span>Açıklama</span>
                                                        <textarea className={inputClass} name="description" defaultValue={tr.description} rows={2} maxLength={10000} />
                                                    </label>
                                                    <div className="grid gap-3 sm:grid-cols-2">
                                                        <TarihSaatAlani
                                                            name="starts_at"
                                                            label="Başlangıç"
                                                            timeZone={timeZone}
                                                            defaultValue={tr.starts_at}
                                                            required
                                                        />
                                                        <TarihSaatAlani
                                                            name="ends_at"
                                                            label="Bitiş"
                                                            timeZone={timeZone}
                                                            defaultValue={tr.ends_at}
                                                            required
                                                        />
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Süre (dk)</span>
                                                            <input className={inputClass} name="planned_minutes" type="number" min={1} max={10080} defaultValue={tr.planned_minutes} required />
                                                        </label>
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Durum</span>
                                                            <select className={inputClass} name="status" defaultValue={tr.status}>
                                                                <option value="scheduled">Planlandı</option>
                                                                <option value="completed">Tamamlandı</option>
                                                                <option value="cancelled">İptal edildi</option>
                                                            </select>
                                                        </label>
                                                    </div>
                                                    <Submit processing={processing}>Değişiklikleri kaydet</Submit>
                                                </>
                                            )}
                                        </Form>
                                    )}

                                    <div className="space-y-2 border-t border-cizgi pt-3">
                                        <h4 className="text-sm font-semibold">Atanmış eğitmenler</h4>
                                        {instructors.length === 0 ? (
                                            <p className="text-sm text-ikincil">Henüz eğitmen atanmamış.</p>
                                        ) : (
                                            <ul className="divide-y divide-cizgi text-sm">
                                                {instructors.map((inst) => (
                                                    <li key={inst.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                                        <span>{inst.public_name} · {instructorRoleLabel[inst.role]}</span>
                                                        {!readOnly && (
                                                            <Form action={`${trainingsURL}/${tr.id}/egitmenler/${inst.id}`} method="delete">
                                                                {({ processing }) => <Submit processing={processing}>Çıkar</Submit>}
                                                            </Form>
                                                        )}
                                                    </li>
                                                ))}
                                            </ul>
                                        )}
                                        {!readOnly && eligible.length > 0 && (
                                            <Form action={`${trainingsURL}/${tr.id}/egitmenler`} method="post" className="flex flex-wrap items-end gap-3 pt-2" resetOnSuccess>
                                                {({ processing }) => (
                                                    <>
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Kullanıcı</span>
                                                            <select className={inputClass} name="user_id" defaultValue="" required>
                                                                <option value="" disabled>Eğitmen seçin</option>
                                                                {eligible.map((opt) => (
                                                                    <option key={`${opt.user_id}-${opt.role}`} value={opt.user_id}>
                                                                        {opt.public_name} ({instructorRoleLabel[opt.role]})
                                                                    </option>
                                                                ))}
                                                            </select>
                                                        </label>
                                                        <label className="block space-y-1 text-sm">
                                                            <span>Görev rolü</span>
                                                            <select className={inputClass} name="role" defaultValue="instructor" required>
                                                                <option value="instructor">Eğitmen</option>
                                                                <option value="assistant_instructor">Yardımcı eğitmen</option>
                                                            </select>
                                                        </label>
                                                        <Submit processing={processing}>Ata</Submit>
                                                    </>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                </article>
                            );
                        })}
                    </div>
                )}
            </section>
        </Shell>
    );
}
