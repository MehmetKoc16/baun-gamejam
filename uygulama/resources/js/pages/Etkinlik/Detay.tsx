import { Link } from '@inertiajs/react';
import { dates, type PublicEvent, type StageDates } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';
import { themeStyle, type VisualTheme } from '../../components/Tema';

type PublicEventWithJam = PublicEvent & {
    time_zone: string;
    effective_submission_deadline?: string;
    theme?: { title: string; description: string; reveal_at: string } | null;
    visual_theme?: VisualTheme | null;
    sponsors?: { id: number; name: string; level: string; website_url: string; has_logo: boolean }[] | null;
};

export default function Detay({ event, jam_links }: { event: PublicEventWithJam; jam_links: { results: boolean; jury: boolean } }) {
    const dateFormat = { dateStyle: 'long', timeStyle: 'short' } as const;
    let format: Intl.DateTimeFormat;
    try {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: event.time_zone });
    } catch {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: 'UTC' });
    }
    return (
        <Shell title={event.name}>
            <div className="space-y-6 rounded p-4" style={themeStyle(event.visual_theme)}>
            {event.visual_theme?.has_cover && (
                <img src={`/etkinlikler/${event.slug}/gorunum/kapak`} alt=""
                    className={event.visual_theme.layout === 'vitrin' ? 'h-64 w-full rounded object-cover' : 'h-40 w-full rounded object-cover'} />
            )}
            {event.visual_theme?.has_logo && (
                <img src={`/etkinlikler/${event.slug}/gorunum/logo`} alt={`${event.name} logosu`} className="h-16" />
            )}
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href="/etkinlikler">Tüm etkinlikler</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}/duvar`}>Paylaşım duvarı</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}/albumler`}>Albümler</Link>
                {jam_links.results && <Link className="underline" href={`/etkinlikler/${event.slug}/sonuclar`}>Sonuçlar</Link>}
                {jam_links.jury && <Link className="underline" href={`/etkinlikler/${event.slug}/juri/oyunlar`}>Jüri oyunlarım</Link>}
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
            {event.theme && (
                <section className="space-y-2 rounded border border-slate-300 bg-slate-50 p-4">
                    <h2 className="text-lg font-semibold">Game Jam Teması: {event.theme.title}</h2>
                    <p className="whitespace-pre-wrap">{event.theme.description}</p>
                </section>
            )}
            {event.effective_submission_deadline && event.effective_submission_deadline !== event.submission_closes_at && (
                <p className="rounded bg-amber-50 p-3 text-sm text-amber-900">
                    Teslim süresi uzatıldı · Güncel teslim son tarihi:{' '}
                    <time dateTime={event.effective_submission_deadline}>
                        {format.format(new Date(event.effective_submission_deadline))}
                    </time>
                </p>
            )}
            {event.rules && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Kurallar</h2>
                    <p className="whitespace-pre-wrap">{event.rules}</p>
                </section>
            )}
            {Boolean(event.sponsors?.length) && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Sponsorlar</h2>
                    <ul className="flex flex-wrap gap-4">
                        {event.sponsors?.map((sponsor) => (
                            <li key={sponsor.id} className="space-y-1 text-center">
                                {sponsor.has_logo && <img src={`/etkinlikler/${event.slug}/sponsorlar/${sponsor.id}/logo`} alt={`${sponsor.name} logosu`} className="h-12" />}
                                {sponsor.website_url
                                    ? <a className="underline" href={sponsor.website_url} rel="noopener noreferrer nofollow">{sponsor.name}</a>
                                    : <span>{sponsor.name}</span>}
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            </div>
        </Shell>
    );
}
