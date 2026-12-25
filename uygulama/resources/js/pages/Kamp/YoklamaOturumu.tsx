import { Form, Link } from '@inertiajs/react';
import { QRCodeSVG } from 'qrcode.react';
import { useCallback, useEffect, useState } from 'react';
import { EventErrors, Submit, type EventSummary } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type AttendanceStatus = 'present' | 'late' | 'excused_absence' | 'unexcused_absence';

type TrainingSummary = {
    id: number;
    title: string;
    starts_at: string;
    ends_at: string;
};

type SessionSummary = {
    id: number;
    training_id: number;
    opens_at: string;
    closes_at: string;
    late_after: string | null;
    status: 'scheduled' | 'closed' | 'cancelled';
    recorded_count: number;
};

type SessionCounts = {
    total_participants: number;
    present: number;
    late: number;
    excused: number;
    unexcused: number;
    unrecorded: number;
};

type QRTokenData = {
    token: string;
    url: string;
    issued_at: string;
    expires_at: string;
    ttl_seconds: number;
    present_count: number;
    late_count: number;
    total_participants: number;
};

type RecordRow = {
    participant_user_id: number;
    public_name: string;
    record_id: number | null;
    status: AttendanceStatus | '';
    source: 'manual' | 'qr' | '';
    recorded_at: string | null;
    change_reason: string;
};

type ChangeRow = {
    id: number;
    attendance_record_id: number;
    participant_name: string;
    changed_by_name: string;
    old_status: AttendanceStatus;
    new_status: AttendanceStatus;
    reason: string;
    changed_at: string;
};

type SessionDetail = {
    event: EventSummary;
    time_zone: string;
    training: TrainingSummary;
    session: SessionSummary;
    qr_validity_seconds: number;
    can_edit: boolean;
    counts: SessionCounts;
    initial_qr: QRTokenData | null;
    records: RecordRow[] | null;
    changes: ChangeRow[] | null;
};

const sessionStatusLabels: Record<SessionSummary['status'], string> = {
    scheduled: 'Açık',
    closed: 'Kapatıldı',
    cancelled: 'İptal edildi',
};

const attendanceStatusLabels: Record<AttendanceStatus, string> = {
    present: 'Katıldı',
    late: 'Geç katıldı',
    excused_absence: 'Mazeretli devamsızlık',
    unexcused_absence: 'Mazeretsiz devamsızlık',
};

const sourceLabels: Record<'manual' | 'qr', string> = {
    manual: 'Manuel',
    qr: 'QR',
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

function secondsRemaining(expiresAtIso: string | undefined): number {
    if (!expiresAtIso) {
        return 0;
    }
    const diff = Math.ceil((new Date(expiresAtIso).getTime() - Date.now()) / 1000);
    return diff > 0 ? diff : 0;
}

export default function YoklamaOturumu({ detail }: { detail: SessionDetail }) {
    const { event, training, session, time_zone: timeZone } = detail;
    const trainingBase = `/etkinlikler/${event.slug}/kamp/${training.id}`;
    const sessionBase = `${trainingBase}/yoklama/${session.id}`;
    const records = detail.records ?? [];
    const changes = detail.changes ?? [];

    const [qr, setQr] = useState<QRTokenData | null>(detail.initial_qr);
    const [qrError, setQrError] = useState<string>('');
    const [refreshing, setRefreshing] = useState(false);
    const [remaining, setRemaining] = useState<number>(() => secondsRemaining(detail.initial_qr?.expires_at));
    const [livePresent, setLivePresent] = useState(detail.counts.present);
    const [liveLate, setLiveLate] = useState(detail.counts.late);
    const [liveTotal, setLiveTotal] = useState(detail.counts.total_participants);

    const refreshQR = useCallback(async () => {
        if (session.status !== 'scheduled') {
            return;
        }
        setRefreshing(true);
        setQrError('');
        try {
            const res = await fetch(`${sessionBase}/qr`, {
                method: 'POST',
                headers: { Accept: 'application/json' },
                credentials: 'same-origin',
            });
            if (!res.ok) {
                setQrError('QR kodu yenilenemedi. Oturum kapanmış veya süresi dolmuş olabilir.');
                setQr(null);
                return;
            }
            const next: QRTokenData = await res.json();
            setQr(next);
            setRemaining(next.ttl_seconds);
            setLivePresent(next.present_count);
            setLiveLate(next.late_count);
            setLiveTotal(next.total_participants);
        } catch {
            setQrError('QR kodu yenilenirken bağlantı hatası oluştu.');
        } finally {
            setRefreshing(false);
        }
    }, [session.status, sessionBase]);

    useEffect(() => {
        if (session.status !== 'scheduled' || !qr) {
            return;
        }
        const timer = window.setInterval(() => {
            const left = secondsRemaining(qr.expires_at);
            setRemaining(left);
            if (left <= 0) {
                void refreshQR();
            }
        }, 1000);
        return () => window.clearInterval(timer);
    }, [session.status, qr, refreshQR]);

    return (
        <Shell title={`${training.title} — Yoklama oturumu #${session.id}`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={trainingBase}>Eğitime dön</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}/kamp`}>Kamp takvimi</Link>
            </div>
            <EventErrors />

            <section className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-2">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="space-y-1">
                        <p>
                            Durum: <strong>{sessionStatusLabels[session.status]}</strong>
                            {' · '}Açılış: <strong>{formatDateTime(session.opens_at, timeZone)}</strong>
                            {' · '}Kapanış: <strong>{formatDateTime(session.closes_at, timeZone)}</strong>
                        </p>
                        {session.late_after && (
                            <p>Geç kalma eşiği: <strong>{formatDateTime(session.late_after, timeZone)}</strong></p>
                        )}
                    </div>
                    {session.status === 'scheduled' && detail.can_edit && (
                        <div className="flex flex-wrap gap-2">
                            <Form action={`${sessionBase}/kapat`} method="post">
                                {({ processing }) => <OnayDugmesi disabled={processing} tehlike={false} baslik="Yoklama kapatılsın mı?" aciklama="QR kod çalışmaz olur, yeni kayıt alınmaz." onayMetni="Yoklamayı kapat">Oturumu kapat</OnayDugmesi>}
                            </Form>
                            <Form action={`${sessionBase}/iptal`} method="post">
                                {({ processing }) => <OnayDugmesi disabled={processing} baslik="Yoklama iptal edilsin mi?" aciklama="Bu yoklama oturumu geçersiz sayılır. İptal geri alınamaz." onayMetni="Yoklamayı iptal et">Oturumu iptal et</OnayDugmesi>}
                            </Form>
                        </div>
                    )}
                </div>
                <p className="text-ikincil">
                    Canlı sayaç: <strong>{livePresent}</strong> katıldı · <strong>{liveLate}</strong> geç ·{' '}
                    <strong>{detail.counts.excused}</strong> mazeretli · <strong>{detail.counts.unexcused}</strong> mazeretsiz ·{' '}
                    Toplam <strong>{liveTotal}</strong> aktif katılımcı
                </p>
            </section>

            {session.status === 'scheduled' && (
                <section className="space-y-4 border-t border-cizgi pt-5">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-lg font-semibold">Süreli QR Yoklama</h2>
                        <button
                            type="button"
                            className={buttonClass}
                            disabled={refreshing}
                            onClick={() => void refreshQR()}
                        >
                            {refreshing ? 'Yenileniyor...' : 'Yeni QR üret'}
                        </button>
                    </div>
                    {qrError && <p role="alert" className="text-sm text-hata">{qrError}</p>}
                    {qr ? (
                        <div className="flex flex-col items-center gap-4 rounded-lg border border-cizgi bg-kart p-6">
                            <QRCodeSVG value={qr.url} size={260} level="M" title="Yoklama QR kodu" />
                            <p className="text-base font-semibold">
                                Kalan süre: <span>{remaining}</span> saniye (yenileme aralığı: {qr.ttl_seconds} sn)
                            </p>
                            <p className="text-sm text-ikincil">
                                Katılımcıların taradığı bağlantı: <code className="rounded bg-zemin-ikincil px-2 py-0.5">{qr.url}</code>
                            </p>
                        </div>
                    ) : (
                        <p className="text-sm text-ikincil">
                            Oturum zaman penceresi dışında olduğu için şu an etkin QR kodu gösterilmiyor.
                        </p>
                    )}
                </section>
            )}

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Katılımcı yoklama listesi ({records.length})</h2>
                {records.length === 0 ? (
                    <p className="text-sm text-ikincil">Bu etkinlikte aktif katılımcı bulunmuyor.</p>
                ) : (
                    <div className="space-y-3">
                        {records.map((row) => {
                            const hasExisting = row.record_id !== null;
                            return (
                                <div key={row.participant_user_id} className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-2">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <p className="font-semibold">{row.public_name}</p>
                                        <p className="text-ikincil">
                                            {row.status ? attendanceStatusLabels[row.status] : 'Kayıt yok'}
                                            {row.source ? ` · ${sourceLabels[row.source]}` : ''}
                                            {row.recorded_at ? ` · ${formatDateTime(row.recorded_at, timeZone)}` : ''}
                                        </p>
                                    </div>
                                    {detail.can_edit && (
                                        <Form action={`${sessionBase}/kayit`} method="post" className="flex flex-wrap items-end gap-3">
                                            {({ processing }) => (
                                                <>
                                                    <input type="hidden" name="participant_user_id" value={row.participant_user_id} />
                                                    <label className="block space-y-1">
                                                        <span>Durum</span>
                                                        <select
                                                            className={inputClass}
                                                            name="status"
                                                            defaultValue={row.status || 'present'}
                                                            required
                                                        >
                                                            <option value="present">Katıldı</option>
                                                            <option value="late">Geç katıldı</option>
                                                            <option value="excused_absence">Mazeretli devamsızlık</option>
                                                            <option value="unexcused_absence">Mazeretsiz devamsızlık</option>
                                                        </select>
                                                    </label>
                                                    <label className="block flex-1 min-w-56 space-y-1">
                                                        <span>{hasExisting ? 'Düzeltme gerekçesi (zorunlu)' : 'Not (isteğe bağlı)'}</span>
                                                        <input
                                                            className={inputClass}
                                                            name="reason"
                                                            maxLength={500}
                                                            placeholder={hasExisting ? 'Değişiklik gerekçesini yazın' : 'İsteğe bağlı açıklama'}
                                                            required={hasExisting}
                                                        />
                                                    </label>
                                                    <Submit processing={processing}>
                                                        {hasExisting ? 'Güncelle' : 'Kaydet'}
                                                    </Submit>
                                                </>
                                            )}
                                        </Form>
                                    )}
                                </div>
                            );
                        })}
                    </div>
                )}
            </section>

            <section className="space-y-4 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Yoklama değişiklik geçmişi ({changes.length})</h2>
                {changes.length === 0 ? (
                    <p className="text-sm text-ikincil">Bu oturumda henüz düzeltme yapılmadı.</p>
                ) : (
                    <ul className="divide-y divide-cizgi text-sm">
                        {changes.map((c) => (
                            <li key={c.id} className="py-3 space-y-1">
                                <p>
                                    <strong>{c.participant_name}</strong>: {attendanceStatusLabels[c.old_status]} →{' '}
                                    <strong>{attendanceStatusLabels[c.new_status]}</strong>
                                </p>
                                <p className="text-ikincil">Gerekçe: {c.reason}</p>
                                <p className="text-xs text-ikincil">
                                    Düzeltmeyi yapan: {c.changed_by_name} · {formatDateTime(c.changed_at, timeZone)}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </Shell>
    );
}
