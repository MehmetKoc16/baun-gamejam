import { Form, Link } from '@inertiajs/react';
import { buttonClass, Errors, Shell } from '../../components/Kimlik';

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
    event: { id: number; slug: string; name: string; event_year: number };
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

export default function Sayfa({ game, vote }: {
    game: PublicGame; vote: { can_vote: boolean; already_voted: boolean };
}) {
    const cover = game.version.assets.find((a) => a.asset_type === 'cover');
    const screenshots = game.version.assets.filter((a) => a.asset_type === 'screenshot');
    const downloads = game.version.assets.filter((a) => a.asset_type === 'build' || a.asset_type === 'source');

    return (
        <Shell title={`${game.version.title} — ${game.event.name}`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${game.event.slug}`}>{game.event.name}</Link>
                <span className="text-slate-600">Takım: {game.team_name}</span>
                {game.version.genre && <span className="text-slate-600">Tür: {game.version.genre}</span>}
                {game.version.engine && <span className="text-slate-600">Motor: {game.version.engine}</span>}
            </div>
            {vote.already_voted && <p className="text-sm">Bu etkinlikte zaten oy verdiniz.</p>}
            {vote.can_vote && (
                <Form method="post" action={`/etkinlikler/${game.event.slug}/oyunlar/${game.game_slug}/oy`}>
                    {({ errors, processing }) => <>
                        <Errors errors={errors} />
                        <button className={buttonClass} disabled={processing}>Halkın favorisi olarak oy ver</button>
                    </>}
                </Form>
            )}

            {cover && (
                <img src={cover.url} alt={`${game.version.title} kapak görseli`} className="max-h-80 w-full rounded border border-slate-300 object-cover" />
            )}

            {game.version.has_html5 && game.version.html5_play_url && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Tarayıcıda oyna</h2>
                    <iframe
                        src={game.version.html5_play_url}
                        title={game.version.title}
                        sandbox="allow-scripts allow-pointer-lock"
                        referrerPolicy="no-referrer"
                        className="h-[540px] w-full rounded border border-slate-300 bg-black"
                    />
                </section>
            )}

            {game.version.description && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Oyun hakkında</h2>
                    <p className="whitespace-pre-wrap">{game.version.description}</p>
                </section>
            )}

            {game.version.play_instructions && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Oynanış talimatları</h2>
                    <p className="whitespace-pre-wrap text-sm">{game.version.play_instructions}</p>
                </section>
            )}

            {game.version.technologies.length > 0 && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Teknolojiler</h2>
                    <div className="flex flex-wrap gap-2">
                        {game.version.technologies.map((tech) => (
                            <span key={tech} className="rounded bg-slate-200 px-2 py-1 text-xs">{tech}</span>
                        ))}
                    </div>
                </section>
            )}

            {(game.version.repository_url || game.version.download_url || game.version.video_url || downloads.length > 0) && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Bağlantılar ve indirmeler</h2>
                    <ul className="space-y-1 text-sm">
                        {game.version.repository_url && (
                            <li>GitHub deposu: <a className="underline" href={game.version.repository_url} target="_blank" rel="noreferrer">{game.version.repository_url}</a></li>
                        )}
                        {game.version.download_url && (
                            <li>İndirme bağlantısı: <a className="underline" href={game.version.download_url} target="_blank" rel="noreferrer">{game.version.download_url}</a></li>
                        )}
                        {game.version.video_url && (
                            <li>Tanıtım videosu: <a className="underline" href={game.version.video_url} target="_blank" rel="noreferrer">{game.version.video_url}</a></li>
                        )}
                        {downloads.map((d) => (
                            <li key={d.id}>
                                <a className="underline" href={d.url}>{d.asset_type === 'source' ? 'Kaynak kod arşivi' : 'Oyun paketi'} ({d.original_filename || 'indir'})</a>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            {screenshots.length > 0 && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Ekran görüntüleri</h2>
                    <div className="grid gap-3 sm:grid-cols-2">
                        {screenshots.map((shot) => (
                            <img key={shot.id} src={shot.url} alt={`${game.version.title} ekran görüntüsü ${shot.position}`} className="w-full rounded border border-slate-300 object-cover" />
                        ))}
                    </div>
                </section>
            )}

            {game.version.credits.length > 0 && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Geliştirici ekip</h2>
                    <ul className="divide-y divide-slate-200 text-sm">
                        {game.version.credits.map((c) => (
                            <li key={c.user_id} className="flex items-center justify-between py-2">
                                <span className="font-medium">{c.public_name}</span>
                                <span className="text-slate-600">{c.role || 'Takım üyesi'}</span>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </Shell>
    );
}
