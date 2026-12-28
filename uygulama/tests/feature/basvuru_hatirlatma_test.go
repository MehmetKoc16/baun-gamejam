package feature_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"

	"app/models"
	"app/services"
	"app/tests"
)

func basvuruHatirlatmaKapanisi(t *testing.T, c *laraveltest.Client, eventID int64) time.Time {
	t.Helper()
	closes, err := db.SelectOne[time.Time](c.Context(), `SELECT application_closes_at FROM events WHERE id = ?`, eventID)
	if err != nil {
		t.Fatal(err)
	}
	return closes
}

func basvuruHatirlatmaKuyrugunuDene(t *testing.T, c *laraveltest.Client, want int) {
	t.Helper()
	if got, err := services.From(c.Context()).Bildirim.QueueReminders(c.Context()); err != nil || got != want {
		t.Fatalf("kuyruğa alınan hatırlatma = %d, beklenen = %d, hata = %v", got, want, err)
	}
}

func TestBasvuruHatirlatmasiYalnizUygunAdayaBirKezGonderilir(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	const slug = "basvuru-hatirlatma"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	digerID := basvuruEtkinligiHazirla(t, c, "baska-dogrulama")
	for id, value := range map[int64]string{eventID: `{"egitim":0}`, digerID: `{"basvuru":0}`} {
		path := etkinlikYolu(id)
		c.Post(path+"/ayarlar", url.Values{"key": {"hatirlatma_saatleri"}, "value": {value}}).AssertRedirect(path)
	}
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	basvuruPenceresineGit(t, c)

	yeniAday := func(ad string) *laraveltest.Client {
		browser := c.NewBrowser()
		basvuranOturumuAc(t, browser, epostalar, slug, ad+"@"+ornekEpostaAlani)
		return browser
	}
	email := "hesapsiz@" + ornekEpostaAlani
	yeniAday("hesapsiz")
	yeniAday("taslak")
	if _, err := db.Exec(c.Context(), `INSERT INTO applications (event_id, student_id, form_version_id, category, status, created_at, updated_at)
		SELECT ?, s.id, (SELECT max(id) FROM application_form_versions WHERE event_id = ?), 'programci', 'draft', ?, ?
		FROM students s WHERE s.university_email = ?`, eventID, eventID, date.Now(c.Context()), date.Now(c.Context()), "taslak@"+ornekEpostaAlani); err != nil {
		t.Fatal(err)
	}
	basvuruGonder(t, yeniAday("gonderen"), slug, basvuruFormuDegerleri(facultyID, deptID, "20270201", "programci"), ornekPDF())
	geriCeken := yeniAday("geri-ceken")
	basvuruGonder(t, geriCeken, slug, basvuruFormuDegerleri(facultyID, deptID, "20270202", "programci"), ornekPDF())
	geriCeken.Post("/etkinlikler/"+slug+"/basvurum/geri-cek", nil).AssertRedirect("/etkinlikler/" + slug + "/basvurum")
	c.NewBrowser().Post("/etkinlikler/"+slug+"/basvuru", url.Values{"email": {"dogrulamayan@" + ornekEpostaAlani}}).
		AssertRedirect("/etkinlikler/" + slug + "/basvuru")
	c.Travel(time.Minute) // Doğrulama bağlantısı isteği dakikada 5 ile sınırlı.
	baskaAday := c.NewBrowser()
	baskaEmail := "baska-etkinlik@" + ornekEpostaAlani
	basvuranOturumuAc(t, baskaAday, epostalar, "baska-dogrulama", baskaEmail)
	baskaAday.Post("/etkinlikler/"+slug+"/basvuru", url.Values{"email": {baskaEmail}}).
		AssertRedirect("/etkinlikler/" + slug + "/basvuru")

	closes := basvuruHatirlatmaKapanisi(t, c, eventID)
	c.TravelTo(closes.Add(-24*time.Hour - time.Second))
	basvuruHatirlatmaKuyrugunuDene(t, c, 0)
	c.TravelTo(closes.Add(-24 * time.Hour))
	basvuruHatirlatmaKuyrugunuDene(t, c, 2)
	basvuruHatirlatmaKuyrugunuDene(t, c, 0)
	c.AssertDatabaseMissing("users", db.Values{"email": email})
	c.AssertDatabaseCount("mail_deliveries", 2)
	c.AssertDatabaseHas("audit_logs", db.Values{"event_id": eventID, "action": "basvuru_hatirlatmasi_kuyruga_alindi", "actor_user_id": nil})
	epostalar.AssertSentTimes[services.NotificationMail](2)
	epostalar.AssertSent(func(m services.NotificationMail, sent *mail.Email) bool {
		return m.Kind == models.MailKindApplicationReminder && sent.HasTo(email) &&
			strings.Contains(sent.Text, "Örnek Game Jam "+slug) && strings.Contains(sent.Text, "07.03.2027") &&
			strings.Contains(sent.Text, "/etkinlikler/"+slug+"/basvuru") && !strings.Contains(sent.Text, "/dogrula#")
	})
	epostalar.AssertSent(func(m services.NotificationMail, sent *mail.Email) bool {
		return m.Kind == models.MailKindApplicationReminder && sent.HasTo("taslak@"+ornekEpostaAlani)
	})
	veritabaniEtkinlikHatasi(t, c, "23505", `INSERT INTO mail_deliveries (event_id, kind, recipient_student_id, created_at)
		SELECT event_id, kind, recipient_student_id, ? FROM mail_deliveries WHERE event_id = ? AND kind = 'hatirlatma_basvuru' LIMIT 1`,
		date.Now(c.Context()), eventID)
	veritabaniEtkinlikHatasi(t, c, "23514", `INSERT INTO mail_deliveries (event_id, kind, created_at)
		VALUES (?, 'hatirlatma_basvuru', ?)`, eventID, date.Now(c.Context()))
}

func TestBasvuruHatirlatmasiGonderimdenOnceYenidenDenetlenir(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	kuyruk := queuetest.New(c, queuetest.Only(services.SendNotificationMail{}))
	etkinlikAdmin(t, c)
	const slug = "basvuru-hatirlatma-atla"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	closes := basvuruHatirlatmaKapanisi(t, c, eventID)
	c.TravelTo(closes.Add(-time.Hour))

	for _, ad := range []string{"tamamlayan", "sureyi-kaciran"} {
		browser := c.NewBrowser()
		email := ad + "@" + ornekEpostaAlani
		basvuranOturumuAc(t, browser, epostalar, slug, email)
		basvuruHatirlatmaKuyrugunuDene(t, c, 1)
		if ad == "tamamlayan" {
			basvuruGonder(t, browser, slug, basvuruFormuDegerleri(facultyID, deptID, "20270203", "programci"), ornekPDF())
		} else {
			c.TravelTo(closes)
		}
		jobs := kuyruk.Pushed[services.SendNotificationMail]()
		job := jobs[len(jobs)-1].Job
		c.Attempt(job).AssertSucceeded()
		c.AssertDatabaseHas("mail_deliveries", db.Values{"id": job.DeliveryID, "status": models.MailStatusSkipped, "attempts": 0, "next_attempt_at": nil})
	}
	epostalar.AssertSentTimes[services.NotificationMail](0)
}

func TestBasvuruHatirlatmasiBasarisizliktanSonraYenidenDenenir(t *testing.T) {
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	const slug = "basvuru-hatirlatma-yeniden"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "hatirlatma-organizator", true, false)
	etkinlikRolVer(c, eventID, org.Email, models.EventOrganizer)
	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	path := etkinlikYolu(eventID) + "/eposta-sablonlari"
	orgBrowser.Post(path, url.Values{
		"kind": {models.MailKindApplicationReminder}, "subject": {"Başvurunu tamamla"},
		"body": {"{{etkinlik}} başvuru kapanışı {{son_tarih}}. Başvuru: {{baglanti}}"},
	}).AssertRedirect(path)

	c.TravelTo(basvuruHatirlatmaKapanisi(t, c, eventID).Add(-time.Hour))
	email := "yeniden-dene@" + ornekEpostaAlani
	basvuranOturumuAc(t, c.NewBrowser(), epostalar, slug, email)
	svcs := services.From(c.Context())
	svcs.Bildirim.MailSender = func(_ context.Context, _ string, _ mail.Mailable) error {
		return errors.New("posta kutusu geçici olarak kapalı")
	}
	basvuruHatirlatmaKuyrugunuDene(t, c, 1)
	c.AssertDatabaseHas("mail_deliveries", db.Values{"event_id": eventID, "status": models.MailStatusFailed, "attempts": 1})
	epostalar.AssertSentTimes[services.NotificationMail](0)

	svcs.Bildirim.MailSender = nil
	c.Travel(2 * time.Minute)
	for _, want := range []int{1, 0} {
		if got, err := svcs.Kabul.RetryDueMailDeliveries(c.Context()); err != nil || got != want {
			t.Fatalf("yeniden denenen hatırlatma = %d, beklenen = %d, hata = %v", got, want, err)
		}
	}
	c.AssertDatabaseHas("mail_deliveries", db.Values{"event_id": eventID, "recipient_user_id": nil, "status": models.MailStatusSent, "attempts": 2})
	epostalar.AssertSentTimes[services.NotificationMail](1)
	epostalar.AssertSent(func(m services.NotificationMail, sent *mail.Email) bool {
		return sent.HasTo(email) && m.Content.Subject == "Başvurunu tamamla"
	})
}

func TestBasvuruHatirlatmasiSifirSaatleKapatilir(t *testing.T) {
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	const slug = "basvuru-hatirlatma-kapali"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	path := etkinlikYolu(eventID)
	for _, value := range []string{`{"basvuru":169}`, `{"basvuru":-1}`, `{"basvuru":1.5}`, `{"basvuru":null}`} {
		c.From(path).Post(path+"/ayarlar", url.Values{"key": {"hatirlatma_saatleri"}, "value": {value}}).
			AssertRedirectBackWithErrors("value")
	}
	c.Post(path+"/ayarlar", url.Values{"key": {"hatirlatma_saatleri"}, "value": {`{"basvuru":0}`}}).AssertRedirect(path)
	c.TravelTo(basvuruHatirlatmaKapanisi(t, c, eventID).Add(-time.Minute))
	basvuranOturumuAc(t, c.NewBrowser(), epostalar, slug, "kapali@"+ornekEpostaAlani)
	basvuruHatirlatmaKuyrugunuDene(t, c, 0)
	c.AssertDatabaseCount("mail_deliveries", 0)
	epostalar.AssertSentTimes[services.NotificationMail](0)
	veritabaniEtkinlikHatasi(t, c, "23514", `UPDATE event_settings SET value = '{"basvuru":169}'::jsonb
		WHERE event_id = ? AND setting_key = 'hatirlatma_saatleri'`, eventID)
}
