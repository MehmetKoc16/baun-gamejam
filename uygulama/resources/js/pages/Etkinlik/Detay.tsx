import { Link, usePage } from '@inertiajs/react';
import { dugmeSiniflari, Uyari } from '../../components/Arayuz';
import type { PublicEvent, StageDates } from '../../components/Etkinlik';
import { kisaSureMetni, useSunucuSaati } from '../../components/GeriSayim';
import { Shell } from '../../components/Kimlik';
import { asamayaKalan, Rota, siradakiAsama } from '../../components/Rota';
import { duzenBoyu, EtkinlikKarti, type VisualTheme } from '../../components/Tema';
import type { User } from '../../components/UstMenu';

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
    jam_links: { results: boolean; jury: boolean; albums: boolean; camp: boolean; applied: boolean };
    preview?: { base: string; published: boolean };
}) {
    const dateFormat = { dateStyle: 'long', timeStyle: 'short' } as const;
    let format: Intl.DateTimeFormat;
    try {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: event.time_zone });
    } catch {
        format = new Intl.DateTimeFormat('tr-TR', { ...dateFormat, timeZone: 'UTC' });
    }
    const nowMs = useSunucuSaati(event.server_now);
    const tarihler: StageDates = { ...event, submission_closes_at: event.effective_submission_deadline };
    const siradaki = siradakiAsama(tarihler, nowMs);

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
          : jam_links.results
            ? { href: `${base}/sonuclar`, label: 'Sonuçları gör', ton: 'birincil' as const }
            : jam_links.camp && !preview
              ? { href: `${base}/kamp`, label: 'Eğitim kampını aç', ton: 'birincil' as const }
              : jam_links.applied && !preview
                ? { href: `${base}/basvurum`, label: 'Başvurumu gör', ton: 'birincil' as const }
                : nowMs < opens
                  ? null
                  : nowMs < closes
                    ? { href: `${base}/basvuru`, label: 'Başvuru yap', ton: 'birincil' as const }
                    : !user || preview
                      ? { href: `${base}/basvuru`, label: 'Başvurumu takip et', ton: 'ikincil' as const }
                      : null;

    // Kısa tanıtım başlığın altına sığar; uzun metin sayfanın gövdesine iner.
    const kisaTanitim = event.description.length <= 240;
    const ctaSinifi = dugmeSiniflari(cta?.ton, 'lg', '', true);
    const baglantilar = [
        ...(jam_links.results ? [{ path: 'sonuclar', label: 'Sonuçlar ve oyunlar' }] : []),
        { path: 'duvar', label: 'Paylaşım duvarı' },
        ...(jam_links.albums ? [{ path: 'albumler', label: 'Fotoğraf albümleri' }] : []),
    ];

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            boy={duzenBoyu(event.visual_theme)}
            tema={event.visual_theme}
            gorsel={event.visual_theme?.has_cover ? `${themeBase}/kapak` : undefined}
            title={event.name}
            description={kisaTanitim && event.description ? <p className="whitespace-pre-wrap wrap-anywhere">{event.description}</p> : undefined}
            actions={
                (cta || siradaki) && (
                    <>
                        {cta && (preview ? <button type="button" disabled className={ctaSinifi}>{cta.label}</button> : <Link className={ctaSinifi} href={cta.href}>{cta.label}</Link>)}
                        {siradaki && (
                            <p className="leading-tight">
                                <span role="timer" className="block font-baslik text-[1.7rem] font-bold tabular-nums text-altin">{kisaSureMetni(siradaki.at - nowMs)}</span>
                                <span className="text-sm">{asamayaKalan[siradaki.key]}</span>
                            </p>
                        )}
                    </>
                )
            }
        >
            {preview && (
                <Uyari ton="bilgi">
                    {preview.published ? 'Ön izleme · etkinlik ziyaretçilere açık' : 'Ön izleme · ziyaretçiler bunu henüz görmüyor'}
                </Uyari>
            )}

            <section className="space-y-7">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <h2 className="text-2xl">Rota</h2>
                    <p className="text-sm text-ikincil">Saat dilimi: {format.resolvedOptions().timeZone}</p>
                </div>
                <Rota tarihler={tarihler} timeZone={event.time_zone} an={nowMs} />
                {Date.parse(event.effective_submission_deadline) > Date.parse(event.submission_closes_at) && (
                    <Uyari ton="uyari">
                        Teslim süresi uzatıldı. Yeni son tarih:{' '}
                        <time className="font-semibold" dateTime={event.effective_submission_deadline}>
                            {format.format(new Date(event.effective_submission_deadline))}
                        </time>
                    </Uyari>
                )}
            </section>

            {event.theme && (
                <section className="space-y-3 pt-10">
                    <p className="font-semibold text-altin">Game Jam teması</p>
                    <h2 className="max-w-4xl text-[clamp(2.2rem,5vw,4rem)] font-extrabold leading-[1.05] wrap-anywhere">{event.theme.title}</h2>
                    <p className="max-w-2xl whitespace-pre-wrap text-lg leading-relaxed text-ikincil">{event.theme.description}</p>
                </section>
            )}

            <div className="grid gap-12 pt-10 lg:grid-cols-[1.7fr_1fr] lg:gap-16">
                <div className="min-w-0 space-y-12">
                    {!kisaTanitim && (
                        <section className="space-y-3">
                            <h2 className="text-2xl">Etkinlik hakkında</h2>
                            <p className="whitespace-pre-wrap wrap-anywhere leading-relaxed">{event.description}</p>
                        </section>
                    )}
                    {event.faqs.length > 0 && (
                        <section className="space-y-2">
                            <h2 className="text-2xl">Sık sorulan sorular</h2>
                            {event.faqs.map(({ question, answer }, index) => (
                                <details key={index} className="katlanir wrap-anywhere" open={index === 0}>
                                    <summary>{question}</summary>
                                    <p className="max-w-2xl whitespace-pre-wrap pb-5 leading-relaxed text-ikincil">{answer}</p>
                                </details>
                            ))}
                        </section>
                    )}
                    <nav aria-label="Etkinlik bağlantıları">
                        <h2 className="text-2xl">Etkinlikten</h2>
                        <ul className="mt-2 grid gap-x-8 sm:grid-cols-2">
                            {baglantilar.map(({ path, label }) => {
                                const satir = 'flex min-h-14 w-full items-center justify-between rounded-none border-0 border-b border-cizgi bg-transparent px-0 text-base font-semibold text-murekkep no-underline hover:text-vurgu';
                                const icerik = <>{label}<span aria-hidden="true" className="text-vurgu">→</span></>;
                                return (
                                    <li key={path}>
                                        {preview ? <button type="button" disabled className={satir}>{icerik}</button> : <Link className={satir} href={`${base}/${path}`}>{icerik}</Link>}
                                    </li>
                                );
                            })}
                        </ul>
                    </nav>
                </div>

                <EtkinlikKarti theme={event.visual_theme} imageBase={themeBase} name={event.name}>
                    {event.location && (
                        <section className="space-y-1">
                            <h2 className="text-lg">Yer</h2>
                            <p className="wrap-anywhere">{event.location}</p>
                        </section>
                    )}
                    {event.contact_details && (
                        <section className="space-y-1">
                            <h2 className="text-lg">İletişim</h2>
                            <p className="whitespace-pre-wrap wrap-anywhere">{event.contact_details}</p>
                        </section>
                    )}
                    {event.rules && (
                        <section className="space-y-1">
                            <h2 className="text-lg">Kurallar</h2>
                            <p className="whitespace-pre-wrap wrap-anywhere leading-relaxed">{event.rules}</p>
                        </section>
                    )}
                    {staffGroups.map(({ label, names }) => (
                        <section key={label} className="space-y-1">
                            <h2 className="text-lg">{label}</h2>
                            <ul className="wrap-anywhere">{names?.map((name, index) => <li key={index}>{name}</li>)}</ul>
                        </section>
                    ))}
                </EtkinlikKarti>
            </div>

            {Boolean(event.sponsors?.length) && (
                <section className="space-y-5 pt-10">
                    <h2 className="text-2xl">Sponsorlar</h2>
                    <ul className="flex flex-wrap items-center gap-x-10 gap-y-6">
                        {event.sponsors?.map((sponsor) => {
                            const icerik = sponsor.has_logo ? (
                                <img src={`${sponsorBase}/sponsorlar/${sponsor.id}/logo`} alt={sponsor.name} className="h-16 max-w-56 rounded-md bg-white object-contain p-1" />
                            ) : (
                                sponsor.name
                            );
                            return (
                                <li key={sponsor.id} className="min-w-0 text-lg font-semibold wrap-anywhere">
                                    {sponsor.website_url && !preview ? <a href={sponsor.website_url} rel="noopener noreferrer nofollow">{icerik}</a> : icerik}
                                </li>
                            );
                        })}
                    </ul>
                </section>
            )}
        </Shell>
    );
}
