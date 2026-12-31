import { Link } from '@inertiajs/react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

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

type CampDayGroup = {
    date: string;
    trainings: TrainingItem[] | null;
};

type CampSchedule = {
    event: EventSummary;
    time_zone: string;
    is_organizer: boolean;
    is_instructor: boolean;
    is_participant: boolean;
    only_mine: boolean;
    days: CampDayGroup[] | null;
    total_trainings: number;
};

const statusLabel: Record<TrainingItem['status'], string> = {
    scheduled: 'Planlandı',
    completed: 'Tamamlandı',
    cancelled: 'İptal edildi',
};

const roleLabel: Record<'instructor' | 'assistant_instructor', string> = {
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
};

function formatTime(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

function formatDayHeading(dateStr: string): string {
    try {
        const [year, month, day] = dateStr.split('-').map(Number);
        const dt = new Date(Date.UTC(year, month - 1, day, 12, 0, 0));
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'full', timeZone: 'UTC' }).format(dt);
    } catch {
        return dateStr;
    }
}

export default function Takvim({ schedule }: { schedule: CampSchedule }) {
    const { event, time_zone: timeZone } = schedule;
    const days = schedule.days ?? [];
    const campBase = `/etkinlikler/${event.slug}/kamp`;

    return (
        <Shell title="Eğitim kampı takvimi" sekme={`${event.name} — Eğitim kampı takvimi`} meta={<Link href={`/etkinlikler/${event.slug}`}>← {event.name}</Link>}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${event.slug}`}>Etkinlik sayfası</Link>
                {schedule.is_participant && (
                    <Link className="underline" href={`${campBase}/devam`}>Devam durumum</Link>
                )}
                {schedule.is_organizer && (
                    <>
                        <Link className="underline" href={`${management}/${event.id}/egitimler`}>
                            Eğitimleri yönet
                        </Link>
                        <Link className="underline" href={`${management}/${event.id}/devam`}>
                            Devam raporu
                        </Link>
                        <Link className="underline" href={`${management}/${event.id}/izleme`}>
                            Jam izleme
                        </Link>
                        <Link className="underline" href={`/etkinlikler/${event.slug}/destek`}>
                            Destek talepleri
                        </Link>
                    </>
                )}
                {schedule.is_instructor && (
                    <div className="ml-auto flex items-center gap-2">
                        <Link className="underline" href={`/etkinlikler/${event.slug}/destek`}>Destek talepleri</Link>
                        <Link className="underline" href={`${campBase}/hakedisim`}>Hakedişim</Link>
                        <Link
                            href={campBase}
                            className={`rounded px-3 py-1 ${!schedule.only_mine ? 'bg-vurgu-koyu text-white' : 'border border-cizgi-koyu'}`}
                        >
                            Tüm eğitimler
                        </Link>
                        <Link
                            href={`${campBase}?filtre=benim`}
                            className={`rounded px-3 py-1 ${schedule.only_mine ? 'bg-vurgu-koyu text-white' : 'border border-cizgi-koyu'}`}
                        >
                            Benim eğitimlerim
                        </Link>
                    </div>
                )}
            </div>

            <p className="text-sm text-ikincil">
                Saat dilimi: {timeZone} · Toplam {schedule.total_trainings} eğitim
            </p>

            {days.length === 0 ? (
                <p className="rounded-lg bg-zemin-ikincil p-4 text-sm text-ikincil">
                    {schedule.only_mine ? 'Size atanmış eğitim bulunmuyor.' : 'Henüz planlanmış eğitim bulunmuyor.'}
                </p>
            ) : (
                <div className="space-y-6">
                    {days.map((day) => (
                        <section key={day.date} className="space-y-3 border-t border-cizgi pt-4">
                            <h2 className="text-lg font-semibold">{formatDayHeading(day.date)}</h2>
                            <ul className="space-y-3">
                                {(day.trainings ?? []).map((tr) => {
                                    const instructors = tr.instructors ?? [];
                                    return (
                                        <li key={tr.id} className="rounded-lg border border-cizgi bg-kart p-4 space-y-2">
                                            <div className="flex flex-wrap items-baseline justify-between gap-2">
                                                <Link
                                                    href={`${campBase}/${tr.id}`}
                                                    className="text-base font-semibold underline"
                                                >
                                                    {tr.title}
                                                </Link>
                                                <span className="text-sm text-ikincil">
                                                    {formatTime(tr.starts_at, timeZone)} – {formatTime(tr.ends_at, timeZone)}
                                                    {' · '}{tr.planned_minutes} dk · {statusLabel[tr.status]}
                                                </span>
                                            </div>
                                            {tr.location && <p className="text-sm text-ikincil">Konum: {tr.location}</p>}
                                            {tr.description && <p className="text-sm text-ikincil whitespace-pre-wrap">{tr.description}</p>}
                                            {instructors.length > 0 && (
                                                <p className="text-sm text-ikincil">
                                                    Eğitmenler:{' '}
                                                    {instructors.map((i) => `${i.public_name} (${roleLabel[i.role]})`).join(', ')}
                                                </p>
                                            )}
                                        </li>
                                    );
                                })}
                            </ul>
                        </section>
                    ))}
                </div>
            )}
        </Shell>
    );
}
