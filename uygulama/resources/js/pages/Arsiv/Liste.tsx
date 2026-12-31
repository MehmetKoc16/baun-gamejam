import { Link } from '@inertiajs/react';
import { Afis } from '../../components/Afis';
import { BosDurum, dugmeSiniflari } from '../../components/Arayuz';
import { kamusalButtonClass, kamusalInputClass, Shell } from '../../components/Kimlik';

type ArchiveRow = { slug: string; name: string; event_year: number; archived_at: string };
type ArchiveList = { query: string; year: number; years: number[] | null; rows: ArchiveRow[] };

function formatArchiveDate(iso: string): string {
    if (!iso) return '';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium' }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Liste({ archive }: { archive: ArchiveList }) {
    const groupsMap = new Map<number, ArchiveRow[]>();
    for (const row of archive.rows) {
        const list = groupsMap.get(row.event_year);
        if (list) list.push(row);
        else groupsMap.set(row.event_year, [row]);
    }
    const yearGroups = Array.from(groupsMap.entries()).sort((a, b) => b[0] - a[0]);
    const hasFilter = Boolean(archive.query || archive.year);

    return (
        <Shell
            variant="kamusal"
            zone="kale"
            title="Etkinlik arşivi"
            description="Biten etkinlikler, yapılan oyunlar ve kazananlar."
        >
            <form method="get" className="flex max-w-3xl flex-wrap items-end gap-3.5" role="search" aria-label="Arşivde ara">
                <label className="min-w-48 flex-1 space-y-1.5">
                    <span className="text-sm font-medium">
                        Etkinlik adı
                    </span>
                    <input
                        className={kamusalInputClass}
                        name="q"
                        maxLength={100}
                        defaultValue={archive.query}
                        placeholder="Etkinlik ara..."
                    />
                </label>
                <label className="w-full space-y-1.5 sm:w-40">
                    <span className="text-sm font-medium">
                        Yıl
                    </span>
                    <select className={kamusalInputClass} name="yil" defaultValue={archive.year || ''}>
                        <option value="">Tümü</option>
                        {archive.years?.map((y) => (
                            <option key={y} value={y}>
                                {y}
                            </option>
                        ))}
                    </select>
                </label>
                <div className="flex items-center gap-2">
                    <button className={kamusalButtonClass} type="submit">
                        Ara
                    </button>
                    {hasFilter && (
                        <Link href="/arsiv" className={dugmeSiniflari('ikincil', 'md', '', true)}>
                            Temizle
                        </Link>
                    )}
                </div>
            </form>

            {!archive.rows.length ? (
                <BosDurum
                    title="Arşivlenmiş etkinlik bulunamadı."
                    description="Arama filtresini temizleyip tüm yıllardaki etkinlik kayıtlarını görüntüleyebilirsiniz."
                    action={
                        hasFilter ? (
                            <Link href="/arsiv" className={dugmeSiniflari('ikincil', 'md', '', true)}>
                                Tüm arşivi göster
                            </Link>
                        ) : undefined
                    }
                />
            ) : (
                <div className="space-y-12 pt-6">
                    {yearGroups.map(([year, rows]) => (
                        <section key={year} aria-labelledby={`arsiv-yil-${year}`} className="grid gap-5 md:grid-cols-[11rem_1fr] md:gap-8">
                            <div>
                                <h2 id={`arsiv-yil-${year}`} className="text-5xl font-extrabold tracking-tight md:text-6xl">{year}</h2>
                                <p className="mt-1 text-ikincil">{rows.length} etkinlik</p>
                            </div>
                            <ul className={`grid gap-5 ${rows.length > 1 ? 'sm:grid-cols-2' : ''}`}>
                                {rows.map((row, index) => (
                                    <li key={row.slug} className="min-w-0">
                                        <Afis
                                            href={`/arsiv/${row.slug}`}
                                            sira={index + 1}
                                            baslik={row.name}
                                            buyuk={rows.length === 1}
                                            alt={`${formatArchiveDate(row.archived_at)} tarihinde arşivlendi`}
                                        />
                                    </li>
                                ))}
                            </ul>
                        </section>
                    ))}
                </div>
            )}
        </Shell>
    );
}
