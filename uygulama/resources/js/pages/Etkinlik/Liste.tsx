import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti, Kart } from '../../components/Arayuz';
import { type PublicSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

export default function Liste({ events }: { events: PublicSummary[] | null }) {
    return (
        <Shell
            title="Etkinlikler"
            description="Yayındaki Game Jam etkinlikleri, başvuru takvimleri ve oyun sayfaları."
        >
            {events?.length ? (
                <ul className="grid gap-3 sm:grid-cols-2">
                    {events.map((event) => (
                        <li key={event.slug}>
                            <Kart as="article" className="flex h-full flex-col justify-between gap-4 transition hover:border-cizgi-koyu">
                                <div className="flex items-start justify-between gap-3">
                                    <h2 className="font-baslik text-lg font-bold text-murekkep">
                                        <Link className="underline decoration-cizgi-koyu hover:decoration-vurgu-koyu" href={'/etkinlikler/' + event.slug}>
                                            {event.name}
                                        </Link>
                                    </h2>
                                    <DurumRozeti ton="bilgi" className="shrink-0 font-mono">
                                        {event.event_year}
                                    </DurumRozeti>
                                </div>
                                <div className="flex items-center justify-between border-t border-cizgi pt-3 text-sm">
                                    <span className="font-mono text-xs text-ikincil">/{event.slug}</span>
                                    <Link className="font-semibold underline" href={'/etkinlikler/' + event.slug}>
                                        Etkinliğe git →
                                    </Link>
                                </div>
                            </Kart>
                        </li>
                    ))}
                </ul>
            ) : (
                <BosDurum
                    title="Yayında etkinlik bulunmuyor."
                    description="Yeni etkinlikler yayınlandığında burada listelenecektir."
                />
            )}
        </Shell>
    );
}
