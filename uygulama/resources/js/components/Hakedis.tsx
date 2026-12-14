import type { EventSummary } from './Etkinlik';

export type PayoutTotals = {
    currency: string;
    minutes: number;
    amount: string;
    paid: string;
    unpaid: string;
};

type Payment = {
    paid_at: string | null;
    description: string | null;
};

export type Adjustment = Payment & {
    id: number;
    minutes_delta: number;
    amount_delta: string;
    reason: string;
    approved_at: string;
};

export type Payout = Payment & {
    id: number;
    user_id: number;
    email: string;
    role: string;
    training_id: number;
    training_title: string;
    performed_at: string;
    planned_minutes: number;
    actual_minutes: number;
    approved_minutes: number | null;
    hourly_amount: string | null;
    currency: string | null;
    amount: string | null;
    status: 'pending' | 'approved' | 'paid';
    approved_at: string | null;
    has_unpaid_adjustments: boolean;
    adjustments: Adjustment[];
};

export type TrainingOption = { id: number; title: string };

export type PayoutReport = {
    event: EventSummary;
    rows: Payout[];
    people: (PayoutTotals & { user_id: number; public_name: string; email: string; total_minutes: number })[];
    totals: PayoutTotals[];
    trainings?: TrainingOption[];
};

export const instructorRoles: Record<string, string> = {
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
};

const payoutStatuses = {
    pending: 'Ödeme bekliyor',
    approved: 'Onaylandı',
    paid: 'Ödendi',
};

export const localDate = (value: string) => new Intl.DateTimeFormat('tr-TR', {
    dateStyle: 'medium',
    timeStyle: 'short',
}).format(new Date(value));

export function localDateToISO(value: unknown): string {
    if (typeof value !== 'string' || !value) return '';
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? '' : date.toISOString();
}

export function PaymentInfo({ payment }: { payment: Payment }) {
    if (!payment.paid_at) return <p>Ödeme bekliyor</p>;
    return <p>Ödendi · {localDate(payment.paid_at)} · {payment.description}</p>;
}

export function PayoutDetails({ payout }: { payout: Payout }) {
    return (
        <div className="space-y-1 text-sm">
            <p className="font-medium">
                {payoutStatuses[payout.status]}
                {payout.has_unpaid_adjustments && ' · Bekleyen düzeltme ödemesi var'}
            </p>
            <p>{instructorRoles[payout.role]} · {localDate(payout.performed_at)}</p>
            <p>Planlanan {payout.planned_minutes} dk · Gerçekleşen {payout.actual_minutes} dk
                {payout.approved_minutes !== null && ` · Onaylanan ${payout.approved_minutes} dk`}
            </p>
            {payout.currency && (
                <p>İlk hakediş {payout.amount} {payout.currency} · Saatlik {payout.hourly_amount} {payout.currency}</p>
            )}
            {payout.paid_at && <PaymentInfo payment={payout} />}
        </div>
    );
}

export function AdjustmentDetails({ adjustment, currency }: { adjustment: Adjustment; currency: string | null }) {
    return (
        <div className="space-y-1">
            <p className="font-medium">{adjustment.minutes_delta > 0 ? '+' : ''}{adjustment.minutes_delta} dk
                {' · '}{adjustment.amount_delta} {currency} · {localDate(adjustment.approved_at)}
            </p>
            <p>{adjustment.reason}</p>
            <PaymentInfo payment={adjustment} />
        </div>
    );
}

export function TotalsTable({ totals }: { totals: PayoutTotals[] }) {
    if (!totals.length) return <p className="text-sm text-ikincil">Henüz onaylı hakediş yok.</p>;
    return (
        <div className="tablo-kapsayici">
            <table className="w-full min-w-max text-left text-sm">
                <thead className="bg-zemin-ikincil">
                    <tr>{['Para birimi', 'Net onaylı süre', 'Toplam hakediş', 'Ödenen', 'Bekleyen'].map((label) => (
                        <th key={label} scope="col" className="px-3 py-2">{label}</th>
                    ))}</tr>
                </thead>
                <tbody>{totals.map((total) => (
                    <tr key={total.currency} className="border-b border-cizgi">
                        <th scope="row" className="px-3 py-2 font-mono">{total.currency}</th>
                        <td className="px-3 py-2 font-mono">{total.minutes} dk</td>
                        <td className="px-3 py-2 font-mono">{total.amount}</td>
                        <td className="px-3 py-2 font-mono">{total.paid}</td>
                        <td className="px-3 py-2 font-mono">{total.unpaid}</td>
                    </tr>
                ))}</tbody>
            </table>
        </div>
    );
}
