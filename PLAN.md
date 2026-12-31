# Plan ve teknoloji gerekçeleri

Şartname: `Game_Jam_Donem_Projesi.pdf` · bireysel proje · teslim 3 Ocak 2027.
İlk plan 8 Aralık 2026'da yazıldı; bu sürüm (31 Aralık) gerçekleşen durumu anlatır.

## 1. Teknoloji seçimi ve gerekçesi

| Katman | Seçim | Gerekçe |
|---|---|---|
| Backend | **Laravel Go** v0.3.0 (Go 1.27) | Yeni bir teknoloji denemek istendi. Derleme yaklaşık 1 sn; tek kişilik geniş kapsam için hızlı döngü gerekiyordu. Tek çalıştırılabilir dosya olarak yayınlanır. |
| Frontend | Inertia + React + **TypeScript** + Tailwind v4 | Laravel Go ile hazır gelir; ayrı bir API katmanı yazmadan tip güvenli sayfalar kurulur. |
| Veritabanı | **PostgreSQL 18** | Kısmi tekil indeks, satır kilidi (`SELECT … FOR UPDATE`), CHECK kısıtları ve tetikleyiciler. Mükerrer kayıt ve son kontenjan yarışı veritabanında çözülür. |
| Kuyruk | Laravel Go kuyruğu, veritabanı sürücüsü | Redis gerekmez, servis sayısı az kalır. E-posta, belge ve GitHub işleri burada çalışır. |
| Zamanlı işler | Zamanlayıcı + veritabanındaki son tarihler | Süresi dolan davet, yedek adaya davet, hatırlatma ve veri silme. Durum tabloda durduğu için sunucu yeniden başlasa da kaybolmaz. |
| Gerçek zamanlı | Reverb (isteğe bağlı), yoksa 15 sn'de bir yoklama | Paylaşım duvarı. Ücretsiz planda tek servis olduğu için canlıda yoklama kullanılır. |
| E-posta | Resend desteği hazır; canlıda kapalı | Alan adı ve sağlayıcı hesabı yok ([bilinen sınırlar](docs/BILINEN-SINIRLAR.md), 5). |
| Dosyalar | Yerel disk: gizli ve açık alan ayrı | Transkript yalnız yetki denetiminden geçen adresten iner. |
| HTML5 oyunlar | `iframe sandbox` (`allow-same-origin` yok) + CSP + süreli imzalı adres; istenirse ayrı alan adı | Oyun, sitenin çerezine ve verisine erişemez (kabul testi 23). |
| Test | `go test` (gerçek PostgreSQL, sahte saat), Playwright, Go ile yük ölçümü | 24 kabul testinin her biri otomatik ([test raporu](docs/TEST-RAPORU.md)). |
| Yayın | Docker + Render ücretsiz plan | Kart istemeden HTTPS'li adres; `main` dalına gönderilen her sürüm kendiliğinden yayınlanır. Ücretli düzen `render.ucretli.yaml` dosyasında. |

## 2. Riskler ve karşılıkları

| Risk | Karşılık |
|---|---|
| Framework 0.x: arayüzü değişebilir | Sürüm sabit; yükseltme bilinçli yapılır ve sürüm notuna yazılır. |
| Framework hakkında az kaynak var | Paketle gelen belgeler esas alındı. |
| Genel imzalı bağlantı yok | Aktivasyon ve sıfırlama için süreli, tek kullanımlık belirteç tablosu; veritabanında yalnız özeti durur. |
| Migrasyonlar yalnız ileri gider | Hata yeni migrasyonla düzeltilir; geri dönüş için [yedekleme](docs/YEDEKLEME.md). |
| Sütun adları çalışma zamanında denetlenir | Her modülün özelliği gerçek veritabanıyla test edilir. |

## 3. Fazlar

Her fazın sonunda uygulama çalışır durumdaydı; ayrıntı faz notlarında.

| Faz | Kapsam | Kabul testleri | Not |
|---|---|---|---|
| 0 | Laravel Go bu iş için yeterli mi denemesi | — | [Faz 0](FAZ0-SONUC.md) |
| 1 | Giriş, etkinlik bazlı roller, denetim kaydı, etkinlik ayarları | 06 (yetki temeli) | [Faz 1](FAZ1-SAVUNMA.md) |
| 2 | Başvuru, değerlendirme, seçim, kabul | 01–06, 19, 21 | [Faz 2](FAZ2-SAVUNMA.md) |
| 3 | Eğitim, QR yoklama, hakediş | 07–09, 16–18 | [Faz 3](FAZ3-SAVUNMA.md) |
| 4 | Takım, tema, oyun teslimi, jüri, halk oyu | 10–15, 23, 24 | [Faz 4](FAZ4-SAVUNMA.md) |
| 5 | Duvar, sertifika, bütçe, arşiv, istatistik | 19, 20, 22 | [Faz 5](FAZ5-SAVUNMA.md) |
| 6 | Güvenlik, performans, belgeler, yayın | — | [Faz 6](FAZ6-SAVUNMA.md) |

## 4. Kararlar

| Tarih | Karar |
|---|---|
| 8 Aralık | Geliştirmede yapay zekâ yardımcıları kullanılır; her değişiklik incelenip testlerle doğrulanır. |
| 10 Aralık | Yerelde Docker yerine doğrudan PostgreSQL 18. |
| 14 Aralık | Yayın Render ücretsiz planında; ayrı kuyruk işçisi, Reverb ve kalıcı disk ücretli düzene bırakıldı. |
| 28 Aralık | Performans k6 yerine Go ile ölçüldü; k6 betikleri depoda duruyor. |
| 31 Aralık | Video dosyası yüklenmez, bağlantı olarak eklenir ([bilinen sınırlar](docs/BILINEN-SINIRLAR.md), 11). |
