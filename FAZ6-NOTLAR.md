# Faz 6 Çalışma Notları

Bu dosya, ileride yazılacak `FAZ6-SAVUNMA.md` için ham notlardır.

## Faz 6a — Render: Kuyruk Çalışanı, Zamanlayıcı, Reverb ve Oyun Alanı Alan Adı

### Sorun

Faz 5 sonunda Render Blueprint'i yalnız web servisini çalıştırıyordu. `QUEUE_CONNECTION=database` olduğu için `mail_deliveries` outbox satırları, kimlik postaları, sertifika üretim işleri (`IssueCertificates`) ve GitHub profili işleri `jobs` tablosunda sonsuza dek bekliyordu; `schedule:run` hiç çalışmadığından hatırlatmalar, planlı duyurular ve e-posta yeniden denemeleri üretilmiyordu; Reverb olmadığından canlı duvar 15 sn'lik yoklamaya düşüyordu. `GAME_SANDBOX_HOST` hiçbir yerde tanımlı değildi.

### Çerçeve incelemesi (go.laravel.com v0.3.0 belgeleri)

- `docs/deployment.md`: üretimde sunucu yanında süreç yöneticisi altında `./app queue:work`, zamanlayıcı için her dakika `./app schedule:run` cron girdisi; migrasyon dağıtım başına bir adımda `./app migrate --force`.
- `docs/scheduling.md`: `schedule:work` "yerelde" dakikada bir aynı `runSchedule` mantığını çalıştırır; `WithoutOverlapping`/`OnOneRunner` kilitleri paylaşılan önbellek ister (`CACHE_STORE=database` zaten öyle).
- `docs/websockets.md`: `reverb:start` tek süreçli, bellek içi; belge üretimde yönetilen Reverb önerir. `docs/broadcasting.md`: yayınlar kuyruk üzerinden gider (işçi şart), Reverb ulaşılamazsa iş yeniden denenir.
- Tek ikili tüm rolleri alt komut olarak çalıştırır: `./app` (sunucu), `queue:work`, `schedule:run`, `schedule:work`, `reverb:start`, `migrate`.
- `kimlik` kuyruk bağlantısı (`bootstrap/app.go`) aynı `jobs` tablosu ve `default` kuyruğunu kullanır; tek `queue:work` (varsayılan `database` bağlantısı) ikisini de işler (yerelde doğrulandı).

### Zamanlanmış görevler (`commands/schedule.go`)

| Görev | Sıklık | İş |
| --- | --- | --- |
| `kabul-posta-yeniden-dene` | her dk | Başarısız/takılan outbox satırlarını yeniden kuyruğa alır |
| `kabul-suresi-dolan-davetler` | her dk | Süresi geçen davetleri kapatır |
| `planli-duyurular` | her dk | Zamanı gelen duyuruları yayınlar |
| `hatirlatmalar` | 5 dk | Eğitim, teslim ve kabul onayı hatırlatmaları (`Bildirim.QueueReminders`) |
| `yoklama-devamsizlik-uyarilari` | günlük 00:00 UTC | Devamsızlık uyarı e-postaları |
| `inspire` | saatlik | Şablondan kalan örnek komut (zararsız) |

Hatırlatmalar zaten zamanlayıcıya bağlıydı; eksik olan, üretimde zamanlayıcıyı çalıştıran servisti. Jüri hatırlatmaları bilinçli olarak organizatör eylemidir (`Jam.QueueJuryReminders`, jüri başına tek ileti); zamanlayıcıya bağlanmadı. Görev kaydı artık testle korunur: `TestZamanlayiciHatirlatmaVeOutboxGorevleriniKaydeder` (`schedule:list --json`).

### Yapılanlar

- `uygulama/baslat.sh` → imajda `/app/baslat`: roller `web`, `kuyruk`, `zamanlayici`, `zamanlayici-dongu`, `reverb`, `migrate`, diğer her şey `./app <komut>`. Render'ın `PORT` değerini web için `SERVER_PORT`, Reverb için `REVERB_SERVER_PORT` yapar; `exec` ile `./app` PID 1 olur.
- `APP_KEY`: Render `generateValue` öneksiz base64 üretir; Laravel Go öneksiz değeri ham bayt sayar ve `crypt: the application encryption key is 44 bytes` hatasıyla açılmaz (yerelde görüldü). `baslat.sh` yalnız 32 bayta çözülen öneksiz değere `base64:` ekler.
- `uygulama/Dockerfile`: `CMD ["/app/baslat", "web"]` (ENTRYPOINT yok; `dockerCommand` CMD'yi ya da tüm komutu değiştirse de çalışır). Açılışta migrasyon kaldırıldı. Frontend aşamasına `ARG VITE_REVERB_*` eklendi (Render ortam değişkenlerini build argümanı olarak verir; Vite `process.env`'deki `VITE_` değişkenlerini pakete gömer — yerelde paket içinde anahtar görüldü).
- `render.yaml`: `game-jam-ortak` ortam grubu (tek `APP_KEY`, tek `REVERB_APP_SECRET`, `APP_URL`, posta, Reverb), `game-jam` (web, `preDeployCommand: /app/baslat migrate`), `game-jam-kuyruk` (worker), `game-jam-zamanlayici` (cron `* * * * *`), `game-jam-reverb` (web, free). `DATABASE_URL` her serviste `fromDatabase` (ortam grupları başka kaynağa başvuramaz). `GAME_SANDBOX_HOST` ve `domains:` yorumlu örnekle belgelendi.
- **Neden Cron Job:** çerçevenin üretim önerisi (her dakika `schedule:run`) ile bire bir; ayrı kalıcı süreç gerekmez. Alternatif `zamanlayici-dongu` (`schedule:work`) rolü YAYIN.md'de belgelendi.
- Canlı duvar: Reverb açıkken de 60 sn'lik yedek yoklama (`Duvar.tsx`, `realtimeSafetyInterval`); Reverb uykudaysa ya da kapalıysa duvar en geç bir dakikada güncellenir. Reverb hiç yoksa (`BROADCAST_CONNECTION=discard`, `VITE_REVERB_APP_KEY` boş) eski 15 sn yoklama aynen sürer.
- `GAME_SANDBOX_HOST`: aynı web servisine ikinci alan adı (oyun dosyaları web servisinin diskinde olduğundan ayrı servis olamaz). `frame-ancestors 'self' <APP_URL kökeni>` ve alan adına bağlı rota testle doğrulandı: `TestOyunAlaniAyriAlanAdindaSunulurVeAnaAlanAdindaYanitVermez`.

### Yerel doğrulama (Docker + PostgreSQL 16, ayrı `gamejam_6a` veritabanı)

Çok aşamalı `Dockerfile` bu ortamda derlenemedi: derleme konteynerlerinin ağ erişimi yok (`deb.debian.org` çözülemedi). Bu yüzden Node ve Go aşamalarının komutları ana makinede aynen çalıştırıldı (`npm ci && npm run build` `VITE_REVERB_*` ile; `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`) ve çıktılar son aşamayla aynı düzende (`debian:bookworm-slim`, `app` kullanıcısı, `/app/baslat`, aynı `CMD`) bir imaja kondu.

- `/app/baslat migrate` → `21 migrations ran.`
- Web (`/up` 200), kuyruk (`Processing jobs from database:default`), Reverb (`/up` 200) aynı anda; zamanlayıcı Render Cron gibi her dakika yeni konteynerde `/app/baslat zamanlayici`.
- Senaryo: yayında bir etkinlik, katılımcı ve 2 saat sonra başlayan eğitim (SQL ile). 05:42–05:44 çalıştırmalarında her dakikalık üç görev çalıştı, `mail_deliveries` boş; 05:45 çalıştırmasında `hatirlatmalar` çalıştı → `1 hatirlatma_egitim queued` ve uygulama içi bildirim "Yaklaşan eğitim: Godot ile 2D"; işçi `bildirim.eposta_gonder` işledi → `status = sent`, `attempts = 1`, `sent_at = 05:45:04`, işçinin diskinde `.eml`.
- Kimlik postası: web'den `/parolami-unuttum` → `jobs` tablosunda iş → işçi `laravel.mail.deliver` → ikinci `.eml`; `failed_jobs` 0.
- `APP_KEY` öneksiz verildiğinde `baslat.sh` olmadan web açılmadı (44 bayt hatası), `baslat.sh` ile açıldı.
- Reverb `DATABASE_URL` olmadan açılmıyor (`CACHE_STORE is set to database ...`) → `render.yaml`'da Reverb servisine de eklendi.
- `docker stop` (SIGTERM): web, işçi ve Reverb `çıkış=0` ile düzgün kapandı.

### Doğrulanamayanlar

- Render'da gerçek dağıtım; `render.yaml` Render şemasına karşı doğrulanamadı (şema adresine erişim yok). YAML ayrıştırıldı, grup/veritabanı başvuruları ve alan adları Render Blueprint belgesindeki adlarla (`envVarGroups`, `fromGroup`, `fromDatabase`, `generateValue`, `dockerCommand`, `preDeployCommand`, `schedule`, `healthCheckPath`, `domains`) elle karşılaştırıldı.
- Emin olunmayanlar: Render `generateValue` biçimi (32 bayt base64 varsayıldı; uymazsa `baslat.sh` dokunmaz ve uygulama açılışta hata verir, değeri `./app key:generate --show` ile elle girin), ortam değişkenlerinin Docker build argümanı olarak geçmesi, `preDeployCommand`'ın ücretsiz örnekte olmaması, worker/cron'un ücretsiz örneği olmaması, Render iç ağ CIDR'ları.
- Reverb üzerinden uçtan uca canlı yayın (tarayıcı + Echo) denenmedi; yalnız sunucunun ayağa kalkışı ve sağlık ucu.
