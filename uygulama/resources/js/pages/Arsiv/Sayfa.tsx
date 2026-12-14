import { Form, Link } from '@inertiajs/react';
import { dates } from '../../components/Etkinlik';
import { Sayac } from '../../components/Grafik';
import { Shell } from '../../components/Kimlik';
import { themeStyle, type VisualTheme } from '../../components/Tema';

type Sponsor = { id: number; name: string; level: string; website_url: string; has_logo: boolean };
type Snapshot = {
    event: { slug: string; name: string; event_year: number; description: string; location: string; rules: string } & Record<keyof typeof dates, string>;
    time_zone: string;
    theme: VisualTheme | null;
    jam_theme: { title: string; description: string } | null;
    organizers: string[] | null;
    instructors: string[] | null;
    judges: string[] | null;
    program: { title: string; starts_at: string; ends_at: string; location: string }[] | null;
    teams: { name: string; game_title: string | null; game_slug: string | null }[] | null;
    results_published: boolean;
    awards: { title: string; placement: number; game_title: string; game_slug: string }[] | null;
    media: { post_id: number; kind: string; caption: string; link_url: string | null }[] | null;
    sponsors: Sponsor[] | null;
    stats: { applications: number; participants: number; teams: number; games: number; trainings: number; training_hours: string; attendance_rate: string | null };
};
type ArchivePage = { slug: string; archived_at: string; snapshot: Snapshot; removal_path?: string };

function RemovalForm({ action, kind, id }: { action: string; kind: 'media' | 'sponsor'; id: number }) {
    return (
        <details className="text-sm">
            <summary className="cursor-pointer underline">Arşivden kaldır</summary>
            <Form action={action} method="post" className="mt-2 space-y-2">
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="kind" value={kind} />
                        <input type="hidden" name="item_id" value={id} />
                        <label className="block">Gerekçe kodu
                            <select className="block w-full rounded border" name="reason_code" required defaultValue="">
                                <option value="" disabled>Seçin</option>
                                <option value="kisisel_veri">Kişisel veri</option>
                                <option value="yayin_izni">Yayın izni</option>
                                <option value="diger">Diğer</option>
                            </select>
                        </label>
                        <label className="block">Gerekçe
                            <textarea className="block w-full rounded border" name="reason" required maxLength={500} />
                        </label>
                        {Object.values(errors).map((error, i) => <p key={i} role="alert">{error}</p>)}
                        <button type="submit" className="rounded border px-2 py-1" disabled={processing}>Kaldır</button>
                    </>
                )}
            </Form>
        </details>
    );
}

function Names({ title, names }: { title: string; names: string[] | null }) {
    if (!names?.length) return null;
    return (
        <section className="space-y-1">
            <h2 className="text-lg font-semibold">{title}</h2>
            <p>{names.join(', ')}</p>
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

    return (
        <Shell title={`${s.event.name} (Arşiv)`}>
            <div className="space-y-6 rounded p-5" style={themeStyle(theme)}>
                <p className="text-sm"><Link className="underline" href="/arsiv">Tüm arşiv</Link></p>
                {theme?.has_cover && (
                    <img src={`${base}/gorsel/kapak`} alt="" className={theme.layout === 'vitrin' ? 'h-64 w-full rounded object-cover' : 'h-40 w-full rounded object-cover'} />
                )}
                <header className="flex items-center gap-4 border-b-4 pb-3" style={theme ? { borderColor: theme.primary_color } : undefined}>
                    {theme?.has_logo && <img src={`${base}/gorsel/logo`} alt={`${s.event.name} logosu`} className="h-16" />}
                    <div>
                        <p className="text-xl font-semibold">{s.event.name}</p>
                        <p>{s.event.event_year}{s.event.location && ` · ${s.event.location}`}</p>
                    </div>
                </header>
                {s.event.description && <p className="whitespace-pre-wrap">{s.event.description}</p>}
                <dl className="grid gap-3 sm:grid-cols-4">
                    <Sayac label="Başvuru" value={s.stats.applications} />
                    <Sayac label="Katılımcı" value={s.stats.participants} />
                    <Sayac label="Takım" value={s.stats.teams} />
                    <Sayac label="Oyun" value={s.stats.games} />
                </dl>
                {s.jam_theme && (
                    <section className="space-y-1 rounded border-l-4 pl-3" style={accent}>
                        <h2 className="text-lg font-semibold">Game Jam teması: {s.jam_theme.title}</h2>
                        <p className="whitespace-pre-wrap">{s.jam_theme.description}</p>
                    </section>
                )}
                {s.results_published && Boolean(s.awards?.length) && (
                    <section className="space-y-2">
                        <h2 className="text-lg font-semibold">Sonuçlar</h2>
                        <ol className="space-y-1">
                            {s.awards?.map((a, i) => (
                                <li key={i}>{a.placement}. {a.title} — <Link className="underline" href={`/etkinlikler/${s.event.slug}/oyunlar/${a.game_slug}`}>{a.game_title}</Link></li>
                            ))}
                        </ol>
                    </section>
                )}
                {Boolean(s.teams?.length) && (
                    <section className="space-y-2">
                        <h2 className="text-lg font-semibold">Takımlar ve oyunlar</h2>
                        <ul className="space-y-1">
                            {s.teams?.map((t, i) => (
                                <li key={i}>{t.name}{t.game_title && t.game_slug && <> — <Link className="underline" href={`/etkinlikler/${s.event.slug}/oyunlar/${t.game_slug}`}>{t.game_title}</Link></>}</li>
                            ))}
                        </ul>
                    </section>
                )}
                {Boolean(s.program?.length) && (
                    <section className="space-y-2">
                        <h2 className="text-lg font-semibold">Eğitim programı</h2>
                        <ul className="space-y-1">
                            {s.program?.map((p, i) => <li key={i}>{format.format(new Date(p.starts_at))} · {p.title}{p.location && ` · ${p.location}`}</li>)}
                        </ul>
                    </section>
                )}
                <Names title="Organizatörler" names={s.organizers} />
                <Names title="Eğitmenler" names={s.instructors} />
                <Names title="Jüri" names={s.judges} />
                {Boolean(s.media?.length) && (
                    <section className="space-y-2">
                        <h2 className="text-lg font-semibold">Medya</h2>
                        <ul className="grid gap-3 sm:grid-cols-3">
                            {s.media?.map((m) => (
                                <li key={m.post_id} className="space-y-1">
                                    {m.kind === 'image' ? (
                                        <img src={`/etkinlikler/${s.event.slug}/medya/${m.post_id}/kucuk`} alt={m.caption || 'Etkinlik fotoğrafı'} className="w-full rounded" loading="lazy" />
                                    ) : m.link_url && <a className="underline" href={m.link_url} rel="noopener noreferrer nofollow">Bağlantı</a>}
                                    {m.caption && <p className="text-sm">{m.caption}</p>}
                                    {archive.removal_path && <RemovalForm action={archive.removal_path} kind="media" id={m.post_id} />}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                {Boolean(s.sponsors?.length) && (
                    <section className="space-y-2">
                        <h2 className="text-lg font-semibold">Sponsorlar</h2>
                        <ul className="flex flex-wrap gap-4">
                            {s.sponsors?.map((sp) => (
                                <li key={sp.id} className="space-y-1 text-center">
                                    {sp.has_logo && <img src={`${base}/sponsorlar/${sp.id}/logo`} alt={`${sp.name} logosu`} className="h-12" />}
                                    {sp.website_url ? <a className="underline" href={sp.website_url} rel="noopener noreferrer nofollow">{sp.name}</a> : <span>{sp.name}</span>}
                                    {archive.removal_path && <RemovalForm action={archive.removal_path} kind="sponsor" id={sp.id} />}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
                <section className="space-y-1 text-sm">
                    <h2 className="font-semibold">Aşama tarihleri</h2>
                    <dl>
                        {Object.entries(dates).map(([key, label]) => (
                            <div key={key} className="flex gap-2"><dt>{label}:</dt><dd>{format.format(new Date(s.event[key as keyof typeof dates]))}</dd></div>
                        ))}
                    </dl>
                </section>
            </div>
        </Shell>
    );
}
