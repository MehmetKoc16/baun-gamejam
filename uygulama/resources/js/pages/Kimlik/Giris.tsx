import { Form, Link } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { buttonClass, EmailInput, Errors, PasswordInput, Shell } from '../../components/Kimlik';

export default function Giris() {
    return (
        <Shell
            title="Giriş yap"
            description="Etkinlik yönetimi, jüri değerlendirmesi ve katılımcı ekranları için hesabınızla oturum açın."
        >
            <Kart className="max-w-md space-y-5" padding="lg">
                <Form action="/giris" method="post" resetOnError={['password']} className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <EmailInput />
                            <PasswordInput login />
                            <button className={`${buttonClass} w-full`} type="submit" disabled={processing}>
                                Giriş yap
                            </button>
                        </>
                    )}
                </Form>
                <div className="border-t border-cizgi pt-4 text-sm">
                    <Link href="/parolami-unuttum" className="font-medium underline">
                        Parolamı unuttum
                    </Link>
                </div>
            </Kart>
        </Shell>
    );
}
