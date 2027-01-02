import { Form, Link } from '@inertiajs/react';
import { OyunRafi } from '../../components/Afis';
import { dugmeSiniflari } from '../../components/Arayuz';
import type { dates } from '../../components/Etkinlik';
import { kamusalInputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { Rota } from '../../components/Rota';
import { duzenBoyu, EtkinlikKarti, type VisualTheme } from '../../components/Tema';

type Sponsor = { id: number; name: string; level: string; website_url: string; has_logo: boolean };
type Snapshot = {
    event: { slug: string; name: string; event_year: number; description: string; location: string; rules: string } & Record<keyof typeof dates, string>;
    time_zone: string;
    theme: VisualTheme | null;
    jam_theme: { title: string; description: string } | null;
    organizers: string[] | null;
    instructors: string[] | null;
    assistant_instructors?: string[] | null;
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
type ArchivePage = { slug: string; archived_at: string; snapshot: Snapshot; covers: Record<string, string>; removal_path?: string };

function RemovalForm({ action, kind, id }: { action: string; kind: 'media' | 'sponsor'; id: number }) {
    return (
        <details className="text-sm">
            <summary className="cursor-pointer underline">Arşivden kaldır</summary>
            <Form action={action} method="post" className="mt-3 space-y-2.5">
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="kind" value={kind} />
                        <input type="hidden" name="item_id" value={id} />
                        <label className="block space-y-1">
                            <span>Gerekçe kodu</span>
                            <select className={kamusalInputClass} name="reason_code" required defaultValue="">
                                <option value="" disabled>Seçin</option>
                                <option value="kisisel_veri">Kişisel veri</option>
                                <option value="yayin_izni">Yayın izni</option>
                                <option value="diger">Diğer</option>
                            </select>
                        </label>
                        <label className="block space-y-1">
                            <span>Gerekçe</span>
                            <textarea className={kamusalInputClass} name="reason" required maxLength={500} />
                        </label>
                        {Object.values(errors).map((error, i) => (
                            <p key={i} role="alert" className="text-xs font-medium text-hata">
                                {error}
                            </p>
                        ))}
                        <OnayDugmesi disabled={processing} className={dugmeSiniflari('tehlike', 'sm', '', true)} baslik="Arşivden kaldırılsın mı?" aciklama="İçerik herkese açık arşivden kalkar. Kaldırma geri alınamaz." onayMetni="Kaldır">Kaldır</OnayDugmesi>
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
            <h2 className="text-lg">{title}</h2>
            <p className="wrap-anywhere">{names.join(', ')}</p>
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
    const oyunlar = (s.teams ?? []).flatMap((t) => (t.game_slug && t.game_title ? [{ slug: t.game_slug, title: t.game_title, takim: t.name }] : []));
    const oyunsuzTakimlar = (s.teams ?? []).filter((t) => !t.game_slug).map((t) => t.name);
    const sayilar = [
        { label: 'başvuru', value: s.stats.applications },
        { label: 'katılımcı', value: s.stats.participants },
        { label: 'takım', value: s.stats.teams },
        { label: 'oyun', value: s.stats.games },
    ];

    return (
        <Shell
            variant="kamusal"
            zone="kale"
            boy={duzenBoyu(theme)}
            tema={theme}
            gorsel={theme?.has_cover ? `${base}/gorsel/kapak` : undefined}
            title={s.event.name}
            sekme={`${s.event.name} (Arşiv)`}
            meta={<Link href="/arsiv">← Tüm arşiv</Link>}
            description={
                s.jam_theme ? (
                    <p>Tema: <strong>{s.jam_theme.title}</strong>. {s.jam_theme.description}</p>
                ) : (
                    s.event.description.length <= 240 && s.event.description
                )
            }
            tasan={oyunlar.length > 0}
        >
            {oyunlar.length > 0 && (
                <section aria-label="Oyunlar ve ödüller">
                    <OyunRafi slug={s.event.slug} oyunlar={oyunlar} oduller={s.results_published ? (s.awards ?? []) : []} kapaklar={archive.covers} />
                </section>
            )}

            <dl className="flex flex-wrap gap-x-8 gap-y-4 pt-4 sm:gap-x-14">
                {sayilar.map(({ label, value }) => (
                    <div key={label} className="flex flex-col-reverse">
                        <dt className="text-ikincil">{label}</dt>
                        <dd className="font-baslik text-[2.6rem] font-bold leading-tight">{value}</dd>
                    </div>
                ))}
            </dl>

            <section className="space-y-7 pt-8">
                <h2 className="text-2xl">Rota</h2>
                <Rota tarihler={s.event} timeZone={s.time_zone} yil />
            </section>

            <div className="grid gap-12 pt-10 lg:grid-cols-[1.7fr_1fr] lg:gap-16">
                <div className="min-w-0 space-y-12">
                    {Boolean(s.media?.length) && (
                        <section className="space-y-4">
                            <h2 className="text-2xl">Etkinlikten kareler</h2>
                            <ul className="grid gap-x-5 gap-y-7 sm:grid-cols-2">
                                {s.media?.map((m, i) => (
                                    <li key={m.post_id} className={`space-y-2 ${i === 0 && m.kind === 'image' ? 'sm:col-span-2' : ''}`}>
                                        {m.kind === 'image' ? (
                                            <img
                                                src={`/etkinlikler/${s.event.slug}/medya/${m.post_id}/${i === 0 ? 'gorsel' : 'kucuk'}`}
                                                alt={m.caption || 'Etkinlik fotoğrafı'}
                                                className={`w-full rounded-xl object-cover ${i === 0 ? 'aspect-[16/9]' : 'aspect-[4/3]'}`}
                                                loading="lazy"
                                            />
                                        ) : (
                                            m.link_url && <a className="underline" href={m.link_url} rel="noopener noreferrer nofollow">Bağlantı</a>
                                        )}
                                        {m.caption && <p className="text-ikincil">{m.caption}</p>}
                                        {archive.removal_path && <RemovalForm action={archive.removal_path} kind="media" id={m.post_id} />}
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                    {Boolean(s.program?.length) && (
                        <section>
                            <h2 className="text-2xl">Eğitim programı</h2>
                            <ul className="mt-2 divide-y divide-cizgi">
                                {s.program?.map((p, i) => (
                                    <li key={i} className="py-4">
                                        <p className="font-semibold">{p.title}</p>
                                        <p className="text-sm text-ikincil">
                                            {format.format(new Date(p.starts_at))}
                                            {p.location && ` · ${p.location}`}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                    {Boolean(s.sponsors?.length) && (
                        <section className="space-y-4">
                            <h2 className="text-2xl">Sponsorlar</h2>
                            <ul className="flex flex-wrap gap-x-10 gap-y-6">
                                {s.sponsors?.map((sp) => {
                                    const icerik = sp.has_logo ? (
                                        <img src={`${base}/sponsorlar/${sp.id}/logo`} alt={sp.name} className="h-16 max-w-56 rounded-md bg-white object-contain p-1" />
                                    ) : (
                                        sp.name
                                    );
                                    return (
                                        <li key={sp.id} className="space-y-2 text-lg font-semibold">
                                            {sp.website_url ? <a className="inline-block" href={sp.website_url} rel="noopener noreferrer nofollow">{icerik}</a> : icerik}
                                            {archive.removal_path && <RemovalForm action={archive.removal_path} kind="sponsor" id={sp.id} />}
                                        </li>
                                    );
                                })}
                            </ul>
                        </section>
                    )}
                </div>

                <EtkinlikKarti theme={theme} imageBase={`${base}/gorsel`} name={s.event.name}>
                    {s.event.description && (s.jam_theme || s.event.description.length > 240) && (
                        <p className="whitespace-pre-wrap wrap-anywhere leading-relaxed">{s.event.description}</p>
                    )}
                    <Names title="Yer" names={s.event.location ? [s.event.location] : null} />
                    <Names title="Organizatörler" names={s.organizers} />
                    <Names title="Eğitmenler" names={s.instructors} />
                    <Names title="Yardımcı eğitmenler" names={s.assistant_instructors ?? null} />
                    <Names title="Jüri" names={s.judges} />
                    <Names title="Oyunu yayınlanmayan takımlar" names={oyunsuzTakimlar} />
                    <Names title="Katılımcılar" names={s.participant_names ?? null} />
                    {s.stats.participants > (s.participant_names?.length ?? 0) && (
                        <p className="text-sm">
                            {s.stats.participants} katılımcıdan {s.participant_names?.length ?? 0} kişi adının görünmesine izin verdi.
                        </p>
                    )}
                </EtkinlikKarti>
            </div>
        </Shell>
    );
}
