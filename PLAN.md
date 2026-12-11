# Game Jam Yönetim Platformu — Plan (TASLAK, 2026-12-08)

Şartname: `Game_Jam_Donem_Projesi.pdf`. Bireysel proje, teslim tarihi henüz verilmedi.
Bu belge konuşarak netleştirilecek; "Açık kararlar" bölümü kapanmadan Faz 1'e geçilmez.

## 1. Teknoloji seçimi ve gerekçesi

| Katman | Seçim | Gerekçe |
|---|---|---|
| Backend | **Laravel Go** (0.x beta, 2 Aralık 2026) | Hoca, yapay zekânın varsayılan önerisi yerine yeni teknolojiye yönlendirdi. Rust sürümüyle aynı özellikler, ama derleme ~1 sn (Rust ~55 sn). Canlı kod değişikliği (savunma 4 puan) ve tek kişilik 20 modül için hızlı döngü gerekiyor. |
| Frontend | Inertia + React 19 + **TypeScript** + Tailwind v4 | Laravel Go ile hazır geliyor. PDF'teki TypeScript şartını karşılıyor. |
| Veritabanı | **PostgreSQL** | Kısmi unique index, satır kilidi (`SELECT … FOR UPDATE`), CHECK kısıtları. Mükerrer kayıt ve son kontenjan yarışı veritabanı seviyesinde çözülür. |
| Kuyruk | Laravel Go kuyruğu, **database sürücüsü** | Redis yok, servis sayısı az. E-posta tekrar denemesi, PDF üretimi. |
| Uzun süreli akışlar | Laravel Go **durable workflows** | Kabul daveti → onay bekle → son tarih → yedek adaya davet. |
| Gerçek zamanlı | Reverb (WebSocket) | Canlı paylaşım duvarı, geri sayım, jüri ilerlemesi. |
| E-posta | Geliştirmede `log` mailer, üretimde Resend | SMTP duyuruda yok. Resend ücretsiz katmanı yeterli, alan adı ister. |
| Dosyalar | Geliştirmede yerel disk, üretimde S3 uyumlu depolama | Transkript gizli alanda, medya açık alanda. S3 desteği Faz 0'da doğrulanacak. |
| HTML5 oyunlar | **Ayrı alan adı** + `iframe sandbox="allow-scripts"` (allow-same-origin YOK) + CSP | Oyun, ana sitenin çerezine ve verisine erişemez (kabul testi 23). |
| Test | `go test` (birim + entegrasyon, sahte saat), Playwright (uçtan uca), k6 (performans) | Kabul testleri 01–24 tek tek otomatik test olur. |
| Yayına alma | VPS + Caddy (otomatik HTTPS) + tek Go binary + PostgreSQL | Go Linux'a çapraz derlenir, Docker şart değil. |

## 2. Bilinen riskler ve karşılıkları

| Risk | Karşılık |
|---|---|
| Beta, 0.x: API değişebilir | Sürüm sabitlenir, yükseltme yalnız bilinçli yapılır. Yükseltmeler sürüm notlarına yazılır. |
| Yapay zekâ framework'ü bilmiyor | Framework'ün kendi dokümanı (paketle gelen Markdown belgeleri) her görevde kaynak olarak verilir. |
| Hız sınırlama duyuruda yok | Faz 0'da bakılır. Yoksa kendi middleware'imiz yazılır (giriş ve API için). |
| Genel imzalı bağlantı yok | Aktivasyon, sıfırlama ve dosya bağlantısı için kendi süreli tek kullanımlık token tablomuz kullanılır (veritabanında token'ın yalnız özeti tutulur). |
| Migrasyonlar yalnız ileri | Hatalı migrasyon yeni migrasyonla düzeltilir. Yedekleme/geri yükleme `pg_dump` ile belgelenir. |
| Sütun adları çalışma zamanında denetleniyor | Her modül için entegrasyon testi şart. |
| Windows'ta davranışı bilinmiyor | Faz 0'ın ilk amacı bu. |

## 3. Fazlar

Her fazın sonunda uygulama **canlıda çalışır**. Sahte ya da yarım işlev puan almadığı için bir faz bitmeden sonrakine geçilmez.

### Faz 0 — Deneme (1-2 gün): Laravel Go bu iş için yeterli mi?
Kurulum: Node 22.18+ (şu an 22.15), PostgreSQL (kurulu değil), Laravel CLI.
Denenecekler (her biri geçti/kaldı olarak not edilir):
1. `laravel new` ile proje kurma, `laravel dev` ile Windows'ta çalıştırma
2. PostgreSQL bağlantısı + migrasyon + **kısmi unique index** (ham SQL gerekiyor mu?)
3. Transaction içinde `SELECT … FOR UPDATE` yazılabiliyor mu?
4. Oturum açma, kapatma, başka cihazdaki oturumu iptal etme
5. Dosya yükleme: boyut ve tür kontrolü, gizli alanda saklama, S3 sürücüsü var mı?
6. Kuyrukta e-posta işi + başarısız işin tekrar denenmesi
7. Sahte saatle test (ör. "son tarih geçince başvuru reddedilir")
8. Hız sınırlama var mı?
9. Inertia + React + TypeScript sayfası

Çıkış ölçütü: 1–7 geçerse Laravel Go ile devam. 2, 3 ya da 4 kalırsa yeniden karar.

### Faz 1 — Çekirdek ve güvenlik (puanın ağırlığı burada)
- Repo, dal düzeni, CI (`go test`, lint, frontend build), `.gitignore`, ortam değişkenleri
- Kullanıcı, **etkinlik bazlı rol** modeli (bir kişide birden fazla rol), yetki politikaları
- Giriş, parola değiştirme/sıfırlama, hesap aktivasyonu, başarısız girişe hız sınırı, oturum iptali
- Denetim kaydı (kim, ne zaman, neyi değiştirdi)
- Etkinlik: oluşturma, taslak/yayın/arşiv, önceki etkinlikten kopyalama, aşamalar ve tarihler
- **Dinamik yapılandırma altyapısı** (PDF madde 20): kontenjan, kriter, eşik gibi ayarlar koddan değil panelden gelir
- İlk canlı yayın (VPS + HTTPS)
- Kabul testleri: 06 (yetkisiz etkinliğe erişim)

### Faz 2 — Başvuru, seçim, kabul
- Dinamik başvuru formu, fakülte/bölüm listeleri, transkript yükleme (≤10 MB, gizli)
- Üniversite e-postası doğrulaması (OBS yok)
- Mükerrer başvuru engeli (veritabanında), süre içinde güncelleme
- Değerlendirme: kriterler ve ağırlıklar, organizatörlerin bağımsız puanı ve notu, GitHub API (kesintide sistem çalışmaya devam eder)
- Önceki yıllarda reddedilenlerin tespiti ve önceliği, 2. ve 3. sınıflara öncelik, asil/yedek liste, gerekçeli manuel seçim, dışa aktarma
- Kabul workflow'u: hesap açma, tek kullanımlık geçici şifre, onay son tarihi, yedek adaya davet, e-posta tekrar denemesi
- Kabul testleri: 01–05, 07, 21

### Faz 3 — Eğitim kampı
- Eğitim takvimi, eğitmen ve yardımcı eğitmen atama, materyaller, soru-cevap, eğitim değerlendirmesi
- Yoklama: manuel + **süreli dönen QR**, mükerrer kayıt engeli, devam oranı, uyarılar, değişiklik geçmişi
- Ücret: kişi ve eğitim bazlı tarife, gerçekleşen süre onayı, hakediş (onay anındaki tarifenin kopyası saklanır), düzeltme kaydı, ödeme durumları, raporlar
- Kabul testleri: 08, 09, 15–18

### Faz 4 — Game Jam
- Yaratıcı girdiler (takım kurulana kadar gizli)
- Takım oluşturma algoritması (programcı/tasarımcı oranı; yetersizse tutarsız takım üretmez), ön izleme, geçmiş
- Temanın belirlenen saatte açılması (sorgu seviyesinde korunur), süre uzatma, takım görevleri, devlog, destek talepleri
- Oyun teslimi: sürümler, son tarih kontrolü, jüriye sunulan sürümün kesinleşmesi
- HTML5 oyunların ayrı alan adında izole oynatılması
- Jüri: kriter, ağırlık (hatalı ağırlık reddedilir), taslak/onay, eşitlik kuralları, ödül kategorileri, zamanlı sonuç açıklama
- Halkın favorisi (mükerrer ve kötüye kullanım amaçlı oy engeli)
- Kabul testleri: 10–14, 23, 24

### Faz 5 — Sosyal alan, belgeler, bütçe, arşiv, istatistik
- Medya paylaşımı, moderasyon, albümler, canlı paylaşım duvarı (Reverb), görsel optimizasyonu
- Sertifika: şablon, PDF, benzersiz numara + QR doğrulama, iptal
- Sponsor, bütçe, gelir/gider, envanter, organizatör görevleri
- Arşiv: her etkinlik kendi temasıyla kalıcı (tema sürümlenir), kişisel veri gizli
- Yönetim paneli: grafikler, filtreler, Excel/CSV/PDF çıktısı
- Bildirim ve duyurular, e-posta şablonları, hatırlatmalar
- Kabul testleri: 19, 20, 22

### Faz 6 — Sertleştirme ve teslim
- Güvenlik testleri (OWASP ASVS kontrol listesi), k6 ile performans ölçümü
- Belgeler: README, kurulum/deploy, teknoloji gerekçeleri (bu belgenin 1. bölümü), mimari ve ER diyagramı, yetki matrisi, API, tehdit analizi, test raporu, yedekleme, bilinen sınırlılıklar
- En az 3 örnek etkinlik (başvurusu açık / eğitim veya yarışma aşamasında / tamamlanmış ve arşivlenmiş), demo rol hesapları, sentetik veri
- Savunma provası: mimari, veri modeli, güvenlik anlatımı ve canlı değişiklik denemesi

## 4. Açık kararlar
1. ~~Kodu kim yazacak?~~ **KARAR (2026-12-08):** Claude orkestra şefi; tasarımı ve görev metnini yazar, kodu alt ajanlar (Codex, agy) yazar. Claude testleri çalıştırır ve diff'i inceler, 2026-12-11'den beri fazlar arası sormadan ilerlenir; her faz sonunda FAZn-SAVUNMA.md yazılır. Savunma hazırlığı için her modülün sonunda kısa bir anlatım yapılır: mimari, veri modeli, güvenlik kararları.
2. ~~Barındırma ve alan adı~~ **KARAR (2026-12-11):** Render (render.yaml hazır) ya da kısa süre kendi bilgisayardan Cloudflare Tunnel; adımlar YAYIN.md'de. Oyunlar için ayrı alan adı Faz 4'te.
3. **Hocaya teyit:** backend Go, frontend TypeScript; PDF'teki "TypeScript ile tip güvenliği" maddesi böyle karşılanmış sayılır mı?
4. ~~Yerel PostgreSQL~~ **KARAR (2026-12-10):** Windows'a doğrudan PostgreSQL 18 (veri C:\Users\pc\pgdata\18).
