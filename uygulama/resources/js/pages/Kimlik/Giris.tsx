import { Form, Link } from '@inertiajs/react';
import { buttonClass, EmailInput, Errors, PasswordInput, Shell } from '../../components/Kimlik';

export default function Giris() {
    return (
        <Shell title="Giriş yap">
            <Form action="/giris" method="post" resetOnError={['password']} className="max-w-sm space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Errors errors={errors} />
                        <EmailInput />
                        <PasswordInput login />
                        <button className={buttonClass} type="submit" disabled={processing}>Giriş yap</button>
                    </>
                )}
            </Form>
            <Link href="/parolami-unuttum" className="text-sm underline">Parolamı unuttum</Link>
        </Shell>
    );
}
