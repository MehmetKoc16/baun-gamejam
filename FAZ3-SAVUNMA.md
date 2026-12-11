# Faz 3 Savunma Notu — Eğitim Kampı, Yoklama ve Eğitmen Hakedişleri

Bu not, Faz 3 kod tabanını hocaya anlatmak ve canlı kod değişikliği sorularına hazırlanmak içindir. Tüm yollar repo köküne göre verilmiştir; tablo, kısıt, indeks ve trigger adları migrasyon dosyalarından (`uygulama/database/migrations/faz3a_kamp.go`, `faz3b_yoklama.go`, `faz3c_hakedis.go`) doğrulanmıştır.

---

## 1. Akış Özeti

1. **Eğitim planlama ve eğitmen atama:** Organizatör `/yonetim/etkinlikler/{event}/egitimler` üzerinden eğitim oluşturur (`etkinlik.StoreTraining` → `Kamp.CreateTraining` in `uygulama/services/kamp.go`) ve etkinlikte aktif `instructor` / `assistant_instructor` rolü olan kişiyi atar (`etkinlik.AssignInstructor` → `Kamp.AssignInstructor`).
2. **Program değişikliği e-postası:** Organizatör eğitimin tarih/saat/konumunu değiştirir veya iptal ederse (`etkinlik.UpdateTraining` / `CancelTraining` → `Kamp.UpdateTraining` / `CancelTraining`), `schedule_version` artar, `queueScheduleChangeDeliveriesTx` aktif katılımcılar ile atanmış eğitmenler için `mail_deliveries` (`program_degisikligi`) satırları yazar ve `SendScheduleChangeMail` işini (`ProcessScheduleChangeMail`) kuyruğa atar.
3. **Materyal, soru-cevap ve değerlendirme:** Kamp sayfasında (`kamp.Show` → `Kamp.TrainingDetail` in `uygulama/services/kamp_icerik.go`) organizatör veya atanmış eğitmen dosya/URL materyali ekler (`kamp.StoreMaterial` → `Kamp.AddMaterial`), katılımcı `participants` görünürlüklü dosyaları indirir (`kamp.DownloadMaterial` → `ResolveMaterialForDownload`). Katılımcı soru sorar (`AskQuestion`), atanmış eğitmen/organizatör cevaplar (`AnswerQuestion`), eğitim bitince katılımcı bir kez 1–5 puanlı değerlendirme verir (`SubmitFeedback`).
4. **Yoklama oturumu ve dönen QR:** Organizatör veya atanmış eğitmen oturum açar (`kamp.StoreAttendanceSession` → `Yoklama.CreateSession` in `uygulama/services/yoklama.go`). Oturum ekranında (`ShowAttendanceSession`) ve `/qr` ucunda (`IssueAttendanceQR` → `issueQRTokenTx`) varsayılan 30 saniyelik rastgele QR üretilir. Katılımcı `/yoklama/{token}` adresine gider (`AttendanceScanPage` → `PreviewQRToken`, POST `AttendanceScanSubmit` → `CheckInByQR`); yönetici gerekirse elle yoklama/düzeltme girer (`RecordManualAttendance` → `RecordManual`) veya oturumu kapatır/iptal eder (`CloseSession` / `CancelSession`).
5. **Devam oranı ve devamsızlık uyarısı:** Katılımcı `/etkinlikler/{slug}/kamp/devam` (`kamp.MyAttendance` → `Yoklama.MyAttendance`), organizatör `/yonetim/etkinlikler/{event}/devam` (`etkinlik.AttendanceReport` → `Yoklama.EventAttendanceReport`) ekranında `computeAttendanceMetrics` hesabını görür. Günlük zamanlanmış görev (`commands/schedule.go` → `SendAttendanceWarnings` → `Yoklama.QueueAttendanceWarnings`) uyarı eşiği altındaki katılımcılara bir kez `AttendanceWarningMail` kuyruğa atar.
6. **Hakediş, onay, düzeltme, ödeme ve rapor:** Eğitim tamamlanınca (`status = 'completed'` veya `ends_at <= now`) organizatör taslak hakediş üretir (`etkinlik.StorePayouts` → `Hakedis.CreatePayouts` in `uygulama/services/hakedis.go`), gerekirse gerçekleşen süreyi günceller (`UpdateMinutes`) ve onaylar (`ApprovePayout` → `Hakedis.Approve`). Onaylı satıra gerekçeli ek süre düzeltmesi (`AddAdjustment`) ve ilk ödeme / düzeltme ödemesi (`RecordPayment`) işlenir. Organizatör `/hakedisler` ve `/hakedisler/disa-aktar` (`Hakedis.Report`, `ExportCSV` in `uygulama/services/hakedis_rapor.go`), eğitmen yalnız `/kamp/hakedisim` (`kamp.MyPayouts` → `Hakedis.Mine`) ekranını görür.

---

## 2. Veri Modeli (Faz 3 Tabloları)

| Tablo / Görünüm | Amaç | Önemli Kısıtlar, İndeksler ve Trigger'lar |
|---|---|---|
| `trainings` | Etkinlik eğitim oturumları | `ends_at > starts_at` (`trainings_time_order_check`), `planned_minutes > 0`, `status IN ('scheduled','completed','cancelled')`, `UNIQUE (event_id, id)` (`faz3a_kamp.go`) |
| `training_instructors` | Eğitime atanan eğitmen/yardımcılar | `role IN ('instructor','assistant_instructor')`, `UNIQUE (training_id, user_id)`, `UNIQUE (event_id, id, user_id, role)`, `(event_id, training_id)` FK |
| `training_materials` | Ders dosyaları ve dış bağlantılar | `kind IN ('note','slides','pdf','source','video','link')`, `visibility IN ('participants','staff')`, `num_nonnulls(file_id, external_url) = 1` + tür-hedef CHECK |
| `training_questions` | Katılımcı soruları | `body` boş olamaz CHECK, `UNIQUE (event_id, id)`, `(event_id, training_id)` FK |
| `training_answers` | Eğitmen/organizatör cevapları | `body` boş olamaz CHECK, `(event_id, question_id)` FK |
| `training_feedback` | Eğitim sonu puan ve yorum | `rating BETWEEN 1 AND 5`, `UNIQUE (training_id, user_id)` (`training_feedback_training_user_key`) |
| `attendance_sessions` | Eğitim yoklama oturumları | `closes_at > opens_at`, `late_after` aralık CHECK, `status IN ('scheduled','closed','cancelled')`, `UNIQUE (event_id, id)` (`faz3b_yoklama.go`) |
| `attendance_qr_tokens` | Dönen QR token özetleri | `token_digest` (32 bayt SHA-256) `UNIQUE`, `expires_at > issued_at`, `revoked_at >= issued_at`, `UNIQUE (event_id, attendance_session_id, id)` |
| `attendance_records` | Oturum–katılımcı yoklama kaydı | `UNIQUE (attendance_session_id, participant_user_id)` (`attendance_records_session_person_key`), `(source='qr') = (qr_token_id IS NOT NULL)`, `attendance_records_guard` ve `no_truncate` |
| `attendance_changes` | Eklemeli yoklama değişiklik geçmişi | `old_status <> new_status`, `reason` boş olamaz, `attendance_changes_append_only` ve `no_truncate` trigger'ları |
| `rate_cards` | Kişi/rol/eğitim saatlik tarifeleri | `hourly_amount >= 0`, `currency ~ '^[A-Z]{3}$'` (varsayılan `'TRY'`), `valid_until > valid_from`, `UNIQUE NULLS NOT DISTINCT (event_id, user_id, role, training_id, valid_from)` (`faz3c_hakedis.go`) |
| `payouts` | Eğitmen hakediş kaydı ve onay kopyası | `training_instructor_id` `UNIQUE`, `amount` `GENERATED ALWAYS` (`round(approved_minutes * hourly_amount / 60, 2)`), `payouts_snapshot_check`, `payouts_guard` ve `no_truncate` |
| `payout_adjustments` | Onaylı hakedişe eklemeli süre düzeltmesi | `minutes_delta <> 0`, `amount_delta` `GENERATED ALWAYS`, `reason` boş olamaz, `(event_id, payout_id, hourly_amount, currency)` bileşik FK, `payout_adjustments_approval_time`, `append_only` ve `no_truncate` |
| `payout_payments` | İlk ödeme ve düzeltme ödemeleri | `UNIQUE NULLS NOT DISTINCT (payout_id, adjustment_id)`, `(event_id, payout_id, hourly_amount, currency)` ve `(payout_id, adjustment_id)` FK, `append_only` ve `no_truncate` |
| `payout_statuses` | Hakediş ödeme durumu görünümü (`VIEW`) | İlk ödeme (`adjustment_id IS NULL`) varsa `'paid'`, yoksa `payouts.status`; ayrıca `has_unpaid_adjustments` boolean alanı |
| `mail_deliveries` | Faz 3 e-posta outbox genişletmesi | `kind` `'program_degisikligi'` ve `'devamsizlik_uyarisi'` eklendi; `mail_deliveries_schedule_change_unique` ve `mail_deliveries_attendance_warning_unique` kısmi `UNIQUE` indeksleri |

---

## 3. Güvenlik ve Bütünlük Kararları

- **Başka etkinliğe erişim 404 (Kabul 07):** `resolveCampAccess` (`uygulama/services/kamp.go`), `RequireOrganizer` ve `RequirePayoutOrganizer` (`uygulama/handlers/etkinlik/hakedis.go`) etkinlik rolü yoksa `404` döner; tüm Faz 3 tablolarında `event_id` içeren bileşik FK'ler çapraz etkinlik bağını DB'de engeller. *Test:* `TestKabul07KampCaprazEtkinlikVeRolIzolasyonu`, `TestYoklamaYetkiMatrisiVeIzolasyon`, `TestKabul18HakedisVeTarifeEtkinlikVeKisiyleSinirli`.
- **Eğitmen ataması rol şartı:** `Kamp.AssignInstructor` (`uygulama/services/kamp.go`) atanacak kullanıcının o etkinlikte aktif `instructor` veya `assistant_instructor` üyeliğini doğrular; `training_instructors_training_user_key` aynı kişinin aynı eğitime ikinci kez atanmasını engeller. *Test:* `TestKampEgitmenAtamaKurallari`.
- **Materyal doğrulama ve 15 MB sınırı:** `models.MaxTrainingMaterialBytes` (`15 * 1024 * 1024`, `uygulama/models/kamp.go`) framework'ün 16 MB gövde sınırının altında tutularak anlamlı doğrulama hatası verilmesini sağlar. `storeMaterialUpload` (`uygulama/services/kamp_icerik.go`) PDF'te `%PDF-`, sunum/kaynakta `PK\x03\x04` imzasını ve notta geçerli UTF-8 + null bayt yokluğunu denetler; `validateMaterialHTTPURL` yalnız `http`/`https` kabul eder. *Test:* `TestKampMateryalYuklemeDogrulamaVeIndirme`.
- **Materyal indirme yetkisi ve denetim:** `ResolveMaterialForDownload` (`uygulama/services/kamp_icerik.go`) yalnız organizatöre, atanmış eğitmene veya `visibility = 'participants'` ise katılımcıya izin verir (`404` ile gizler); `materyal_indirildi` denetim kaydı yazar, yanıtı `attachment`, `X-Content-Type-Options: nosniff` ve `Cache-Control: no-store` ile döner. *Test:* `TestKampMateryalYuklemeDogrulamaVeIndirme`.
- **Dönen QR ve DB'de yalnız özet:** `issueQRTokenTx` (`uygulama/services/yoklama.go`) varsayılan `DefaultQRValiditySeconds = 30` sn (`uygulama/models/yoklama.go`) süreli 32 bayt rastgele token üretir; DB'ye (`attendance_qr_tokens.token_digest`) yalnız SHA-256 özeti yazılır, ham token DB ve `audit_logs`'a girmez. *Test:* `TestYoklamaHamQRTokeniVeritabanindaVeDenetimdeYok`.
- **Süresi dolmuş/kapalı oturum token'ının trigger'da reddi (Kabul 08):** `guard_attendance_record` (`faz3b_yoklama.go`) oturumu ve token'ı `FOR SHARE` ile kilitler; `revoked_at IS NOT NULL`, `status <> 'scheduled'` veya zaman penceresi dışındaysa `23514` fırlatır (`late_after` sonrası `late` atar). *Test:* `TestKabul08SuresiDolmusKapaliVeIptalQRReddedilir`.
- **Mükerrer yoklama engeli (Kabul 09):** `attendance_records_session_person_key` (`UNIQUE (attendance_session_id, participant_user_id)`) ikinci QR veya manuel kaydı `23505` ile reddeder. *Test:* `TestKabul09MukerrerYoklamaReddedilir`.
- **Gerekçeli, eklemeli yoklama değişiklik geçmişi:** `Yoklama.RecordManual` ve `guard_attendance_record` (`faz3b_yoklama.go`) var olan kaydın güncellenmesinde yeni durum ve boş olmayan `change_reason` zorunlu kılar, eski/yeni durumu `attendance_changes` tablosuna yazar; `attendance_changes_append_only` geçmişi korur. *Test:* `TestYoklamaManuelDuzeltmeVeDegisiklikGecmisi`.
- **Trigger saatinin uygulamadan alınması:** `CheckInByQR`, `Hakedis.Approve` ve `Hakedis.AddAdjustment` (`recorded_at`, `approved_at`) alanlarını `date.Now(tx)` ile yazar; trigger'lar `COALESCE(NEW..., clock_timestamp())` kullanır. *Neden:* Faz 2c kalıbıyla `FreezeSecond()` / `zamanaGitVeGirisYap` sahte saat testlerinin DB saatiyle çelişmeden çalışması için.
- **Devam oranı formülü ve mazeretli devamsızlık:** `computeAttendanceMetrics` (`uygulama/services/yoklama.go`) yalnız `closed` oturumları sayar; kayıtsız oturum `unexcused_absence` sayılır, `excused_absence` paydadan düşülür: `Rate = round((present + late) / (closed - excused) * 100, 2)` (payda ≤ 0 ise %100). Varsayılan eşik `%70`, uyarı eşiği `%70 + 10 = %80`. *Test:* `TestYoklamaDevamOraniVeOrganizatorRaporu`, `TestYoklamaDevamsizlikUyariEpostasiBirKezGider`.
- **Tarife seçimi önceliği:** `Hakedis.Approve` (`uygulama/services/hakedis.go`) `performed_at` anında geçerli tarifeler içinden `ORDER BY (r.training_id IS NOT NULL) DESC, r.valid_from DESC LIMIT 1` ile eğitime özel tarifeyi genel tarifeye tercih eder ve en yeni başlangıçlı olanı seçer. *Test:* `TestHakedisTarifeSecimiEgitimOnceligiVeGecerlilik`.
- **Onay anında tarife kopyası (Kabul 16):** `guard_payout` (`faz3c_hakedis.go`) onayda `approved_minutes`, `hourly_amount`, `currency`, `approved_at` değerlerini kopyalar; `status = 'approved'` sonrası güncelleme ve silme trigger tarafından `23514` ile engellenir. *Test:* `TestKabul16TarifeDegisseDeOnayliHakedisKorunur`.
- **Eklemeli düzeltme ve özgün ücret (Kabul 17):** `Hakedis.AddAdjustment` (`uygulama/services/hakedis.go`) yalnız onaylı hakedişe sıfırdan farklı `minutes_delta` ve gerekçeyle `payout_adjustments` satırı ekler; `(event_id, payout_id, hourly_amount, currency)` bileşik FK'si özgün saatlik ücret dışında yazımı `23503` ile reddeder. *Test:* `TestKabul17HakedisDuzeltmesiGerekceliVeEklemeli`.
- **Hakediş gizliliği (Kabul 18):** `RequirePayoutOrganizer` (`EventOrganizerOnly`) etkinliğe `organizer` olmayan sistem yöneticisi dahil herkese `404` döner; `Hakedis.Mine` (`uygulama/services/hakedis.go`) sorguyu `access.User.ID` ile sınırlar, istemci parametrelerine güvenmez. *Test:* `TestKabul18HakedisVeTarifeEtkinlikVeKisiyleSinirli`.
- **İlk ödeme ve düzeltme ödemesinin ayrı izlenmesi:** `payout_payments` (`faz3c_hakedis.go`) ilk ödeme (`adjustment_id IS NULL`) ile her düzeltmenin ödemesini (`adjustment_id`) ayrı satırda tutar; `UNIQUE NULLS NOT DISTINCT (payout_id, adjustment_id)` çift ödemeyi engeller, `payout_statuses` görünümü her ikisini ayrı bildirir. *Test:* `TestHakedisIlkOdemeVeDuzeltmeOdemesiAyri`.
- **CSV formül kaçışı:** `Hakedis.ExportCSV` (`uygulama/services/hakedis_rapor.go`) UTF-8 BOM + `;` ayırıcı kullanır, `sanitizeCSVCell` ile `PublicName` ve `Email` hücrelerini formül enjeksiyonundan korur ve `hakedis_raporu_disa_aktarildi` denetim kaydı yazar. *Test:* `TestHakedisRaporuParaBirimleriNetSureVeGuvenliCSV`.

---

## 4. Şartname Eşlemesi (`docs/gereksinimler-ozet.md`)

| Madde / Kabul | Karşılayan Kod | Doğrulayan Test (`uygulama/tests/feature/`) |
|---|---|---|
| **§06** Eğitimler, eğitmenler, takvim, materyal, soru-cevap, değerlendirme | `services/kamp.go`, `services/kamp_icerik.go`, `handlers/etkinlik/egitim.go`, `handlers/kamp/kamp.go` | `TestKampEgitimOlusturmaYetkiVeZamanKurallari`, `TestKampEgitmenAtamaKurallari`, `TestKampProgramDegisikligiBildirimiVeDenetimi`, `TestKampMateryalYuklemeDogrulamaVeIndirme`, `TestKampSoruCevapAkisiVeYetkiKurallari`, `TestKampEgitimDegerlendirmesiVeAnonimlik` |
| **§07** Tarife, süre onayı, düzeltme, ödeme, rapor/CSV | `services/hakedis.go`, `services/hakedis_rapor.go`, `handlers/etkinlik/hakedis.go`, `handlers/kamp/hakedis.go` | `TestHakedisTarifeSecimiEgitimOnceligiVeGecerlilik`, `TestHakedisIlkOdemeVeDuzeltmeOdemesiAyri`, `TestHakedisRaporuParaBirimleriNetSureVeGuvenliCSV`, `TestHakedisTamamlanmaYoklamaOnerisiVeTekrarOlusturma`, `TestHakedisTarifeDogrulamasiVeAktifUyelik` |
| **§08** QR/manuel yoklama, devam oranı, uyarı, geçmiş | `services/yoklama.go`, `handlers/kamp/yoklama.go`, `handlers/etkinlik/yoklama.go`, `commands/schedule.go` | `TestYoklamaYetkiMatrisiVeIzolasyon`, `TestYoklamaManuelDuzeltmeVeDegisiklikGecmisi`, `TestYoklamaDevamOraniVeOrganizatorRaporu`, `TestYoklamaDevamsizlikUyariEpostasiBirKezGider`, `TestYoklamaHamQRTokeniVeritabanindaVeDenetimdeYok` |
| **Kabul 07** Yetkisiz etkinlik / rol izolasyonu | `services/kamp.go` (`resolveCampAccess`), bileşik FK'ler | `TestKabul07KampCaprazEtkinlikVeRolIzolasyonu` |
| **Kabul 08** Süresi dolmuş/kapalı/iptal QR reddi | `faz3b_yoklama.go` (`guard_attendance_record`), `services/yoklama.go` | `TestKabul08SuresiDolmusKapaliVeIptalQRReddedilir` |
| **Kabul 09** Mükerrer yoklama engeli | `faz3b_yoklama.go` (`attendance_records_session_person_key`) | `TestKabul09MukerrerYoklamaReddedilir` |
| **Kabul 16** Tarife değişince onaylı hakediş korunur | `faz3c_hakedis.go` (`guard_payout`), `services/hakedis.go` | `TestKabul16TarifeDegisseDeOnayliHakedisKorunur` |
| **Kabul 17** Gerekçeli ve eklemeli süre düzeltmesi | `faz3c_hakedis.go` (`payout_adjustments`), `services/hakedis.go` | `TestKabul17HakedisDuzeltmesiGerekceliVeEklemeli` |
| **Kabul 18** Hakediş gizliliği (kişi ve etkinlik kapsamı) | `handlers/etkinlik/hakedis.go` (`RequirePayoutOrganizer`), `services/hakedis.go` (`Mine`) | `TestKabul18HakedisVeTarifeEtkinlikVeKisiyleSinirli` |

---

## 5. Hocanın Sorabileceği 10 Soru ve Kısa Cevapları

1. **QR'ın fotoğrafını çekip arkadaşına gönderse ne olur?**
   Token varsayılan 30 sn geçerlidir (`DefaultQRValiditySeconds = 30`) ve oturumda sürekli yenilenir; ayrıca katılımcının giriş yapmış olması ve etkinlikte aktif `participant` rolüne sahip olması gerekir (`CheckInByQR`).
2. **Aynı öğrenci aynı oturumda QR'ı iki kez okutursa veya manuel kaydı varsa ne olur?**
   `attendance_records_session_person_key` (`UNIQUE (attendance_session_id, participant_user_id)`) DB düzeyinde `23505` hatası üretir; `CheckInByQR` bunu anlamlı doğrulama mesajına çevirir (`TestKabul09...`).
3. **Tarife değişince eski onaylı ödemeler değişir mi?**
   Hayır. `guard_payout` trigger'ı onay anında `approved_minutes`, `hourly_amount` ve `currency` alanlarını `payouts` satırına kopyalar ve satırı kilitler (`TestKabul16...`).
4. **Eğitmen başka eğitmenin veya sistem yöneticisi herhangi bir eğitmenin ücretini görebilir mi?**
   Hayır. Yönetim uçları `RequirePayoutOrganizer` (`EventOrganizerOnly`) ile yalnız o etkinliğin organizatörüne açıktır; eğitmen `/kamp/hakedisim` (`Hakedis.Mine`) üzerinden yalnız kendi `user_id` satırlarını görür (`TestKabul18...`).
5. **Yanlış girilen onaylı süre nasıl düzeltilir?**
   Onaylı `payouts` satırı değiştirilemez; `Hakedis.AddAdjustment` ile `payout_adjustments` tablosuna gerekçeli ve sıfırdan farklı `minutes_delta` eklenir. Tutar her zaman özgün hakedişin `hourly_amount` değeriyle hesaplanır (`TestKabul17...`).
6. **Devam oranı nasıl hesaplanıyor?**
   `computeAttendanceMetrics` yalnız `closed` oturumları alır; `excused_absence` paydadan düşülür, `present + late` katılımcı sayısı sayılan oturumlara bölünür (`(present + late) / (closed - excused) * 100`). Kaydı olmayan kapalı oturum `unexcused_absence` sayılır (`TestYoklamaDevamOrani...`).
7. **Program değiştiğinde kime e-posta gider, yalnız başlık değişirse gider mi?**
   `Kamp.UpdateTraining` yalnız `starts_at`, `ends_at`, `location` veya `status` (`cancelled`) değiştiğinde `schedule_version` artırıp aktif katılımcılarla atanmış eğitmenlere e-posta kuyruğa atar; yalnız başlık değişirse e-posta gitmez (`TestKampProgramDegisikligi...`).
8. **Eğitim değerlendirmesinde eğitmen öğrencinin adını görebilir mi?**
   Hayır. `Kamp.TrainingDetail` içinde yorumlar eğitmenin görünümünde `AuthorName` boş bırakılarak anonim gösterilir; yalnız organizatör yazar adını görür (`TestKampEgitimDegerlendirmesiVeAnonimlik`).
9. **Katılımcı sorduğu soruyu sonradan silebilir mi?**
   Yalnız soru sahibi ve henüz hiç cevap yazılmamışsa silebilir (`Kamp.DeleteQuestion`); cevaplanmış sorunun silinmesi reddedilir (`TestKampSoruCevapAkisi...`).
10. **Hakediş taslağı oluşturulurken önerilen süre nasıl belirlenir?**
    `Hakedis.CreatePayouts` iptal edilmemiş ve tamamlanmış/kapanmış yoklama oturumlarının çakışmayan birleşimini (`range_agg` / `tstzrange`) dakikaya çevirir; yoklama oturumu yoksa `trainings.planned_minutes` değerini önerir (`TestHakedisTamamlanmaYoklamaOnerisiVeTekrarOlusturma`).

---

## 6. Canlı Kod Değişikliği Provası

1. **"QR süresini 30 sn'den 20 sn'ye indir":**
   `uygulama/models/yoklama.go` → `DefaultQRValiditySeconds = 20` yap (etkinlikte `qr_gecerlilik_saniye` ayarı yoksa bu kullanılır). Test: `go test ./tests/feature -run TestKabul08`.
2. **"Devam eşiğini %70'ten %80'e çıkar":**
   `uygulama/models/yoklama.go` → `DefaultAttendanceThresholdPercent = 80` yap (etkinlikte `devam_esigi_yuzde` ayarı yoksa geçerlidir). Test: `go test ./tests/feature -run TestYoklamaDevamOrani`.
3. **"Mazeretli devamsızlığı paydaya dahil et":**
   `uygulama/services/yoklama.go` → `computeAttendanceMetrics` içinde `m.CountedSessions = m.ClosedSessions - m.ExcusedCount` satırını `m.CountedSessions = m.ClosedSessions` yap. Test: `go test ./tests/feature -run TestYoklamaDevamOrani` (testteki beklenti `%100` yerine `%66.67` olacak şekilde güncellenir).
4. **"Materyal sınırını 15 MB'tan 10 MB'a indir":**
   `uygulama/models/kamp.go` → `MaxTrainingMaterialBytes = 10 * 1024 * 1024`; `uygulama/services/kamp_icerik.go` → `storeMaterialUpload` hata mesajlarındaki `"15 MB"` metnini `"10 MB"` yap. Test: `go test ./tests/feature -run TestKampMateryalYukleme`.
5. **"Varsayılan para birimini EUR yap":**
   `uygulama/services/hakedis.go` → `CreateRate` içinde `in.Currency = "TRY"` satırını `"EUR"` yap; istenirse `uygulama/database/migrations/faz3c_hakedis.go` `rate_cards.currency` `DEFAULT 'TRY'` için yeni migrasyon eklenip `laravel migrate` çalıştırılır. Test: `go test ./tests/feature -run TestHakedisTarifeDogrulamasi`.
6. **"Hakediş CSV'sine eğitim adı sütunu ekle":**
   `uygulama/services/hakedis_rapor.go` → `ExportCSV` şu an `report.People.V` (kişi toplamları) ve `report.Totals.V` satırlarını yazar; eğitim adı eklemek için `report.Rows.V` üzerinden dönülüp başlığa `"Eğitim"` ve satırlara `sanitizeCSVCell(row.TrainingTitle)` eklenir. Test: `go test ./tests/feature -run TestHakedisRaporuParaBirimleri`.

*(Tüm paketleri doğrulamak için: `go test ./...`)*

---

## 7. Bilinen Sınırlar

- **E-posta taşıması:** Geliştirmede gerçek SMTP yerine `log` sürücüsü kullanılır; testlerde `Kamp.MailSender` ve `Yoklama.MailSender` kancaları mevcuttur (`uygulama/services/kamp.go`, `yoklama.go`).
- **QR paylaşımı:** QR'ın fotoğrafını çekip başka bir katılımcıya göndermek yazılım katmanında tamamen engellenemez; 30 sn ömür, giriş zorunluluğu ve `UNIQUE` kayıt kısıtıyla sınırlandırılır.
- **Devamsızlık uyarısı tekilliği:** `mail_deliveries_attendance_warning_unique` kısmi indeksi katılımcı başına etkinlikte bir kez uyarı gönderir; oran sonradan düzelip tekrar düşerse ikinci kez uyarı üretilmez (`uygulama/services/yoklama.go`).
- **CSV kapsamı ve negatif düzeltme sınırı:** `Hakedis.ExportCSV` satır detayı yerine kişi/etkinlik toplamlarını verir (`uygulama/services/hakedis_rapor.go`); `AddAdjustment` `minutes_delta != 0` kontrolü yapar ancak kümülatif net dakikanın negatif olmasını engelleyen ek bir sınır yoktur (`uygulama/services/hakedis.go`).
