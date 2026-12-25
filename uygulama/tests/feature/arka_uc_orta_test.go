// NEDEN: Kuyruk, yoklama, bütçe, form geçmişi ve taslak dosyalarının arka uç gerilemelerini yakalar.
package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func TestKuyruguKaybolanPostaBirKezGonderilir(t *testing.T) {
	// NEDEN: İşsiz kalan eski posta yeniden kuyruğa girer, yeni posta ve ileri tarihli duyuru bekler.
	e := sertifikaOrtamiHazirla(t, "kayip-posta")
	ctx := e.c.NewBrowser().Context()
	now := date.Now(ctx)
	path := etkinlikYolu(e.evID) + "/duyurular"
	kuyruk := queuetest.New(e.c, queuetest.Only(services.SendNotificationMail{}))
	e.orgBrowser.Post(path, duyuruFormu("Yayında", "Duyuru metni", []string{models.EventParticipant}, true, "")).AssertRedirect(path)
	e.orgBrowser.Post(path, duyuruFormu("İleri tarihli", "Duyuru metni", []string{models.EventParticipant}, true,
		now.Add(time.Hour).Format(time.RFC3339))).AssertRedirect(path)
	if _, err := db.Exec(ctx, `UPDATE mail_deliveries SET created_at = ? WHERE event_id = ? AND recipient_user_id = ?`,
		now.Add(-10*time.Minute), e.evID, e.iyi.ID); err != nil {
		t.Fatal(err)
	}
	id, err := db.SelectOne[int64](ctx, `SELECT id FROM mail_deliveries WHERE event_id = ? AND recipient_user_id = ?`, e.evID, e.iyi.ID)
	if err != nil {
		t.Fatal(err)
	}
	ileriID, err := db.SelectOne[int64](ctx, `INSERT INTO mail_deliveries
		(event_id, kind, announcement_id, recipient_user_id, created_at)
		SELECT event_id, 'duyuru', id, ?, ? FROM announcements
		WHERE event_id = ? AND title = 'İleri tarihli' RETURNING id`, e.iyi.ID, now.Add(-time.Hour), e.evID)
	if err != nil {
		t.Fatal(err)
	}
	service := services.From(ctx).Kabul
	for _, want := range []int{1, 0} {
		if got, err := service.RetryDueMailDeliveries(ctx); err != nil || got != want {
			t.Fatalf("yeniden kuyruğa alınan posta: %d, beklenen: %d, hata: %v", got, want, err)
		}
	}
	kuyruk.AssertPushedTimes[services.SendNotificationMail](3)
	jobs := kuyruk.Pushed[services.SendNotificationMail]()
	if jobs[len(jobs)-1].Job.DeliveryID != id {
		t.Fatalf("yeniden gönderilen iş eski postaya ait olmalı: %d", id)
	}
	for range 2 {
		e.c.Attempt(services.SendNotificationMail{DeliveryID: id}).AssertSucceeded()
	}
	e.epostalar.AssertSentTimes[services.NotificationMail](1)
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": id, "status": models.MailStatusSent, "attempts": 1})
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"recipient_user_id": e.zayif.ID, "status": models.MailStatusQueued})
	e.c.AssertDatabaseHas("announcements", db.Values{"title": "İleri tarihli", "published_at": nil})
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": ileriID, "status": models.MailStatusQueued, "next_attempt_at": nil})
}

func TestKuyruguKaybolanSertifikaUretimiTekrarlanabilir(t *testing.T) {
	// NEDEN: İş bulunmayan belge grubu yeniden kuyruğa alınır ve aynı iş iki kez çalışsa da tek belge çıkar.
	e := sertifikaOrtamiHazirla(t, "kayip-sertifika")
	kuyruk := queuetest.New(e.c, queuetest.Only(services.IssueCertificates{}))
	ctx := e.c.NewBrowser().Context()
	now := date.Now(ctx)
	oldID, err := db.SelectOne[int64](ctx, `INSERT INTO certificate_batches (event_id, kind, requested_by, requested_at)
		VALUES (?, 'katilim', ?, ?) RETURNING id`, e.evID, e.org.ID, now.Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	newID, err := db.SelectOne[int64](ctx, `INSERT INTO certificate_batches (event_id, kind, requested_by, requested_at)
		VALUES (?, 'egitmen', ?, ?) RETURNING id`, e.evID, e.org.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		if got, err := services.From(ctx).Sertifika.RetryQueuedBatches(ctx); err != nil || got != want {
			t.Fatalf("yeniden kuyruğa alınan belge grubu: %d, beklenen: %d, hata: %v", got, want, err)
		}
	}
	kuyruk.AssertPushedTimes[services.IssueCertificates](1)
	kuyruk.AssertPushed(func(job queuetest.Job[services.IssueCertificates]) bool { return job.Job.BatchID == oldID })
	for range 2 {
		e.c.Attempt(services.IssueCertificates{BatchID: oldID}).AssertSucceeded()
	}
	e.c.AssertDatabaseCount("certificates", 1)
	e.c.AssertDatabaseHas("certificates", db.Values{"batch_id": oldID, "recipient_user_id": e.iyi.ID})
	e.c.AssertDatabaseHas("certificate_batches", db.Values{"id": oldID, "status": "completed", "issued_count": 1, "requested_at": now.Add(-10 * time.Minute)})
	e.c.AssertDatabaseHas("certificate_batches", db.Values{"id": newID, "status": "queued"})
}

func TestEgitimIptaliAcikYoklamalariVeQRIptalEder(t *testing.T) {
	// NEDEN: İptalin iki giriş noktası da açık oturumu ve QR'ı iptal eder, kapalı derslerin devam hesabı korunur.
	e := sertifikaOrtamiHazirla(t, "iptal-yoklama")
	devam := "/etkinlikler/" + e.slug + "/kamp/devam"
	for _, yol := range []string{"iptal", "duzenleme"} {
		t.Run(yol, func(t *testing.T) {
			title := "İptal dersi " + yol
			const start, end = "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00"
			trID := egitimOlustur(t, e.orgBrowser, e.evID, title, start, end, "Salon")
			sessionID := yoklamaOturumuAc(t, e.orgBrowser, e.slug, trID, start, end, "")
			token := qrTokenUret(t, e.orgBrowser, e.slug, trID, sessionID)
			base := etkinlikYolu(e.evID) + "/egitimler"
			path := fmt.Sprintf("%s/%d", base, trID)
			if yol == "iptal" {
				e.orgBrowser.Post(path+"/iptal", nil).AssertRedirect(base)
			} else {
				form := egitimFormu(title, start, end, "Salon")
				form.Set("status", models.TrainingCancelled)
				e.orgBrowser.Put(path, form).AssertRedirect(base)
			}
			e.c.AssertDatabaseHas("attendance_sessions", db.Values{"id": sessionID, "status": models.AttendanceSessionCancelled})
			e.c.AssertDatabaseMissing("attendance_qr_tokens", db.Values{"attendance_session_id": sessionID, "revoked_at": nil})
			e.iyiBrowser.PostJSON("/yoklama/"+token.Token, nil).AssertUnprocessable().
				AssertJSONPath("errors.token.0", "Eğitim iptal edildiği için yoklama alınamaz.")
			e.c.AssertDatabaseMissing("attendance_records", db.Values{"attendance_session_id": sessionID})
			e.iyiBrowser.Get(devam).AssertOK().AssertProp("attendance.metrics.closed_sessions", 2).
				AssertProp("attendance.metrics.counted_sessions", 2).AssertProp("attendance.metrics.rate", 100)
		})
	}
}

func TestDevamEsigiYuvarlanmamisOraniKullanir(t *testing.T) {
	// NEDEN: 136/203 oranı ekranda %67 görünür, ancak iki eşik için de gerçek oran %67'nin altındadır.
	e := sertifikaOrtamiHazirla(t, "devam-yuvarlama")
	for _, key := range []string{"devam_esigi_yuzde", "devamsizlik_uyari_yuzde"} {
		e.c.Post(etkinlikYolu(e.evID)+"/ayarlar", url.Values{"key": {key}, "value": {"67"}}).AssertRedirect(etkinlikYolu(e.evID))
	}
	ctx := e.c.Context()
	trID := egitimOlustur(t, e.orgBrowser, e.evID, "Oran sınırı", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon")
	// Hazır örnekteki iki katılımlı oturuma 201 oturum ve 134 katılım ekle.
	if _, err := db.Exec(ctx, `WITH yeni AS (
		INSERT INTO attendance_sessions (event_id, training_id, opens_at, closes_at, status)
		SELECT event_id, id, starts_at, ends_at, 'closed' FROM trainings
		CROSS JOIN generate_series(1, 201) WHERE id = ? RETURNING event_id, id
	)
	INSERT INTO attendance_records (event_id, attendance_session_id, participant_user_id, participant_role, source, status, changed_by, recorded_at)
	SELECT event_id, id, ?, 'participant', 'manual', 'present', ?, ?
	FROM yeni ORDER BY id LIMIT 134`, trID, e.iyi.ID, e.org.ID, date.Now(ctx)); err != nil {
		t.Fatal(err)
	}
	e.iyiBrowser.Get("/etkinlikler/"+e.slug+"/kamp/devam").AssertOK().
		AssertProp("attendance.metrics.counted_sessions", 203).
		AssertProp("attendance.metrics.rate", 67).
		AssertProp("attendance.metrics.meets_requirement", false).
		AssertProp("attendance.metrics.needs_warning", true)
}

func TestButceToplamiOnDortBasamagiAsabilir(t *testing.T) {
	// NEDEN: Geçerli tekil tutarlar toplandığında 14 tam sayı basamağı aşılabilir, kuruşlar korunmalıdır.
	e := butceOrtamiHazirla(t, "butce-tasma")
	line := e.kalemEkle(t, "gelir", "bagis", "Toplu bağış", "1.00")
	ctx := e.c.Context()
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, `INSERT INTO finance_entries
		(event_id, budget_line_id, kind, currency, amount, occurred_on, description, recorded_by, recorded_at)
		SELECT ?, ?, 'gelir', 'TRY', 999999999999.99, ?::date, 'Bağış', ?, ?
		FROM generate_series(1, 101)`, e.evID, line, now.Format("2006-01-02"), e.orgUser.ID, now); err != nil {
		t.Fatal(err)
	}
	e.org.Get(e.butce).AssertOK().
		AssertProp("page.summary.lines.0.actual", "100999999999998.99").
		AssertProp("page.summary.lines.0.variance", "100999999999997.99").
		AssertProp("page.summary.totals.0.actual_income", "100999999999998.99").
		AssertProp("page.summary.totals.0.balance", "100999999999998.99")
}

func TestFormGecmisiAlanlariTekSorgudaVeDogruSiradaAlir(t *testing.T) {
	// NEDEN: Birden çok sürüm tek alan sorgusuyla gelir ve sürüm içi alan sırası ile boş dizi korunur.
	var alanSorgulari atomic.Int64
	c := tests.New(t, laraveltest.FakeDisk(), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(_ context.Context, query db.ExecutedQuery) {
			if strings.Contains(query.SQL, "FROM application_form_fields") {
				alanSorgulari.Add(1)
			}
		}
	})).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "form-gecmisi-sorgu")
	ctx := c.Context()
	v2, err := db.SelectOne[int64](ctx, `INSERT INTO application_form_versions (event_id, version_no, created_at)
		VALUES (?, 2, ?) RETURNING id`, evID, date.Now(ctx))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO application_form_versions (event_id, version_no, created_at)
		VALUES (?, 3, ?)`, evID, date.Now(ctx)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO application_form_fields (form_version_id, field_key, label, field_type, sort_order, options)
		VALUES (?, 'son', 'Son alan', 'text', 10, '{}'),
			(?, 'ilk', 'İlk alan', 'choice', 1, '{"choices":["Evet","Hayır"]}'),
			(?, 'ikinci', 'İkinci alan', 'text', 1, '{}')`, v2, v2, v2); err != nil {
		t.Fatal(err)
	}
	alanSorgulari.Store(0)
	versions := c.Get(etkinlikYolu(evID) + "/form").AssertOK().AssertInertia("Etkinlik/BasvuruFormu").
		Prop[[]services.FormVersion]("versions")
	if got := alanSorgulari.Load(); got != 1 {
		t.Errorf("alan sorgusu sayısı = %d, beklenen 1", got)
	}
	if len(versions) != 3 || versions[0].VersionNo != 3 || versions[1].ID != v2 || versions[2].VersionNo != 1 {
		t.Fatalf("sürüm sırası bozuldu: %+v", versions)
	}
	if versions[0].Fields == nil || len(versions[0].Fields) != 0 {
		t.Errorf("boş sürümün alanları JSON dizisi olmalı: %#v", versions[0].Fields)
	}
	var keys []string
	for _, field := range versions[1].Fields {
		keys = append(keys, field.FieldKey)
		if field.FormVersionID != v2 {
			t.Errorf("alan yanlış sürüme bağlandı: %+v", field)
		}
	}
	if !slices.Equal(keys, []string{"ilk", "ikinci", "son"}) ||
		!slices.Equal(versions[1].Fields[0].Options.Choices, []string{"Evet", "Hayır"}) {
		t.Fatalf("alan sırası veya seçenekler bozuldu: %+v", versions[1].Fields)
	}
}

func TestTaslakOyunDosyasiDegistirilinceVeSilininceTemizlenir(t *testing.T) {
	// NEDEN: Taslak HTML5 değişince ve silinince ZIP, açılan içerik ve files kaydı birlikte temizlenir.
	e := jamTeslimOrtamHazirla(t, "taslak-dosya-temizligi")
	path := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", e.slug, e.team1ID)
	e.u1Browser.Post(path, url.Values{"title": {"Taslak oyun"}}).AssertRedirect(path)
	ctx := e.c.Context()
	zip := zipOlustur(t, map[string]string{"index.html": "<!doctype html><p>Oyun</p>", "js/app.js": "console.log(1);"})
	disk := e.c.Disk(config.From(ctx).Filesystems.Default)
	type dosya struct {
		AssetID, FileID       int64
		StorageKey, BundleKey string
	}
	yukle := func() dosya {
		e.u1Browser.Upload(path+"/dosyalar", url.Values{"asset_type": {"html5"}}, webtest.File{
			Field: "file", Name: "oyun.zip", Content: zip,
		}).AssertRedirect(path)
		row, err := db.SelectOne[dosya](ctx, `SELECT a.id AS asset_id, f.id AS file_id, f.storage_key, v.html5_bundle_key AS bundle_key
			FROM game_version_assets a JOIN game_versions v ON v.id = a.game_version_id
			JOIN files f ON f.id = a.file_id WHERE a.event_id = ? AND a.asset_type = 'html5' AND v.submitted_at IS NULL`, e.evID)
		if err != nil {
			t.Fatal(err)
		}
		disk.AssertExists(row.StorageKey)
		disk.AssertExists(services.HTML5BundleStorageKey(row.BundleKey, "index.html"))
		return row
	}
	temizlendi := func(row dosya) {
		e.c.AssertDatabaseMissing("files", db.Values{"id": row.FileID})
		disk.AssertMissing(row.StorageKey)
		disk.AssertMissing(services.HTML5BundleStorageKey(row.BundleKey, "index.html"))
		disk.AssertMissing(services.HTML5BundleStorageKey(row.BundleKey, "js/app.js"))
	}
	eski, yeni := yukle(), yukle()
	temizlendi(eski)
	e.u1Browser.Delete(fmt.Sprintf("%s/dosyalar/%d", path, yeni.AssetID)).AssertRedirect(path)
	temizlendi(yeni)
}

func TestTeslimEdilmisVePaylasilanOyunDosyasiKorunur(t *testing.T) {
	// NEDEN: Teslim edilen dosya değişmez, başka tablodan kullanılan taslak dosyası da depolamada kalır.
	e := jamTeslimOrtamHazirla(t, "paylasilan-oyun-dosyasi")
	path := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", e.slug, e.team1ID)
	form := url.Values{"title": {"Oyun"}, "download_url": {"https://example.test/oyun.zip"}}
	ctx := e.c.Context()
	type dosya struct {
		AssetID, FileID int64
		StorageKey      string
	}
	yukle := func() dosya {
		e.u1Browser.Post(path, form).AssertRedirect(path)
		e.u1Browser.Upload(path+"/dosyalar", url.Values{"asset_type": {"cover"}},
			webtest.File{Field: "file", Name: "kapak.png", Content: ornekPNG()}).AssertRedirect(path)
		row, err := db.SelectOne[dosya](ctx, `SELECT a.id AS asset_id, f.id AS file_id, f.storage_key
			FROM game_version_assets a JOIN game_versions v ON v.id = a.game_version_id
			JOIN files f ON f.id = a.file_id WHERE a.event_id = ? AND a.asset_type = 'cover' AND v.submitted_at IS NULL`, e.evID)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	teslim := yukle()
	e.u1Browser.Post(path+"/teslim", nil).AssertRedirect(path)
	e.u1Browser.Delete(fmt.Sprintf("%s/dosyalar/%d", path, teslim.AssetID)).AssertForbidden()
	paylasilan := yukle()
	if _, err := db.Exec(ctx, `UPDATE teams SET logo_file_id = ? WHERE event_id = ? AND id = ?`, paylasilan.FileID, e.evID, e.team1ID); err != nil {
		t.Fatal(err)
	}
	e.u1Browser.Delete(fmt.Sprintf("%s/dosyalar/%d", path, paylasilan.AssetID)).AssertRedirect(path)
	e.c.AssertDatabaseHas("game_version_assets", db.Values{"id": teslim.AssetID})
	e.c.AssertDatabaseMissing("game_version_assets", db.Values{"id": paylasilan.AssetID})
	e.c.AssertDatabaseHas("teams", db.Values{"id": e.team1ID, "logo_file_id": paylasilan.FileID})
	for _, row := range []dosya{teslim, paylasilan} {
		e.c.AssertDatabaseHas("files", db.Values{"id": row.FileID})
		e.c.Disk(config.From(ctx).Filesystems.Default).AssertExists(row.StorageKey)
	}
}
