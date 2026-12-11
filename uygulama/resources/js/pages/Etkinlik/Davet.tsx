import { Form, Link } from '@inertiajs/react';
import { EventErrors, Submit } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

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

function formatDate(iso: string | null): string {
    if (!iso) return '—';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Davet({ invitation }: { invitation: ParticipantInvitation }) {
    const base = `/etkinlikler/${invitation.event_slug}/davet`;

    return (
        <Shell title={`${invitation.event_name} — Katılım daveti`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={`/etkinlikler/${invitation.event_slug}`}>Etkinlik sayfası</Link>
            </div>
            <EventErrors />

            <dl className="divide-y divide-slate-200 rounded border border-slate-200 p-4 text-sm">
                <div className="grid gap-1 py-2 sm:grid-cols-2">
                    <dt className="text-slate-600">Etkinlik</dt>
                    <dd className="font-medium">{invitation.event_name} ({invitation.event_year})</dd>
                </div>
                <div className="grid gap-1 py-2 sm:grid-cols-2">
                    <dt className="text-slate-600">Kategori</dt>
                    <dd className="font-medium">{invitation.category}</dd>
                </div>
                <div className="grid gap-1 py-2 sm:grid-cols-2">
                    <dt className="text-slate-600">Durum</dt>
                    <dd className="font-medium">{statusLabels[invitation.status]}</dd>
                </div>
                <div className="grid gap-1 py-2 sm:grid-cols-2">
                    <dt className="text-slate-600">Onay son tarihi</dt>
                    <dd><time dateTime={invitation.expires_at}>{formatDate(invitation.expires_at)}</time></dd>
                </div>
                {invitation.responded_at && (
                    <div className="grid gap-1 py-2 sm:grid-cols-2">
                        <dt className="text-slate-600">Yanıt zamanı</dt>
                        <dd><time dateTime={invitation.responded_at}>{formatDate(invitation.responded_at)}</time></dd>
                    </div>
                )}
            </dl>

            {invitation.can_respond ? (
                <div className="flex flex-wrap items-center gap-3">
                    <Form action={`${base}/onayla`} method="post">
                        {({ processing }) => <Submit processing={processing}>Katılıyorum</Submit>}
                    </Form>
                    <Form action={`${base}/reddet`} method="post">
                        {({ processing }) => <Submit processing={processing}>Katılmıyorum</Submit>}
                    </Form>
                </div>
            ) : invitation.is_expired ? (
                <p className="text-sm text-amber-800">
                    Bu davetin onay süresi dolduğu için artık yanıt verilemez.
                </p>
            ) : null}
        </Shell>
    );
}
