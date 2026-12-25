import { useKamusal } from './Arayuz';

export type GrafikSatiri = { label: string; count: number };

// Çubuk grafik bağımlılıksız SVG'dir; tek koyu renk (açık zeminde ≥ 4.5:1 kontrast) kullanır ve
// değerler hem çubuğun yanında metin olarak hem de ekran okuyucular için tablo olarak verilir.
export function CubukGrafik({ title, rows, unit = 'kişi' }: { title: string; rows: GrafikSatiri[]; unit?: string }) {
    if (!rows.length) {
        return (
            <figure className="space-y-2">
                <figcaption className="font-medium">{title}</figcaption>
                <p className="text-sm text-ikincil">Gösterilecek veri yok.</p>
            </figure>
        );
    }
    const max = Math.max(1, ...rows.map((row) => row.count));
    const barHeight = 22;
    const gap = 8;
    const labelWidth = 180;
    const chartWidth = 320;
    const height = rows.length * (barHeight + gap);

    return (
        <figure className="space-y-2">
            <figcaption className="font-medium">{title}</figcaption>
            <svg role="img" aria-label={`${title}: ${rows.map((row) => `${row.label} ${row.count} ${unit}`).join(', ')}`}
                viewBox={`0 0 ${labelWidth + chartWidth + 60} ${height}`} className="w-full max-w-2xl">
                {rows.map((row, index) => {
                    const y = index * (barHeight + gap);
                    const width = Math.max(2, (row.count / max) * chartWidth);
                    return (
                        <g key={`${row.label}-${index}`}>
                            <text x={labelWidth - 8} y={y + barHeight / 2} textAnchor="end" dominantBaseline="middle"
                                className="fill-murekkep text-[12px]">
                                {row.label.length > 26 ? `${row.label.slice(0, 25)}…` : row.label}
                            </text>
                            <rect x={labelWidth} y={y} width={width} height={barHeight} rx={3} className="fill-bilgi" />
                            <text x={labelWidth + width + 6} y={y + barHeight / 2} dominantBaseline="middle"
                                className="fill-murekkep font-mono text-[12px] font-semibold">{row.count}</text>
                        </g>
                    );
                })}
            </svg>
            <details className="text-sm">
                <summary className="cursor-pointer">Tablo olarak göster</summary>
                <table className="mt-2 text-left">
                    <thead><tr><th className="pr-4">Değer</th><th>Sayı</th></tr></thead>
                    <tbody>
                        {rows.map((row, index) => <tr key={`${row.label}-${index}`}><td className="pr-4">{row.label}</td><td>{row.count}</td></tr>)}
                    </tbody>
                </table>
            </details>
        </figure>
    );
}

export function Sayac({ label, value, inheritTheme = false }: { label: string; value: string | number; inheritTheme?: boolean }) {
    const kamusal = useKamusal();
    if (inheritTheme) {
        return (
            <div className="rounded-lg border border-current/20 bg-current/[0.04] p-4">
                <dt className="text-xs font-medium opacity-75">{label}</dt>
                <dd className="mt-1 font-mono text-2xl font-semibold">{value}</dd>
            </div>
        );
    }
    if (kamusal) {
        return (
            <div className="rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey/80 p-4">
                <dt className="text-xs font-medium text-[rgba(var(--murekkep-rgb),0.74)]">{label}</dt>
                <dd className="mt-1 font-mono text-2xl font-semibold text-gece-murekkep">{value}</dd>
            </div>
        );
    }
    return (
        <div className="rounded-lg border border-cizgi bg-kart p-4">
            <dt className="text-xs font-medium text-ikincil">{label}</dt>
            <dd className="mt-1 font-mono text-2xl font-semibold text-murekkep">{value}</dd>
        </div>
    );
}

export function DisaAktarBaglantilari({ url }: { url: string }) {
    const join = url.includes('?') ? '&' : '?';
    return (
        <span className="flex flex-wrap gap-3 text-sm">
            <a className="underline" href={`${url}${join}bicim=xlsx`}>Excel indir</a>
            <a className="underline" href={`${url}${join}bicim=csv`}>CSV indir</a>
            <a className="underline" href={`${url}${join}bicim=pdf`}>PDF indir</a>
        </span>
    );
}
