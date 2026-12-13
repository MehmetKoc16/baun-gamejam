# BAÜN Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu

Balıkesir Üniversitesi Bilgisayar Mühendisliği, İleri İnternet Programlama dersi dönem projesi.
Kamp ve Game Jam etkinliklerini başvurudan arşive kadar yöneten, sonraki yıllarda da kullanılabilecek
yapılandırılabilir bir web uygulaması.

> **Durum:** Faz 0–5 tamamlandı (deneme, çekirdek ve güvenlik, başvuru/seçim/kabul, eğitim kampı, Game Jam,
> sosyal alan/belgeler/bildirim/bütçe/arşiv/istatistik). Sıradaki: Faz 6 (sertleştirme ve teslim). Ayrıntı: [PLAN.md](PLAN.md).

## Teknoloji
| Katman | Seçim |
|---|---|
| Backend | Laravel Go (Go) |
| Frontend | Inertia + React + TypeScript + Tailwind |
| Veritabanı | PostgreSQL 18 |
| Test | `go test`, Playwright, k6 |

Seçimlerin gerekçesi ve fazlar: [PLAN.md](PLAN.md).

## Klasörler
| Klasör | İçerik |
|---|---|
| `uygulama/` | Laravel Go uygulaması (backend, Inertia + React arayüzü, migrasyonlar, `go test` testleri) |
| `docs/` | Gereksinim özeti, yetki matrisi ve tehdit analizi taslağı |
| `veritabani/` | Tasarım aşamasından kalma eski taslak (şema, kısıt testleri, ER diyagramı); gerçek şema `uygulama/database/migrations/` içindedir. |
| `tasarim/` | Ana sayfa için statik tasarım taslakları (A: oyun açılış ekranı + dünya haritası, B: masa oyunu tahtası) |

## Belgeler
- Faz notları: [FAZ0-SONUC.md](FAZ0-SONUC.md), [FAZ1-SAVUNMA.md](FAZ1-SAVUNMA.md), [FAZ2-SAVUNMA.md](FAZ2-SAVUNMA.md), [FAZ3-SAVUNMA.md](FAZ3-SAVUNMA.md), [FAZ4-SAVUNMA.md](FAZ4-SAVUNMA.md), [FAZ5-SAVUNMA.md](FAZ5-SAVUNMA.md)
- Canlıya alma: [YAYIN.md](YAYIN.md)

Tasarım taslaklarını görmek için ilgili klasördeki `index.html` dosyasını tarayıcıda açın.
