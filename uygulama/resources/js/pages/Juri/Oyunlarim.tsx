import { Link } from '@inertiajs/react';
import { Shell } from '../../components/Kimlik';

const states: Record<string, string> = { assigned: 'Atanmış', draft: 'Taslak', approved: 'Onaylı' };

export default function Oyunlarim({ event_name, slug, games }: {
    event_name: string; slug: string; games: { id: number; title: string; status: string }[];
}) {
    const base = `/etkinlikler/${slug}`;
    return <Shell title={`Jüri oyunlarım · ${event_name}`}>
        <Link className="underline" href={base}>{event_name}</Link>
        {games.length ? <ul className="divide-y divide-slate-200">
            {games.map((game) => <li className="flex justify-between gap-3 py-3" key={game.id}>
                <Link className="underline" href={`${base}/juri/oyunlar/${game.id}`}>{game.title}</Link>
                <span className="text-sm">{states[game.status]}</span>
            </li>)}
        </ul> : <p>Atanmış oyun bulunmuyor.</p>}
    </Shell>;
}
