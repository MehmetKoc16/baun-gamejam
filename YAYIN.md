# Canlı Yayın Kılavuzu

Bu belge, Game Jam platformunu HTTPS üzerinden canlıya almak için iki yolu açıklar: **Render** (kalıcı barındırma) ve **Cloudflare Tunnel** (kendi bilgisayarınızdan geçici yayın).

## A) Render ile Canlı Yayın

> **Güncel durum:** Canlı site ücretsiz planda tek servisle çalışır (`render.yaml`, `baslat.sh` rolü `tek`). A.1–A.3, kalıcı kullanım için hazır duran ücretli dört servisli düzeni (`render.ucretli.yaml`) anlatır.

### A.1 Servisler (Faz 6a)

`render.ucretli.yaml` tek Docker imajından (`uygulama/Dockerfile`) dört servis ve bir veritabanı tanımlar. Rolü `uygulama/baslat.sh` seçer; her servisin `dockerCommand` alanı `/app/baslat <rol>` biçimindedir.

| Servis | Render türü | Komut | Görevi |
| --- | --- | --- | --- |
| `game-jam` | Web Service | `/app/baslat web` | HTTP sunucusu (`PORT` → `SERVER_PORT`), sağlık ucu `/up`. **Pre-deploy:** `/app/baslat migrate` (= `./app migrate --force`) |
| `game-jam-kuyruk` | Background Worker | `/app/baslat kuyruk` (= `./app queue:work`) | `jobs` tablosundaki işler: e-posta outbox (`mail_deliveries`), kimlik postaları, sertifika üretimi, GitHub profili, Reverb yayınları |
| `game-jam-zamanlayici` | Cron Job, `* * * * *` | `/app/baslat zamanlayici` (= `./app schedule:run`) | Hatırlatmalar (5 dk), planlı duyurular, e-posta yeniden denemesi, süresi dolan davetler (her dk), devamsızlık uyarıları (gece 00:00 UTC) |
| `game-jam-reverb` | Web Service | `/app/baslat reverb` (= `./app reverb:start`) | Canlı paylaşım duvarı için WebSocket sunucusu (isteğe bağlı) |
| `game-jam-db` | PostgreSQL | — | Tüm servislerin ortak veritabanı (`fromDatabase`) |

- **Ortak değişkenler:** `game-jam-ortak` ortam grubu (`envVarGroups`) `APP_KEY`, `APP_URL`, posta, kuyruk ve Reverb ayarlarını tutar; servisler `fromGroup` ile alır. `APP_KEY` yalnız bir kez (`generateValue`) üretilir, böylece web, kuyruk ve zamanlayıcı aynı anahtarla şifreler/çözer. Render'ın ürettiği değer `base64:` öneksiz olduğundan `baslat.sh` öneki ekler (yalnız 32 bayta çözülen öneksiz değerde).
- **Migrasyon tek sefer:** Migrasyon artık konteyner açılışında değil, yalnız web servisinin `preDeployCommand` adımında çalışır; kuyruk ve zamanlayıcı migrasyon çalıştırmaz. Laravel Go migrasyon sırasında veritabanı kilidi tutar; yine de iki kez çalışsa her migrasyon bir kez uygulanır.
- **Neden Cron Job:** Laravel Go belgesi (`docs/deployment.md`, `docs/scheduling.md`) üretimde zamanlayıcının "her dakika `schedule:run`" cron girdisiyle çalışmasını önerir; `schedule:work` yerel geliştirme içindir. Render Cron Job tam olarak budur ve bir cron işinin aynı anda tek çalışması olur. Ücret nedeniyle ayrı cron istemezseniz alternatif: kuyruk işçisi yerine ikinci bir Background Worker'da `/app/baslat zamanlayici-dongu` (= `./app schedule:work`) çalıştırın; aynı görevleri kalıcı süreçte dakikada bir çalıştırır.
- **Jüri hatırlatmaları** bilinçli olarak organizatörün `/juri-atamalari` ekranındaki eyleminden kuyruğa alınır (jüri başına tek ileti); zamanlayıcıya bağlı değildir. Kuyruk işçisi çalıştığı sürece gönderilir.

### A.2 İlk Kurulum

1. **Hesap ve Blueprint:** [Render](https://render.com) hesabı açın, GitHub deponuzu bağlayın ve **New → Blueprint** ile kök dizindeki `render.yaml` dosyasını seçin. Render ortam grubunu, beş kaynağı ve üretilen `APP_KEY`/`REVERB_APP_SECRET` değerlerini oluşturur.
2. **Ortam grubunu düzeltin (Dashboard → Environment Groups → `game-jam-ortak`):**
   - `APP_URL`: Render'ın web servisine verdiği HTTPS adresi, sonda `/` olmadan (ör. `https://game-jam.onrender.com`). Ad doluysa Render sonuna ek getirir; o zaman grubu güncelleyin.
   - `REVERB_HOST` ve `VITE_REVERB_HOST`: `game-jam-reverb` servisinin adresi (şema olmadan, ör. `game-jam-reverb.onrender.com`).
   - `game-jam-reverb` servisindeki `REVERB_APP_ALLOWED_ORIGINS`: `APP_URL`'deki makine adı (özel alan adı kullanıyorsanız o ad).
   - Daha önce bu Blueprint'i `APP_KEY` elle girilerek kurduysanız eski değeri gruba taşıyın ve servis düzeyindeki `APP_KEY`'i silin; anahtar değişirse oturumlar, kuyruktaki şifreli işler ve oynatma belirteçleri geçersiz olur.
   - `VITE_*` değerleri derleme sırasında pakete gömülür (Dockerfile `ARG`): değiştirdikten sonra web servisinde **Manual Deploy → Clear build cache & deploy** yapın.
3. **Veritabanı geçişleri:** Her dağıtımda `game-jam` servisinin pre-deploy adımı `./app migrate --force` çalıştırır; başarısız olursa yeni sürüm yayına alınmaz. Kuyruk ve zamanlayıcı servisleri web'den bağımsız dağıtılır; yeni migrasyon gerektiren bir sürümde birkaç saniye eski şemayla çalışabilirler (işler yeniden denenir).
4. **İlk Sistem Yöneticisini Oluşturma (kendi bilgisayarınızdan, Shell gerekmez):**
   - Render panelinde `game-jam-db` → **Connect** → **External Database URL** değerini kopyalayın (bu bir sırdır; kimseyle paylaşmayın, dosyaya yazmayın).
   - PowerShell'de `uygulama` klasöründe, yalnız o pencere için ortam değişkenlerini verip komutu çalıştırın (ortam değişkenleri `.env`'deki değerleri geçersiz kılar):
     ```powershell
     $env:DATABASE_URL = "<External Database URL>"; $env:APP_URL = "https://game-jam.onrender.com"; $env:APP_ENV = "production"
     go run . kullanici:yonetici yonetici@ornek.edu.tr
     ```
   - Güvenlik gereği bağlantı konsola yazılmaz; ileti **sizin bilgisayarınızda** `uygulama/storage/app/private/kimlik-postalari/` altına `.eml` olarak düşer (git'e girmez). Dosyayı açıp bağlantıyla parolanızı belirleyin, sonra dosyayı silin ve PowerShell penceresini kapatın (değişkenler silinir).
5. **E-posta:** `MAIL_MAILER=log` iken kuyruk işçisi iletileri **kendi konteynerinin geçici diskine** `.eml` olarak yazar; kimse okuyamaz ve yeniden dağıtımda silinir. Gerçek kullanıcılar için grupta `MAIL_MAILER`, `MAIL_FROM_ADDRESS` ve sağlayıcı anahtarını (ör. `RESEND_API_KEY`) panelden girin. Durum `/yonetim/...` kabul ekranlarında ve `mail_deliveries.status` (`queued` → `sent`/`failed`/`skipped`) sütununda izlenir.
6. **Kuyruk komutları (Render Shell veya External Database URL ile kendi bilgisayarınızdan):** başarısız işler `./app queue:failed`, yeniden deneme `./app queue:retry all`.

### A.3 Reverb (Canlı Duvar)

- `BROADCAST_CONNECTION=reverb` iken web servisi duvar sayfasında canlı kanalı açar (`services.CanliYayin`), yayın işi kuyruğa düşer ve **kuyruk işçisi** Reverb'e `https://REVERB_HOST:443` üzerinden imzalı istek atar. Tarayıcı `wss://VITE_REVERB_HOST` adresine bağlanır; TLS Render'da sonlanır, `baslat.sh` Render'ın `PORT` değerini `REVERB_SERVER_PORT` yapar.
- Reverb kapalı/uykudaysa: yayın işi otomatik yeniden denenir; duvar canlı moddayken de 60 sn'de bir sürüm ucunu yoklar (`resources/js/pages/Sosyal/Duvar.tsx`), bu yüzden güncellemeler en geç bir dakikada görünür.
- **Reverb'i hiç kullanmamak için:** `game-jam-reverb` servisini silin (veya Blueprint'ten çıkarın), grupta `BROADCAST_CONNECTION=discard` yapın ve `VITE_REVERB_APP_KEY`'i silip web servisini önbelleksiz yeniden derleyin. Echo kurulmaz, duvar 15 sn'lik ETag/`304` yoklamasıyla çalışır.
- Laravel Go belgesine göre `reverb:start` tek süreçli ve bellek içidir; üretimde ölçeklenmez. Bu proje tek örnekle çalıştığı için yeterlidir; tek Reverb örneğinden fazlasını çalıştırmayın.

### A.4 Oyun Alanı Alan Adı (`GAME_SANDBOX_HOST`)

HTML5 oyunları ana siteden farklı bir alan adında sunmak izolasyonu güçlendirir (FAZ4-SAVUNMA.md). Uygulama tanımlıysa oyun rotalarını yalnız o makine adına bağlar (`routes/oyun_alani.go`), oynatma adresini o adla ve `APP_URL` şemasıyla üretir, `frame-ancestors` ise yalnız `APP_URL` kökenine izin verir (`handlers/oyunalani/oyunalani.go`). Test: `TestOyunAlaniAyriAlanAdindaSunulurVeAnaAlanAdindaYanitVermez`.

1. Bir alan adı seçin; ana siteden ayrı bir kayıtlı alan adı (ör. `ornekoyunlar.com.tr`) en güçlüsüdür, aynı alan adının alt adı (ör. `oyun.ornek.edu.tr`) da çalışır (çerezler makineye özgü olduğu için sızmaz).
2. Render → `game-jam` → **Settings → Custom Domains → Add** ile adı ekleyin (veya `render.yaml`'daki yorumlu `domains:` satırını açın). Render'ın gösterdiği DNS kaydını alan adı sağlayıcınızda oluşturun (alt ad için genellikle `CNAME oyun → game-jam.onrender.com`); doğrulanınca Render TLS sertifikasını kendisi verir.
3. `game-jam` servisine `GAME_SANDBOX_HOST=oyun.ornek.edu.tr` ekleyin (yalnız makine adı; `https://` ve `/` yok). Web servisi yeniden başlar.
4. Kontrol: oyun sayfasındaki iframe `https://oyun.ornek.edu.tr/oyun-alani...` adresini açmalı; aynı yol ana alan adında `404` dönmeli.

Not: Oyun dosyaları web servisinin diskindedir; bu yüzden oyun alanı ayrı bir Render servisi olamaz, aynı servise ikinci alan adı olarak eklenir. Tanımlanmazsa oyunlar ana alan adında, çerezsiz rota + CSP `sandbox` ile sunulmaya devam eder.

### A.5 Plan Sınırları

- Render'da ücretsiz örnek tipi web servisleri ve PostgreSQL için sunulur; **Background Worker ve Cron Job ücretsiz örnekle çalışmaz**, en az ücretli `starter` tipi gerekir. `preDeployCommand` da ücretsiz örnekte desteklenmediği için `render.yaml` web servisini `starter` seçer. Reverb `free` bırakıldı: boşta uyur, ilk bağlantıda uyanır.
- Ücretsiz web örneği boşta uyur ve ücretsiz örnek saatleri tüm ücretsiz servislerde paylaşılır; ücretsiz PostgreSQL'in süre ve boyut sınırları vardır. Güncel fiyat, saat ve süre sınırlarını Render fiyat sayfasından doğrulayın; bu belge fiyat vermez.
- **Tamamen ücretsiz yol (kısıtlı):** web servisini `plan: free` yapın, `preDeployCommand` satırını silin ve servise `BASLANGICTA_MIGRATE=true` ekleyin (`baslat.sh` web açılışında migrasyonu çalıştırır); `game-jam-kuyruk` ve `game-jam-zamanlayici` servislerini Blueprint'ten çıkarın. Bu durumda bekleyen işleri kendi bilgisayarınızdan External Database URL ile `go run . queue:work --stop-when-empty`, zamanlanmış görevleri `go run . schedule:run` ile elle işlemeniz gerekir (e-postalar log sürücüsüyle sizin diskinize düşer).
- Her servis imajı ayrı derler (Node + Go aşamaları); dağıtım süresi servis sayısıyla artar.

## B) Kendi Bilgisayardan Geçici Yayın (Cloudflare Tunnel)

Kısa süreli sunum veya test için bilgisayarınızdaki uygulamaya HTTPS adresi verebilirsiniz:

1. [cloudflared](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/) aracını kurun ve hızlı tüneli başlatın:
   ```shell
   cloudflared tunnel --url http://localhost:8000
   ```
2. Çıktıda verilen `https://<rastgele>.trycloudflare.com` adresini kopyalayın.
3. `uygulama/.env` dosyasında şu ayarları yapın:
   ```ini
   APP_URL=https://<rastgele>.trycloudflare.com
   TRUSTED_PROXIES=127.0.0.1/32
   ```
   (Üretim kipinde denemek için `APP_ENV=production` ve `APP_DEBUG=false` kullanın.)
4. `uygulama/` dizininde uygulamayı başlatın:
   - Geliştirme kipi (sunucu + kuyruk işçisi + Vite birlikte): `npm run dev` (veya `laravel dev`)
   - Derlenmiş ikili: `npm run build` ardından `go build -o app .` ve `./app` (ayrı terminallerde kuyruk için `./app queue:work`, zamanlayıcı için `./app schedule:work`)
5. **Uyarı:** Bilgisayar kapandığında veya `cloudflared` durduğunda yayın kesilir; her yeniden başlatmada yeni bir geçici adres üretilir.

## C) Yayın Sonrası Kontrol Listesi

- [ ] `GET /up` isteği `200 OK` dönüyor ve uygulama HTTPS üzerinden açılıyor.
- [ ] İlk sistem yöneticisi etkinleştirildi ve `/giris` üzerinden oturum açılabiliyor.
- [ ] Yanlış parola ile art arda 6 denemede `429 Too Many Requests` (hız sınırı) dönüyor; farklı bir ağdan/cihazdan gelen kullanıcı etkilenmiyor.
- [ ] `game-jam-kuyruk` günlüğünde `Processing jobs from \`database:default\``, `game-jam-zamanlayici` çalıştırmalarında görev adları (`hatirlatmalar`, `planli-duyurular` ...) görünüyor; `mail_deliveries` satırları `queued` durumunda birikmiyor.
- [ ] Reverb kullanılıyorsa duvar sayfası "Canlı" rozetini gösteriyor ve `game-jam-reverb` `/up` isteğine `200` dönüyor.
- [ ] `/yonetim/denetim` ekranında giriş olaylarında proxy adresi (`10.x` veya `127.0.0.1`) değil, gerçek istemci IP adresi görünüyor.
