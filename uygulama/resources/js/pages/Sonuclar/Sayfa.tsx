import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti, Kart } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';

type Award = { award_key: string; title: string; placement: number; game_slug: string; game_title: string };

export default function Sayfa({
    page,
}: {
    page: {
        event: { slug: string; name: string };
        awards: Award[];
        games: { slug: string; title: string }[];
    };
}) {
    const base = `/etkinlikler/${page.event.slug}`;
    return (
        <Shell
            title={`Sonuçlar · ${page.event.name}`}
            meta={
                <Link className="text-gece-ikincil underline hover:text-white" href={base}>
                    ← {page.event.name}
                </Link>
            }
        >
            <Kart className="space-y-4">
                <h2 className="font-baslik text-lg font-bold">Ödüller</h2>
                {page.awards.length ? (
                    <ul className="divide-y divide-cizgi">
                        {page.awards.map((award) => (
                            <li
                                key={`${award.award_key}:${award.placement}`}
                                className="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
                            >
                                <div className="flex flex-wrap items-center gap-2.5">
                                    <DurumRozeti ton={award.placement === 1 ? 'altin' : 'vurgu'} className="font-mono">
                                        {award.placement}. sıra
                                    </DurumRozeti>
                                    <span className="font-semibold text-murekkep">{award.title}</span>
                                </div>
                                <Link className="font-semibold underline" href={`${base}/oyunlar/${award.game_slug}`}>
                                    {award.game_title} →
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <BosDurum title="Açıklanan ödül bulunmuyor." />
                )}
            </Kart>

            <Kart className="space-y-4">
                <h2 className="font-baslik text-lg font-bold">Yayınlanan oyunlar</h2>
                {page.games.length ? (
                    <ul className="grid gap-3 sm:grid-cols-2 md:grid-cols-3">
                        {page.games.map((game) => (
                            <li key={game.slug}>
                                <Link
                                    className="flex min-h-12 items-center justify-between gap-2 rounded-md border border-cizgi bg-zemin/40 px-4 py-3 font-medium text-murekkep transition hover:border-vurgu-koyu/50 hover:bg-vurgu-acik hover:text-vurgu-koyu"
                                    href={`${base}/oyunlar/${game.slug}`}
                                >
                                    <span>{game.title}</span>
                                    <span aria-hidden="true">→</span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <BosDurum title="Yayınlanan oyun bulunmuyor." />
                )}
            </Kart>
        </Shell>
    );
}
