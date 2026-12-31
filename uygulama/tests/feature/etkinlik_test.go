package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const etkinlikYonetimi = "/yonetim/etkinlikler"

func etkinlikYolu(id int64) string {
	return fmt.Sprintf("%s/%d", etkinlikYonetimi, id)
}

func etkinlikFormu(slug, visibility string) url.Values {
	return url.Values{
		"slug": {slug}, "name": {"Örnek Game Jam " + slug}, "event_year": {"2027"}, "visibility": {visibility},
		"description": {"Örnek açıklama"}, "location": {"Örnek salon"}, "contact_details": {"iletisim@ornek.edu.tr"},
		"rules": {"Örnek kural"}, "application_opens_at": {"2027-03-01T09:00:00+03:00"},
		"application_closes_at": {"2027-03-07T18:00:00+03:00"}, "training_starts_at": {"2027-03-07T18:00:00+03:00"},
		"training_ends_at": {"2027-03-14T18:00:00+03:00"}, "jam_starts_at": {"2027-03-14T18:00:00+03:00"},
		"submission_closes_at": {"2027-03-16T12:00:00+03:00"}, "results_publish_at": {"2027-03-16T12:00:00+03:00"},
	}
}

func etkinlikAdmin(t *testing.T, c *laraveltest.Client) *models.User {
	t.Helper()
	user := kullanici(t, c, "etkinlik-yoneticisi", true, true)
	girisYap(c, user.Email, eskiParola)
	return &user
}

func etkinlikID(t *testing.T, c *laraveltest.Client, slug string) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](c.Context(), "SELECT id FROM events WHERE slug = ?", slug)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func etkinlikOlustur(t *testing.T, c *laraveltest.Client, slug, visibility string) int64 {
	t.Helper()
	response := c.Post(etkinlikYonetimi, etkinlikFormu(slug, visibility))
	id := etkinlikID(t, c, slug)
	response.AssertRedirect(etkinlikYolu(id))
	return id
}

func etkinlikRolVer(c *laraveltest.Client, id int64, email, role string) {
	path := etkinlikYolu(id)
	c.Post(path+"/uyeler", url.Values{"email": {email}, "role": {role}}).AssertRedirect(path)
}

func etkinlikDurum(c *laraveltest.Client, id int64, status string) {
	path := etkinlikYolu(id)
	c.Post(path+"/durum", url.Values{"status": {status}}).AssertRedirect(path)
}

func uyelikID(t *testing.T, c *laraveltest.Client, eventID, userID int64, role string) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](c.Context(), `SELECT id FROM event_memberships
		WHERE event_id = ? AND user_id = ? AND role = ? AND revoked_at IS NULL`, eventID, userID, role)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func veritabaniEtkinlikHatasi(t *testing.T, c *laraveltest.Client, state, query string, args ...any) {
	t.Helper()
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, query, args...)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), state) {
		t.Fatalf("Beklenen PostgreSQL SQLSTATE %s, gelen hata %v", state, err)
	}
}

func TestKabul06OrganizatorDigerEtkinligeErisemez(t *testing.T) {
	// NEDEN: URL'deki etkinlik veya üyelik kimliğini değiştirmek yönetim yetkisi vermemeli.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	u := kullanici(t, c, "a-organizatoru", true, false)
	a := etkinlikOlustur(t, c, "etkinlik-a", "private")
	b := etkinlikOlustur(t, c, "etkinlik-b", "private")
	etkinlikRolVer(c, a, u.Email, "organizer")
	etkinlikRolVer(c, b, u.Email, "judge")
	bMember := uyelikID(t, c, b, u.ID, "judge")
	browser := c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	browser.Get(etkinlikYonetimi).AssertOK().AssertInertia("Etkinlik/Yonetim").
		AssertProp("events.0.id", a).AssertPropMissing("events.1")
	browser.Get(etkinlikYolu(a)).AssertOK().AssertInertia("Etkinlik/Panel").AssertProp("event.id", a)

	other := etkinlikYolu(b)
	browser.Get(other).AssertNotFound()
	browser.Put(other, etkinlikFormu("degistirildi", "public")).AssertNotFound()
	browser.Post(other+"/durum", url.Values{"status": {"published"}}).AssertNotFound()
	browser.Post(other+"/durum", url.Values{"status": {"archived"}}).AssertNotFound()
	browser.Get(other + "/kopyala").AssertNotFound()
	browser.Post(other+"/kopyala", etkinlikFormu("izinsiz-kopya", "public")).AssertNotFound()
	browser.Post(other+"/uyeler", url.Values{"email": {u.Email}, "role": {"organizer"}}).AssertNotFound()
	browser.Delete(fmt.Sprintf("%s/uyeler/%d", other, bMember)).AssertNotFound()
	browser.Delete(fmt.Sprintf("%s/uyeler/%d", etkinlikYolu(a), bMember)).AssertNotFound()
	browser.Post(other+"/ayarlar", url.Values{"key": {"saat_dilimi"}, "value": {`"UTC"`}}).AssertNotFound()
	browser.Post(other+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"1"}}).AssertNotFound()
	browser.Get("/etkinlikler/etkinlik-b").AssertNotFound()
	c.AssertDatabaseHas("events", db.Values{"id": b, "slug": "etkinlik-b", "status": "draft"})
	c.AssertDatabaseHas("event_memberships", db.Values{"id": bMember, "revoked_at": nil})
	c.AssertDatabaseMissing("audit_logs", db.Values{"event_id": b, "actor_user_id": u.ID})
}

func TestJuriVeOrganizatorRolleriEtkinligeGoreDegisir(t *testing.T) {
	// NEDEN: Jüri ve organizatör rolleri aynı hesapta bulunabilir ve yalnız bağlı etkinlikte yetki verir.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	u := kullanici(t, c, "cok-rol", true, false)
	a := etkinlikOlustur(t, c, "juri-etkinligi", "private")
	b := etkinlikOlustur(t, c, "organizator-etkinligi", "private")
	etkinlikRolVer(c, a, u.Email, "judge")
	etkinlikRolVer(c, b, u.Email, "organizer")
	browser := c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	browser.Get(etkinlikYolu(a)).AssertNotFound()
	browser.Get(etkinlikYonetimi + "/yeni").AssertForbidden()
	browser.Post(etkinlikYonetimi, etkinlikFormu("yeni-etkinlik", "private")).AssertForbidden()
	browser.Get(etkinlikYolu(b)).AssertOK().AssertInertia("Etkinlik/Panel").AssertProp("event.id", b)
	form := etkinlikFormu("organizator-etkinligi", "private")
	form.Set("name", "Organizatör güncelledi")
	browser.Put(etkinlikYolu(b), form).AssertRedirect(etkinlikYolu(b))
	etkinlikDurum(browser, b, "published")
	c.AssertDatabaseHas("events", db.Values{"id": b, "name": "Organizatör güncelledi", "status": "published"})
}

func TestSonAktifOrganizatorunRoluGeriAlinamaz(t *testing.T) {
	// NEDEN: Birden fazla organizatör görev alabilmeli ve rol geri alma etkinliği organizatörsüz bırakmamalı.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	ilk := kullanici(t, c, "ilk-organizator", true, false)
	ikinci := kullanici(t, c, "ikinci-organizator", true, false)
	id := etkinlikOlustur(t, c, "cok-organizator", "private")
	path := etkinlikYolu(id)
	etkinlikRolVer(c, id, ilk.Email, "organizer")
	ilkRol := uyelikID(t, c, id, ilk.ID, "organizer")
	ilkTarayici := c.NewBrowser()
	girisYap(ilkTarayici, ilk.Email, eskiParola)
	ilkYol := fmt.Sprintf("%s/uyeler/%d", path, ilkRol)
	ilkTarayici.DeleteJSON(ilkYol, nil).AssertUnprocessable().AssertInvalid("role")
	etkinlikRolVer(ilkTarayici, id, strings.ToUpper(ikinci.Email), "organizer")
	ikinciRol := uyelikID(t, c, id, ikinci.ID, "organizer")
	ilkTarayici.Delete(ilkYol).AssertRedirect("/panelim")
	ilkTarayici.Get(path).AssertNotFound()
	ikinciTarayici := c.NewBrowser()
	girisYap(ikinciTarayici, ikinci.Email, eskiParola)
	ikinciTarayici.Get(path).AssertOK()
	c.DeleteJSON(fmt.Sprintf("%s/uyeler/%d", path, ikinciRol), nil).AssertUnprocessable().AssertInvalid("role")
	c.AssertDatabaseHas("event_memberships", db.Values{"id": ikinciRol, "revoked_at": nil})
}

func TestAktifRolBenzersizGeriAlinanRolYenidenVerilebilir(t *testing.T) {
	// NEDEN: Aktif rol tekrarlanamaz ve eski atama kaydı rol geri verildiğinde korunur.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	u := kullanici(t, c, "etkinlik-jurisi", true, false)
	id := etkinlikOlustur(t, c, "rol-gecmisi", "private")
	path := etkinlikYolu(id)
	etkinlikRolVer(c, id, u.Email, "judge")
	id1 := uyelikID(t, c, id, u.ID, "judge")
	c.PostJSON(path+"/uyeler", map[string]string{"email": u.Email, "role": "judge"}).AssertUnprocessable().AssertInvalid("role")
	veritabaniEtkinlikHatasi(t, c, "23505", `INSERT INTO event_memberships (event_id, user_id, role, public_name)
		VALUES (?, ?, 'judge', 'Örnek jüri')`, id, u.ID)
	c.Delete(fmt.Sprintf("%s/uyeler/%d", path, id1)).AssertRedirect(path)
	etkinlikRolVer(c, id, u.Email, "judge")
	id2 := uyelikID(t, c, id, u.ID, "judge")
	if id1 == id2 {
		t.Fatal("Geçmiş rolün üzerine yazıldı.")
	}
	c.AssertDatabaseMissing("event_memberships", db.Values{"id": id1, "revoked_at": nil})
	c.AssertDatabaseHas("event_memberships", db.Values{"id": id2, "revoked_at": nil})
}

func TestEtkinlikDurumGecisleriVeArsivKorunur(t *testing.T) {
	// NEDEN: Yalnız yayımlanmış etkinlik arşivlenebilir ve arşivde bilgiler sabit kalır.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	id := etkinlikOlustur(t, c, "arsivlenecek", "public")
	path := etkinlikYolu(id)
	c.PostJSON(path+"/durum", map[string]string{"status": "archived"}).AssertUnprocessable().AssertInvalid("status")
	etkinlikDurum(c, id, "published")
	c.PostJSON(path+"/durum", map[string]string{"status": "published"}).AssertUnprocessable().AssertInvalid("status")
	c.PostJSON(path+"/durum", map[string]string{"status": "draft"}).AssertUnprocessable().AssertInvalid("status")
	c.PostJSON(path+"/durum", map[string]string{"status": "archived"}).AssertUnprocessable().AssertInvalid("status")
	arsivIcinZamanaGit(t, c, nil)
	etkinlikDurum(c, id, "archived")
	c.PostJSON(path+"/durum", map[string]string{"status": "published"}).AssertUnprocessable().AssertInvalid("status")
	c.From(path).Put(path, etkinlikFormu("arsivlenecek", "public")).AssertRedirectBackWithErrors("status")
	c.PostJSON(path+"/ayarlar", map[string]string{"key": "saat_dilimi", "value": `"UTC"`}).AssertUnprocessable().AssertInvalid("status")
	c.PostJSON(path+"/kontenjanlar", map[string]any{"category": "programci", "capacity": 1}).AssertUnprocessable().AssertInvalid("status")
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE events SET name = 'Değişti' WHERE id = ?", id)
	veritabaniEtkinlikHatasi(t, c, "23514", "DELETE FROM events WHERE id = ?", id)
	c.AssertDatabaseHas("events", db.Values{"id": id, "status": "archived"})
}

func TestAsamaTarihleriFormdaVeVeritabanindaSiraliOlmali(t *testing.T) {
	// NEDEN: Geçersiz aşama sırası formdan ve doğrudan veritabanından reddedilmeli.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	c.Get(etkinlikYonetimi + "/yeni").AssertOK().AssertInertia("Etkinlik/Form")
	form := etkinlikFormu("yanlis-tarih", "private")
	form.Set("application_closes_at", form.Get("application_opens_at"))
	c.From(etkinlikYonetimi+"/yeni").Post(etkinlikYonetimi, form).AssertRedirectBackWithErrors("dates")
	c.AssertDatabaseMissing("events", db.Values{"slug": "yanlis-tarih"})
	form.Set("application_closes_at", "2027-03-07T18:00:00")
	c.From(etkinlikYonetimi+"/yeni").Post(etkinlikYonetimi, form).AssertRedirectBackWithErrors("application_closes_at")
	id := etkinlikOlustur(t, c, "dogru-tarih", "private")
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE events SET application_closes_at = application_opens_at WHERE id = ?", id)
	c.From(etkinlikYonetimi+"/yeni").Post(etkinlikYonetimi, etkinlikFormu("dogru-tarih", "private")).AssertRedirectBackWithErrors("slug")
}

func TestEtkinlikKopyasiAyarlariKotalariVeYeniTarihleriAlir(t *testing.T) {
	// NEDEN: Yeni taslağa eski üyelik veya kabul sayısı taşınmamalı ve arşiv kaynak korunmalı.
	c := tests.New(t)
	admin := etkinlikAdmin(t, c)
	u := kullanici(t, c, "kopyalayan-organizator", true, false)
	j := kullanici(t, c, "eski-juri", true, false)
	a := etkinlikOlustur(t, c, "onceki-etkinlik", "public")
	base := etkinlikYolu(a)
	etkinlikRolVer(c, a, u.Email, "organizer")
	etkinlikRolVer(c, a, j.Email, "judge")
	c.Post(base+"/ayarlar", url.Values{"key": {"saat_dilimi"}, "value": {`"Europe/Istanbul"`}}).AssertRedirect(base)
	c.Post(base+"/ayarlar", url.Values{"key": {"basvuru_sonuc_tarihi"}, "value": {`"2027-03-10T12:00:00+03:00"`}}).AssertRedirect(base)
	c.Post(base+"/kontenjanlar", url.Values{"category": {"tasarimci"}, "capacity": {"10"}}).AssertRedirect(base)
	if _, err := db.Exec(c.Context(), "UPDATE event_quotas SET accepted_count = 3 WHERE event_id = ?", a); err != nil {
		t.Fatal(err)
	}
	etkinlikDurum(c, a, "published")
	arsivIcinZamanaGit(t, c, nil)
	etkinlikDurum(c, a, "archived")
	browser := c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	browser.Get(base+"/kopyala").AssertOK().AssertInertia("Etkinlik/Form").AssertProp("source.id", a)
	form := etkinlikFormu("yeni-kopya", "private")
	form.Set("event_year", "2028")
	for key, values := range form {
		if strings.HasSuffix(key, "_at") {
			form.Set(key, strings.Replace(values[0], "2027", "2028", 1))
		}
	}
	resp := browser.Post(base+"/kopyala", form)
	b := etkinlikID(t, c, "yeni-kopya")
	resp.AssertRedirect(etkinlikYolu(b))
	browser.Get(etkinlikYolu(b)).AssertOK().AssertInertia("Etkinlik/Panel").AssertProp("event.copied_from_event_id", a)
	c.AssertDatabaseHas("events", db.Values{"id": b, "event_year": 2028, "status": "draft", "visibility": "public",
		"copied_from_event_id": a, "name": "Örnek Game Jam onceki-etkinlik"})
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": b, "category": "tasarimci", "capacity": 10, "accepted_count": 0})
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": a, "category": "tasarimci", "capacity": 10, "accepted_count": 3})
	c.AssertDatabaseHas("event_memberships", db.Values{"event_id": b, "user_id": u.ID, "role": "organizer"})
	c.AssertDatabaseMissing("event_memberships", db.Values{"event_id": b, "user_id": j.ID})
	c.AssertDatabaseHas("events", db.Values{"id": a, "status": "archived", "event_year": 2027})
	match, err := db.SelectOne[bool](c.Context(), `SELECT
		(SELECT value FROM event_settings WHERE event_id = ? AND setting_key = 'saat_dilimi') =
		(SELECT value FROM event_settings WHERE event_id = ? AND setting_key = 'saat_dilimi')
		AND (SELECT application_opens_at = '2028-03-01T06:00:00Z'::timestamptz FROM events WHERE id = ?)`, a, b, b)
	if err != nil || !match {
		t.Fatalf("Kopyanın ayarları veya yeni tarihleri yanlış: %v", err)
	}
	// Geçen yılın sonuç tarihi taşınırsa yeni adaylar kararı verildiği an görür.
	c.AssertDatabaseMissing("event_settings", db.Values{"event_id": b, "setting_key": "basvuru_sonuc_tarihi"})
	c.AssertDatabaseHas("audit_logs", db.Values{"event_id": b, "actor_user_id": u.ID, "action": "etkinlik_kopyalandi"})
	form.Set("slug", "yonetici-kopyasi")
	adminResp := c.Post(base+"/kopyala", form)
	adminCopy := etkinlikID(t, c, "yonetici-kopyasi")
	adminResp.AssertRedirect(etkinlikYolu(adminCopy))
	c.AssertDatabaseMissing("event_memberships", db.Values{"event_id": adminCopy, "user_id": admin.ID})
}

func TestEtkinlikAyarlariVeKapasiteDogrulanir(t *testing.T) {
	// NEDEN: Dinamik ayarlar geçerli şemayı korumalı ve kabul edilen kişi sayısı kapasiteyi aşmamalı.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	id := etkinlikOlustur(t, c, "ayarlanabilir", "private")
	path := etkinlikYolu(id)
	c.PostJSON(path+"/ayarlar", map[string]string{"key": "bilinmeyen", "value": "1"}).AssertUnprocessable().AssertInvalid("key")
	for _, test := range []struct{ key, valid, invalid string }{
		{"saat_dilimi", `"Europe/Istanbul"`, `"Mars/Olympus"`},
		{"basvuru_sonuc_tarihi", `"2027-03-10T12:00:00+03:00"`, `"10.03.2027"`},
		{"takim_boyutu", `{"min":2,"max":4}`, `{"min":4,"max":2}`},
		{"oncelikli_siniflar", `[3,4]`, `[3,null]`},
		{"devam_esigi_yuzde", `80`, `80.5`}, // Faz 3b: devam eşiği tam sayı yüzde
	} {
		c.Post(path+"/ayarlar", url.Values{"key": {test.key}, "value": {test.valid}}).AssertRedirect(path)
		c.PostJSON(path+"/ayarlar", map[string]string{"key": test.key, "value": test.invalid}).AssertUnprocessable().AssertInvalid("value")
		c.AssertDatabaseHas("event_settings", db.Values{"event_id": id, "setting_key": test.key})
	}
	c.Post(path+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"4"}}).AssertRedirect(path)
	c.Post(path+"/kontenjanlar", url.Values{"category": {"Ses tasarımı"}, "capacity": {"0"}}).AssertRedirect(path)
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": id, "category": "Ses tasarımı", "capacity": 0})
	c.PostJSON(path+"/kontenjanlar", map[string]any{"category": "programci"}).AssertUnprocessable().AssertInvalid("capacity")
	if _, err := db.Exec(c.Context(), "UPDATE event_quotas SET accepted_count = 3 WHERE event_id = ? AND category = 'programci'", id); err != nil {
		t.Fatal(err)
	}
	c.PostJSON(path+"/kontenjanlar", map[string]any{"category": "programci", "capacity": 2}).
		AssertUnprocessable().AssertJSONPath("errors.capacity.0", "Kapasite kabul edilen kişi sayısının altına indirilemez.")
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE event_quotas SET capacity = 2 WHERE event_id = ? AND category = 'programci'", id)
	c.Post(path+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"3"}}).AssertRedirect(path)
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": id, "category": "programci", "capacity": 3, "accepted_count": 3})
}

func TestMisafirYalnizYayindaVeAcikEtkinligiGorur(t *testing.T) {
	// NEDEN: Kamu listesinden ve slug adresinden taslak, özel, arşiv ve yönetim alanları sızmamalı.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	u := kullanici(t, c, "etkinlik-katilimcisi", true, false)
	draft := c.Create(factories.Event.State(func(_ *factory.Faker, event *models.Event) {
		event.Visibility = models.EventPublic
	}))
	p := etkinlikOlustur(t, c, "ozel-yayin", "private")
	a := etkinlikOlustur(t, c, "acik-arsiv", "public")
	gizli := etkinlikOlustur(t, c, "ozel-arsiv", "private")
	y := etkinlikOlustur(t, c, "acik-yayin", "public")
	etkinlikRolVer(c, y, u.Email, "participant")
	etkinlikDurum(c, p, "published")
	etkinlikDurum(c, a, "published")
	etkinlikDurum(c, gizli, "published")
	arsivIcinZamanaGit(t, c, nil)
	etkinlikDurum(c, a, "archived")
	etkinlikDurum(c, gizli, "archived")
	etkinlikDurum(c, y, "published")
	guest := c.NewBrowser()
	guest.Get("/etkinlikler").AssertOK().AssertInertia("Etkinlik/Liste").
		AssertProp("user", nil).AssertProp("events.0.slug", "acik-yayin").AssertPropMissing("events.1")
	for _, slug := range []string{draft.Slug, "ozel-yayin", "ozel-arsiv", "bulunamayan"} {
		guest.Get("/etkinlikler/" + slug).AssertNotFound()
	}
	guest.Get("/etkinlikler/acik-arsiv").AssertRedirect("/arsiv/acik-arsiv")
	guest.Get("/etkinlikler/acik-yayin").AssertOK().AssertInertia("Etkinlik/Detay").
		AssertProp("event.name", "Örnek Game Jam acik-yayin").AssertProp("event.time_zone", "UTC").
		AssertProp("event.contact_details", "iletisim@ornek.edu.tr").AssertPropMissing("event.id").AssertPropMissing("event.copied_from_event_id")
	guest.Get(etkinlikYolu(y)).AssertRedirect("/giris")
	browser := c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	browser.Get(etkinlikYolu(y)).AssertNotFound()
	browser.Get(etkinlikYonetimi).AssertForbidden()
	browser.Get("/etkinlikler/acik-yayin").AssertOK().AssertInertia("Etkinlik/Detay").
		AssertProp("user.can_manage_events", false)
}

func TestEtkinlikDegisiklikleriEtkinlikKimlikliDenetimBirakir(t *testing.T) {
	// NEDEN: Yönetim işlemlerinin kaydında aktör ve doğru etkinlik bulunmalı.
	c := tests.New(t)
	admin := etkinlikAdmin(t, c)
	u := kullanici(t, c, "denetlenen-juri", true, false)
	id := etkinlikOlustur(t, c, "denetlenen-etkinlik", "private")
	path := etkinlikYolu(id)
	c.Put(path, etkinlikFormu("denetlenen-etkinlik", "public")).AssertRedirect(path)
	etkinlikRolVer(c, id, u.Email, "judge")
	member := uyelikID(t, c, id, u.ID, "judge")
	c.Delete(fmt.Sprintf("%s/uyeler/%d", path, member)).AssertRedirect(path)
	c.Post(path+"/ayarlar", url.Values{"key": {"saat_dilimi"}, "value": {`"UTC"`}}).AssertRedirect(path)
	c.Post(path+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"3"}}).AssertRedirect(path)
	etkinlikDurum(c, id, "published")
	arsivIcinZamanaGit(t, c, nil)
	etkinlikDurum(c, id, "archived")
	for _, action := range []string{"etkinlik_olusturuldu", "etkinlik_duzenlendi", "etkinlik_rolu_verildi",
		"etkinlik_rolu_geri_alindi", "etkinlik_ayari_kaydedildi", "etkinlik_kontenjani_kaydedildi", "etkinlik_durumu_degisti"} {
		c.AssertDatabaseHas("audit_logs", db.Values{"event_id": id, "actor_user_id": admin.ID, "action": action})
	}
	count, err := db.SelectOne[int](c.Context(), `SELECT count(*) FROM audit_logs WHERE event_id = ? AND action = 'etkinlik_durumu_degisti'`, id)
	if err != nil || count != 2 {
		t.Fatalf("İki durum geçişi için ayrı kayıt bekleniyor: %d, %v", count, err)
	}
}

func TestEtkinlikDenetimiYazilamazsaIslemGeriAlinir(t *testing.T) {
	// NEDEN: Denetim başarısız olursa oluşturma, durum değişikliği ve kopya commit edilmemeli.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	id := etkinlikOlustur(t, c, "geri-alma-kaynagi", "private")
	if _, err := db.Exec(c.Context(), `ALTER TABLE audit_logs ADD CONSTRAINT test_etkinlik_denetimi
		CHECK (event_id IS NULL) NOT VALID`); err != nil {
		t.Fatal(err)
	}
	c.Post(etkinlikYonetimi, etkinlikFormu("geri-alinan-olusturma", "private")).AssertStatus(500)
	c.Post(etkinlikYolu(id)+"/kopyala", etkinlikFormu("geri-alinan-kopya", "private")).AssertStatus(500)
	c.Post(etkinlikYolu(id)+"/durum", url.Values{"status": {"published"}}).AssertStatus(500)
	c.AssertDatabaseMissing("events", db.Values{"slug": "geri-alinan-olusturma"})
	c.AssertDatabaseMissing("events", db.Values{"slug": "geri-alinan-kopya"})
	c.AssertDatabaseHas("events", db.Values{"id": id, "status": "draft"})
}
