package feature_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

const ornekEpostaAlani = "ogr.ornek.edu.tr"

func ornekPDF() []byte {
	return []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
}

func fakulteVeBolumOlustur(t *testing.T, c *laraveltest.Client) (int64, int64) {
	t.Helper()
	facultyID, err := db.SelectOne[int64](c.Context(), `INSERT INTO faculties (name, is_active) VALUES ('Mühendislik Fakültesi', true)
		ON CONFLICT (name) DO UPDATE SET is_active = true RETURNING id`)
	if err != nil {
		t.Fatal(err)
	}
	deptID, err := db.SelectOne[int64](c.Context(), `INSERT INTO departments (faculty_id, name, is_active) VALUES (?, 'Bilgisayar Mühendisliği', true)
		ON CONFLICT (faculty_id, name) DO UPDATE SET is_active = true RETURNING id`, facultyID)
	if err != nil {
		t.Fatal(err)
	}
	return facultyID, deptID
}

func basvuruEtkinligiHazirla(t *testing.T, c *laraveltest.Client, slug string) int64 {
	t.Helper()
	id := etkinlikOlustur(t, c, slug, "public")
	path := etkinlikYolu(id)
	c.Post(path+"/ayarlar", url.Values{"key": {"izinli_eposta_alanlari"}, "value": {`["ogr.ornek.edu.tr"]`}}).AssertRedirect(path)
	c.Post(path+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"16"}}).AssertRedirect(path)
	c.Post(path+"/kontenjanlar", url.Values{"category": {"tasarimci"}, "capacity": {"8"}}).AssertRedirect(path)
	etkinlikDurum(c, id, "published")
	return id
}

func basvuruPenceresineGit(t *testing.T, c *laraveltest.Client) {
	t.Helper()
	at, err := time.Parse(time.RFC3339, "2027-03-02T10:00:00+03:00")
	if err != nil {
		t.Fatal(err)
	}
	c.TravelTo(at)
	// Saat ileri sarılınca yöneticinin 120 dk'lık oturumu düşer; varsa yeniden giriş yap.
	adminVar, err := db.Table("users").WhereEq("email", "etkinlik-yoneticisi@ornek.edu.tr").Exists(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if adminVar {
		// Oturum hâlâ açıksa giriş sayfası yönlendirir; önce çıkış yap (oturum yoksa etkisizdir).
		c.Post("/cikis", url.Values{})
		girisYap(c, "etkinlik-yoneticisi@ornek.edu.tr", eskiParola)
	}
}

func basvuranOturumuAc(t *testing.T, browser *laraveltest.Client, epostalar *mailtest.Fake, slug, email string) {
	t.Helper()
	browser.Post("/etkinlikler/"+slug+"/basvuru", url.Values{"email": {email}}).
		AssertRedirect("/etkinlikler/" + slug + "/basvuru")
	suffix := "/etkinlikler/" + slug + "/basvuru/dogrula#"
	var token string
	for _, item := range epostalar.QueuedEmails() {
		if item.HasTo(strings.ToLower(email)) && strings.Contains(item.Text, suffix) {
			token = iletidenToken(t, item.Text, suffix)
		}
	}
	if token == "" {
		t.Fatalf("doğrulama bağlantısı kuyruğa atılmadı: %s", email)
	}
	browser.Post("/etkinlikler/"+slug+"/basvuru/dogrula", url.Values{"token": {token}}).
		AssertRedirect("/etkinlikler/" + slug + "/basvurum")
}

func basvuruFormuDegerleri(facultyID, deptID int64, ogrenciNo, kategori string) url.Values {
	return url.Values{
		"full_name":      {"Örnek Öğrenci"},
		"student_number": {ogrenciNo},
		"phone":          {"05550000001"},
		"faculty_id":     {strconv.FormatInt(facultyID, 10)},
		"department_id":  {strconv.FormatInt(deptID, 10)},
		"class_year":     {"3"},
		"grade_average":  {"3.45"},
		"category":       {kategori},
		"answers_json":   {`{"github":"https://github.com/ornek-ogrenci","motivasyon":"Oyun geliştirmek istiyorum"}`},
	}
}

func basvuruGonder(t *testing.T, browser *laraveltest.Client, slug string, values url.Values, pdf []byte) int64 {
	t.Helper()
	browser.Upload("/etkinlikler/"+slug+"/basvurum", values, webtest.File{
		Field:   "transcript",
		Name:    "transkript.pdf",
		Content: pdf,
	}).AssertRedirect("/etkinlikler/" + slug + "/basvurum")
	id, err := db.SelectOne[int64](browser.Context(), `SELECT a.id FROM applications a
		JOIN events e ON e.id = a.event_id
		JOIN application_private_details d ON d.application_id = a.id
		WHERE e.slug = ? AND d.student_number = ?`, slug, values.Get("student_number"))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestKabul01MukerrerBasvuruEngellenirVeFarkliEtkinligeBasvurulabilir(t *testing.T) {
	// NEDEN: Aynı öğrenci aynı etkinliğe ikinci kez başvuramaz (HTTP ve DB UNIQUE); farklı etkinliğe başvurabilir.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	ev1 := basvuruEtkinligiHazirla(t, c, "jam-bir")
	ev2 := basvuruEtkinligiHazirla(t, c, "jam-iki")
	basvuruPenceresineGit(t, c)

	ogrenci := c.NewBrowser()
	email := "ogrenci1@" + ornekEpostaAlani
	basvuranOturumuAc(t, ogrenci, epostalar, "jam-bir", email)
	values := basvuruFormuDegerleri(facultyID, deptID, "20270001", "programci")
	appID := basvuruGonder(t, ogrenci, "jam-bir", values, ornekPDF())

	// İkinci HTTP oluşturma isteği yeni kayıt eklemez, güncellemeye yönlendirir.
	ogrenci.Upload("/etkinlikler/jam-bir/basvurum", values, webtest.File{
		Field: "transcript", Name: "transkript.pdf", Content: ornekPDF(),
	}).AssertRedirect("/etkinlikler/jam-bir/basvurum")
	count, err := db.Table("applications").Where("event_id", "=", ev1).Count(c.Context())
	if err != nil || count != 1 {
		t.Fatalf("mükerrer başvuru engellenmedi, sayı=%d, err=%v", count, err)
	}

	// Veritabanı UNIQUE kısıtını doğrudan iç transaction (savepoint) içinde doğrula.
	row, err := db.SelectOne[struct {
		StudentID     int64
		FormVersionID int64
	}](c.Context(), `SELECT student_id, form_version_id FROM applications WHERE id = ?`, appID)
	if err != nil {
		t.Fatal(err)
	}
	veritabaniEtkinlikHatasi(t, c, "23505", `INSERT INTO applications
		(event_id, student_id, form_version_id, category, status, submitted_at)
		VALUES (?, ?, ?, 'programci', 'submitted', now())`, ev1, row.StudentID, row.FormVersionID)

	// Aynı öğrenci farklı bir etkinliğe başvurabilir.
	ogrenci2 := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci2, epostalar, "jam-iki", email)
	app2 := basvuruGonder(t, ogrenci2, "jam-iki", values, ornekPDF())
	c.AssertDatabaseHas("applications", db.Values{"id": app2, "event_id": ev2, "student_id": row.StudentID})
}

func TestKabul06TranskriptErisimiYalnizSahibiVeEtkinlikOrganizatoruneAcik(t *testing.T) {
	// NEDEN: Başkasının transkriptine B başvuranı, başka etkinliğin organizatörü, misafir ve sistem yöneticisi erişememeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	evA := basvuruEtkinligiHazirla(t, c, "etkinlik-t-a")
	evB := basvuruEtkinligiHazirla(t, c, "etkinlik-t-b")

	orgA := kullanici(t, c, "org-t-a", true, false)
	orgB := kullanici(t, c, "org-t-b", true, false)
	etkinlikRolVer(c, evA, orgA.Email, "organizer")
	etkinlikRolVer(c, evB, orgB.Email, "organizer")
	basvuruPenceresineGit(t, c)

	ogrenciA := c.NewBrowser()
	basvuranOturumuAc(t, ogrenciA, epostalar, "etkinlik-t-a", "aday-a@"+ornekEpostaAlani)
	appA := basvuruGonder(t, ogrenciA, "etkinlik-t-a", basvuruFormuDegerleri(facultyID, deptID, "20270101", "programci"), ornekPDF())

	ogrenciB := c.NewBrowser()
	basvuranOturumuAc(t, ogrenciB, epostalar, "etkinlik-t-a", "aday-b@"+ornekEpostaAlani)
	_ = basvuruGonder(t, ogrenciB, "etkinlik-t-a", basvuruFormuDegerleri(facultyID, deptID, "20270102", "tasarimci"), ornekPDF())

	publicDownload := fmt.Sprintf("/basvurular/%d/transkript", appA)
	panelDownload := fmt.Sprintf("%s/basvurular/%d/transkript", etkinlikYolu(evA), appA)

	// B başvuranı A'nın transkriptini indiremez (404).
	ogrenciB.Get(publicDownload).AssertNotFound()

	// Misafir indiremez (404).
	c.NewBrowser().Get(publicDownload).AssertNotFound()

	// Başka etkinliğin organizatörü indiremez (404).
	orgBBrowser := c.NewBrowser()
	girisYap(orgBBrowser, orgB.Email, eskiParola)
	orgBBrowser.Get(publicDownload).AssertNotFound()
	orgBBrowser.Get(panelDownload).AssertNotFound()

	// Sistem yöneticisi etkinliğe organizer atanmadığı için transkript indiremez (404).
	c.Get(publicDownload).AssertNotFound()
	c.Get(panelDownload).AssertNotFound()

	// Sahibi kendi transkriptini indirebilir.
	ogrenciA.Get(publicDownload).AssertOK().
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff")

	// Etkinliğin aktif organizatörü indirebilir ve denetim kaydı bırakır.
	orgABrowser := c.NewBrowser()
	girisYap(orgABrowser, orgA.Email, eskiParola)
	orgABrowser.Get(panelDownload).AssertOK().
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff")
	c.AssertDatabaseHas("audit_logs", db.Values{
		"event_id":      evA,
		"actor_user_id": orgA.ID,
		"action":        "transkript_indirildi",
		"resource_type": "file",
	})
}

func TestKabul19GecersizVeBuyukTranskriptReddedilirPrivateDiskKorunur(t *testing.T) {
	// NEDEN: PDF olmayan dosya, 10 MB üstü dosya ve yanlış MIME reddedilmeli; geçerli dosya private diskte doğrudan erişilemez olmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	basvuruEtkinligiHazirla(t, c, "dosya-test")
	basvuruPenceresineGit(t, c)

	ogrenci := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci, epostalar, "dosya-test", "dosya@"+ornekEpostaAlani)
	values := basvuruFormuDegerleri(facultyID, deptID, "20270201", "programci")

	// .pdf uzantılı ama PDF olmayan içerik reddedilir.
	ogrenci.From("/etkinlikler/dosya-test/basvurum").Upload("/etkinlikler/dosya-test/basvurum", values, webtest.File{
		Field: "transcript", Name: "sahte.pdf", Content: []byte("MZ\x90\x00bu bir pdf degildir"),
	}).AssertRedirectBackWithErrors("transcript")

	// PNG dosyası reddedilir.
	ogrenci.From("/etkinlikler/dosya-test/basvurum").Upload("/etkinlikler/dosya-test/basvurum", values,
		webtest.FakeImage("transcript", "resim.png", 10, 10),
	).AssertRedirectBackWithErrors("transcript")

	// 10 MB'ı aşan PDF reddedilir.
	oversized := make([]byte, models.MaxTranscriptBytes+1)
	copy(oversized, []byte("%PDF-1.4\n"))
	ogrenci.From("/etkinlikler/dosya-test/basvurum").Upload("/etkinlikler/dosya-test/basvurum", values, webtest.File{
		Field: "transcript", Name: "buyuk.pdf", Content: oversized,
	}).AssertRedirectBackWithErrors("transcript")

	c.AssertDatabaseEmpty("files")

	// Geçerli PDF kabul edilir, private diskte saklanır ve /storage üzerinden 404 döner.
	appID := basvuruGonder(t, ogrenci, "dosya-test", values, ornekPDF())
	fileRow, err := db.SelectOne[struct {
		ID         int64
		StorageKey string
	}](c.Context(), `SELECT f.id, f.storage_key FROM files f
		JOIN application_private_details d ON d.transcript_file_id = f.id
		WHERE d.application_id = ?`, appID)
	if err != nil {
		t.Fatal(err)
	}
	c.Disk("local").AssertExists(fileRow.StorageKey)
	c.NewBrowser().Get("/storage/" + fileRow.StorageKey).AssertNotFound()

	// Dosya kimlik alanları trigger ile değiştirilemez.
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE files SET storage_key = 'degisti.pdf' WHERE id = ?", fileRow.ID)
}

func TestUniversiteEpostaDogrulamasiTekKullanimlikVeSureli(t *testing.T) {
	// NEDEN: İzinsiz alan adına posta gitmemeli ama yanıt aynı olmalı; token özetli, tek kullanımlık ve 30 dk geçerli olmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)

	// Ayar yoksa başvuru kapalı ve istek reddedilir.
	kapali := etkinlikOlustur(t, c, "eposta-kapali", "public")
	etkinlikDurum(c, kapali, "published")
	c.NewBrowser().Get("/etkinlikler/eposta-kapali/basvuru").AssertOK().AssertProp("emailEnabled", false)
	c.NewBrowser().PostJSON("/etkinlikler/eposta-kapali/basvuru", map[string]string{"email": "a@" + ornekEpostaAlani}).
		AssertUnprocessable().AssertInvalid("email")

	basvuruEtkinligiHazirla(t, c, "eposta-acik")
	guest := c.NewBrowser()

	// İzinsiz ve izinli adres aynı flash mesajını alır.
	const beklenen = "E-posta adresiniz bu etkinlik için uygunsa doğrulama bağlantısı gönderilecektir."
	guest.Post("/etkinlikler/eposta-acik/basvuru", url.Values{"email": {"disari@baska.example"}}).
		AssertRedirect("/etkinlikler/eposta-acik/basvuru").AssertFlash("notice", beklenen)
	epostalar.AssertQueuedTimes[services.ApplicantAccessMail](0)

	guest.Post("/etkinlikler/eposta-acik/basvuru", url.Values{"email": {"OGRENCI@" + ornekEpostaAlani}}).
		AssertRedirect("/etkinlikler/eposta-acik/basvuru").AssertFlash("notice", beklenen)
	epostalar.AssertQueuedTimes[services.ApplicantAccessMail](1)

	suffix := "/etkinlikler/eposta-acik/basvuru/dogrula#"
	token := iletidenToken(t, epostalar.QueuedEmails()[0].Text, suffix)
	digest := sha256.Sum256([]byte(token))
	saved, err := db.SelectOne[[]byte](c.Context(), `SELECT token_digest FROM applicant_access_tokens`)
	if err != nil || !bytes.Equal(saved, digest[:]) {
		t.Fatalf("token özeti doğrulanamadı: %v", err)
	}
	plain, err := db.SelectOne[bool](c.Context(), `SELECT EXISTS (SELECT 1 FROM applicant_access_tokens WHERE row_to_json(applicant_access_tokens)::text LIKE ?)`, "%"+token+"%")
	if err != nil || plain {
		t.Fatalf("düz metin token veritabanında saklandı: %v", err)
	}

	// Token tek kullanımlıktır.
	guest.PostJSON("/etkinlikler/eposta-acik/basvuru/dogrula", map[string]string{"token": token}).AssertNoContent()
	guest.PostJSON("/etkinlikler/eposta-acik/basvuru/dogrula", map[string]string{"token": token}).AssertUnprocessable().AssertInvalid("token")
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE applicant_access_tokens SET used_at = NULL")

	// 30 dakika sonra süresi dolmuş token reddedilir.
	ikinci := c.NewBrowser()
	ikinci.Post("/etkinlikler/eposta-acik/basvuru", url.Values{"email": {"suresi@" + ornekEpostaAlani}}).
		AssertRedirect("/etkinlikler/eposta-acik/basvuru")
	token2 := iletidenToken(t, epostalar.QueuedEmails()[1].Text, suffix)
	c.Travel(30 * time.Minute)
	ikinci.PostJSON("/etkinlikler/eposta-acik/basvuru/dogrula", map[string]string{"token": token2}).
		AssertUnprocessable().AssertInvalid("token")
}

func TestBasvuranOturumuBaskaEtkinligeErisemez(t *testing.T) {
	// NEDEN: Başvuran oturumu yalnız doğrulandığı etkinliğin başvuru uç noktalarına erişebilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	basvuruEtkinligiHazirla(t, c, "etk-bir")
	basvuruEtkinligiHazirla(t, c, "etk-iki")
	basvuruPenceresineGit(t, c)

	ogrenci := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci, epostalar, "etk-bir", "kapsam@"+ornekEpostaAlani)
	ogrenci.Get("/etkinlikler/etk-bir/basvurum").AssertOK().AssertInertia("Basvuru/Basvurum")
	ogrenci.Get("/etkinlikler/etk-iki/basvurum").AssertForbidden()
	ogrenci.Post("/etkinlikler/etk-iki/basvurum", nil).AssertForbidden()
	ogrenci.Post("/etkinlikler/etk-iki/basvurum/guncelle", nil).AssertForbidden()
	ogrenci.Post("/etkinlikler/etk-iki/basvurum/geri-cek", nil).AssertForbidden()
}

func TestBasvuruPenceresiDisindaReddedilirIcindeGuncellenirVeGeriCekilir(t *testing.T) {
	// NEDEN: Pencere açılmadan ve kapandıktan sonra yazma 403 dönmeli; pencere içinde güncelleme ve geri çekme çalışmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	basvuruEtkinligiHazirla(t, c, "pencere-test")

	// Pencere açılmadan önce (2027-02-28)
	beforeOpen, _ := time.Parse(time.RFC3339, "2027-02-28T10:00:00+03:00")
	c.TravelTo(beforeOpen)
	ogrenci := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci, epostalar, "pencere-test", "pencere@"+ornekEpostaAlani)
	values := basvuruFormuDegerleri(facultyID, deptID, "20270301", "programci")
	ogrenci.Upload("/etkinlikler/pencere-test/basvurum", values, webtest.File{
		Field: "transcript", Name: "t.pdf", Content: ornekPDF(),
	}).AssertForbidden()

	// Pencere içinde oluştur ve güncelle
	basvuruPenceresineGit(t, c)
	// Yeni oturum al (saat 2 saatten fazla ileri gitti)
	basvuranOturumuAc(t, ogrenci, epostalar, "pencere-test", "pencere@"+ornekEpostaAlani)
	appID := basvuruGonder(t, ogrenci, "pencere-test", values, ornekPDF())
	oldFileID, err := db.SelectOne[int64](c.Context(), `SELECT transcript_file_id FROM application_private_details WHERE application_id = ?`, appID)
	if err != nil {
		t.Fatal(err)
	}

	values.Set("category", "tasarimci")
	values.Set("grade_average", "3.80")
	newPDF := append(ornekPDF(), []byte("\n%guncel")...)
	ogrenci.Upload("/etkinlikler/pencere-test/basvurum/guncelle", values, webtest.File{
		Field: "transcript", Name: "yeni.pdf", Content: newPDF,
	}).AssertRedirect("/etkinlikler/pencere-test/basvurum")

	newFileID, err := db.SelectOne[int64](c.Context(), `SELECT transcript_file_id FROM application_private_details WHERE application_id = ?`, appID)
	if err != nil || newFileID == oldFileID {
		t.Fatalf("güncellemede yeni dosya satırı oluşmadı: old=%d new=%d err=%v", oldFileID, newFileID, err)
	}
	// Eski transkript artık gerekmez; kişisel veri birikmesin diye hemen silinir.
	c.AssertDatabaseMissing("files", db.Values{"id": oldFileID})
	c.AssertDatabaseHas("applications", db.Values{"id": appID, "category": "tasarimci", "status": "submitted"})

	// Pencere içinde geri çekme
	ogrenci.Post("/etkinlikler/pencere-test/basvurum/geri-cek", nil).AssertRedirect("/etkinlikler/pencere-test/basvurum")
	c.AssertDatabaseHas("applications", db.Values{"id": appID, "status": "withdrawn"})

	// Pencere kapandıktan sonra (2027-03-07T18:00:00+03:00 anı hariç)
	closedAt, _ := time.Parse(time.RFC3339, "2027-03-07T18:00:00+03:00")
	c.TravelTo(closedAt)
	basvuranOturumuAc(t, ogrenci, epostalar, "pencere-test", "pencere@"+ornekEpostaAlani)
	ogrenci.Upload("/etkinlikler/pencere-test/basvurum/guncelle", values, webtest.File{
		Field: "transcript", Name: "gec.pdf", Content: ornekPDF(),
	}).AssertForbidden()
	ogrenci.Post("/etkinlikler/pencere-test/basvurum/geri-cek", nil).AssertForbidden()

	// Sonuç takibi pencere kapandıktan sonra da erişilebilir.
	ogrenci.Get("/etkinlikler/pencere-test/basvurum").AssertOK().
		AssertInertia("Basvuru/Basvurum").
		AssertProp("workspace.application.status", "withdrawn").
		AssertProp("workspace.application.selection_outcome", "değerlendiriliyor")
}

func TestDinamikFormDogrulamasiVeSurumBagimsizligi(t *testing.T) {
	// NEDEN: Zorunlu dinamik alan eksikliği ve geçersiz choice reddedilmeli; yeni sürüm eski başvuruyu değiştirmemeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "dinamik-form")

	// Organizatör v2 form sürümü yayınlar.
	v2Fields := `[{"field_key":"motor","label":"Oyun motoru","field_type":"choice","is_required":true,"sort_order":1,"choices":["Unity","Godot"]},{"field_key":"site","label":"Web sitesi","field_type":"url","is_required":false,"sort_order":2}]`
	c.Post(etkinlikYolu(evID)+"/form", url.Values{"fields_json": {v2Fields}}).
		AssertRedirect(etkinlikYolu(evID) + "/form")

	basvuruPenceresineGit(t, c)
	ogrenci := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci, epostalar, "dinamik-form", "dinamik@"+ornekEpostaAlani)
	values := basvuruFormuDegerleri(facultyID, deptID, "20270401", "programci")

	// Zorunlu dinamik alan eksik -> reddedilir.
	values.Set("answers_json", `{}`)
	ogrenci.From("/etkinlikler/dinamik-form/basvurum").Upload("/etkinlikler/dinamik-form/basvurum", values, webtest.File{
		Field: "transcript", Name: "t.pdf", Content: ornekPDF(),
	}).AssertRedirectBackWithErrors("answers.motor")

	// Choice dışı değer -> reddedilir.
	values.Set("answers_json", `{"motor":"Unreal"}`)
	ogrenci.From("/etkinlikler/dinamik-form/basvurum").Upload("/etkinlikler/dinamik-form/basvurum", values, webtest.File{
		Field: "transcript", Name: "t.pdf", Content: ornekPDF(),
	}).AssertRedirectBackWithErrors("answers.motor")

	// Geçersiz URL şeması -> reddedilir.
	values.Set("answers_json", `{"motor":"Godot","site":"javascript:alert(1)"}`)
	ogrenci.From("/etkinlikler/dinamik-form/basvurum").Upload("/etkinlikler/dinamik-form/basvurum", values, webtest.File{
		Field: "transcript", Name: "t.pdf", Content: ornekPDF(),
	}).AssertRedirectBackWithErrors("answers.site")

	// Geçerli cevaplarla başvuru oluştur.
	values.Set("answers_json", `{"motor":"Godot","site":"https://ornek.edu.tr/portfolyo"}`)
	appID := basvuruGonder(t, ogrenci, "dinamik-form", values, ornekPDF())
	v2ID, err := db.SelectOne[int64](c.Context(), `SELECT form_version_id FROM applications WHERE id = ?`, appID)
	if err != nil {
		t.Fatal(err)
	}

	// Organizatör v3 yayınlar; eski başvurunun form_version_id'si değişmez.
	v3Fields := `[{"field_key":"yeni_zorunlu","label":"Yeni alan","field_type":"text","is_required":true,"sort_order":1}]`
	c.Post(etkinlikYolu(evID)+"/form", url.Values{"fields_json": {v3Fields}}).
		AssertRedirect(etkinlikYolu(evID) + "/form")
	c.AssertDatabaseHas("applications", db.Values{"id": appID, "form_version_id": v2ID})

	// Eski form sürümü eklemeli kuralı DB trigger'ı ile korunur.
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE application_form_versions SET version_no = 99 WHERE id = ?", v2ID)
	veritabaniEtkinlikHatasi(t, c, "23514", "DELETE FROM application_form_fields WHERE form_version_id = ?", v2ID)
}

func TestBasvuruEpostasiKuyrugaAtilirVeDenetimdeKisiselVeriOlmaz(t *testing.T) {
	// NEDEN: Başvuru onay e-postası kuyruğa atılmalı ve denetim kayıtlarında öğrenci no, telefon veya GNO geçmemeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "posta-denetim")
	basvuruPenceresineGit(t, c)

	ogrenci := c.NewBrowser()
	email := "gizli-aday@" + ornekEpostaAlani
	basvuranOturumuAc(t, ogrenci, epostalar, "posta-denetim", email)

	values := basvuruFormuDegerleri(facultyID, deptID, "20279999", "programci")
	values.Set("phone", "05559876543")
	values.Set("grade_average", "3.91")
	_ = basvuruGonder(t, ogrenci, "posta-denetim", values, ornekPDF())

	epostalar.AssertQueued(func(m services.ApplicantConfirmationMail, e mail.QueuedEmail) bool {
		return !m.Updated && e.HasTo(email) && e.Connection == services.IdentityQueue &&
			!strings.Contains(e.Text, "20279999") && !strings.Contains(e.Text, "05559876543")
	})

	snapshots, err := db.Select[string](c.Context(), `SELECT coalesce(before_state::text, '') || coalesce(after_state::text, '')
		FROM audit_logs WHERE event_id = ? AND resource_type = 'application'`, evID)
	if err != nil || len(snapshots) == 0 {
		t.Fatalf("başvuru denetim kaydı bulunamadı: %v", err)
	}
	for _, snap := range snapshots {
		for _, forbidden := range []string{"20279999", "05559876543", "3.91", email, "Örnek Öğrenci"} {
			if strings.Contains(snap, forbidden) {
				t.Fatalf("denetim kaydında kişisel veri bulundu (%s): %s", forbidden, snap)
			}
		}
	}
}

func TestOrganizatorBasvuruGorunumuVeFakulteYonetimi(t *testing.T) {
	// NEDEN: Organizatör kendi etkinliğinin başvurularını filtreleyip detayını görebilmeli, başka etkinliğin ID'si 404 dönmeli; fakülte yönetimi çalışmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)

	// Fakülte ve bölüm yönetimi (sistem yöneticisi)
	c.Post("/yonetim/fakulteler", url.Values{"name": {"Sanat Fakültesi"}}).AssertRedirect("/yonetim/fakulteler")
	facID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM faculties WHERE name = 'Sanat Fakültesi'`)
	if err != nil {
		t.Fatal(err)
	}
	c.Post(fmt.Sprintf("/yonetim/fakulteler/%d/bolumler", facID), url.Values{"name": {"Grafik"}}).AssertRedirect("/yonetim/fakulteler")
	deptID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM departments WHERE faculty_id = ? AND name = 'Grafik'`, facID)
	if err != nil {
		t.Fatal(err)
	}

	ev1 := basvuruEtkinligiHazirla(t, c, "org-liste-1")
	basvuruEtkinligiHazirla(t, c, "org-liste-2")
	org := kullanici(t, c, "liste-org", true, false)
	etkinlikRolVer(c, ev1, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	ogrenci1 := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci1, epostalar, "org-liste-1", "liste1@"+ornekEpostaAlani)
	app1 := basvuruGonder(t, ogrenci1, "org-liste-1", basvuruFormuDegerleri(facID, deptID, "20270501", "programci"), ornekPDF())

	ogrenci2 := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci2, epostalar, "org-liste-2", "liste2@"+ornekEpostaAlani)
	app2 := basvuruGonder(t, ogrenci2, "org-liste-2", basvuruFormuDegerleri(facID, deptID, "20270502", "tasarimci"), ornekPDF())

	// Pasifleştirilen bölüm yeni başvuruda reddedilir.
	c.Post(fmt.Sprintf("/yonetim/bolumler/%d/durum", deptID), url.Values{"is_active": {"false"}}).AssertRedirect("/yonetim/fakulteler")
	ogrenci3 := c.NewBrowser()
	basvuranOturumuAc(t, ogrenci3, epostalar, "org-liste-1", "liste3@"+ornekEpostaAlani)
	ogrenci3.From("/etkinlikler/org-liste-1/basvurum").Upload("/etkinlikler/org-liste-1/basvurum",
		basvuruFormuDegerleri(facID, deptID, "20270503", "programci"),
		webtest.File{Field: "transcript", Name: "t.pdf", Content: ornekPDF()},
	).AssertRedirectBackWithErrors("department_id")

	// Organizatör listeyi, filtreyi ve detayı görür; kapsam dışı başvuru ID'si 404 döner.
	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	orgBrowser.Get(etkinlikYolu(ev1)+"/basvurular?kategori=programci&durum=submitted").
		AssertOK().AssertInertia("Etkinlik/Basvurular").
		AssertProp("applications.0.id", app1).AssertPropMissing("applications.1")
	orgBrowser.Get(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(ev1), app1)).
		AssertOK().AssertInertia("Etkinlik/BasvuruDetay").
		AssertProp("application.student_number", "20270501").
		AssertProp("canDownloadTranscript", true)
	orgBrowser.Get(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(ev1), app2)).AssertNotFound()
}
