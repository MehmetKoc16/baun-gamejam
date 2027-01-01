# Örnek Veri ve Canlı Demo Kılavuzu

Bu belge, BAÜN Game Jam platformunun tanıtım ve savunma demoları için hazırlanan sentetik örnek veri tohumlayıcısını (`ornek_veri`) nasıl çalıştıracağınızı, demo hesaplarını ve hoca önünde izlenebilecek gösterim akışlarını özetler.

> **Güvenlik ve Gizlilik:** Tüm adlar, e-posta adresleri (`@ornek.edu.tr`), öğrenci numaraları (`2026000xxx`) ve telefonlar (`5550000xxx`) tamamen sentetiktir. Kaynak kodda ve bu belgede düz parola bulunmaz.

---

## 1. Parola Verme ve Tohumlayıcıyı Çalıştırma

Demo hesapların parolası `DEMO_PAROLA` ortam değişkeninden okunur. Değişken tanımlı değilse tohumlayıcı kriptografik olarak rastgele 16 karakterlik bir parola üretir ve **yalnızca standart çıktıya (stdout) bir kez** yazar.

### Tek Satırlık Çalıştırma (PowerShell 5.1)

`uygulama/` dizininde, belirlediğiniz demo parolasıyla tohumlayıcıyı çalıştırmak için:

```powershell
$env:DEMO_PAROLA = "BurayaGucluDemoParolasiYazin"; go run . db:seed ornek_veri
```

(`laravel` CLI kuruluysa `go run .` yerine `laravel db:seed ornek_veri` kullanabilirsiniz.)

Parolayı rastgele ürettirmek için ortam değişkenini temizleyip çalıştırabilirsiniz:

```powershell
Remove-Item Env:DEMO_PAROLA -ErrorAction SilentlyContinue; go run . db:seed ornek_veri
```

### İdempotent Çalışma ve Sıfırlama

- `ornek_veri` tohumlayıcısı **idempotent** tasarlanmıştır: üç sabit demo etkinliği (`baun-game-jam-2026-guz`, `baun-game-jam-2026-bahar`, `baun-game-jam-2025-kis`) veritabanında zaten varsa ikinci çalıştırmada yeni kayıt eklemez ve hata vermez.
- Tüm veritabanını sıfırlayıp örnek veriyi baştan kurmak için (PowerShell 5.1, `uygulama/` içinde):

```powershell
$env:DEMO_PAROLA = "BurayaGucluDemoParolasiYazin"; go run . migrate:fresh --seeder ornek_veri
```

---

## 2. Demo Hesap Tablosu

Tüm hesaplar aktif durumdadır ve tohumlama sırasında belirlenen tek demo parolası ile `/giris` üzerinden giriş yapar. `DEMO_SIFIRLA=true` iken `/giris` sayfasındaki "Örnek hesapla gir" listesi 8 rolü parolasız açar: `yonetici`, `org.mali`, `egitmen`, `yardimci.egitmen`, `juri1`, `katilimci01`, `basvuran1`, `ziyaretci`.

| Rol | Ad Soyad | E-posta | Hangi Etkinlikte Ne Görür? |
| --- | --- | --- | --- |
| Sistem Yöneticisi | Defne Yılmaz | `yonetici@ornek.edu.tr` | Tüm etkinlikler, `/yonetim/kullanicilar`, `/yonetim/fakulteler`, `/yonetim/denetim`, yeni etkinlik oluşturma ve mali yetki atama |
| Organizatör (Mali Yetkili) | Kerem Kaya | `org.mali@ornek.edu.tr` | Etkinlik A, B, C yönetim panelleri + **Bütçe, Sponsorlar ve Hakediş Ödemeleri** (`/yonetim/etkinlikler/{id}/butce`, `/hakedisler`) |
| Organizatör (Mali Yetkisiz) | Selin Demir | `org.genel@ornek.edu.tr` | Etkinlik A, B, C genel yönetim (başvuru, kabul, kamp, takım, jüri, medya, sertifika); bütçe/ödeme ekranlarında **404** alır |
| Eğitmen | Mert Aydın | `egitmen@ornek.edu.tr` | Etkinlik B ve C kamp takvimi, eğitim materyalleri, yoklama oturumu/kayıtları, soru-cevap, hakediş özeti (`/etkinlikler/{slug}/kamp/hakedisim`) |
| Yardımcı Eğitmen | Zeynep Çelik | `yardimci.egitmen@ornek.edu.tr` | Etkinlik B ve C'de atandığı eğitimler, yoklama yönetimi, destek talepleri ve kendi hakedişleri |
| Jüri 1 | Barış Öztürk | `juri1@ornek.edu.tr` | Etkinlik B'de 2 atanmış oyun (1'i taslak değerlendirmeli), Etkinlik C'de onaylanmış/kilitli değerlendirmeler (`/etkinlikler/{slug}/juri/oyunlar`) |
| Jüri 2 | Ece Şahin | `juri2@ornek.edu.tr` | Etkinlik B'de puan bekleyen 2 oyun, Etkinlik C'de onaylanmış değerlendirmeler |
| Katılımcılar (24 kişi) | Arda Yıldız … İpek Yavuz | `katilimci01@ornek.edu.tr` … `katilimci24@ornek.edu.tr` | Etkinlik B'de tüm 24 kişi (01–12 `programci`, 13–18 `tasarimci`, 19–24 `ses`) 6 takımda; Etkinlik C'de 12 kişi (01–06, 13–15, 19–21) 3 takımda ve `/sertifikalarim` |
| Başvuru Sahipleri (3 kişi) | Beren Koç, Emir Acar, Duru Polat | `basvuran1@ornek.edu.tr`, `basvuran2@ornek.edu.tr`, `basvuran3@ornek.edu.tr` | Etkinlik A'da gönderilmiş başvurular (`basvuran1` puanlanmış ve notlu, diğer ikisi değerlendirme bekliyor) |
| Ziyaretçi | Cem Arslan | `ziyaretci@ornek.edu.tr` | Kamuya açık etkinlik sayfaları, Etkinlik B/C sosyal duvarı, Etkinlik C halk oyu ve arşiv görünümü |

---

## 3. Örnek Etkinlikler ve Canlı Demo Senaryoları

### Etkinlik A — Başvurusu Açık (`baun-game-jam-2026-guz`)
**Durum:** Yayında (`published`), başvuru penceresi açık, dinamik form (v2) ve değerlendirme kriterleri (3 kriter, toplam ağırlık 100) tanımlı; 3 başvuru mevcut (1'i değerlendirilmiş).

1. Giriş yapmadan `/etkinlikler/baun-game-jam-2026-guz` sayfasını açıp güncel zümrüt yeşili temayı (`#047857`) ve açık başvuru tarihlerini gösterin.
2. `org.mali@ornek.edu.tr` ile giriş yapıp `/yonetim/etkinlikler` üzerinden Etkinlik A'nın form sürümünü (`/form`) ve değerlendirme kriterlerini (`/kriterler`) inceleyin.
3. `/basvurular` listesinde 3 başvuruyu gösterin; `Beren Koç` başvurusunun puanlanmış ve not eklenmiş detayını açın.
4. `Emir Acar` başvurusuna canlı olarak puan ve not ekleyip ağırlıklı toplamın güncellendiğini gösterin.
5. Çıkış yapıp kamuya açık `/etkinlikler/baun-game-jam-2026-guz/basvuru` sayfasında `@ornek.edu.tr` uzantılı bir adres yazın; demo ortamında doğrulama bağlantısı ekranda çıkar, başvuru formu onunla açılır.
6. `basvuran1@ornek.edu.tr` ile giriş yapın; gönderilmiş başvurusu, durumu ve transkripti salt okunur açılır.

### Etkinlik B — Eğitim / Yarışma Aşamasında (`baun-game-jam-2026-bahar`)
**Durum:** Yayında (`published`), kabul tamamlanmış (24 katılımcı), 2 tamamlanmış eğitim, bağlantılı materyaller, kapalı yoklama oturumları, hakediş tarifeleri ve onaylı hakedişler, 6 takım, açıklanmış tema (*"Zamanın Kıyısında"*), görev/devlog/destek, tarayıcıda oynanan 2 teslim edilmiş oyun (*Kum Saati Kaçışı*, *Kuzeyin Yankısı*), jüri atamaları (1'i taslak), duyuru, medya duvarı, "Kamp günleri" albümü, bütçe kalemleri, envanter zimmetleri ve organizatör görevleri.

1. `egitmen@ornek.edu.tr` ile `/etkinlikler/baun-game-jam-2026-bahar/kamp` sayfasında tamamlanan eğitimleri, bağlantılı materyalleri, soru-cevabı ve kapalı yoklama kayıtlarını gösterin; `/kamp/hakedisim` ekranında onaylı hakedişi açın.
2. `katilimci01@ornek.edu.tr` ile `/etkinlikler/baun-game-jam-2026-bahar/takim` ve `/oyun` sayfalarında takım görevlerini, devlog'u ve teslim edilmiş jüri sürümünü (*Kum Saati Kaçışı*) gösterin.
3. `juri1@ornek.edu.tr` ile `/etkinlikler/baun-game-jam-2026-bahar/juri/oyunlar` ekranında taslak değerlendirmeyi açın ve isterseniz onaylayın.
4. `org.mali@ornek.edu.tr` ile `/medya` ekranında moderasyon bekleyen katılımcı paylaşımını onaylayıp `/duvar` üzerinde göründüğünü gösterin.
5. `org.mali@ornek.edu.tr` ile `/duyurular` ekranında yayınlanmış duyuruyu ve katılımcı tarafındaki `/bildirimler` akışını gösterin.

### Etkinlik C — Tamamlanmış ve Arşivlenmiş (`baun-game-jam-2025-kis`)
**Durum:** Arşivlenmiş (`archived`, `event_archives` anlık görüntüsü kayıtlı), kendi görsel teması (lacivert `#1e3a8a`, logo ve kapak), tarayıcıda oynanan 3 yayınlanmış oyun (*Frekans 94*, *Son İstasyon*, *Mors Kulesi*), onaylı jüri değerlendirmeleri, açıklanmış sonuçlar ve ödüller (*Genel Derece* + *Halkın Seçimi*), halk oyları, medya fotoğrafları, kamuya açık sponsor, bütçe kayıtları ve sertifikalar (1'i iptal edilmiş).

1. **Kabul 20 (Tema İzolasyonu):** Giriş yapmadan `/arsiv/baun-game-jam-2025-kis` sayfasını açın; lacivert temayı (`#1e3a8a`), kazanan oyunları, ödülleri, sponsor logosunu ve fotoğrafları gösterin. Ardından Etkinlik A'nın yeni yeşil temasının (`#047857`) eski arşivi etkilemediğini karşılaştırın.
   Oyunlara tıklayınca `/etkinlikler/baun-game-jam-2025-kis/oyunlar/{oyun}` sayfasında "Tarayıcıda oyna" alanı açılır. Oyun kaynakları: `uygulama/database/seeders/oyunlar/`.
2. Arşiv sayfasında hiçbir kişisel e-posta veya telefon bilgisinin görünmediğini vurgulayın.
3. **Kabul 22 (Sertifika Doğrulama ve İptal):** `org.mali@ornek.edu.tr` ile Etkinlik C'nin `/sertifikalar` ekranından bir geçerli ve bir iptal edilmiş belge numarası kopyalayın.
4. `/sertifika-dogrula/{numara}` adresinde geçerli belgenin `gecerli`, iptal edilmiş belgenin ise `iptal` durumunu (kişisel veri sızdırmadan maskeli adla) gösterdiğini doğrulayın.
5. **Mali Yetki Ayrımı:** `org.mali@ornek.edu.tr` ile Etkinlik C'nin `/butce` ekranında (salt okunur) sponsor, gelir/gider ve eğitmen hakediş özetini açın; ardından `org.genel@ornek.edu.tr` ile aynı adrese girildiğinde **404** döndüğünü gösterin.
6. `katilimci01@ornek.edu.tr` ile `/sertifikalarim` üzerinden katılım ve ödül sertifikasının PDF indirmesini gösterin.

---

## 4. Yeni Ekranlar (SSS, Lojistik, Profil)

- **SSS:** Giriş yapmadan `/etkinlikler/baun-game-jam-2026-guz` sayfasında sık sorulan sorular görünür; `org.mali@ornek.edu.tr` ile `/yonetim/etkinlikler/{id}/sss` ekranında düzenlenir.
- **Lojistik:** `org.mali@ornek.edu.tr` ile Bahar etkinliğinin `/yonetim/etkinlikler/{id}/lojistik` ekranında 3 günlük yemek planı, 3 çalışma alanı ve takım tahsisleri görünür.
- **Takım alanı:** `katilimci01@ornek.edu.tr` ile `/etkinlikler/baun-game-jam-2026-bahar/takim` sayfasında takımın güncel ya da sıradaki çalışma alanı görünür.
- **Profil ve ad izni:** `katilimci01@ornek.edu.tr` ile `/profil` dolu görünür; `/arsiv/baun-game-jam-2025-kis` yalnız izin veren 5 katılımcının adını listeler (`katilimci04` izin vermediği için yoktur).
- Daha önce tohumlanmış bir veritabanına bu örnekler eklenmez; `migrate:fresh --seeder ornek_veri` ile baştan kurun.
