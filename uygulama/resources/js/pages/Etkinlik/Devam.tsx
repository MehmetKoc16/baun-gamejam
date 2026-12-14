import { Link } from '@inertiajs/react';
import { management, type ManagedEvent } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

type AttendanceMetrics = {
    closed_sessions: number;
    counted_sessions: number;
    present_count: number;
    late_count: number;
    excused_count: number;
    unexcused_count: number;
    rate: number;
    threshold_percent: number;
    warning_percent: number;
    distance_to_threshold: number;
    meets_requirement: boolean;
    needs_warning: boolean;
};

type ParticipantRow = {
    user_id: number;
    public_name: string;
    metrics: AttendanceMetrics;
    warning_sent: boolean;
    warning_status: string;
    warning_sent_at: string | null;
};

type AttendanceReport = {
    event: ManagedEvent;
    time_zone: string;
    filter: 'hepsi' | 'esik_alti' | 'uyari';
    threshold_percent: number;
    warning_percent: number;
    qr_validity_seconds: number;
    closed_sessions: number;
    total_count: number;
    below_threshold_count: number;
    below_warning_count: number;
    participants: ParticipantRow[] | null;
};

const warningStatusLabels: Record<string, string> = {
    queued: 'Kuyrukta',
    sent: 'Gönderildi',
    failed: 'Başarısız',
};

export default function Devam({ report }: { report: AttendanceReport }) {
    const { event } = report;
    const base = `${management}/${event.id}`;
    const reportURL = `${base}/devam`;
    const participants = report.participants ?? [];

    return (
        <Shell title={`${event.name} — Devam raporu`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/egitimler`}>Eğitim kampı</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}/kamp`}>Kamp takvimi</Link>
            </div>

            <div className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                <p>
                    Devam koşulu: <strong>%{report.threshold_percent}</strong> · Uyarı eşiği:{' '}
                    <strong>%{report.warning_percent}</strong> · QR süresi: <strong>{report.qr_validity_seconds} sn</strong>
                </p>
                <p className="text-ikincil">
                    Kapanmış oturum: <strong>{report.closed_sessions}</strong> · Toplam katılımcı:{' '}
                    <strong>{report.total_count}</strong> · Koşulu karşılamayan: <strong>{report.below_threshold_count}</strong> ·
                    Uyarı eşiği altında: <strong>{report.below_warning_count}</strong>
                </p>
            </div>

            <div className="flex flex-wrap items-center gap-2 text-sm">
                <Link
                    href={reportURL}
                    className={`rounded px-3 py-1 ${report.filter === 'hepsi' ? 'bg-vurgu-koyu text-white' : 'border border-cizgi-koyu'}`}
                >
                    Tümü ({report.total_count})
                </Link>
                <Link
                    href={`${reportURL}?filtre=esik_alti`}
                    className={`rounded px-3 py-1 ${report.filter === 'esik_alti' ? 'bg-vurgu-koyu text-white' : 'border border-cizgi-koyu'}`}
                >
                    Koşulu karşılamayanlar ({report.below_threshold_count})
                </Link>
                <Link
                    href={`${reportURL}?filtre=uyari`}
                    className={`rounded px-3 py-1 ${report.filter === 'uyari' ? 'bg-vurgu-koyu text-white' : 'border border-cizgi-koyu'}`}
                >
                    Uyarı eşiği altındakiler ({report.below_warning_count})
                </Link>
            </div>

            {participants.length === 0 ? (
                <p className="rounded bg-zemin-ikincil p-4 text-sm text-ikincil">
                    Bu filtreye uyan katılımcı bulunmuyor.
                </p>
            ) : (
                <div className="tablo-kapsayici">
                    <table className="w-full border-collapse text-left text-sm">
                        <thead>
                            <tr className="border-b border-cizgi">
                                <th className="py-2 pr-4">Katılımcı</th>
                                <th className="py-2 pr-4">Katıldı</th>
                                <th className="py-2 pr-4">Geç</th>
                                <th className="py-2 pr-4">Mazeretli</th>
                                <th className="py-2 pr-4">Mazeretsiz</th>
                                <th className="py-2 pr-4">Oran</th>
                                <th className="py-2 pr-4">Koşul</th>
                                <th className="py-2">Uyarı e-postası</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-cizgi">
                            {participants.map((p) => (
                                <tr key={p.user_id}>
                                    <td className="py-2 pr-4 font-medium">{p.public_name}</td>
                                    <td className="py-2 pr-4">{p.metrics.present_count}</td>
                                    <td className="py-2 pr-4">{p.metrics.late_count}</td>
                                    <td className="py-2 pr-4">{p.metrics.excused_count}</td>
                                    <td className="py-2 pr-4">{p.metrics.unexcused_count}</td>
                                    <td className="py-2 pr-4 font-semibold">%{p.metrics.rate}</td>
                                    <td className="py-2 pr-4">
                                        {p.metrics.meets_requirement ? 'Sağlıyor' : 'Karşılamıyor'}
                                    </td>
                                    <td className="py-2">
                                        {p.warning_sent
                                            ? (warningStatusLabels[p.warning_status] ?? p.warning_status)
                                            : (p.metrics.needs_warning ? 'Bekliyor' : '—')}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </Shell>
    );
}
