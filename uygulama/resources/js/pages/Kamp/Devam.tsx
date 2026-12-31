import { Link } from '@inertiajs/react';
import { type EventSummary } from '../../components/Etkinlik';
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

type SessionRow = {
    session_id: number;
    training_id: number;
    training_title: string;
    opens_at: string;
    closes_at: string;
    session_status: 'scheduled' | 'closed' | 'cancelled';
    status: string;
    source: string;
    recorded_at: string | null;
};

type ParticipantAttendance = {
    event: EventSummary;
    time_zone: string;
    metrics: AttendanceMetrics;
    sessions: SessionRow[] | null;
};

const statusLabels: Record<string, string> = {
    present: 'Katıldı',
    late: 'Geç katıldı',
    excused_absence: 'Mazeretli devamsızlık',
    unexcused_absence: 'Mazeretsiz devamsızlık',
};

const sessionStatusLabels: Record<SessionRow['session_status'], string> = {
    scheduled: 'Açık',
    closed: 'Kapandı',
    cancelled: 'İptal',
};

function formatDateTime(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', {
            dateStyle: 'medium',
            timeStyle: 'short',
            timeZone,
        }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Devam({ attendance }: { attendance: ParticipantAttendance }) {
    const { event, metrics, time_zone: timeZone } = attendance;
    const sessions = attendance.sessions ?? [];

    return (
        <Shell title="Devam durumum" sekme={`${event.name} — Devam durumum`} meta={<Link href={`/etkinlikler/${event.slug}`}>← {event.name}</Link>}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${event.slug}/kamp`}>Kamp takvimine dön</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}`}>Etkinlik sayfası</Link>
            </div>

            {metrics.needs_warning && (
                <div role="alert" className="rounded-lg border border-uyari-cizgi bg-uyari-zemin p-4 text-sm text-uyari">
                    <strong>Devamsızlık uyarısı:</strong> Güncel devam oranınız (%{metrics.rate}) uyarı eşiğinin (%{metrics.warning_percent})
                    altındadır. Devam koşulu %{metrics.threshold_percent}.
                </div>
            )}

            <section className="grid gap-3 sm:grid-cols-3 text-sm">
                <div className="rounded-lg border border-cizgi bg-kart p-4 space-y-1">
                    <p className="text-ikincil">Devam oranı</p>
                    <p className="text-2xl font-semibold">%{metrics.rate}</p>
                    <p className="text-xs text-ikincil">
                        Koşul: %{metrics.threshold_percent} ({metrics.meets_requirement ? 'Sağlanıyor' : 'Karşılanmıyor'})
                    </p>
                </div>
                <div className="rounded-lg border border-cizgi bg-kart p-4 space-y-1">
                    <p className="text-ikincil">Eşiğe uzaklık</p>
                    <p className="text-2xl font-semibold">
                        {metrics.distance_to_threshold >= 0 ? `+${metrics.distance_to_threshold}` : metrics.distance_to_threshold} puan
                    </p>
                    <p className="text-xs text-ikincil">Uyarı eşiği: %{metrics.warning_percent}</p>
                </div>
                <div className="rounded-lg border border-cizgi bg-kart p-4 space-y-1">
                    <p className="text-ikincil">Kapanmış oturum özeti</p>
                    <p className="font-medium">
                        {metrics.present_count} katıldı · {metrics.late_count} geç · {metrics.excused_count} mazeretli · {metrics.unexcused_count} mazeretsiz
                    </p>
                    <p className="text-xs text-ikincil">
                        Hesaba katılan oturum: {metrics.counted_sessions} / {metrics.closed_sessions} (mazeretliler paydadan düşülür)
                    </p>
                </div>
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Oturum kayıtlarım ({sessions.length})</h2>
                {sessions.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz yoklama oturumu bulunmuyor.</p>
                ) : (
                    <ul className="divide-y divide-cizgi text-sm">
                        {sessions.map((s) => (
                            <li key={s.session_id} className="flex flex-wrap items-center justify-between gap-2 py-3">
                                <div>
                                    <p className="font-medium">{s.training_title}</p>
                                    <p className="text-xs text-ikincil">
                                        {formatDateTime(s.opens_at, timeZone)} — {formatDateTime(s.closes_at, timeZone)}
                                        {' · '}Oturum: {sessionStatusLabels[s.session_status]}
                                    </p>
                                </div>
                                <div className="text-right">
                                    <p className="font-medium">
                                        {s.status ? (statusLabels[s.status] ?? s.status) : 'Henüz kayıt yok'}
                                    </p>
                                    {s.source && <p className="text-xs text-ikincil">{s.source === 'qr' ? 'QR' : 'Manuel'}</p>}
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </Shell>
    );
}
