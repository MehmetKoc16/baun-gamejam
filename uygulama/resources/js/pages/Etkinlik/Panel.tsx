import { Form, Link } from '@inertiajs/react';
import { EventErrors, EventFields, management, statuses, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { EmailInput, inputClass, Shell } from '../../components/Kimlik';

const roles: Record<string, string> = {
    organizer: 'Organizatör',
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
    judge: 'Jüri',
    participant: 'Katılımcı',
    applicant: 'Başvuru sahibi',
    visitor: 'Ziyaretçi',
};

const settingFields = [
    { key: 'saat_dilimi', label: 'Saat dilimi', hint: '"Europe/Istanbul"' },
    { key: 'takim_boyutu', label: 'Takım boyutu', hint: '{"min": 2, "max": 5}' },
    { key: 'oncelikli_siniflar', label: 'Öncelikli sınıflar', hint: '[2, 3]' },
    { key: 'oncelik_sirasi', label: 'Öncelik sırası', hint: '["onceki_ret","oncelikli_sinif","puan"]' },
    { key: 'yedek_sayisi', label: 'Yedek liste sayısı', hint: '5' },
    { key: 'onay_suresi_saat', label: 'Davet onay süresi (saat)', hint: '72' },
    { key: 'notlar_paylasimli', label: 'Organizatör notları paylaşımlı', hint: 'false' },
    { key: 'devam_esigi_yuzde', label: 'Devam eşiği (%)', hint: '70' },
    { key: 'devamsizlik_uyari_yuzde', label: 'Devamsızlık uyarı eşiği (%)', hint: '80' },
    { key: 'qr_gecerlilik_saniye', label: 'QR geçerlilik süresi (sn)', hint: '30' },
    { key: 'izinli_eposta_alanlari', label: 'İzinli e-posta alanları', hint: '["ogr.ornek.edu.tr"]' },
    { key: 'yaratici_girdi_turleri', label: 'Yaratıcı girdi türleri', hint: '{"kavram":2,"renk":2,"cumle":1}' },
    { key: 'yaratici_girdi_son_tarihi', label: 'Yaratıcı girdi son tarihi', hint: '"2027-03-14T18:00:00+03:00"' },
    { key: 'takim_kurallari', label: 'Takım kuralları', hint: '{"takim_sayisi":8,"kategori_dagilimi":{"programci":2,"tasarimci":1}}' },
    { key: 'aktif_juri_kriter_surumu', label: 'Aktif jüri kriter sürümü', hint: '1' },
    { key: 'esitlik_kurallari', label: 'Jüri eşitlik kuralları', hint: '["en_yuksek_medyan","erken_teslim"]' },
    { key: 'odul_kategorileri', label: 'Ödül kategorileri', hint: '[{"key":"birinci","title":"Birincilik","kaynak":"genel","adet":1}]' },
    { key: 'medya_on_onay', label: 'Medya paylaşımları ön onaylı', hint: 'true' },
    { key: 'medya_gunluk_sinir', label: 'Kişi başı günlük paylaşım sınırı', hint: '20' },
    { key: 'sertifika_kosullari', label: 'Sertifika koşulları', hint: '{"devam_esigi_yuzde":70,"teslim_zorunlu":false,"juri_tum_degerlendirmeler":true}' },
    { key: 'hatirlatma_saatleri', label: 'Hatırlatma saatleri (0 kapatır)', hint: '{"egitim":24,"teslim":24,"kabul":24}' },
    { key: 'halk_oyu_penceresi', label: 'Halk oyu penceresi', hint: '{"baslangic":"2027-03-16T13:00:00+03:00","bitis":"2027-03-17T12:00:00+03:00"}' },
];

type Member = { id: number; user_id?: number; public_name: string; role: string; revoked_at: string | null };
type Setting = { key: string; value: string };
type Quota = { category: string; capacity: number; accepted_count: number };
type Props = { event: ManagedEvent; members: Member[] | null; settings: Setting[] | null; quotas: Quota[] | null; can_manage_finance: boolean; can_see_finance: boolean };

const sectionClass = 'space-y-4 border-t border-slate-300 pt-5';
const controlsClass = 'flex flex-wrap items-end gap-3';

function Members({ base, readOnly, members }: { base: string; readOnly: boolean; members: Member[] }) {
    return (
        <section className={sectionClass}>
            <h2 className="text-lg font-semibold">Üyeler ve roller</h2>
            {!readOnly && (
                <Form action={base + '/uyeler'} method="post" className={controlsClass} resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <EmailInput />
                            <label className="block space-y-1">
                                <span>Rol</span>
                                <select className={inputClass} name="role" defaultValue="" required>
                                    <option value="" disabled>Rol seçin</option>
                                    {Object.entries(roles).map(([role, label]) => <option key={role} value={role}>{label}</option>)}
                                </select>
                            </label>
                            <Submit processing={processing}>Rol ver</Submit>
                        </>
                    )}
                </Form>
            )}
            {members.length === 0 && <p>Üyelik kaydı bulunmuyor.</p>}
            <ul className="divide-y divide-slate-200">
                {members.map((member) => (
                    <li key={member.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                        <span>{member.public_name} · {roles[member.role]}{member.user_id && ` · Kullanıcı no ${member.user_id}`}{member.revoked_at && ' · Geri alındı'}</span>
                        {!readOnly && !member.revoked_at && (
                            <Form action={base + '/uyeler/' + member.id} method="delete">
                                {({ processing }) => <Submit processing={processing}>Rolü geri al</Submit>}
                            </Form>
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Settings({ base, readOnly, settings, canManageFinance }: { base: string; readOnly: boolean; settings: Setting[]; canManageFinance: boolean }) {
    const fields = canManageFinance
        ? [...settingFields, { key: 'mali_yetkili_kullanicilar', label: 'Mali yetkili organizatörlerin kullanıcı numaraları (JSON listesi)', hint: '[1, 2]' }]
        : settingFields;
    return (
        <section className={sectionClass}>
            <h2 className="text-lg font-semibold">Ayarlar</h2>
            <div className="space-y-4">
                {fields.map(({ key, label, hint }) => {
                    const value = settings.find((setting) => setting.key === key)?.value;
                    return (
                        <Form key={key + (value ?? '')} action={base + '/ayarlar'} method="post" className={controlsClass}>
                            {({ processing }) => (
                                <>
                                    <input name="key" type="hidden" value={key} />
                                    <label className="block w-full space-y-1 sm:w-72">
                                        <span>{label}</span>
                                        <input className={inputClass} name="value" defaultValue={value} placeholder={readOnly ? 'Ayarlanmadı' : hint} maxLength={4096} readOnly={readOnly} required />
                                    </label>
                                    {!readOnly && <Submit processing={processing}>Kaydet</Submit>}
                                </>
                            )}
                        </Form>
                    );
                })}
            </div>
        </section>
    );
}

function Quotas({ base, readOnly, quotas }: { base: string; readOnly: boolean; quotas: Quota[] }) {
    const action = base + '/kontenjanlar';
    return (
        <section className={sectionClass}>
            <h2 className="text-lg font-semibold">Kontenjanlar</h2>
            {quotas.length === 0 && <p>Kontenjan tanımlanmadı.</p>}
            <ul className="space-y-3">
                {quotas.map(({ category, capacity, accepted_count }) => (
                    <li key={category}>
                        <Form key={capacity} action={action} method="post" className={controlsClass}>
                            {({ processing }) => (
                                <>
                                    <input name="category" type="hidden" value={category} />
                                    <label className="block space-y-1">
                                        <span>{category} · {accepted_count} kabul</span>
                                        <input className={inputClass} name="capacity" type="number" min={accepted_count} max={2147483647} defaultValue={capacity} readOnly={readOnly} required />
                                    </label>
                                    {!readOnly && <Submit processing={processing}>Kapasiteyi kaydet</Submit>}
                                </>
                            )}
                        </Form>
                    </li>
                ))}
            </ul>
            {!readOnly && (
                <Form action={action} method="post" className={controlsClass} resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <label className="block space-y-1">
                                <span>Kategori</span>
                                <input className={inputClass} name="category" placeholder="programci" required />
                            </label>
                            <label className="block space-y-1">
                                <span>Kapasite</span>
                                <input className={inputClass} name="capacity" type="number" min="0" max={2147483647} required />
                            </label>
                            <Submit processing={processing}>Kategori ekle</Submit>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}

export default function Panel({ event, members, settings, quotas, can_manage_finance, can_see_finance }: Props) {
    const base = management + '/' + event.id;
    const readOnly = event.status === 'archived';
    return (
        <Shell title={event.name}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={management}>Etkinlik yönetimi</Link>
                <span>{statuses[event.status]}</span>
                <Link className="underline" href={base + '/basvurular'}>Başvurular</Link>
                <Link className="underline" href={base + '/form'}>Başvuru formu</Link>
                <Link className="underline" href={base + '/kriterler'}>Değerlendirme kriterleri</Link>
                <Link className="underline" href={base + '/secim'}>Seçim önerisi</Link>
                <Link className="underline" href={base + '/kabul'}>Kabul ve davetler</Link>
                <Link className="underline" href={base + '/egitimler'}>Eğitim kampı</Link>
                <Link className="underline" href={base + '/devam'}>Devam raporu</Link>
                <Link className="underline" href={base + '/takimlar'}>Takımlar</Link>
                <Link className="underline" href={base + '/tema'}>Tema ve süre</Link>
                <Link className="underline" href={base + '/izleme'}>Jam izleme</Link>
                <Link className="underline" href={base + '/juri-kriterleri'}>Jüri kriterleri</Link>
                <Link className="underline" href={base + '/juri-atamalari'}>Jüri atamaları</Link>
                <Link className="underline" href={base + '/sonuclar'}>Sonuç yönetimi</Link>
                <Link className="underline" href={'/etkinlikler/' + event.slug + '/destek'}>Destek talepleri</Link>
                <Link className="underline" href={base + '/medya'}>Medya moderasyonu</Link>
                <Link className="underline" href={'/etkinlikler/' + event.slug + '/duvar'}>Paylaşım duvarı</Link>
                <Link className="underline" href={base + '/sertifikalar'}>Sertifikalar</Link>
                <Link className="underline" href={base + '/duyurular'}>Duyurular</Link>
                <Link className="underline" href={base + '/eposta-sablonlari'}>E-posta şablonları</Link>
                {can_see_finance && <Link className="underline" href={base + '/butce'}>Bütçe ve sponsorlar</Link>}
                <Link className="underline" href={base + '/envanter'}>Envanter</Link>
                <Link className="underline" href={base + '/gorevler'}>Organizatör görevleri</Link>
                <Link className="underline" href={base + '/gorunum'}>Görsel tema</Link>
                <Link className="underline" href={base + '/istatistik'}>İstatistik</Link>
                <Link className="underline" href={base + '/kopyala'}>Etkinliği kopyala</Link>
                {readOnly && <Link className="underline" href={'/arsiv/' + event.slug}>Arşiv sayfası</Link>}
                {event.status === 'published' && event.visibility === 'public' && (
                    <Link className="underline" href={'/etkinlikler/' + event.slug}>Kamuya açık sayfa</Link>
                )}
                {!readOnly && (
                    <Form key={event.status} action={base + '/durum'} method="post">
                        {({ processing }) => (
                            <>
                                <input type="hidden" name="status" value={event.status === 'draft' ? 'published' : 'archived'} />
                                <Submit processing={processing}>{event.status === 'draft' ? 'Yayınla' : 'Arşivle'}</Submit>
                            </>
                        )}
                    </Form>
                )}
            </div>
            <EventErrors />
            <section className={sectionClass}>
                <h2 className="text-lg font-semibold">Etkinlik bilgileri</h2>
                <Form action={base} method="put" className="max-w-3xl">
                    {({ processing }) => (
                        <fieldset className="space-y-4" disabled={readOnly}>
                            <EventFields event={event} />
                            {!readOnly && <Submit processing={processing}>Etkinliği kaydet</Submit>}
                        </fieldset>
                    )}
                </Form>
            </section>
            <Members base={base} readOnly={readOnly} members={members ?? []} />
            <Settings base={base} readOnly={readOnly} settings={settings ?? []} canManageFinance={can_manage_finance} />
            <Quotas base={base} readOnly={readOnly} quotas={quotas ?? []} />
        </Shell>
    );
}
