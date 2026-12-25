import { Form, Link } from '@inertiajs/react';
import { EventErrors, management, type ManagedEvent } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type ProposalItem = {
    rank: number;
    application_id: number;
    full_name: string;
    category: string;
    class_year: number;
    has_score: boolean;
    total_score: string;
    previously_rejected: boolean;
    priority_class: boolean;
    proposed_outcome: 'selected' | 'waitlisted' | 'rejected';
    waitlist_position: number | null;
    current_outcome: string;
};

type CategoryProposal = {
    category: string;
    capacity: number;
    items: ProposalItem[] | null;
};

type SelectionProposal = {
    event: ManagedEvent;
    active_rubric: number;
    waitlist_limit: number;
    priority_order: string[] | null;
    selection_open: boolean;
    categories: CategoryProposal[] | null;
};

function outcomeLabel(outcome: string, waitlistPosition: number | null): string {
    switch (outcome) {
        case 'selected':
            return 'Asil';
        case 'waitlisted':
            return waitlistPosition ? `Yedek #${waitlistPosition}` : 'Yedek';
        case 'rejected':
            return 'Reddedildi';
        default:
            return 'Kararsız';
    }
}

export default function Secim({ proposal }: { proposal: SelectionProposal }) {
    const { event } = proposal;
    const base = `${management}/${event.id}`;
    const categories = proposal.categories ?? [];

    return (
        <Shell title={`${event.name} — Seçim önerisi`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/basvurular`}>Başvurular</Link>
                <Link className="underline" href={`${base}/kriterler`}>Değerlendirme kriterleri</Link>
                <Link className="underline" href={`${base}/kabul`}>Kabul ve davetler</Link>
                <a className="underline" href={`${base}/basvurular/disa-aktar`}>CSV indir</a>
            </div>
            <EventErrors />

            <div className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                <p>
                    Aktif kriter sürümü: <strong>{proposal.active_rubric > 0 ? `v${proposal.active_rubric}` : 'Yok'}</strong>
                    {' · '}Yedek sınırı: <strong>{proposal.waitlist_limit}</strong>
                    {' · '}Öncelik sırası: <strong>{(proposal.priority_order ?? []).join(' → ')}</strong>
                </p>
                {!proposal.selection_open && (
                    <p className="text-uyari">
                        Seçim onayı yalnızca başvuru penceresi kapandıktan sonra ve sonuç yayınlanmadan önce yapılabilir.
                    </p>
                )}
            </div>

            {proposal.selection_open && (
                <Form action={`${base}/secim/onayla`} method="post">
                    {({ processing }) => (
                        <OnayDugmesi disabled={processing} tehlike={false} baslik="Liste onaylansın mı?" aciklama="Asil ve yedek kararları listedeki sıraya göre kaydedilir. Davetler ayrıca gönderilir." onayMetni="Kararları kaydet">Otomatik listeyi onayla ve kararları kaydet</OnayDugmesi>
                    )}
                </Form>
            )}

            {categories.length === 0 ? (
                <p>Kontenjan kategorisi tanımlanmamış.</p>
            ) : (
                <div className="space-y-6">
                    {categories.map((cat) => {
                        const items = cat.items ?? [];
                        return (
                            <section key={cat.category} className="space-y-3 border-t border-cizgi pt-4">
                                <h2 className="text-lg font-semibold">
                                    {cat.category} (Kontenjan: {cat.capacity})
                                </h2>
                                {items.length === 0 ? (
                                    <p className="text-sm text-ikincil">Bu kategoride gönderilmiş başvuru yok.</p>
                                ) : (
                                    <ul className="divide-y divide-cizgi">
                                        {items.map((item) => (
                                            <li key={item.application_id} className="flex flex-wrap items-center justify-between gap-3 py-2 text-sm">
                                                <div>
                                                    <p className="font-medium">
                                                        {item.rank}. · {item.full_name} ({item.class_year}. sınıf)
                                                    </p>
                                                    <p className="text-ikincil">
                                                        Puan: {item.has_score ? item.total_score : '—'}
                                                        {item.previously_rejected && ' · Önceki ret'}
                                                        {item.priority_class && ' · Öncelikli sınıf'}
                                                        {' · '}Öneri: <strong>{outcomeLabel(item.proposed_outcome, item.waitlist_position)}</strong>
                                                        {item.current_outcome && ` (Mevcut: ${outcomeLabel(item.current_outcome, null)})`}
                                                    </p>
                                                </div>
                                                <Link className="underline" href={`${base}/basvurular/${item.application_id}`}>
                                                    Detay
                                                </Link>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </section>
                        );
                    })}
                </div>
            )}
        </Shell>
    );
}
