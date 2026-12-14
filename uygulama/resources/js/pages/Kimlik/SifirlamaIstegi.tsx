import { Form, Link } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { buttonClass, EmailInput, Errors, Shell } from '../../components/Kimlik';

export default function SifirlamaIstegi() {
    return (
        <Shell
            title="Parola sıfırlama bağlantısı iste"
            description="Kayıtlı e-posta adresinizi girin; sıfırlama bağlantısını gönderelim."
        >
            <Kart className="max-w-md space-y-5" padding="lg">
                <Form action="/parolami-unuttum" method="post" resetOnSuccess className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <EmailInput />
                            <button className={`${buttonClass} w-full`} type="submit" disabled={processing}>
                                Bağlantı iste
                            </button>
                        </>
                    )}
                </Form>
                <div className="border-t border-cizgi pt-4 text-sm">
                    <Link href="/giris" className="font-medium underline">
                        Giriş sayfasına dön
                    </Link>
                </div>
            </Kart>
        </Shell>
    );
}
