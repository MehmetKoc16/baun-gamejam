# Faz 5 Savunma Notu — Sosyal Alan, Belgeler, Bildirim, Bütçe, Arşiv ve İstatistik

Bu not, Faz 5 kod tabanını hocaya anlatmak ve canlı kod değişikliği sorularına hazırlanmak içindir. Tüm yollar repo köküne göre verilmiştir; tablo, kısıt, indeks ve trigger adları migrasyon dosyalarından (`uygulama/database/migrations/faz5a_sosyal.go`, `faz5b_belge_bildirim.go`, `faz5c_butce_arsiv.go`, `faz5d_posta_atlandi.go`) doğrulanmıştır.

---

## 1. Akış Özeti

1. **Medya paylaşımı:** Etkinliğin aktif üyesi `/etkinlikler/{slug}/duvar` üzerinden fotoğraf (JPEG/PNG) veya bağlantı paylaşır (`sosyal.PostStore` → `Sosyal.CreatePost` in `uygulama/services/sosyal.go`). Görsel `gorseliIsle` (`uygulama/services/sosyal_gorsel.go`) ile imza, boyut ve piksel sınırından geçer, yeniden kodlanır (EXIF/GPS silinir, yön uygulanır) ve küçük resmi üretilir. Kişi başı günlük sınır (`medya_gunluk_sinir`) ve ön onay (`medya_on_onay`) etkinlik ayarıdır.
2. **Moderasyon:** Organizatör `/yonetim/etkinlikler/{event}/medya` panelinden paylaşımı onaylar, gerekçeyle reddeder veya kaldırır (`etkinlik.MediaModerate` → `Sosyal.Moderate`), şikâyetleri sonuçlandırır (`ResolveReport`), yorum gizler (`HideComment`) ve albüm oluşturur (`CreateAlbum`, `AddAlbumItem`). Her durum değişikliğini `log_media_moderation` trigger'ı `media_moderation_events` tablosuna yazar.
3. **Canlı duvar, beğeni, yorum, şikâyet:** Onaylı paylaşımlar duvarda görünür (`Sosyal.Wall`, `WallPosts`); beğeni (`ToggleLike`), yorum (`AddComment`), şikâyet (`ReportPost`) ve kendi etiketini kaldırma (`RemoveOwnTag`) üyelere açıktır. Değişiklikte `events.MedyaDuvariGuncellendi` (`uygulama/events/sosyal.go`) yalnız etkinlik kimliğiyle "yenile" sinyali yayınlar; Reverb yoksa istemci (`uygulama/resources/js/pages/Sosyal/Duvar.tsx`, `pollInterval = 15000`) `/duvar/surum` ucunu ETag ile yoklar (`Sosyal.WallVersion`).
4. **Sertifika şablonu ve üretimi:** Organizatör `/sertifikalar` ekranından tür bazlı sürümlü şablon kaydeder (`etkinlik.CertificateTemplateStore` → `Sertifika.SaveTemplate`) ve üretim ister (`CertificateIssueStore` → `Sertifika.QueueIssue`). `IssueCertificates` işi `Sertifika.ProcessBatch` ile uygunluğu (`eligibleRecipients`) mevcut yoklama, takım teslimi, eğitim, jüri ve ödül verisinden hesaplar ve belgeleri yazar (`uygulama/services/sertifika.go`).
5. **Doğrulama, indirme, iptal:** Herkes `/sertifika-dogrula/{no}` ile belgeyi doğrular (`sertifika.VerifyShow` → `Sertifika.Verify`, maskeli ad); sahibi `/sertifikalarim/{id}/pdf` ile indirir (`Sertifika.OwnPDF`, PDF: `uygulama/services/sertifika_pdf.go`, QR doğrulama adresini taşır). Organizatör veya sistem yöneticisi gerekçeyle iptal eder (`CertificateRevoke` → `Sertifika.Revoke`).
6. **Duyuru ve bildirim:** Organizatör rol hedefli, isteğe bağlı e-postalı ve planlı duyuru yapar (`etkinlik.AnnouncementStore` → `Bildirim.CreateAnnouncement`); planlı duyurular zamanlayıcıyla dağıtılır (`commands.PublishDueAnnouncements` → `Bildirim.PublishDueAnnouncements`). Kullanıcı `/bildirimler` sayfasında okur (`Bildirim.Mine`, `MarkRead`, `MarkAllRead`).
7. **E-posta şablonları ve hatırlatmalar:** Organizatör `/eposta-sablonlari` üzerinden izin listeli yer tutucularla şablon kaydeder (`Bildirim.SaveMailTemplate` in `uygulama/services/eposta_sablon.go`). Zamanlayıcı beş dakikada bir eğitim/teslim/kabul hatırlatmalarını kuyruğa alır (`commands.QueueReminders` → `Bildirim.QueueReminders`); gönderim anında konu yeniden denetlenir (`Bildirim.ProcessNotificationMail`), geçersizse ileti `skipped` olur.
8. **Sponsor ve bütçe:** Organizatör `/sponsorlar`, `/butce/kalemler`, `/butce/kayitlar` üzerinden sponsor (`Butce.SaveSponsor`), bütçe kalemi (`SaveBudgetLine`), gelir/gider kaydı (`CreateEntry`), gerekçeli düzeltme (`AddCorrection`) ve gizli makbuz (`AddReceipt`) girer; `/butce/disa-aktar` CSV/XLSX/PDF üretir (`Butce.Export` → `raporuYaz` in `uygulama/services/disa_aktarim.go`).
9. **Envanter ve görevler:** `/envanter` stok hareketi (`Envanter.AddMovement`), zimmet (`Assign`) ve iade (`Return`); `/gorevler` organizatör görev panosu (`Gorev.Create`, `Gorev.Update` in `uygulama/services/organizator_gorev.go`).
10. **Görsel tema:** `/gorunum` ekranında renk, yazı tipi, düzen ve görseller sürüm olarak kaydedilir (`etkinlik.VisualThemeStore` → `GorselTema.Save`); kontrast yetersizse reddedilir (`validateVisualTheme`, `contrastRatio`).
11. **Arşivleme:** Etkinlik `published → archived` geçişinde (`Etkinlik.Transition` in `uygulama/services/etkinlik.go`) aynı transaction içinde `writeArchiveSnapshot` (`uygulama/services/arsiv.go`) izin listeli anlık görüntüyü ve o anki tema sürümünü `event_archives` tablosuna yazar. Kamu `/arsiv` (yıl/ad araması, `Arsiv.List`) ve `/arsiv/{slug}` (`Arsiv.Show`) sayfalarını görür.
12. **İstatistik:** Etkinlik bazlı `/istatistik` (`Istatistik.Event`, filtreli, dışa aktarımlı) ve yıllar arası `/yonetim/istatistik` (`Istatistik.Yearly`) raporları; grafikler bağımlılıksız SVG (`uygulama/resources/js/components/Grafik.tsx`), veri aynı zamanda tablo olarak gösterilir.

---

## 2. Veri Modeli (Faz 5 Tabloları)

| Tablo | Amaç | Önemli Kısıtlar, İndeksler ve Trigger'lar |
|---|---|---|
| `media_posts` | Fotoğraf/bağlantı paylaşımı | `kind IN ('image','link')` + `media_posts_kind_shape` (görselde dosya/boyut, bağlantıda `https://` URL), `status IN ('pending','approved','rejected','removed')`, `media_posts_reason_required` (ret/kaldırmada gerekçe), `media_posts_moderator_check`, `(event_id, team_id)` / `(event_id, image_file_id)` bileşik FK, `media_posts_wall_idx`; `media_posts_guard` (`guard_media_post`: içerik değişmez, silinmez, yalnız `pending→approved/rejected` ve `approved→removed`, yalnız yayındaki etkinlik), `media_posts_history` (`log_media_moderation`), `no_truncate` (`faz5a_sosyal.go`) |
| `media_moderation_events` | Moderasyon geçmişi | Trigger yazar; `media_moderation_events_append_only` + `no_truncate` (`reject_history_change`) |
| `media_person_tags` | Kişi etiketi | `PRIMARY KEY (post_id, user_id)`, `media_person_tags_member_guard` (yalnız etkinliğin aktif üyesi) |
| `media_albums` / `media_album_items` | Albümler | `media_albums_title_unique` (`(event_id, lower(btrim(title)))`), `media_album_items_approved_guard` (yalnız onaylı paylaşım) |
| `media_likes` / `media_comments` / `media_reports` | Beğeni, yorum, şikâyet | Beğeni `PRIMARY KEY (post_id, user_id)`; yorum `media_comments_guard` (silinmez, bir kez gerekçeyle gizlenir); şikâyet `UNIQUE (post_id, reporter_user_id)`, `media_reports_guard` (bir kez sonuçlanır), `media_reports_open_idx`; hepsinde `*_event_open` (`guard_social_event_open`: yalnız yayındaki etkinlik) |
| `certificate_templates` | Sürümlü belge şablonu | `UNIQUE (event_id, kind, version_no)`, `certificate_templates_append_only`, `no_truncate` (`faz5b_belge_bildirim.go`) |
| `certificate_batches` | Üretim işleri | `status IN ('queued','completed','failed')`, `certificate_batches_queued_unique` (`(event_id, kind) WHERE status = 'queued'`) |
| `certificates` | Düzenlenen belgeler | `certificate_no UNIQUE` + `certificates_no_format` (`^BGJ(-[0-9A-HJKMNP-TV-Z]{4}){5}$`), `certificates_recipient_unique` (`(event_id, kind, recipient_user_id, award_key)`), `certificates_award_key_check`, `certificates_revoked_check`; `certificates_guard` (`guard_certificate`: insert'te yayın + türe uygun aktif rol, silme yok, yalnız tek `geçerli→iptal` güncellemesi), `certificates_history` (`log_certificate_event`) |
| `certificate_events` | Belge geçmişi | `action IN ('duzenlendi','iptal_edildi')`, append-only + `no_truncate` |
| `announcements` | Duyurular | `target_roles` dizi CHECK (1–5 rol, izin listesi), `announcements_due_idx` (`WHERE published_at IS NULL`), `announcements_guard` (içerik değişmez, bir kez yayınlanır) |
| `notifications` | Uygulama içi bildirim | `notifications_dedupe_unique` (`(user_id, dedupe_key)`), `notifications_link_check` (yalnız `/` ile başlayan site içi yol), `notifications_unread_idx`, `notifications_guard` (yalnız `read_at` bir kez yazılır) |
| `mail_templates` | Sürümlü e-posta şablonu | `UNIQUE (event_id, kind, version_no)`, konu tek satır CHECK (`subject !~ '[\r\n]'`), `mail_templates_default_check`, append-only |
| `mail_deliveries` (genişletme) | E-posta outbox | `announcement_id` + `mail_deliveries_announcement_fk`, yeni `kind`'lar, `mail_deliveries_target_check`; `mail_deliveries_announcement_unique`, `mail_deliveries_training_reminder_unique` (`(training_id, schedule_version, recipient_user_id)`), `mail_deliveries_submission_reminder_unique` (kısmi unique); **kapanışta** `mail_deliveries_status_check` içine `'skipped'`, `mail_deliveries_skipped_check` (`skipped` ise gerekçe zorunlu, yeniden deneme zamanı boş) (`faz5d_posta_atlandi.go`) |
| `event_visual_themes` | Sürümlü görsel tema | `UNIQUE (event_id, version_no)`, renk `^#[0-9a-f]{6}$`, `font_family`/`layout` izin listesi, görseller yalnız `public`; `event_visual_themes_append_only`, `event_visual_themes_archived_guard` (`faz5c_butce_arsiv.go`) |
| `event_archives` | Arşiv anlık görüntüsü | `event_id PRIMARY KEY`, `(event_id, visual_theme_id)` FK, `event_archives_personal_data_check` (`email`, `university_email`, `phone`, `student_number`, `contact_*`, `grade_average`, `transcript_file_id` anahtarlarını `jsonb_path_exists` ile reddeder), `event_archives_guard` (yalnız arşivlenmiş etkinlik için bir kez INSERT) |
| `sponsors` | Sponsorlar | `UNIQUE (event_id, name)`, `level`/`support_type` izin listesi, `website_url` yalnız `https://`, logo yalnız `public` dosya (bileşik FK), `sponsors_archived_guard` |
| `budget_lines` | Bütçe kalemi | `UNIQUE (event_id, kind, title)`, `planned_amount numeric(14,2) >= 0`, para birimi `^[A-Z]{3}$`, `budget_lines_guard` (silinmez, tür/para birimi değişmez) |
| `finance_entries` | Gelir/gider | `amount numeric(14,2) > 0`, `(event_id, budget_line_id, kind, currency)` FK (kalemle tür/para birimi uyumu), `finance_entries_sponsor_kind_check` (sponsor yalnız gelirde), `finance_entries_append_only`, `no_truncate` |
| `finance_entry_corrections` | Gerekçeli düzeltme | `amount_delta <> 0`, gerekçe zorunlu, `finance_entry_corrections_net_guard` (`guard_finance_correction`: kaydı `FOR UPDATE` kilitler, net < 0 ise reddeder), append-only |
| `finance_entry_receipts` | Makbuz dosyası | `file_visibility = 'private'` + `(event_id, file_id, file_visibility)` FK, `UNIQUE (file_id)`, append-only |
| `finance_entry_totals` (VIEW) | Net tutar | `amount + sum(amount_delta)`, düzeltme sayısı |
| `inventory_items` | Ekipman | `inventory_items_stock_check` (`0 <= available_quantity <= total_quantity`), `inventory_items_guard` (silinmez; miktar yalnız `pg_trigger_depth() >= 2` iken, yani hareket trigger'ından değişir) |
| `inventory_assignments` | Zimmet | `num_nonnulls(assignee_user_id, assignee_team_id) = 1`, `inventory_assignments_open_idx`, `inventory_assignments_guard` (aktif üye/takım, silinmez, bir kez iade), `inventory_assignments_history` |
| `inventory_movements` | Stok hareketi | `kind IN ('stok_giris','stok_cikis','zimmet','iade')`, çıkışta gerekçe zorunlu, `inventory_movements_apply` (`apply_inventory_movement`: tek `UPDATE`), append-only |
| `organizer_tasks` / `organizer_task_events` | Görev panosu ve geçmişi | `status IN ('acik','devam','tamamlandi','iptal')`, `organizer_tasks_completed_check`, `organizer_tasks_guard` (silinmez, sorumlu yalnız aktif organizatör), `organizer_tasks_history` → append-only geçmiş |
| (29 eski tablo) | Arşiv koruması | `guard_event_not_archived` döngüyle `event_memberships`, `teams`, `games`, `evaluations`, `trainings`, `applications`, `payouts`, `certificate_templates` vb. 29 tabloya `*_archived_guard` olarak bağlanır |

---

## 3. Güvenlik ve Bütünlük Kararları

- **Zararlı/izinsiz medya reddedilir (Kabul 19):** `Sosyal.CreatePost` → `storeMediaImage` dosyayı `models.MaxMediaImageBytes` (8 MB) ile sınırlar; `gorseliIsle` (`uygulama/services/sosyal_gorsel.go`) uzantıya değil **imzaya** (JPEG/PNG magic bytes) bakar, `DecodeConfig` ile çözmeden önce `MaxMediaImageSide = 8000` ve `MaxMediaImagePixels = 24_000_000` sınırını uygular (decompression bomb), çözümü en fazla iki eşzamanlı işle (`gorselIslemSiniri`) sınırlar. Reddedilen deneme diske, `files` veya `media_posts` tablosuna iz bırakmaz. *Test:* `TestKabul19ZararliVeIzinsizMedyaDosyasiReddedilir`.
- **EXIF/GPS temizliği:** Görsel yalnız piksel verisinden yeniden kodlanır; EXIF, GPS, yorum ve sona eklenmiş baytlar çıktıya taşınamaz, yön bilgisi (`jpegOrientation` → `yonlendir`) uygulanır. *Test:* `TestMedyaGorselOptimizasyonuExifTemizlerVeYonuUygular`.
- **Moderasyon DB'de zorlanır:** `guard_media_post` içerik değişikliğini ve silmeyi reddeder, durum makinesini (`pending→approved/rejected`, `approved→removed`) uygular; gerekçe ve moderatör CHECK ile zorunludur; geçmiş trigger'la yazılır ve değiştirilemez. *Test:* `TestMedyaModerasyonuGerekceliRetOnayKaldirmaVeGecmis`.
- **Günlük sınır yarışa dayanıklı:** `CreatePost` kullanıcı başına `pg_advisory_xact_lock(hashtextextended('medya-paylasim:{event}:{user}'))` alır; aynı kişinin eşzamanlı yüklemeleri sıraya girer, sınır aşılamaz. Ön onay ayarla kapatılabilir (madde 20). *Test:* `TestMedyaOnOnayAyariGunlukSinirVeOrganizatorPaylasimi`.
- **Etkinlik izolasyonu:** Sosyal tablolar `(event_id, post_id)` bileşik FK kullanır; başka etkinliğin organizatörü moderasyon yapamaz, etiket yalnız etkinlik üyesine (`guard_media_person_tag`), albüme yalnız onaylı paylaşım eklenir. *Test:* `TestMedyaEtkinlikIzolasyonuEtiketVeAlbumKurallari`, `TestMedyaBegeniYorumVeUygunsuzIcerikBildirimi`.
- **Canlı duvar sızdırmaz:** `MedyaDuvariGuncellendi` yükü yalnız `etkinlik_id` taşır; üye kanalı `etkinlik.{event}.duvar` private ve `routes/channels.go` içinde yetkilendirilir; genel kanal yalnız paylaşım ve etkinlik herkese açıksa kullanılır. İstemci içeriği her zaman normal istekle yeniden çeker, yetki sunucuda yeniden denetlenir. Görsel yanıtları `X-Content-Type-Options: nosniff` ve `Content-Security-Policy: default-src 'none'; sandbox` taşır (`uygulama/handlers/sosyal/sosyal.go`). *Test:* `TestMedyaCanliDuvarIcerikTasimayanSinyalVeETag`.
- **Tahmin edilemeyen belge numarası:** `newCertificateNumber` 20 kriptografik rastgele bayttan Crockford base32 ile 100 bit üretir; DB regex CHECK biçimi zorlar; doğrulama ucu `ThrottlePerMinute(30)`, `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`, `Referrer-Policy: no-referrer` ile döner, bulunmayan/biçimsiz numara aynı `404`'ü alır. *Test:* `TestSertifikaTahminEdilenNumaraBulunamaz`.
- **İptal edilen belge geçersizdir (Kabul 22):** `Sertifika.Revoke` gerekçe ister; `guard_certificate` iptali geri almayı, içeriği değiştirmeyi ve silmeyi `23514` ile reddeder; doğrulama sayfası "iptal" gösterir ama gerekçeyi göstermez; sahibi artık PDF indiremez. *Test:* `TestKabul22IptalEdilenSertifikaGecersizdir`.
- **PDF yalnız sahibine:** `Sertifika.OwnPDF` sorgusu `recipient_user_id = current_user AND revoked_at IS NULL` ile bağlıdır; organizatör ve başka katılımcı `404` alır. Sistem yöneticisi iptal edebilir ama üretemez (`QueueIssue` → `requireEventOrganizer`). *Test:* `TestSertifikaBaskasininBelgesiIndirilemez`.
- **Uygunluk mevcut veriden hesaplanır:** Katılım belgesi `sertifika_kosullari` (`devam_esigi_yuzde`, `teslim_zorunlu`) ile; DB trigger'ı türe uygun aktif rolü olmayan kişiye belge yazılmasını reddeder. *Test:* `TestSertifikaKosulSaglamayanaBelgeUretilmez`.
- **Ödül ve jüri belgesi yalnız hak edene:** `eligibleRecipients` ödülde `results_publish_at` gelmeden boş liste döner (belge sonucu sızdırmasın), yalnız `awards` + `jam_result_snapshots` olan kazanan takımın etkin üyelerine yazar; jüride `juryCellsSQL` üzerinden en az bir onaylı ve (varsayılan `juri_tum_degerlendirmeler: true`) tüm atamaları onaylı jüriyi seçer. *Test:* `TestOdulVeJuriSertifikasiYalnizHakEdeneUretilir`.
- **E-posta şablonu enjeksiyonu:** `validatePlaceholders` yalnız tür bazlı izin listesindeki `{{...}}` adlarını kabul eder; `renderPlaceholders` tek geçişte doldurur (değer içindeki `{{...}}` yeniden genişlemez) ve HTML'de kaçışlar; konu tek satırdır (uygulama + `mail_templates` CHECK), başlık enjeksiyonu yapılamaz. *Test:* `TestEpostaSablonuYerTutucuEnjeksiyonuKacislanir`, `TestOzelSablonMevcutEpostayaUygulanir`.
- **Duyuru hedeflemesi:** `Bildirim.CreateAnnouncement` yalnız seçilen rollerde aktif üyeliği olanlara dağıtır; bildirimler `(user_id, dedupe_key)` ile idempotenttir, bildirim bağlantısı yalnız site içi yoldur (açık yönlendirme yok). *Test:* `TestDuyuruYalnizHedefRolVeEtkinligeGider`.
- **Hatırlatma tekilliği:** Kısmi unique index'ler (`mail_deliveries_training_reminder_unique`, `mail_deliveries_submission_reminder_unique`) ve `ON CONFLICT ... DO NOTHING` beş dakikalık zamanlayıcının aynı hatırlatmayı tekrar üretmesini DB düzeyinde engeller. *Test:* `TestHatirlatmalarTekrarlanmaz`.
- **Geçersizleşen hatırlatma `skipped` olur (kapanış düzeltmesi):** Önceden eğitim iptal edilince veya takım teslim edince ileti gönderilmiyordu ama satır sonsuza dek `queued` kalıyordu. Artık `skipMailDelivery` (`uygulama/services/bildirim.go`) satırı gerekçeyle `skipped` durumuna alır: eğitim iptal/ertelendi/başladı, alıcı teslim etti veya takımda değil, teslim süresi doldu, alıcı pasif veya etkinlik yayında değil; aynı kural jüri hatırlatmasında (`SendJuryReminderMail`, tüm değerlendirmeler onaylıysa) ve kabul hatırlatmasında (`Kabul.ProcessMailDelivery`, davet artık `pending` değilse) uygulanır. `RetryDueMailDeliveries` yalnız `failed` satırları aldığı için `skipped` yeniden denenmez. *Test:* `TestGecersizlesenHatirlatmaAtlanirVeKuyruktaKalmaz`, `TestJamJuriSurumuVeHatirlatmaTekilligi`, `TestKabulKatilimOnayiReddiSahiplikVeSureKontrolu`.
- **Mali veri yalnız etkinlik organizatörüne:** `lockFinanceEvent` → `lockEventForOrganizer` → `requireEventOrganizer` (`models.EventOrganizerOnly`); sistem yöneticisi ve başka etkinliğin organizatörü bütçe, makbuz ve dışa aktarımı göremez (`404`). Makbuz indirme denetim kaydına (`makbuz_indirildi`) yazılır. *Test:* `TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik`.
- **Para kayıtları değişmez:** Tutarlar `numeric(14,2)` ve uygulamada ondalık metin (`normalizeMoney`, kayan nokta yok); `finance_entries` append-only, düzeltme ayrı gerekçeli kayıt; `guard_finance_correction` kaydı kilitleyip net tutarın negatife düşmesini reddeder (eşzamanlı iki düzeltme de). *Test:* `TestButceDuzeltmesiEklemeliVeNegatifNetReddedilir`.
- **Formül enjeksiyonu:** Dışa aktarımda `=`, `+`, `-`, `@`, sekme ve CR ile başlayan metin hücreleri `sanitizeCSVCell` ile `'` önekiyle nötrlenir; sayısal sütunlar yalnız `ondalikSayi` desenine uyuyorsa sayı yazılır; xlsx (`excelize`) ve PDF geçerli dosyadır. *Test:* `TestButceDisaAktarimiFormulEnjeksiyonunuEtkisizlestirirVeGecerliDosyaUretir`.
- **Negatif stok imkânsız:** Stok yalnız `inventory_movements` üzerinden ve tek `UPDATE` (`apply_inventory_movement`) ile değişir; satır kilidi eşzamanlı hareketleri sıraya sokar, `inventory_items_stock_check` sıfırın altını geri alır; doğrudan miktar güncellemesi `pg_trigger_depth()` kontrolüyle reddedilir. *Test:* `TestEnvanterNegatifStokVeDogrudanMiktarDegisikligiReddedilir`, `TestEnvanterEsZamanliIkiZimmettenYalnizBiriSonStoguAlir` (iki bağımsız bağlantı havuzu).
- **Görev sorumlusu kısıtı:** `guard_organizer_task` sorumlunun etkinliğin aktif organizatörü olmasını zorlar, görev silinmez; her değişiklik `organizer_task_events` geçmişine yazılır. *Test:* `TestOrganizatorGorevleriYalnizEtkinlikOrganizatorlerineAtanir`.
- **Yeni tema eski etkinliği değiştirmez (Kabul 20):** Tema sürümlü ve append-only; arşiv `visual_theme_id` ile arşiv anındaki sürüme bağlanır; arşivlenmiş etkinliğe yeni tema `event_visual_themes_archived_guard` ile reddedilir, kopya etkinlik temayı yeni sürüm olarak alır (`copyVisualTheme`). *Test:* `TestKabul20YeniTemaArsivlenmisEtkinliginTemasiniDegistirmez`.
- **Arşivde kişisel veri yok ve arşiv salt okunur:** Anlık görüntü yalnız izin listeli Go yapılarından (`ArchiveSnapshot`, `ArchiveTeam` vb.) üretilir; başvurular yalnız toplam sayı (`stats.applications`) olarak girer; `event_archives_personal_data_check` kişisel veri anahtarlarını DB'de de reddeder; `guard_event_not_archived` arşivlenmiş etkinliğin 29 eski + yeni tablolarına doğrudan SQL yazımını reddeder. Kapanışta test gerçek bir başvuruyla (transkript dosyası, e-posta, öğrenci no, telefon, not ortalaması, GitHub adresi) genişletildi; hiçbiri anlık görüntüde ve `/arsiv/{slug}` HTML/props içinde yok. *Test:* `TestArsivKisiselVeriGizlerVeYazimlariReddeder`.
- **İmzalı oynatma belirteci pakete bağlı (Faz 4 tamamlayıcı):** `playTokenMAC` girdisi `"oyun-alani|" + bundle + "|" + bitiş` olduğundan A paketi için geçerli belirteç B paketinde `403` döner. *Test:* `TestImzaliOynatmaBelirteciYalnizKendiPaketindeGecerlidir`.

---

## 4. Şartname Eşlemesi (`docs/gereksinimler-ozet.md`)

| Madde / Kabul | Karşılayan Kod | Doğrulayan Test (`uygulama/tests/feature/`) |
|---|---|---|
| **§02** Görsel tema, geçmiş temalar korunur | `services/gorsel_tema.go`, `faz5c_butce_arsiv.go` (`event_visual_themes`) | `TestKabul20YeniTemaArsivlenmisEtkinliginTemasiniDegistirmez` |
| **§14** Duyuru, bildirim, okunma, e-posta şablonu, hatırlatmalar | `services/bildirim.go`, `services/eposta_sablon.go`, `commands/schedule.go` | `TestDuyuruYalnizHedefRolVeEtkinligeGider`, `TestEpostaSablonuYerTutucuEnjeksiyonuKacislanir`, `TestOzelSablonMevcutEpostayaUygulanir`, `TestHatirlatmalarTekrarlanmaz`, `TestGecersizlesenHatirlatmaAtlanirVeKuyruktaKalmaz` |
| **§15** Medya, beğeni, yorum, etiket, şikâyet, moderasyon, albüm, canlı duvar, optimizasyon | `services/sosyal.go`, `services/sosyal_gorsel.go`, `handlers/sosyal/sosyal.go`, `events/sosyal.go` | `TestMedyaGorselOptimizasyonuExifTemizlerVeYonuUygular`, `TestMedyaModerasyonuGerekceliRetOnayKaldirmaVeGecmis`, `TestMedyaOnOnayAyariGunlukSinirVeOrganizatorPaylasimi`, `TestMedyaEtkinlikIzolasyonuEtiketVeAlbumKurallari`, `TestMedyaBegeniYorumVeUygunsuzIcerikBildirimi`, `TestMedyaCanliDuvarIcerikTasimayanSinyalVeETag` |
| **§16** Sertifika türleri, şablon, PDF, koşul, numara/QR doğrulama, iptal | `services/sertifika.go`, `services/sertifika_pdf.go`, `handlers/sertifika/sertifika.go` | `TestSertifikaKosulSaglamayanaBelgeUretilmez`, `TestOdulVeJuriSertifikasiYalnizHakEdeneUretilir`, `TestSertifikaBaskasininBelgesiIndirilemez`, `TestSertifikaTahminEdilenNumaraBulunamaz` |
| **§17** Sponsor, bütçe, gelir/gider, envanter, organizatör görevleri | `services/butce.go`, `services/envanter.go`, `services/organizator_gorev.go` | `TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik`, `TestButceDuzeltmesiEklemeliVeNegatifNetReddedilir`, `TestEnvanterNegatifStokVeDogrudanMiktarDegisikligiReddedilir`, `TestEnvanterEsZamanliIkiZimmettenYalnizBiriSonStoguAlir`, `TestOrganizatorGorevleriYalnizEtkinlikOrganizatorlerineAtanir` |
| **§18** Arşiv: kendi teması, yıllara göre arama, kişisel veri yok | `services/arsiv.go`, `services/etkinlik.go` (`Transition`) | `TestKabul20YeniTemaArsivlenmisEtkinliginTemasiniDegistirmez`, `TestArsivKisiselVeriGizlerVeYazimlariReddeder` |
| **§19** Yönetim paneli raporları, grafik/tablo, Excel/CSV/PDF | `services/istatistik.go`, `services/disa_aktarim.go`, `components/Grafik.tsx` | `TestButceDisaAktarimiFormulEnjeksiyonunuEtkisizlestirirVeGecerliDosyaUretir`, `TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik` |
| **§20** Yapılandırma (sertifika koşulları, hatırlatma saatleri, medya ayarları, tema) | `validateCertificateRules`, `validateReminderHours`, `mediaSettings`, `validateVisualTheme` | `TestSertifikaKosulSaglamayanaBelgeUretilmez`, `TestHatirlatmalarTekrarlanmaz`, `TestMedyaOnOnayAyariGunlukSinirVeOrganizatorPaylasimi` |
| **Kabul 19** Zararlı/izinsiz dosya reddedilir | `services/sosyal_gorsel.go` (`gorseliIsle`), `services/sosyal.go` (`CreatePost`) | `TestKabul19ZararliVeIzinsizMedyaDosyasiReddedilir` |
| **Kabul 20** Yeni tema eskiyi etkilemez | `services/gorsel_tema.go`, `services/arsiv.go`, `faz5c_butce_arsiv.go` | `TestKabul20YeniTemaArsivlenmisEtkinliginTemasiniDegistirmez` |
| **Kabul 22** İptal edilen belge geçersizdir | `services/sertifika.go` (`Revoke`, `Verify`, `OwnPDF`), `faz5b_belge_bildirim.go` (`guard_certificate`) | `TestKabul22IptalEdilenSertifikaGecersizdir` |

---

## 5. Hocanın Sorabileceği 13 Soru ve Kısa Cevapları

1. **`.jpg` uzantılı bir HTML veya SVG dosyası yüklersem ne olur?**
   Reddedilir. `gorseliIsle` uzantıya değil dosyanın ilk baytlarına (JPEG/PNG imzası) bakar; geçse bile görsel çözülüp yeniden kodlandığı için içine gömülü betik çıktıya taşınamaz. Görsel yanıtı `nosniff` ve `sandbox` CSP ile sunulur.
2. **Fotoğraftaki GPS konumu başkalarına görünür mü?**
   Hayır. Görsel yalnız piksel verisinden yeniden kodlanır; EXIF/GPS dahil tüm üst veri düşer (`TestMedyaGorselOptimizasyonuExifTemizlerVeYonuUygular`).
3. **Küçük ama 30.000×30.000 piksel bir PNG sunucuyu çökertir mi?**
   Hayır. `DecodeConfig` yalnız başlığı okur; `MaxMediaImageSide`/`MaxMediaImagePixels` aşılırsa piksel çözülmeden reddedilir. Çözme işi de en fazla iki eşzamanlıyla sınırlıdır.
4. **Moderatör reddettiği paylaşımın izini silebilir mi?**
   Hayır. `media_posts` silinemez (`guard_media_post`), geçmişi `log_media_moderation` trigger'ı yazar ve `media_moderation_events` append-only'dir.
5. **Canlı duvar yayını, onaylanmamış bir paylaşımı dinleyen birine sızdırır mı?**
   Hayır. Yayın yalnız `etkinlik_id` taşır; istemci içeriği normal HTTP isteğiyle ister ve sunucu her istekte rolü ve paylaşım durumunu yeniden denetler.
6. **Belge numarasını tahmin ederek başkasının belgesini bulabilir miyim?**
   Pratikte hayır: 100 bit rastgelelik, dakikada 30 istek sınırı ve bulunmayan numaraya aynı `404`. Bulunsa bile sayfa yalnız maskeli adı gösterir, PDF'i yalnız sahibi indirir.
7. **İptal edilen belgeyi DB'den geri "geçerli" yapabilir miyim?**
   Hayır. `guard_certificate` yalnız tek bir `geçerli → iptal` güncellemesine izin verir; iptali geri alma, içerik değişikliği ve silme `23514` ile reddedilir (Kabul 22 testinde doğrudan SQL ile denenir).
8. **Organizatör sonuçlar açıklanmadan ödül belgesi üretirse kazanan sızar mı?**
   Hayır. `eligibleRecipients` ödül türünde `results_publish_at` öncesi boş liste döner; üretim işi `issued_count = 0` ile tamamlanır (`TestOdulVeJuriSertifikasiYalnizHakEdeneUretilir`).
9. **E-posta şablonuna `{{parola}}` ya da Go şablonu `{{.Sifre}}` yazarsam?**
   `validatePlaceholders` izin listesinde olmayan her adı ve biçimi reddeder; değerler tek geçişte yerleştirilip HTML'de kaçışlanır, kullanıcı adındaki `{{baglanti}}` bile genişlemez.
10. **Eğitim iptal edildikten sonra kuyruktaki hatırlatma yine gider mi?**
    Hayır. `ProcessNotificationMail` gönderim anında eğitimi `status = 'scheduled' AND schedule_version = ? AND starts_at > now` ile yeniden okur; bulamazsa satırı gerekçeli `skipped` durumuna alır, ileti gitmez ve yeniden denenmez.
11. **Sistem yöneticisi bir etkinliğin bütçesini görebilir mi?**
    Hayır. Mali yetki `EventOrganizerOnly`'dir; sistem yöneticisi organizatör değilse bütçe, makbuz ve dışa aktarım uçlarında `404` alır.
12. **Yanlış girilen gider kaydı nasıl düzeltilir? Silinemiyor mu?**
    Silinemez ve değiştirilemez (`finance_entries_append_only`). Gerekçeli düzeltme kaydı eklenir; `guard_finance_correction` kaydı kilitleyip net tutarın negatife düşmesini engeller, net tutar `finance_entry_totals` görünümünden okunur.
13. **İki organizatör depodaki son projektörü aynı anda zimmetlerse?**
    Yalnız biri başarılı olur. Zimmet hareketi stoğu tek `UPDATE` ile düşürür; ikinci işlem satır kilidinde bekler, güncel miktarı görür ve `inventory_items_stock_check` (`available_quantity >= 0`) işlemini geri alır (`TestEnvanterEsZamanliIkiZimmettenYalnizBiriSonStoguAlir`).

---

## 6. Canlı Kod Değişikliği Provası

1. **"Medya günlük paylaşım varsayılanını 20'den 10'a indir":**
   `uygulama/models/sosyal.go` → `DefaultMediaDailyLimit = 10` yap (`mediaSettings` ayar yoksa bu değeri kullanır). Test: `go test ./tests/feature -run TestMedyaOnOnayAyari`.
2. **"Fotoğraf boyut sınırını 8 MB'tan 5 MB'a indir":**
   `uygulama/models/sosyal.go` → `MaxMediaImageBytes = 5 * 1024 * 1024`; isteğe bağlı olarak `uygulama/routes/web.go` içindeki `/etkinlikler/{slug}/duvar` rotasının `web.Limits{Uploads: 9 << 20}` değerini `6 << 20` yap. Test: `go test ./tests/feature -run TestKabul19` (test sınırı sabitten okuduğu için kendiliğinden uyar).
3. **"Hatırlatma saatinin üst sınırını 168'den 72'ye indir":**
   `uygulama/models/belge.go` → `MaxReminderHours = 72` (`validateReminderHours` bu sabiti kullanır). Test: `go test ./tests/feature -run TestHatirlatma` (testteki `500` yine reddedilir).
4. **"Canlı duvar yoklama aralığını 15 sn'den 30 sn'ye çıkar":**
   `uygulama/resources/js/pages/Sosyal/Duvar.tsx` → `const pollInterval = 30000;`. Kontrol: `npm run types:check && npm run build`.
5. **"Varsayılan belge imzacısını değiştir":**
   `uygulama/services/sertifika.go` → `defaultCertificateSigner = "BAÜN Mühendislik Fakültesi Dekanlığı"`. Test: `go test ./tests/feature -run 'TestKabul22|TestSertifika'`.
6. **"Görsel işleme eşzamanlılığını 2'den 4'e çıkar":**
   `uygulama/services/sosyal_gorsel.go` → `var gorselIslemSiniri = make(chan struct{}, 4)`. Test: `go test ./tests/feature -run 'TestKabul19|TestMedyaGorsel'`.
7. **"Arşivde GitHub adresini DB düzeyinde de yasakla" (uygulama + DB):**
   `faz5d_posta_atlandi.go` örneğiyle yeni migrasyon yaz: `ALTER TABLE event_archives DROP CONSTRAINT event_archives_personal_data_check, ADD CONSTRAINT event_archives_personal_data_check CHECK (NOT (... OR jsonb_path_exists(snapshot, '$.**.github')))`; `uygulama/database/migrations/migrations.go` içindeki `All` listesine ekle ve `laravel migrate` çalıştır. Test: `go test ./tests/feature -run TestArsivKisisel`.

*(Tüm paketleri doğrulamak için: `go test ./...`)*

---

## 7. Bilinen Sınırlar

- **Render'da Reverb, kuyruk işçisi ve zamanlayıcı — Faz 6a'da giderildi:** `render.yaml` artık `game-jam-kuyruk` (Background Worker, `./app queue:work`), `game-jam-zamanlayici` (Cron Job, her dakika `./app schedule:run`) ve `game-jam-reverb` (`./app reverb:start`) servislerini aynı imajdan çalıştırır; ortak değişkenler ve tek `APP_KEY` `game-jam-ortak` ortam grubundadır. Böylece e-posta outbox'ı, sertifika üretim işleri, planlı duyurular, hatırlatmalar ve yeniden denemeler üretimde işler (ayrıntı: YAYIN.md A.1, FAZ6-NOTLAR.md). Kalan sınırlar: işçi ve cron Render'da ücretli örnek ister; Reverb tek örnekli ve bellek içidir, ücretsiz örnekte uyuyabilir (duvar canlı modda da 60 sn'lik yedek yoklama yapar); canlı Reverb Render üzerinde uçtan uca denenmedi, yalnız yerelde (Docker) ayağa kalkışı doğrulandı. E-posta sürücüsü varsayılan olarak hâlâ `log`.
- **`/yonetim/istatistik` yetkisize 403:** `YearlyStatsIndex` `models.ManageEvents` ile yetkilendirildiği için katılımcı `403` alır; etkinlik kapsamlı uçlar ise kaynağın varlığını gizlemek için `404` döner. Yıllık rapor yalnız kullanıcının yönettiği etkinlikleri (`Etkinlik.Managed`) içerdiğinden sızıntı yoktur, ama tutarlılık için `404`'e çevrilebilir.
- **İptal edilen belge yeniden üretilmez:** `certificates_recipient_unique` kişi/tür/ödül başına tek belgeye izin verir; yanlışlıkla iptal edilen belge için yeni numara üretilemez (bilinçli: iptal sessizce geri gelmesin). Belge tabloları arşiv korumasına bağlı değildir; arşivlenmiş etkinlikte de sahte belge iptal edilebilir.
- **`skipped` gerekçesi `last_error` sütununda:** Ayrı bir gerekçe sütunu açılmadı; `mail_deliveries_skipped_check` gerekçeyi zorunlu kılar. Arayüzde `skipped` için ayrı etiket yoktur (kabul ekranı yalnız davet e-postalarını gösterir).
- **Duyuru ve pasif alıcı:** `ProcessNotificationMail` alıcı pasifse veya etkinlik yayında değilse duyuru e-postasını da `skipped` yapar; alıcı sonradan yeniden etkinleştirilirse o duyurunun e-postası tekrar gönderilmez; uygulama içi bildirim kaydı ise yerinde kalır.
- **Doğrulanmayanlar:** Sosyal alan ve belge sayfaları için Playwright duman testi yok; `npm run check` 74 dosyada biçim uyarısı veriyor (çoğu önceki fazlardan, işlev etkisi yok); PDF'te Türkçe glifler DejaVu Sans ile üretiliyor ama görsel karşılaştırma testi yok.
