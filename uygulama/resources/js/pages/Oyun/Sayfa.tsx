import { Form, Link } from '@inertiajs/react';
import { DurumRozeti, Kart, Uyari } from '../../components/Arayuz';
import { Errors, kamusalButtonClass, Shell } from '../../components/Kimlik';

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

    return (
        <Shell
            variant="kamusal"
            zone="volkan"
            zoneLabel="Volkan · Oyun"
            title={`${game.version.title} — ${game.event.name}`}
            meta={
                <>
                    <Link className="text-altin underline hover:text-gece-murekkep" href={`/${game.event.status === 'archived' ? 'arsiv' : 'etkinlikler'}/${game.event.slug}`}>
                        ← {game.event.name}
                    </Link>
                    <span>·</span>
                    <span>Takım: {game.team_name}</span>
                    {game.version.genre && (
                        <>
                            <span>·</span>
                            <span>{game.version.genre}</span>
                        </>
                    )}
                    {game.version.engine && (
                        <>
                            <span>·</span>
                            <span className="font-mono text-altin">{game.version.engine}</span>
                        </>
                    )}
                </>
            }
            actions={
                vote.can_vote ? (
                    <Form method="post" action={`/etkinlikler/${game.event.slug}/oyunlar/${game.game_slug}/oy`}>
                        {({ errors, processing }) => (
                            <div className="space-y-2">
                                <Errors errors={errors} />
                                <button className={kamusalButtonClass} disabled={processing}>
                                    Halkın favorisi olarak oy ver
                                </button>
                            </div>
                        )}
                    </Form>
                ) : undefined
            }
        >
            <div className="flex flex-wrap items-center gap-2 text-sm">
                <DurumRozeti ton="bilgi">Takım: {game.team_name}</DurumRozeti>
                {game.version.genre && <DurumRozeti ton="notr">Tür: {game.version.genre}</DurumRozeti>}
                {game.version.engine && (
                    <DurumRozeti ton="altin" className="font-mono">
                        Motor: {game.version.engine}
                    </DurumRozeti>
                )}
            </div>

            {vote.already_voted && <Uyari ton="bilgi">Bu etkinlikte zaten oy verdiniz.</Uyari>}

            {cover && !game.version.html5_play_url && (
                <div className="overflow-hidden rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart">
                    <img
                        src={cover.url}
                        alt={`${game.version.title} kapak görseli`}
                        className="max-h-[26rem] w-full object-cover"
                    />
                </div>
            )}

            {game.version.has_html5 && game.version.html5_play_url && (
                <section className="overflow-hidden rounded-2xl border border-[rgba(var(--murekkep-rgb),0.2)] bg-black shadow-2xl">
                    <div className="flex items-center justify-between border-b border-[rgba(var(--murekkep-rgb),0.14)] bg-gece-kart px-5 py-3">
                        <h2 className="font-baslik text-base font-bold text-gece-murekkep">Tarayıcıda oyna</h2>
                        <span className="rounded-full border border-vurgu/40 bg-vurgu/15 px-2.5 py-0.5 font-mono text-xs font-medium text-vurgu">
                            HTML5
                        </span>
                    </div>
                    <iframe
                        src={game.version.html5_play_url}
                        title={game.version.title}
                        sandbox="allow-scripts allow-pointer-lock"
                        referrerPolicy="no-referrer"
                        className="h-[420px] w-full bg-black sm:h-[540px]"
                    />
                </section>
            )}

            <div className="grid gap-6 lg:grid-cols-3">
                <div className="space-y-6 lg:col-span-2">
                    {game.version.description && (
                        <Kart className="space-y-3" padding="lg">
                            <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Oyun hakkında</h2>
                            <p className="whitespace-pre-wrap leading-relaxed text-[rgba(var(--murekkep-rgb),0.88)]">
                                {game.version.description}
                            </p>
                        </Kart>
                    )}

                    {game.version.play_instructions && (
                        <Kart className="space-y-3" padding="lg">
                            <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Oynanış talimatları</h2>
                            <p className="whitespace-pre-wrap text-sm leading-relaxed text-[rgba(var(--murekkep-rgb),0.86)]">
                                {game.version.play_instructions}
                            </p>
                        </Kart>
                    )}

                    {screenshots.length > 0 && (
                        <Kart className="space-y-4" padding="lg">
                            <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Ekran görüntüleri</h2>
                            <div className="grid gap-3.5 sm:grid-cols-2">
                                {screenshots.map((shot) => (
                                    <img
                                        key={shot.id}
                                        src={shot.url}
                                        alt={`${game.version.title} ekran görüntüsü ${shot.position}`}
                                        className="w-full rounded-lg border border-[rgba(var(--murekkep-rgb),0.14)] object-cover"
                                    />
                                ))}
                            </div>
                        </Kart>
                    )}
                </div>

                <div className="space-y-6">
                    {game.version.technologies.length > 0 && (
                        <Kart className="space-y-3">
                            <h2 className="font-baslik text-base font-bold text-gece-murekkep">Teknolojiler</h2>
                            <div className="flex flex-wrap gap-2">
                                {game.version.technologies.map((tech) => (
                                    <span
                                        key={tech}
                                        className="rounded-md border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey px-2.5 py-1 font-mono text-xs text-gece-murekkep"
                                    >
                                        {tech}
                                    </span>
                                ))}
                            </div>
                        </Kart>
                    )}

                    {(game.version.repository_url || game.version.download_url || game.version.video_url || downloads.length > 0) && (
                        <Kart className="space-y-3">
                            <h2 className="font-baslik text-base font-bold text-gece-murekkep">Bağlantılar ve indirmeler</h2>
                            <ul className="space-y-3 text-sm">
                                {game.version.repository_url && (
                                    <li className="break-all">
                                        <span className="block text-xs text-[rgba(var(--murekkep-rgb),0.72)]">GitHub deposu</span>
                                        <a
                                            className="font-medium text-altin underline hover:text-gece-murekkep"
                                            href={game.version.repository_url}
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            {game.version.repository_url}
                                        </a>
                                    </li>
                                )}
                                {game.version.download_url && (
                                    <li className="break-all">
                                        <span className="block text-xs text-[rgba(var(--murekkep-rgb),0.72)]">İndirme bağlantısı</span>
                                        <a
                                            className="font-medium text-altin underline hover:text-gece-murekkep"
                                            href={game.version.download_url}
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            {game.version.download_url}
                                        </a>
                                    </li>
                                )}
                                {game.version.video_url && (
                                    <li className="break-all">
                                        <span className="block text-xs text-[rgba(var(--murekkep-rgb),0.72)]">Tanıtım videosu</span>
                                        <a
                                            className="font-medium text-altin underline hover:text-gece-murekkep"
                                            href={game.version.video_url}
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            {game.version.video_url}
                                        </a>
                                    </li>
                                )}
                                {downloads.map((d) => (
                                    <li key={d.id}>
                                        <a className="font-medium text-altin underline hover:text-gece-murekkep" href={d.url}>
                                            {d.asset_type === 'source' ? 'Kaynak kod arşivi' : 'Oyun paketi'} ({d.original_filename || 'indir'})
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        </Kart>
                    )}

                    {game.version.credits.length > 0 && (
                        <Kart className="space-y-3">
                            <h2 className="font-baslik text-base font-bold text-gece-murekkep">Geliştirici ekip</h2>
                            <ul className="divide-y divide-[rgba(var(--murekkep-rgb),0.12)] text-sm">
                                {game.version.credits.map((c) => (
                                    <li key={c.user_id} className="flex items-center justify-between gap-2 py-2.5 first:pt-0 last:pb-0">
                                        <span className="font-medium text-gece-murekkep">{c.public_name}</span>
                                        <span className="text-xs text-[rgba(var(--murekkep-rgb),0.74)]">{c.role || 'Takım üyesi'}</span>
                                    </li>
                                ))}
                            </ul>
                        </Kart>
                    )}
                </div>
            </div>
        </Shell>
    );
}
