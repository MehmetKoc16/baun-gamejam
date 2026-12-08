# BAÜN Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu

Balıkesir Üniversitesi Bilgisayar Mühendisliği, İleri İnternet Programlama dersi dönem projesi.
Kamp ve Game Jam etkinliklerini başvurudan arşive kadar yöneten, sonraki yıllarda da kullanılabilecek
yapılandırılabilir bir web uygulaması.

> **Durum: tasarım aşaması.** Henüz uygulama kodu yok. Bu depodaki her şey taslaktır.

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
| `docs/` | Gereksinim özeti, yetki matrisi ve tehdit analizi taslağı |
| `veritabani/` | PostgreSQL şeması (`sql/`), kısıt testleri (`tests/`), ER diyagramı, tasarım kararları. **Henüz bir veritabanına yüklenip test edilmedi.** |
| `tasarim/` | Ana sayfa için statik tasarım taslakları (A: oyun açılış ekranı + dünya haritası, B: masa oyunu tahtası) |

Tasarım taslaklarını görmek için ilgili klasördeki `index.html` dosyasını tarayıcıda açın.
