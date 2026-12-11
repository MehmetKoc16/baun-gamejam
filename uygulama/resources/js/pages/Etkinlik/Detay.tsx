import { Link } from '@inertiajs/react';
import { dates, type PublicEvent, type StageDates } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

export default function Detay({ event }: { event: PublicEvent & { time_zone: string } }) {
    const dateFormat = { dateStyle: 'long', timeStyle: 'short' } as const;
    let format: Intl.DateTimeFormat;
    try {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: event.time_zone });
    } catch {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: 'UTC' });
    }
    return (
        <Shell title={event.name}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href="/etkinlikler">Tüm etkinlikler</Link>
                <Link className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white" href={`/etkinlikler/${event.slug}/basvuru`}>
                    Başvuru yap / Başvurumu takip et
                </Link>
            </div>
            <p>{event.event_year}{event.location && ' · ' + event.location}</p>
            {event.description && <p className="whitespace-pre-wrap">{event.description}</p>}
            <section className="space-y-2">
                <h2 className="text-lg font-semibold">Aşama tarihleri</h2>
                <p className="text-sm text-slate-600">Saat dilimi · {format.resolvedOptions().timeZone}</p>
                <dl className="divide-y divide-slate-200">
                    {Object.entries(dates).map(([key, label]) => {
                        const date = event[key as keyof StageDates];
                        return (
                            <div key={key} className="grid gap-1 py-2 sm:grid-cols-2">
                                <dt>{label}</dt>
                                <dd><time dateTime={date}>{format.format(new Date(date))}</time></dd>
                            </div>
                        );
                    })}
                </dl>
            </section>
            {event.rules && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Kurallar</h2>
                    <p className="whitespace-pre-wrap">{event.rules}</p>
                </section>
            )}
        </Shell>
    );
}
