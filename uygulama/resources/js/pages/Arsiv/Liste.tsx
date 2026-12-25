import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti, Kart, dugmeSiniflari } from '../../components/Arayuz';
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

function archiveInitials(name: string): string {
    const parts = name
        .trim()
        .split(/\s+/)
        .filter((part) => /[A-Za-zÇĞİÖŞÜçğıöşü0-9]/.test(part));
    if (!parts.length) return 'AR';
    return parts
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('');
}

const archivePalettes = [
    { bg: 'from-[#142c3b] via-[#0d1c2b] to-[#080d17]', glow: 'rgba(244, 201, 93, 0.24)' },
    { bg: 'from-[#1a332b] via-[#0f1f1e] to-[#080d17]', glow: 'rgba(255, 107, 53, 0.22)' },
    { bg: 'from-[#19253b] via-[#0f1727] to-[#080d17]', glow: 'rgba(244, 201, 93, 0.2)' },
];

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
            zoneLabel="Kale · Arşiv"
            title="Etkinlik arşivi"
            description="Tamamlanmış Game Jam etkinliklerinin kalıcı kayıtları, yayınlanan oyunlar, ödüller ve dönem istatistikleri."
        >
            <Kart padding="md">
                <form method="get" className="flex flex-wrap items-end gap-3.5" role="search" aria-label="Arşivde ara">
                    <label className="min-w-48 flex-1 space-y-1.5">
                        <span className="text-xs font-medium uppercase tracking-wider text-[rgba(var(--murekkep-rgb),0.74)]">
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
                        <span className="text-xs font-medium uppercase tracking-wider text-[rgba(var(--murekkep-rgb),0.74)]">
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
            </Kart>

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
                <div className="space-y-10">
                    {yearGroups.map(([year, rows]) => (
                        <section key={year} aria-labelledby={`arsiv-yil-${year}`} className="space-y-4">
                            <div className="flex items-center gap-3.5">
                                <h2
                                    id={`arsiv-yil-${year}`}
                                    className="font-baslik text-2xl font-extrabold tracking-tight text-gece-murekkep sm:text-3xl"
                                >
                                    {year}
                                </h2>
                                <span className="rounded-full border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey px-2.5 py-0.5 font-mono text-xs text-[rgba(var(--murekkep-rgb),0.78)]">
                                    {rows.length} kayıt
                                </span>
                                <div className="h-px flex-1 bg-[rgba(var(--murekkep-rgb),0.14)]" aria-hidden="true" />
                            </div>

                            <ul className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                                {rows.map((row, index) => {
                                    const palette = archivePalettes[index % archivePalettes.length];
                                    const archivedText = formatArchiveDate(row.archived_at);
                                    return (
                                        <li key={row.slug} className="min-w-0">
                                            <Link
                                                href={`/arsiv/${row.slug}`}
                                                className="group flex h-full flex-col overflow-hidden rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart text-gece-murekkep no-underline transition duration-200 hover:-translate-y-0.5 hover:border-altin/60 hover:text-gece-murekkep"
                                            >
                                                <div
                                                    className={`gece-sahne relative flex h-40 flex-col justify-between overflow-hidden bg-gradient-to-br ${palette.bg} p-5`}
                                                >
                                                    <div
                                                        aria-hidden="true"
                                                        className="pointer-events-none absolute -right-8 -top-8 h-36 w-36 rounded-full blur-2xl"
                                                        style={{ background: palette.glow }}
                                                    />
                                                    <svg
                                                        aria-hidden="true"
                                                        viewBox="0 0 320 120"
                                                        preserveAspectRatio="none"
                                                        className="pointer-events-none absolute inset-x-0 bottom-0 h-16 w-full opacity-55"
                                                    >
                                                        <path
                                                            d="M0 120 L0 86 L42 86 L42 70 L66 70 L66 82 L94 82 L94 64 L134 64 L134 86 L210 86 L252 60 L320 82 L320 120 Z"
                                                            fill="rgba(8, 13, 23, 0.65)"
                                                        />
                                                    </svg>

                                                    <div className="relative flex items-center justify-between gap-2">
                                                        <DurumRozeti ton="bilgi">Tamamlandı</DurumRozeti>
                                                        <DurumRozeti ton="altin" className="font-mono">
                                                            {row.event_year}
                                                        </DurumRozeti>
                                                    </div>

                                                    <div className="relative flex items-end justify-between gap-3">
                                                        <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg border border-[rgba(var(--murekkep-rgb),0.2)] bg-gece/65 font-baslik text-sm font-extrabold text-altin backdrop-blur-sm">
                                                            {archiveInitials(row.name)}
                                                        </span>
                                                        <span
                                                            aria-hidden="true"
                                                            className="font-baslik text-3xl font-extrabold leading-none tracking-tighter text-[rgba(var(--murekkep-rgb),0.14)]"
                                                        >
                                                            {row.event_year}
                                                        </span>
                                                    </div>
                                                </div>

                                                <div className="flex flex-1 flex-col justify-between gap-4 p-5">
                                                    <div className="space-y-2">
                                                        <h3 className="font-baslik text-xl font-bold leading-snug text-gece-murekkep transition group-hover:text-gece-murekkep">
                                                            {row.name}
                                                        </h3>
                                                        {archivedText && (
                                                            <p className="font-mono text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                                                                Arşiv kaydı · {archivedText}
                                                            </p>
                                                        )}
                                                    </div>

                                                    <div className="flex items-center justify-between border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-3.5 text-sm font-semibold text-altin group-hover:text-vurgu">
                                                        <span>Arşivi aç</span>
                                                        <span
                                                            aria-hidden="true"
                                                            className="transition-transform duration-200 group-hover:translate-x-1"
                                                        >
                                                            →
                                                        </span>
                                                    </div>
                                                </div>
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        </section>
                    ))}
                </div>
            )}
        </Shell>
    );
}
