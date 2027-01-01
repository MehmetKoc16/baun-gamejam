# Tehdit Analizi (STRIDE)

Bu belge korunan varlıkları, güven sınırlarını, veri akışını, kodda uygulanan karşı önlemleri, şartname kabul testlerini (`docs/gereksinimler-ozet.md` §26) ve kalan riskleri tanımlar.

---

## 1. Veri Akış Diyagramı ve Güven Sınırları

```mermaid
flowchart LR
    subgraph B1["Tarayıcı (Güvenilmez İstemci)"]
        Browser["React / Inertia İstemcisi"]
        Iframe["HTML5 Oyun iframe (Opak null köken)"]
    end

    subgraph B2["Uygulama Katmanı (Render / Docker)"]
        Web["Web Sunucusu (Laravel Go)"]
        Sandbox["Bare Oyun Alanı Rotası (Çerezsiz)"]
        Worker["Kuyruk İşçisi (queue:work)"]
        Cron["Zamanlayıcı (schedule:run)"]
        Reverb["Reverb WebSocket"]
    end

    subgraph B3["Veri ve Depolama"]
        PG[("PostgreSQL 18 (Kısıtlar + Triggerlar)")]
        Disk[("Özel / Genel Dosya Diski")]
    end

    subgraph B4["Harici Servisler"]
        GitHub["GitHub API"]
        SMTP["E-posta Sağlayıcı / Log"]
    end

    Browser -->|"GS1: HTTPS + Oturum Çerezi + CSRF"| Web
    Browser -->|"GS5: WSS (Origin + Kanal Yetkisi)"| Reverb
    Iframe -->|"GS2: Çerezsiz GET + CSP sandbox"| Sandbox
    Web -->|"GS3: Parametreli SQL + Kilitler"| PG
    Web --> Disk
    Sandbox --> Disk
    Web -->|"GS4: jobs / mail_deliveries"| PG
    Worker -->|"GS4: İş tüketimi"| PG
    Cron -->|"GS4: Zamanlanmış görevler"| PG
    Worker -->|"GS5: Etkinlik ID sinyali"| Reverb
    Worker -->|"GS6: HTTPS (3s zaman aşımı)"| GitHub
    Worker -->|"GS7: SMTP / Resend / .eml"| SMTP
```

### Güven Sınırları

| Sınır | İki Uç | Temel Riskler | Temel Kontrol |
|---|---|---|---|
| **GS1** | Tarayıcı ↔ Web Sunucusu | CSRF, XSS, oturum çalma/sabitleme, IDOR, toplu atama, kaba kuvvet | `ValidateCSRFToken`, şifreli `HttpOnly` + `SameSite=Lax` çerez, `auth.Authenticate` + yetki middleware'leri, `r.Validate`, hız sınırları |
| **GS2** | Oyun Alanı `iframe` ↔ Platform | Kötü amaçlı HTML5 oyununun oturum çerezini/DOM'u okuması, zip-slip | Çerezsiz `Bare` rota (`routes/oyun_alani.go`), `allow-same-origin` içermeyen CSP `sandbox`, `frame-ancestors`, isteğe bağlı ayrı `GAME_SANDBOX_HOST`, süreli HMAC belirteç |
| **GS3** | Web / İşçi ↔ PostgreSQL 18 | Yarış koşulları (kontenjan, oy, stok), mükerrer kayıt, geriye dönük veri/denetim değişikliği | `UNIQUE` indeksler, bileşik `(event_id, ...)` FK'ler, `CHECK` kısıtları, `append_only`/durum makinesi trigger'ları, `FOR UPDATE` / `pg_advisory_xact_lock` |
| **GS4** | Web ↔ Kuyruk / İşçi / Zamanlayıcı | Kuyruk yükünde sır sızıntısı, çakışan cron çalışması, yarım kalan işlem | `AsCommitted` ile atomik kuyruklama, şifreli/kimliksiz yük, `WithoutOverlapping` / paylaşılan DB önbellek kilitleri |
| **GS5** | Tarayıcı / İşçi ↔ Reverb | Yetkisiz kullanıcının özel etkinlik duvarını dinlemesi | `routes/channels.go` (`CanSubscribeWall`), `REVERB_APP_ALLOWED_ORIGINS`, yükte yalnız `etkinlik_id` sinyali |
| **GS6** | İşçi ↔ GitHub API | Harici servis kesintisi/yavaşlamasının web isteğini kilitlemesi | Kuyruk izolasyonu (`jobs/github_profil.go`), `3s` zaman aşımı, `unavailable` durum kaydı |
| **GS7** | İşçi ↔ E-posta Sağlayıcı | SMTP hatasında kayıt kaybı, şablon enjeksiyonu, başlık enjeksiyonu | `mail_deliveries` outbox + üstel bekleme yeniden denemesi, izin listeli yer tutucu, tek satır konu CHECK |

---

## 2. Korunan Varlıklar

1. **Hesap ve kimlik bilgileri** (`users`, `sessions`, `auth_tokens`, `login_attempts`)
2. **Başvuru ve transkript** (`students`, `applications`, `application_private_details`, özel PDF dosyaları)
3. **Değerlendirme ve jüri puanları** (`application_scores`, `application_notes`, `evaluations`, `selection_decisions`)
4. **Eğitmen ücretleri ve hakedişler** (`rate_cards`, `payouts`, `payout_adjustments`, `payout_payments`)
5. **Oyun dosyaları ve HTML5 paketleri** (`games`, `game_versions`, `game_version_assets`, `oyun-alani`)
6. **Halk oyları** (`public_votes`)
7. **Sertifikalar** (`certificates`, `certificate_templates`, `certificate_events`)
8. **Medya ve sosyal içerik** (`media_posts`, `media_comments`, `media_moderation_events`, görseller)
9. **Kalıcı arşiv** (`event_archives`, `event_visual_themes`)
10. **Sponsor, bütçe ve envanter** (`sponsors`, `budget_lines`, `finance_entries`, `finance_entry_receipts`, `inventory_items`)

---

## 3. Genişletilmiş STRIDE Tehdit Tablosu

| # | STRIDE | Varlık | Tehdit / Saldırı Senaryosu | Sınır | Karşı Önlem | Kod Yeri | Kabul (§26) | Kalan Risk |
|---|---|---|---|---|---|---|---|---|
| T01 | **S** (Kimlik sahteciliği) | Hesap | Saldırgan aktivasyon veya parola sıfırlama bağlantısını tekrar kullanır ya da Referer/geçmişten okur | GS1, GS7 | 32 bayt rastgele token `#token` fragment'ta; DB'de yalnız SHA-256 özeti; atomik tek kullanım + süre (48 sa / 60 dk); `Referrer-Policy: no-referrer`, `Cache-Control: no-store` | `uygulama/services/kimlik.go` (`issueLink`, `ConsumeLink`), `uygulama/handlers/kimlik/kimlik.go` (`linkPage`), `faz1a_kimlik.go` (`auth_tokens_immutable`) | 05 | Kullanıcının e-posta kutusu ele geçirilirse bağlantı okunabilir (dış etken) |
| T02 | **S** | Hesap | Saldırgan giriş öncesi bilinen oturum kimliğini kurbana yerleştirir (session fixation) veya çıkış sonrası eski çerezi yeniden kullanır | GS1 | Girişte oturum kimliği yenilenir (`auth.Login`); çıkışta DB satırı silinir; `SessionStore.Write` geciken yanıtın oturumu geri yazmasını engeller | `uygulama/services/oturum.go` (`startSession`, `Logout`), `uygulama/services/oturum_deposu.go` (`Write`) | — | XSS veya fiziksel cihaz erişimi varsa aktif oturum kullanılabilir |
| T03 | **S** | Başvuru | BAÜN öğrencisi olmayan biri e-posta doğrulamasını atlayarak veya başka etkinliğin başvuru oturumunu taşıyarak başvurur | GS1 | İzinli alan adı kontrolü + 30 dk tek kullanımlık token + etkinliğe bağlı (`EventID`) 2 saatlik başvuru oturumu | `uygulama/services/basvuru_dogrulama.go` (`RequestAccess`, `ConsumeAccess`), `uygulama/handlers/basvuru/basvuru.go` (`requireSessionForEvent`) | 01 | Ele geçirilmiş üniversite e-postasıyla başvuru engellenemez. Demo ortamında (`DEMO_SIFIRLA=true`) bağlantı ekranda gösterilir, e-posta sahipliği kanıtlanmaz; bir hesaba ait adresin bağlantısı başkasına gösterilmez |
| T04 | **S** | Halk oyları | Aynı kişi çoklu eş zamanlı istekle veya kendi takımının oyununa oy vererek sonucu manipüle eder | GS1, GS3 | `public_votes_event_voter_key` (`UNIQUE (event_id, voter_user_id)`), `INSERT ... ON CONFLICT DO NOTHING`, `ThrottlePerMinute(10)`, kendi takımına oy engeli, aktif `participant`/`visitor` üyelik şartı | `uygulama/services/jam_halk_oyu.go` (`CastPublicVote`, `PublicVoteAccess`), `faz4c_jam_juri.go` | 24 | Organizatörün birden fazla gerçek dışı `visitor` hesabı eklemesi (idari risk) |
| T05 | **S** | Yoklama | Katılımcı süresi dolmuş QR'ı kullanır veya aynı oturumda ikinci kez yoklama verir | GS1, GS3 | 30 sn dönen QR (DB'de SHA-256); `guard_attendance_record` trigger'ı süre/durumu denetler; `attendance_records_session_person_key` mükerrer kaydı `23505` ile reddeder | `uygulama/services/yoklama.go` (`issueQRTokenTx`, `CheckInByQR`), `faz3b_yoklama.go` | 08, 09 | 30 sn içinde QR fotoğrafının uzaktaki katılımcıya iletilmesi yazılım katmanında tam engellenemez |
| T06 | **T** (Kurcalama) | Hesap / Başvuru | Saldırgan oturumlu kullanıcıyı başka siteden gizli form göndermeye zorlar (CSRF) veya forma `is_system_admin`/`status`/`role` enjekte eder (toplu atama) | GS1 | `ValidateCSRFToken` (`Sec-Fetch-Site` + oturum jetonu, uyumsuzda `403`); tipli Go form struct'ları fazladan alanları yok sayar | `.cache/laravel-src/middleware/csrf.go`, `uygulama/handlers/yonetim/yonetim.go` (`userForm`), `uygulama/handlers/basvuru/basvuru.go` (`applicationForm`) | — | Yeni eklenecek bir rota yanlışlıkla `Without(ValidateCSRFToken{})` ile işaretlenirse risk doğar |
| T07 | **T** | Oyun dosyaları | Takım son tarihten sonra oyunu teslim eder veya teslim edilmiş sürümü/dosyaları değiştirir | GS1, GS3 | `EffectiveSubmissionDeadline` + `guard_game_version` ve `guard_game_version_asset` trigger'ları (`23514`); jüri sürümü tekil kısmi indeks | `uygulama/services/jam_oyun.go` (`SubmitGameVersion`), `uygulama/services/jam_girdi.go`, `faz4b_jam_teslim.go` | 13 | Organizatör süre uzatmasını kötüye kullanırsa `jam_extensions` denetiminde görünür |
| T08 | **T** | Puanlar | Jüri başka jürinin puanını değiştirir, onaylı puanını sonradan düzenler veya ağırlık toplamı 100 olmayan kriter yayınlanır | GS1, GS3 | `SaveJuryReview` sahiplik (`owned`) denetimi (`404`); `evaluations_approved_guard` trigger'ı; `PublishJuryCriteria` tek transaction'da ağırlık toplamı 100 kontrolü | `uygulama/services/jam_juri_degerlendirme.go`, `uygulama/services/jam_juri.go`, `faz4c_jam_juri.go` | 14, 15 | `judging_criteria` ağırlık toplamı uygulama transaction'ında doğrulanır; doğrudan SQL için satırlar arası DB kısıtı yok (`FAZ4-SAVUNMA.md`) |
| T09 | **T** | Ücretler / Bütçe | Tarife güncellemesi eski onaylı hakedişi değiştirir veya gider kaydı silinir/negatife çekilir | GS3 | `guard_payout` onay anında tarife kopyasını kilitler; `payout_adjustments` ve `finance_entries` append-only; `guard_finance_correction` satır kilidiyle net < 0'ı reddeder | `uygulama/services/hakedis.go`, `uygulama/services/butce.go`, `faz3c_hakedis.go`, `faz5c_butce_arsiv.go` | 16, 17 | Hakediş düzeltmesinde kümülatif net dakikanın negatife düşmesini engelleyen ek sınır yok (`FAZ3-SAVUNMA.md`) |
| T10 | **T** | Sertifikalar / Arşiv / Medya | İptal edilen sertifika yeniden geçerli yapılır, arşivlenmiş etkinlik veya eski tema değiştirilir, moderasyon kaydı silinir | GS3 | `guard_certificate`, `events_archived_guard`, `guard_event_not_archived` (29 tablo), `event_visual_themes_archived_guard`, `guard_media_post` | `faz5a_sosyal.go`, `faz5b_belge_bildirim.go`, `faz5c_butce_arsiv.go`, `uygulama/services/sertifika.go`, `uygulama/services/arsiv.go` | 20, 22 | DB süper kullanıcısı trigger'ları devre dışı bırakabilir (altyapı erişim kontrolüne bağlı) |
| T11 | **T** | Oyun dosyaları / Medya | Saldırgan HTML5 zip'ine `../../evil.js` (zip-slip) veya `.jpg` uzantılı HTML/SVG yükler | GS1, GS2 | `CleanHTML5Path`, sembolik bağ/uzantı/boyut/dosya sayısı reddi; `gorseliIsle` magic-bytes doğrulama + yeniden kodlama (EXIF/GPS/betik düşer) + piksel bomba sınırı | `uygulama/services/jam_html5.go`, `uygulama/services/sosyal_gorsel.go`, `uygulama/services/basvuru.go` (`%PDF-`) | 19, 23 | Çok büyük sıkıştırılmamış derleme dosyaları için harici antivirüs taraması yok |
| T12 | **R** (İnkâr) | Puanlar / Ücretler / Yoklama / Kararlar | Organizatör veya jüri yaptığı seçimi, yoklama düzeltmesini, hakediş düzeltmesini veya medya moderasyonunu inkâr eder | GS3 | `audit_logs` (`UPDATE`/`DELETE`/`TRUNCATE` `23514`), `selection_decisions`, `attendance_changes`, `payout_adjustments`, `media_moderation_events`, `certificate_events` append-only tabloları; kritik işlemlerle aynı transaction | `uygulama/services/denetim.go` (`auditScoped`), `faz1a_kimlik.go`, `faz2b_degerlendirme.go`, `faz3b_yoklama.go`, `faz5a_sosyal.go` | 14, 17 | Denetim günlüklerinin harici SIEM'e akışı henüz yok |
| T13 | **I** (Bilgi sızması) | Başvuru / Transkript / Ücretler / Bütçe | Başka öğrenci, başka etkinliğin organizatörü veya sistem yöneticisi IDOR ile transkript, özel not, hakediş veya bütçe makbuzunu okur | GS1, GS3 | `ResolveTranscriptForDownload`, `RequirePayoutOrganizer`, `RequireFinance` (`EventOrganizerOnly`), `Hakedis.Mine`, `notlar_paylasimli` ayarı; yetkisizde `404` | `uygulama/services/basvuru.go`, `uygulama/services/degerlendirme_secim.go`, `uygulama/services/hakedis.go`, `uygulama/services/butce.go` | 06, 07, 18 | Yetkili etkinlik organizatörünün indirdiği dosyayı dışarı sızdırması (idari risk; indirmeler denetlenir) |
| T14 | **I** | Tema / Sonuçlar | Katılımcı veya ziyaretçi açıklanma saatinden önce Game Jam temasını veya sonuçları/ödül belgelerini okur | GS1, GS3 | `RevealedTheme` (`reveal_at <= now`), `PublicResults` (`results_publish_at <= now`), `eligibleRecipients` ödül belgelerinde `results_publish_at` kontrolü | `uygulama/services/jam_girdi.go`, `uygulama/services/jam_sonuclar.go`, `uygulama/services/sertifika.go` | 11 | Etkinlik organizatörü hazırlık için temayı önceden görür (tasarım kararı) |
| T15 | **I** | Arşiv / Kamusal sayfalar / Sertifika | Arşiv veya kamusal sayfalarda e-posta/öğrenci no sızar; sertifika numarası tahmin edilerek kimlik toplanır | GS1, GS3 | `ArchiveSnapshot` izin listesi + `event_archives_personal_data_check` DB CHECK; sertifika no 100 bit rastgele + `ThrottlePerMinute(30)` + maskeli ad + `noindex`/`no-referrer` | `uygulama/services/arsiv.go`, `faz5c_butce_arsiv.go`, `uygulama/services/sertifika.go`, `uygulama/handlers/sertifika/sertifika.go` | — | Bilinen yok; sürüm bilgisi veren `/api/version` ucu kaldırıldı |
| T16 | **I** | Oyun dosyaları / Hesap | Kötü amaçlı HTML5 oyunu `iframe` içinden ana sitenin oturum çerezini/DOM'unu okur veya yayınlanmamış başka bir oyunun imzalı belirtecini kullanır | GS2 | Çerezsiz `Bare` rota (`Set-Cookie` yok), `allow-same-origin` içermeyen CSP `sandbox`, pakete bağlı 10 dk HMAC-SHA256 belirteç (`hmac.Equal`) | `uygulama/routes/oyun_alani.go`, `uygulama/handlers/oyunalani/oyunalani.go` (`Serve`, `validPlayToken`), `Sayfa.tsx` | 23 | `GAME_SANDBOX_HOST` tanımlanmazsa aynı alan adı fallback'i kullanılır; üretimde ayrı alan adı önerilir |
| T17 | **I** | Medya (Canlı duvar) | Yetkisiz kullanıcı Reverb WebSocket kanalından onaylanmamış veya etkinliğe özel medya içeriğini dinler | GS5 | Özel kanal `routes/channels.go` (`CanSubscribeWall`) ile yetkilendirilir; yayın yükü yalnız `etkinlik_id` taşır, içerik taşımaz | `uygulama/routes/channels.go`, `uygulama/events/sosyal.go`, `render.yaml` (`REVERB_APP_ALLOWED_ORIGINS`) | — | Canlı Reverb Render üzerinde uçtan uca henüz doğrulanmadı (`FAZ6-NOTLAR.md`) |
| T18 | **D** (Hizmet engelleme) | Hesap / Başvuru / Sertifika / Medya | Kaba kuvvet giriş, toplu sıfırlama/başvuru isteği, piksel bombası görsel veya yüksek medya yüklemesi sistemi tüketir | GS1, GS4 | Giriş hız sınırı (`pg_advisory_xact_lock`, 5/dk çift, 20/dk IP), rota bazlı `ThrottlePerMinute`, `DecodeConfig` piksel sınırı + en fazla 2 eşzamanlı görsel çözme (`gorselIslemSiniri`), günlük medya sınırı | `uygulama/services/oturum.go`, `uygulama/routes/web.go`, `uygulama/services/sosyal_gorsel.go`, `uygulama/services/sosyal.go` | 19 | Dağıtılmış botnet (DDoS) koruması uygulama dışı kenar/WAF katmanına bırakılmıştır |
| T19 | **D** | Kontenjan / Envanter / E-posta / GitHub | Eş zamanlı kabul kotayı aşar, eş zamanlı zimmet stoğu eksiye düşürür, SMTP veya GitHub kesintisi akışı bozar | GS3, GS4, GS6, GS7 | `invitations_status_guard` atomik kota güncellemesi, `apply_inventory_movement` + `available_quantity >= 0`, `mail_deliveries` outbox + üstel yeniden deneme + `skipped` durumu, GitHub `3s` timeout + kuyruk | `faz2c_kabul.go`, `faz5c_butce_arsiv.go`, `uygulama/services/kabul.go`, `uygulama/services/bildirim.go`, `uygulama/jobs/github_profil.go` | 02, 04, 21 | Render ücretsiz planda worker/cron olmadığı için üretimde starter plan gerekir (`FAZ6-NOTLAR.md`) |
| T20 | **E** (Yetki yükseltme) | Hesap / Takım / Etkinlik | Sıradan katılımcı `/yonetim` uçlarına erişir; başka etkinlikteki rolünü bu etkinliğe taşır; ayrılan üye eski bağlantıyla takım alanına girer | GS1, GS3 | `auth.Authenticate`, `RequireAdmin`, `RequireOrganizer`, `RequireJamOrganizer`, `RequirePayoutOrganizer`, `RequireFinance`; her istekte güncel `event_memberships` ve `team_members.left_at IS NULL` denetimi; `(event_id, ...)` bileşik FK | `uygulama/routes/web.go`, `uygulama/models/etkinlik.go`, `uygulama/services/jam_takim.go` (`withdrawParticipantTx`, `resolveTeamAccess`) | 06, 07, 12 | Yıllık istatistik (`/yonetim/istatistik`) yetkisize `403` dönerken etkinlik uçları `404` döner (küçük tutarlılık notu, veri sızıntısı yok) |
| T21 | **E** | Takım / E-posta | Yetersiz tasarımcıda tutarsız takım üretilir veya e-posta şablonunda yer tutucu/başlık enjeksiyonu yapılır | GS1, GS7 | `buildBalancedTeams` kategori kotası kontrolü (hata halinde hiç yazmaz); `validatePlaceholders` izin listesi + tek geçişli kaçışlı işleme + konu tek satır CHECK | `uygulama/services/jam_takim.go`, `uygulama/services/eposta_sablon.go`, `faz5b_belge_bildirim.go` | 10 | Yeni e-posta türü eklenirse yer tutucu izin listesi güncellenmelidir |
| T22 | **S / E** | Hesap (yalnız demo) | Parolasız örnek hesap girişi gerçek kurulumda açık kalır, listede olmayan hesaba uzanır ya da bir ziyaretçi ortak hesabı ötekilere kapatır | GS1 | Yalnız `DEMO_SIFIRLA=true` iken var (değilse `404`); hesap anahtarı koddaki 8'li listeden seçilir, istekten e-posta alınmaz; bu hesaplarda pasifleştirme, rol alma, ayrılma, parola değiştirme ve başkasının oturumunu kapatma, etkinliklerinde arşivleme reddedilir; demoda toplam depolama 1 GB; parola değiştirme 10/dk; öteki ziyaretçilerin IP'si maskelenir; giriş `giris_ornek_hesap` olarak denetime yazılır | `uygulama/services/ornek_giris.go`, `uygulama/tests/feature/ornek_giris_test.go` | — | Demoda herkes yönetici olabilir; örnek veriyi değiştirebilir ve başkalarının girdiğini okuyabilir. Veri her açılışta sıfırlanır |

---

## 4. Öncelikli Kalan Riskler ve Öneriler

1. **`GET /api/version` sürüm sızıntısı — kapatıldı:** Uç kaldırıldı (`TestAPISurumBilgisiKamuyaAcikDegil`).
2. **Küresel `Referrer-Policy`, CSP ve HSTS — kapatıldı:** `uygulama/bootstrap/guvenlik_basliklari.go` tüm web yanıtlarına istek başına nonce'lu CSP, `Referrer-Policy` ve https adreste HSTS ekler. Kalan: satır içi stile izin var.
3. **`SESSION_SECURE_COOKIE` — kapatıldı:** `render.yaml` içinde açıkça `"true"`.
4. **Ayrı `GAME_SANDBOX_HOST` alan adı (Orta):** Üretimde HTML5 oyunları ayrı alan adından (`oyun.<alan-adi>`) sunmak aynı köken riskini tamamen ortadan kaldırır (`render.yaml` yorumlu örnek hazırdır).
