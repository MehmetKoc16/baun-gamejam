# Faz 4 Savunma Notu — Game Jam, Teslim, HTML5 İzolasyonu, Jüri ve Halk Oyu

Bu not, Faz 4 kod tabanını hocaya anlatmak ve canlı kod değişikliği sorularına hazırlanmak içindir. Tüm yollar repo köküne göre verilmiştir; tablo, kısıt, indeks ve trigger adları migrasyon dosyalarından (`uygulama/database/migrations/faz4a_jam.go`, `faz4b_jam_teslim.go`, `faz4c_jam_juri.go`) doğrulanmıştır.

---

## 1. Akış Özeti

1. **Yaratıcı girdiler:** Katılımcı son tarihe (`yaratici_girdi_son_tarihi` veya `jam_starts_at`) kadar `/etkinlikler/{slug}/girdilerim` üzerinden girdi girer (`jam.InputsShow` / `InputsStore` → `Jam.MyCreativeInputs` / `SaveCreativeInputs` in `uygulama/services/jam_girdi.go`). Takım kurulana kadar diğer katılımcılardan gizlidir; takım kurulunca yalnız kendi takım arkadaşları çalışma alanında görür.
2. **Takım ön izleme, uygulama ve manuel düzenleme:** Organizatör `/yonetim/etkinlikler/{event}/takimlar/onizleme` ile tohumlu ön izleme üretir (`etkinlik.TeamsPreview` → `Jam.PreviewTeams` / `buildBalancedTeams` in `uygulama/services/jam_takim.go`) ve `/takim-uretimleri/{run}/uygula` ile kesinleştirir (`TeamsApply` → `Jam.ApplyTeamRun`). Gerektiğinde gerekçeli taşıma/çıkarma/ekleme/birleştirme yapar (`MoveMember`, `RemoveMemberFromTeam`, `AddUnassignedMember`, `MergeTeams`).
3. **Tema açıklama ve süre uzatma:** Organizatör `/yonetim/etkinlikler/{event}/tema` üzerinden tema ve açıklama zamanı (`reveal_at`) kaydeder (`etkinlik.ThemeSave` → `Jam.SaveTheme`). `reveal_at` gelince `Jam.RevealedTheme` (`uygulama/services/jam_girdi.go`) temayı otomatik görünür kılar ve düzenlemeyi kapatır. Süre uzatma (`ExtendDeadline`) eklemeli olarak `jam_extensions` tablosuna yazılır ve `EffectiveSubmissionDeadline` ile hesaplanır.
4. **Takım çalışma alanı, destek ve izleme:** Takım üyeleri `/etkinlikler/{slug}/takim/{team}` alanından görev (`CreateTeamTask`, `UpdateTeamTask`), devlog (`CreateDevlog`) ve eğitmenlere destek talebi (`CreateSupportRequest`) açar (`uygulama/services/jam_calisma.go`). Eğitmen/yardımcı eğitmen/organizatör `/etkinlikler/{slug}/destek` kuyruğundan talebi üstlenir ve çözer (`SupportQueue`, `AssignSupportRequest`, `ResolveSupportRequest`). Organizatör `/izleme` ekranından tüm takımların durumunu takip eder (`JamMonitoringOverview`).
5. **Oyun sürümü ve teslim:** Takım üyesi `/takim/{team}/oyun` üzerinden taslak kaydeder (`Jam.SaveGameDraft`), kapak/ekran görüntüsü/kaynak/derleme/HTML5 zip yükler (`Jam.UploadGameAsset` in `uygulama/services/jam_oyun.go`, zip doğrulaması `extractHTML5Zip` in `uygulama/services/jam_html5.go`) ve teslim eder (`Jam.SubmitGameVersion`).
6. **Jüri sürümü seçimi:** Takım son tarihe kadar teslim edilmiş sürümlerden birini jüri sürümü seçer (`Jam.SelectJuryVersionByTeam`). Son tarih sonrası veya gerektiğinde organizatör gerekçeyle güncelleyebilir (`Jam.SelectJuryVersionByOrganizer`). Ortak atomik iş `selectJuryVersionTx` (`uygulama/services/jam_oyun.go`) içindedir.
7. **Yayın, kalıcı sayfa ve HTML5 oynatıcı:** Organizatör veya sistem yöneticisi jüri sürümü seçilmiş oyunu yayınlar (`etkinlik.JamPublishGame` → `Jam.PublishGame`). Kalıcı sayfa `/etkinlikler/{slug}/oyunlar/{game}` (`jam.PublicGameShow` → `Jam.PublicGamePage`, UI: `uygulama/resources/js/pages/Oyun/Sayfa.tsx`) üzerinden açılır. HTML5 paketleri çerezsiz `Bare` rota (`routes.GameSandbox` in `uygulama/routes/oyun_alani.go`) üzerinden `oyunalani.Serve` (`uygulama/handlers/oyunalani/oyunalani.go`) ile sunulur.
8. **Jüri kriter sürümü:** Organizatör `/juri-kriterleri` üzerinden puan aralığı ve ağırlık toplamı 100 olan yeni kriter sürümü yayınlar (`etkinlik.JuryCriteriaPublish` → `Jam.PublishJuryCriteria` + `activateJuryVersion` in `uygulama/services/jam_juri.go`).
9. **Jüri atama, izleme ve hatırlatma:** Organizatör aktif `judge` rolündeki ve takımda hiç yer almamış jürileri oyunlara atar (`AssignJuries` / `RevokeJuryAssignment`), `/juri-atamalari` matrisinden eksikleri izler ve tekil hatırlatma e-postası kuyruğa alır (`JuryAssignmentOverview`, `QueueJuryReminders` → `SendJuryReminderMail` in `uygulama/services/jam_juri_izleme.go`).
10. **Değerlendirme (taslak ve onay):** Jüri `/juri/oyunlar` ve `/juri/oyunlar/{game}` üzerinden yalnız atandığı oyunları görür, taslak kaydeder ve yazılı geri bildirimle onaylar (`MyJuryGames`, `JuryReview`, `SaveJuryReview` in `uygulama/services/jam_juri_degerlendirme.go`).
11. **Sonuç hesaplama ve ödüller:** Organizatör `/sonuclar` POST isteğiyle sonuçları hesaplar (`Jam.CalculateResults` + `saveJamAwards` in `uygulama/services/jam_sonuclar.go`).
12. **Sonuç açıklama:** `results_publish_at` geldiğinde `/etkinlikler/{slug}/sonuclar` (`jam.PublicResultsShow` → `Jam.PublicResults`) ve takımın onaylı jüri geri bildirimleri (`Jam.TeamJuryFeedback`) otomatik açılır.
13. **Halk oyu:** Açık `halk_oyu_penceresi` içinde uygun seçmenler yayınlanmış farklı bir oyuna `/oyunlar/{game}/oy` üzerinden tek oy verir (`jam.PublicVoteStore` → `Jam.CastPublicVote` in `uygulama/services/jam_halk_oyu.go`).

---

## 2. Veri Modeli (Faz 4 Tabloları)

| Tablo | Amaç | Önemli Kısıtlar, İndeksler ve Trigger'lar |
|---|---|---|
| `creative_inputs` | Katılımcı yaratıcı girdileri | `UNIQUE (event_id, user_id, input_type, position)`, `position > 0`, `input_value` boş olamaz (`faz4a_jam.go`) |
| `team_generation_runs` | Takım oluşturma ön izleme/uygulama geçmişi | `status IN ('preview','applied','discarded','failed')`, `rules_snapshot` ve `result_snapshot` JSON nesne CHECK, `UNIQUE (event_id, id)` |
| `teams` | Etkinlik takımları | `UNIQUE (event_id, id)`, `UNIQUE (event_id, slug)`, `(event_id, generation_run_id)` ve `(event_id, logo_file_id)` bileşik FK |
| `team_members` | Eklemeli takım üyelik geçmişi | `team_members_active_idx` (`UNIQUE (event_id, user_id) WHERE left_at IS NULL`), `left_at` varsa `departure_reason` zorunlu CHECK, `team_members_guard` (`guard_team_member`) ve `no_truncate` |
| `jam_themes` | Etkinlik Game Jam teması | `event_id UNIQUE`, `title` ve `description` boş olamaz CHECK, `reveal_at` |
| `jam_extensions` | Teslim süresi uzatma kayıtları | `reason` boş olamaz CHECK, `jam_extensions_append_only` ve `no_truncate` trigger'ları |
| `team_tasks` | Takım içi görev panosu | `status IN ('open','in_progress','done')`, `(event_id, team_id)` FK (`faz4b_jam_teslim.go`) |
| `devlogs` | Takım geliştirme günlüğü | `body` boş olamaz CHECK, `(event_id, team_id)` FK |
| `support_requests` | Eğitmen destek talepleri | `status IN ('open','assigned','resolved','closed')`, `(event_id, team_id)` FK |
| `games` | Takım başına tek oyun kaydı | `team_id UNIQUE`, `UNIQUE (event_id, slug)`, `status IN ('draft','published','archived')`, `status = 'published'` ise `published_at NOT NULL` |
| `game_versions` | Sürümlü oyun teslimleri | `UNIQUE (game_id, version_no)`, `game_versions_jury_idx` (`UNIQUE (game_id) WHERE is_jury_submission`), `html5_bundle_key UNIQUE`, `game_versions_guard` (`guard_game_version`) ve `no_truncate` |
| `game_version_assets` | Sürüme bağlı dosyalar | `asset_type IN ('cover','screenshot','video','source','build','html5')`, `UNIQUE (game_version_id, asset_type, position)`, `game_version_assets_guard` (`guard_game_version_asset`) ve `no_truncate` |
| `judging_criteria` | Sürümlü jüri değerlendirme kriterleri | `UNIQUE (event_id, rubric_version, criterion_key)`, `max_score > min_score >= 0`, `weight > 0 AND weight <= 100`, `judging_criteria_append_only` ve `no_truncate` (`faz4c_jam_juri.go`) |
| `judge_assignments` | Oyun–jüri–kriter sürümü atamaları | `UNIQUE (event_id, game_id, judge_user_id, rubric_version)`, `judge_assignments_active_idx` (`WHERE revoked_at IS NULL`) |
| `evaluations` | Jüri puanları ve geri bildirim | `UNIQUE (judge_user_id, game_id, criterion_id)`, `score BETWEEN min_score AND max_score`, `requires_jury_submission` bileşik FK ile yalnız jüri sürümüne bağlanır, `evaluations_approved_guard` (`WHEN OLD.status = 'approved'`) ve `no_truncate` |
| `awards` | Hesaplanan ödül dereceleri | `UNIQUE (event_id, award_key, game_id)`, `UNIQUE (event_id, award_key, placement)`, `placement > 0` |
| `jam_result_snapshots` | Hesaplanan tam sıralama özeti | `event_id PRIMARY KEY`, `ranking` JSON dizi CHECK |
| `public_votes` | Halk oylaması kayıtları | `public_votes_event_voter_key` (`UNIQUE (event_id, voter_user_id)`), `public_votes_append_only` ve `no_truncate` |
| `mail_deliveries` | Jüri hatırlatma outbox genişletmesi | `kind` içine `'juri_hatirlatma'` eklendi; `mail_deliveries_jury_reminder_unique` (`UNIQUE (event_id, recipient_user_id) WHERE kind = 'juri_hatirlatma'`) |

---

## 3. Güvenlik ve Bütünlük Kararları

- **Kategori yetersizse takım üretilmez (Kabul 10):** `buildBalancedTeams` (`uygulama/services/jam_takim.go`) önce `takim_sayisi * kategori_dagilimi[cat]` kotasını her kategori için doğrular; yetersizse `teams`/`team_members` tablosuna hiç yazmaz, `team_generation_runs` satırını `failed` kaydeder ve eksik sayıyı bildiren doğrulama hatası döner. *Test:* `TestKabul10YetersizTasarimcidaTutarsizTakimUretilmez`.
- **Tohumlu ve dengeli dağılım:** `buildBalancedTeams` kullanıcıları `UserID` ile sıralayıp `sha256(seed)` üzerinden `rand/v2` PCG üreteciyle karıştırır; aynı tohum ve aynı katılımcı listesi her zaman birebir aynı takımları üretir (denetlenebilirlik ve tekrarlanabilir ön izleme). Zorunlu kotalar dağıtıldıktan sonra kalan fazlalar, en az üyeli takıma (eşitlikte o kategoriden en az olana) yerleştirilerek takım boyut farkı ≤ 1 tutulur. *Test:* `TestTakimOnizlemeTohumTekrarlanabilirligiVeUygulama`.
- **Tema erken okunamaz (Kabul 11):** `Jam.RevealedTheme` (`uygulama/services/jam_girdi.go`) sorgu düzeyinde `WHERE event_id = ? AND reveal_at <= ?` filtresi uygular; `reveal_at` gelmeden satır DB'den hiç çekilmez, denetim kaydına başlık/açıklama yazılmaz, organizatör olmayan sistem yöneticisi dahil herkesten gizlenir (`RequireJamOrganizer` → `EventOrganizerOnly`). *Test:* `TestKabul11TemaErkenOkunamazVeSaatGelinceAcilir`.
- **Ayrılan üyenin yetkileri anında kapanır (Kabul 12):** `withdrawParticipantTx` (`uygulama/services/jam_takim.go`) `event_memberships.revoked_at`, `invitations.status = 'withdrawn'` ve `team_members.left_at` alanlarını aynı transaction içinde kapatır; `resolveTeamAccess` her istekte aktif rol + `left_at IS NULL` kontrolü yaptığı için ayrılan üye çalışma alanı, girdi, profil, logo ve teslim uçlarında anında `404` alır. `guard_team_member` trigger'ı kapanmış üyelik geçmişinin değiştirilmesini `23514` ile engeller. *Test:* `TestKabul12AyrilanUyeninYetkileriAnindaKapanirVeGecmisKorunur`, `TestJamTeslimYetkiIzolasyonuAyrilanUyeVeKaliciSayfa`.
- **Efektif son tarih ve teslim trigger'ı (Kabul 13):** `Jam.EffectiveSubmissionDeadline` (`uygulama/services/jam_girdi.go`) ve `guard_game_version` trigger'ı (`faz4b_jam_teslim.go`) `GREATEST(submission_closes_at, MAX(jam_extensions.extended_until))` değerini `events FOR SHARE` kilidi altında hesaplar. Süre dolunca uygulama `403`, DB trigger'ı doğrudan SQL denemelerini `23514` ile reddeder; uzatma varsa uzatma penceresi kabul edilir. *Test:* `TestKabul13SureSonrasiTeslimEngellenirVeUzatmaKabulEdilir`.
- **Teslim edilmiş sürüm ve dosyaları değişmez:** `guard_game_version` (`submitted_at IS NOT NULL` sonrası yalnız `is_jury_submission` değişimine izin verir) ve `guard_game_version_asset` (`faz4b_jam_teslim.go`) teslim edilmiş sürümün alanlarının ve dosya bağlantılarının değiştirilmesini/silinmesini `23514` ile engeller. *Test:* `TestKabul13SureSonrasiTeslimEngellenirVeUzatmaKabulEdilir`.
- **Tek jüri sürümü ve son tarih sonrası organizatör yetkisi:** `game_versions_jury_idx` (`UNIQUE (game_id) WHERE is_jury_submission`) oyun başına tek jüri sürümü garantiler. `SelectJuryVersionByTeam` son tarihten sonra `403` döner; `SelectJuryVersionByOrganizer` ise gerekçe zorunluluğu + `auditScoped` kaydıyla değiştirebilir (değerlendirme başlamış veya ödül açıklanmışsa `selectJuryVersionTx` ikisini de engeller). *Test:* `TestJuriSurumuTekOlurVeSureSonrasiYalnizOrganizatorGerekceyleDegistirir`.
- **HTML5 izolasyonu (Kabul 23):**
  - `extractHTML5Zip` (`uygulama/services/jam_html5.go`): `CleanHTML5Path` ile zip-slip (`..`), mutlak yol, `\`, `:` ve kontrol karakterlerini; sembolik bağları; `allowedHTML5Extensions` dışı uzantıları; `index.html` yokluğunu; `MaxHTML5FileCount = 500` dosya ve `MaxHTML5UnpackedBytes = 60 MB` (`uygulama/models/jam.go`) sınırlarını reddeder.
  - Çerezsiz `Bare` rota (`routes.GameSandbox` in `uygulama/routes/oyun_alani.go`, `uygulama/bootstrap/app.go`): Oturum/CSRF middleware'i olmadan çalışır, `Set-Cookie` göndermez.
  - `oyunalani.Serve` (`uygulama/handlers/oyunalani/oyunalani.go`): `Content-Security-Policy: sandbox allow-scripts allow-pointer-lock; ...` başlığında **`allow-same-origin` YOKTUR** (tarayıcı belgeyi opak `null` köken olarak çalıştırır, ana sitenin çerez/DOM/storage alanına erişemez). `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` ekler. `Cross-Origin-Resource-Policy` bilerek **gönderilmez**: sandbox belgenin kökeni opak `null` olduğu için `same-origin` değeri Chromium'da oyunun kendi `app.js` gibi alt kaynaklarını `ERR_BLOCKED_BY_RESPONSE.NotSameOrigin` ile engelliyordu. İzolasyonu CSP `sandbox`, çerezsiz rota ve `frame-ancestors` sağlar.
  - `Sayfa.tsx` (`uygulama/resources/js/pages/Oyun/Sayfa.tsx`): `<iframe sandbox="allow-scripts allow-pointer-lock" referrerPolicy="no-referrer" ...>` kullanır.
  - Yayınlanmamış sürümler `BuildPlayURL` ile `/oyun-alani-imzali/{bundle}/{token}/index.html` adresini alır. Belirteç sorgu dizesinde değil **yolda** olduğundan oyunun göreli alt kaynakları (`app.js`) aynı belirteci kendiliğinden miras alır. `token = <bitiş-unix>-<hex HMAC-SHA256(APP_KEY, "oyun-alani|" + bundle + "|" + bitiş)>`; süre `playTokenLifetime = 10 * time.Minute`, saat `date.Now` (testte sahte saat). `validPlayToken` imzayı `hmac.Equal` ile sabit sürede karşılaştırır, `APP_PREVIOUS_KEYS` ile üretilmişleri de kabul eder; belirteç pakete bağlıdır, başka pakette geçersizdir. İmzasız, kurcalanmış veya süresi dolmuş istek `403` döner. Yayınlanmış oyunlar belirteçsiz `/oyun-alani/{bundle}/{path...}` adresinden sunulur. *Test:* `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim`, `TestJamJuriAtamaCikarCatismasiVeImzaliOynatici`.
- **Başka jürinin puanı (Kabul 14):** `resolveJuryReview` ve `SaveJuryReview` (`uygulama/services/jam_juri_degerlendirme.go`) yalnız aktif `judge` ataması olan ve `item.ID` sahipliği (`owned`) eşleşen satırları kabul eder; handler (`JuryReviewStore` in `uygulama/handlers/jam/juri.go`) başka `judge_user_id` veya yabancı `score_id` için `404` döner. Taslaklar diğer jürilere ve organizatöre gösterilmez. *Test:* `TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler`.
- **Hatalı ağırlıklar (Kabul 15):** `PublishJuryCriteria` ve `activateJuryVersion` (`uygulama/services/jam_juri.go`) tek transaction içinde `min < max` ve `sum(weight) = 100` şartını doğrular; hata varsa yeni sürüm ve `aktif_juri_kriter_surumu` yazılmaz, önceki sürüm korunur. `judging_criteria_append_only` DB'de geçmişi kilitler. *Test:* `TestKabul15JamJuriKriterleriHatalariAtomikReddedilir`.
- **Onaylı değerlendirme kilidi:** `SaveJuryReview` tüm kriterler puanlanmadan ve en az bir yazılı geri bildirim girilmeden onaya izin vermez; onay sonrası uygulama da, `evaluations_approved_guard` trigger'ı (`WHEN OLD.status = 'approved'`) da `UPDATE`/`DELETE` işlemlerini `23514` ile reddeder. *Test:* `TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler`.
- **Çıkar çatışması:** `AssignJuries` (`uygulama/services/jam_juri.go`) ve `eligibleJurySQL` (`uygulama/services/jam_juri_degerlendirme.go`) bir jüriyi geçmişte veya şu anda `team_members` içinde bulunduğu takımın oyununa atamaz ve erişim sorgularında da aynı kontrolü yineler. *Test:* `TestJamJuriAtamaCikarCatismasiVeImzaliOynatici`.
- **Nihai puan formülü ve eşitlik kuralları:** `jamRankingSQL` (`uygulama/services/jam_sonuclar.go`) her jüri için kriter puanını `(score - min_score) / (max_score - min_score) * weight` ile normalize edip toplar, ardından jürilerin toplam puan ortalamasını (`round(avg(total), 4)`) alır. Eşitlikte `esitlik_kurallari` ayarı (varsayılan `["en_yuksek_medyan","erken_teslim"]`; ayrıca `en_cok_onayli_juri` desteklenir) ve son çare `game_id ASC` uygulanır. *Test:* `TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama`.
- **Eksik değerlendirmeli oyun neden sıralanmaz:** `complete` CTE'sinde `WHERE s.approved = a.assigned` şartı vardır; tüm atanmış jürilerin onaylı puanı tamamlanmadan adil karşılaştırma yapılamayacağı için oyun `Placement = nil`, `FinalScore = nil` ile sıralama dışında bırakılır. *Test:* `TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama`.
- **Sonuçlar `results_publish_at` öncesi kapalı:** `PublicResults`, `PublicJamLinks` ve `TeamJuryFeedback` (`uygulama/services/jam_sonuclar.go`) `results_publish_at <= date.Now(ctx)` koşulunu arar; öncesinde kamusal sonuç `404` döner, takım geri bildirimleri gizlenir. *Test:* `TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama`.
- **Halk oyu tekilliği ve eş zamanlılık (Kabul 24):** `public_votes_event_voter_key` (`UNIQUE (event_id, voter_user_id)`) + `CastPublicVote` içindeki `INSERT ... ON CONFLICT (event_id, voter_user_id) DO NOTHING` (`uygulama/services/jam_halk_oyu.go`) yarışan iki istekten yalnız birinin `RowsAffected() == 1` ile yazılmasını sağlar. `TestKabul24JamEsZamanliIkiHalkOyundanBiriKaydedilir` (`jam_oy_eszamanli_test.go`) iki bağımsız PostgreSQL bağlantı havuzu ve geçici ayrı şema açarak gerçek eş zamanlı kilit yarışını doğrular. *Test:* `TestJamHalkOyuYetkisiTekillikVeGecmisKoruma`, `TestKabul24JamEsZamanliIkiHalkOyundanBiriKaydedilir`.

---

## 4. Şartname Eşlemesi (`docs/gereksinimler-ozet.md`)

| Madde / Kabul | Karşılayan Kod | Doğrulayan Test (`uygulama/tests/feature/`) |
|---|---|---|
| **§09** Yaratıcı girdiler (tür/süre/gizlilik) | `services/jam_girdi.go`, `handlers/jam/jam.go` | `TestYaraticiGirdiSonTarihRenkVeGorunurlukKurallari` |
| **§10** Takım oluşturma, ön izleme, manuel değişim | `services/jam_takim.go`, `handlers/etkinlik/jam.go` | `TestTakimOnizlemeTohumTekrarlanabilirligiVeUygulama`, `TestManuelTasimaVeSureUzatmaGerekceKurallari`, `TestJamYetkiMatrisiVeEtkinlikIzolasyonu` |
| **§11** Tema, süre uzatma, görev/devlog/destek/izleme | `services/jam_girdi.go`, `services/jam_calisma.go` | `TestDestekTalebiAkisiVeTakimIzolasyonu`, `TestGitHubDepoVeVideoBaglantisiGuvenligi` |
| **§12** Oyun sürümü, teslim, jüri sürümü, yayın/HTML5 | `services/jam_oyun.go`, `services/jam_html5.go`, `handlers/oyunalani/oyunalani.go` | `TestJuriSurumuTekOlurVeSureSonrasiYalnizOrganizatorGerekceyleDegistirir`, `TestJamTeslimYetkiIzolasyonuAyrilanUyeVeKaliciSayfa` |
| **§13** Jüri kriteri, atama, değerlendirme, sonuç, halk oyu | `services/jam_juri.go`, `jam_juri_degerlendirme.go`, `jam_juri_izleme.go`, `jam_sonuclar.go`, `jam_halk_oyu.go` | `TestJamJuriAyarDegerleriVeEtkinSurumDogrulanir`, `TestJamJuriAtamaCikarCatismasiVeImzaliOynatici`, `TestJamJuriSurumuVeHatirlatmaTekilligi`, `TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama`, `TestJamHalkOyuYetkisiTekillikVeGecmisKoruma` |
| **Kabul 10** Yetersiz kategoride takım üretilmez | `services/jam_takim.go` (`buildBalancedTeams`) | `TestKabul10YetersizTasarimcidaTutarsizTakimUretilmez` |
| **Kabul 11** Tema erken okunamaz | `services/jam_girdi.go` (`RevealedTheme`), `handlers/etkinlik/jam.go` | `TestKabul11TemaErkenOkunamazVeSaatGelinceAcilir` |
| **Kabul 12** Ayrılan üyenin yetkileri anında kapanır | `services/jam_takim.go` (`withdrawParticipantTx`), `faz4a_jam.go` | `TestKabul12AyrilanUyeninYetkileriAnindaKapanirVeGecmisKorunur` |
| **Kabul 13** Süre sonrası teslim engeli & uzatma | `services/jam_oyun.go`, `faz4b_jam_teslim.go` (`guard_game_version`) | `TestKabul13SureSonrasiTeslimEngellenirVeUzatmaKabulEdilir` |
| **Kabul 14** Başka jürinin puanı değiştirilemez | `services/jam_juri_degerlendirme.go`, `handlers/jam/juri.go`, `faz4c_jam_juri.go` | `TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler` |
| **Kabul 15** Hatalı ağırlıklar atomik reddedilir | `services/jam_juri.go` (`PublishJuryCriteria`, `activateJuryVersion`) | `TestKabul15JamJuriKriterleriHatalariAtomikReddedilir` |
| **Kabul 23** HTML5 oyun izolasyonu & zip güvenliği | `services/jam_html5.go`, `handlers/oyunalani/oyunalani.go`, `routes/oyun_alani.go`, `Sayfa.tsx` | `TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim` |
| **Kabul 24** Eş zamanlı halk oyları tutarlı kalır | `services/jam_halk_oyu.go`, `faz4c_jam_juri.go` (`public_votes_event_voter_key`) | `TestKabul24JamEsZamanliIkiHalkOyundanBiriKaydedilir` |

---

## 5. Hocanın Sorabileceği 12 Soru ve Kısa Cevapları

1. **Oyun JavaScript'i kullanıcının oturum çerezini çalabilir mi?**
   Hayır. `oyunalani.Serve` `Bare` rotada çalıştığı için oturum/CSRF çerezi almaz (`Set-Cookie` yok), `Content-Security-Policy: sandbox allow-scripts allow-pointer-lock` içinde `allow-same-origin` bulunmadığından oyun opak (`null`) kökende çalışır ve ana sitenin çerez/DOM'una erişemez.
2. **Zip içine `../../evil.js` veya `/etc/passwd` koyarsam ne olur?**
   `extractHTML5Zip` içindeki `CleanHTML5Path` (`uygulama/services/jam_html5.go`) `..`, mutlak yol `/`, ters bölü `\`, `:` ve sembolik bağları yükleme aşamasında reddeder.
3. **Son tarihten bir saniye sonra teslim etsem ne olur?**
   `Jam.SubmitGameVersion` `date.Now(tx) < EffectiveSubmissionDeadline` kontrolünden geçemez ve `403` döner; doğrudan SQL ile denenirse `guard_game_version` trigger'ı `23514` fırlatır.
4. **Organizatör süreyi uzatırsa teslim açılır mı?**
   Evet. `ExtendDeadline` `jam_extensions` tablosuna kayıt ekler; hem `EffectiveSubmissionDeadline` hem de `guard_game_version` trigger'ı `GREATEST(submission_closes_at, MAX(extended_until))` kullandığı için yeni süre içinde teslim kabul edilir.
5. **Bir jüri diğerinin puanını değiştirebilir veya taslağını görebilir mi?**
   Hayır. `JuryReview` ve `SaveJuryReview` yalnız `judge_user_id = current_user` satırlarını sorgular ve `owned` haritasıyla sahiplenilmemiş `score_id` gönderimlerini `404` ile reddeder.
6. **Jüri puanını onayladıktan sonra fikrini değiştirirse ne olur?**
   Onay sonrası `SaveJuryReview` hata döner ve `evaluations_approved_guard` trigger'ı DB düzeyinde `UPDATE`/`DELETE` işlemlerini `23514` ile engeller.
7. **İki oyun aynı nihai puanı alırsa kazanan nasıl seçilir?**
   `jamRankingSQL` `esitlik_kurallari` ayarındaki sırayı uygular (varsayılan: `en_yuksek_medyan`, ardından `erken_teslim`; ayrıca `en_cok_onayli_juri` seçilebilir). Hâlâ eşitse `game_id ASC` belirler.
8. **Aynı kişi iki tarayıcı sekmesinden aynı anda farklı oyunlara halk oyu verirse ne olur?**
   `public_votes_event_voter_key` (`UNIQUE (event_id, voter_user_id)`) ve `INSERT ... ON CONFLICT (event_id, voter_user_id) DO NOTHING` sayesinde yalnız ilk tamamlanan istek yazılır, diğeri `RowsAffected() == 0` görür ve "Bu etkinlikte zaten oy verdiniz" hatası alır.
9. **Tema saatinden önce API veya Inertia props üzerinden tema okunabilir mi?**
   Hayır. `Jam.RevealedTheme` sorgusu `WHERE event_id = ? AND reveal_at <= ?` ile satırı DB'den hiç çekmez; tema metni `audit_logs` tablosuna da yazılmaz.
10. **Takım üretimini aynı tohumla tekrar çalıştırırsam aynı takımlar çıkar mı?**
    Evet. Katılımcılar `UserID` ile sıralanıp `sha256(seed)` tabanlı deterministik PCG üreteciyle karıştırıldığı için katılımcı listesi değişmediği sürece aynı tohum birebir aynı dağılımı üretir.
11. **Kendi takımının oyununa halk oyu verilebilir mi?**
    Hayır. `PublicVoteAccess` `team_members` üzerinden `own_game` kontrolü yapar ve kendi takımının oyununa oy verilmesini reddeder.
12. **Bir jüri eski takım arkadaşlarının oyununu puanlayabilir mi?**
    Hayır. `AssignJuries` ve `eligibleJurySQL` `team_members` tablosunda `left_at` gözetmeksizin geçmiş veya güncel üyeliği olan kişiyi o takımın oyununa jüri olarak kabul etmez.

---

## 6. Canlı Kod Değişikliği Provası

1. **"İmzalı oyun erişim süresini 10 dk'dan 5 dk'ya indir":**
   `uygulama/handlers/oyunalani/oyunalani.go` → `playTokenLifetime = 10 * time.Minute` sabitini `5 * time.Minute` yap. Test: `go test ./tests/feature -run TestKabul23` (test 11 dk ileri sardığı için yine `403` bekler; 5 dk sınırını göstermek için `env.c.Travel` değeri `6 * time.Minute` yapılabilir).
2. **"HTML5 izinli uzantılara `.glb` ekle":**
   `uygulama/services/jam_html5.go` → `allowedHTML5Extensions` haritasına `".glb": "model/gltf-binary",` satırını ekle. Test: `go test ./tests/feature -run TestKabul23`.
3. **"HTML5 en fazla dosya sayısını 500'den 300'e indir":**
   `uygulama/models/jam.go` → `MaxHTML5FileCount = 300` yap (`extractHTML5Zip` hata mesajı bu sabiti dinamik kullanır). Test: `go test ./tests/feature -run TestKabul23` (testteki `501` döngüsü `301` olarak güncellenebilir).
4. **"Varsayılan eşitlik kurallarına `en_cok_onayli_juri`'yi ilk sıraya koy":**
   `uygulama/services/jam_sonuclar.go` → `loadJamResultSettings` içindeki `'["en_yuksek_medyan","erken_teslim"]'` varsayılanını `'["en_cok_onayli_juri","en_yuksek_medyan","erken_teslim"]'` yap. Test: `go test ./tests/feature -run TestJamNihaiPuan`.
5. **"Halk oyunu yalnız katılımcılara aç (`visitor` çıkar)":**
   `uygulama/services/jam_halk_oyu.go` → `PublicVoteAccess` sorgusundaki `m.role IN ('participant', 'visitor')` koşulunu `m.role = 'participant'` yap. Test: `go test ./tests/feature -run TestJamHalkOyu`.
6. **"Devlog karakter sınırını 5000'den 2000'e indir (uygulama + DB)":**
   `uygulama/services/jam_calisma.go` → `CreateDevlog` içinde `len([]rune(body)) > 2000` yap ve hata mesajını güncelle; DB düzeyinde de zorunlu kılmak için `devlogs` tablosuna `CHECK (char_length(body) <= 2000)` ekleyen yeni migrasyon yazıp `laravel migrate` çalıştır. Test: `go test ./tests/feature -run TestJamTeslimYetkiIzolasyonu`.

*(Tüm paketleri doğrulamak için: `go test ./...`)*

---

## 7. Bilinen Sınırlar

- **Aynı alan adı fallback'i:** `GAME_SANDBOX_HOST` ortam değişkeni tanımlanmazsa `routes.GameSandbox` (`uygulama/routes/oyun_alani.go`) oyunları ana alan adı üzerinden sunar; bu durumda izolasyon `Bare` rota (çerezsiz) + CSP `sandbox` (`allow-same-origin` olmadan opak köken) katmanına dayanır.
- **Çoklu hesapla halk oyu riski:** `CastPublicVote` (`uygulama/services/jam_halk_oyu.go`) kullanıcı başına tek oy kısıtını (`public_votes_event_voter_key`) ve `ThrottlePerMinute(10)` hız sınırını uygular; yeni hesap açarak oy verme riski etkinlikte aktif `participant` veya `visitor` üyeliği şartıyla sınırlandırılmıştır.
- **Kriter ağırlık toplamı kontrolü:** Kriter ağırlıklarının toplamının tam olarak `100` olması `activateJuryVersion` (`uygulama/services/jam_juri.go`) tarafından uygulama transaction'ında doğrulanır; `judging_criteria` tablosunda satırlar arası toplamı zorlayan ayrı bir DB constraint/trigger yoktur.
- **Sonuçların yeniden hesaplanması:** `results_publish_at` gelmeden organizatör `CalculateResults` (`uygulama/services/jam_sonuclar.go`) çağrısını birden fazla kez çalıştırabilir; her çağrıda `awards` satırları silinip yeniden üretilir (`results_publish_at` sonrasında `verifyJamJuryOpen` ile kilitlenir).
