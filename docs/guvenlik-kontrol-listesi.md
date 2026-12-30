# OWASP ASVS 4.0.3 Güvenlik Kontrol Listesi

Bu belge, Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu (`uygulama/`) için OWASP ASVS 4.0.3 bölümleri bazında güvenlik kontrollerini, kodda nerede karşılandığını ve hangi otomatik testlerin kanıtladığını belgeler.

**Durum anahtarı:** `Karşılandı` | `Kısmen` | `Uygulanamaz` | `Açık`  
**Kapsam:** Laravel Go v0.3.0 + Inertia React TypeScript + PostgreSQL 18. Tüm test adları `uygulama/tests/feature/` altından birebir alınmıştır.

---

## V1 — Mimari, Tasarım ve Tehdit Modelleme

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V1.1.2 | Tehdit analizi ve yetki matrisi dokümante edilir | Karşılandı | `docs/yetki-matrisi-taslak.md`, `docs/tehdit-analizi.md` | — | STRIDE tablosu, güven sınırları ve DFD eklendi |
| V1.2.2 | Kimlik doğrulama ve yetki kontrolleri tek bir güvenilir bileşenden geçer | Karşılandı | `uygulama/bootstrap/app.go` (`Options`), `uygulama/routes/web.go` (`auth.Authenticate`, `RequireAdmin`, `RequireOrganizer`, `RequireJamOrganizer`, `RequirePayoutOrganizer`, `RequireFinance`) | `TestGuvenlikYonetimGetRotalariMisafirVeKatilimciyaKapali` | Tüm `/yonetim` rotaları sunucu middleware'leriyle korunur |
| V1.4.1 | Güvenilir servis katmanı, tüm erişim ve iş kurallarını tek yerden uygular | Karşılandı | `uygulama/services/` (`Kimlik`, `Etkinlik`, `Basvuru`, `Degerlendirme`, `Kabul`, `Kamp`, `Yoklama`, `Hakedis`, `Jam`, `Sosyal`, `Sertifika`, `Butce`, `Arsiv`) | `TestKabul06OrganizatorDigerEtkinligeErisemez` | Handler'lar incedir; iş kuralları + DB kilidi + denetim servis katmanında |
| V1.6.1 | Parola, token ve oturum sırları düz metin saklanmaz | Karşılandı | `uygulama/services/kimlik.go` (`issueLink`), `uygulama/services/oturum.go`, `uygulama/services/yoklama.go` (`issueQRTokenTx`) | `TestAktivasyonTekKullanimlikVeVeritabanindaOzetli`, `TestYoklamaHamQRTokeniVeritabanindaVeDenetimdeYok` | Parolalar bcrypt, token ve QR kodlar SHA-256 özetiyle saklanır |
| V1.12.2 | Üçüncü taraf/kullanıcı içeriği (HTML5 oyun) ana uygulamadan izole sunulur | Karşılandı | `uygulama/routes/oyun_alani.go` (`GameSandbox`), `uygulama/handlers/oyunalani/oyunalani.go` (`Serve`), `uygulama/resources/js/pages/Oyun/Sayfa.tsx` | `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim`, `TestOyunAlaniAyriAlanAdindaSunulurVeAnaAlanAdindaYanitVermez` | Çerezsiz `Bare` rota + `allow-same-origin` içermeyen CSP `sandbox` + isteğe bağlı `GAME_SANDBOX_HOST` |

---

## V2 — Kimlik Doğrulama

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V2.1.1 | Parola en az uzunluk ve üst sınır (bcrypt 72 bayt) denetlenir | Karşılandı | `uygulama/handlers/kimlik/kimlik.go` (`passwordRules`: `rule.Min(10)`, `hash.Password`) | `TestAktivasyonTekKullanimlikVeVeritabanindaOzetli` | En az 10 karakter, en fazla 72 bayt |
| V2.1.7 | Parola sızmış parola listesine (breach list) karşı denetlenir | Kısmen | `uygulama/handlers/kimlik/parola.go` (`uncommonPassword`) | `TestAktivasyonTekKullanimlikVeVeritabanindaOzetli` | Kısa yerel listeyle yaygın parolalar (ör. `Parola2026!`, `1234567890`) reddedilir; tam sızıntı listesi kullanılmıyor |
| V2.2.1 | Giriş ve kimlik uçlarında kaba kuvvet hız sınırı vardır | Karşılandı | `uygulama/services/oturum.go` (`Login`: `pg_advisory_xact_lock`, IP+e-posta ≥ 5 veya IP ≥ 20 / dk), `uygulama/routes/web.go` (`/aktivasyon` 20/dk, `/parolami-unuttum` 10/dk, `/parola-sifirla` 20/dk) | `TestGirisSiniriEpostaVeIPyiSayiyor`, `TestGuvenlikHizSiniriDigerUclarda429Doner` | 429 + `Retry-After` döner; `giris_sinirlandi` denetime yazılır |
| V2.2.2 | Giriş ve sıfırlama yanıtları hesap varlığını sızdırmaz | Karşılandı | `uygulama/services/oturum.go` (`Login`: sabit `ErrCredentials` + `CheckLogin`), `uygulama/handlers/kimlik/kimlik.go` (`RequestReset`), `uygulama/services/basvuru_dogrulama.go` (`RequestAccess`) | `TestPasifHesapYanlisParolaVeOlmayanEpostaAyniYanitiAlir`, `TestSifirlamaTekKullanimlikVeTumOturumlariKapatir`, `TestUniversiteEpostaDogrulamasiTekKullanimlikVeSureli` | Pasif hesap, yanlış parola ve olmayan e-posta aynı yanıtı alır |
| V2.4.1 | Parolalar güçlü tek yönlü özetle (bcrypt) saklanır | Karşılandı | `uygulama/services/oturum.go` (`ChangePassword`: `hash.Make`, `hash.Check`), `uygulama/models/user.go` (`Password` alanı `json:"-"`) | `TestParolaDegisimiMevcutParolayiVeDigerOturumlariDenetler` | `go.laravel.com/hash` bcrypt kullanır |
| V2.5.1 | Aktivasyon ve parola sıfırlama bağlantıları tek kullanımlık ve sürelidir | Karşılandı | `uygulama/services/kimlik.go` (`issueLink`, `ConsumeLink`), `uygulama/database/migrations/faz1a_kimlik.go` (`auth_tokens_immutable`) | `TestAktivasyonTekKullanimlikVeVeritabanindaOzetli`, `TestAktivasyonTam48SaatSonraGecersiz`, `TestSifirlamaTam60DakikaSonraGecersiz`, `TestKabul05AktivasyonTekKullanimlikSureliVeOzetli` | 32 bayt rastgele token, `#token` fragment, DB'de SHA-256 + atomik tüketim |
| V2.5.6 | Parola değişiminde mevcut parola doğrulanır | Karşılandı | `uygulama/handlers/kimlik/kimlik.go` (`ChangePassword`), `uygulama/services/oturum.go` (`ChangePassword`) | `TestParolaDegisimiMevcutParolayiVeDigerOturumlariDenetler` | Mevcut parola yanlışsa 422 döner |

---

## V3 — Oturum Yönetimi

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V3.2.1 | Giriş sırasında oturum kimliği yenilenir (session fixation engeli) | Karşılandı | `uygulama/services/oturum.go` (`startSession` → `auth.Login`), `.cache/laravel-src/auth/guard.go` (`guard.login`) | `TestGuvenlikOturumSabitlemeVeCikisSonrasiEskiCerezReddi` | Giriş öncesi misafir çerez kimliği giriş sonrası yenilenir |
| V3.3.1 | Çıkışta sunucu oturumu geçersiz kılınır ve eski çerez reddedilir | Karşılandı | `uygulama/services/oturum.go` (`Logout`), `uygulama/services/oturum_deposu.go` (`SessionStore.Write`), `uygulama/handlers/kimlik/kimlik.go` (`Logout`: `inertia.ClearHistory`) | `TestTekOturumDigerleriVeCikisBirbirindenBagimsiz`, `TestGecikenOturumKaydiIptalEdilenOturumuGeriGetirmez`, `TestGuvenlikOturumSabitlemeVeCikisSonrasiEskiCerezReddi` | Geciken HTTP yanıtı silinen oturumu geri yazamaz |
| V3.3.2 | Parola sıfırlama, parola değişimi ve hesap pasifleştirme oturumları iptal eder | Karşılandı | `uygulama/services/oturum.go` (`ChangePassword`, `revokeSessions`), `uygulama/services/kimlik.go` (`ConsumeLink`, `Deactivate`) | `TestSifirlamaTekKullanimlikVeTumOturumlariKapatir`, `TestParolaDegisimiMevcutParolayiVeDigerOturumlariDenetler`, `TestPasiflestirmeOturumlariHemenKapatir` | Pasif kullanıcı `models.ActiveUsers.Find` tarafından anında reddedilir |
| V3.3.4 | Kullanıcı etkin oturumlarını görebilir ve başka cihazları kapatabilir | Karşılandı | `uygulama/handlers/kimlik/kimlik.go` (`Sessions`, `CloseOthers`, `CloseOne`), `uygulama/services/oturum.go` (`Sessions`, `CloseSessions`) | `TestBaskasininOturumuKapatilamaz`, `TestTekOturumDigerleriVeCikisBirbirindenBagimsiz` | Ham oturum kimliği yerine 64 karakterlik SHA-256 referansı gösterilir |
| V3.4.1 | Oturum çerezi üretimde `Secure` bayrağını taşır | Karşılandı | `render.yaml` (`SESSION_SECURE_COOKIE: "true"`) | `TestGuvenlikBasliklariVeOturumCereziAyarlari` | Canlı yanıtta `Secure; HttpOnly; SameSite=Lax` görüldü (2026-12-24) |
| V3.4.2 | Oturum çerezi `HttpOnly` bayrağını taşır | Karşılandı | `uygulama/bootstrap/app.go` (`cfg.Session.HTTPOnly = true`, `cfg.Session.Encrypt = true`) | `TestGuvenlikBasliklariVeOturumCereziAyarlari` | Sunucu taraflı şifreli oturum yükü + `HttpOnly` |
| V3.4.3 | Oturum çerezi `SameSite` özniteliğini (`Lax`) taşır | Karşılandı | `.cache/laravel-src/config/config.go` (`http.SameSiteLaxMode` varsayılan) | `TestGuvenlikBasliklariVeOturumCereziAyarlari` | `SameSite=Lax` etkin |
| V3.5.2 | Durum değiştiren web istekleri CSRF korumasına tabidir | Karşılandı | `.cache/laravel-src/middleware/csrf.go` (`ValidateCSRFToken`), `uygulama/bootstrap/app.go` | `TestGuvenlikCSRFCrossSiteVeJetonsuzIstegiReddeder` | `Sec-Fetch-Site` + oturum CSRF jetonu (`_token`/`X-CSRF-TOKEN`/`X-XSRF-TOKEN`); uyumsuzda `403` + `X-Csrf-Error: token-mismatch` |

---

## V4 — Erişim Denetimi

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V4.1.1 | Tüm erişim denetimleri sunucu tarafında uygulanır | Karşılandı | `uygulama/routes/web.go`, `uygulama/handlers/yonetim/yonetim.go` (`RequireAdmin`), `uygulama/handlers/etkinlik/etkinlik.go` (`RequireOrganizer`) | `TestYonetimSayfalariVeYazmaYollariRolGerektirir`, `TestGuvenlikYonetimGetRotalariMisafirVeKatilimciyaKapali` | `/yonetim` altındaki 43 GET rotası tablo güdümlü testle doğrulandı |
| V4.1.3 | En az ayrıcalık: sistem yöneticisi etkinlik hassas verilerine kendiliğinden erişemez | Karşılandı | `uygulama/services/basvuru.go` (`ResolveTranscriptForDownload`), `uygulama/handlers/etkinlik/hakedis.go` (`RequirePayoutOrganizer`), `uygulama/services/butce.go` (`lockFinanceEvent`) | `TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik`, `TestKabul18HakedisVeTarifeEtkinlikVeKisiyleSinirli`, `TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik` | Transkript, hakediş ve bütçe yalnız etkinliğin aktif organizatörüne açık (`404`) |
| V4.2.1 | IDOR / BOLA koruması: kaynak sahipliği + etkinlik kapsamı her istekte denetlenir | Karşılandı | `uygulama/models/etkinlik.go` (`ManageEvent` → `auth.DenyAsNotFound()`), `uygulama/services/jam_juri_degerlendirme.go` (`SaveJuryReview`), `uygulama/services/sertifika.go` (`OwnPDF`) | `TestKabul06OrganizatorDigerEtkinligeErisemez`, `TestKabul07KampCaprazEtkinlikVeRolIzolasyonu`, `TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler`, `TestSertifikaBaskasininBelgesiIndirilemez` | Yetkisiz kaynakta `404` dönülerek varlık bilgisi gizlenir |
| V4.2.2 | Rol ve üyelik değişikliğinde erişim anında güncellenir | Karşılandı | `uygulama/services/jam_takim.go` (`withdrawParticipantTx`, `resolveTeamAccess`), `uygulama/services/etkinlik_yonetim.go` (`Revoke`) | `TestKabul12AyrilanUyeninYetkileriAnindaKapanirVeGecmisKorunur`, `TestSonAktifOrganizatorunRoluGeriAlinamaz` | Ayrılan üye takım alanı, girdi ve teslim uçlarında anında `404` alır |
| V4.3.2 | Çoklu etkinlik rollerinde yetki başka etkinliğe taşınamaz | Karşılandı | `uygulama/services/basvuru_dogrulama.go` (`ApplicantSession.EventID`), `uygulama/services/kamp.go` (`resolveCampAccess`), tüm tablolarda `(event_id, ...)` bileşik FK'ler | `TestJuriVeOrganizatorRolleriEtkinligeGoreDegisir`, `TestBasvuranOturumuBaskaEtkinligeErisemez`, `TestMedyaEtkinlikIzolasyonuEtiketVeAlbumKurallari` | Hem uygulama hem PostgreSQL bileşik FK'leri çapraz etkinliği engeller |

---

## V5 — Doğrulama, Temizleme ve Kodlama

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V5.1.3 | Sunucu tarafı pozitif girdi doğrulaması (biçim, uzunluk, izin listesi) | Karşılandı | `uygulama/handlers/*` (`r.Validate`), `uygulama/services/etkinlik_yonetim.go` (`validateEventSetting`), `uygulama/services/basvuru_form.go` (`validateDynamicAnswers`) | `TestEtkinlikAyarlariVeKapasiteDogrulanir`, `TestDinamikFormDogrulamasiVeSurumBagimsizligi` | İstemci doğrulamasına güvenilmez |
| V5.1.4 | Toplu atama (mass assignment) koruması: yalnız izinli struct alanları bağlanır | Karşılandı | `uygulama/handlers/yonetim/yonetim.go` (`userForm`), `uygulama/handlers/basvuru/basvuru.go` (`applicationForm`), `uygulama/handlers/kimlik/kimlik.go` (`loginForm`) | `TestGuvenlikTopluAtamaFazladanAlanlariYokSayar` | `is_system_admin`, `role`, `status`, `user_id` gibi fazladan alanlar etkisiz |
| V5.1.5 | Açık yönlendirme (open redirect) koruması | Uygulanamaz | `uygulama/handlers/kimlik/kimlik.go` (`Login`: sabit `done(r, "/oturumlar")`), `uygulama/database/migrations/faz5b_belge_bildirim.go` (`notifications_link_check`: yalnız `/` ile başlayan yol) | `TestDuyuruYalnizHedefRolVeEtkinligeGider` | Girişte `intended`/`redirect` parametresi yoktur; bildirim bağlantıları DB CHECK ile site içi yola kısıtlıdır |
| V5.2.1 | Şablon ve e-posta yer tutucu enjeksiyonu engellenir | Karşılandı | `uygulama/services/eposta_sablon.go` (`validatePlaceholders`, `renderPlaceholders`), `uygulama/database/migrations/faz5b_belge_bildirim.go` (`mail_templates` konu tek satır CHECK) | `TestEpostaSablonuYerTutucuEnjeksiyonuKacislanir` | Tek geçişli ikame + HTML kaçışı + CRLF başlık enjeksiyonu engeli |
| V5.2.4 | CSV/Excel dışa aktarımında formül enjeksiyonu etkisizleştirilir | Karşılandı | `uygulama/services/degerlendirme_secim.go` (`sanitizeCSVCell`), `uygulama/services/hakedis_rapor.go`, `uygulama/services/disa_aktarim.go` | `TestCsvDisaAktarmaKapsamVeriMinimizasyonuVeEnjeksiyonKorumasi`, `TestHakedisRaporuParaBirimleriNetSureVeGuvenliCSV`, `TestButceDisaAktarimiFormulEnjeksiyonunuEtkisizlestirirVeGecerliDosyaUretir` | `=`, `+`, `-`, `@`, `\t`, `\r` ile başlayan hücrelere `'` öneki eklenir |
| V5.3.4 | SQL enjeksiyonuna karşı parametreli sorgular kullanılır | Karşılandı | `uygulama/services/*.go` (`db.Select`, `db.Exec`, `db.Table` yer tutucu `?` bağlaması) | Tüm `uygulama/tests/feature/*_test.go` | Kullanıcı girdisi SQL metnine doğrudan birleştirilmez (doğrula: tüm sorguların statik taraması) |
| V5.3.3 | Çıktı kodlama / XSS koruması (React JSX + CSP) | Karşılandı | `uygulama/resources/js/pages/**/*.tsx` (React JSX varsayılan kaçışı), `uygulama/services/kamp_icerik.go` (`validateMaterialHTTPURL`), `uygulama/services/jam_calisma.go` | `TestGitHubDepoVeVideoBaglantisiGuvenligi`, `TestKampMateryalYuklemeDogrulamaVeIndirme` | `javascript:` URL'leri kabul edilmez; React JSX varsayılan olarak metni kaçışlar (doğrula: `dangerouslySetInnerHTML` kullanımı yok) |

---

## V7 — Hata Yönetimi ve Günlükleme

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V7.1.1 | Günlüklerde ve hata mesajlarında parola, token veya gizli veri bulunmaz | Karşılandı | `uygulama/services/denetim.go` (`AuditState`), `uygulama/services/kabul.go` (`sanitizeMailError`), `uygulama/commands/kullanici_yonetici.go` | `TestDenetimEklemeDisindaDegistirilemezVeSirlariIcermez`, `TestIlkYoneticiKomutuBaglantiyiStandartCiktiyaYazmaz`, `TestYoklamaHamQRTokeniVeritabanindaVeDenetimdeYok` | `sanitizeMailError` e-posta/URL/token'ları `[gizli]` ile maskeler |
| V7.1.2 | Güvenlik olayları (giriş, başarısız giriş, hız sınırı, rol değişimi, indirme) kaydedilir | Karşılandı | `uygulama/services/denetim.go` (`auditScoped`), `uygulama/services/oturum.go`, `uygulama/services/basvuru.go`, `uygulama/services/butce.go` | `TestEtkinlikDegisiklikleriEtkinlikKimlikliDenetimBirakir`, `TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik` | Kritik işlemler denetim satırıyla aynı PostgreSQL transaction'ındadır |
| V7.3.1 | Denetim kayıtları değiştirilemez (append-only) olarak korunur | Karşılandı | `uygulama/database/migrations/faz1a_kimlik.go` (`audit_logs_append_only`, `audit_logs_no_truncate`) | `TestDenetimEklemeDisindaDegistirilemezVeSirlariIcermez`, `TestEtkinlikDenetimiYazilamazsaIslemGeriAlinir` | `UPDATE`/`DELETE`/`TRUNCATE` PostgreSQL'de `SQLSTATE 23514` ile engellenir |
| V7.4.1 | Üretim hata yanıtları yığın izi, SQL veya dosya yolu sızdırmaz | Karşılandı | `render.yaml` (`APP_DEBUG: "false"`), `uygulama/bootstrap/app.go` (`Errors: web.Errors{DontFlash: ...}`, `ErrorPage: "Error"`) | `TestGuvenlikHataYanitlariIcBilgiSizdirmaz` | `APP_DEBUG=false` iken 404 ve 422 gövdesinde `goroutine`, `SQLSTATE`, dosya yolu yok |

---

## V8 — Veri Koruma

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V8.2.1 | Duyarlı sayfalar `Cache-Control: no-store` başlığıyla önbellekten korunur | Karşılandı | `uygulama/handlers/kimlik/kimlik.go` (`linkPage`, `Sessions`), `uygulama/handlers/yonetim/yonetim.go` (`Accounts`, `Audit`), `uygulama/handlers/etkinlik/etkinlik.go` (`eventPage`), `uygulama/handlers/sertifika/sertifika.go` (`privatePage`, `Download`) | `TestGuvenlikBasliklariVeOturumCereziAyarlari`, `TestKabul22IptalEdilenSertifikaGecersizdir` | Yönetim, oturum, aktivasyon ve belge indirme yanıtları `no-store` döner |
| V8.2.2 | Tarayıcı geçmişi oturum verisini sızdırmaz | Karşılandı | `uygulama/bootstrap/app.go` (`inertia.Middleware{EncryptHistory: true}`), `uygulama/handlers/kimlik/kimlik.go` (`inertia.ClearHistory`) | `TestTekOturumDigerleriVeCikisBirbirindenBagimsiz` | Inertia geçmiş şifrelemesi açık, çıkışta temizlenir |
| V8.3.1 | Kamusal sayfalarda ve arşivde kişisel veri yayımlanmaz | Karşılandı | `uygulama/services/arsiv.go` (`writeArchiveSnapshot`), `uygulama/database/migrations/faz5c_butce_arsiv.go` (`event_archives_personal_data_check`), `uygulama/services/sertifika.go` (`Verify`: maskeli ad) | `TestArsivKisiselVeriGizlerVeYazimlariReddeder`, `TestGuvenlikKamusalSayfalardaKisiselVeriSizmaz` | E-posta, öğrenci no, telefon, transkript kamusal sayfalarda ve arşivde yok |
| V8.3.4 | Kuyruk yükleri ve oturum verisi şifrelenir / sır taşımaz | Karşılandı | `uygulama/bootstrap/app.go` (`cfg.Session.Encrypt = true`), `uygulama/services/kimlik.go` | `TestAktivasyonPostasiVeritabaniKuyrugundanAliciyaGider` | Kuyruk satırında açık alıcı adresi veya ham aktivasyon bağlantısı bulunmaz |

---

## V9 — İletişim Güvenliği

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V9.1.1 | Üretim trafiği ve WebSocket bağlantıları HTTPS/WSS üzerinden gider | Karşılandı | `render.yaml` (`APP_URL: https://...`), HSTS başlığı | — | 28.12.2026'da canlıda bakıldı: `http://` isteği 301 ile `https://` adresine gider, HSTS bir yıl. WebSocket ücretsiz planda yok |
| V9.1.3 | `Strict-Transport-Security` (HSTS) başlığı | Karşılandı | `uygulama/bootstrap/guvenlik_basliklari.go` | `TestGuvenlikHSTSYalnizHTTPSAdresteGonderilir` | Render kenar vekili eklemiyor (canlıda denetlendi); uygulama `APP_URL` https iken gönderir |
| V9.2.1 | Güvenilen vekiller (`TRUSTED_PROXIES`) açıkça tanımlıdır | Karşılandı | `uygulama/bootstrap/app.go` (`m.Proxies = trustedProxies`), `render.yaml` (Render iç ağları ve Cloudflare aralıkları) | `TestYayinAyarlariCloudflareVeRenderArkasindakiZiyaretciyiBulur` | Ziyaretçinin uydurduğu `X-Forwarded-For` değeri yok sayılır. Cloudflare listesi değişirse güncellenmeli |
| V9.2.4 | Harici API çağrıları (GitHub) zaman aşımı ve kuyruk izolasyonuyla yapılır | Karşılandı | `uygulama/jobs/github_profil.go` (`RefreshGitHubProfile`, `Timeout: 15s`), `uygulama/services/degerlendirme.go` (`FetchGitHubProfile`, `3s` timeout) | `TestKabul21GitHubKesintisindeSistemCalisirVeBasariliYanittaKaydedilir` | Kesintide sistem çökmez, `unavailable` kaydeder |

---

## V10 — Zararlı Kod

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V10.2.1 | Uygulama kaynak kodunda gizli arka kapı / sabit kodlanmış yetkili hesap yoktur | Karşılandı | `uygulama/commands/kullanici_yonetici.go` (yalnız bir kez CLI ile ilk yönetici), `uygulama/models/user.go` | `TestIlkYoneticiKomutuBaglantiyiStandartCiktiyaYazmaz` | İkinci kez yönetici komutu çalıştırılırsa reddedilir |
| V10.3.2 | HTML5 oyun paketleri izole sandbox içinde ve zararlı yol/uzantı filtresiyle çalışır | Karşılandı | `uygulama/services/jam_html5.go` (`extractHTML5Zip`, `CleanHTML5Path`, `allowedHTML5Extensions`), `uygulama/handlers/oyunalani/oyunalani.go` (`Serve`) | `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim` | Zip-slip, sembolik bağ, izin dışı uzantı ve `allow-same-origin` engellenir |
| V10.3.3 | Üçüncü taraf bağımlılıklar kilit dosyalarıyla (`go.sum`, `package-lock.json`) sabitlenir | Karşılandı | `uygulama/go.mod`, `uygulama/go.sum`, `uygulama/package-lock.json` | — | Yeni paket eklenmedi; düzenli bağımlılık taraması önerilir (doğrula) |

---

## V11 — İş Mantığı

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V11.1.1 | İş akışı adım sırası ve durum makinesi sunucu + DB'de zorlanır | Karşılandı | `uygulama/services/etkinlik.go` (`Transition`), `uygulama/database/migrations/faz1b_etkinlik.go` (`events_archived_guard`), `faz5a_sosyal.go` (`guard_media_post`), `faz5b_belge_bildirim.go` (`guard_certificate`) | `TestEtkinlikDurumGecisleriVeArsivKorunur`, `TestMedyaModerasyonuGerekceliRetOnayKaldirmaVeGecmis`, `TestKabul22IptalEdilenSertifikaGecersizdir` | Geçersiz durum geçişleri hem servis hem DB trigger'ında reddedilir |
| V11.1.3 | Zaman pencereleri (başvuru, tema açıklama, teslim son tarihi, sonuç açıklama) sunucuda denetlenir | Karşılandı | `uygulama/services/jam_girdi.go` (`RevealedTheme`, `EffectiveSubmissionDeadline`), `uygulama/services/jam_sonuclar.go` (`PublicResults`), `uygulama/database/migrations/faz4b_jam_teslim.go` (`guard_game_version`) | `TestKabul11TemaErkenOkunamazVeSaatGelinceAcilir`, `TestKabul13SureSonrasiTeslimEngellenirVeUzatmaKabulEdilir`, `TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama` | Tema ve sonuçlar saatinden önce DB'den çekilmez |
| V11.1.4 | Eş zamanlılık ve yarış koşullarına karşı atomik kilit ve benzersiz kısıtlar | Karşılandı | `uygulama/database/migrations/faz2c_kabul.go` (`invitations_status_guard`), `faz4c_jam_juri.go` (`public_votes_event_voter_key`), `faz5c_butce_arsiv.go` (`apply_inventory_movement`, `guard_finance_correction`), `uygulama/services/sosyal.go` (`pg_advisory_xact_lock`) | `TestKabul02SonKontenjanIcinIkiEsZamanliOnayKotayiAsmaz`, `TestKabul24JamEsZamanliIkiHalkOyundanBiriKaydedilir`, `TestEnvanterEsZamanliIkiZimmettenYalnizBiriSonStoguAlir` | İki ayrı PostgreSQL bağlantı havuzuyla gerçek eş zamanlılık testleri mevcut |
| V11.1.5 | Mali ve onaylı kayıtlar geriye dönük değiştirilemez (snapshot + append-only) | Karşılandı | `uygulama/database/migrations/faz3c_hakedis.go` (`guard_payout`, `payout_adjustments`), `faz4c_jam_juri.go` (`evaluations_approved_guard`), `faz5c_butce_arsiv.go` (`finance_entries_append_only`) | `TestKabul16TarifeDegisseDeOnayliHakedisKorunur`, `TestKabul17HakedisDuzeltmesiGerekceliVeEklemeli`, `TestButceDuzeltmesiEklemeliVeNegatifNetReddedilir` | Düzeltmeler ayrı gerekçeli satır olarak eklenir |
| V11.1.6 | Mükerrer kayıtlar veritabanı düzeyinde engellenir | Karşılandı | `applications_event_student_key`, `attendance_records_session_person_key`, `public_votes_event_voter_key`, `certificates_recipient_unique` | `TestKabul01MukerrerBasvuruEngellenirVeFarkliEtkinligeBasvurulabilir`, `TestKabul09MukerrerYoklamaReddedilir` | Tüm kritik tekillikler PostgreSQL `UNIQUE` indeksleriyle korunur |

---

## V12 — Dosya ve Kaynaklar

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V12.1.1 | Yüklenen dosya boyut sınırları sunucu tarafında zorlanır | Karşılandı | `uygulama/models/basvuru.go` (`MaxTranscriptBytes = 10 MB`), `uygulama/models/kamp.go` (`MaxTrainingMaterialBytes = 15 MB`), `uygulama/models/sosyal.go` (`MaxMediaImageBytes = 8 MB`), `uygulama/models/jam.go` (`MaxHTML5UnpackedBytes = 60 MB`, `MaxHTML5FileCount = 500`) | `TestKabul19GecersizVeBuyukTranskriptReddedilirPrivateDiskKorunur`, `TestKabul19ZararliVeIzinsizMedyaDosyasiReddedilir`, `TestGorselCozmeBellegiBicimeGoreSinirlanir`, `TestAgirDosyaSirasiTekTekIslerVeBeklemeyiSinirlar` | Rota bazlı `web.Limits{Uploads: ...}` sınırları da tanımlı. Görsel çözme belleği 128 MB ile sınırlı, ağır dosyalar tek sırada işlenir |
| V12.2.1 | Dosya türü uzantıya değil gerçek bayt imzasına (magic bytes) göre doğrulanır | Karşılandı | `uygulama/services/basvuru.go` (`storeTranscriptUpload`: `%PDF-`), `uygulama/services/kamp_icerik.go` (`storeMaterialUpload`), `uygulama/services/sosyal_gorsel.go` (`gorseliIsle`: JPEG/PNG imza + yeniden kodlama + EXIF temizliği + piksel bomba koruması) | `TestKabul19GecersizVeBuyukTranskriptReddedilirPrivateDiskKorunur`, `TestKabul19ZararliVeIzinsizMedyaDosyasiReddedilir`, `TestMedyaGorselOptimizasyonuExifTemizlerVeYonuUygular` | Görseller pikselden yeniden kodlanır; EXIF/GPS ve gömülü betikler düşer |
| V12.3.1 | Yol geçişi (path traversal / zip-slip) engellenir | Karşılandı | `uygulama/services/jam_html5.go` (`CleanHTML5Path`), `uygulama/handlers/oyunalani/oyunalani.go` (`isValidBundleKey`) | `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim` | `..`, mutlak yol, `\`, `:` ve sembolik bağlar reddedilir |
| V12.4.1 | Özel dosyalar (transkript, makbuz, personel materyali) web kökünün dışında saklanır ve yetkiyle indirilir | Karşılandı | `uygulama/database/migrations/faz2a_basvuru.go` (`files.visibility = 'private'`), `uygulama/services/basvuru.go` (`ResolveTranscriptForDownload`), `uygulama/services/butce.go`, `uygulama/services/kamp_icerik.go` | `TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik`, `TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik` | İndirmeler `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` taşır |
| V12.5.1 | Yayınlanmamış HTML5 oyun erişimi pakete bağlı, süreli HMAC belirteçle korunur | Karşılandı | `uygulama/handlers/oyunalani/oyunalani.go` (`BuildPlayURL`, `playToken`, `validPlayToken`, `playTokenLifetime = 10 dk`) | `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim`, `TestImzaliOynatmaBelirteciYalnizKendiPaketindeGecerlidir` | Sabit süreli `hmac.Equal` karşılaştırması; başka pakette `403` |

---

## V13 — API ve Web Servisleri

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V13.1.1 | JSON/Inertia uçları web ile aynı doğrulama ve yetkilendirme katmanını kullanır | Karşılandı | `uygulama/routes/web.go`, `uygulama/handlers/*` (`r.ExpectsJSON()` aynı servisleri çağırır) | `TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler`, `TestGuvenlikYonetimGetRotalariMisafirVeKatilimciyaKapali` | Ayrı korumasız CRUD API'si yoktur |
| V13.1.4 | WebSocket (Reverb) özel kanalları sunucu tarafında yetkilendirilir | Karşılandı | `uygulama/routes/channels.go` (`mediaWall` → `Sosyal.CanSubscribeWall`), `render.yaml` (`REVERB_APP_ALLOWED_ORIGINS`) | `TestMedyaCanliDuvarIcerikTasimayanSinyalVeETag` | Yayın yükü yalnız `etkinlik_id` taşır; veri normal yetkili HTTP isteğiyle çekilir |
| V13.2.1 | Durum değiştiren işlemler yalnız POST/PUT/DELETE ile kabul edilir, GET salt okunurdur | Karşılandı | `uygulama/routes/web.go` | `TestGuvenlikCSRFCrossSiteVeJetonsuzIstegiReddeder` | Tüm yazma uçları POST/PUT/DELETE; CSRF kapsamındadır |

---

## V14 — Yapılandırma

| ASVS | Gereksinim | Durum | Kodda Nerede | Kanıtlayan Test | Not |
|---|---|---|---|---|---|
| V14.1.3 | Sunucu ve uygulama yapılandırması ortam değişkenleriyle ayrılır, kodda sır yoktur | Karşılandı | `render.yaml` (`game-jam-ortak`, `generateValue: true`), `uygulama/baslat.sh` | — | `APP_KEY` ve `REVERB_APP_SECRET` üretimde ortamdan verilir |
| V14.2.1 | Üretim konteyneri root olmayan kullanıcıyla ve minimal imajla çalışır | Karşılandı | `uygulama/Dockerfile` (`debian:bookworm-slim`, `app` kullanıcısı — `FAZ6-NOTLAR.md`) | — | (doğrula: `uygulama/Dockerfile` `USER app` satırı) |
| V14.3.2 | Üretimde hata ayıklama modu kapalıdır (`APP_DEBUG=false`) | Karşılandı | `render.yaml` (`APP_DEBUG: "false"`, `APP_ENV: production`) | `TestGuvenlikHataYanitlariIcBilgiSizdirmaz` | Üretimde ayrıntılı hata sayfası kapalı |
| V14.3.3 | Sunucu/çerçeve sürüm bilgisi kamuya açık uçtan sızdırılmaz | Karşılandı | `uygulama/routes/api.go` (uç kaldırıldı) | `TestAPISurumBilgisiKamuyaAcikDegil` | `GET /api/version` 404 döner |
| V14.4.1 | `X-Content-Type-Options: nosniff` tüm yanıtlarda gönderilir | Karşılandı | `.cache/laravel-docs/middleware.md` (küresel `SecurityHeaders` middleware) | `TestGuvenlikBasliklariVeOturumCereziAyarlari` | Tüm yanıtlarda etkin |
| V14.4.3 | Clickjacking koruması (`X-Frame-Options` / CSP `frame-ancestors`) | Karşılandı | Küresel `SecurityHeaders` (`X-Frame-Options: SAMEORIGIN`), `uygulama/handlers/oyunalani/oyunalani.go` (`frame-ancestors`) | `TestGuvenlikBasliklariVeOturumCereziAyarlari`, `TestOyunAlaniAyriAlanAdindaSunulurVeAnaAlanAdindaYanitVermez` | HTML sayfalarında `SAMEORIGIN`, oyun alanında `frame-ancestors` |
| V14.4.6 | Küresel `Referrer-Policy` ve genel HTML `Content-Security-Policy` | Karşılandı | `uygulama/bootstrap/guvenlik_basliklari.go` | `TestGuvenlikVarsayilanReferrerPolicyTumSayfalarda`, `TestGuvenlikCSPNonceHerIstekteDegisirVeSayfaBetiklerindeVar` | Betiklerde istek başına nonce + `strict-dynamic`; satır içi stile izin var (`style-src 'unsafe-inline'`) |
| V14.5.1 | `Host` başlığı doğrulaması (`TrustHosts`) üretimde etkindir | Karşılandı | `.cache/laravel-docs/middleware.md` (küresel `TrustHosts`: üretimde yalnız `APP_URL` ana makinesi ve alt alan adları) | `TestGuvenlikBasliklariVeOturumCereziAyarlari` | Sahte `Host` başlığıyla şifre sıfırlama bağlantısı zehirlemesi engellenir |
