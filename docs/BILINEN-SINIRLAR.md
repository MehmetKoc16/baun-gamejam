# Bilinen sınırlar

| # | Ne | Neden | Etkisi | İleride çözüm |
|---|---|---|---|---|
| 1 | Antivirüs motoru yok; yalnız yerel içerik denetimi (`services/dosya_denetim.go`) | Ek servis ve maliyet | Bilinen test imzası (EICAR), etkin içerikli PDF ve yasaklı arşiv içeriği yakalanır; yeni bir zararlı yazılım yakalanmayabilir. Oyun derleme arşivinde çalıştırılabilir dosyaya izin var | Yükleme sonrası kuyrukta ClamAV taraması, sonuç temizlenene kadar indirmeyi kapatma |
| 2 | Render ücretsiz plan uyur | 15 dk trafik olmayınca örnek kapanır | İlk istek yaklaşık 1 dk sürer; uyurken zamanlanmış görevler çalışmaz | Ücretli plan, ayrı kuyruk işçisi ve cron (`render.ucretli.yaml`) |
| 3 | Her açılışta demo verisi sıfırlanır (`DEMO_SIFIRLA=true`) | Disk kalıcı değil; dosya ve kayıt tutarlı kalsın | Gösterimde eklenen veri sonraki açılışta silinir | Kalıcı disk veya S3 uyumlu depolama, `DEMO_SIFIRLA=false` |
| 4 | Ücretsiz veritabanı süreli (~30 gün) | Render planı | Süre bitince site veritabanısız kalır | Ücretli veritabanı ya da yeniden kurulum; `pg_dump` ile yedek |
| 5 | Canlıda e-posta dışarı gönderilmiyor (`MAIL_MAILER=log`) | Sağlayıcı ve alan adı yok | Davet, aktivasyon, sıfırlama ve hatırlatma kimseye ulaşmaz. Başvuru doğrulama bağlantısı demo ortamında (`DEMO_SIFIRLA=true`) e-posta yerine ekranda gösterilir; yani demoda adresin sahibi olduğu kanıtlanmaz. Bir hesaba ait adresin bağlantısı başkasına gösterilmez. Uygulama içi bildirim çalışır | Resend gibi bir sağlayıcı, doğrulanmış alan adı, `DEMO_SIFIRLA=false` |
| 6 | Saklama süresi dolunca tam anonimleştirme olmaz: `students` satırı (öğrenci no, üniversite e-postası) kalır | "Daha önce reddedilene öncelik" kuralı başvuruları bu kimlikle eşler | Kişi hâlâ tanınabilir. Fakülte, bölüm ve sınıf da istatistik için kalır | Kimlik yerine tuzlu özet saklayıp eşlemeyi onunla yapmak |
| 7 | Performans ölçümü k6 ile değil, Go ile | k6 kurulu değil (kurulum onay ister) | `perf/k6` betikleri hazır ama sonuç tablosu k6 çıktısı değil | k6 kurup aynı senaryoları çalıştırmak |
| 8 | Bekleyen hakediş yanlış eğitmene açılırsa iptal edilemez | `payouts` için iptal durumu yok; tetikleyici silmeyi reddeder | Kayıt listede kalır; hakedişi olan eğitmen ataması da kaldırılamaz. Onaylanmazsa ödeme doğmaz | `cancelled` durumu ve gerekçeli iptal işlemi (yeni migrasyon) |
| 9 | Seçim sonucu tarihi geldikten sonra değişen karar adaya hemen yansır | Kararlar etkinlik bitene kadar değişebilir | Aday önce "yedek", sonra "kabul edildi" görebilir. Tarihi organizatör belirler; boşsa eğitimlerin başlangıcıdır | Açıklanan sonucu kilitlemek, değişikliği bildirimle duyurmak |
| 10 | Reverb canlıda yok | Ücretsiz planda tek servis | Duvar 15 sn'lik yoklamayla güncellenir | `render.ucretli.yaml` ile Reverb servisi |
| 11 | Video dosyası yüklenemez; yalnız bağlantı eklenir | Ücretsiz sunucuda 512 MB bellek var, disk kalıcı değil | Tanıtım filmi ve duvar videoları YouTube gibi bir siteden bağlantıyla gösterilir | S3 uyumlu depolama ve kuyrukta video dönüştürme |
| 12 | Öğrencilik OBS'den doğrulanmaz | OBS'ye erişim yok | Üniversite e-postası ve transkript denetlenir; mezun ya da kaydı donmuş kişi ayırt edilemez | OBS erişimi verilirse otomatik sorgu |

İlgili: [YEDEKLEME.md](YEDEKLEME.md), [../YAYIN.md](../YAYIN.md).
