import { Form, Link, usePage } from '@inertiajs/react';
import { dugmeSiniflari, Kart, Uyari } from '../../components/Arayuz';
import { EmailInput, Errors, kamusalButtonClass, Shell } from '../../components/Kimlik';

type EventInfo = {
    slug: string;
    name: string;
    event_year: number;
};

type Props = {
    event: EventInfo;
    emailEnabled: boolean;
    emailDomains: string[] | null;
    windowOpen: boolean;
    hasOwn: boolean;
    demo: boolean;
};

export default function Giris({ event, emailEnabled, emailDomains, windowOpen, hasOwn, demo }: Props) {
    const { flash } = usePage();
    const demoLink = typeof flash.demo_link === 'string' ? flash.demo_link : '';
    const alanlar = (emailDomains ?? []).map((alan) => `@${alan}`).join(', ');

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
                        {hasOwn && (
                            <Uyari ton="bilgi" title="Bu etkinliğe başvurunuz var">
                                <Link className="font-semibold underline" href={`/etkinlikler/${event.slug}/basvurum`}>Başvurumu göster</Link>
                            </Uyari>
                        )}
                        {!demoLink && (
                        <p className="text-sm leading-relaxed text-[rgba(var(--murekkep-rgb),0.84)]">
                            Başvuru yapmak veya mevcut başvurunuzu takip etmek için üniversite e-posta adresinizi girin.
                            Adresiniz uygunsa 30 dakika geçerli tek kullanımlık bir giriş bağlantısı gönderilecektir.
                        </p>
                        )}
                        {!windowOpen && (
                            <Uyari ton="uyari">
                                Başvuru penceresi şu anda açık değil; ancak mevcut başvurunuzun durumunu görüntülemek için giriş yapabilirsiniz.
                            </Uyari>
                        )}
                        {demoLink ? (
                            <Kart className="space-y-4" padding="lg">
                                <h2 className="font-baslik text-xl font-bold">Doğrulama bağlantınız hazır</h2>
                                <p className="text-sm leading-relaxed text-ikincil">
                                    Normalde bu bağlantı e-postanıza gelir. Demo sürümü e-posta göndermediği için buradan açabilirsiniz.
                                </p>
                                <a className={dugmeSiniflari('birincil', 'md', 'w-full', true)} href={demoLink}>Bağlantıyı aç</a>
                            </Kart>
                        ) : (
                        <Kart className="space-y-6" padding="lg">
                            <Form action={`/etkinlikler/${event.slug}/basvuru`} method="post" className="space-y-4">
                                {({ errors, processing }) => (
                                    <>
                                        <Errors errors={errors} />
                                        <EmailInput />
                                        {alanlar && <p className="text-sm text-ikincil">Kabul edilen adresler: <strong className="font-mono font-medium">{alanlar}</strong></p>}
                                        <button className={`${kamusalButtonClass} w-full`} type="submit" disabled={processing}>
                                            Doğrulama bağlantısı gönder
                                        </button>
                                    </>
                                )}
                            </Form>
                            {demo && (
                                <p className="border-t border-cizgi pt-4 text-sm leading-relaxed text-ikincil">
                                    Demo sürümüdür: e-posta gönderilmez, bağlantı bu sayfada açılır. Denemek için{' '}
                                    <span className="font-mono">deneme@{emailDomains?.[0]}</span> gibi bir adres yazın; gerçek bilgi girmeyin.
                                    Hesabı olan adaylar{' '}<Link className="underline" href="/giris">giriş yaparak</Link> başvurusunu görür.
                                </p>
                            )}
                        </Kart>
                        )}
                    </>
                )}
            </div>
        </Shell>
    );
}
