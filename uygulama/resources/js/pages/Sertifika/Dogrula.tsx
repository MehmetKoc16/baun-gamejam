import { Form } from '@inertiajs/react';
import { DurumRozeti, Kart, Uyari } from '../../components/Arayuz';
import { kamusalButtonClass, kamusalInputClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';

type Verification = {
    number: string;
    status: 'gecerli' | 'iptal';
    kind_label: string;
    title: string;
    event_name: string;
    event_year: number;
    recipient_name: string;
    issued_at: string;
    revoked_at: string | null;
};

export default function Dogrula({ verification }: { verification: Verification | null }) {
    return (
        <Shell
            variant="kamusal"
            zone="kale"
            zoneLabel="Kale · Doğrulama"
            title="Sertifika doğrulama"
            description="Belge numarasını girerek sertifikanın geçerliliğini ve düzenlenme bilgilerini doğrulayabilirsiniz."
        >
            <Kart padding="lg">
                <Form action="/sertifika-dogrula" method="get" className="flex flex-wrap items-end gap-3.5">
                    {({ processing }) => (
                        <>
                            <label className="block w-full space-y-1.5 sm:max-w-lg sm:flex-1">
                                <span className="text-xs font-medium uppercase tracking-wider text-[rgba(var(--murekkep-rgb),0.74)]">
                                    Belge numarası
                                </span>
                                <input
                                    className={`${kamusalInputClass} font-mono`}
                                    name="no"
                                    defaultValue={verification?.number}
                                    placeholder="BGJ-XXXX-XXXX-XXXX-XXXX-XXXX"
                                    maxLength={40}
                                    autoComplete="off"
                                    required
                                />
                            </label>
                            <button className={kamusalButtonClass} disabled={processing}>
                                Doğrula
                            </button>
                        </>
                    )}
                </Form>
            </Kart>

            {verification && (
                <Kart className="space-y-5" padding="lg">
                    <div aria-live="polite" className="space-y-5">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Doğrulama sonucu</h2>
                            <DurumRozeti ton={verification.status === 'gecerli' ? 'basari' : 'hata'}>
                                {verification.status === 'gecerli' ? 'Geçerli belge' : 'İptal edildi'}
                            </DurumRozeti>
                        </div>

                        {verification.status === 'gecerli' ? (
                            <Uyari ton="basari" role="status">
                                <span className="font-semibold">Bu belge geçerlidir.</span>
                            </Uyari>
                        ) : (
                            <Uyari ton="hata" role="alert">
                                <span className="font-semibold">
                                    Bu belge {verification.revoked_at ? formatDate(verification.revoked_at) + ' tarihinde ' : ''}iptal edildi ve geçersizdir.
                                </span>
                            </Uyari>
                        )}

                        <dl className="divide-y divide-[rgba(var(--murekkep-rgb),0.12)] rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey/60 text-sm">
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Belge no</dt>
                                <dd className="font-mono font-semibold text-altin">{verification.number}</dd>
                            </div>
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Tür</dt>
                                <dd className="text-gece-murekkep">{verification.kind_label}</dd>
                            </div>
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Başlık</dt>
                                <dd className="font-medium text-gece-murekkep">{verification.title}</dd>
                            </div>
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Etkinlik</dt>
                                <dd className="text-gece-murekkep">
                                    {verification.event_name} ({verification.event_year})
                                </dd>
                            </div>
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Alıcı</dt>
                                <dd className="font-semibold text-gece-murekkep">{verification.recipient_name}</dd>
                            </div>
                            <div className="grid gap-1 px-4 py-3 sm:grid-cols-[12rem_1fr]">
                                <dt className="font-medium text-[rgba(var(--murekkep-rgb),0.74)]">Düzenlenme</dt>
                                <dd className="font-mono text-gece-murekkep">{formatDate(verification.issued_at)}</dd>
                            </div>
                        </dl>
                    </div>
                </Kart>
            )}
        </Shell>
    );
}
