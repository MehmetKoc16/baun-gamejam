import { Form, Link } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { EmailInput, Errors, kamusalButtonClass, Shell } from '../../components/Kimlik';

export default function SifirlamaIstegi() {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Hesap"
            title="Parola sıfırlama bağlantısı iste"
            description="Kayıtlı e-posta adresinizi girin; sıfırlama bağlantısını gönderelim."
        >
            <Kart className="max-w-lg space-y-6" padding="lg">
                <Form action="/parolami-unuttum" method="post" resetOnSuccess className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <EmailInput />
                            <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                Bağlantı iste
                            </button>
                        </>
                    )}
                </Form>
                <div className="border-t border-[rgba(var(--murekkep-rgb),0.14)] pt-4 text-sm">
                    <Link href="/giris" className="font-medium text-altin underline hover:text-gece-murekkep">
                        Giriş sayfasına dön
                    </Link>
                </div>
            </Kart>
        </Shell>
    );
}
