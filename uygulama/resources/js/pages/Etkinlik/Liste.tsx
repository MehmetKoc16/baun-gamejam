import { Link } from '@inertiajs/react';
import { type PublicSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

export default function Liste({ events }: { events: PublicSummary[] | null }) {
    return (
        <Shell title="Etkinlikler">
            {events?.length ? (
                <ul className="divide-y divide-slate-200">
                    {events.map((event) => (
                        <li key={event.slug} className="flex justify-between gap-4 py-4">
                            <Link className="font-medium underline" href={'/etkinlikler/' + event.slug}>{event.name}</Link>
                            <span>{event.event_year}</span>
                        </li>
                    ))}
                </ul>
            ) : <p>Yayında etkinlik bulunmuyor.</p>}
        </Shell>
    );
}
