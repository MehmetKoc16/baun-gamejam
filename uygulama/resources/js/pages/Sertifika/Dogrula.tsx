import { Form } from '@inertiajs/react';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';

type Verification = {
    number: string; status: 'gecerli' | 'iptal'; kind_label: string; title: string; event_name: string; event_year: number;
    recipient_name: string; issued_at: string; revoked_at: string | null;
};

export default function Dogrula({ verification }: { verification: Verification | null }) {
    return (
        <Shell title="Sertifika doğrulama">
            <Form action="/sertifika-dogrula" method="get" className="flex flex-wrap items-end gap-3">
                {({ processing }) => (
                    <>
                        <label className="block w-full space-y-1 sm:w-96">
                            <span>Belge numarası</span>
                            <input className={inputClass} name="no" defaultValue={verification?.number} placeholder="BGJ-XXXX-XXXX-XXXX-XXXX-XXXX"
                                maxLength={40} autoComplete="off" required />
                        </label>
                        <button className={buttonClass} disabled={processing}>Doğrula</button>
                    </>
                )}
            </Form>
            {verification && (
                <section className="space-y-2 rounded border border-slate-300 p-4" aria-live="polite">
                    {verification.status === 'gecerli' ? (
                        <p role="status" className="font-semibold text-green-800">Bu belge geçerlidir.</p>
                    ) : (
                        <p role="alert" className="font-semibold text-red-800">
                            Bu belge {verification.revoked_at ? formatDate(verification.revoked_at) + ' tarihinde ' : ''}iptal edildi ve geçersizdir.
                        </p>
                    )}
                    <dl className="grid gap-x-4 gap-y-1 sm:grid-cols-[max-content_1fr]">
                        <dt className="font-medium">Belge no</dt><dd className="font-mono">{verification.number}</dd>
                        <dt className="font-medium">Tür</dt><dd>{verification.kind_label}</dd>
                        <dt className="font-medium">Başlık</dt><dd>{verification.title}</dd>
                        <dt className="font-medium">Etkinlik</dt><dd>{verification.event_name} ({verification.event_year})</dd>
                        <dt className="font-medium">Alıcı</dt><dd>{verification.recipient_name}</dd>
                        <dt className="font-medium">Düzenlenme</dt><dd>{formatDate(verification.issued_at)}</dd>
                    </dl>
                </section>
            )}
        </Shell>
    );
}
