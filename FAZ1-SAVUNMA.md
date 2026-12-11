# Faz 1 Savunma Notu — Kimlik, Oturum, Denetim, Etkinlik, Roller ve Ayarlar

Bu not, Faz 1 kod tabanını hocaya anlatmak ve canlı kod değişikliği sorularına hazırlanmak içindir. Tüm yollar repo köküne göre verilmiştir; kısıt, index ve trigger adları migrasyon dosyalarından (`uygulama/database/migrations/faz1a_kimlik.go`, `faz1b_etkinlik.go`) doğrulanmıştır.

---

## 1. Mimari Akış (Tek Paragrafta)

Bir HTTP isteği önce `uygulama/routes/web.go` içindeki rota tanımına gelir ve `uygulama/bootstrap/app.go` içinde tanımlanan genel `m.Web` yığınından (`auth.Session[models.User]`, `inertia.Middleware{Share: share}`) geçer; ardından rota grubuna göre `auth.Authenticate`, `auth.RedirectIfAuthenticated`, `middleware.ThrottlePerMinute`, `yonetim.RequireAdmin` veya `etkinlik.RequireOrganizer` middleware'leri çalışır. İstek `uygulama/handlers/` altındaki ince handler'a (`kimlik`, `yonetim`, `etkinlik`) ulaştığında handler yalnız form doğrulaması (`r.Validate`), servis çağrısı (`services.From(r).Kimlik` / `.Etkinlik`) ve hata-yanıt eşlemesi (`web.Invalid`, `web.Abort(404)`, `web.Redirect`, `inertia.Render`) yapar. İş kuralları, yetki denetimleri, PostgreSQL kilitleri (`LockForUpdate`, `pg_advisory_xact_lock`), transaction sınırları ve denetim kaydı (`audit_logs`) `uygulama/services/` katmanındadır; böylece kurallar hem HTTP hem CLI komutlarından (`uygulama/commands/kullanici_yonetici.go`) tek yerden uygulanır ve handler'lar şişmez. Son aşamada Inertia `inertia.Render` ile React/TypeScript sayfasına props döner.

---

## 2. Veri Modeli (Faz 1 Tabloları)

| Tablo | Amaç | Önemli Kısıtlar ve Mekanizmalar |
|---|---|---|
| `users` | Hesap, parola özeti, aktiflik ve sistem yöneticisi bayrağı | `email` üzerinde `UNIQUE` (`0001_01_01_000000_create_users_table.go`), `is_active`, `is_system_admin`, `activated_at` (küçük harf e-posta CHECK'i `users_normalized_email`, `uygulama/database/migrations/faz1a_kimlik.go`) |
| `auth_tokens` | Aktivasyon (48 sa) ve parola sıfırlama (60 dk) belirteçleri | Yalnız `token_digest` (SHA-256) tutulur; `used_at`, `revoked_at`, `expires_at` alanları ve tüketilmiş kaydın `used_at = NULL` ile yeniden açılmasını engelleyen DB kısıtı/trigger'ı (trigger'lar `auth_tokens_immutable`, `auth_tokens_no_truncate`; `kimlik_test.go` kanıtlar) |
| `login_attempts` | Başarılı/başarısız giriş denemeleri (hız sınırı için) | Ham e-posta/IP yerine `principal_digest` ve `source_digest` (SHA-256) + `succeeded`, `attempted_at` |
| `sessions` | Sunucu taraflı oturum kayıtları (`gamejam` sürücüsü) | `session.CreateTable` ile oluşur (`id`, `user_id`, `payload`, `last_activity`, `ip_address`, `user_agent`) |
| `audit_logs` | Değiştirilemez denetim günlüğü (`jsonb` anlık görüntü) | `UPDATE`, `DELETE` ve `TRUNCATE` işlemlerini PostgreSQL `SQLSTATE 23514` ile engelleyen trigger (trigger'lar `audit_logs_append_only`, `audit_logs_no_truncate`; `denetim_test.go` kanıtlar) |
| `events` | Etkinlik temel bilgileri, durum, görünürlük ve 7 aşama tarihi | `slug` `UNIQUE`; `status` (`draft`/`published`/`archived`) ve tarih sırası `CHECK` (`23514`); arşivlenmiş satırda `UPDATE`/`DELETE` engeli (`23514`, CHECK `events_stage_order`, trigger `events_archived_guard`; `uygulama/database/migrations/faz1b_etkinlik.go`) |
| `event_memberships` | Etkinlik bazlı roller ve geri alma geçmişi | `(event_id, user_id, role) WHERE revoked_at IS NULL` kısmi `UNIQUE` index (`23505` — geri alınan rol yeni satırla tekrar verilebilir; index `event_memberships_active_unique`) |
| `event_settings` | Etkinlik bazlı dinamik JSONB ayarları (`saat_dilimi` vb.) | `(event_id, setting_key)` üzerinde `UNIQUE` (`ON CONFLICT (event_id, setting_key) DO UPDATE`) |
| `event_quotas` | Kategori bazlı kontenjan ve kabul sayısı | `(event_id, category)` `UNIQUE`; `accepted_count <= capacity` `CHECK` kısıtı (`event_quotas_capacity_check`, `event_quotas_nonnegative_capacity_check`; `23514`) |

---

## 3. Güvenlik Kararları

- **Token özeti ve tek kullanım:** 32 bayt rastgele token URL fragment (`#token`) ile gönderilir; `Referrer-Policy: no-referrer` ve `Cache-Control: no-store` başlıkları verilir. DB'de yalnız SHA-256 özeti (`token_digest`) saklanır ve `UPDATE ... WHERE used_at IS NULL AND revoked_at IS NULL AND expires_at > ?` ile atomik tüketilir.
  - Kod: `uygulama/services/kimlik.go` (`issueLink`, `ConsumeLink`), `uygulama/handlers/kimlik/kimlik.go` (`linkPage`, `consume`)
  - Test: `TestAktivasyonTekKullanimlikVeVeritabanindaOzetli`, `TestAktivasyonTam48SaatSonraGecersiz`, `TestSifirlamaTam60DakikaSonraGecersiz` (`uygulama/tests/feature/kimlik_test.go`)
- **Hesap varlığını sızdırmama:** Girişte pasif hesap, yanlış parola ve olmayan e-posta için hep aynı `ErrCredentials` döner ve `hash.From(tx).CheckLogin` çalışır. Parola sıfırlama isteğinde e-posta kayıtlı/aktif olmasa da aynı flash mesajı gösterilir.
  - Kod: `uygulama/services/oturum.go` (`Login`), `uygulama/services/kimlik.go` (`RequestReset`), `uygulama/handlers/kimlik/kimlik.go` (`RequestReset`)
  - Test: `TestPasifHesapYanlisParolaVeOlmayanEpostaAyniYanitiAlir`, `TestSifirlamaTekKullanimlikVeTumOturumlariKapatir` (`uygulama/tests/feature/kimlik_test.go`)
- **Giriş hız sınırı:** Aynı IP için `pg_advisory_xact_lock(78143, hashtext(?))` altında son 1 dakikadaki başarısız denemeler sayılır: **IP+e-posta çifti >= 5** veya **IP toplamı >= 20** ise `429 Too Many Requests` + `Retry-After: 60` döner ve `giris_sinirlandi` denetime yazılır. Ayrıca `/aktivasyon` (20/dk), `/parolami-unuttum` (10/dk) ve `/parola-sifirla` (20/dk) rotalarında `middleware.ThrottlePerMinute` vardır.
  - Kod: `uygulama/services/oturum.go` (`Login`), `uygulama/routes/web.go`
  - Test: `TestGirisSiniriEpostaVeIPyiSayiyor` (`uygulama/tests/feature/kimlik_test.go`)
- **Oturum iptali ve geciken istek koruması:** Parola sıfırlama ve yönetici pasifleştirmesi tüm oturumları (`revokeSessions`) ve açık token'ları (`revokeTokens`) siler; parola değişiminde diğer oturumlar kapatılıp mevcut oturum yenilenir. `SessionStore.Write` içinde `write.Existing = write.Existing || write.UserID != ""` ayarı, çıkıştan sonra geciken bir HTTP yanıtının silinen oturumu yeniden yazmasını engeller.
  - Kod: `uygulama/services/oturum.go` (`ChangePassword`, `CloseSessions`), `uygulama/services/kimlik.go` (`ConsumeLink`, `Deactivate`), `uygulama/services/oturum_deposu.go` (`Write`)
  - Test: `TestParolaDegisimiMevcutParolayiVeDigerOturumlariDenetler`, `TestPasiflestirmeOturumlariHemenKapatir`, `TestGecikenOturumKaydiIptalEdilenOturumuGeriGetirmez` (`uygulama/tests/feature/kimlik_test.go`)
- **Denetim kaydının değiştirilemezliği ve aynı transaction:** `audit_logs` üzerinde `UPDATE`/`DELETE`/`TRUNCATE` PostgreSQL'de `23514` ile engellenir. Tüm kritik işlemler (`CreateUser`, `Create`, `Transition`, `Copy` vb.) denetimle aynı `db.Transaction` içindedir; denetim veya posta kuyruğu (`AsCommitted`) başarısız olursa işlem geri alınır. `AuditState` yalnız izinli alanları serileştirir; parola/token yazılmaz.
  - Kod: `uygulama/services/denetim.go` (`AuditState`, `auditScoped`), `uygulama/services/kimlik.go`, `uygulama/services/etkinlik.go`
  - Test: `TestDenetimEklemeDisindaDegistirilemezVeSirlariIcermez`, `TestDenetimYazilamazsaKullaniciOlusturmaGeriAlinir`, `TestKuyrugaYazilamazsaDavetGeriAlinir` (`denetim_test.go`, `kimlik_test.go`), `TestEtkinlikDenetimiYazilamazsaIslemGeriAlinir` (`etkinlik_test.go`)
- **IDOR / Kabul Testi 06 (Neden 403 değil 404?):** Yetkisiz etkinliğe veya başka kullanıcının oturum referansına erişimde `403` dönmek kaynağın var olduğunu sızdırır. Bu nedenle `models.ManageEvent` `auth.DenyAsNotFound()` döndürür; `CloseSessions` da eşleşmeyen referansta `404` döner.
  - Kod: `uygulama/models/etkinlik.go` (`ManageEvent`), `uygulama/handlers/etkinlik/etkinlik.go` (`RequireOrganizer`), `uygulama/handlers/kimlik/kimlik.go` (`CloseOne`)
  - Test: `TestKabul06OrganizatorDigerEtkinligeErisemez` (`uygulama/tests/feature/etkinlik_test.go`), `TestBaskasininOturumuKapatilamaz` (`uygulama/tests/feature/kimlik_test.go`)
- **Son organizatör koruması:** Etkinlik kilidi (`lockEvent`) altında aktif başka organizatör kalmamışsa rol geri alma reddedilir; etkinlik sahipsiz kalmaz.
  - Kod: `uygulama/services/etkinlik_yonetim.go` (`Revoke`)
  - Test: `TestSonAktifOrganizatorunRoluGeriAlinamaz` (`uygulama/tests/feature/etkinlik_test.go`)
- **Arşiv koruması:** Durum yalnız `draft -> published -> archived` yönünde ilerler. Arşivlenmiş etkinlikte `writeEvent` değişimi reddeder ve veritabanı kısıtı/trigger'ı doğrudan SQL `UPDATE`/`DELETE`'i `23514` ile durdurur.
  - Kod: `uygulama/services/etkinlik.go` (`writeEvent`, `Transition`)
  - Test: `TestEtkinlikDurumGecisleriVeArsivKorunur` (`uygulama/tests/feature/etkinlik_test.go`)
- **Misafire `null` kullanıcı (yaşanan hata):** Go'da `inertia.Props{}` (boş harita) JSON'a `{}` olarak gidiyordu; JavaScript'te `{}` truthy olduğu için misafire giriş yapmış gibi "Çıkış / Oturumlar" menüsü görünüyordu. Çözüm olarak `share` içinde `var user any` tanımlanıp giriş yoksa `nil` (JSON `null`) gönderildi.
  - Kod: `uygulama/bootstrap/app.go` (`share`)
  - Test: `TestMisafireKullaniciBilgisiNullGider` (`uygulama/tests/feature/welcome_test.go`), `TestMisafirYalnizYayindaVeAcikEtkinligiGorur` (`uygulama/tests/feature/etkinlik_test.go`)
- **CSRF:** `m.Web` middleware yığını içindeki `ValidateCSRFToken` middleware'i CSRF korumasını uygular: önce tarayıcının `Sec-Fetch-Site` başlığına, yoksa oturumdaki CSRF token'ına bakar; uyuşmazsa 403 döner (framework belgesi `csrf.md`); durum değiştiren POST/PUT/DELETE rotaları bu yığın altındadır (`uygulama/routes/web.go`, `uygulama/bootstrap/app.go`).

---

## 4. Şartname Eşlemesi (`docs/gereksinimler-ozet.md`)

| Şartname Maddesi | Karşılayan Kod | Doğrulayan Test |
|---|---|---|
| **§01** Kullanıcı, çoklu etkinlik rolü, aktif/pasif, parola | `models/user.go`, `models/etkinlik.go`, `services/kimlik.go`, `services/oturum.go`, `services/etkinlik_yonetim.go` | `kimlik_test.go`, `TestJuriVeOrganizatorRolleriEtkinligeGoreDegisir`, `TestSonAktifOrganizatorunRoluGeriAlinamaz` |
| **§02** Taslak/yayın/arşiv, kopyalama, aşama tarihleri | `services/etkinlik.go` (`Create`, `Update`, `Transition`, `Copy`), `models/etkinlik.go` (`Ordered`) | `TestEtkinlikDurumGecisleriVeArsivKorunur`, `TestAsamaTarihleriFormdaVeVeritabanindaSiraliOlmali`, `TestEtkinlikKopyasiAyarlariKotalariVeYeniTarihleriAlir` |
| **§20** Dinamik yapılandırma (kodda sabit değil) | `services/etkinlik_yonetim.go` (`SaveSetting`, `SaveQuota`) | `TestEtkinlikAyarlariVeKapasiteDogrulanir` |
| **§21-24** DB bütünlüğü, transaction, yetki, hız sınırı, denetim | `services/denetim.go`, `services/oturum.go`, `services/oturum_deposu.go`, `bootstrap/app.go` | `denetim_test.go`, `TestGirisSiniriEpostaVeIPyiSayiyor`, `TestAktifRolBenzersizGeriAlinanRolYenidenVerilebilir` |
| **Kabul Testi 06** Yetkisiz etkinliğe erişim engeli | `models/etkinlik.go` (`ManageEvent`), `handlers/etkinlik/etkinlik.go` (`RequireOrganizer`) | `TestKabul06OrganizatorDigerEtkinligeErisemez` (`uygulama/tests/feature/etkinlik_test.go`) |

---

## 5. Hocanın Sorabileceği 10 Soru ve Kısa Cevapları

1. **Aynı anda iki istek son kontenjanı alırsa ne olur?**
   Faz 1'de yalnız `event_quotas` tanımı ve `accepted_count <= capacity` CHECK kısıtı var; kabul akışı Faz 2'de gelecek. Eş zamanlılık `db.Transaction` + `SELECT ... FOR UPDATE` ve veritabanı CHECK kısıtı ile çözülecek (`PLAN.md`, `FAZ0-SONUC.md`).
2. **Yetkisiz etkinlikte neden 403 değil 404 dönüyorsunuz?**
   `403` o ID'de bir etkinlik olduğunu doğrulamış olur. `models.ManageEvent` `auth.DenyAsNotFound()` döndürerek IDOR/BOLA bilgisini gizler.
3. **Parola nasıl saklanıyor?**
   `go.laravel.com/hash` (`hash.Make`) ile özetleniyor (`uygulama/services/oturum.go`, `kimlik.go`); `User.Password` alanında `json:"-"` etiketi var.
4. **Denetim kaydını sistem yöneticisi silebilir mi?**
   Hayır. `audit_logs` üzerinde `UPDATE`, `DELETE` ve `TRUNCATE` işlemleri PostgreSQL'de `SQLSTATE 23514` ile reddedilir (`TestDenetimEklemeDisindaDegistirilemezVeSirlariIcermez`).
5. **E-posta gönderimi başarısız olursa kullanıcı kaydı ne olur?**
   `createAccount` içinde `db.From(ctx).AsCommitted()` ile kuyruk işi aynı PostgreSQL transaction'ına yazılır; kuyruğa yazılamazsa kullanıcı, token ve denetim satırı geri alınır (`TestKuyrugaYazilamazsaDavetGeriAlinir`).
6. **Giriş hız sınırı nasıl yarış durumundan korunuyor?**
   `Login` içinde `SELECT pg_advisory_xact_lock(78143, hashtext(?))` ile aynı IP'nin eşzamanlı istekleri sıraya sokulur (`uygulama/services/oturum.go`).
7. **Aktivasyon bağlantısı tarayıcı geçmişine veya Referer başlığına sızar mı?**
   Hayır. Token URL fragment (`#token`) ile taşınır (sunucuya ve `Referer`'a gitmez), ayrıca sayfa `Referrer-Policy: no-referrer` ve `Cache-Control: no-store` döner (`kimlik.go`).
8. **Bir etkinliği arşivledikten sonra neden güncelleyemiyoruz?**
   Geçmiş etkinlik verisinin değişmezliğini korumak için hem servis katmanında `writeEvent` engeller hem de veritabanı `23514` hatası fırlatır (`TestEtkinlikDurumGecisleriVeArsivKorunur`).
9. **Geri alınan bir etkinlik rolü aynı kişiye tekrar verilebilir mi?**
   Evet. `event_memberships` üzerindeki unique index `WHERE revoked_at IS NULL` koşuluna sahip kısmi index'tir; eski satır geçmiş olarak kalır, yeni satır açılır (`TestAktifRolBenzersizGeriAlinanRolYenidenVerilebilir`).
10. **Etkinlik kopyalandığında neler kopyalanır, neler kopyalanmaz?**
    Temel bilgiler, `event_settings` ve `event_quotas` (`accepted_count = 0` olarak) kopyalanır; `event_memberships` ve kabul sayıları taşınmaz (`Etkinlik.Copy`, `TestEtkinlikKopyasiAyarlariKotalariVeYeniTarihleriAlir`).

---

## 6. Canlı Kod Değişikliği Provası

1. **"Giriş sınırını 5'ten 3'e indir":**
   `uygulama/services/oturum.go` → `Login` içinde `counts.Pair >= 5` yerine `3` yaz. `uygulama/tests/feature/kimlik_test.go` → `TestGirisSiniriEpostaVeIPyiSayiyor` döngüsünü `for range 3` yap. Çalıştır: `go test ./...` (dizin: `uygulama/`).
2. **"Yeni bir etkinlik ayarı anahtarı ekle":**
   `uygulama/services/etkinlik_yonetim.go` → `validateEventSetting` `switch key` bloğuna yeni `case` ve JSON doğrulaması ekle. `uygulama/tests/feature/etkinlik_test.go` → `TestEtkinlikAyarlariVeKapasiteDogrulanir` tablosuna geçerli/geçersiz örnek ekle. Çalıştır: `go test ./...`.
3. **"Yeni rol ekle":**
   `uygulama/services/etkinlik_yonetim.go` → `Grant` içindeki `slices.Contains(...)` listesine rolü ekle; `event_memberships.role` sütununda CHECK kısıtı VAR (`faz1b_etkinlik.go`): yeni bir migrasyonla kısıtı düşürüp genişletilmiş listeyle yeniden ekle, gerekirse `uygulama/models/etkinlik.go` yetki yardımcısı yaz ve test ekle. Çalıştır: `go test ./...`.
4. **"Parola en az uzunluğunu 12 yap":**
   `uygulama/handlers/kimlik/kimlik.go` → `passwordRules` içinde `rule.Min(10)` değerini `12` ve mesajını güncelle. `uygulama/tests/feature/kimlik_test.go` içinde kısa parola testlerini kontrol et. Çalıştır: `go test ./...`.
5. **"Etkinliğe yeni alan ekle (migrasyon)":**
   `uygulama/database/migrations/` altına yeni ileri migrasyon dosyası ekle ve `migrations.go` `All` listesine kaydet; `uygulama/models/etkinlik.go` (`Event`), `uygulama/handlers/etkinlik/form.go` (`eventForm`), `uygulama/services/etkinlik.go` (`eventColumns`, `insertEvent`, `Update`) güncelle. Çalıştır: `laravel migrate` ve `go test ./...`.
6. **"Denetim listesine tarih filtresi ekle":**
   `uygulama/handlers/yonetim/yonetim.go` → `Audit` içinde query parametresini oku/doğrula; `uygulama/services/denetim.go` → `AuditEntries` sorgusuna `occurred_at` filtresi ekle; `uygulama/tests/feature/denetim_test.go` → `TestDenetimSayfalamaKullaniciVeEylemFiltresi` benzeri test ekle. Çalıştır: `go test ./...`.

---

## 7. Bilinen Sınırlar

- **Eşzamanlı kilit çatışması:** `RefreshDatabase` testleri tek transaction içinde çalıştırdığından iki ayrı DB bağlantısı arasında gerçek kilit çatışması testi henüz yok (`FAZ0-SONUC.md`).
- **Sonraki faz modülleri:** Başvuru, değerlendirme, kabul, eğitim/yoklama, takım, tema, dosya yükleme ve sponsor modülleri Faz 2–5 kapsamındadır (`PLAN.md`).
- **E-posta taşıması:** Geliştirmede `log` sürücüsü (`PrivateMailLog`) iletileri `storage/app/private/kimlik-postalari/*.eml` dosyalarına yazar; üretim SMTP/Resend entegrasyonu sonradır (`uygulama/services/posta_gunlugu.go`).
