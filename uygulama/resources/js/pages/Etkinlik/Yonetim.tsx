import { Link, usePage } from '@inertiajs/react';
import { management, statuses, type EventSummary } from '../../components/Etkinlik';
import { buttonClass, Shell } from '../../components/Kimlik';

export default function Yonetim({ events }: { events: EventSummary[] | null }) {
    const admin = usePage<{ user: { is_system_admin: boolean } }>().props.user.is_system_admin;
    return (
        <Shell title="Etkinlik yönetimi">
            {admin && <Link className={buttonClass} href={management + '/yeni'}>Etkinlik oluştur</Link>}
            {events?.length ? (
                <ul className="divide-y divide-slate-200">
                    {events.map((event) => (
                        <li key={event.id} className="flex flex-wrap items-center justify-between gap-3 py-4">
                            <Link className="font-medium underline" href={management + '/' + event.id}>{event.name}</Link>
                            <span>{event.event_year} · {statuses[event.status]}</span>
                        </li>
                    ))}
                </ul>
            ) : <p>Yönetebildiğiniz etkinlik bulunmuyor.</p>}
        </Shell>
    );
}
