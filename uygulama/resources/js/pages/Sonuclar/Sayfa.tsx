import { Link } from '@inertiajs/react';
import { Shell } from '../../components/Kimlik';

type Award = { award_key: string; title: string; placement: number; game_slug: string; game_title: string };

export default function Sayfa({ page }: { page: {
    event: { slug: string; name: string }; awards: Award[]; games: { slug: string; title: string }[];
} }) {
    const base = `/etkinlikler/${page.event.slug}`;
    return <Shell title={`Sonuçlar · ${page.event.name}`}>
        <Link className="underline" href={base}>{page.event.name}</Link>
        <section className="space-y-3">
            <h2 className="text-lg font-semibold">Ödüller</h2>
            {page.awards.length ? <ul className="divide-y divide-slate-200">
                {page.awards.map((award) => <li key={`${award.award_key}:${award.placement}`} className="py-3">
                    <span className="font-semibold">{award.title} · {award.placement}. sıra</span>{' '}
                    <Link className="underline" href={`${base}/oyunlar/${award.game_slug}`}>{award.game_title}</Link>
                </li>)}
            </ul> : <p>Açıklanan ödül bulunmuyor.</p>}
        </section>
        <section className="space-y-3">
            <h2 className="text-lg font-semibold">Yayınlanan oyunlar</h2>
            {page.games.length ? <ul className="space-y-2">
                {page.games.map((game) => <li key={game.slug}><Link className="underline" href={`${base}/oyunlar/${game.slug}`}>{game.title}</Link></li>)}
            </ul> : <p>Yayınlanan oyun bulunmuyor.</p>}
        </section>
    </Shell>;
}
