import { Link, usePage } from '@inertiajs/react';
import { BosDurum, dugmeSiniflari, DurumRozeti, durumTonu, Kart } from '../../components/Arayuz';
import { management, statuses, type EventSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

export default function Yonetim({ events }: { events: EventSummary[] | null }) {
    const admin = usePage<{ user: { is_system_admin: boolean } }>().props.user.is_system_admin;
    return (
        <Shell
            title="Etkinlik yönetimi"
            description="Yetkili olduğunuz etkinliklerin yönetim panellerine buradan erişebilirsiniz."
            actions={
                admin && (
                    <Link className={dugmeSiniflari('birincil')} href={management + '/yeni'}>
                        Etkinlik oluştur
                    </Link>
                )
            }
        >
            {events?.length ? (
                <Kart padding="none">
                    <ul className="divide-y divide-cizgi">
                        {events.map((event) => (
                            <li key={event.id} className="flex flex-wrap items-center justify-between gap-3 px-5 py-4 transition hover:bg-zemin/40">
                                <div className="min-w-0 space-y-0.5">
                                    <Link className="font-baslik text-base font-bold underline" href={management + '/' + event.id}>
                                        {event.name}
                                    </Link>
                                    <p className="font-mono text-xs text-ikincil">/{event.slug}</p>
                                </div>
                                <div className="flex items-center gap-2.5">
                                    <span className="font-mono text-sm text-ikincil">{event.event_year}</span>
                                    <DurumRozeti ton={durumTonu(event.status)}>{statuses[event.status]}</DurumRozeti>
                                </div>
                            </li>
                        ))}
                    </ul>
                </Kart>
            ) : (
                <BosDurum title="Yönetebildiğiniz etkinlik bulunmuyor." />
            )}
        </Shell>
    );
}
