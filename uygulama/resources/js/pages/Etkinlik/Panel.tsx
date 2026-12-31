import { Form, Link } from '@inertiajs/react';
import { BosDurum, dugmeSiniflari, DurumRozeti, durumTonu, Kart, Uyari } from '../../components/Arayuz';
import { AyarAlani } from '../../components/AyarAlani';
import { kategoriAdi, EventErrors, EventFields, management, statuses, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { EmailInput, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { saatDilimiAyariniOku } from '../../components/zaman';

const roles: Record<string, string> = {
    organizer: 'Organizatör',
    instructor: 'Eğitmen',
    assistant_instructor: 'Yardımcı eğitmen',
    judge: 'Jüri',
    participant: 'Katılımcı',
    applicant: 'Başvuru sahibi',
    visitor: 'Ziyaretçi',
};

type SettingField = { key: string; label: string };
type SettingGroup = { title: string; fields: SettingField[] };

const settingGroups: SettingGroup[] = [
    {
        title: 'Başvuru ve seçim',
        fields: [
            { key: 'oncelikli_siniflar', label: 'Öncelikli sınıflar' },
            { key: 'oncelik_sirasi', label: 'Öncelik sırası' },
            { key: 'yedek_sayisi', label: 'Yedek liste sayısı' },
            { key: 'onay_suresi_saat', label: 'Davet onay süresi (saat)' },
            { key: 'basvuru_sonuc_tarihi', label: 'Seçim sonucunu adaya gösterme tarihi (boşsa eğitimler başlayınca)' },
            { key: 'notlar_paylasimli', label: 'Organizatör notları paylaşımlı' },
            { key: 'izinli_eposta_alanlari', label: 'İzinli e-posta alanları' },
        ],
    },
    {
        title: 'Kamp',
        fields: [
            { key: 'devam_esigi_yuzde', label: 'Devam eşiği (%)' },
            { key: 'devamsizlik_uyari_yuzde', label: 'Devamsızlık uyarı eşiği (%)' },
            { key: 'qr_gecerlilik_saniye', label: 'QR geçerlilik süresi (sn)' },
        ],
    },
    {
        title: 'Takım ve jam',
        fields: [
            { key: 'takim_boyutu', label: 'Takım boyutu' },
            { key: 'takim_kurallari', label: 'Takım kuralları' },
            { key: 'yaratici_girdi_turleri', label: 'Yaratıcı girdi türleri' },
            { key: 'yaratici_girdi_son_tarihi', label: 'Yaratıcı girdi son tarihi' },
        ],
    },
    {
        title: 'Jüri ve ödül',
        fields: [
            { key: 'aktif_juri_kriter_surumu', label: 'Aktif jüri kriter sürümü' },
            { key: 'esitlik_kurallari', label: 'Jüri eşitlik kuralları' },
            { key: 'odul_kategorileri', label: 'Ödül kategorileri' },
            { key: 'halk_oyu_penceresi', label: 'Halk oyu penceresi' },
        ],
    },
    {
        title: 'Belge ve bildirim',
        fields: [
            { key: 'sertifika_kosullari', label: 'Sertifika koşulları' },
            { key: 'hatirlatma_saatleri', label: 'Hatırlatma saatleri (0 kapatır)' },
        ],
    },
    {
        title: 'Paylaşım ve veri',
        fields: [
            { key: 'saat_dilimi', label: 'Saat dilimi' },
            { key: 'medya_on_onay', label: 'Medya paylaşımları ön onaylı' },
            { key: 'medya_gunluk_sinir', label: 'Kişi başı günlük paylaşım sınırı' },
            { key: 'kisisel_veri_saklama_gun', label: 'Arşivden sonra kişisel veriyi saklama süresi (gün)' },
            { key: 'depolama_kotasi_mb', label: 'Depolama kotası (MB)' },
        ],
    },
];

type Member = { id: number; user_id?: number; public_name: string; role: string; revoked_at: string | null };
type Setting = { key: string; value: string };
type Quota = { category: string; capacity: number; accepted_count: number };
type Props = { event: ManagedEvent; members: Member[] | null; settings: Setting[] | null; quotas: Quota[] | null; can_manage_finance: boolean; can_organize: boolean; section: 'ozet' | 'ayarlar'; pending: Pending | null };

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

function Settings({
    base,
    readOnly,
    settings,
    members,
    timeZone,
    canManageFinance,
}: {
    base: string;
    readOnly: boolean;
    settings: Setting[];
    members: Member[];
    timeZone: string;
    canManageFinance: boolean;
}) {
    const groups = settingGroups.map((group) =>
        group.title === 'Paylaşım ve veri' && canManageFinance
            ? {
                  ...group,
                  fields: [
                      ...group.fields,
                      { key: 'mali_yetkili_kullanicilar', label: 'Mali yetkili organizatörler' },
                  ],
              }
            : group,
    );
    return (
        <Kart className="space-y-6">
            <h2 className="font-baslik text-lg font-bold">Ayarlar</h2>
            <div className="space-y-8">
                {groups.map((group) => (
                    <section key={group.title} className="space-y-4">
                        <h3 className="border-b border-cizgi pb-2 font-baslik text-base font-semibold text-murekkep">
                            {group.title}
                        </h3>
                        <div className="divide-y divide-cizgi">
                            {group.fields.map(({ key, label }) => {
                                const value = settings.find((setting) => setting.key === key)?.value;
                                return (
                                    <Form
                                        key={key + ':' + (value ?? '')}
                                        action={base + '/ayarlar'}
                                        method="post"
                                        className="flex flex-col items-start gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-end sm:justify-between"
                                    >
                                        {({ processing }) => (
                                            <>
                                                <input name="key" type="hidden" value={key} />
                                                <div className="min-w-0 w-full flex-1">
                                                    <AyarAlani
                                                        settingKey={key}
                                                        label={label}
                                                        defaultValue={value}
                                                        readOnly={readOnly}
                                                        timeZone={timeZone}
                                                        members={members}
                                                    />
                                                </div>
                                                {!readOnly && (
                                                    <div className="shrink-0">
                                                        <Submit processing={processing}>Kaydet</Submit>
                                                    </div>
                                                )}
                                            </>
                                        )}
                                    </Form>
                                );
                            })}
                        </div>
                    </section>
                ))}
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
                                            <span>{kategoriAdi(category)} · <span className="font-mono text-xs text-ikincil">{accepted_count} kabul</span></span>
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

type Pending = {
    undecided_applications: number; open_support: number; teams_not_submitted: number;
    pending_posts: number; open_reviews: number; server_now: string;
};

// Dört aşama, etkinliğin kendi tarihlerinden hesaplanır; saat sunucudan gelir.
function Asamalar({ event, now, timeZone }: { event: ManagedEvent; now: number; timeZone: string }) {
    const bicim = new Intl.DateTimeFormat('tr-TR', { day: 'numeric', month: 'short', timeZone });
    const asamalar = [
        { ad: 'Başvuru', bas: event.application_opens_at, son: event.application_closes_at },
        { ad: 'Eğitim kampı', bas: event.training_starts_at, son: event.training_ends_at },
        { ad: 'Game jam', bas: event.jam_starts_at, son: event.submission_closes_at },
        { ad: 'Sonuçlar', bas: event.results_publish_at, son: null },
    ];
    return (
        <section aria-label="Etkinlik aşamaları">
            <ol className="grid grid-cols-2 gap-x-3 gap-y-5 sm:grid-cols-4">
                {asamalar.map(({ ad, bas, son }) => {
                    const basladi = now >= new Date(bas).getTime();
                    const bitti = son !== null && now >= new Date(son).getTime();
                    const suruyor = basladi && !bitti;
                    return (
                        <li key={ad} aria-current={suruyor ? 'step' : undefined}
                            className={`border-t-4 pt-3 ${suruyor ? 'border-vurgu' : bitti ? 'border-cizgi-koyu' : 'border-cizgi'}`}>
                            <p className={`font-baslik text-base ${suruyor ? 'font-bold text-murekkep' : 'font-semibold text-ikincil'}`}>{ad}</p>
                            <p className="text-sm text-ikincil">{bicim.format(new Date(bas))}{son && ` – ${bicim.format(new Date(son))}`}</p>
                            <p className={`text-sm font-medium ${suruyor ? 'text-vurgu-koyu' : 'text-ikincil'}`}>
                                {suruyor ? (son ? 'Sürüyor' : 'Açıklandı') : bitti ? 'Bitti' : 'Başlamadı'}
                            </p>
                        </li>
                    );
                })}
            </ol>
        </section>
    );
}

function BekleyenIsler({ base, slug, pending }: { base: string; slug: string; pending: Pending }) {
    const isler = [
        { n: pending.undecided_applications, metin: 'başvuru için seçim kararı verilmedi', href: `${base}/basvurular`, eylem: 'Başvurulara git' },
        { n: pending.open_support, metin: 'destek talebi sahipsiz bekliyor', href: `/etkinlikler/${slug}/destek`, eylem: 'Taleplere git' },
        { n: pending.teams_not_submitted, metin: 'takım oyununu teslim etmedi', href: `${base}/izleme`, eylem: 'Takımları izle' },
        { n: pending.open_reviews, metin: 'jüri değerlendirmesi onaylanmadı', href: `${base}/juri-atamalari`, eylem: 'Atamalara git' },
        { n: pending.pending_posts, metin: 'paylaşım onay bekliyor', href: `${base}/medya`, eylem: 'Paylaşımlara git' },
    ].filter((is) => is.n > 0);
    return (
        <section className="space-y-3">
            <h2 className="font-baslik text-xl font-bold">Bekleyen işler</h2>
            {isler.length === 0 ? (
                <p className="rounded-lg border border-cizgi bg-kart p-5 text-ikincil">Şu an sizi bekleyen bir iş yok.</p>
            ) : (
                <ul className="divide-y divide-cizgi rounded-lg border border-cizgi bg-kart">
                    {isler.map((is) => (
                        <li key={is.href} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 sm:px-5">
                            <span className="min-w-10 font-baslik text-2xl font-bold tabular-nums text-murekkep">{is.n}</span>
                            <span className="min-w-40 flex-1">{is.metin}</span>
                            <Link className={dugmeSiniflari('ikincil', 'sm')} href={is.href}>{is.eylem}</Link>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

export default function Panel({ event, members, settings, quotas, can_manage_finance, can_organize, section, pending }: Props) {
    const base = management + '/' + event.id;
    const readOnly = event.status === 'archived';
    const timeZone = saatDilimiAyariniOku(settings);
    return (
        <Shell
            title={section === 'ayarlar' ? 'Etkinlik bilgileri' : event.name}
            meta={
                <>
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
                    organizatörlerine açıktır; gerekirse Ayarlar → Etkinlik bilgileri sayfasından organizatör atayabilirsiniz.
                </Uyari>
            )}

            {section === 'ozet' ? (
                <>
                    <Asamalar event={event} now={pending ? new Date(pending.server_now).getTime() : Date.now()} timeZone={timeZone} />
                    {pending && <BekleyenIsler base={base} slug={event.slug} pending={pending} />}
                </>
            ) : (
                <>
                    <Kart className="space-y-4">
                        <h2 className="font-baslik text-lg font-bold">Ad, tarih ve görünürlük</h2>
                        <Form action={base} method="put" className="max-w-3xl">
                            {({ processing }) => (
                                <fieldset className="space-y-4 border-0 bg-transparent p-0" disabled={readOnly}>
                                    <EventFields event={event} timeZone={timeZone} />
                                    {!readOnly && <Submit processing={processing}>Etkinliği kaydet</Submit>}
                                </fieldset>
                            )}
                        </Form>
                    </Kart>
                    <Members base={base} readOnly={readOnly} members={members ?? []} />
                    <Settings base={base} readOnly={readOnly} settings={settings ?? []} members={members ?? []} timeZone={timeZone} canManageFinance={can_manage_finance} />
                    <Quotas base={base} readOnly={readOnly} quotas={quotas ?? []} />
                </>
            )}
        </Shell>
    );
}
