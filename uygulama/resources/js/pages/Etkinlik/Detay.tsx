import { Link, usePage } from '@inertiajs/react';
import { dugmeSiniflari, Uyari } from '../../components/Arayuz';
import { dates, type PublicEvent, type StageDates } from '../../components/Etkinlik';
import { kalanSureMetni, useSunucuSaati } from '../../components/GeriSayim';
import { Shell } from '../../components/Kimlik';
import type { User } from '../../components/UstMenu';
import { themeStyle, type VisualTheme } from '../../components/Tema';

type PublicEventWithJam = PublicEvent & {
    time_zone: string;
    server_now: string;
    effective_submission_deadline: string;
    faqs: { question: string; answer: string }[];
    staff: { organizers: string[] | null; instructors: string[] | null; assistant_instructors: string[] | null };
    theme?: { title: string; description: string; reveal_at: string } | null;
    visual_theme?: VisualTheme | null;
    sponsors?: { id: number; name: string; level: string; website_url: string; has_logo: boolean }[] | null;
};

export default function Detay({ event, jam_links, preview }: {
    event: PublicEventWithJam;
    jam_links: { results: boolean; jury: boolean };
    preview?: { base: string; published: boolean };
}) {
    const dateFormat = { dateStyle: 'long', timeStyle: 'short' } as const;
    let format: Intl.DateTimeFormat;
    try {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: event.time_zone });
    } catch {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: 'UTC' });
    }
    const hasCustomTheme = Boolean(event.visual_theme);
    const stageEntries = (Object.entries(dates) as [keyof StageDates, string][]).map(([key, label]) => {
        const date = key === 'submission_closes_at' ? event.effective_submission_deadline : event[key];
        return { key, label, date, at: Date.parse(date) };
    });
    const nowMs = useSunucuSaati(event.server_now);
    const nextStage = stageEntries.filter((stage) => stage.at > nowMs).sort((a, b) => a.at - b.at)[0];

    // Sayfanın tek ana düğmesi aşamaya ve kişiye göre değişir; kapanmış başvuruya çağırmaz.
    const user = usePage<{ user?: User | null }>().props.user;
    const base = `/etkinlikler/${event.slug}`;
    const assetBase = preview?.base ?? base;
    const themeBase = preview ? `${assetBase}/gorunum/${event.visual_theme?.id}` : `${assetBase}/gorunum`;
    const sponsorBase = preview ? `${assetBase}/onizleme` : base;
    const staffGroups = [
        { label: 'Organizatörler', names: event.staff.organizers },
        { label: 'Eğitmenler', names: event.staff.instructors },
        { label: 'Yardımcı eğitmenler', names: event.staff.assistant_instructors },
    ].filter(({ names }) => names?.length);
    const teamUrl = user?.team_url?.startsWith(`${base}/`) ? user.team_url : null;
    const opens = new Date(event.application_opens_at).getTime();
    const closes = new Date(event.application_closes_at).getTime();
    const cta = teamUrl
        ? { href: teamUrl, label: 'Takımıma git', ton: 'birincil' as const }
        : jam_links.jury
          ? { href: `${base}/juri/oyunlar`, label: 'Oyunları değerlendir', ton: 'birincil' as const }
          : nowMs < opens
            ? null
            : nowMs < closes
              ? { href: `${base}/basvuru`, label: 'Başvuru yap', ton: 'birincil' as const }
              : jam_links.results
                ? { href: `${base}/sonuclar`, label: 'Sonuçları gör', ton: 'birincil' as const }
                : { href: `${base}/basvuru`, label: 'Başvurumu takip et', ton: 'ikincil' as const };

    const borderCls = hasCustomTheme ? 'border-current/20' : 'border-[rgba(var(--murekkep-rgb),0.16)]';
    const subtleCardCls = hasCustomTheme
        ? 'rounded-xl border border-current/20 bg-current/[0.04]'
        : 'rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey/70';

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Etkinlik"
            title={event.name}
            meta={
                <>
                    <span className="font-mono text-altin">{event.event_year}</span>
                    {event.location && <span>· {event.location}</span>}
                </>
            }
            actions={
                cta && (preview ? (
                    <button type="button" disabled className={dugmeSiniflari(cta.ton, 'md', '', true)}>{cta.label}</button>
                ) : (
                    <Link className={dugmeSiniflari(cta.ton, 'md', '', true)} href={cta.href}>
                        {cta.label}
                    </Link>
                ))
            }
        >
            {preview && (
                <Uyari ton="bilgi">
                    {preview.published ? 'Ön izleme · etkinlik ziyaretçilere açık' : 'Ön izleme · ziyaretçiler bunu henüz görmüyor'}
                </Uyari>
            )}
            <div
                className={
                    hasCustomTheme
                        ? 'etkinlik-tema relative isolate space-y-8 rounded-2xl border border-[rgba(var(--murekkep-rgb),0.18)] p-6 sm:p-8'
                        : 'space-y-8 rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart p-6 text-gece-murekkep sm:p-8'
                }
                style={themeStyle(event.visual_theme)}
            >
                {event.visual_theme?.has_background && (
                    <img src={`${themeBase}/arka_plan`} alt="" className="pointer-events-none absolute inset-0 -z-10 h-full w-full rounded-2xl object-cover opacity-5" />
                )}
                {event.visual_theme?.has_cover && (
                    <img
                        src={`${themeBase}/kapak`}
                        alt=""
                        className={
                            event.visual_theme.layout === 'vitrin'
                                ? 'h-64 w-full rounded-xl object-cover sm:h-72'
                                : 'h-44 w-full rounded-xl object-cover sm:h-52'
                        }
                    />
                )}
                {event.visual_theme?.has_logo && (
                    <img src={`${themeBase}/logo`} alt={`${event.name} logosu`} className="h-16 max-w-full object-contain" />
                )}

                <nav aria-label="Etkinlik bağlantıları" className={`flex flex-wrap items-center gap-2 border-b ${borderCls} pb-5 text-sm`}>
                    {[
                        { path: 'duvar', label: 'Paylaşım duvarı' },
                        { path: 'albumler', label: 'Albümler' },
                        ...(jam_links.results ? [{ path: 'sonuclar', label: 'Sonuçlar' }] : []),
                    ].map(({ path, label }) => {
                        const className = dugmeSiniflari('ikincil', 'sm', '', !hasCustomTheme);
                        return preview
                            ? <button key={path} type="button" disabled className={className}>{label}</button>
                            : <Link key={path} className={className} href={`${base}/${path}`}>{label}</Link>;
                    })}
                </nav>

                {event.description && (
                    <p className="max-w-4xl whitespace-pre-wrap wrap-anywhere text-base leading-relaxed opacity-90">{event.description}</p>
                )}

                {event.theme && (
                    <section
                        className={
                            hasCustomTheme
                                ? 'space-y-2 rounded-xl border border-current/20 border-l-4 border-l-vurgu bg-current/[0.05] p-5'
                                : 'space-y-2 rounded-xl border border-vurgu/35 border-l-4 border-l-vurgu bg-vurgu/10 p-5'
                        }
                    >
                        <p className="font-mono text-xs uppercase tracking-wider text-altin">Açıklanan Tema</p>
                        <h2 className="font-baslik text-xl font-bold">Game Jam Teması: {event.theme.title}</h2>
                        <p className="whitespace-pre-wrap text-sm leading-relaxed opacity-90">{event.theme.description}</p>
                    </section>
                )}

                {Date.parse(event.effective_submission_deadline) > Date.parse(event.submission_closes_at) && (
                    <Uyari ton="uyari">
                        Teslim süresi uzatıldı · Güncel teslim son tarihi:{' '}
                        <time className="font-mono font-semibold" dateTime={event.effective_submission_deadline}>
                            {format.format(new Date(event.effective_submission_deadline))}
                        </time>
                    </Uyari>
                )}

                <section className="space-y-4">
                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <h2 className="font-baslik text-xl font-bold">Aşama tarihleri</h2>
                        <p className="font-mono text-xs opacity-75">Saat dilimi · {format.resolvedOptions().timeZone}</p>
                    </div>
                    {nextStage && (
                        <div className={`${subtleCardCls} flex flex-wrap items-baseline justify-between gap-2 p-4`}>
                            <p className="font-semibold">{nextStage.label}</p>
                            <span role="timer" className="font-mono font-semibold tabular-nums">{kalanSureMetni(nextStage.at - nowMs)}</span>
                        </div>
                    )}
                    <ol className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {stageEntries.map(({ key, label, date, at }, index) => {
                            const isPast = at <= nowMs;
                            const isCurrent = key === nextStage?.key;
                            return (
                                <li
                                    key={key}
                                    aria-current={isCurrent ? 'step' : undefined}
                                    className={`flex flex-col justify-between gap-2.5 rounded-xl border p-4 transition ${
                                        isCurrent
                                            ? hasCustomTheme
                                                ? 'border-vurgu bg-current/[0.06]'
                                                : 'border-vurgu/70 bg-gece-yuzey-acik'
                                            : hasCustomTheme
                                              ? 'border-current/20 bg-current/[0.03]'
                                              : 'border-[rgba(var(--murekkep-rgb),0.14)] bg-gece-yuzey/60'
                                    }`}
                                >
                                    <div className="flex items-center justify-between gap-2 font-mono text-xs">
                                        <span className={isCurrent ? 'font-semibold text-altin' : 'opacity-70'}>
                                            {String(index + 1).padStart(2, '0')}
                                        </span>
                                        <span
                                            className={
                                                isCurrent
                                                    ? 'font-semibold text-vurgu'
                                                    : isPast
                                                      ? 'opacity-65'
                                                      : 'text-altin/90'
                                            }
                                        >
                                            {isCurrent ? 'Güncel aşama' : isPast ? 'Tamamlandı' : 'Yaklaşan'}
                                        </span>
                                    </div>
                                    <p className="font-baslik text-base font-bold leading-snug">{label}</p>
                                    <time className="font-mono text-xs opacity-85" dateTime={date}>
                                        {format.format(new Date(date))}
                                    </time>
                                </li>
                            );
                        })}
                    </ol>
                </section>

                {event.rules && (
                    <section className={`space-y-3 border-t ${borderCls} pt-6`}>
                        <h2 className="font-baslik text-xl font-bold">Kurallar</h2>
                        <p className="max-w-4xl whitespace-pre-wrap wrap-anywhere text-sm leading-relaxed opacity-90">{event.rules}</p>
                    </section>
                )}

                {event.faqs.length > 0 && (
                    <section className={`space-y-3 border-t ${borderCls} pt-6`}>
                        <h2 className="font-baslik text-xl font-bold">Sık sorulan sorular</h2>
                        {event.faqs.map(({ question, answer }, index) => (
                            <details key={index} className={`${subtleCardCls} text-inherit wrap-anywhere p-4`}>
                                <summary className="cursor-pointer font-semibold">{question}</summary>
                                <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed">{answer}</p>
                            </details>
                        ))}
                    </section>
                )}

                {staffGroups.length > 0 && (
                    <section className={`space-y-3 border-t ${borderCls} pt-6`}>
                        <h2 className="font-baslik text-xl font-bold">Ekip</h2>
                        <div className="grid gap-4 sm:grid-cols-3">
                            {staffGroups.map(({ label, names }) => (
                                <div key={label} className="min-w-0 space-y-1">
                                    <h3 className="font-semibold">{label}</h3>
                                    <ul className="wrap-anywhere text-sm">
                                        {names?.map((name, index) => <li key={index}>{name}</li>)}
                                    </ul>
                                </div>
                            ))}
                        </div>
                    </section>
                )}

                {Boolean(event.sponsors?.length) && (
                    <section className={`space-y-4 border-t ${borderCls} pt-6`}>
                        <h2 className="font-baslik text-xl font-bold">Sponsorlar</h2>
                        <ul className="grid gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
                            {event.sponsors?.map((sponsor) => (
                                <li
                                    key={sponsor.id}
                                    className={`${subtleCardCls} flex min-w-0 flex-col items-center justify-center gap-2.5 p-4 text-center wrap-anywhere`}
                                >
                                    {sponsor.has_logo && (
                                        <img
                                            src={`${sponsorBase}/sponsorlar/${sponsor.id}/logo`}
                                            alt={`${sponsor.name} logosu`}
                                            className="h-12 max-w-full object-contain"
                                        />
                                    )}
                                    {sponsor.website_url && !preview ? (
                                        <a className="text-sm font-semibold underline" href={sponsor.website_url} rel="noopener noreferrer nofollow">
                                            {sponsor.name}
                                        </a>
                                    ) : (
                                        <span className="text-sm font-semibold">{sponsor.name}</span>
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
