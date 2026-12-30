# Faz 6 Savunma Notu — Yayın, sertleştirme ve son özellikler

Yayın ayrıntıları (Render servisleri, zamanlanmış görevler, Docker denemesi) [FAZ6-NOTLAR.md](FAZ6-NOTLAR.md) içindedir. Oradaki dört servisli düzen artık `render.ucretli.yaml`'dadır; canlıdaki `render.yaml` tek ücretsiz servistir (`baslat.sh` `tek` rolü: web + `queue:work` + `schedule:work`).

---

## 1. Akışlar

1. **Profil:** `PUT /profil` yalnız oturum sahibini günceller (`Profil.Update`). Telefon ve GitHub adresi denetlenir; değişen alan adları denetim kaydına yazılır. "Arşivde adım görünsün" izni varsayılan kapalıdır.
2. **SSS ve ön izleme:** Org veya SY en fazla 30 soru yazar; liste topluca değiştirilir (`ReplaceFAQs`). `/onizleme` yayınlanmamış etkinlik sayfasını yalnız yönetene gösterir.
3. **Başvuru hatırlatması:** Zamanlayıcı 5 dakikada bir bakar. E-postasını doğrulamış ama başvurusunu göndermemiş adaya, kapanışa ayarlanan saat kala tek e-posta kuyruğa girer. Gönderimden hemen önce yeniden denetlenir. Saat `0` ise kapalıdır.
4. **Yemek planı ve çalışma alanı:** Organizatör öğün ekler, alan tanımlar, takıma saat aralığı tahsis eder. Çakışma ve kapasiteyi veritabanı tetikleyicisi reddeder.
5. **Ayar formları:** Ham JSON yerine ayarın türüne göre sayı, evet/hayır, tarih alanı (`AyarAlani.tsx`). Sunucu yine doğrular.
6. **Sayfalama ve yüzde:** Başvuru masasında sayfa başına 25 aday; süzgeç ve sıralamayla birlikte çalışır. Dosya yüklerken `YuklemeDurumu` yüzde gösterir.
7. **Depolama ve dosya denetimi:** Her dosya `files` tablosuna yazılırken tetikleyici kotayı denetler (varsayılan etkinlik 500 MB, takım 100 MB, kişi 50 MB). İçerik ayrıca denetlenir (`dosya_denetim.go`).
8. **Kişisel veri silme:** Günlük görev, arşivden sonra süresi dolan (varsayılan 365 gün) etkinliğin ad, telefon, e-posta, not ortalaması, transkript, form cevapları ve GitHub bilgisini siler. Dosya önce kuyruğa (`file_deletions`) yazılır, diskten sonra silinir.

---

## 2. Neden böyle yaptık?

| Karar | Neden | Bedeli |
|---|---|---|
| Kota veritabanı tetikleyicisinde | İki eşzamanlı yükleme uygulama denetimini birlikte geçebilirdi; danışma kilidi sıraya sokar | Kural SQL'de, okuması daha zor |
| Tahsis çakışması tetikleyicide | Aynı yarış sorunu; etkinlik satırı güncellenerek işlemler sıralanır | Aynı etkinlikte tahsisler sırayla yazılır |
| Ağır dosyalar tek sırada, oyunlar akıtılarak sunulur | Sunucuda 512 MB var; iki özel PNG 817 MB tutuyordu | Aynı anda çok yükleme olursa bekleme, 20 sn sonra "yeniden deneyin" |
| Silme için kalıcı kuyruk | Veritabanı işlemi geri alınabilir, disk silme alınamaz; önce commit, sonra sil | Dosya diskte kısa süre daha durur; hata olursa artan aralıkla yeniden denenir |
| `students` satırı kalıyor | "Daha önce reddedilene öncelik" kuralı buna bağlı | Tam anonimleştirme değil |
| Hatırlatma outbox + kısmi unique | 5 dakikalık görev aynı kişiye iki kez yazamasın | Kişi başı etkinlikte tek hatırlatma |
| Antivirüs yerine içerik denetimi | Ücretsiz planda ek servis yok | Bilinmeyen zararlı yakalanmayabilir |
| SSS topluca değiştirilir | Sıra ve silme tek işlemde, basit | Aynı anda iki düzenlemede son kaydeden kazanır |
| Arşivde ad yalnız izinle | Kişisel veriyi varsayılan gizli tutmak | İzin vermeyen arşivde görünmez |

---

## 3. Hocanın sorabileceği sorular

1. **Kotayı iki kişi aynı anda doldurursa?** Tetikleyici etkinlik için danışma kilidi alır; biri sığar, öteki "Etkinliğin depolama alanı doldu." gibi bir hata alır (`TestDepolamaKotasiEsZamanliIkiYuklemedenYalnizBiriSigar`).
2. **İki takıma aynı alan aynı saatte verilebilir mi?** Hayır; `guard_workspace_allocation` reddeder. Bitişik saatler serbesttir (`TestLojistikTahsisCakismalariVeBitisikSaatler`).
3. **Antivirüs var mı?** Motor yok. İmza/uzantı/arşiv ve PDF içerik denetimi var; bunu sınır olarak yazdık.
4. **Silme sırasında disk hata verirse?** Satır kuyrukta kalır, artan beklemeyle yeniden denenir (`TestSaklamaDiskHatasindaKuyruktaKalirVeSonraSilinir`).
5. **Veriler silinince "eski ret" kuralı bozulur mu?** Hayır, `students` satırı durur (`TestSaklamaOncekiRetOnceligiKorunur`).
6. **Arşivlenmemiş etkinliğin verisi silinir mi?** Hayır; görev yalnız `event_archives` kaydı olanları seçer.
7. **Profil formundan kendimi yönetici yapabilir miyim?** Hayır; fazladan alanlar yok sayılır (`TestProfilYalnizOturumSahibiniGuncellerVeYetkiAlanlariniYokSay`).
8. **30 aday sayfalanınca tekrar ya da kayıp olur mu?** Testle denetleniyor (`TestBasvuruSayfalamaOtuzAdayIkiSayfadaTamVeTekrarsizGelir`).
9. **Canlıda hatırlatma e-postası gidiyor mu?** Hayır, `MAIL_MAILER=log`. Ayrıca ücretsiz örnek uyurken zamanlayıcı çalışmaz.
10. **Yedeği nasıl doğrularsın?** Ayrı veritabanına geri yükleyip satır sayısı ve dosya özetlerini karşılaştırırız ([docs/YEDEKLEME.md](docs/YEDEKLEME.md)).

---

## 4. Dosya haritası (`uygulama/`)

| Konu | Servis / sunucu | Arayüz | Migrasyon (`database/migrations/`) | Test |
|---|---|---|---|---|
| Profil | `services/profil.go`, `handlers/kimlik/profil.go` | `pages/Kimlik/Profil.tsx` | `tamamla_profil.go` | `tests/feature/profil_test.go` |
| SSS, ön izleme | `services/sss.go`, `handlers/etkinlik/sss.go` | `pages/Etkinlik/Sss.tsx` | `tamamla_sss.go` | `etkinlik_sayfasi_test.go` |
| Hatırlatma | `services/bildirim.go` | ayar formu | `tamamla_basvuru_hatirlatma.go` | `basvuru_hatirlatma_test.go` |
| Lojistik | `services/lojistik.go`, `handlers/etkinlik/lojistik.go` | `pages/Etkinlik/Lojistik.tsx` | `tamamla_lojistik.go` | `lojistik_test.go`, `lojistik_eszamanli_test.go` |
| Ayar ve yükleme | `services/etkinlik_yonetim.go` | `components/AyarAlani.tsx`, `TarihSaatAlani.tsx`, `YuklemeDurumu.tsx` | — | — |
| Sayfalama | `services/basvuru_masasi.go` | `components/BasvuruMasasi.tsx` | — | `basvuru_sayfalama_test.go` |
| Depolama, denetim | `services/dosya.go`, `services/dosya_denetim.go` | — | `tamamla_depolama.go` | `depolama_test.go`, `services/dosya_denetim_test.go` |
| Veri silme | `services/saklama.go`, `commands/schedule.go` | ayar formu | `tamamla_saklama.go` | `saklama_test.go` |

Arayüz yolları `resources/js/` altındadır.

İlgili: [API](docs/API.md), [ER](veritabani/ER.md), [bilinen sınırlar](docs/BILINEN-SINIRLAR.md).
