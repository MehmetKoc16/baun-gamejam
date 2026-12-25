import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { management } from '../../components/Etkinlik';
import { AdjustmentDetails, localDateToISO, PayoutDetails, TotalsTable, type PayoutReport } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

function PayoutForm({ action, method = 'post', children, label, payment = false, confirm }: {
    action: string;
    method?: 'post' | 'put';
    children?: ReactNode;
    label: string;
    payment?: boolean;
    confirm?: { baslik: string; aciklama: string };
}) {
    return (
        <Form
            action={action}
            method={method}
            className="space-y-2"
            options={{ preserveScroll: true }}
            transform={payment ? (data) => ({ ...data, paid_at: localDateToISO(data.paid_at) }) : undefined}
        >
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <div className="flex flex-wrap items-end gap-3">
                        {children}
                        {confirm ? (
                            <OnayDugmesi disabled={processing} tehlike={false} baslik={confirm.baslik} aciklama={confirm.aciklama} onayMetni={payment ? 'Ödemeyi kaydet' : 'Onayla'}>{label}</OnayDugmesi>
                        ) : (
                            <button className={buttonClass} type="submit" disabled={processing}>{label}</button>
                        )}
                    </div>
                </>
            )}
        </Form>
    );
}

function PaymentForm({ action, adjustmentID }: { action: string; adjustmentID?: number }) {
    return (
        <PayoutForm action={action} label={adjustmentID ? 'Düzeltme ödemesini kaydet' : 'İlk ödemeyi kaydet'} payment
            confirm={{ baslik: 'Ödeme kaydedilsin mi?', aciklama: 'Ödeme kaydı sonradan değiştirilemez ve silinemez.' }}>
            {adjustmentID && <input type="hidden" name="adjustment_id" value={adjustmentID} />}
            <label className="space-y-1">Ödeme tarihi
                <input className={inputClass} name="paid_at" type="datetime-local" required />
            </label>
            <label className="space-y-1">Açıklama
                <input className={inputClass} name="description" required />
            </label>
        </PayoutForm>
    );
}

export default function Hakedisler({ report }: { report: PayoutReport }) {
    const base = `${management}/${report.event.id}`;
    const payoutURL = `${base}/hakedisler`;
    const people = Map.groupBy(report.people, (person) => person.user_id);

    return (
        <Shell title={`${report.event.name} — Hakedişler`}>
            <nav className="flex flex-wrap gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/tarifeler`}>Ücret tarifeleri</Link>
                <a className="underline" href={`${payoutURL}/disa-aktar`}>CSV indir</a>
            </nav>

            {Boolean(report.trainings?.length) && (
                <section className="space-y-3">
                    <h2 className="text-lg font-semibold">Tamamlanan eğitimler</h2>
                    <ul className="space-y-2">
                        {report.trainings?.map((training) => (
                            <li className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-cizgi bg-kart p-3" key={training.id}>
                                <span>{training.title}</span>
                                <PayoutForm action={`${base}/egitimler/${training.id}/hakedisler`} label="Hakedişleri oluştur" />
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Etkinliğin toplam eğitim maliyeti</h2>
                <TotalsTable totals={report.totals} />
            </section>
            {people.size > 0 && (
                <section className="space-y-3">
                    <h2 className="text-lg font-semibold">Kişi bazında hakediş</h2>
                    {[...people].map(([id, totals]) => (
                        <details key={id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                            <summary className="cursor-pointer text-sm font-medium">
                                {totals[0].public_name} · {totals[0].email} · {totals[0].total_minutes} dk
                            </summary>
                            <TotalsTable totals={totals} />
                        </details>
                    ))}
                </section>
            )}

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Eğitim hakedişleri</h2>
                {!report.rows.length && <p className="text-sm text-ikincil">Henüz hakediş oluşturulmadı.</p>}
                {report.rows.map((payout) => {
                    const url = `${payoutURL}/${payout.id}`;
                    return (
                        <article key={payout.id} className="space-y-4 rounded-lg border border-cizgi bg-kart p-4">
                            <h3 className="font-semibold">{payout.training_title} · {payout.email}</h3>
                            <PayoutDetails payout={payout} />
                            {payout.status === 'pending' ? (
                                <div className="flex flex-wrap items-end gap-3">
                                    <PayoutForm action={`${url}/sure`} method="put" label="Süreyi kaydet">
                                        <label className="space-y-1">Gerçekleşen dakika
                                            <input className={inputClass} name="actual_minutes" type="number" min={1} max={2147483647}
                                                defaultValue={payout.actual_minutes} required />
                                        </label>
                                    </PayoutForm>
                                    <PayoutForm action={`${url}/onayla`} label="Kaydedilen süreyi onayla"
                                        confirm={{ baslik: 'Hakediş onaylansın mı?', aciklama: 'Onaydan sonra süre ve ücret kilitlenir; değişiklik yalnız düzeltme kaydıyla yapılır.' }} />
                                </div>
                            ) : (
                                <div className="space-y-4 text-sm">
                                    {!payout.paid_at && <PaymentForm action={`${url}/odemeler`} />}
                                    <details className="space-y-2 border-t border-cizgi pt-3">
                                        <summary className="cursor-pointer font-medium">Süre düzeltmesi ekle</summary>
                                        <PayoutForm action={`${url}/duzeltmeler`} label="Düzeltmeyi kaydet">
                                            <label className="space-y-1">Dakika farkı (+/−)
                                                <input className={inputClass} name="minutes_delta" type="number"
                                                    min={-2147483648} max={2147483647} required />
                                            </label>
                                            <label className="space-y-1">Düzeltme gerekçesi
                                                <input className={inputClass} name="reason" required />
                                            </label>
                                        </PayoutForm>
                                    </details>
                                    {payout.adjustments.map((adjustment) => (
                                        <div key={adjustment.id} className="space-y-2 border-t border-cizgi pt-3">
                                            <AdjustmentDetails adjustment={adjustment} currency={payout.currency} />
                                            {!adjustment.paid_at && <PaymentForm action={`${url}/odemeler`} adjustmentID={adjustment.id} />}
                                        </div>
                                    ))}
                                </div>
                            )}
                        </article>
                    );
                })}
            </section>
        </Shell>
    );
}
