import { Form, Link } from '@inertiajs/react';
import { EventErrors, management, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type CategorySummary = {
    category: string;
    capacity: number;
    accepted_count: number;
    pending_count: number;
    empty_count: number;
    waitlisted_count: number;
};

type InvitationItem = {
    id: number;
    application_id: number;
    full_name: string;
    category: string;
    status: 'pending' | 'confirmed' | 'declined' | 'expired' | 'withdrawn';
    created_at: string;
    expires_at: string;
    responded_at: string | null;
    mail_delivery_id: number | null;
    mail_status: '' | 'queued' | 'sent' | 'failed';
    mail_attempts: number;
    mail_last_error: string;
    mail_sent_at: string | null;
    mail_next_attempt_at: string | null;
};

type AcceptanceOverview = {
    event: ManagedEvent;
    confirm_hours: number;
    uninvited_selected: number;
    overdue_pending_count: number;
    categories: CategorySummary[] | null;
    invitations: InvitationItem[] | null;
};

const invitationStatusLabel: Record<InvitationItem['status'], string> = {
    pending: 'Yanıt bekliyor',
    confirmed: 'Onaylandı',
    declined: 'Reddedildi',
    expired: 'Süresi doldu',
    withdrawn: 'Ayrıldı',
};

const mailStatusLabel: Record<string, string> = {
    queued: 'Kuyrukta',
    sent: 'Gönderildi',
    failed: 'Başarısız',
};

function formatDate(iso: string | null): string {
    if (!iso) return '—';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Kabul({ overview }: { overview: AcceptanceOverview }) {
    const { event } = overview;
    const base = `${management}/${event.id}`;
    const readOnly = event.status === 'archived';
    const categories = overview.categories ?? [];
    const invitations = overview.invitations ?? [];

    return (
        <Shell title={`${event.name} — Kabul ve davetler`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/basvurular`}>Başvurular</Link>
                <Link className="underline" href={`${base}/secim`}>Seçim önerisi</Link>
            </div>
            <EventErrors />

            <div className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                <p>
                    Davet onay süresi: <strong>{overview.confirm_hours} saat</strong>
                    {' · '}Davet bekleyen asil aday: <strong>{overview.uninvited_selected}</strong>
                    {' · '}Süresi dolmuş bekleyen davet: <strong>{overview.overdue_pending_count}</strong>
                </p>
                <p className="text-ikincil">
                    Yedek davetleri otomatik gönderilmez; boş kontenjanları inceledikten sonra aşağıdaki düğmeyle onaylayarak başlatabilirsiniz.
                </p>
            </div>

            {!readOnly && (
                <div className="flex flex-wrap items-center gap-3">
                    <Form action={`${base}/kabul/davet-gonder`} method="post">
                        {({ processing }) => <OnayDugmesi disabled={processing} tehlike={false} baslik="Davetler gönderilsin mi?" aciklama="Bekleyen ya da onaylanmış daveti olmayan asil adaylara kabul e-postası gider. Gönderilen e-posta geri alınamaz." onayMetni="Davetleri gönder">Davetleri gönder</OnayDugmesi>}
                    </Form>
                    <Form action={`${base}/kabul/suresi-dolanlari-isle`} method="post">
                        {({ processing }) => <Submit processing={processing}>Süresi dolanları işle</Submit>}
                    </Form>
                    <Form action={`${base}/kabul/yedek-davet`} method="post">
                        {({ processing }) => <OnayDugmesi disabled={processing} tehlike={false} baslik="Yedek adaylar davet edilsin mi?" aciklama="Boş kontenjan kadar yedek adaya kabul e-postası gider. Gönderilen e-posta geri alınamaz." onayMetni="Yedekleri davet et">Boş kontenjana yedek davet et</OnayDugmesi>}
                    </Form>
                </div>
            )}

            <section className="space-y-3 border-t border-cizgi pt-4">
                <h2 className="text-lg font-semibold">Kategori bazında kontenjan durumu</h2>
                {categories.length === 0 ? (
                    <p className="text-sm text-ikincil">Kontenjan kategorisi tanımlanmamış.</p>
                ) : (
                    <div className="tablo-kapsayici">
                        <table className="w-full border-collapse text-left text-sm">
                            <thead>
                                <tr className="border-b border-cizgi">
                                    <th className="py-2 pr-4">Kategori</th>
                                    <th className="py-2 pr-4">Kapasite</th>
                                    <th className="py-2 pr-4">Onaylı</th>
                                    <th className="py-2 pr-4">Bekleyen</th>
                                    <th className="py-2 pr-4">Boş</th>
                                    <th className="py-2 pr-4">Yedek aday</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-cizgi">
                                {categories.map((cat) => (
                                    <tr key={cat.category}>
                                        <td className="py-2 pr-4 font-medium">{cat.category}</td>
                                        <td className="py-2 pr-4">{cat.capacity}</td>
                                        <td className="py-2 pr-4">{cat.accepted_count}</td>
                                        <td className="py-2 pr-4">{cat.pending_count}</td>
                                        <td className="py-2 pr-4">{cat.empty_count}</td>
                                        <td className="py-2 pr-4">{cat.waitlisted_count}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-4">
                <h2 className="text-lg font-semibold">Davetler</h2>
                {invitations.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz davet oluşturulmadı.</p>
                ) : (
                    <div className="tablo-kapsayici">
                        <table className="w-full border-collapse text-left text-sm">
                            <thead>
                                <tr className="border-b border-cizgi">
                                    <th className="py-2 pr-4">Aday</th>
                                    <th className="py-2 pr-4">Kategori</th>
                                    <th className="py-2 pr-4">Davet durumu</th>
                                    <th className="py-2 pr-4">Son tarih</th>
                                    <th className="py-2 pr-4">E-posta</th>
                                    <th className="py-2 pr-4">Deneme</th>
                                    <th className="py-2 pr-4">İşlem</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-cizgi">
                                {invitations.map((inv) => {
                                    const canResend = !readOnly && inv.mail_delivery_id !== null && (inv.mail_status === 'failed' || inv.mail_status === 'sent');
                                    return (
                                        <tr key={inv.id}>
                                            <td className="py-2 pr-4 font-medium">
                                                <Link className="underline" href={`${base}/basvurular/${inv.application_id}`}>
                                                    {inv.full_name}
                                                </Link>
                                            </td>
                                            <td className="py-2 pr-4">{inv.category}</td>
                                            <td className="py-2 pr-4">{invitationStatusLabel[inv.status]}</td>
                                            <td className="py-2 pr-4">{formatDate(inv.expires_at)}</td>
                                            <td className="py-2 pr-4">
                                                <div>{mailStatusLabel[inv.mail_status] ?? '—'}</div>
                                                {inv.mail_last_error && (
                                                    <div className="text-xs text-hata">{inv.mail_last_error}</div>
                                                )}
                                            </td>
                                            <td className="py-2 pr-4">{inv.mail_attempts}</td>
                                            <td className="py-2 pr-4">
                                                {canResend && (
                                                    <Form action={`${base}/kabul/postalar/${inv.mail_delivery_id}/yeniden-gonder`} method="post">
                                                        {({ processing }) => <Submit processing={processing}>Yeniden gönder</Submit>}
                                                    </Form>
                                                )}
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>
        </Shell>
    );
}
