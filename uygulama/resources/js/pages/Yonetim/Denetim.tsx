import { Form, Link } from '@inertiajs/react';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type Entry = {
    id: number;
    actor_user_id: number | null;
    resource_id: number | null;
    resource_type: string;
    event_id: number | null;
    actor_name: string | null;
    target_name: string | null;
    event_name: string | null;
    action: string;
    before_state: string | null;
    after_state: string | null;
    ip_address: string | null;
    user_agent: string;
    occurred_at: string;
};

const actions: Record<string, string> = {
    kullanici_olusturuldu: 'Kullanıcı oluşturuldu',
    hesap_etkinlestirildi: 'Hesap etkinleştirildi',
    giris_basarili: 'Başarılı giriş',
    giris_basarisiz: 'Başarısız giriş',
    giris_sinirlandi: 'Giriş sınırlandı',
    giris_ornek_hesap: 'Örnek hesapla giriş (demo)',
    cikis_yapildi: 'Çıkış yapıldı',
    parola_degistirildi: 'Parola değiştirildi',
    parola_sifirlandi: 'Parola sıfırlandı',
    oturum_kapatildi: 'Oturum kapatıldı',
    hesap_pasiflestirildi: 'Hesap pasifleştirildi',
    etkinlik_olusturuldu: 'Etkinlik oluşturuldu',
    etkinlik_duzenlendi: 'Etkinlik düzenlendi',
    etkinlik_durumu_degisti: 'Etkinlik durumu değişti',
    etkinlik_kopyalandi: 'Etkinlik kopyalandı',
    etkinlik_rolu_verildi: 'Etkinlik rolü verildi',
    etkinlik_rolu_geri_alindi: 'Etkinlik rolü geri alındı',
    etkinlik_ayari_kaydedildi: 'Etkinlik ayarı kaydedildi',
    etkinlik_kontenjani_kaydedildi: 'Etkinlik kontenjanı kaydedildi',
    transkript_indirildi: 'Transkript indirildi',
    basvuru_olusturuldu: 'Başvuru gönderildi',
    basvuru_guncellendi: 'Başvuru güncellendi',
    basvuru_geri_cekildi: 'Başvuru geri çekildi',
    basvuru_hatirlatmasi_kuyruga_alindi: 'Başvuru hatırlatması gönderildi',
    basvurular_disa_aktarildi: 'Başvurular dışa aktarıldı',
    davet_olusturuldu: 'Davet oluşturuldu',
    davet_onaylandi: 'Davet onaylandı',
    davet_reddedildi: 'Davet reddedildi',
    davet_geri_cekildi: 'Davet geri çekildi',
    davet_epostasi_yeniden_gonderildi: 'Davet e-postası yeniden gönderildi',
    suresi_dolan_davetler_islendi: 'Süresi dolan davetler kapatıldı',
    katilimci_ayrildi: 'Katılımcı ayrıldı',
    fakulte_olusturuldu: 'Fakülte eklendi',
    fakulte_durumu_degisti: 'Fakülte durumu değişti',
    bolum_olusturuldu: 'Bölüm eklendi',
    bolum_durumu_degisti: 'Bölüm durumu değişti',
    gorsel_tema_kaydedildi: 'Görsel tema kaydedildi',
    eposta_sablonu_kaydedildi: 'E-posta şablonu kaydedildi',
    eposta_sablonu_varsayilana_dondu: 'E-posta şablonu varsayılana döndürüldü',
    duyuru_olusturuldu: 'Duyuru oluşturuldu',
    egitim_olusturuldu: 'Eğitim oluşturuldu',
    egitim_duzenlendi: 'Eğitim düzenlendi',
    egitim_programi_degisti: 'Eğitim programı değişti',
    egitim_iptal_edildi: 'Eğitim iptal edildi',
    egitim_degerlendirildi: 'Eğitim değerlendirildi',
    egitim_sorusu_soruldu: 'Eğitim sorusu soruldu',
    egitim_sorusu_cevaplandi: 'Eğitim sorusu cevaplandı',
    egitim_sorusu_silindi: 'Eğitim sorusu silindi',
    egitmen_atandi: 'Eğitmen atandı',
    egitmen_cikarildi: 'Eğitmen çıkarıldı',
    materyal_eklendi: 'Materyal eklendi',
    materyal_indirildi: 'Materyal indirildi',
    materyal_silindi: 'Materyal silindi',
    yoklama_oturumu_acildi: 'Yoklama oturumu açıldı',
    yoklama_oturumu_kapatildi: 'Yoklama oturumu kapatıldı',
    yoklama_oturumu_iptal_edildi: 'Yoklama oturumu iptal edildi',
    yoklama_qr_kaydedildi: 'QR ile yoklama verildi',
    yoklama_manuel_kaydedildi: 'Yoklama elle girildi',
    yoklama_duzeltildi: 'Yoklama düzeltildi',
    tarife_olusturuldu: 'Ücret tarifesi eklendi',
    hakedis_olusturuldu: 'Hakediş oluşturuldu',
    hakedis_suresi_duzenlendi: 'Hakediş süresi düzenlendi',
    hakedis_onaylandi: 'Hakediş onaylandı',
    hakedis_odendi: 'Hakediş ödendi',
    hakedis_duzeltildi: 'Hakediş düzeltildi',
    hakedis_raporu_disa_aktarildi: 'Hakediş raporu dışa aktarıldı',
    takim_onizleme_olusturuldu: 'Takım ön izlemesi oluşturuldu',
    takim_onizleme_basarisiz: 'Takım ön izlemesi başarısız oldu',
    takim_dagilimi_uygulandi: 'Takım dağılımı uygulandı',
    takim_profili_guncellendi: 'Takım profili güncellendi',
    takim_uyesi_eklendi: 'Takım üyesi eklendi',
    takim_uyesi_tasindi: 'Takım üyesi taşındı',
    takim_uyesi_cikarildi: 'Takım üyesi çıkarıldı',
    takimlar_birlestirildi: 'Takımlar birleştirildi',
    takim_gorevi_olusturuldu: 'Takım görevi eklendi',
    takim_gorevi_guncellendi: 'Takım görevi güncellendi',
    takim_devlog_eklendi: 'Geliştirme günlüğü eklendi',
    destek_talebi_acildi: 'Destek talebi açıldı',
    destek_talebi_ustlenildi: 'Destek talebi üstlenildi',
    destek_talebi_cozuldu: 'Destek talebi çözüldü',
    yaratici_girdi_kaydedildi: 'Yaratıcı girdi kaydedildi',
    jam_temasi_kaydedildi: 'Jam teması kaydedildi',
    jam_suresi_uzatildi: 'Teslim süresi uzatıldı',
    oyun_taslagi_kaydedildi: 'Oyun taslağı kaydedildi',
    oyun_dosyasi_yuklendi: 'Oyun dosyası yüklendi',
    oyun_dosyasi_silindi: 'Oyun dosyası silindi',
    oyun_teslim_edildi: 'Oyun teslim edildi',
    oyun_yayinlandi: 'Oyun yayınlandı',
    juri_surumu_secildi: 'Jüri sürümü seçildi',
    juri_surumu_organizator_secti: 'Jüri sürümünü organizatör seçti',
    juri_taslagi_kaydedildi: 'Jüri taslağı kaydedildi',
    juri_degerlendirmesi_onaylandi: 'Jüri değerlendirmesi onaylandı',
    jam_sonuclari_kesinlesti: 'Sonuçlar kesinleşti',
    medya_paylasildi: 'Paylaşım yapıldı',
    medya_moderasyonu: 'Paylaşım incelendi',
    medya_yorumu_eklendi: 'Yorum eklendi',
    medya_yorumu_gizlendi: 'Yorum gizlendi',
    medya_bildirildi: 'Paylaşım bildirildi',
    medya_bildirimi_reddedildi: 'Paylaşım bildirimi reddedildi',
    medya_etiketi_kaldirildi: 'Etiket kaldırıldı',
    medya_albumu_olusturuldu: 'Albüm oluşturuldu',
    medya_albume_eklendi: 'Albüme fotoğraf eklendi',
    medya_albumden_cikarildi: 'Albümden fotoğraf çıkarıldı',
    sertifika_sablonu_kaydedildi: 'Sertifika şablonu kaydedildi',
    sertifika_uretimi_istendi: 'Sertifika üretimi istendi',
    sertifikalar_duzenlendi: 'Sertifikalar düzenlendi',
    sertifika_iptal_edildi: 'Sertifika iptal edildi',
    butce_kalemi_eklendi: 'Bütçe kalemi eklendi',
    butce_kalemi_guncellendi: 'Bütçe kalemi güncellendi',
    butce_kaydi_eklendi: 'Bütçe kaydı eklendi',
    butce_kaydi_duzeltildi: 'Bütçe kaydı düzeltildi',
    butce_disa_aktarildi: 'Bütçe dışa aktarıldı',
    makbuz_eklendi: 'Makbuz eklendi',
    makbuz_indirildi: 'Makbuz indirildi',
    sponsor_eklendi: 'Sponsor eklendi',
    sponsor_guncellendi: 'Sponsor güncellendi',
    envanter_kalemi_eklendi: 'Envanter kalemi eklendi',
    envanter_hareketi_eklendi: 'Stok hareketi eklendi',
    zimmet_verildi: 'Zimmet verildi',
    zimmet_iade_alindi: 'Zimmet iade alındı',
    organizator_gorevi_olusturuldu: 'Organizatör görevi eklendi',
    organizator_gorevi_guncellendi: 'Organizatör görevi güncellendi',
    event_meals_olusturuldu: 'Yemek planı eklendi',
    event_meals_guncellendi: 'Yemek planı güncellendi',
    event_meals_silindi: 'Yemek planı silindi',
    event_workspaces_olusturuldu: 'Çalışma alanı eklendi',
    event_workspaces_guncellendi: 'Çalışma alanı güncellendi',
    event_workspaces_silindi: 'Çalışma alanı silindi',
    workspace_allocations_olusturuldu: 'Alan tahsisi eklendi',
    workspace_allocations_guncellendi: 'Alan tahsisi güncellendi',
    workspace_allocations_silindi: 'Alan tahsisi silindi',
    istatistik_disa_aktarildi: 'İstatistik dışa aktarıldı',
    arsiv_anlik_goruntusu_dolduruldu: 'Arşiv kopyası oluşturuldu',
    arsiv_ogesi_kaldirildi: 'Arşivden öğe kaldırıldı',
    basvuru_formu_yayinlandi: 'Başvuru formu yayınlandı',
    kriter_surumu_yayinlandi: 'Değerlendirme kriterleri yayınlandı',
    basvuru_puanlandi: 'Başvuru puanlandı',
    basvuru_puanlari_sifirlandi: 'Kategori değiştiği için puanlar sıfırlandı',
    basvuru_notu_eklendi: 'Başvuruya not eklendi',
    otomatik_secim_onaylandi: 'Otomatik seçim onaylandı',
    secim_karari_verildi: 'Seçim kararı verildi',
    juri_atandi: 'Jüri atandı',
    juri_atamasi_geri_alindi: 'Jüri ataması geri alındı',
    juri_kriter_surumu_yayinlandi: 'Jüri kriterleri yayınlandı',
    juri_kriter_surumu_secildi: 'Jüri kriter sürümü seçildi',
    juri_hatirlatmalari_kuyruga_alindi: 'Jüri hatırlatmaları gönderildi',
    halk_oyu_verildi: 'Halk oyu verildi',
    jam_sonuclari_hesaplandi: 'Sonuçlar hesaplandı',
    sss_guncellendi: 'Sık sorulan sorular güncellendi',
    kisisel_veriler_silindi: 'Kişisel veriler silindi',
};

export default function Denetim({
    entries, next, userFilter, actionFilter,
}: { entries: Entry[] | null; next: number; userFilter: number; actionFilter: string }) {
    const filters = new URLSearchParams();
    if (userFilter > 0) filters.set('kullanici', String(userFilter));
    if (actionFilter) filters.set('eylem', actionFilter);
    if (next > 0) filters.set('once', String(next));

    return (
        <Shell title="Denetim kaydı">
            <Form action="/yonetim/denetim" method="get" className="flex flex-wrap items-end gap-3">
                <label className="space-y-1">
                    <span>Kullanıcı numarası</span>
                    <input className={inputClass} name="kullanici" type="number" min="1" defaultValue={userFilter || undefined} />
                </label>
                <label className="space-y-1">
                    <span>Eylem</span>
                    <select className={inputClass} name="eylem" defaultValue={actionFilter}>
                        <option value="">Tüm eylemler</option>
                        {Object.entries(actions).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                    </select>
                </label>
                <button className={buttonClass} type="submit">Filtrele</button>
            </Form>
            {!entries?.length && <p>Bu filtreye uyan kayıt bulunamadı.</p>}
            <ul className="divide-y divide-cizgi">
                {(entries ?? []).map((entry) => (
                    <li key={entry.id} className="space-y-1 break-words py-4">
                        <h2 className="font-medium">{actions[entry.action] ?? entry.action}</h2>
                        <p>
                            <strong className="font-semibold">{entry.actor_name ?? (entry.actor_user_id ? `Kullanıcı #${entry.actor_user_id}` : 'Sistem')}</strong>
                            {entry.target_name && entry.resource_id !== entry.actor_user_id && <> → {entry.target_name}</>}
                            {entry.event_id && (
                                <> · <Link className="underline" href={`/yonetim/etkinlikler/${entry.event_id}`}>{entry.event_name ?? `Etkinlik #${entry.event_id}`}</Link></>
                            )}
                        </p>
                        <p className="text-sm text-ikincil">
                            <time dateTime={entry.occurred_at}>{new Date(entry.occurred_at).toLocaleString('tr-TR')}</time>
                        </p>
                        <details className="text-sm text-ikincil">
                            <summary className="w-fit cursor-pointer py-1 underline">Teknik ayrıntı</summary>
                            <dl className="mt-2 grid gap-x-4 gap-y-1 sm:grid-cols-[max-content_1fr]">
                                <dt>IP adresi</dt><dd className="font-mono">{entry.ip_address ?? '—'}</dd>
                                <dt>Tarayıcı</dt><dd>{entry.user_agent || '—'}</dd>
                                <dt>Kayıt</dt><dd className="font-mono">{entry.action} · {entry.resource_type} #{entry.resource_id ?? '—'}</dd>
                                {entry.before_state && <><dt>Önceki durum</dt><dd><code>{entry.before_state}</code></dd></>}
                                {entry.after_state && <><dt>Sonraki durum</dt><dd><code>{entry.after_state}</code></dd></>}
                            </dl>
                        </details>
                    </li>
                ))}
            </ul>
            {next > 0 && <Link className="underline" href={`/yonetim/denetim?${filters}`}>Sonraki sayfa</Link>}
        </Shell>
    );
}
