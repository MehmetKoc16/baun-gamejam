import { Form, Link } from '@inertiajs/react';
import { Kart, Uyari } from '../../components/Arayuz';
import { EmailInput, Errors, kamusalButtonClass, Shell } from '../../components/Kimlik';

type EventInfo = {
    slug: string;
    name: string;
    event_year: number;
};

type Props = {
    event: EventInfo;
    emailEnabled: boolean;
    windowOpen: boolean;
};

export default function Giris({ event, emailEnabled, windowOpen }: Props) {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            boy="dolu"
            title="Başvuru"
            sekme={`${event.name} — Başvuru`}
            description="Üniversite e-posta adresinizle tek kullanımlık doğrulama bağlantısı alın."
            meta={
                <>
                    <Link
                        href={`/etkinlikler/${event.slug}`}
                        className="inline-flex min-h-10 items-center gap-1.5 text-xs font-medium text-[rgba(var(--murekkep-rgb),0.82)] no-underline transition hover:text-altin"
                    >
                        <span aria-hidden="true">←</span>
                        <span>{event.name}</span>
                    </Link>
                    <span className="font-mono text-altin">{event.event_year}</span>
                </>
            }
        >
            <div className="w-full max-w-lg space-y-5">
                {!emailEnabled ? (
                    <Uyari ton="uyari">
                        Bu etkinlik için başvuru e-posta doğrulaması henüz yapılandırılmamış. Başvurular şu anda kapalıdır.
                    </Uyari>
                ) : (
                    <>
                        <p className="text-sm leading-relaxed text-[rgba(var(--murekkep-rgb),0.84)]">
                            Başvuru yapmak veya mevcut başvurunuzu takip etmek için üniversite e-posta adresinizi girin.
                            Adresiniz uygunsa 30 dakika geçerli tek kullanımlık bir giriş bağlantısı gönderilecektir.
                        </p>
                        {!windowOpen && (
                            <Uyari ton="uyari">
                                Başvuru penceresi şu anda açık değil; ancak mevcut başvurunuzun durumunu görüntülemek için giriş yapabilirsiniz.
                            </Uyari>
                        )}
                        <Kart className="space-y-6" padding="lg">
                            <Form action={`/etkinlikler/${event.slug}/basvuru`} method="post" className="space-y-4">
                                {({ errors, processing }) => (
                                    <>
                                        <Errors errors={errors} />
                                        <EmailInput />
                                        <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                            Doğrulama bağlantısı gönder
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
