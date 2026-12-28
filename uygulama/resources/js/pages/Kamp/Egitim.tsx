import { Form, Link, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import { dugmeSiniflari } from '../../components/Arayuz';
import { EventErrors, management, Submit, type EventSummary } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { TarihSaatAlani } from '../../components/TarihSaatAlani';
import { YuklemeDurumu } from '../../components/YuklemeDurumu';
import { dateToRfc3339 } from '../../components/zaman';

type InstructorItem = {
    id: number;
    user_id: number;
    public_name: string;
    role: 'instructor' | 'assistant_instructor';
};

type TrainingItem = {
    id: number;
    title: string;
    description: string;
    location: string;
    starts_at: string;
    ends_at: string;
    planned_minutes: number;
    status: 'scheduled' | 'completed' | 'cancelled';
    instructors: InstructorItem[] | null;
};

type MaterialItem = {
    id: number;
    title: string;
    kind: 'note' | 'slides' | 'pdf' | 'source' | 'video' | 'link';
    visibility: 'participants' | 'staff';
    has_file: boolean;
    original_filename: string;
    external_url: string;
    can_download: boolean;
    created_at: string;
};

type AnswerItem = {
    id: number;
    author_name: string;
    body: string;
    created_at: string;
};

type QuestionItem = {
    id: number;
    author_name: string;
    body: string;
    created_at: string;
    can_delete: boolean;
    answers: AnswerItem[] | null;
};

type FeedbackItem = {
    id: number;
    rating: number;
    comment: string;
    author_name?: string;
    created_at: string;
};

type FeedbackSummary = {
    count: number;
    average_rating: number;
    items: FeedbackItem[] | null;
};

type AttendanceSessionItem = {
    id: number;
    training_id: number;
    opens_at: string;
    closes_at: string;
    late_after: string | null;
    status: 'scheduled' | 'closed' | 'cancelled';
    recorded_count: number;
};

type TrainingDetail = {
    event: EventSummary;
    time_zone: string;
    training: TrainingItem;
    is_organizer: boolean;
    is_assigned: boolean;
    is_participant: boolean;
    can_manage_materials: boolean;
    can_ask_questions: boolean;
    can_answer_questions: boolean;
    can_submit_feedback: boolean;
    can_manage_attendance: boolean;
    materials: MaterialItem[] | null;
    questions: QuestionItem[] | null;
    my_feedback: FeedbackItem | null;
    feedback_summary: FeedbackSummary | null;
    attendance_sessions: AttendanceSessionItem[] | null;
};

const kindLabels: Record<MaterialItem['kind'], string> = {
    note: 'Not (.txt / .md)',
    slides: 'Sunum (.pptx / .odp)',
    pdf: 'PDF (.pdf)',
    source: 'Kaynak kod (.zip)',
    video: 'Video bağlantısı',
    link: 'Web bağlantısı',
};

const visibilityLabels: Record<MaterialItem['visibility'], string> = {
    participants: 'Katılımcılar ve ekip',
    staff: 'Yalnız ekip',
};

const statusLabels: Record<TrainingItem['status'], string> = {
    scheduled: 'Planlandı',
    completed: 'Tamamlandı',
    cancelled: 'İptal edildi',
};

const roleLabels: Record<'instructor' | 'assistant_instructor', string> = {
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
};

const sessionStatusLabels: Record<AttendanceSessionItem['status'], string> = {
    scheduled: 'Açık',
    closed: 'Kapatıldı',
    cancelled: 'İptal edildi',
};

function formatDateTime(iso: string, timeZone: string): string {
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

function isSafeExternalURL(raw: string): boolean {
    return /^https?:\/\//i.test(raw);
}

export default function Egitim({ detail }: { detail: TrainingDetail }) {
    const { event, training, time_zone: timeZone } = detail;
    const campBase = `/etkinlikler/${event.slug}/kamp`;
    const trainingBase = `${campBase}/${training.id}`;
    const instructors = training.instructors ?? [];
    const materials = detail.materials ?? [];
    const questions = detail.questions ?? [];
    const attendanceSessions = detail.attendance_sessions ?? [];

    const [opensAt, setOpensAt] = useState(training.starts_at);
    const [closesAt, setClosesAt] = useState(training.ends_at);
    const [lateAfter, setLateAfter] = useState('');

    function hizliYoklamaDoldur() {
        const now = Date.now();
        setOpensAt(dateToRfc3339(new Date(now), timeZone));
        setClosesAt(dateToRfc3339(new Date(now + 15 * 60000), timeZone));
        setLateAfter(dateToRfc3339(new Date(now + 5 * 60000), timeZone));
    }

    const materialForm = useForm<{
        title: string;
        kind: MaterialItem['kind'];
        visibility: MaterialItem['visibility'];
        external_url: string;
        file: File | null;
    }>({
        title: '',
        kind: 'pdf',
        visibility: 'participants',
        external_url: '',
        file: null,
    });

    const isURLKind = materialForm.data.kind === 'video' || materialForm.data.kind === 'link';

    function submitMaterial(e: FormEvent) {
        e.preventDefault();
        materialForm.post(`${trainingBase}/materyaller`, {
            forceFormData: true,
            onSuccess: () => materialForm.reset(),
        });
    }

    return (
        <Shell title={training.title}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={campBase}>Kamp takvimine dön</Link>
                {detail.is_organizer && (
                    <Link className="underline" href={`${management}/${event.id}/egitimler`}>
                        Eğitimleri yönet
                    </Link>
                )}
            </div>
            <EventErrors />

            <section className="rounded-lg border border-cizgi bg-kart p-4 space-y-2 text-sm">
                <p>
                    <strong>{formatDateTime(training.starts_at, timeZone)}</strong>
                    {' — '}
                    <strong>{formatDateTime(training.ends_at, timeZone)}</strong>
                    {' · '}{training.planned_minutes} dk · {statusLabels[training.status]}
                </p>
                {training.location && <p>Konum: {training.location}</p>}
                {instructors.length > 0 && (
                    <p>
                        Eğitmenler:{' '}
                        {instructors.map((i) => `${i.public_name} (${roleLabels[i.role]})`).join(', ')}
                    </p>
                )}
                {training.description && <p className="whitespace-pre-wrap pt-1">{training.description}</p>}
            </section>

            {detail.can_manage_attendance && (
                <section className="space-y-4 border-t border-cizgi pt-5">
                    <h2 className="text-lg font-semibold">Yoklama oturumları</h2>
                    {attendanceSessions.length === 0 ? (
                        <p className="text-sm text-ikincil">Bu eğitim için henüz yoklama oturumu açılmadı.</p>
                    ) : (
                        <ul className="divide-y divide-cizgi text-sm">
                            {attendanceSessions.map((s) => (
                                <li key={s.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                    <div>
                                        <p className="font-medium">
                                            Oturum #{s.id} · {sessionStatusLabels[s.status]}
                                        </p>
                                        <p className="text-xs text-ikincil">
                                            {formatDateTime(s.opens_at, timeZone)} — {formatDateTime(s.closes_at, timeZone)}
                                            {' · '}{s.recorded_count} kayıt
                                        </p>
                                    </div>
                                    <Link className="underline" href={`${trainingBase}/yoklama/${s.id}`}>
                                        Yoklama ekranını aç
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                    {event.status !== 'archived' && training.status !== 'cancelled' && (
                        <Form action={`${trainingBase}/yoklama`} method="post" className="max-w-3xl space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                            {({ processing }) => (
                                <>
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <h3 className="text-sm font-semibold">Yeni yoklama oturumu aç</h3>
                                        <button
                                            type="button"
                                            className={dugmeSiniflari('ikincil', 'sm')}
                                            onClick={hizliYoklamaDoldur}
                                        >
                                            Şimdi başlat · 15 dk · 5 dk sonra geç
                                        </button>
                                    </div>
                                    <div className="grid gap-3 sm:grid-cols-3">
                                        <TarihSaatAlani
                                            name="opens_at"
                                            label="Açılış"
                                            timeZone={timeZone}
                                            value={opensAt}
                                            onChange={(rfc) => setOpensAt(rfc)}
                                            required
                                        />
                                        <TarihSaatAlani
                                            name="closes_at"
                                            label="Kapanış"
                                            timeZone={timeZone}
                                            value={closesAt}
                                            onChange={(rfc) => setClosesAt(rfc)}
                                            required
                                        />
                                        <TarihSaatAlani
                                            name="late_after"
                                            label="Geç kalma (isteğe bağlı)"
                                            timeZone={timeZone}
                                            value={lateAfter}
                                            onChange={(rfc) => setLateAfter(rfc)}
                                        />
                                    </div>
                                    <Submit processing={processing}>Yoklama oturumu aç</Submit>
                                </>
                            )}
                        </Form>
                    )}
                </section>
            )}

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Materyaller</h2>
                {materials.length === 0 ? (
                    <p className="text-sm text-ikincil">Bu eğitim için erişilebilir materyal bulunmuyor.</p>
                ) : (
                    <ul className="divide-y divide-cizgi text-sm">
                        {materials.map((m) => (
                            <li key={m.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                <div className="space-y-0.5">
                                    <p className="font-medium">
                                        {m.title} · <span className="font-normal text-ikincil">{kindLabels[m.kind]}</span>
                                    </p>
                                    {detail.can_manage_materials && (
                                        <p className="text-xs text-ikincil">{visibilityLabels[m.visibility]}</p>
                                    )}
                                </div>
                                <div className="flex flex-wrap items-center gap-3">
                                    {m.has_file && m.can_download && (
                                        <a
                                            className="underline"
                                            href={`${trainingBase}/materyaller/${m.id}/indir`}
                                        >
                                            İndir{m.original_filename ? ` (${m.original_filename})` : ''}
                                        </a>
                                    )}
                                    {!m.has_file && isSafeExternalURL(m.external_url) && (
                                        <a
                                            className="underline"
                                            href={m.external_url}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                        >
                                            Bağlantıyı aç
                                        </a>
                                    )}
                                    {detail.can_manage_materials && (
                                        <Form action={`${trainingBase}/materyaller/${m.id}`} method="delete">
                                            {({ processing }) => <OnayDugmesi disabled={processing} baslik="Materyal silinsin mi?" aciklama="Katılımcılar bu materyale artık ulaşamaz." onayMetni="Sil">Sil</OnayDugmesi>}
                                        </Form>
                                    )}
                                </div>
                            </li>
                        ))}
                    </ul>
                )}

                {detail.can_manage_materials && (
                    <form onSubmit={submitMaterial} className="max-w-2xl space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                        <h3 className="text-sm font-semibold">Materyal ekle</h3>
                        <label className="block space-y-1 text-sm">
                            <span>Başlık</span>
                            <input
                                className={inputClass}
                                value={materialForm.data.title}
                                onChange={(e) => materialForm.setData('title', e.target.value)}
                                maxLength={200}
                                required
                            />
                        </label>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <label className="block space-y-1 text-sm">
                                <span>Tür</span>
                                <select
                                    className={inputClass}
                                    value={materialForm.data.kind}
                                    onChange={(e) => materialForm.setData('kind', e.target.value as MaterialItem['kind'])}
                                >
                                    {Object.entries(kindLabels).map(([k, label]) => (
                                        <option key={k} value={k}>{label}</option>
                                    ))}
                                </select>
                            </label>
                            <label className="block space-y-1 text-sm">
                                <span>Görünürlük</span>
                                <select
                                    className={inputClass}
                                    value={materialForm.data.visibility}
                                    onChange={(e) => materialForm.setData('visibility', e.target.value as MaterialItem['visibility'])}
                                >
                                    <option value="participants">Katılımcılar ve ekip</option>
                                    <option value="staff">Yalnız ekip</option>
                                </select>
                            </label>
                        </div>
                        {isURLKind ? (
                            <label className="block space-y-1 text-sm">
                                <span>Bağlantı (http veya https)</span>
                                <input
                                    className={inputClass}
                                    type="url"
                                    placeholder="https://..."
                                    value={materialForm.data.external_url}
                                    onChange={(e) => materialForm.setData('external_url', e.target.value)}
                                    required
                                />
                            </label>
                        ) : (
                            <label className="block space-y-1 text-sm">
                                <span>Dosya (en fazla 15 MB; video için bağlantı ekleyin)</span>
                                <input
                                    className={inputClass}
                                    type="file"
                                    onChange={(e) => materialForm.setData('file', e.target.files?.[0] ?? null)}
                                    required
                                />
                            </label>
                        )}
                        <YuklemeDurumu progress={materialForm.progress} />
                        <button type="submit" className={buttonClass} disabled={materialForm.processing}>
                            Materyal yükle
                        </button>
                    </form>
                )}
            </section>

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Soru ve cevaplar</h2>
                {detail.can_ask_questions && (
                    <Form action={`${trainingBase}/sorular`} method="post" className="max-w-2xl space-y-2" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1 text-sm">
                                    <span>Soru sor</span>
                                    <textarea className={inputClass} name="body" rows={3} maxLength={4000} required />
                                </label>
                                <Submit processing={processing}>Soru gönder</Submit>
                            </>
                        )}
                    </Form>
                )}

                {questions.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz soru sorulmamış.</p>
                ) : (
                    <ul className="space-y-4">
                        {questions.map((q) => {
                            const answers = q.answers ?? [];
                            return (
                                <li key={q.id} className="space-y-3 rounded-lg border border-cizgi bg-kart p-4 text-sm">
                                    <div className="flex flex-wrap items-start justify-between gap-2">
                                        <div>
                                            <p className="font-medium">
                                                {q.author_name} · <span className="font-normal text-ikincil">{formatDateTime(q.created_at, timeZone)}</span>
                                            </p>
                                            <p className="mt-1 whitespace-pre-wrap">{q.body}</p>
                                        </div>
                                        {q.can_delete && (
                                            <Form action={`${trainingBase}/sorular/${q.id}`} method="delete">
                                                {({ processing }) => <OnayDugmesi disabled={processing} baslik="Soru silinsin mi?" aciklama="Silinen soru geri getirilemez." onayMetni="Sil">Soruyu sil</OnayDugmesi>}
                                            </Form>
                                        )}
                                    </div>

                                    {answers.length > 0 && (
                                        <ul className="space-y-2 border-l-2 border-cizgi pl-4">
                                            {answers.map((a) => (
                                                <li key={a.id}>
                                                    <p className="font-medium">
                                                        {a.author_name} · <span className="font-normal text-ikincil">{formatDateTime(a.created_at, timeZone)}</span>
                                                    </p>
                                                    <p className="whitespace-pre-wrap">{a.body}</p>
                                                </li>
                                            ))}
                                        </ul>
                                    )}

                                    {detail.can_answer_questions && (
                                        <Form action={`${trainingBase}/sorular/${q.id}/cevaplar`} method="post" className="space-y-2 pt-2" resetOnSuccess>
                                            {({ processing }) => (
                                                <>
                                                    <label className="block space-y-1">
                                                        <span>Cevap yaz</span>
                                                        <textarea className={inputClass} name="body" rows={2} maxLength={4000} required />
                                                    </label>
                                                    <Submit processing={processing}>Cevapla</Submit>
                                                </>
                                            )}
                                        </Form>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                )}
            </section>

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Eğitim değerlendirmesi</h2>
                {detail.is_participant && detail.my_feedback && (
                    <div className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                        <p>Değerlendirmeniz: <strong>{detail.my_feedback.rating} / 5</strong></p>
                        {detail.my_feedback.comment && <p className="whitespace-pre-wrap">{detail.my_feedback.comment}</p>}
                    </div>
                )}

                {detail.can_submit_feedback && (
                    <Form action={`${trainingBase}/degerlendirme`} method="post" className="max-w-xl space-y-3" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1 text-sm">
                                    <span>Puan (1–5)</span>
                                    <select className={inputClass} name="rating" defaultValue="5" required>
                                        <option value="5">5 — Çok iyi</option>
                                        <option value="4">4 — İyi</option>
                                        <option value="3">3 — Orta</option>
                                        <option value="2">2 — Geliştirilmeli</option>
                                        <option value="1">1 — Yetersiz</option>
                                    </select>
                                </label>
                                <label className="block space-y-1 text-sm">
                                    <span>Yorum (isteğe bağlı)</span>
                                    <textarea className={inputClass} name="comment_body" rows={3} maxLength={2000} />
                                </label>
                                <Submit processing={processing}>Değerlendirmeyi gönder</Submit>
                            </>
                        )}
                    </Form>
                )}

                {detail.is_participant && !detail.my_feedback && !detail.can_submit_feedback && (
                    <p className="text-sm text-ikincil">
                        Değerlendirme, eğitim tamamlandıktan sonra açılır.
                    </p>
                )}

                {detail.feedback_summary && (
                    <div className="space-y-3">
                        <p className="text-sm">
                            Toplam değerlendirme: <strong>{detail.feedback_summary.count}</strong>
                            {detail.feedback_summary.count > 0 && (
                                <> · Ortalama puan: <strong>{detail.feedback_summary.average_rating} / 5</strong></>
                            )}
                        </p>
                        {(detail.feedback_summary.items ?? []).length > 0 && (
                            <ul className="divide-y divide-cizgi text-sm">
                                {(detail.feedback_summary.items ?? []).map((item) => (
                                    <li key={item.id} className="py-2 space-y-1">
                                        <p className="font-medium">
                                            {item.rating} / 5
                                            {item.author_name && ` · ${item.author_name}`}
                                        </p>
                                        {item.comment && <p className="whitespace-pre-wrap text-ikincil">{item.comment}</p>}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                )}
            </section>
        </Shell>
    );
}
