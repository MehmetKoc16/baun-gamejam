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
            variant="kamusal"
            zone="kale"
            zoneLabel="Kale · Sonuçlar"
            title={`Sonuçlar · ${page.event.name}`}
            description="Etkinlikte ödül kazanan yapımlar ve yayınlanan tüm oyunlar."
            meta={
                <Link className="text-altin underline hover:text-gece-murekkep" href={base}>
                    ← {page.event.name}
                </Link>
            }
        >
            <Kart className="space-y-5" padding="lg">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <h2 className="font-baslik text-2xl font-bold text-gece-murekkep">Ödüller</h2>
                    {page.awards.length > 0 && (
                        <span className="font-mono text-xs text-[rgba(var(--murekkep-rgb),0.74)]">{page.awards.length} ödül</span>
                    )}
                </div>
                {page.awards.length ? (
                    <ul className="grid gap-3.5 sm:grid-cols-2">
                        {page.awards.map((award) => (
                            <li key={`${award.award_key}:${award.placement}`} className="min-w-0">
                                <Link
                                    href={`${base}/oyunlar/${award.game_slug}`}
                                    className={`group flex h-full flex-col justify-between gap-4 rounded-xl border p-5 no-underline transition hover:-translate-y-0.5 ${
                                        award.placement === 1
                                            ? 'border-altin/45 bg-altin/[0.07] text-gece-murekkep hover:border-altin'
                                            : 'border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey/70 text-gece-murekkep hover:border-vurgu/60'
                                    }`}
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <DurumRozeti ton={award.placement === 1 ? 'altin' : 'vurgu'} className="font-mono">
                                            {award.placement}. sıra
                                        </DurumRozeti>
                                        <span className="text-xs font-medium text-[rgba(var(--murekkep-rgb),0.74)]">{award.title}</span>
                                    </div>
                                    <div className="flex items-end justify-between gap-3">
                                        <span className="font-baslik text-xl font-bold text-gece-murekkep group-hover:text-gece-murekkep">
                                            {award.game_title}
                                        </span>
                                        <span
                                            aria-hidden="true"
                                            className="text-base font-semibold text-altin transition-transform group-hover:translate-x-1"
                                        >
                                            →
                                        </span>
                                    </div>
                                </Link>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <BosDurum title="Açıklanan ödül bulunmuyor." />
                )}
            </Kart>

            <Kart className="space-y-5" padding="lg">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <h2 className="font-baslik text-2xl font-bold text-gece-murekkep">Yayınlanan oyunlar</h2>
                    {page.games.length > 0 && (
                        <span className="font-mono text-xs text-[rgba(var(--murekkep-rgb),0.74)]">{page.games.length} oyun</span>
                    )}
                </div>
                {page.games.length ? (
                    <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {page.games.map((game, index) => (
                            <li key={game.slug} className="min-w-0">
                                <Link
                                    className="group flex min-h-20 items-center justify-between gap-3 rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey/70 px-5 py-4 text-gece-murekkep no-underline transition hover:-translate-y-0.5 hover:border-vurgu/60 hover:bg-gece-yuzey-acik hover:text-gece-murekkep"
                                    href={`${base}/oyunlar/${game.slug}`}
                                >
                                    <div className="min-w-0 space-y-1">
                                        <span className="block font-mono text-[11px] uppercase tracking-wider text-altin/90">
                                            Oyun {String(index + 1).padStart(2, '0')}
                                        </span>
                                        <span className="block truncate font-baslik text-lg font-bold">{game.title}</span>
                                    </div>
                                    <span
                                        aria-hidden="true"
                                        className="shrink-0 font-semibold text-vurgu transition-transform group-hover:translate-x-1"
                                    >
                                        →
                                    </span>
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
