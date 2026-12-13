import { Link } from '@inertiajs/react';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type ArchiveList = { query: string; year: number; years: number[] | null; rows: { slug: string; name: string; event_year: number; archived_at: string }[] };

export default function Liste({ archive }: { archive: ArchiveList }) {
    return (
        <Shell title="Etkinlik arşivi">
            <form method="get" className="flex flex-wrap items-end gap-3" role="search" aria-label="Arşivde ara">
                <label className="space-y-1">Etkinlik adı
                    <input className={inputClass} name="q" maxLength={100} defaultValue={archive.query} />
                </label>
                <label className="space-y-1">Yıl
                    <select className={inputClass} name="yil" defaultValue={archive.year || ''}>
                        <option value="">Tümü</option>
                        {archive.years?.map((y) => <option key={y} value={y}>{y}</option>)}
                    </select>
                </label>
                <button className={buttonClass} type="submit">Ara</button>
            </form>
            {!archive.rows.length && <p className="text-sm text-slate-600">Arşivlenmiş etkinlik bulunamadı.</p>}
            <ul className="space-y-2">
                {archive.rows.map((row) => (
                    <li key={row.slug}>
                        <Link className="underline" href={`/arsiv/${row.slug}`}>{row.event_year} · {row.name}</Link>
                    </li>
                ))}
            </ul>
        </Shell>
    );
}
