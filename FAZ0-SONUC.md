# Faz 0 sonucu — Laravel Go denemesi (2026-12-11)

Sürümler: Laravel CLI 0.5.2, go.laravel.com v0.3.0, Go 1.27, PostgreSQL 18 (Windows 11).
Deneme kodu `uygulama/` altında `deneme_` önekli dosya/tablolarda ve `/deneme/...` rotalarında; Faz 1'de silinecek.
Testler: `go test ./...` → 18/18 geçti (16'sı deneme testi). Testler kopya veritabanında (`gamejam_test_N`) çalışır.

| # | Deneme | Sonuç | Not |
|---|---|---|---|
| 1 | `laravel new` / `laravel dev` (Windows) | GEÇTİ | Kurulum sorunsuz; `laravel dev` 12 sn'de 8000'de açıldı (sunucu + kuyruk işçisi + Vite). Tek uyarı: `build.bin is deprecated` (şablondan). |
| 2 | PostgreSQL + migrasyon + kısmi unique index | GEÇTİ (ham SQL) | Kısmi index ve `timestamptz` için `db.Exec` ile ham SQL gerekti; `schema.Timestamp()` saat dilimsiz sütun üretiyor. İhlal `db.IsUniqueViolation` ile yakalanıyor. |
| 3 | Transaction içinde `SELECT … FOR UPDATE` | GEÇTİ | `db.Transaction` + `LockForUpdate()`; üretilen SQL'de `for update` doğrulandı. İki bağlantı arası gerçek kilit çatışması test edilmedi: `RefreshDatabase` tek transaction kullanıyor. Gerekirse Faz 2'de ayrı entegrasyon testiyle. |
| 4 | Giriş, çıkış, diğer cihazlardaki oturumu kapatma | GEÇTİ (kendi kodumuz) | `auth.Attempt`, `auth.Logout`. Hazır "diğer cihazları kapat" yok; `auth.CurrentPassword` + `auth.UpdatePassword` (parolanın yeniden hash'lenmesi) diğer oturumları geçersiz kılıyor. Oturum listesi göstermek için `session.UserSessions` var. |
| 5 | Dosya yükleme: boyut/tür, gizli alan, S3 | GEÇTİ | `rule.Mimes`, `rule.Max` (KB = 1024 bayt), `local` disk gizli (/storage'dan 404). S3 sürücüsü yerleşik (`AWS_BUCKET`, `FILESYSTEM_DISK=s3`); bağlanarak denenmedi. |
| 6 | Kuyrukta e-posta + tekrar deneme | GEÇTİ | `Tries`/`Backoff`; database kuyruğunda 3. denemede başarı ve 3 hatadan sonra `failed_jobs`'a düşme test edildi. Başarısız + tekrar edilecek denemenin sonucu `queue.Retrying` (`Released` değil). |
| 7 | Sahte saatle test | GEÇTİ | `date.Now(ctx)` + `client.TravelTo`; son tarihten 1 sn önce kabul, 1 sn sonra 403. |
| 8 | Hız sınırlama | GEÇTİ | `middleware.ThrottlePerMinute`; 6. istek 429. |
| 9 | Inertia + React + TS sayfası | GEÇTİ | `inertia.Render`, `AssertInertia`/`AssertProp`; `npm run types:check` temiz; `/deneme/sayfa` tarayıcıda veritabanından sayıyla açıldı. |

**Karar:** Çıkış ölçütü (1–7 geçer) sağlandı → Laravel Go ile devam.

Faz 1'e taşınacak notlar:
- Kısmi index, `timestamptz` ve CHECK kısıtları için ham SQL migrasyonları normal kabul edilecek.
- "Diğer cihazlardan çık" ve oturum iptali için parola yeniden hash yöntemi + `session.UserSessions` kullanılacak.
- Kontenjan gibi yarış durumları için iki bağlantılı ayrı entegrasyon testi gerekecek (RefreshDatabase dışında).
