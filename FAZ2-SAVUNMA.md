# Faz 2 Savunma Notu — Öğrenci Başvurusu, Değerlendirme/Seçim ve Kabul

Bu not, Faz 2 kod tabanını hocaya anlatmak ve canlı kod değişikliği sorularına hazırlanmak içindir. Tüm yollar repo köküne göre verilmiştir; tablo, kısıt, index ve trigger adları migrasyon dosyalarından (`uygulama/database/migrations/faz2a_basvuru.go`, `faz2b_degerlendirme.go`, `faz2c_kabul.go`) doğrulanmıştır.

---

## 1. Akış Özeti

1. **Doğrulama isteği:** Öğrenci `/etkinlikler/{slug}/basvuru` adresinde üniversite e-postasını girer → `uygulama/handlers/basvuru/basvuru.go` (`RequestAccess`) → `uygulama/services/basvuru_dogrulama.go` (`Basvuru.RequestAccess`) izinli alan adını (`izinli_eposta_alanlari`) kontrol eder, 32 bayt rastgele token üretir, `applicant_access_tokens` tablosuna SHA-256 özetini yazar ve `AsCommitted` ile `ApplicantAccessMail` kuyruğa atar.
2. **Bağlantı doğrulama ve başvuran oturumu:** Öğrenci `#token` bağlantısını açar (`VerifyPage`) ve POST eder (`Verify`) → `Basvuru.ConsumeAccess` (`uygulama/services/basvuru_dogrulama.go`) `used_at IS NULL AND expires_at > now` ile token'ı atomik tüketir, `students` kaydını açar/günceller ve sunucu oturumuna 2 saatlik `ApplicantSession` yazar.
3. **Başvuru formu ve transkript:** Öğrenci `/etkinlikler/{slug}/basvurum` üzerinde formu doldurur (`Show`, `Store`, `Update`, `Withdraw` in `uygulama/handlers/basvuru/basvuru.go`) → `Basvuru.Create` / `Update` (`uygulama/services/basvuru.go`) sabit alanları, aktif form sürümündeki dinamik alanları (`validateDynamicAnswers` in `uygulama/services/basvuru_form.go`) ve PDF transkripti (`storeTranscriptUpload`) doğrular; `files`, `applications`, `application_private_details`, `application_answers` tablolarına yazar ve `ApplicantConfirmationMail` kuyruğa atar.
4. **Kriter ve puanlama:** Organizatör `/yonetim/etkinlikler/{event}/kriterler` üzerinden ağırlık toplamı 100 olan kriter sürümü yayınlar (`CriteriaPublish` → `Degerlendirme.PublishCriteria` in `uygulama/services/degerlendirme.go`). Başvuru detayında (`ApplicationShow`, `StoreScores`, `UpdateScore`, `StoreNote` in `uygulama/handlers/etkinlik/degerlendirme.go`) organizatör kendi puanını (`SaveScores`) ve notunu (`AddNote`) yazar; GitHub profili `RefreshGitHub` → `jobs.RefreshGitHubProfile` (`uygulama/jobs/github_profil.go`) ile kuyrukta çekilir.
5. **Sıralama, öneri ve seçim kararı:** `Applications` / `SelectionIndex` → `loadRankedApplications` / `buildProposal` (`uygulama/services/degerlendirme_secim.go`) puan ortalaması, önceki ret ve öncelikli sınıf kurallarıyla adayları sıralar. Organizatör `SelectionApprove` (`ApplyProposal`) ile toplu öneriyi veya `StoreDecision` (`DecideManual`) ile gerekçeli tekil kararı `selection_decisions` tablosuna ekler.
6. **Davet, hesap ve e-posta:** Organizatör `/kabul/davet-gonder` (`SendInvitations` → `Kabul.SendInvitations` in `uygulama/services/kabul.go`) çalıştırır; `ensureApplicantUserTx` pasif `users` hesabı açar (veya bağlar), `invitations` (`pending`) ve `mail_deliveries` (`queued`) satırlarını yazıp `SendInvitationMail` işini kuyruğa atar. `ProcessMailDelivery` gönderim anında tek kullanımlık aktivasyon token'ı üretip e-postayı yollar.
7. **Aktivasyon ve katılım onayı:** Kabul edilen aday `/aktivasyon#token` ile parolasını belirleyip hesabını aktifleştirir (`uygulama/handlers/kimlik/kimlik.go`), giriş yapar ve `/etkinlikler/{slug}/davet` sayfasında katılımı onaylar (`InvitationConfirm` → `Kabul.ConfirmInvitation`) veya reddeder (`InvitationDecline` → `Kabul.DeclineInvitation`). Onayda DB trigger'ı kotayı düşer, `event_memberships` içine `participant` rolü eklenir.

---

## 2. Veri Modeli (Faz 2 Tabloları)

| Tablo | Amaç | Önemli Kısıtlar, İndeksler ve Trigger'lar |
|---|---|---|
| `faculties` | Fakülte/yüksekokul listesi | `name` üzerinde `UNIQUE`, `faculties_name_nonempty` CHECK, `is_active` (`faz2a_basvuru.go`) |
| `departments` | Fakülteye bağlı bölümler | `(faculty_id, name)` ve `(faculty_id, id)` `UNIQUE`; `departments_name_nonempty` CHECK |
| `students` | Yıllar arası öğrenci kimliği | `user_id`, `student_number`, `university_email` `UNIQUE`; küçük harf e-posta CHECK (`students_email_format`) |
| `files` | Yüklenen dosya üstverisi ve SHA-256 | `storage_key` `UNIQUE`; `visibility IN ('private','public')`; `files_identity_guard` trigger'ı (`23514`) |
| `application_form_versions` | Etkinlik bazlı form sürümleri | `(event_id, version_no)` `UNIQUE`; `application_form_versions_append_only` ve `no_truncate` trigger'ları |
| `application_form_fields` | Sürüm içindeki dinamik form alanları | `(form_version_id, field_key)` `UNIQUE`; `field_type` CHECK; `append_only` ve `no_truncate` trigger'ları |
| `applications` | Etkinlik–öğrenci başvuru kaydı | `applications_event_student_key` `UNIQUE (event_id, student_id)`; `status IN ('draft','submitted','withdrawn')`; bileşik FK'ler |
| `application_private_details` | Kişisel veriler ve transkript bağı | `application_id` `UNIQUE`; `class_year BETWEEN 1 AND 6`, `grade_average BETWEEN 0 AND 4`; transkript `private`/`application/pdf`/`<=10485760` FK+CHECK |
| `application_answers` | Dinamik form yanıtları (`jsonb`) | `UNIQUE (application_id, field_id)`; `(application_id, form_version_id)` ve `(form_version_id, field_id)` bileşik FK |
| `applicant_access_tokens` | Tek kullanımlık başvuru erişim token'ı | `token_digest` (32 bayt SHA-256) `UNIQUE`; `applicant_access_tokens_immutable` (yalnız `used_at` NULL→NOT NULL) ve `no_truncate` |
| `evaluation_criteria` | Sürümlü değerlendirme kriterleri | `(event_id, rubric_version, criterion_key)` `UNIQUE`; `max_score > 0`, `0 < weight <= 100`; `append_only` ve `no_truncate` |
| `application_scores` | Organizatör bazlı kriter puanları | `UNIQUE (application_id, organizer_user_id, criterion_id)`; `0 <= score <= max_score` CHECK + bileşik FK |
| `application_notes` | Organizatör başvuru notları | `application_notes_body_nonempty` CHECK; `(event_id, application_id)` FK |
| `selection_decisions` | Eklemeli seçim karar geçmişi | `outcome IN ('selected','waitlisted','rejected')`; `waitlist_consistency` CHECK; `append_only` ve `no_truncate` |
| `github_profiles` | GitHub API önbellek kaydı | `application_id` PK; `status IN ('ok','unavailable','not_found')`; negatif olmayan sayaç CHECK'leri |
| `invitations` | Kabul davetleri ve yanıt durumu | `invitations_active_idx` kısmi `UNIQUE (application_id) WHERE status IN ('pending','confirmed')`; `invitations_status_guard` trigger'ı |
| `mail_deliveries` | Davet/hatırlatma e-posta outbox'ı | `UNIQUE (invitation_id, kind)`; `status IN ('queued','sent','failed')`; `last_error <= 200` CHECK; `mail_deliveries_retry_idx` |

---

## 3. Güvenlik ve Bütünlük Kararları

- **Hesap yerine geçici başvuru oturumu:** Öğrenci başvuru için kalıcı hesap açmaz; `ConsumeAccess` 30 dk geçerli tek kullanımlık token'ı tüketip oturumda etkinliğe bağlı (`sess.EventID`) 2 saatlik `ApplicantSession` tutar (`uygulama/services/basvuru_dogrulama.go`, `requireSessionForEvent` in `uygulama/handlers/basvuru/basvuru.go`). *Neden:* OBS entegrasyonu olmadan yalnız üniversite e-posta sahipliği doğrulanır ve oturum başka etkinliğe taşınamaz. *Test:* `TestBasvuranOturumuBaskaEtkinligeErisemez`.
- **İzinli/izinsiz e-postaya aynı yanıt:** `Basvuru.RequestAccess` (`uygulama/services/basvuru_dogrulama.go`) alan adı izin listesinde değilse hata dönmeden `nil` döner; `RequestAccess` handler'ı her iki durumda da aynı `accessRequestedNotice` flash mesajını gösterir. *Neden:* Alan adı/hesap varlığı sızdırmamak için. *Test:* `TestUniversiteEpostaDogrulamasiTekKullanimlikVeSureli`.
- **Mükerrer başvuru engeli (Kabul 01):** `Basvuru.Create` (`uygulama/services/basvuru.go`) önceden kontrol eder ve `Store` handler'ı `ErrApplicationExists` durumunda yeni kayıt açmadan güncellemeye yönlendirir; ayrıca `applications` tablosunda `applications_event_student_key` (`UNIQUE (event_id, student_id)`) doğrudan DB düzeyinde ikinci kaydı `23505` ile engeller. *Test:* `TestKabul01MukerrerBasvuruEngellenirVeFarkliEtkinligeBasvurulabilir`.
- **Transkript güvenliği ve erişim denetimi (Kabul 06 & 19):** `storeTranscriptUpload` (`uygulama/services/basvuru.go`) `MaxTranscriptBytes` (`10 * 1024 * 1024` = 10 MB), `application/pdf` MIME ve ilk 5 baytta gerçek `%PDF-` imzasını kontrol eder; dosyayı `private` diske yazar ve `files_identity_guard` kimlik alanlarının değişmesini önler. `ResolveTranscriptForDownload` yalnız başvuru sahibine veya etkinliğin aktif organizatörüne izin verir; sistem yöneticisi dahil diğer herkes `404` alır. İndirmede `transkript_indirildi` denetime yazılır, `X-Content-Type-Options: nosniff` ve `Cache-Control: no-store` başlıkları eklenir. *Test:* `TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik`, `TestKabul19GecersizVeBuyukTranskriptReddedilirPrivateDiskKorunur`.
- **Eklemeli form sürümü:** `PublishFormVersion` (`uygulama/services/basvuru_form.go`) yeni `version_no` açar; eski sürümler trigger ile değiştirilemez ve mevcut başvurular kendi `form_version_id`'sine bağlı kalır. *Test:* `TestDinamikFormDogrulamasiVeSurumBagimsizligi`.
- **Kriter ağırlık toplamı 100 ve sürüm:** `validateCriteriaInput` yüzdelik tam sayıyla `weightSum == 10000` kontrolü yapar; `PublishCriteria` (`uygulama/services/degerlendirme.go`) etkinliği `FOR UPDATE` ile kilitleyip SQL `sum(weight) = 100::numeric` doğrulamasından sonra `aktif_kriter_surumu` ayarını günceller. Eski sürümler trigger ile kilitlidir. *Test:* `TestKriterSurumuAgirlikToplamiYuzOlmazsaReddedilirVeEskiSurumDegistirilemez`.
- **Bağımsız puanlar ve özel notlar:** `SaveScores` ve `UpdateOwnScore` (`uygulama/services/degerlendirme.go`) yalnız oturumdaki organizatörün satırına yazar; `StoreScores` handler'ı istemciden farklı `organizer_user_id` gelirse `404` döner. `ApplicationDetail` (`uygulama/services/degerlendirme_secim.go`) `notlar_paylasimli` ayarı `false` iken yalnız yazarın kendi notlarını döndürür. *Test:* `TestPuanlamaYetkisiVeBaskaOrganizatorPuaniniKoruma`, `TestOzelNotBaskaOrganizatoreGorunmezAyarAcilincaGorunur`.
- **Önceki ret tespiti (Kabul 03) ve öncelik sırası:** `loadPreviouslyRejectedStudents` (`uygulama/services/degerlendirme_secim.go`) `prev_ev.results_publish_at < event.ApplicationOpensAt` koşuluyla önceki tamamlanmış etkinlikteki son kararı `rejected` olan `student_id`'leri bulur. `loadRankedApplications` varsayılan `["onceki_ret", "oncelikli_sinif", "puan"]` sırasıyla (ve `oncelikli_siniflar` varsayılan `[2, 3]`) kararlı sıralama yapar. *Test:* `TestKabul03OncekiYilReddedilenOgrenciOncelikliSiralanir`, `TestIkinciVeUcuncuSinifOnceligiSiralamayiEtkiler`.
- **GitHub kesintisi (Kabul 21):** Harici API çağrısı HTTP isteği sırasında değil `jobs.RefreshGitHubProfile` (`uygulama/jobs/github_profil.go`) kuyruk işinde çalışır (`Tries: 3`, `Timeout: 15s`). `FetchGitHubProfile` (`uygulama/services/degerlendirme.go`) `3s` timeout kullanır; `404` → `not_found`, 5xx/bağlantı hatasında `unavailable` kaydeder, sayfalar `200` dönmeye devam eder. *Test:* `TestKabul21GitHubKesintisindeSistemCalisirVeBasariliYanittaKaydedilir`.
- **Eklemeli seçim kararları:** `ApplyProposal` ve `DecideManual` (`uygulama/services/degerlendirme_secim.go`) her kararı yeni satır olarak ekler; güncel karar `decided_at DESC, id DESC` ile okunur, geçmiş `selection_decisions_append_only` trigger'ıyla korunur. *Test:* `TestManuelKararGerekcesizReddedilirVeGecmisEklemelidir`.
- **Kontenjan yarışı ve iki oturumlu test (Kabul 02):** `invitations_status_guard` (`apply_invitation_status()` in `faz2c_kabul.go`) davet `confirmed` olduğunda `UPDATE event_quotas SET accepted_count = accepted_count + 1 WHERE event_id = NEW.event_id AND category = NEW.category AND accepted_count < capacity` çalıştırır; satır güncellenmezse `23514` fırlatır (`ConfirmInvitation` bunu `ErrQuotaFull` / HTTP `409`'a çevirir). `RefreshDatabase` testleri tek transaction içinde çalıştığı için başka bağlantı uncommitted veriyi göremez ve gerçek kilit yarışı kurulamaz; bu yüzden `TestKabul02SonKontenjanIcinIkiEsZamanliOnayKotayiAsmaz` (`uygulama/tests/feature/kabul_eszamanli_test.go`) `pool1` ve `pool2` ile iki ayrı DB bağlantısı açar, kurulum verisini `COMMIT` eder, iki goroutine'i kanallar ve `100 ms` bekleme ile kilit kuyruğuna sokar; temizlikte trigger'ları geçici kapatıp kurulum satırlarını siler.
- **E-posta hatasında kayıt korunması ve yeniden deneme (Kabul 04):** `createInvitationForApplicationTx` (`uygulama/services/kabul.go`) davet ve `mail_deliveries` kaydını aynı transaction'da yazar; SMTP gönderimi commit sonrası `ProcessMailDelivery` içinde `FOR UPDATE OF m SKIP LOCKED` ile yapılır. Hata durumunda `attempts` artar (`maxMailAttempts = 5`), `mailRetryBackoff` (`1, 2, 4, 8... dk`, en fazla 60 dk) ile `next_attempt_at` ayarlanır ve `sanitizeMailError` hata metnindeki e-posta/URL/token'ları `[gizli]` ile maskeleyip 200 karaktere kısaltır. Zamanlanmış görev (`commands/schedule.go`) dakikada bir `RetryDueMailDeliveries` çalıştırır; organizatör `ResendMail` ile elle de tetikleyebilir. *Test:* `TestKabul04EpostaHatasindaKayitKorunurVeYenidenGonderilir`.
- **Tek kullanımlık aktivasyon ve ham token gizliliği (Kabul 05):** Ham token DB'de tutulmaz, yalnız SHA-256 özeti `auth_tokens.token_digest` alanına yazılır. `ProcessMailDelivery` gönderim anında eski açık aktivasyon token'larını iptal edip (`revokeActivationTokens`) yeni 72 saatlik (`activationTokenTTL`) token üretir. *Test:* `TestKabul05AktivasyonTekKullanimlikSureliVeOzetli`.
- **CSV veri minimizasyonu ve formül enjeksiyonu:** `ExportCSV` (`uygulama/services/degerlendirme_secim.go`) öğrenci no ve telefon sütunlarını dışarı vermez; UTF-8 BOM + `;` ayırıcı kullanır ve `sanitizeCSVCell` ile `=`, `+`, `-`, `@`, `\t`, `\r` ile başlayan hücrelerin başına `'` ekler. *Test:* `TestCsvDisaAktarmaKapsamVeriMinimizasyonuVeEnjeksiyonKorumasi`.

---

## 4. Şartname Eşlemesi (`docs/gereksinimler-ozet.md`)

| Madde / Kabul | Karşılayan Kod | Doğrulayan Test (`uygulama/tests/feature/`) |
|---|---|---|
| **§03** Başvuru, transkript, dinamik form, süre | `services/basvuru*.go`, `services/fakulte.go`, `handlers/basvuru/basvuru.go` | `TestUniversiteEpostaDogrulamasiTekKullanimlikVeSureli`, `TestBasvuruPenceresiDisindaReddedilirIcindeGuncellenirVeGeriCekilir`, `TestDinamikFormDogrulamasiVeSurumBagimsizligi`, `TestOrganizatorBasvuruGorunumuVeFakulteYonetimi` |
| **§04** Puanlama, öncelik, seçim, CSV | `services/degerlendirme*.go`, `handlers/etkinlik/degerlendirme.go` | `TestKriterSurumuAgirlikToplamiYuzOlmazsaReddedilirVeEskiSurumDegistirilemez`, `TestToplamPuanIkiOrganizatorluOrnekteDogruHesaplanir`, `TestIkinciVeUcuncuSinifOnceligiSiralamayiEtkiler`, `TestOtomatikOneriKontenjanVeYedekSirasiManuelKontenjanEngeli`, `TestCsvDisaAktarmaKapsamVeriMinimizasyonuVeEnjeksiyonKorumasi` |
| **§05** Davet, aktivasyon, onay/ret, yedek | `services/kabul.go`, `handlers/etkinlik/kabul.go`, `commands/schedule.go` | `TestKabulDavetGonderimiVeYetkiMatrisi`, `TestKabulKatilimOnayiReddiSahiplikVeSureKontrolu`, `TestKabulTriggerKontenjanDolumuVeTerminalDurumKorumasi`, `TestKabulSuresiDolanlarVeYedekDaveti` |
| **Kabul 01** Mükerrer başvuru engeli | `faz2a_basvuru.go` (`applications_event_student_key`), `services/basvuru.go` | `TestKabul01MukerrerBasvuruEngellenirVeFarkliEtkinligeBasvurulabilir` |
| **Kabul 02** Eş zamanlı son kontenjan | `faz2c_kabul.go` (`invitations_status_guard`), `services/kabul.go` | `TestKabul02SonKontenjanIcinIkiEsZamanliOnayKotayiAsmaz` |
| **Kabul 03** Önceki ret tespiti ve önceliği | `services/degerlendirme_secim.go` (`loadPreviouslyRejectedStudents`) | `TestKabul03OncekiYilReddedilenOgrenciOncelikliSiralanir` |
| **Kabul 04** E-posta hatasında koruma/tekrar | `faz2c_kabul.go` (`mail_deliveries`), `services/kabul.go`, `schedule.go` | `TestKabul04EpostaHatasindaKayitKorunurVeYenidenGonderilir` |
| **Kabul 05** Aktivasyon tek kullanım/özet | `services/kabul.go` (`generateActivationToken`), `services/kimlik.go` | `TestKabul05AktivasyonTekKullanimlikSureliVeOzetli` |
| **Kabul 06** Transkript erişim denetimi | `services/basvuru.go` (`ResolveTranscriptForDownload`), `models/basvuru.go` | `TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik` |
| **Kabul 19** Dosya türü, boyut ve private disk | `services/basvuru.go` (`storeTranscriptUpload`), `faz2a_basvuru.go` (`files`) | `TestKabul19GecersizVeBuyukTranskriptReddedilirPrivateDiskKorunur` |
| **Kabul 21** GitHub kesintisinde dayanıklılık | `jobs/github_profil.go`, `services/degerlendirme.go` (`FetchGitHubProfile`) | `TestKabul21GitHubKesintisindeSistemCalisirVeBasariliYanittaKaydedilir` |

---

## 5. Hocanın Sorabileceği 10 Soru ve Kısa Cevapları

1. **İki organizatör/katılımcı aynı anda son 1 kişilik kontenjanı onaylarsa ne olur?**
   PostgreSQL'de `invitations_status_guard` trigger'ı `UPDATE event_quotas SET accepted_count = accepted_count + 1 WHERE ... AND accepted_count < capacity` çalıştırır. `READ COMMITTED` altında ikinci oturum ilkini bekler; ilki commit edince ikinci oturumda 0 satır güncellenir, trigger `23514` fırlatır ve `ConfirmInvitation` `409` / `ErrQuotaFull` döner (`TestKabul02...`).
2. **Öğrenci başka öğrencinin veya sistem yöneticisi bir etkinliğin transkriptini indirebilir mi?**
   Hayır. `ResolveTranscriptForDownload` yalnız başvuru sahibine veya o etkinliğe aktif `organizer` atanmış kullanıcıya izin verir; etkinliğe organizer atanmamış sistem yöneticisi bile `404` alır (`TestKabul06...`).
3. **GitHub API çökerse veya yavaşlarsa başvuru/değerlendirme ekranı kilitlenir mi?**
   Hayır. GitHub çağrısı istek sırasında değil `RefreshGitHubProfile` kuyruk işinde `3s` timeout ile yapılır; hata/5xx durumunda `github_profiles.status = 'unavailable'` yazılır ve listeleme/seçim sayfaları `200` döner (`TestKabul21...`).
4. **Kriter ağırlıkları toplamı 100 etmezse ne olur?**
   `validateCriteriaInput` yüzdelik tam sayıyla `10000` kontrolünde reddeder; ayrıca `PublishCriteria` transaction içinde PostgreSQL `sum(weight) = 100::numeric` sorgusuyla doğrular ve tüm işlemi geri alır (`TestKriterSurumu...`).
5. **Davet e-postası gönderilirken SMTP çökerse öğrenci kaydı kaybolur mu?**
   Hayır. Davet, pasif kullanıcı ve `mail_deliveries` (`queued`) satırı gönderimden önce aynı transaction'da yazılır. Gönderim hatasında `status = 'failed'`, maskelenmiş `last_error` ve `next_attempt_at` kaydedilir; cron dakikada bir yeniden dener (`TestKabul04...`).
6. **Toplam puan nasıl hesaplanıyor?**
   `loadEventScoreSummaries` (`uygulama/services/degerlendirme_secim.go`) her organizatör için `SUM((score / max_score) * weight)` hesaplayıp organizatörler arası `ROUND(AVG(weighted_total), 2)` ortalamasını alır (`TestToplamPuanIkiOrganizatorluOrnekteDogruHesaplanir`).
7. **Form güncellenirse önceki başvurular bozulur mu?**
   Hayır. Her başvuru oluşturulduğu andaki `form_version_id`'ye bağlı kalır (`applications` ve `application_answers` bileşik FK); eski form sürümleri `append_only` trigger'ıyla korunur (`TestDinamikForm...`).
8. **Başvuru yapan kişi aynı etkinliğe ikinci kez başvurursa ne olur?**
   HTTP katmanı mevcut başvuruya yönlendirir; doğrudan DB'ye ekleme denense bile `applications_event_student_key` (`UNIQUE (event_id, student_id)`) `23505` hatasıyla reddeder (`TestKabul01...`).
9. **Seçim kararını sonradan değiştirebilir miyiz, eski karar silinir mi?**
   Eski satır `selection_decisions_append_only` trigger'ı nedeniyle güncellenemez/silinemez; yeni karar yeni satır olarak eklenir ve en güncel karar `decided_at DESC, id DESC` ile okunur (`TestManuelKarar...`).
10. **Kabul e-postası yeniden gönderilirse eski aktivasyon bağlantısı geçerli kalır mı?**
    Hayır. Ham token DB'de saklanmadığı için `ProcessMailDelivery` gönderim anında `revokeActivationTokens` ile eski token'ları iptal eder ve yeni tek kullanımlık token üretir (`TestKabul04...`).

---

## 6. Canlı Kod Değişikliği Provası

1. **"Transkript boyut sınırını 10 MB'tan 5 MB'a indir":**
   `uygulama/models/basvuru.go` → `MaxTranscriptBytes = 5 * 1024 * 1024`; `uygulama/services/basvuru.go` → hata mesajlarındaki `"10 MB"` metnini `"5 MB"` yap. Not: `faz2a_basvuru.go` içindeki `transcript_size_bytes BETWEEN 1 AND 10485760` DB CHECK'ini de daraltmak istenirse yeni migrasyon eklenip `laravel migrate` çalıştırılır. Test: `go test ./tests/feature -run TestKabul19` (veya `go test ./...`).
2. **"Varsayılan onay süresini 72 saatten 48 saate indir":**
   `uygulama/services/kabul.go` → `defaultConfirmHours = 48` (etkinlikte `onay_suresi_saat` ayarı yoksa bu kullanılır); istenirse `activationTokenTTL = 48 * time.Hour` ve `InvitationMail.Build` metni de güncellenir. Test: `go test ./tests/feature -run TestKabul` (süre testi 73 sa ileri sardığı için `TestKabulKatilimOnayi...` ve `TestKabul05...` kontrol edilir).
3. **"Yeni bir varsayılan form alanı ekle":**
   `uygulama/services/basvuru_form.go` → `defaultFormFields()` dilimine yeni `FormFieldInput` ekle (`FieldKey`, `Label`, `FieldType`, `IsRequired`, `SortOrder`). Test: `go test ./tests/feature -run TestDinamikForm`.
4. **"Varsayılan öncelikli sınıflara 4. sınıfı ekle":**
   `uygulama/services/degerlendirme.go` → `priorityClassesSetting` içindeki varsayılan `[]int{2, 3}` değerlerini `[]int{2, 3, 4}` yap (etkinlikte `oncelikli_siniflar` ayarı yoksa geçerlidir). Test: `go test ./tests/feature -run TestIkinciVeUcuncuSinif`.
5. **"CSV dışa aktarımına Fakülte sütunu ekle":**
   `uygulama/services/degerlendirme_secim.go` → `ExportCSV` içinde başlık dilimine `"Fakülte"` ve satır dilimine `sanitizeCSVCell(r.FacultyName)` ekle (`RankedApplication.FacultyName` zaten sorgudan geliyor). Test: `go test ./tests/feature -run TestCsvDisaAktarma`.
6. **"E-posta yeniden deneme sayısını 5'ten 3'e indir":**
   `uygulama/services/kabul.go` → `maxMailAttempts = 3` sabitini güncelle. Test: `go test ./tests/feature -run TestKabul04`.

---

## 7. Bilinen Sınırlar ve Sonraki Faz

- **E-posta taşıması:** Geliştirmede gerçek SMTP yerine `log` sürücüsü kullanılır; testlerde `Kabul.MailSender` kancası ile hata simüle edilir (`uygulama/services/kabul.go`).
- **Eşzamanlı yarış testi zamanlaması:** `TestKabul02SonKontenjanIcinIkiEsZamanliOnayKotayiAsmaz` içinde ikinci oturumun PostgreSQL satır kilidi kuyruğuna girmesi için `time.Sleep(100 * time.Millisecond)` beklemesi vardır (`uygulama/tests/feature/kabul_eszamanli_test.go`).
- **Bellek içi sıralama ve GitHub anahtarı:** `loadRankedApplications` etkinlik başvurularını bellekte sıralar; `FetchGitHubProfile` yalnız `field_key = 'github'` olan yanıtı okur (`uygulama/services/degerlendirme.go`, `degerlendirme_secim.go`).
- **Sonraki fazlar (Faz 3–5):** Eğitim kampı, eğitmen ücretleri, QR/manuel yoklama, yaratıcı girdiler, takım oluşturma, Game Jam, oyun teslimi, jüri değerlendirmesi, duyuru/medya, sertifika, sponsor/bütçe ve kalıcı arşiv modülleri henüz uygulanmamıştır (`docs/gereksinimler-ozet.md` §06–§19).
