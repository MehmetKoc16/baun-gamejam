package feature_test

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func ornekZIP() []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("ornek.txt")
	_, _ = w.Write([]byte("ornek kaynak kodu"))
	_ = zw.Close()
	return buf.Bytes()
}

func kampEtkinligiHazirla(t *testing.T, c *laraveltest.Client, slug string) int64 {
	t.Helper()
	id := etkinlikOlustur(t, c, slug, "public")
	etkinlikDurum(c, id, "published")
	return id
}

func egitimFormu(baslik, baslangic, bitis, konum string) url.Values {
	return url.Values{
		"title":           {baslik},
		"description":     {"Oyun geliştirme kampı oturumu"},
		"location":        {konum},
		"starts_at":       {baslangic},
		"ends_at":         {bitis},
		"planned_minutes": {"120"},
	}
}

func egitimOlustur(t *testing.T, orgBrowser *laraveltest.Client, eventID int64, baslik, baslangic, bitis, konum string) int64 {
	t.Helper()
	path := etkinlikYolu(eventID) + "/egitimler"
	orgBrowser.Post(path, egitimFormu(baslik, baslangic, bitis, konum)).AssertRedirect(path)
	id, err := db.SelectOne[int64](orgBrowser.Context(), `SELECT id FROM trainings WHERE event_id = ? AND title = ? ORDER BY id DESC LIMIT 1`, eventID, baslik)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func egitmenAta(t *testing.T, orgBrowser *laraveltest.Client, eventID, trainingID, userID int64, role string) int64 {
	t.Helper()
	base := etkinlikYolu(eventID) + "/egitimler"
	orgBrowser.Post(fmt.Sprintf("%s/%d/egitmenler", base, trainingID), url.Values{
		"user_id": {strconv.FormatInt(userID, 10)},
		"role":    {role},
	}).AssertRedirect(base)
	id, err := db.SelectOne[int64](orgBrowser.Context(), `SELECT id FROM training_instructors WHERE training_id = ? AND user_id = ?`, trainingID, userID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestKampEgitimOlusturmaYetkiVeZamanKurallari(t *testing.T) {
	// NEDEN: Eğitim oluşturma yalnız etkinliğin organizatörüne açık olmalı; sistem yöneticisi ve eğitmen 404 almalı; kamp aralığı dışı ve ends_at <= starts_at reddedilmeli (uygulama + DB CHECK).
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "kamp-yetki")

	org := kullanici(t, c, "kamp-org", true, false)
	egitmen := kullanici(t, c, "kamp-egitmen", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, egitmen.Email, models.EventInstructor)

	orgBrowser := c.NewBrowser()
	egitmenBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	girisYap(egitmenBrowser, egitmen.Email, eskiParola)

	trainingsURL := etkinlikYolu(evID) + "/egitimler"

	// Sistem yöneticisi (etkinlikte organizer değil) ve eğitmen 404 alır.
	c.Get(trainingsURL).AssertNotFound()
	c.Post(trainingsURL, egitimFormu("Yetkisiz", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 1")).AssertNotFound()
	egitmenBrowser.Get(trainingsURL).AssertNotFound()
	egitmenBrowser.Post(trainingsURL, egitimFormu("Yetkisiz 2", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 1")).AssertNotFound()

	// Kamp aralığı dışında (training_starts_at: 2027-03-07T18:00:00+03:00 .. training_ends_at: 2027-03-14T18:00:00+03:00) reddedilir.
	orgBrowser.From(trainingsURL).Post(trainingsURL, egitimFormu("Erken", "2027-03-06T10:00:00+03:00", "2027-03-06T12:00:00+03:00", "Salon 1")).
		AssertRedirectBackWithErrors("starts_at")
	orgBrowser.From(trainingsURL).Post(trainingsURL, egitimFormu("Geç", "2027-03-15T10:00:00+03:00", "2027-03-15T12:00:00+03:00", "Salon 1")).
		AssertRedirectBackWithErrors("starts_at")

	// ends_at <= starts_at uygulamada reddedilir.
	orgBrowser.From(trainingsURL).Post(trainingsURL, egitimFormu("Ters Zaman", "2027-03-08T12:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 1")).
		AssertRedirectBackWithErrors("ends_at")
	orgBrowser.From(trainingsURL).Post(trainingsURL, egitimFormu("Ters Zaman 2", "2027-03-08T14:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 1")).
		AssertRedirectBackWithErrors("ends_at")

	// Veritabanı CHECK kısıtı (ends_at > starts_at) iç transaction (savepoint) içinde doğrulanır.
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `INSERT INTO trainings (event_id, title, starts_at, ends_at, planned_minutes, status)
			VALUES (?, 'DB CHECK Testi', '2027-03-08T12:00:00+03:00', '2027-03-08T12:00:00+03:00', 60, 'scheduled')`, evID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// Geçerli eğitim organizatör tarafından oluşturulur.
	trID := egitimOlustur(t, orgBrowser, evID, "Unity Temelleri", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon A")
	c.AssertDatabaseHas("trainings", db.Values{"id": trID, "event_id": evID, "title": "Unity Temelleri", "status": models.TrainingScheduled})
	orgBrowser.Get(trainingsURL).AssertOK().AssertInertia("Etkinlik/Egitimler").AssertProp("overview.trainings.0.id", trID)
}

func TestKampEgitmenAtamaKurallari(t *testing.T) {
	// NEDEN: Eğitime yalnız o etkinlikte aktif instructor/assistant_instructor rolü olan kullanıcı atanabilir; aynı kişi iki kez veya başka etkinliğin eğitmeni atanamaz.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evA := kampEtkinligiHazirla(t, c, "kamp-atama-a")
	evB := kampEtkinligiHazirla(t, c, "kamp-atama-b")

	org := kullanici(t, c, "atama-org", true, false)
	egitmenA := kullanici(t, c, "egitmen-a", true, false)
	yardimciA := kullanici(t, c, "yardimci-a", true, false)
	katilimciA := kullanici(t, c, "katilimci-a", true, false)
	egitmenB := kullanici(t, c, "egitmen-b", true, false)

	etkinlikRolVer(c, evA, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evA, egitmenA.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, yardimciA.Email, models.EventAssistantInstructor)
	etkinlikRolVer(c, evA, katilimciA.Email, models.EventParticipant)
	etkinlikRolVer(c, evB, egitmenB.Email, models.EventInstructor)

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	trID := egitimOlustur(t, orgBrowser, evA, "Godot 2D", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Lab 1")
	base := etkinlikYolu(evA) + "/egitimler"
	assignURL := fmt.Sprintf("%s/%d/egitmenler", base, trID)

	// Etkinlikte instructor rolü olmayan katılımcı atanamaz.
	orgBrowser.From(base).Post(assignURL, url.Values{
		"user_id": {strconv.FormatInt(katilimciA.ID, 10)},
		"role":    {models.EventInstructor},
	}).AssertRedirectBackWithErrors("user_id")

	// Başka etkinliğin eğitmeni atanamaz.
	orgBrowser.From(base).Post(assignURL, url.Values{
		"user_id": {strconv.FormatInt(egitmenB.ID, 10)},
		"role":    {models.EventInstructor},
	}).AssertRedirectBackWithErrors("user_id")

	// Geçerli eğitmen ve yardımcı eğitmen atanır.
	assignID := egitmenAta(t, orgBrowser, evA, trID, egitmenA.ID, models.EventInstructor)
	egitmenAta(t, orgBrowser, evA, trID, yardimciA.ID, models.EventAssistantInstructor)
	c.AssertDatabaseCount("training_instructors", 2)

	// Aynı kişi ikinci kez atanamaz (uygulama + DB UNIQUE).
	orgBrowser.From(base).Post(assignURL, url.Values{
		"user_id": {strconv.FormatInt(egitmenA.ID, 10)},
		"role":    {models.EventInstructor},
	}).AssertRedirectBackWithErrors("user_id")

	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `INSERT INTO training_instructors (event_id, training_id, user_id, role)
			VALUES (?, ?, ?, 'assistant_instructor')`, evA, trID, egitmenA.ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23505")

	// Eğitmen çıkarma çalışır.
	orgBrowser.Delete(fmt.Sprintf("%s/%d", assignURL, assignID)).AssertRedirect(base)
	c.AssertDatabaseCount("training_instructors", 1)
}

func TestKampProgramDegisikligiBildirimiVeDenetimi(t *testing.T) {
	// NEDEN: Zaman/konum değiştiğinde veya eğitim iptal edildiğinde katılımcılara ve eğitmenlere e-posta gitmeli ve denetim kaydı yazılmalı; yalnız başlık değişince e-posta gitmemeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "kamp-bildirim")

	org := kullanici(t, c, "bildirim-org", true, false)
	egitmen := kullanici(t, c, "bildirim-egitmen", true, false)
	katilimci := kullanici(t, c, "bildirim-katilimci", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, egitmen.Email, models.EventInstructor)
	etkinlikRolVer(c, evID, katilimci.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	trID := egitimOlustur(t, orgBrowser, evID, "Shader Giriş", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon A")
	egitmenAta(t, orgBrowser, evID, trID, egitmen.ID, models.EventInstructor)

	base := etkinlikYolu(evID) + "/egitimler"
	trURL := fmt.Sprintf("%s/%d", base, trID)

	// Yalnız başlık değiştiğinde e-posta gitmez.
	onlyTitle := egitimFormu("Shader Temelleri", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon A")
	onlyTitle.Set("status", models.TrainingScheduled)
	orgBrowser.Put(trURL, onlyTitle).AssertRedirect(base)
	epostalar.AssertQueuedTimes[services.ScheduleChangeMail](0)
	epostalar.AssertSentTimes[services.ScheduleChangeMail](0)
	c.AssertDatabaseCount("mail_deliveries", 0)

	// Zaman değiştiğinde katılımcıya ve atanmış eğitmene program değişikliği e-postası gider, denetim kaydı yazılır.
	timeChanged := egitimFormu("Shader Temelleri", "2027-03-08T13:00:00+03:00", "2027-03-08T15:00:00+03:00", "Salon A")
	timeChanged.Set("status", models.TrainingScheduled)
	orgBrowser.Put(trURL, timeChanged).AssertRedirect(base)

	epostalar.AssertSentTimes[services.ScheduleChangeMail](2)
	c.AssertDatabaseCount("mail_deliveries", 2)
	c.AssertDatabaseHas("mail_deliveries", db.Values{
		"event_id":          evID,
		"training_id":       trID,
		"kind":              models.MailKindScheduleChange,
		"recipient_user_id": katilimci.ID,
		"status":            models.MailStatusSent,
	})
	c.AssertDatabaseHas("mail_deliveries", db.Values{
		"event_id":          evID,
		"training_id":       trID,
		"kind":              models.MailKindScheduleChange,
		"recipient_user_id": egitmen.ID,
		"status":            models.MailStatusSent,
	})
	c.AssertDatabaseHas("audit_logs", db.Values{
		"event_id":      evID,
		"actor_user_id": org.ID,
		"action":        "egitim_programi_degisti",
		"resource_type": "training",
		"resource_id":   trID,
	})

	// İptal edildiğinde yeni sürümle tekrar bildirim gider (UNIQUE çakışması olmaz).
	orgBrowser.Post(trURL+"/iptal", url.Values{}).AssertRedirect(base)
	epostalar.AssertSentTimes[services.ScheduleChangeMail](4)
	c.AssertDatabaseCount("mail_deliveries", 4)
	c.AssertDatabaseHas("trainings", db.Values{"id": trID, "status": models.TrainingCancelled, "schedule_version": 3})
}

func TestKabul07KampCaprazEtkinlikVeRolIzolasyonu(t *testing.T) {
	// NEDEN: Kabul 07 — A etkinliğinin katılımcısı B etkinliğinin takvimini/eğitimini/materyalini/sorusunu göremez (404); başvuran/ziyaretçi/misafir kampı göremez; eğitmen "benim eğitimlerim" filtresini kullanabilir.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evA := kampEtkinligiHazirla(t, c, "kamp-iso-a")
	evB := kampEtkinligiHazirla(t, c, "kamp-iso-b")

	orgB := kullanici(t, c, "iso-org-b", true, false)
	egitmenB := kullanici(t, c, "iso-egitmen-b", true, false)
	katilimciA := kullanici(t, c, "iso-katilimci-a", true, false)
	katilimciB := kullanici(t, c, "iso-katilimci-b", true, false)
	basvuranB := kullanici(t, c, "iso-basvuran-b", true, false)
	ziyaretciB := kullanici(t, c, "iso-ziyaretci-b", true, false)

	etkinlikRolVer(c, evB, orgB.Email, models.EventOrganizer)
	etkinlikRolVer(c, evB, egitmenB.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, katilimciA.Email, models.EventParticipant)
	etkinlikRolVer(c, evB, katilimciB.Email, models.EventParticipant)
	etkinlikRolVer(c, evB, basvuranB.Email, "applicant")
	etkinlikRolVer(c, evB, ziyaretciB.Email, "visitor")

	orgBBrowser := c.NewBrowser()
	katilimciABrowser := c.NewBrowser()
	katilimciBBrowser := c.NewBrowser()
	egitmenBBrowser := c.NewBrowser()
	basvuranBBrowser := c.NewBrowser()
	ziyaretciBBrowser := c.NewBrowser()

	girisYap(orgBBrowser, orgB.Email, eskiParola)
	girisYap(katilimciABrowser, katilimciA.Email, eskiParola)
	girisYap(katilimciBBrowser, katilimciB.Email, eskiParola)
	girisYap(egitmenBBrowser, egitmenB.Email, eskiParola)
	girisYap(basvuranBBrowser, basvuranB.Email, eskiParola)
	girisYap(ziyaretciBBrowser, ziyaretciB.Email, eskiParola)

	trB1 := egitimOlustur(t, orgBBrowser, evB, "B Eğitimi 1", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon B")
	trB2 := egitimOlustur(t, orgBBrowser, evB, "B Eğitimi 2", "2027-03-09T10:00:00+03:00", "2027-03-09T12:00:00+03:00", "Salon B")
	egitmenAta(t, orgBBrowser, evB, trB1, egitmenB.ID, models.EventInstructor)

	trB1Path := fmt.Sprintf("/etkinlikler/kamp-iso-b/kamp/%d", trB1)
	orgBBrowser.Upload(trB1Path+"/materyaller", url.Values{
		"title":      {"B Slayt"},
		"kind":       {models.MaterialKindPDF},
		"visibility": {models.MaterialVisibilityParticipants},
	}, webtest.File{Field: "file", Name: "b.pdf", Content: ornekPDF()}).AssertRedirect(trB1Path)
	matB, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_materials WHERE training_id = ?`, trB1)
	if err != nil {
		t.Fatal(err)
	}

	katilimciBBrowser.Post(trB1Path+"/sorular", url.Values{"body": {"B etkinliği sorusu"}}).AssertRedirect(trB1Path)
	qB, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_questions WHERE training_id = ?`, trB1)
	if err != nil {
		t.Fatal(err)
	}

	// Misafir girişe yönlendirilir.
	c.NewBrowser().Get("/etkinlikler/kamp-iso-b/kamp").AssertRedirect("/giris")

	// Başvuran ve ziyaretçi kampı göremez (404).
	basvuranBBrowser.Get("/etkinlikler/kamp-iso-b/kamp").AssertNotFound()
	ziyaretciBBrowser.Get("/etkinlikler/kamp-iso-b/kamp").AssertNotFound()

	// A etkinliğinin katılımcısı B etkinliğinin takvimini, eğitimini, materyalini ve sorusunu göremez (404).
	katilimciABrowser.Get("/etkinlikler/kamp-iso-b/kamp").AssertNotFound()
	katilimciABrowser.Get(trB1Path).AssertNotFound()
	katilimciABrowser.Get(fmt.Sprintf("%s/materyaller/%d/indir", trB1Path, matB)).AssertNotFound()
	katilimciABrowser.Post(fmt.Sprintf("%s/sorular/%d/cevaplar", trB1Path, qB), url.Values{"body": {"Yetkisiz"}}).AssertNotFound()
	katilimciABrowser.Delete(fmt.Sprintf("%s/sorular/%d", trB1Path, qB)).AssertNotFound()

	// Eğitmen takvimde tüm eğitimleri ve "benim eğitimlerim" filtresini görür.
	egitmenBBrowser.Get("/etkinlikler/kamp-iso-b/kamp").AssertOK().AssertInertia("Kamp/Takvim").
		AssertProp("schedule.total_trainings", 2)
	egitmenBBrowser.Get("/etkinlikler/kamp-iso-b/kamp?filtre=benim").AssertOK().AssertInertia("Kamp/Takvim").
		AssertProp("schedule.total_trainings", 1).
		AssertProp("schedule.days.0.trainings.0.id", trB1)
	_ = trB2
}

func TestKampMateryalYuklemeDogrulamaVeIndirme(t *testing.T) {
	// NEDEN: Atanmamış eğitmen yükleyemez; sahte PDF, sınır üstü dosya ve javascript:/data: URL reddedilir; katılımcı participants materyalini attachment+nosniff ile indirebilir, staff materyalini göremez/indiremez.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evA := kampEtkinligiHazirla(t, c, "kamp-mat-a")
	evB := kampEtkinligiHazirla(t, c, "kamp-mat-b")

	org := kullanici(t, c, "mat-org", true, false)
	egitmenAtanmis := kullanici(t, c, "mat-egitmen-atanmis", true, false)
	egitmenBosta := kullanici(t, c, "mat-egitmen-bosta", true, false)
	katilimciA := kullanici(t, c, "mat-katilimci-a", true, false)
	katilimciB := kullanici(t, c, "mat-katilimci-b", true, false)

	etkinlikRolVer(c, evA, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evA, egitmenAtanmis.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, egitmenBosta.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, katilimciA.Email, models.EventParticipant)
	etkinlikRolVer(c, evB, katilimciB.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	atanmisBrowser := c.NewBrowser()
	bostaBrowser := c.NewBrowser()
	katABrowser := c.NewBrowser()
	katBBrowser := c.NewBrowser()

	girisYap(orgBrowser, org.Email, eskiParola)
	girisYap(atanmisBrowser, egitmenAtanmis.Email, eskiParola)
	girisYap(bostaBrowser, egitmenBosta.Email, eskiParola)
	girisYap(katABrowser, katilimciA.Email, eskiParola)
	girisYap(katBBrowser, katilimciB.Email, eskiParola)

	trID := egitimOlustur(t, orgBrowser, evA, "Ses Tasarımı", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Stüdyo")
	egitmenAta(t, orgBrowser, evA, trID, egitmenAtanmis.ID, models.EventInstructor)

	trPath := fmt.Sprintf("/etkinlikler/kamp-mat-a/kamp/%d", trID)
	matURL := trPath + "/materyaller"

	// Atanmamış eğitmen materyal yükleyemez (403).
	bostaBrowser.Upload(matURL, url.Values{
		"title": {"Yetkisiz PDF"}, "kind": {models.MaterialKindPDF}, "visibility": {models.MaterialVisibilityParticipants},
	}, webtest.File{Field: "file", Name: "x.pdf", Content: ornekPDF()}).AssertForbidden()

	// Sahte PDF (imza yok) reddedilir.
	atanmisBrowser.From(trPath).Upload(matURL, url.Values{
		"title": {"Sahte PDF"}, "kind": {models.MaterialKindPDF}, "visibility": {models.MaterialVisibilityParticipants},
	}, webtest.File{Field: "file", Name: "sahte.pdf", Content: []byte("MZ\x90\x00gercek pdf degil")}).
		AssertRedirectBackWithErrors("file")

	// Sınır üstü (15 MiB + 1) dosya reddedilir.
	oversized := make([]byte, models.MaxTrainingMaterialBytes+1)
	copy(oversized, []byte("%PDF-1.4\n"))
	atanmisBrowser.From(trPath).Upload(matURL, url.Values{
		"title": {"Çok Büyük PDF"}, "kind": {models.MaterialKindPDF}, "visibility": {models.MaterialVisibilityParticipants},
	}, webtest.File{Field: "file", Name: "buyuk.pdf", Content: oversized}).
		AssertRedirectBackWithErrors("file")

	// javascript: ve data: URL reddedilir.
	atanmisBrowser.From(trPath).Post(matURL, url.Values{
		"title": {"Zararlı Bağlantı"}, "kind": {models.MaterialKindLink}, "visibility": {models.MaterialVisibilityParticipants},
		"external_url": {"javascript:alert(1)"},
	}).AssertRedirectBackWithErrors("external_url")
	atanmisBrowser.From(trPath).Post(matURL, url.Values{
		"title": {"Data Bağlantı"}, "kind": {models.MaterialKindVideo}, "visibility": {models.MaterialVisibilityParticipants},
		"external_url": {"data:text/html,<script>alert(1)</script>"},
	}).AssertRedirectBackWithErrors("external_url")

	// Geçerli PDF (participants), geçerli ZIP (staff) ve geçerli https video yüklenir.
	atanmisBrowser.Upload(matURL, url.Values{
		"title": {"Ders PDF"}, "kind": {models.MaterialKindPDF}, "visibility": {models.MaterialVisibilityParticipants},
	}, webtest.File{Field: "file", Name: "ders.pdf", Content: ornekPDF()}).AssertRedirect(trPath)

	atanmisBrowser.Upload(matURL, url.Values{
		"title": {"Eğitmen Not Arşivi"}, "kind": {models.MaterialKindSource}, "visibility": {models.MaterialVisibilityStaff},
	}, webtest.File{Field: "file", Name: "kod.zip", Content: ornekZIP()}).AssertRedirect(trPath)

	atanmisBrowser.Post(matURL, url.Values{
		"title": {"Kayıt Videosu"}, "kind": {models.MaterialKindVideo}, "visibility": {models.MaterialVisibilityParticipants},
		"external_url": {"https://video.ornek.edu.tr/ders-1"},
	}).AssertRedirect(trPath)

	pdfMatID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_materials WHERE training_id = ? AND title = 'Ders PDF'`, trID)
	if err != nil {
		t.Fatal(err)
	}
	staffMatID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_materials WHERE training_id = ? AND title = 'Eğitmen Not Arşivi'`, trID)
	if err != nil {
		t.Fatal(err)
	}

	// Katılımcı yalnız participants materyallerini görür (staff materyali görünmez).
	katABrowser.Get(trPath).AssertOK().AssertInertia("Kamp/Egitim").
		AssertProp("detail.materials.0.id", pdfMatID).
		AssertPropMissing("detail.materials.2")

	// Katılımcı participants PDF'i attachment + nosniff ile indirir; staff materyalinde 404 alır.
	katABrowser.Get(fmt.Sprintf("%s/%d/indir", matURL, pdfMatID)).AssertOK().
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff")
	katABrowser.Get(fmt.Sprintf("%s/%d/indir", matURL, staffMatID)).AssertNotFound()

	// Başka etkinliğin katılımcısı 404 alır.
	katBBrowser.Get(fmt.Sprintf("%s/%d/indir", matURL, pdfMatID)).AssertNotFound()

	// Atanmış eğitmen staff materyalini indirebilir.
	atanmisBrowser.Get(fmt.Sprintf("%s/%d/indir", matURL, staffMatID)).AssertOK().
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff")
}

func TestKampSoruCevapAkisiVeYetkiKurallari(t *testing.T) {
	// NEDEN: Katılımcı soru sorabilir, atanmış eğitmen cevaplar, atanmamış eğitmen cevaplayamaz; cevaplanmış soru silinemez; soru/cevap metni denetim kaydına yazılmaz.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "kamp-soru")

	org := kullanici(t, c, "soru-org", true, false)
	egitmenAtanmis := kullanici(t, c, "soru-egitmen-1", true, false)
	egitmenBosta := kullanici(t, c, "soru-egitmen-2", true, false)
	katilimci := kullanici(t, c, "soru-katilimci", true, false)

	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, egitmenAtanmis.Email, models.EventInstructor)
	etkinlikRolVer(c, evID, egitmenBosta.Email, models.EventInstructor)
	etkinlikRolVer(c, evID, katilimci.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	atanmisBrowser := c.NewBrowser()
	bostaBrowser := c.NewBrowser()
	katBrowser := c.NewBrowser()

	girisYap(orgBrowser, org.Email, eskiParola)
	girisYap(atanmisBrowser, egitmenAtanmis.Email, eskiParola)
	girisYap(bostaBrowser, egitmenBosta.Email, eskiParola)
	girisYap(katBrowser, katilimci.Email, eskiParola)

	trID := egitimOlustur(t, orgBrowser, evID, "Oyun Fiziği", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon F")
	egitmenAta(t, orgBrowser, evID, trID, egitmenAtanmis.ID, models.EventInstructor)

	trPath := fmt.Sprintf("/etkinlikler/kamp-soru/kamp/%d", trID)

	// Katılımcı 2 soru sorar; birincisini cevapsızken silebilir.
	katBrowser.Post(trPath+"/sorular", url.Values{"body": {"Silinecek soru metni"}}).AssertRedirect(trPath)
	q1, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_questions WHERE training_id = ? ORDER BY id DESC LIMIT 1`, trID)
	if err != nil {
		t.Fatal(err)
	}
	katBrowser.Delete(fmt.Sprintf("%s/sorular/%d", trPath, q1)).AssertRedirect(trPath)
	c.AssertDatabaseMissing("training_questions", db.Values{"id": q1})

	// İkinci soruyu sorar.
	gizliSoru := "GIZLI_SORU_METNI_9911"
	gizliCevap := "GIZLI_CEVAP_METNI_8822"
	katBrowser.Post(trPath+"/sorular", url.Values{"body": {gizliSoru}}).AssertRedirect(trPath)
	q2, err := db.SelectOne[int64](c.Context(), `SELECT id FROM training_questions WHERE training_id = ? ORDER BY id DESC LIMIT 1`, trID)
	if err != nil {
		t.Fatal(err)
	}

	// Atanmamış eğitmen ve katılımcı cevaplayamaz (403).
	bostaBrowser.Post(fmt.Sprintf("%s/sorular/%d/cevaplar", trPath, q2), url.Values{"body": {"Yetkisiz"}}).AssertForbidden()
	katBrowser.Post(fmt.Sprintf("%s/sorular/%d/cevaplar", trPath, q2), url.Values{"body": {"Yetkisiz"}}).AssertForbidden()

	// Atanmış eğitmen cevaplar.
	atanmisBrowser.Post(fmt.Sprintf("%s/sorular/%d/cevaplar", trPath, q2), url.Values{"body": {gizliCevap}}).AssertRedirect(trPath)
	c.AssertDatabaseCount("training_answers", 1)

	// Cevaplanmış soru silinemez.
	katBrowser.From(trPath).Delete(fmt.Sprintf("%s/sorular/%d", trPath, q2)).AssertRedirectBackWithErrors("question")
	c.AssertDatabaseHas("training_questions", db.Values{"id": q2})

	// Soru/cevap metinleri denetim kayıtlarına yazılmamalı.
	auditText, err := db.SelectOne[string](c.Context(), `SELECT coalesce(string_agg(coalesce(before_state::text, '') || ' ' || coalesce(after_state::text, ''), ' '), '')
		FROM audit_logs WHERE event_id = ?`, evID)
	if err != nil {
		t.Fatal(err)
	}
	for _, gizli := range []string{gizliSoru, gizliCevap} {
		if strings.Contains(auditText, gizli) {
			t.Fatalf("soru/cevap metni denetim kaydına sızdı: %s", gizli)
		}
	}
}

func TestKampEgitimDegerlendirmesiVeAnonimlik(t *testing.T) {
	// NEDEN: Eğitim bitmeden değerlendirme reddedilir; bittikten sonra bir kez verilir (DB UNIQUE); eğitmen yorumları yazar adı olmadan, organizatör yazar adıyla görür.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "kamp-degerlendirme")

	org := kullanici(t, c, "deg-org", true, false)
	egitmen := kullanici(t, c, "deg-egitmen", true, false)
	katilimci := kullanici(t, c, "deg-katilimci", true, false)

	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, egitmen.Email, models.EventInstructor)
	etkinlikRolVer(c, evID, katilimci.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	egitmenBrowser := c.NewBrowser()
	katBrowser := c.NewBrowser()

	// Eğitim başlamadan önce eğitim oluşturulur ve atanır.
	zamanaGitVeGirisYap(t, c, "2027-03-08T09:00:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:     org.Email,
		egitmenBrowser: egitmen.Email,
		katBrowser:     katilimci.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Piksel Sanat", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Atölye 2")
	egitmenAta(t, orgBrowser, evID, trID, egitmen.ID, models.EventInstructor)

	trPath := fmt.Sprintf("/etkinlikler/kamp-degerlendirme/kamp/%d", trID)

	// Eğitim bitmeden değerlendirme reddedilir.
	katBrowser.From(trPath).Post(trPath+"/degerlendirme", url.Values{
		"rating":       {"5"},
		"comment_body": {"Erken yorum"},
	}).AssertRedirectBackWithErrors("feedback")
	c.AssertDatabaseCount("training_feedback", 0)

	// Eğitim bittikten sonraya zamanı sar ve oturumları yenile.
	zamanaGitVeGirisYap(t, c, "2027-03-08T12:30:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:     org.Email,
		egitmenBrowser: egitmen.Email,
		katBrowser:     katilimci.Email,
	})

	// Katılımcı bir kez değerlendirme verir.
	katBrowser.Post(trPath+"/degerlendirme", url.Values{
		"rating":       {"5"},
		"comment_body": {"Çok verimli bir eğitimdi."},
	}).AssertRedirect(trPath)
	c.AssertDatabaseHas("training_feedback", db.Values{"training_id": trID, "user_id": katilimci.ID, "rating": 5})

	// İkinci kez değerlendirme uygulamada ve DB UNIQUE ile reddedilir.
	katBrowser.From(trPath).Post(trPath+"/degerlendirme", url.Values{
		"rating":       {"4"},
		"comment_body": {"Tekrar"},
	}).AssertRedirectBackWithErrors("feedback")

	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `INSERT INTO training_feedback (event_id, training_id, user_id, rating)
			VALUES (?, ?, ?, 3)`, evID, trID, katilimci.ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23505")

	// Eğitmen ortalamayı ve yorumu yazar adı olmadan görür.
	egitmenBrowser.Get(trPath).AssertOK().AssertInertia("Kamp/Egitim").
		AssertProp("detail.feedback_summary.count", 1).
		AssertProp("detail.feedback_summary.average_rating", 5).
		AssertProp("detail.feedback_summary.items.0.comment", "Çok verimli bir eğitimdi.").
		AssertPropMissing("detail.feedback_summary.items.0.author_name")

	// Organizatör ortalamayı ve yazar adını da görür.
	orgBrowser.Get(trPath).AssertOK().AssertInertia("Kamp/Egitim").
		AssertProp("detail.feedback_summary.count", 1).
		AssertProp("detail.feedback_summary.items.0.author_name", katilimci.Name)
}
