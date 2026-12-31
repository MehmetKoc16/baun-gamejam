import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { dugmeSiniflari, Kart } from '../../components/Arayuz';
import { Errors, kamusalButtonClass, Shell } from '../../components/Kimlik';
import { clearIdentityToken, readIdentityToken } from '../../kimlikBaglantisi';

type EventInfo = {
    slug: string;
    name: string;
};

export default function Dogrula({ event }: { event: EventInfo }) {
    const [token] = useState(readIdentityToken);
    useEffect(clearIdentityToken, []);

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            boy="dolu"
            title="E-posta doğrulama"
            sekme={`${event.name} — E-posta doğrulama`}
            description="E-posta doğrulamasını tamamlayarak başvuru sayfanıza geçiş yapın."
            meta={
                <Link
                    href={`/etkinlikler/${event.slug}`}
                    className="inline-flex min-h-10 items-center gap-1.5 text-xs font-medium text-[rgba(var(--murekkep-rgb),0.82)] no-underline transition hover:text-altin"
                >
                    <span aria-hidden="true">←</span>
                    <span>{event.name}</span>
                </Link>
            }
        >
            <div className="w-full max-w-lg space-y-5">
                {!token ? (
                    <>
                        <p className="text-sm leading-relaxed text-[rgba(var(--murekkep-rgb),0.84)]">
                            Devam etmek için üniversite e-postanıza gelen doğrulama bağlantısını açın.
                        </p>
                        <Kart className="space-y-4" padding="lg">
                            <Link
                                className={dugmeSiniflari('birincil', 'md', 'w-full', true)}
                                href={`/etkinlikler/${event.slug}/basvuru`}
                            >
                                Yeni bağlantı iste
                            </Link>
                        </Kart>
                    </>
                ) : (
                    <>
                        <p className="text-sm leading-relaxed text-[rgba(var(--murekkep-rgb),0.84)]">
                            E-posta doğrulamasını tamamlamak ve başvuru sayfanıza geçmek için devam edin.
                        </p>
                        <Kart className="space-y-6" padding="lg">
                            <Form
                                action={`/etkinlikler/${event.slug}/basvuru/dogrula`}
                                method="post"
                                transform={() => ({ token })}
                                className="space-y-4"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <Errors errors={errors} />
                                        <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                            Başvuru sayfama devam et
                                        </button>
                                    </>
                                )}
                            </Form>
                        </Kart>
                    </>
                )}
            </div>
        </Shell>
    );
}
