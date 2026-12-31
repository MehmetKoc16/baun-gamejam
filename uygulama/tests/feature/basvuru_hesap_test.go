package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/services"
	"app/tests"
)

func hesabaBagla(t *testing.T, c *laraveltest.Client, userID int64, email string) {
	t.Helper()
	if _, err := db.Exec(c.Context(), `UPDATE students SET user_id = ? WHERE university_email = ?`, userID, email); err != nil {
		t.Fatal(err)
	}
}

func TestGirisYapanAdayYalnizKendiBasvurusunuOkur(t *testing.T) {
	// NEDEN: Hesabı olan aday e-posta bağlantısı beklemeden başvurusunu görmeli; ama bu yol başkasının
	// başvurusunu açmamalı ve e-posta doğrulaması olmadan hiçbir değişikliğe izin vermemeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	ev := basvuruEtkinligiHazirla(t, c, "hesap-basvuru")
	basvuruEtkinligiHazirla(t, c, "hesap-diger")
	basvuruPenceresineGit(t, c)

	sahip := kullanici(t, c, "hesap-sahip", true, false)
	baska := kullanici(t, c, "hesap-baska", true, false)
	apps := map[int64]int64{}
	for i, u := range []struct {
		id    int64
		email string
	}{{sahip.ID, "sahip@" + ornekEpostaAlani}, {baska.ID, "baska@" + ornekEpostaAlani}} {
		aday := c.NewBrowser()
		basvuranOturumuAc(t, aday, epostalar, "hesap-basvuru", u.email)
		apps[u.id] = basvuruGonder(t, aday, "hesap-basvuru", basvuruFormuDegerleri(facultyID, deptID, fmt.Sprintf("2027020%d", i+1), "programci"), ornekPDF())
		hesabaBagla(t, c, u.id, u.email)
	}

	yol := "/etkinlikler/hesap-basvuru/basvurum"
	tarayici := c.NewBrowser()
	tarayici.Post("/giris", url.Values{"email": {sahip.Email}, "password": {eskiParola}}).AssertRedirect(yol)
	tarayici.Get(yol).AssertOK().AssertInertia("Basvuru/Basvurum").
		AssertProp("readOnly", true).AssertProp("workspace.application.id", apps[sahip.ID]).
		AssertProp("workspace.email", "sahip@"+ornekEpostaAlani)
	tarayici.Get("/etkinlikler/hesap-basvuru/basvuru").AssertOK().AssertProp("hasOwn", true)

	// Yazma yolları e-posta oturumu ister.
	tarayici.Post(yol, nil).AssertForbidden()
	tarayici.Post(yol+"/guncelle", nil).AssertForbidden()
	tarayici.Post(yol+"/geri-cek", nil).AssertForbidden()
	c.AssertDatabaseHas("applications", db.Values{"id": apps[sahip.ID], "event_id": ev, "status": "submitted"})

	// Transkript: kendi dosyası açılır, başkasınınki yoktur.
	tarayici.Get(fmt.Sprintf("/basvurular/%d/transkript", apps[sahip.ID])).AssertOK()
	tarayici.Get(fmt.Sprintf("/basvurular/%d/transkript", apps[baska.ID])).AssertNotFound()

	// Başvurusu olmayan etkinlikte ve başvurusu olmayan hesapta eski e-posta adımı sürer.
	tarayici.Get("/etkinlikler/hesap-diger/basvurum").AssertRedirect("/etkinlikler/hesap-diger/basvuru")
	yabanci := kullanici(t, c, "hesap-yabanci", true, false)
	tarayici2 := c.NewBrowser()
	girisYap(tarayici2, yabanci.Email, eskiParola)
	tarayici2.Get(yol).AssertRedirect("/etkinlikler/hesap-basvuru/basvuru")
	c.NewBrowser().Get(yol).AssertRedirect("/etkinlikler/hesap-basvuru/basvuru")
}

func TestBasvuruBaglantisiYalnizDemoOrtamindaEkrandaGorunur(t *testing.T) {
	// NEDEN: Bağlantıyı ekranda göstermek e-posta doğrulamasını atlatır. Yalnız verisi her açılışta
	// silinen demo ortamında ve bir hesaba ait olmayan adreste çalışmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	basvuruEtkinligiHazirla(t, c, "demo-baglanti")
	basvuruPenceresineGit(t, c)
	hesapli := kullanici(t, c, "demo-hesapli", true, false)
	if _, err := db.Exec(c.Context(), `INSERT INTO students (user_id, university_email) VALUES (?, ?)`,
		hesapli.ID, "hesapli@"+ornekEpostaAlani); err != nil {
		t.Fatal(err)
	}

	yol := "/etkinlikler/demo-baglanti/basvuru"
	gorunmez := func(tarayici *laraveltest.Client, email string) {
		t.Helper()
		tarayici.Post(yol, url.Values{"email": {email}}).AssertRedirect(yol).AssertFlashMissing("demo_link")
	}
	gorunur := func(tarayici *laraveltest.Client, email string) {
		t.Helper()
		res := tarayici.Post(yol, url.Values{"email": {email}}).AssertRedirect(yol)
		var token string
		for _, item := range epostalar.QueuedEmails() {
			if item.HasTo(email) {
				token = iletidenToken(t, item.Text, yol+"/dogrula#")
			}
		}
		res.AssertFlash("demo_link", yol+"/dogrula#"+token).AssertFlashMissing("notice")
	}

	t.Setenv("DEMO_SIFIRLA", "")
	gorunmez(c.NewBrowser(), "kapali@"+ornekEpostaAlani)
	t.Setenv("DEMO_SIFIRLA", "true")
	gorunur(c.NewBrowser(), "yeni@"+ornekEpostaAlani)
	gorunmez(c.NewBrowser(), "hesapli@"+ornekEpostaAlani)
	gorunmez(c.NewBrowser(), "yeni@baska.example")

	// Hesabın sahibi kendi adresinin bağlantısını görebilir; başka bir hesap göremez.
	sahibi, baskasi := c.NewBrowser(), c.NewBrowser()
	girisYap(sahibi, hesapli.Email, eskiParola)
	gorunur(sahibi, "hesapli@"+ornekEpostaAlani)
	girisYap(baskasi, kullanici(t, c, "demo-baskasi", true, false).Email, eskiParola)
	gorunmez(baskasi, "hesapli@"+ornekEpostaAlani)
}

func TestDenetimKaydiKisiVeEtkinlikAdiniVerir(t *testing.T) {
	// NEDEN: Yönetici "#2" yerine kimin neyi değiştirdiğini okuyabilmeli.
	c := tests.New(t).FreezeSecond()
	admin := etkinlikAdmin(t, c)
	id := etkinlikOlustur(t, c, "denetim-adlari", "public")
	rows := c.Get("/yonetim/denetim?eylem=etkinlik_olusturuldu").AssertOK().Prop[[]services.AuditEntry]("entries")
	if len(rows) == 0 || rows[0].ActorName == nil || *rows[0].ActorName != admin.Name || rows[0].EventName == nil || rows[0].EventID == nil || *rows[0].EventID != id {
		t.Fatalf("denetim satırında ad yok: %+v", rows)
	}
}
