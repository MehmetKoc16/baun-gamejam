import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Dugme, dugmeSiniflari, DurumRozeti, Kart, type RozetTon, Uyari } from '../../components/Arayuz';
import { kategoriAdi, EventErrors } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type ParticipantInvitation = {
    event_slug: string;
    event_name: string;
    event_year: number;
    id: number;
    category: string;
    status: 'pending' | 'confirmed' | 'declined' | 'expired' | 'withdrawn';
    created_at: string;
    expires_at: string;
    responded_at: string | null;
    is_expired: boolean;
    can_respond: boolean;
};

const statusLabels: Record<ParticipantInvitation['status'], string> = {
    pending: 'Yanıt bekliyor',
    confirmed: 'Katılımınız onaylandı',
    declined: 'Katılım reddedildi',
    expired: 'Davetin süresi doldu',
    withdrawn: 'Katılım geri çekildi',
};

const statusTones: Record<ParticipantInvitation['status'], RozetTon> = {
    pending: 'altin',
    confirmed: 'basari',
    declined: 'hata',
    expired: 'hata',
    withdrawn: 'notr',
};

function formatDate(iso: string | null): string {
    if (!iso) return '—';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(iso));
    } catch {
        return iso;
    }
}

function formatRemaining(expiresAt: string, nowMs: number, isExpired: boolean): { text: string; expired: boolean } {
    if (isExpired) return { text: 'Süre doldu', expired: true };
    const targetMs = new Date(expiresAt).getTime();
    if (Number.isNaN(targetMs)) return { text: '—', expired: false };
    const diffMs = targetMs - nowMs;
    if (diffMs <= 0) return { text: 'Süre doldu', expired: true };

    const totalMinutes = Math.floor(diffMs / 60_000);
    const days = Math.floor(totalMinutes / (24 * 60));
    const hours = Math.floor((totalMinutes % (24 * 60)) / 60);
    const minutes = totalMinutes % 60;
    const totalHours = Math.floor(totalMinutes / 60);

    if (days >= 1) {
        return {
            text: `${days} gün ${String(hours).padStart(2, '0')} sa ${String(minutes).padStart(2, '0')} dk`,
            expired: false,
        };
    }
    if (totalHours >= 1) {
        return {
            text: `${String(totalHours).padStart(2, '0')} sa ${String(minutes).padStart(2, '0')} dk`,
            expired: false,
        };
    }
    const seconds = Math.floor((diffMs % 60_000) / 1000);
    return {
        text: `${String(minutes).padStart(2, '0')} dk ${String(seconds).padStart(2, '0')} sn`,
        expired: false,
    };
}

export default function Davet({ invitation }: { invitation: ParticipantInvitation }) {
    const base = `/etkinlikler/${invitation.event_slug}/davet`;
    const [nowMs, setNowMs] = useState(() => Date.now());

    useEffect(() => {
        if (!invitation.can_respond) return;
        const targetMs = new Date(invitation.expires_at).getTime();
        const intervalMs = !Number.isNaN(targetMs) && targetMs - Date.now() < 3_600_000 ? 1000 : 30_000;
        const timer = window.setInterval(() => setNowMs(Date.now()), intervalMs);
        return () => window.clearInterval(timer);
    }, [invitation.can_respond, invitation.expires_at]);

    const remaining = formatRemaining(invitation.expires_at, nowMs, invitation.is_expired);
    const showCountdown = invitation.can_respond || invitation.status === 'pending' || invitation.is_expired;

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            boy="dolu"
            title="Katılım daveti"
            sekme={`${invitation.event_name} — Katılım daveti`}
            description="Etkinliğe katılım davetinizi inceleyin ve yanıtınızı iletin."
            meta={
                <>
                    <Link
                        href={`/etkinlikler/${invitation.event_slug}`}
                        className="inline-flex min-h-10 items-center gap-1.5 text-xs font-medium text-[rgba(var(--murekkep-rgb),0.82)] no-underline transition hover:text-altin"
                    >
                        <span aria-hidden="true">←</span>
                        <span>{invitation.event_name}</span>
                    </Link>
                    <span className="font-mono text-altin">{invitation.event_year}</span>
                </>
            }
        >
            <div className="w-full max-w-2xl space-y-6">
                <EventErrors />

                <Kart padding="lg" className="space-y-6">
                    <div className="flex flex-wrap items-center justify-between gap-2.5">
                        <DurumRozeti ton={statusTones[invitation.status]}>
                            {statusLabels[invitation.status]}
                        </DurumRozeti>
                        <DurumRozeti ton="bilgi">{kategoriAdi(invitation.category)}</DurumRozeti>
                    </div>

                    {showCountdown && (
                        <div className="rounded-xl border border-[rgba(var(--murekkep-rgb),0.14)] bg-gece-yuzey p-5 text-center sm:p-6">
                            <p className="font-mono text-xs uppercase tracking-wider text-[rgba(var(--murekkep-rgb),0.72)]">
                                Kalan yanıt süresi
                            </p>
                            <p
                                className={`mt-2 font-mono text-3xl font-bold tracking-tight tabular-nums sm:text-4xl ${
                                    remaining.expired ? 'text-hata' : 'text-altin'
                                }`}
                            >
                                {remaining.text}
                            </p>
                            <p className="mt-2 text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                                Onay son tarihi:{' '}
                                <time className="font-mono text-gece-murekkep" dateTime={invitation.expires_at}>
                                    {formatDate(invitation.expires_at)}
                                </time>
                            </p>
                        </div>
                    )}

                    <dl className="divide-y divide-[rgba(var(--murekkep-rgb),0.12)] text-sm">
                        <div className="grid gap-1 py-3 sm:grid-cols-2">
                            <dt className="text-[rgba(var(--murekkep-rgb),0.72)]">Etkinlik</dt>
                            <dd className="font-medium text-gece-murekkep">
                                {invitation.event_name} ({invitation.event_year})
                            </dd>
                        </div>
                        <div className="grid gap-1 py-3 sm:grid-cols-2">
                            <dt className="text-[rgba(var(--murekkep-rgb),0.72)]">Kategori</dt>
                            <dd className="font-medium text-gece-murekkep">{kategoriAdi(invitation.category)}</dd>
                        </div>
                        <div className="grid gap-1 py-3 sm:grid-cols-2">
                            <dt className="text-[rgba(var(--murekkep-rgb),0.72)]">Durum</dt>
                            <dd>
                                <DurumRozeti ton={statusTones[invitation.status]}>
                                    {statusLabels[invitation.status]}
                                </DurumRozeti>
                            </dd>
                        </div>
                        <div className="grid gap-1 py-3 sm:grid-cols-2">
                            <dt className="text-[rgba(var(--murekkep-rgb),0.72)]">Onay son tarihi</dt>
                            <dd className="font-mono text-gece-murekkep">
                                <time dateTime={invitation.expires_at}>{formatDate(invitation.expires_at)}</time>
                            </dd>
                        </div>
                        {invitation.responded_at && (
                            <div className="grid gap-1 py-3 sm:grid-cols-2">
                                <dt className="text-[rgba(var(--murekkep-rgb),0.72)]">Yanıt zamanı</dt>
                                <dd className="font-mono text-gece-murekkep">
                                    <time dateTime={invitation.responded_at}>{formatDate(invitation.responded_at)}</time>
                                </dd>
                            </div>
                        )}
                    </dl>

                    {invitation.can_respond ? (
                        <div className="flex flex-col gap-3 border-t border-[rgba(var(--murekkep-rgb),0.14)] pt-5 sm:flex-row sm:items-center">
                            <Form action={`${base}/onayla`} method="post" className="w-full sm:w-auto">
                                {({ processing }) => (
                                    <Dugme
                                        type="submit"
                                        variant="birincil"
                                        disabled={processing}
                                        className="w-full sm:min-w-44"
                                    >
                                        Katılıyorum
                                    </Dugme>
                                )}
                            </Form>
                            <Form action={`${base}/reddet`} method="post" className="w-full sm:w-auto">
                                {({ processing }) => (
                                    <OnayDugmesi disabled={processing} className={dugmeSiniflari('ikincil', 'md', 'w-full sm:min-w-44', true)} baslik="Davet reddedilsin mi?" aciklama="Yanıtınız değiştirilemez; yeriniz yedek listedeki bir adaya verilebilir." onayMetni="Katılmıyorum">Katılmıyorum</OnayDugmesi>
                                )}
                            </Form>
                        </div>
                    ) : invitation.is_expired ? (
                        <Uyari ton="uyari">
                            Bu davetin onay süresi dolduğu için artık yanıt verilemez.
                        </Uyari>
                    ) : null}
                </Kart>
            </div>
        </Shell>
    );
}
