import { Link } from '@inertiajs/react';
import { BosDurum, dugmeSiniflari, DurumRozeti } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';

const states = {
    assigned: { label: 'Başlanmadı', ton: 'notr', eylem: 'Değerlendir' },
    draft: { label: 'Taslak', ton: 'uyari', eylem: 'Devam et' },
    approved: { label: 'Tamamlandı', ton: 'basari', eylem: 'Puanıma bak' },
} as const;

export default function Oyunlarim({ event_name, slug, games }: {
    event_name: string; slug: string; games: { id: number; title: string; status: keyof typeof states }[];
}) {
    const base = `/etkinlikler/${slug}`;
    const biten = games.filter((game) => game.status === 'approved').length;
    return (
        <Shell title="Oyunlarım" meta={<Link className="underline" href={base}>{event_name}</Link>}>
            {games.length === 0 ? (
                <BosDurum title="Size atanmış oyun yok." description="Organizatör atama yaptığında oyunlar burada listelenir." />
            ) : (
                <>
                    <div className="space-y-2">
                        <p className="text-lg"><strong>{games.length}</strong> oyundan <strong>{biten}</strong> tanesini tamamladınız.</p>
                        <progress className="ilerleme" value={biten} max={games.length} aria-label="Tamamlanan değerlendirmeler" />
                    </div>
                    <ul className="divide-y divide-cizgi rounded-lg border border-cizgi bg-kart">
                        {games.map((game) => {
                            const durum = states[game.status];
                            return (
                                <li className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-4 sm:px-5" key={game.id}>
                                    <span className="min-w-40 flex-1 font-baslik text-lg font-semibold">{game.title}</span>
                                    <DurumRozeti ton={durum.ton}>{durum.label}</DurumRozeti>
                                    <Link className={dugmeSiniflari(game.status === 'approved' ? 'ikincil' : 'birincil', 'sm', 'min-w-32')}
                                        aria-label={`${durum.eylem}: ${game.title}`} href={`${base}/juri/oyunlar/${game.id}`}>
                                        {durum.eylem}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </>
            )}
        </Shell>
    );
}
