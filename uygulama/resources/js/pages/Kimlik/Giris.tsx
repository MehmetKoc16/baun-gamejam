import { Form, Link } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { EmailInput, Errors, kamusalButtonClass, PasswordInput, Shell } from '../../components/Kimlik';

type Ornek = { key: string; role: string; note: string };

function OrnekHesaplar({ samples }: { samples: Ornek[] }) {
    return (
        <Kart className="w-full max-w-lg" padding="lg">
            <h2 className="font-baslik text-xl font-bold">Örnek hesapla gir</h2>
            <p className="mt-1 text-sm leading-relaxed text-ikincil">
                Parola gerekmez. Bu hesaplar herkese açıktır ve veriler örnektir; gerçek bilgi girmeyin.
            </p>
            <ul className="mt-4 divide-y divide-cizgi border-t border-cizgi">
                {samples.map((sample) => (
                    <li key={sample.key}>
                        <Form action={`/giris/ornek/${sample.key}`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="group flex min-h-14 w-full items-center justify-between gap-4 border-0 bg-transparent px-1 py-2 text-left disabled:opacity-60"
                                >
                                    <span className="min-w-0">
                                        <span className="block font-semibold text-murekkep">{sample.role}</span>
                                        <span className="block text-sm text-ikincil">{sample.note}</span>
                                    </span>
                                    <span className="shrink-0 text-sm font-semibold text-altin group-hover:underline">
                                        {processing ? 'Açılıyor' : 'Gir'} <span aria-hidden="true">→</span>
                                    </span>
                                </button>
                            )}
                        </Form>
                    </li>
                ))}
            </ul>
        </Kart>
    );
}

export default function Giris({ samples }: { samples: Ornek[] | null }) {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            boy="dolu"
            title="Giriş yap"
            description="Etkinlik yönetimi, jüri değerlendirmesi ve katılımcı ekranları için hesabınızla oturum açın."
        >
            <div className="flex flex-col items-start gap-6 lg:flex-row">
            <Kart className="w-full max-w-lg space-y-6" padding="lg">
                <Form action="/giris" method="post" resetOnError={['password']} className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <EmailInput />
                            <PasswordInput login />
                            <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                Giriş yap
                            </button>
                        </>
                    )}
                </Form>
                <div className="border-t border-[rgba(var(--murekkep-rgb),0.14)] pt-4 text-sm">
                    <Link href="/parolami-unuttum" className="font-medium text-altin underline hover:text-gece-murekkep">
                        Parolamı unuttum
                    </Link>
                </div>
            </Kart>
            {samples && samples.length > 0 && <OrnekHesaplar samples={samples} />}
            </div>
        </Shell>
    );
}
