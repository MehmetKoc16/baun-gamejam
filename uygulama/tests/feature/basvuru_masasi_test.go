// NEDEN: Aday dosyası sırası, toplu değerlendirme, yetki ve Türkçe arama yönetim ekranının akışını belirler.
package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/tests"
)

type basvuruMasasiHazirligi struct {
	admin   *laraveltest.Client
	org     *laraveltest.Client
	mail    *mailtest.Fake
	path    string
	eventID int64
	first   int64
	second  int64
}

func basvuruMasasiHazirla(t *testing.T, kararPenceresi bool) basvuruMasasiHazirligi {
	t.Helper()
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	const slug = "basvuru-masasi"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "masa-organizator", true, false)
	etkinlikRolVer(c, eventID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	first := ozelBasvuruGonder(t, c, epostalar, slug, "masa1@"+ornekEpostaAlani, "İpek Işık", "20274001", "programci", 2, facID, deptID, "")
	second := ozelBasvuruGonder(t, c, epostalar, slug, "masa2@"+ornekEpostaAlani, "Umut Kılıç", "20274002", "programci", 3, facID, deptID, "")
	ozelBasvuruGonder(t, c, epostalar, slug, "masa3@"+ornekEpostaAlani, "Özge İnce", "20274003", "tasarimci", 3, facID, deptID, "")

	browser := c.NewBrowser()
	girisYap(browser, org.Email, eskiParola)
	if kararPenceresi {
		zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{browser: org.Email})
	}
	return basvuruMasasiHazirligi{admin: c, org: browser, mail: epostalar, eventID: eventID, path: etkinlikYolu(eventID) + "/basvurular", first: first, second: second}
}

func TestBasvuruMasasiIlkKararsiziAcarVeKararlarBitinceKadroGosterir(t *testing.T) {
	m := basvuruMasasiHazirla(t, true)
	m.org.Get(m.path).AssertOK().AssertInertia("Etkinlik/Basvurular").
		AssertProp("selectedCategory", "programci").
		AssertProp("current.application.id", m.first).
		AssertProp("queue.0.id", m.first).
		AssertProp("queue.1.id", m.second).
		AssertPropMissing("queue.0.student_number").
		AssertProp("quotas.0.pending", 2)

	kadroYolu := m.path + "?kategori=programci&gorunum=kadro"
	m.org.Get(kadroYolu).AssertOK().AssertProp("current", nil).AssertProp("quotas.0.pending", 2)
	firstURL := fmt.Sprintf("%s/%d", m.path, m.first)
	secondURL := fmt.Sprintf("%s/%d", m.path, m.second)
	m.org.Post(firstURL+"/degerlendir", url.Values{"outcome": {"selected"}}).AssertRedirect(secondURL)
	m.org.Post(secondURL+"/degerlendir", url.Values{"outcome": {"selected"}}).AssertRedirect(kadroYolu)

	m.org.Get(m.path+"?kategori=programci").AssertOK().AssertInertia("Etkinlik/Basvurular").
		AssertProp("current", nil).AssertProp("quotas.0.selected", 2).AssertProp("quotas.0.pending", 0)
	m.org.Get(m.path).AssertOK().AssertProp("selectedCategory", "tasarimci")
}

func TestBasvuruMasasiPuanNotVeKarariBirlikteKaydedipSiradakineGecer(t *testing.T) {
	m := basvuruMasasiHazirla(t, true)
	criteria := kriterYayinla(t, m.org, m.eventID,
		`[{"key":"genel","label":"Genel","max_score":"10","weight":"100"}]`)
	firstURL := fmt.Sprintf("%s/%d", m.path, m.first)
	secondURL := fmt.Sprintf("%s/%d", m.path, m.second)
	m.org.Post(firstURL+"/degerlendir", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"8"}]`, criteria[0])},
		"note":        {"Ekip çalışmasına yatkın."},
		"outcome":     {"selected"},
	}).AssertRedirect(secondURL).AssertFlash("notice", "İpek Işık: Asil. Kaydedildi.")
	m.admin.AssertDatabaseHas("application_scores", db.Values{"application_id": m.first, "criterion_id": criteria[0], "score": "8.00"})
	m.admin.AssertDatabaseHas("application_notes", db.Values{"application_id": m.first, "body": "Ekip çalışmasına yatkın."})
	m.admin.AssertDatabaseHas("selection_decisions", db.Values{
		"application_id": m.first, "outcome": "selected", "reason": "Aday dosyası incelendi, asil seçildi.",
	})
	m.org.Get(secondURL).AssertOK().AssertInertia("Etkinlik/BasvuruDetay").
		AssertProp("queue.0.id", m.first).AssertProp("queue.0.scored_by_me", true).
		AssertProp("queue.0.total_score", "80.00").
		AssertProp("queue.1.scored_by_me", false)
}

func TestBasvuruMasasiGerekcesizRettePuanVeNotuDaGeriAlir(t *testing.T) {
	m := basvuruMasasiHazirla(t, true)
	criteria := kriterYayinla(t, m.org, m.eventID,
		`[{"key":"genel","label":"Genel","max_score":"10","weight":"100"}]`)
	detail := fmt.Sprintf("%s/%d", m.path, m.first)
	m.org.From(detail).Post(detail+"/degerlendir", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"8"}]`, criteria[0])},
		"note":        {"Bu not kaydedilmemeli."},
		"outcome":     {"rejected"},
	}).AssertRedirectBackWithErrors("reason")
	m.admin.AssertDatabaseMissing("application_scores", db.Values{"application_id": m.first})
	m.admin.AssertDatabaseMissing("application_notes", db.Values{"application_id": m.first})
	m.admin.AssertDatabaseMissing("selection_decisions", db.Values{"application_id": m.first})

	m.org.From(detail).Post(detail+"/degerlendir", url.Values{}).AssertRedirectBackWithErrors("review")
}

func TestBasvuruMasasiBaskaEtkinliginAdayiniVeYetkisizKullaniciyiReddeder(t *testing.T) {
	m := basvuruMasasiHazirla(t, false)
	otherID := basvuruEtkinligiHazirla(t, m.admin, "baska-basvuru-masasi")
	facID, deptID := fakulteVeBolumOlustur(t, m.admin)
	other := ozelBasvuruGonder(t, m.admin, m.mail, "baska-basvuru-masasi", "masa4@"+ornekEpostaAlani, "Başka Aday", "20274004", "programci", 2, facID, deptID, "")
	data := url.Values{"note": {"Yetkisiz not."}}
	foreignURL := fmt.Sprintf("%s/%d", m.path, other)
	m.org.Get(foreignURL).AssertNotFound()
	m.org.Post(foreignURL+"/degerlendir", data).AssertNotFound()
	m.org.Get(etkinlikYolu(otherID) + "/basvurular").AssertNotFound()

	detail := fmt.Sprintf("%s/%d", m.path, m.first)
	m.admin.Post(detail+"/degerlendir", data).AssertNotFound()
	m.admin.AssertDatabaseMissing("application_notes", db.Values{"body": "Yetkisiz not."})
}

func TestBasvuruMasasiAdiVeNumarayiTumKategorilerdeTurkceArar(t *testing.T) {
	m := basvuruMasasiHazirla(t, false)
	for _, search := range []string{"ipek ışık", "İPEK IŞIK", "74001"} {
		query := url.Values{"ara": {search}, "kategori": {"tasarimci"}}
		m.org.Get(m.path+"?"+query.Encode()).AssertOK().AssertInertia("Etkinlik/Basvurular").
			AssertProp("applications.0.id", m.first).AssertPropMissing("applications.1").
			AssertProp("current", nil)
	}
	m.org.Get(m.path+"?"+url.Values{"ara": {"ipek işik"}}.Encode()).AssertOK().AssertProp("applications", []any{})
}

func TestBasvuruMasasiKapaliPenceredeEksikPuanliAdayaGecer(t *testing.T) {
	m := basvuruMasasiHazirla(t, false)
	criteria := kriterYayinla(t, m.org, m.eventID,
		`[{"key":"genel","label":"Genel","max_score":"10","weight":"50"},{"key":"teknik","label":"Teknik","max_score":"10","weight":"50"}]`)
	firstURL := fmt.Sprintf("%s/%d", m.path, m.first)
	secondURL := fmt.Sprintf("%s/%d", m.path, m.second)
	m.org.Post(firstURL+"/degerlendir", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"7"}]`, criteria[0])},
	}).AssertRedirect(secondURL)
	m.org.Get(secondURL).AssertOK().AssertProp("queue.0.has_score", true).AssertProp("queue.0.scored_by_me", false)
	m.org.Post(secondURL+"/degerlendir", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"8"},{"criterion_id":%d,"score":"9"}]`, criteria[0], criteria[1])},
	}).AssertRedirect(firstURL)
	m.org.Get(firstURL).AssertOK().
		AssertProp("queue.0.id", m.first).
		AssertProp("queue.1.id", m.second).
		AssertProp("queue.1.scored_by_me", true)
}
