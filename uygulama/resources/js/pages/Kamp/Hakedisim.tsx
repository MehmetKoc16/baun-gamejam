import { Link } from '@inertiajs/react';
import { AdjustmentDetails, PayoutDetails, TotalsTable, type PayoutReport } from '../../components/Hakedis';
import { Shell } from '../../components/Kimlik';

export default function Hakedisim({ report }: { report: PayoutReport }) {
    return (
        <Shell title="Hakedişim" sekme={`${report.event.name} — Hakedişim`} meta={<Link href={`/etkinlikler/${report.event.slug}`}>← {report.event.name}</Link>}>
            <Link className="text-sm underline" href={`/etkinlikler/${report.event.slug}/kamp`}>Kamp takvimi</Link>
            <section className="space-y-2">
                <h2 className="text-lg font-semibold">Toplam hakedişim</h2>
                <TotalsTable totals={report.totals} />
            </section>
            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Eğitimlerim</h2>
                {!report.rows.length && <p className="text-sm text-ikincil">Henüz hakediş kaydınız yok.</p>}
                {report.rows.map((payout) => (
                    <article key={payout.id} className="space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                        <h3 className="font-semibold">{payout.training_title}</h3>
                        <PayoutDetails payout={payout} />
                        {payout.adjustments.map((adjustment) => (
                            <div key={adjustment.id} className="border-t border-cizgi pt-3 text-sm">
                                <AdjustmentDetails adjustment={adjustment} currency={payout.currency} />
                            </div>
                        ))}
                    </article>
                ))}
            </section>
        </Shell>
    );
}
