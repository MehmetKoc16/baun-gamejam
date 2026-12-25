import { Form, Link } from '@inertiajs/react';
import { BosDurum, dugmeSiniflari, DurumRozeti, durumTonu, Kart, Uyari } from '../../components/Arayuz';
import { EventErrors, EventFields, management, statuses, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { EmailInput, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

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
type Props = { event: ManagedEvent; members: Member[] | null; settings: Setting[] | null; quotas: Quota[] | null; can_manage_finance: boolean; can_see_finance: boolean; can_organize: boolean };

const controlsClass = 'flex flex-wrap items-end gap-3';

function Members({ base, readOnly, members }: { base: string; readOnly: boolean; members: Member[] }) {
    return (
        <Kart className="space-y-4">
            <h2 className="font-baslik text-lg font-bold">Üyeler ve roller</h2>
            {!readOnly && (
                <Form action={base + '/uyeler'} method="post" className={controlsClass} resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <EmailInput />
                            <label className="block space-y-1.5">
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
            {members.length === 0 ? (
                <BosDurum title="Üyelik kaydı bulunmuyor." />
            ) : (
                <ul className="divide-y divide-cizgi">
                    {members.map((member) => (
                        <li key={member.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                            <span className="text-sm">
                                <span className="font-medium text-murekkep">{member.public_name}</span>
                                {' · '}
                                <span className="text-ikincil">{roles[member.role]}</span>
                                {member.user_id && <span className="font-mono text-xs text-ikincil"> · Kullanıcı no {member.user_id}</span>}
                                {member.revoked_at && (
                                    <DurumRozeti ton="hata" className="ml-2">
                                        Geri alındı
                                    </DurumRozeti>
                                )}
                            </span>
                            {!readOnly && !member.revoked_at && (
                                <Form action={base + '/uyeler/' + member.id} method="delete">
                                    {({ processing }) => <OnayDugmesi disabled={processing} baslik={`${member.public_name}: rol geri alınsın mı?`} aciklama="Kişi bu etkinlikteki yetkilerini hemen kaybeder. Rolü sonradan yeniden verebilirsiniz." onayMetni="Rolü geri al">Rolü geri al</OnayDugmesi>}
                                </Form>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </Kart>
    );
}

function Settings({ base, readOnly, settings, canManageFinance }: { base: string; readOnly: boolean; settings: Setting[]; canManageFinance: boolean }) {
    const fields = canManageFinance
        ? [...settingFields, { key: 'mali_yetkili_kullanicilar', label: 'Mali yetkili organizatörlerin kullanıcı numaraları (JSON listesi)', hint: '[1, 2]' }]
        : settingFields;
    return (
        <Kart className="space-y-4">
            <h2 className="font-baslik text-lg font-bold">Ayarlar</h2>
            <div className="divide-y divide-cizgi">
                {fields.map(({ key, label, hint }) => {
                    const value = settings.find((setting) => setting.key === key)?.value;
                    return (
                        <Form key={key + (value ?? '')} action={base + '/ayarlar'} method="post" className={`${controlsClass} py-3 first:pt-0 last:pb-0`}>
                            {({ processing }) => (
                                <>
                                    <input name="key" type="hidden" value={key} />
                                    <label className="block w-full space-y-1.5 sm:max-w-md sm:flex-1">
                                        <span>{label}</span>
                                        <input
                                            className={`${inputClass} font-mono text-sm`}
                                            name="value"
                                            defaultValue={value}
                                            placeholder={readOnly ? 'Ayarlanmadı' : hint}
                                            maxLength={4096}
                                            readOnly={readOnly}
                                            required
                                        />
                                    </label>
                                    {!readOnly && <Submit processing={processing}>Kaydet</Submit>}
                                </>
                            )}
                        </Form>
                    );
                })}
            </div>
        </Kart>
    );
}

function Quotas({ base, readOnly, quotas }: { base: string; readOnly: boolean; quotas: Quota[] }) {
    const action = base + '/kontenjanlar';
    return (
        <Kart className="space-y-4">
            <h2 className="font-baslik text-lg font-bold">Kontenjanlar</h2>
            {quotas.length === 0 && <BosDurum title="Kontenjan tanımlanmadı." />}
            {quotas.length > 0 && (
                <ul className="space-y-3">
                    {quotas.map(({ category, capacity, accepted_count }) => (
                        <li key={category} className="rounded-md border border-cizgi bg-zemin/40 p-3">
                            <Form key={capacity} action={action} method="post" className={controlsClass}>
                                {({ processing }) => (
                                    <>
                                        <input name="category" type="hidden" value={category} />
                                        <label className="block space-y-1.5">
                                            <span>{category} · <span className="font-mono text-xs text-ikincil">{accepted_count} kabul</span></span>
                                            <input className={inputClass} name="capacity" type="number" min={accepted_count} max={2147483647} defaultValue={capacity} readOnly={readOnly} required />
                                        </label>
                                        {!readOnly && <Submit processing={processing}>Kapasiteyi kaydet</Submit>}
                                    </>
                                )}
                            </Form>
                        </li>
                    ))}
                </ul>
            )}
            {!readOnly && (
                <Form action={action} method="post" className={`${controlsClass} border-t border-cizgi pt-4`} resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <label className="block space-y-1.5">
                                <span>Kategori</span>
                                <input className={inputClass} name="category" placeholder="programci" required />
                            </label>
                            <label className="block space-y-1.5">
                                <span>Kapasite</span>
                                <input className={inputClass} name="capacity" type="number" min="0" max={2147483647} required />
                            </label>
                            <Submit processing={processing}>Kategori ekle</Submit>
                        </>
                    )}
                </Form>
            )}
        </Kart>
    );
}

const navLinkClass =
    'inline-flex min-h-10 items-center rounded-md border border-cizgi bg-zemin/50 px-3 py-1.5 text-sm font-medium text-murekkep transition hover:border-vurgu-koyu/50 hover:bg-vurgu-acik hover:text-vurgu-koyu';

export default function Panel({ event, members, settings, quotas, can_manage_finance, can_see_finance, can_organize }: Props) {
    const base = management + '/' + event.id;
    const readOnly = event.status === 'archived';
    return (
        <Shell
            title={event.name}
            wide
            meta={
                <>
                    <Link className="text-gece-ikincil underline hover:text-white" href={management}>
                        Etkinlik yönetimi
                    </Link>
                    <span>·</span>
                    <DurumRozeti ton={durumTonu(event.status)}>{statuses[event.status]}</DurumRozeti>
                    <span className="font-mono">{event.event_year}</span>
                </>
            }
            actions={
                <div className="flex flex-wrap items-center gap-2">
                    {readOnly && (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={'/arsiv/' + event.slug}>
                            Arşiv sayfası
                        </Link>
                    )}
                    {event.status === 'published' && event.visibility === 'public' && (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={'/etkinlikler/' + event.slug}>
                            Kamuya açık sayfa
                        </Link>
                    )}
                    {!readOnly && (
                        <Form key={event.status} action={base + '/durum'} method="post">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="status" value={event.status === 'draft' ? 'published' : 'archived'} />
                                    {event.status === 'draft' ? (
                                        <OnayDugmesi disabled={processing} tehlike={false} baslik="Etkinlik yayınlansın mı?" aciklama="Etkinlik taslağa geri alınamaz. Görünürlüğü herkese açıksa ziyaretçiler hemen görür." onayMetni="Yayınla">Yayınla</OnayDugmesi>
                                    ) : (
                                        <OnayDugmesi disabled={processing} baslik="Etkinlik arşivlensin mi?" aciklama="Bu işlem geri alınamaz. Başvuru, takım, jüri ve bütçe kayıtları salt okunur olur ve kalıcı arşiv sayfası oluşur." onayMetni="Arşivle">Arşivle</OnayDugmesi>
                                    )}
                                </>
                            )}
                        </Form>
                    )}
                </div>
            }
        >
            <EventErrors />

            {!can_organize && (
                <Uyari ton="bilgi">
                    Bu etkinliğin organizatörü değilsiniz. Değerlendirme, eğitim, takım, jüri ve duyuru ekranları yalnız etkinliğin
                    organizatörlerine açıktır; gerekirse aşağıdaki üyeler bölümünden organizatör atayabilirsiniz.
                </Uyari>
            )}

            <div className="grid gap-4 md:grid-cols-2">
                <Kart className="space-y-3" padding="sm">
                    <h2 className="font-baslik text-sm font-bold uppercase tracking-wide text-ikincil">Başvuru ve katılımcılar</h2>
                    <div className="flex flex-wrap gap-2">
                        <Link className={navLinkClass} href={base + '/basvurular'}>Başvurular</Link>
                        <Link className={navLinkClass} href={base + '/form'}>Başvuru formu</Link>
                        {can_organize && <Link className={navLinkClass} href={base + '/kriterler'}>Değerlendirme kriterleri</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/secim'}>Seçim önerisi</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/kabul'}>Kabul ve davetler</Link>}
                    </div>
                </Kart>

                {can_organize && (
                    <Kart className="space-y-3" padding="sm">
                        <h2 className="font-baslik text-sm font-bold uppercase tracking-wide text-ikincil">Eğitim ve Game Jam</h2>
                        <div className="flex flex-wrap gap-2">
                            <Link className={navLinkClass} href={base + '/egitimler'}>Eğitim kampı</Link>
                            <Link className={navLinkClass} href={base + '/devam'}>Devam raporu</Link>
                            <Link className={navLinkClass} href={base + '/takimlar'}>Takımlar</Link>
                            <Link className={navLinkClass} href={base + '/tema'}>Tema ve süre</Link>
                            <Link className={navLinkClass} href={base + '/izleme'}>Jam izleme</Link>
                            <Link className={navLinkClass} href={'/etkinlikler/' + event.slug + '/destek'}>Destek talepleri</Link>
                        </div>
                    </Kart>
                )}

                <Kart className="space-y-3" padding="sm">
                    <h2 className="font-baslik text-sm font-bold uppercase tracking-wide text-ikincil">Jüri, sonuç ve medya</h2>
                    <div className="flex flex-wrap gap-2">
                        {can_organize && <Link className={navLinkClass} href={base + '/juri-kriterleri'}>Jüri kriterleri</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/juri-atamalari'}>Jüri atamaları</Link>}
                        <Link className={navLinkClass} href={base + '/sonuclar'}>Sonuç yönetimi</Link>
                        <Link className={navLinkClass} href={base + '/medya'}>Medya moderasyonu</Link>
                        <Link className={navLinkClass} href={'/etkinlikler/' + event.slug + '/duvar'}>Paylaşım duvarı</Link>
                        <Link className={navLinkClass} href={base + '/sertifikalar'}>Sertifikalar</Link>
                    </div>
                </Kart>

                <Kart className="space-y-3" padding="sm">
                    <h2 className="font-baslik text-sm font-bold uppercase tracking-wide text-ikincil">İletişim ve yönetim</h2>
                    <div className="flex flex-wrap gap-2">
                        {can_organize && <Link className={navLinkClass} href={base + '/duyurular'}>Duyurular</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/eposta-sablonlari'}>E-posta şablonları</Link>}
                        {can_see_finance && <Link className={navLinkClass} href={base + '/butce'}>Bütçe ve sponsorlar</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/envanter'}>Envanter</Link>}
                        {can_organize && <Link className={navLinkClass} href={base + '/gorevler'}>Organizatör görevleri</Link>}
                        <Link className={navLinkClass} href={base + '/gorunum'}>Görsel tema</Link>
                        <Link className={navLinkClass} href={base + '/istatistik'}>İstatistik</Link>
                        <Link className={navLinkClass} href={base + '/kopyala'}>Etkinliği kopyala</Link>
                    </div>
                </Kart>
            </div>

            <Kart className="space-y-4">
                <h2 className="font-baslik text-lg font-bold">Etkinlik bilgileri</h2>
                <Form action={base} method="put" className="max-w-3xl">
                    {({ processing }) => (
                        <fieldset className="space-y-4 border-0 bg-transparent p-0" disabled={readOnly}>
                            <EventFields event={event} />
                            {!readOnly && <Submit processing={processing}>Etkinliği kaydet</Submit>}
                        </fieldset>
                    )}
                </Form>
            </Kart>
            <Members base={base} readOnly={readOnly} members={members ?? []} />
            <Settings base={base} readOnly={readOnly} settings={settings ?? []} canManageFinance={can_manage_finance} />
            <Quotas base={base} readOnly={readOnly} quotas={quotas ?? []} />
        </Shell>
    );
}
