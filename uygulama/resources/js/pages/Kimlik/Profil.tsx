import { Form, Link } from '@inertiajs/react';
import { Alan, dugmeSiniflari, Kart, Uyari } from '../../components/Arayuz';
import { inputClass, Shell } from '../../components/Kimlik';

type ProfilBilgisi = {
    name: string;
    email: string;
    phone: string | null;
    github_url: string | null;
    bio: string | null;
    archive_name_consent: boolean;
};

export default function Profil({ profile }: { profile: ProfilBilgisi }) {
    return (
        <Shell title="Profilim" description="Hesap bilgilerinizi düzenleyin.">
            <Kart className="max-w-2xl" padding="lg">
                <Form action="/profil" method="put" className="space-y-5">
                    {({ errors, processing }) => (
                        <>
                            <Alan label="Ad" htmlFor="name" error={errors.name} hint="Yeni ad bundan sonraki etkinliklerde görünür.">
                                <input className={inputClass} id="name" name="name" defaultValue={profile.name} minLength={2} maxLength={100} autoComplete="name" required />
                            </Alan>
                            <Alan label="E-posta" htmlFor="email" hint="E-posta adresi hesap güvenliği nedeniyle bu sayfadan değiştirilemez.">
                                <input className={`${inputClass} opacity-70`} id="email" value={profile.email} readOnly />
                            </Alan>
                            <Alan label="Telefon" htmlFor="phone" error={errors.phone}>
                                <input className={inputClass} id="phone" name="phone" type="tel" defaultValue={profile.phone ?? ''} maxLength={32} autoComplete="tel" />
                            </Alan>
                            <Alan label="GitHub profili" htmlFor="github_url" error={errors.github_url} hint="Örnek: https://github.com/kullanici">
                                <input className={inputClass} id="github_url" name="github_url" type="url" defaultValue={profile.github_url ?? ''} maxLength={255} autoComplete="url" />
                            </Alan>
                            <Alan label="Kısa tanıtım" htmlFor="bio" error={errors.bio}>
                                <textarea className={`${inputClass} min-h-28`} id="bio" name="bio" defaultValue={profile.bio ?? ''} maxLength={500} />
                            </Alan>
                            <label className="flex items-start gap-3 text-sm text-murekkep">
                                <input className="mt-1 size-4 accent-vurgu-koyu" type="checkbox" name="archive_name_consent" value="true" defaultChecked={profile.archive_name_consent} />
                                <span>Etkinlik arşivlerinde adım görünsün.</span>
                            </label>
                            {errors.archive_name_consent && <Uyari ton="hata">{errors.archive_name_consent}</Uyari>}
                            <div className="flex flex-wrap items-center gap-3">
                                <button type="submit" disabled={processing} className={dugmeSiniflari('birincil')}>Kaydet</button>
                                <Link className={dugmeSiniflari('ikincil')} href="/parola-degistir">Parola değiştir</Link>
                                <Link className={dugmeSiniflari('ikincil')} href="/oturumlar">Oturumlar</Link>
                            </div>
                        </>
                    )}
                </Form>
            </Kart>
        </Shell>
    );
}
