import { Form } from '@inertiajs/react';
import { buttonClass, EmailInput, Errors, Shell } from '../../components/Kimlik';

export default function SifirlamaIstegi() {
    return (
        <Shell title="Parola sıfırlama bağlantısı iste">
            <Form action="/parolami-unuttum" method="post" resetOnSuccess className="max-w-sm space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Errors errors={errors} />
                        <EmailInput />
                        <button className={buttonClass} type="submit" disabled={processing}>Bağlantı iste</button>
                    </>
                )}
            </Form>
        </Shell>
    );
}
