import { Form } from '@inertiajs/react';
import { Kart } from '../../components/Arayuz';
import { Errors, kamusalButtonClass, PasswordInput, Shell } from '../../components/Kimlik';

export default function Parola() {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Hesap"
            title="Parola değiştir"
            description="Mevcut parolanızı doğrulayarak yeni bir parola belirleyebilirsiniz."
        >
            <Kart className="max-w-lg" padding="lg">
                <Form action="/parola-degistir" method="post" resetOnError resetOnSuccess className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <PasswordInput current />
                            <PasswordInput />
                            <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                Parolayı değiştir
                            </button>
                        </>
                    )}
                </Form>
            </Kart>
        </Shell>
    );
}
