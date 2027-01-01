# BAÜN Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu

Balıkesir Üniversitesi Bilgisayar Mühendisliği, İleri İnternet Programlama dersi dönem projesi.
Kamp ve Game Jam etkinliklerini başvurudan arşive kadar yöneten, sonraki yıllarda da kullanılabilecek
yapılandırılabilir bir web uygulaması.

> **Durum:** Faz 0–6 tamamlandı.
> **Canlı adres:** https://game-jam-wlzu.onrender.com
> Ücretsiz plandadır: ilk açılış yaklaşık 1 dk sürebilir, demo verisi her açılışta sıfırlanır, e-posta gönderilmez
> ([bilinen sınırlar](docs/BILINEN-SINIRLAR.md)).

## Teknoloji
| Katman | Seçim |
|---|---|
| Backend | Laravel Go v0.3.0 (Go 1.27) |
| Frontend | Inertia + React + TypeScript + Tailwind |
| Veritabanı | PostgreSQL 18 |
| Test | `go test`, tarayıcı akışları için Python Playwright |
| Yayın | Docker, Render |

## Yerel kurulum (PowerShell 5.1)

Gerekenler: Go 1.27, Node `^22.18` / `^24.11` / `>=26`, PostgreSQL 18 ve boş bir veritabanı. Komutlar `uygulama` klasöründe çalışır.

```powershell
Copy-Item .env.example .env
go run . key:generate
npm install
go run . migrate
go run . db:seed ornek_veri
npm run dev
```

- `.env.example` kopyalandıktan sonra `DATABASE_URL`'i kendi veritabanınıza göre düzenleyin. Var olan bir `.env`'in üzerine kopyalamayın.
- `npm run dev` sunucu, kuyruk işçisi ve Vite'ı birlikte başlatır. Zamanlanmış görevler için ayrı pencerede `go run . schedule:work`.
- Demo hesapları ve gösterim akışları: [ORNEK-VERI.md](ORNEK-VERI.md).
- Demo verisi olmadan ilk yönetici: `go run . kullanici:yonetici yonetici@ornek.edu.tr`. Aktivasyon e-postası `storage\app\private\kimlik-postalari\` altına `.eml` olarak düşer.

### Ortam değişkenleri

| Ad | Ne için |
|---|---|
| `APP_NAME`, `APP_ENV`, `APP_DEBUG`, `APP_KEY`, `APP_URL` | Uygulama temel ayarları |
| `DATABASE_URL` | PostgreSQL bağlantısı |
| `TRUSTED_PROXIES` | Güvenilen ters vekiller |
| `LOG_CHANNEL`, `LOG_LEVEL` | Günlük |
| `SESSION_DRIVER`, `SESSION_LIFETIME`, `CACHE_STORE`, `QUEUE_CONNECTION` | Oturum, önbellek, kuyruk |
| `FILESYSTEM_DISK` | Dosya deposu |
| `MAIL_MAILER`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME`, `RESEND_API_KEY` | E-posta |
| `BROADCAST_CONNECTION`, `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET`, `REVERB_HOST`, `REVERB_PORT`, `REVERB_SCHEME` | Canlı duvar (isteğe bağlı; `VITE_REVERB_*` derlemeye gider) |
| `GAME_SANDBOX_HOST` | Oyunlar için ayrı alan adı (isteğe bağlı) |
| `DEMO_PAROLA`, `DEMO_SIFIRLA`, `POSTA_GUNLUGE_YAZ` | Yalnız demo/gösterim. `DEMO_SIFIRLA=true` her açılışta veriyi sıfırlar başvuru doğrulama bağlantısını ekranda gösterir ve giriş sayfasındaki 8 örnek hesabı parolasız açar; gerçek kullanımda `false` olmalı |

## Test

`uygulama` klasöründe; testler için çalışan PostgreSQL gerekir.

```powershell
go test ./...
go vet ./...
npm run types:check
npm run build
```

CI aynı adımları (ve `gofmt` denetimini) çalıştırır: [.github/workflows/ci.yml](.github/workflows/ci.yml).

## Klasörler
| Klasör | İçerik |
|---|---|
| `uygulama/` | Laravel Go uygulaması (backend, Inertia + React arayüzü, migrasyonlar, testler) |
| `docs/` | API, yedekleme, sınırlar, bağımlılıklar, güvenlik ve gereksinim belgeleri |
| `veritabani/` | ER diyagramları (gerçek şema) ve karar notları; `sql/` ve `tests/` tasarım aşamasının eski taslağıdır |
| `perf/` | Yük ölçümü (Go) ve sonuçları; isteğe bağlı k6 senaryoları |
| `tasarim/` | Ana sayfa için statik tasarım taslakları |
| `.github/` | CI tanımı |

## Belgeler
| Konu | Dosya |
|---|---|
| Uç noktalar (rotalar) | [docs/API.md](docs/API.md) |
| ER diyagramı | [veritabani/ER.md](veritabani/ER.md) |
| Bağımlılıklar | [docs/BAGIMLILIKLAR.md](docs/BAGIMLILIKLAR.md) |
| Test raporu | [docs/TEST-RAPORU.md](docs/TEST-RAPORU.md) |
| Performans ölçümü | [perf/README.md](perf/README.md) |
| Yedekleme ve geri yükleme | [docs/YEDEKLEME.md](docs/YEDEKLEME.md) |
| Bilinen sınırlar | [docs/BILINEN-SINIRLAR.md](docs/BILINEN-SINIRLAR.md) |
| Güvenlik kontrol listesi (ASVS) | [docs/guvenlik-kontrol-listesi.md](docs/guvenlik-kontrol-listesi.md) |
| Tehdit analizi | [docs/tehdit-analizi.md](docs/tehdit-analizi.md) |
| Yetki matrisi | [docs/yetki-matrisi.md](docs/yetki-matrisi.md) |
| Gereksinim özeti | [docs/gereksinimler-ozet.md](docs/gereksinimler-ozet.md) |
| Plan ve teknoloji gerekçeleri | [PLAN.md](PLAN.md) |
| Canlıya alma | [YAYIN.md](YAYIN.md) |
| Sürüm notları | [CHANGELOG.md](CHANGELOG.md) |
| Faz notları | [Faz 0](FAZ0-SONUC.md), [1](FAZ1-SAVUNMA.md), [2](FAZ2-SAVUNMA.md), [3](FAZ3-SAVUNMA.md), [4](FAZ4-SAVUNMA.md), [5](FAZ5-SAVUNMA.md), [6](FAZ6-SAVUNMA.md) |
