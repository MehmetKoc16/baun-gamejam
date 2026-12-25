import { Form, Link } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { EmailInput, Errors, kamusalButtonClass, PasswordInput, Shell } from '../../components/Kimlik';

export default function Giris() {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Hesap"
            title="Giriş yap"
            description="Etkinlik yönetimi, jüri değerlendirmesi ve katılımcı ekranları için hesabınızla oturum açın."
        >
            <Kart className="max-w-lg space-y-6" padding="lg">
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
        </Shell>
    );
}
