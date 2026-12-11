import { Form, Link } from '@inertiajs/react';
import { buttonClass, EmailInput, Errors, Shell } from '../../components/Kimlik';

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
        <Shell title={`${event.name} — Başvuru`}>
            <Link className="underline" href={`/etkinlikler/${event.slug}`}>Etkinlik sayfasına dön</Link>
            {!emailEnabled ? (
                <p className="rounded bg-slate-100 p-4">
                    Bu etkinlik için başvuru e-posta doğrulaması henüz yapılandırılmamış. Başvurular şu anda kapalıdır.
                </p>
            ) : (
                <div className="max-w-md space-y-4">
                    <p>
                        Başvuru yapmak veya mevcut başvurunuzu takip etmek için üniversite e-posta adresinizi girin.
                        Adresiniz uygunsa 30 dakika geçerli tek kullanımlık bir giriş bağlantısı gönderilecektir.
                    </p>
                    {!windowOpen && (
                        <p className="rounded bg-amber-50 p-3 text-sm text-amber-900">
                            Başvuru penceresi şu anda açık değil; ancak mevcut başvurunuzun durumunu görüntülemek için giriş yapabilirsiniz.
                        </p>
                    )}
                    <Form action={`/etkinlikler/${event.slug}/basvuru`} method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Errors errors={errors} />
                                <EmailInput />
                                <button className={buttonClass} type="submit" disabled={processing}>
                                    Doğrulama bağlantısı gönder
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            )}
        </Shell>
    );
}
