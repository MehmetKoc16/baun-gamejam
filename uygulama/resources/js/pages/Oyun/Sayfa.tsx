import { Form, Link } from '@inertiajs/react';
import { dugmeSiniflari, Uyari } from '../../components/Arayuz';
import { kategoriAdlari } from '../../components/Etkinlik';
import { Errors, Shell } from '../../components/Kimlik';

type GameCredit = {
    user_id: number;
    public_name: string;
    role: string;
};

type GameAsset = {
    id: number;
    asset_type: string;
    position: number;
    original_filename: string;
    url: string;
};

type PublicGame = {
    event: { id: number; slug: string; name: string; event_year: number; status: string };
    time_zone: string;
    team_name: string;
    game_id: number;
    game_slug: string;
    published_at: string;
    version: {
        id: number;
        version_no: number;
        title: string;
        description: string;
        genre: string;
        engine: string;
        technologies: string[];
        repository_url: string;
        download_url: string;
        video_url: string;
        play_instructions: string;
        credits: GameCredit[];
        has_html5: boolean;
        html5_play_url: string;
        assets: GameAsset[];
    };
};

export default function Sayfa({
    game,
    vote,
}: {
    game: PublicGame;
    vote: { can_vote: boolean; already_voted: boolean };
}) {
    const cover = game.version.assets.find((a) => a.asset_type === 'cover');
    const screenshots = game.version.assets.filter((a) => a.asset_type === 'screenshot');
    const downloads = game.version.assets.filter((a) => a.asset_type === 'build' || a.asset_type === 'source');

    const v = game.version;
    const baglantilar = [
        { label: 'GitHub deposu', href: v.repository_url },
        { label: 'İndirme bağlantısı', href: v.download_url },
        { label: 'Tanıtım videosu', href: v.video_url },
    ].filter(({ href }) => href);

    return (
        <Shell
            variant="kamusal"
            zone="volkan"
            title={v.title}
            sekme={`${v.title} — ${game.event.name}`}
            description={<>{game.team_name}{v.genre && `, ${v.genre}`}</>}
            meta={<Link href={`/${game.event.status === 'archived' ? 'arsiv' : 'etkinlikler'}/${game.event.slug}`}>← {game.event.name}</Link>}
            actions={
                vote.can_vote ? (
                    <Form method="post" action={`/etkinlikler/${game.event.slug}/oyunlar/${game.game_slug}/oy`}>
                        {({ errors, processing }) => (
                            <div className="space-y-2">
                                <Errors errors={errors} />
                                <button className={dugmeSiniflari('birincil', 'lg', '', true)} disabled={processing}>
                                    Halkın favorisi olarak oy ver
                                </button>
                            </div>
                        )}
                    </Form>
                ) : undefined
            }
        >
            {vote.already_voted && <Uyari ton="bilgi">Bu etkinlikte zaten oy verdiniz.</Uyari>}

            {v.has_html5 && v.html5_play_url ? (
                <iframe
                    src={v.html5_play_url}
                    title={v.title}
                    sandbox="allow-scripts allow-pointer-lock"
                    referrerPolicy="no-referrer"
                    className="h-[420px] w-full rounded-2xl bg-black shadow-2xl sm:h-[600px]"
                />
            ) : (
                cover && <img src={cover.url} alt={`${v.title} kapak görseli`} className="max-h-[34rem] w-full rounded-2xl object-cover shadow-2xl" />
            )}

            <div className="grid gap-12 pt-8 lg:grid-cols-[1.7fr_1fr] lg:gap-16">
                <div className="min-w-0 space-y-10">
                    {v.play_instructions && (
                        <section className="space-y-2">
                            <h2 className="text-2xl">Nasıl oynanır</h2>
                            <p className="whitespace-pre-wrap text-lg leading-relaxed">{v.play_instructions}</p>
                        </section>
                    )}
                    {v.description && (
                        <section className="space-y-2">
                            <h2 className="text-2xl">Oyun hakkında</h2>
                            <p className="whitespace-pre-wrap leading-relaxed text-ikincil">{v.description}</p>
                        </section>
                    )}
                    {screenshots.length > 0 && (
                        <section className="space-y-4">
                            <h2 className="text-2xl">Ekran görüntüleri</h2>
                            <div className="grid gap-4 sm:grid-cols-2">
                                {screenshots.map((shot, i) => (
                                    <img
                                        key={shot.id}
                                        src={shot.url}
                                        alt={`${v.title} ekran görüntüsü ${shot.position}`}
                                        className={`w-full rounded-xl object-cover ${i === 0 ? 'sm:col-span-2' : ''}`}
                                    />
                                ))}
                            </div>
                        </section>
                    )}
                </div>

                <aside className="space-y-8">
                    {v.credits.length > 0 && (
                        <section>
                            <h2 className="text-lg">Yapanlar</h2>
                            <ul className="mt-2 divide-y divide-cizgi">
                                {v.credits.map((c) => (
                                    <li key={c.user_id} className="flex items-baseline justify-between gap-3 py-2.5">
                                        <span className="font-semibold">{c.public_name}</span>
                                        <span className="text-sm text-ikincil">{kategoriAdlari[c.role] ?? (c.role || 'Takım üyesi')}</span>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                    {(v.engine || v.technologies.length > 0) && (
                        <section className="space-y-1">
                            <h2 className="text-lg">Yapıldığı araçlar</h2>
                            <p className="wrap-anywhere">{[v.engine, ...v.technologies].filter(Boolean).join(', ')}</p>
                        </section>
                    )}
                    {(baglantilar.length > 0 || downloads.length > 0) && (
                        <section>
                            <h2 className="text-lg">Bağlantılar ve indirmeler</h2>
                            <ul className="mt-2 space-y-2.5">
                                {baglantilar.map(({ label, href }) => (
                                    <li key={label} className="break-all">
                                        <a className="font-semibold underline" href={href} target="_blank" rel="noreferrer">{label}</a>
                                        <span className="block text-sm text-ikincil">{href}</span>
                                    </li>
                                ))}
                                {downloads.map((d) => (
                                    <li key={d.id} className="break-all">
                                        <a className="font-semibold underline" href={d.url}>{d.asset_type === 'source' ? 'Kaynak kod arşivi' : 'Oyun paketi'}</a>
                                        <span className="block text-sm text-ikincil">{d.original_filename}</span>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    )}
                </aside>
            </div>
        </Shell>
    );
}
