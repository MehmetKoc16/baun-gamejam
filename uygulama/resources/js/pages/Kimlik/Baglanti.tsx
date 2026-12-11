import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { buttonClass, Errors, PasswordInput, Shell } from '../../components/Kimlik';
import { clearIdentityToken, readIdentityToken } from '../../kimlikBaglantisi';

export default function Baglanti({ purpose }: { purpose: 'activation' | 'password_reset' }) {
    const activation = purpose === 'activation';
    const [token] = useState(readIdentityToken);
    useEffect(clearIdentityToken, []);

    return (
        <Shell title={activation ? 'Hesabı etkinleştir' : 'Parolayı sıfırla'}>
            {!token ? (
                <div className="space-y-3">
                    <p>Devam etmek için e-postanızdaki bağlantıyı açın.</p>
                    {!activation && <Link href="/parolami-unuttum" className="underline">Yeni bağlantı iste</Link>}
                </div>
            ) : (
                <Form
                    action={activation ? '/aktivasyon' : '/parola-sifirla'}
                    method="post"
                    transform={(data) => ({ ...data, token })}
                    resetOnError={['password']}
                    resetOnSuccess
                    className="max-w-sm space-y-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <PasswordInput />
                            <button className={buttonClass} type="submit" disabled={processing}>
                                {activation ? 'Hesabı etkinleştir' : 'Yeni parolayı kaydet'}
                            </button>
                        </>
                    )}
                </Form>
            )}
        </Shell>
    );
}
