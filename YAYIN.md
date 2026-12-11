# Canlı Yayın Kılavuzu

Bu belge, Game Jam platformunu HTTPS üzerinden canlıya almak için iki yolu açıklar: **Render** (kalıcı barındırma) ve **Cloudflare Tunnel** (kendi bilgisayarınızdan geçici yayın).

## A) Render ile Canlı Yayın

1. **Hesap ve Blueprint:** [Render](https://render.com) hesabı açın, GitHub deponuzu bağlayın ve **New → Blueprint** seçeneğiyle kök dizindeki `render.yaml` dosyasını seçin.
2. **Panelden Girilecek Değerler:**
   - `APP_KEY`: Yerelde `uygulama/` dizininde `go run . key:generate --show` (veya `./app key:generate --show`) komutuyla üretilen `base64:...` değerini girin.
   - `APP_URL`: Render'ın oluşturduğu HTTPS adresini sonda `/` olmadan girin (ör. `https://game-jam.onrender.com`).
   - `TRUSTED_PROXIES`: `render.yaml` varsayılan olarak `10.0.0.0/8,172.16.0.0/12` içerir; güncel Render iç ağ aralığını Render belgesinden doğrulayın.
3. **Veritabanı Geçişleri:** Konteyner her açılışta önce `./app migrate --force` çalıştırır (`uygulama/Dockerfile` CMD), sonra sunucuyu başlatır. Ayrı bir adım ya da Render Shell gerekmez; ücretsiz planda da çalışır.
4. **İlk Sistem Yöneticisini Oluşturma (kendi bilgisayarınızdan, Shell gerekmez):**
   - Render panelinde `game-jam-db` → **Connect** → **External Database URL** değerini kopyalayın (bu bir sırdır; kimseyle paylaşmayın, dosyaya yazmayın).
   - PowerShell'de `uygulama` klasöründe, yalnız o pencere için ortam değişkenlerini verip komutu çalıştırın (ortam değişkenleri `.env`'deki değerleri geçersiz kılar):
     ```powershell
     $env:DATABASE_URL = "<External Database URL>"; $env:APP_URL = "https://game-jam.onrender.com"; $env:APP_ENV = "production"
     go run . kullanici:yonetici yonetici@ornek.edu.tr
     ```
   - Güvenlik gereği bağlantı konsola yazılmaz; ileti **sizin bilgisayarınızda** `uygulama/storage/app/private/kimlik-postalari/` altına `.eml` olarak düşer (git'e girmez). Dosyayı açıp bağlantıyla parolanızı belirleyin, sonra dosyayı silin ve PowerShell penceresini kapatın (değişkenler silinir).
5. **Kuyruk İşçisi:**
   - Laravel Go v0.3.0 kuyruk işçisini ayrı süreçte (`./app queue:work`) çalıştırır.
   - İlk yönetici komutu e-postayı doğrudan yazar; ancak panelden yeni kullanıcı daveti ve parola sıfırlama istekleri PostgreSQL `jobs` tablosuna kuyruklanır.
   - Ücretli planda `render.yaml` içindeki yorumlu `game-jam-worker` servisini etkinleştirin. Ücretsiz planda bekleyen işleri aynı yöntemle (External Database URL ile kendi bilgisayarınızdan) `go run . queue:work --stop-when-empty` çalıştırarak işleyebilirsiniz; e-postalar log sürücüsüyle sizin diskinize düşer.
   - Gerçek e-posta gönderimine geçerken `MAIL_MAILER`, `MAIL_FROM_ADDRESS` ve ilgili sağlayıcı anahtarını Render panelinden güncelleyin.
6. **Plan Sınırları:** Ücretsiz planın uyku süresi, veritabanı saklama süresi ve desteklenen özellikleri zamanla değişebilir; güncel koşulları Render fiyat sayfasından doğrulayın.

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
   - Derlenmiş ikili: `npm run build` ardından `go build -o app .` ve `./app` (kuyruk için ayrı terminalde `./app queue:work`)
5. **Uyarı:** Bilgisayar kapandığında veya `cloudflared` durduğunda yayın kesilir; her yeniden başlatmada yeni bir geçici adres üretilir.

## C) Yayın Sonrası Kontrol Listesi

- [ ] `GET /up` isteği `200 OK` dönüyor ve uygulama HTTPS üzerinden açılıyor.
- [ ] İlk sistem yöneticisi etkinleştirildi ve `/giris` üzerinden oturum açılabiliyor.
- [ ] Yanlış parola ile art arda 6 denemede `429 Too Many Requests` (hız sınırı) dönüyor; farklı bir ağdan/cihazdan gelen kullanıcı etkilenmiyor.
- [ ] `/yonetim/denetim` ekranında giriş olaylarında proxy adresi (`10.x` veya `127.0.0.1`) değil, gerçek istemci IP adresi görünüyor.
