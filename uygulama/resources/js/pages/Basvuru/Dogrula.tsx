import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { buttonClass, Errors, Shell } from '../../components/Kimlik';
import { clearIdentityToken, readIdentityToken } from '../../kimlikBaglantisi';

type EventInfo = {
    slug: string;
    name: string;
};

export default function Dogrula({ event }: { event: EventInfo }) {
    const [token] = useState(readIdentityToken);
    useEffect(clearIdentityToken, []);

    return (
        <Shell title={`${event.name} — E-posta doğrulama`}>
            {!token ? (
                <div className="space-y-3">
                    <p>Devam etmek için üniversite e-postanıza gelen doğrulama bağlantısını açın.</p>
                    <Link className="underline" href={`/etkinlikler/${event.slug}/basvuru`}>Yeni bağlantı iste</Link>
                </div>
            ) : (
                <Form
                    action={`/etkinlikler/${event.slug}/basvuru/dogrula`}
                    method="post"
                    transform={() => ({ token })}
                    className="max-w-sm space-y-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <p>E-posta doğrulamasını tamamlamak ve başvuru sayfanıza geçmek için devam edin.</p>
                            <button className={buttonClass} type="submit" disabled={processing}>
                                Başvuru sayfama devam et
                            </button>
                        </>
                    )}
                </Form>
            )}
        </Shell>
    );
}
