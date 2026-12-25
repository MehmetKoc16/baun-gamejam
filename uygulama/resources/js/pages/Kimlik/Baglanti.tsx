import { Form, Link } from '@inertiajs/react';
import { Kart, Uyari } from '../../components/Arayuz';
import { Errors, kamusalButtonClass, PasswordInput, Shell } from '../../components/Kimlik';
import { clearIdentityToken, readIdentityToken } from '../../kimlikBaglantisi';
import { useEffect, useState } from 'react';

export default function Baglanti({ purpose }: { purpose: 'activation' | 'password_reset' }) {
    const activation = purpose === 'activation';
    const [token] = useState(readIdentityToken);
    useEffect(clearIdentityToken, []);

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Hesap"
            title={activation ? 'Hesabı etkinleştir' : 'Parolayı sıfırla'}
            description={
                activation
                    ? 'Hesabınızı kullanmaya başlamak için yeni bir parola belirleyin.'
                    : 'Hesabınız için yeni bir parola belirleyin.'
            }
        >
            {!token ? (
                <Kart className="max-w-lg space-y-4" padding="lg">
                    <Uyari ton="uyari">Devam etmek için e-postanızdaki bağlantıyı açın.</Uyari>
                    {!activation && (
                        <div>
                            <Link href="/parolami-unuttum" className="text-sm font-medium text-altin underline hover:text-gece-murekkep">
                                Yeni bağlantı iste
                            </Link>
                        </div>
                    )}
                </Kart>
            ) : (
                <Kart className="max-w-lg" padding="lg">
                    <Form
                        action={activation ? '/aktivasyon' : '/parola-sifirla'}
                        method="post"
                        transform={(data) => ({ ...data, token })}
                        resetOnError={['password']}
                        resetOnSuccess
                        className="space-y-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Errors errors={errors} />
                                <PasswordInput />
                                <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                    {activation ? 'Hesabı etkinleştir' : 'Yeni parolayı kaydet'}
                                </button>
                            </>
                        )}
                    </Form>
                </Kart>
            )}
        </Shell>
    );
}
