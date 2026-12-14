import { Link } from '@inertiajs/react';
import { dugmeSiniflari, DurumRozeti, Uyari } from '../../components/Arayuz';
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
    const hasCustomTheme = Boolean(event.visual_theme);

    return (
        <Shell
            title={event.name}
            meta={
                <>
                    <span className="font-mono">{event.event_year}</span>
                    {event.location && <span>· {event.location}</span>}
                </>
            }
            actions={
                <Link className={dugmeSiniflari('birincil')} href={`/etkinlikler/${event.slug}/basvuru`}>
                    Başvuru yap / Başvurumu takip et
                </Link>
            }
        >
            <div
                className={
                    hasCustomTheme
                        ? 'etkinlik-tema space-y-6 rounded-lg border border-cizgi p-5 sm:p-6'
                        : 'space-y-6 rounded-lg border border-cizgi bg-kart p-5 sm:p-6'
                }
                style={themeStyle(event.visual_theme)}
            >
                {event.visual_theme?.has_cover && (
                    <img
                        src={`/etkinlikler/${event.slug}/gorunum/kapak`}
                        alt=""
                        className={
                            event.visual_theme.layout === 'vitrin'
                                ? 'h-64 w-full rounded-md object-cover'
                                : 'h-40 w-full rounded-md object-cover'
                        }
                    />
                )}
                {event.visual_theme?.has_logo && (
                    <img src={`/etkinlikler/${event.slug}/gorunum/logo`} alt={`${event.name} logosu`} className="h-16" />
                )}

                <nav aria-label="Etkinlik bağlantıları" className="flex flex-wrap items-center gap-2 border-b border-cizgi pb-4 text-sm">
                    <Link className={dugmeSiniflari('ikincil', 'sm')} href="/etkinlikler">
                        Tüm etkinlikler
                    </Link>
                    <Link className={dugmeSiniflari('ikincil', 'sm')} href={`/etkinlikler/${event.slug}/duvar`}>
                        Paylaşım duvarı
                    </Link>
                    <Link className={dugmeSiniflari('ikincil', 'sm')} href={`/etkinlikler/${event.slug}/albumler`}>
                        Albümler
                    </Link>
                    {jam_links.results && (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={`/etkinlikler/${event.slug}/sonuclar`}>
                            Sonuçlar
                        </Link>
                    )}
                    {jam_links.jury && (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={`/etkinlikler/${event.slug}/juri/oyunlar`}>
                            Jüri oyunlarım
                        </Link>
                    )}
                </nav>

                <div className="flex flex-wrap items-center gap-2 text-sm">
                    <DurumRozeti ton="bilgi" className="font-mono">
                        {event.event_year}
                    </DurumRozeti>
                    {event.location && <span className="font-medium">{event.location}</span>}
                </div>

                {event.description && <p className="whitespace-pre-wrap leading-relaxed">{event.description}</p>}

                {event.theme && (
                    <section className="space-y-2 rounded-lg border border-cizgi border-l-4 border-l-vurgu bg-zemin/60 p-4">
                        <h2 className="font-baslik text-lg font-bold">Game Jam Teması: {event.theme.title}</h2>
                        <p className="whitespace-pre-wrap text-sm">{event.theme.description}</p>
                    </section>
                )}

                {event.effective_submission_deadline && event.effective_submission_deadline !== event.submission_closes_at && (
                    <Uyari ton="uyari">
                        Teslim süresi uzatıldı · Güncel teslim son tarihi:{' '}
                        <time className="font-mono font-semibold" dateTime={event.effective_submission_deadline}>
                            {format.format(new Date(event.effective_submission_deadline))}
                        </time>
                    </Uyari>
                )}

                <section className="space-y-3">
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <h2 className="font-baslik text-lg font-bold">Aşama tarihleri</h2>
                        <p className="font-mono text-xs opacity-75">Saat dilimi · {format.resolvedOptions().timeZone}</p>
                    </div>
                    <dl className="divide-y divide-cizgi rounded-md border border-cizgi">
                        {Object.entries(dates).map(([key, label]) => {
                            const date = event[key as keyof StageDates];
                            return (
                                <div key={key} className="grid gap-1 px-4 py-2.5 sm:grid-cols-2">
                                    <dt className="text-sm font-medium">{label}</dt>
                                    <dd className="font-mono text-sm">
                                        <time dateTime={date}>{format.format(new Date(date))}</time>
                                    </dd>
                                </div>
                            );
                        })}
                    </dl>
                </section>

                {event.rules && (
                    <section className="space-y-2 border-t border-cizgi pt-5">
                        <h2 className="font-baslik text-lg font-bold">Kurallar</h2>
                        <p className="whitespace-pre-wrap text-sm leading-relaxed">{event.rules}</p>
                    </section>
                )}

                {Boolean(event.sponsors?.length) && (
                    <section className="space-y-3 border-t border-cizgi pt-5">
                        <h2 className="font-baslik text-lg font-bold">Sponsorlar</h2>
                        <ul className="grid gap-4 sm:grid-cols-3 md:grid-cols-4">
                            {event.sponsors?.map((sponsor) => (
                                <li
                                    key={sponsor.id}
                                    className="flex flex-col items-center justify-center gap-2 rounded-md border border-cizgi p-3 text-center"
                                >
                                    {sponsor.has_logo && (
                                        <img
                                            src={`/etkinlikler/${event.slug}/sponsorlar/${sponsor.id}/logo`}
                                            alt={`${sponsor.name} logosu`}
                                            className="h-12 object-contain"
                                        />
                                    )}
                                    {sponsor.website_url ? (
                                        <a className="text-sm font-medium underline" href={sponsor.website_url} rel="noopener noreferrer nofollow">
                                            {sponsor.name}
                                        </a>
                                    ) : (
                                        <span className="text-sm font-medium">{sponsor.name}</span>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
            </div>
        </Shell>
    );
}
