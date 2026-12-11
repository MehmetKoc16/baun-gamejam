import { Form } from '@inertiajs/react';
import { buttonClass, Errors, PasswordInput, Shell } from '../../components/Kimlik';

export default function Parola() {
    return (
        <Shell title="Parola değiştir">
            <Form action="/parola-degistir" method="post" resetOnError resetOnSuccess className="max-w-sm space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Errors errors={errors} />
                        <PasswordInput current />
                        <PasswordInput />
                        <button className={buttonClass} type="submit" disabled={processing}>Parolayı değiştir</button>
                    </>
                )}
            </Form>
        </Shell>
    );
}
