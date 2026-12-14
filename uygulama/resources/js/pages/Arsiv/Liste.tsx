import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti, Kart } from '../../components/Arayuz';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type ArchiveList = { query: string; year: number; years: number[] | null; rows: { slug: string; name: string; event_year: number; archived_at: string }[] };

export default function Liste({ archive }: { archive: ArchiveList }) {
    return (
        <Shell
            title="Etkinlik arşivi"
            description="Tamamlanmış Game Jam etkinliklerinin kalıcı kayıtları, oyunları ve sonuçları."
        >
            <Kart padding="sm">
                <form method="get" className="flex flex-wrap items-end gap-3" role="search" aria-label="Arşivde ara">
                    <label className="min-w-48 flex-1 space-y-1.5">
                        <span>Etkinlik adı</span>
                        <input className={inputClass} name="q" maxLength={100} defaultValue={archive.query} placeholder="Etkinlik ara..." />
                    </label>
                    <label className="w-full space-y-1.5 sm:w-36">
                        <span>Yıl</span>
                        <select className={inputClass} name="yil" defaultValue={archive.year || ''}>
                            <option value="">Tümü</option>
                            {archive.years?.map((y) => <option key={y} value={y}>{y}</option>)}
                        </select>
                    </label>
                    <button className={buttonClass} type="submit">Ara</button>
                </form>
            </Kart>

            {!archive.rows.length ? (
                <BosDurum
                    title="Arşivlenmiş etkinlik bulunamadı."
                    description="Arama filtresini temizleyip tüm yılları görüntüleyebilirsiniz."
                />
            ) : (
                <ul className="grid gap-3 sm:grid-cols-2">
                    {archive.rows.map((row) => (
                        <li key={row.slug}>
                            <Kart as="article" className="flex h-full flex-col justify-between gap-3 transition hover:border-cizgi-koyu">
                                <div className="flex items-start justify-between gap-3">
                                    <h2 className="font-baslik text-lg font-bold">
                                        <Link className="underline" href={`/arsiv/${row.slug}`}>
                                            {row.name}
                                        </Link>
                                    </h2>
                                    <DurumRozeti ton="bilgi" className="shrink-0 font-mono">
                                        {row.event_year}
                                    </DurumRozeti>
                                </div>
                                <div className="flex items-center justify-between border-t border-cizgi pt-2.5 text-xs text-ikincil">
                                    <span className="font-mono">/arsiv/{row.slug}</span>
                                    <Link className="font-semibold underline" href={`/arsiv/${row.slug}`}>
                                        Arşivi aç →
                                    </Link>
                                </div>
                            </Kart>
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
