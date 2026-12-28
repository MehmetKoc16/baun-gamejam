import { Form, Link } from '@inertiajs/react';
import { dugmeSiniflari, DurumRozeti } from '../../components/Arayuz';
import { dates } from '../../components/Etkinlik';
import { Sayac } from '../../components/Grafik';
import { inputClass, kamusalInputClass, Shell } from '../../components/Kimlik';
import { themeStyle, type VisualTheme } from '../../components/Tema';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type Sponsor = { id: number; name: string; level: string; website_url: string; has_logo: boolean };
type Snapshot = {
    event: { slug: string; name: string; event_year: number; description: string; location: string; rules: string } & Record<keyof typeof dates, string>;
    time_zone: string;
    theme: VisualTheme | null;
    jam_theme: { title: string; description: string } | null;
    organizers: string[] | null;
    instructors: string[] | null;
    judges: string[] | null;
    participant_names?: string[] | null;
    program: { title: string; starts_at: string; ends_at: string; location: string }[] | null;
    teams: { name: string; game_title: string | null; game_slug: string | null }[] | null;
    results_published: boolean;
    awards: { title: string; placement: number; game_title: string; game_slug: string }[] | null;
    media: { post_id: number; kind: string; caption: string; link_url: string | null }[] | null;
    sponsors: Sponsor[] | null;
    stats: { applications: number; participants: number; teams: number; games: number; trainings: number; training_hours: string; attendance_rate: string | null };
};
type ArchivePage = { slug: string; archived_at: string; snapshot: Snapshot; removal_path?: string };

function RemovalForm({ action, kind, id, hasCustomTheme }: { action: string; kind: 'media' | 'sponsor'; id: number; hasCustomTheme: boolean }) {
    const fieldClass = hasCustomTheme ? inputClass : kamusalInputClass;
    return (
        <details className={hasCustomTheme ? 'text-sm text-murekkep' : 'text-sm text-gece-murekkep'}>
            <summary className="cursor-pointer underline">Arşivden kaldır</summary>
            <Form action={action} method="post" className="mt-3 space-y-2.5">
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="kind" value={kind} />
                        <input type="hidden" name="item_id" value={id} />
                        <label className="block space-y-1">
                            <span>Gerekçe kodu</span>
                            <select className={fieldClass} name="reason_code" required defaultValue="">
                                <option value="" disabled>Seçin</option>
                                <option value="kisisel_veri">Kişisel veri</option>
                                <option value="yayin_izni">Yayın izni</option>
                                <option value="diger">Diğer</option>
                            </select>
                        </label>
                        <label className="block space-y-1">
                            <span>Gerekçe</span>
                            <textarea className={fieldClass} name="reason" required maxLength={500} />
                        </label>
                        {Object.values(errors).map((error, i) => (
                            <p key={i} role="alert" className={hasCustomTheme ? 'text-xs font-medium text-hata' : 'text-xs font-medium text-hata'}>
                                {error}
                            </p>
                        ))}
                        <OnayDugmesi disabled={processing} className={dugmeSiniflari('tehlike', 'sm', '', !hasCustomTheme)} baslik="Arşivden kaldırılsın mı?" aciklama="İçerik herkese açık arşivden kalkar. Kaldırma geri alınamaz." onayMetni="Kaldır">Kaldır</OnayDugmesi>
                    </>
                )}
            </Form>
        </details>
    );
}

function Names({ title, names }: { title: string; names: string[] | null }) {
    if (!names?.length) return null;
    return (
        <section className="space-y-1.5">
            <h2 className="font-baslik text-lg font-bold">{title}</h2>
            <p className="text-sm leading-relaxed opacity-90">{names.join(', ')}</p>
        </section>
    );
}

export default function Sayfa({ archive }: { archive: ArchivePage }) {
    const s = archive.snapshot;
    const theme = s.theme;
    let format: Intl.DateTimeFormat;
    try {
        format = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone: s.time_zone });
    } catch {
        format = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone: 'UTC' });
    }
    const base = `/arsiv/${archive.slug}`;
    const accent = theme ? { borderColor: theme.accent_color } : undefined;
    const hasCustomTheme = Boolean(theme);

    return (
        <Shell
            variant="kamusal"
            zone="kale"
            zoneLabel="Kale · Arşiv Kaydı"
            title={`${s.event.name} (Arşiv)`}
            meta={
                <>
                    <Link className="text-altin underline hover:text-gece-murekkep" href="/arsiv">
                        ← Tüm arşiv
                    </Link>
                    <span>·</span>
                    <DurumRozeti ton="bilgi">Arşiv</DurumRozeti>
                    <span className="font-mono text-altin">{s.event.event_year}</span>
                </>
            }
        >
            <div
                className={
                    hasCustomTheme
                        ? 'etkinlik-tema space-y-8 rounded-2xl border border-[rgba(var(--murekkep-rgb),0.18)] p-6 sm:p-8'
                        : 'space-y-8 rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart p-6 text-gece-murekkep sm:p-8'
                }
                style={themeStyle(theme)}
            >
                <p className="text-sm">
                    <Link className="underline" href="/arsiv">← Tüm arşiv</Link>
                </p>
                {theme?.has_cover && (
                    <img
                        src={`${base}/gorsel/kapak`}
                        alt=""
                        className={
                            theme.layout === 'vitrin'
                                ? 'h-64 w-full rounded-xl object-cover sm:h-72'
                                : 'h-44 w-full rounded-xl object-cover sm:h-52'
                        }
                    />
                )}
                <header
                    className="flex flex-wrap items-center gap-4 border-b-4 pb-5"
                    style={theme ? { borderColor: theme.primary_color } : { borderColor: 'var(--color-vurgu)' }}
                >
                    {theme?.has_logo && <img src={`${base}/gorsel/logo`} alt={`${s.event.name} logosu`} className="h-16" />}
                    <div>
                        <p className="font-baslik text-2xl font-extrabold sm:text-3xl">{s.event.name}</p>
                        <p className="mt-1 font-mono text-sm opacity-80">
                            {s.event.event_year}
                            {s.event.location && ` · ${s.event.location}`}
                        </p>
                    </div>
                </header>
                {s.event.description && <p className="max-w-4xl whitespace-pre-wrap leading-relaxed opacity-90">{s.event.description}</p>}
                <dl className="grid grid-cols-2 gap-3.5 sm:grid-cols-4">
                    <Sayac label="Başvuru" value={s.stats.applications} inheritTheme={hasCustomTheme} />
                    <Sayac label="Katılımcı" value={s.stats.participants} inheritTheme={hasCustomTheme} />
                    <Sayac label="Takım" value={s.stats.teams} inheritTheme={hasCustomTheme} />
                    <Sayac label="Oyun" value={s.stats.games} inheritTheme={hasCustomTheme} />
                </dl>
                {s.jam_theme && (
                    <section
                        className="space-y-1.5 rounded-xl border border-current/15 border-l-4 bg-current/[0.04] p-4 pl-5"
                        style={accent ?? { borderLeftColor: 'var(--color-vurgu)' }}
                    >
                        <h2 className="font-baslik text-lg font-bold">Game Jam teması: {s.jam_theme.title}</h2>
                        <p className="whitespace-pre-wrap text-sm leading-relaxed opacity-90">{s.jam_theme.description}</p>
                    </section>
                )}
                {s.results_published && Boolean(s.awards?.length) && (
                    <section className="space-y-3">
                        <h2 className="font-baslik text-xl font-bold">Sonuçlar</h2>
                        <ol className="space-y-2 text-sm">
                            {s.awards?.map((a, i) => (
                                <li
                                    key={i}
                                    className="flex flex-wrap items-baseline justify-between gap-2 rounded-lg border border-current/15 bg-current/[0.03] px-4 py-3"
                                >
                                    <span className="flex flex-wrap items-baseline gap-2">
                                        <span className="font-mono font-bold">{a.placement}.</span>
                                        <span className="font-medium">{a.title}</span>
                                    </span>
                                    <Link className="font-semibold underline" href={`/etkinlikler/${s.event.slug}/oyunlar/${a.game_slug}`}>
                                        {a.game_title} →
                                    </Link>
                                </li>
                            ))}
                        </ol>
                    </section>
                )}
                {Boolean(s.teams?.length) && (
                    <section className="space-y-3">
                        <h2 className="font-baslik text-xl font-bold">Takımlar ve oyunlar</h2>
                        <ul className="grid gap-2.5 text-sm sm:grid-cols-2 lg:grid-cols-3">
                            {s.teams?.map((t, i) => (
                                <li key={i} className="rounded-lg border border-current/15 bg-current/[0.03] px-3.5 py-2.5">
                                    <span className="font-semibold">{t.name}</span>
                                    {t.game_title && t.game_slug && (
                                        <>
                                            {' — '}
                                            <Link className="underline" href={`/etkinlikler/${s.event.slug}/oyunlar/${t.game_slug}`}>
                                                {t.game_title}
                                            </Link>
                                        </>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                {Boolean(s.program?.length) && (
                    <section className="space-y-3">
                        <h2 className="font-baslik text-xl font-bold">Eğitim programı</h2>
                        <ul className="space-y-2 text-sm">
                            {s.program?.map((p, i) => (
                                <li key={i} className="rounded-lg border border-current/15 bg-current/[0.03] px-4 py-2.5">
                                    <span className="font-mono text-xs opacity-80">{format.format(new Date(p.starts_at))}</span>
                                    {' · '}
                                    <span className="font-medium">{p.title}</span>
                                    {p.location && ` · ${p.location}`}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                <div className="grid gap-5 sm:grid-cols-3">
                    <Names title="Organizatörler" names={s.organizers} />
                    <Names title="Eğitmenler" names={s.instructors} />
                    <Names title="Jüri" names={s.judges} />
                </div>
                <Names title="Katılımcılar" names={s.participant_names ?? null} />
                {Boolean(s.media?.length) && (
                    <section className="space-y-3">
                        <h2 className="font-baslik text-xl font-bold">Medya</h2>
                        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {s.media?.map((m) => (
                                <li key={m.post_id} className="space-y-2.5 rounded-xl border border-current/15 bg-current/[0.03] p-3">
                                    {m.kind === 'image' ? (
                                        <img
                                            src={`/etkinlikler/${s.event.slug}/medya/${m.post_id}/kucuk`}
                                            alt={m.caption || 'Etkinlik fotoğrafı'}
                                            className="aspect-[4/3] w-full rounded-lg object-cover"
                                            loading="lazy"
                                        />
                                    ) : (
                                        m.link_url && (
                                            <a className="underline" href={m.link_url} rel="noopener noreferrer nofollow">
                                                Bağlantı
                                            </a>
                                        )
                                    )}
                                    {m.caption && <p className="text-sm">{m.caption}</p>}
                                    {archive.removal_path && (
                                        <RemovalForm action={archive.removal_path} kind="media" id={m.post_id} hasCustomTheme={hasCustomTheme} />
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                {Boolean(s.sponsors?.length) && (
                    <section className="space-y-3">
                        <h2 className="font-baslik text-xl font-bold">Sponsorlar</h2>
                        <ul className="flex flex-wrap gap-4">
                            {s.sponsors?.map((sp) => (
                                <li key={sp.id} className="space-y-2 rounded-xl border border-current/15 bg-current/[0.03] p-4 text-center">
                                    {sp.has_logo && <img src={`${base}/sponsorlar/${sp.id}/logo`} alt={`${sp.name} logosu`} className="mx-auto h-12 object-contain" />}
                                    {sp.website_url ? (
                                        <a className="text-sm font-semibold underline" href={sp.website_url} rel="noopener noreferrer nofollow">
                                            {sp.name}
                                        </a>
                                    ) : (
                                        <span className="text-sm font-semibold">{sp.name}</span>
                                    )}
                                    {archive.removal_path && (
                                        <RemovalForm action={archive.removal_path} kind="sponsor" id={sp.id} hasCustomTheme={hasCustomTheme} />
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                <section className="space-y-3 border-t border-current/15 pt-6 text-sm">
                    <h2 className="font-baslik text-base font-bold">Aşama tarihleri</h2>
                    <dl className="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
                        {Object.entries(dates).map(([key, label]) => (
                            <div key={key} className="rounded-lg border border-current/15 bg-current/[0.03] px-3.5 py-2.5">
                                <dt className="text-xs font-medium opacity-75">{label}</dt>
                                <dd className="mt-0.5 font-mono text-xs">{format.format(new Date(s.event[key as keyof typeof dates]))}</dd>
                            </div>
                        ))}
                    </dl>
                </section>
            </div>
        </Shell>
    );
}
