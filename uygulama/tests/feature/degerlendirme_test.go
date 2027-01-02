package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/jobs"
	"app/tests"
)

func zamanaGitVeGirisYap(t *testing.T, c *laraveltest.Client, rfc3339 string, browsers map[*laraveltest.Client]string) {
	t.Helper()
	at, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		t.Fatal(err)
	}
	c.TravelTo(at)
	adminVar, err := db.Table("users").WhereEq("email", "etkinlik-yoneticisi@ornek.edu.tr").Exists(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Oturum hâlâ açıksa giriş sayfası yönlendirir; önce çıkış yap (oturum yoksa etkisizdir).
	if adminVar {
		c.Post("/cikis", url.Values{})
		girisYap(c, "etkinlik-yoneticisi@ornek.edu.tr", eskiParola)
	}
	for browser, email := range browsers {
		browser.Post("/cikis", url.Values{})
		girisYap(browser, email, eskiParola)
	}
}

func kriterYayinla(t *testing.T, org *laraveltest.Client, eventID int64, criteriaJSON string) []int64 {
	t.Helper()
	path := etkinlikYolu(eventID) + "/kriterler"
	org.Post(path, url.Values{"criteria_json": {criteriaJSON}}).AssertRedirect(path)
	ids, err := db.Select[int64](org.Context(), `SELECT id FROM evaluation_criteria
		WHERE event_id = ? AND rubric_version = (SELECT max(rubric_version) FROM evaluation_criteria WHERE event_id = ?)
		ORDER BY id`, eventID, eventID)
	if err != nil || len(ids) == 0 {
		t.Fatalf("kriterler yüklenemedi: %v", err)
	}
	return ids
}

func ozelBasvuruGonder(t *testing.T, c *laraveltest.Client, epostalar *mailtest.Fake, slug, email, ad, ogrenciNo, kategori string, sinif int, facultyID, deptID int64, github string) int64 {
	t.Helper()
	browser := c.NewBrowser()
	basvuranOturumuAc(t, browser, epostalar, slug, email)
	values := basvuruFormuDegerleri(facultyID, deptID, ogrenciNo, kategori)
	values.Set("full_name", ad)
	values.Set("class_year", strconv.Itoa(sinif))
	if github != "" {
		values.Set("answers_json", fmt.Sprintf(`{"github":%q,"motivasyon":"Katılmak istiyorum"}`, github))
	} else {
		values.Set("answers_json", `{"motivasyon":"Katılmak istiyorum"}`)
	}
	return basvuruGonder(t, browser, slug, values, ornekPDF())
}

func TestKriterSurumuAgirlikToplamiYuzOlmazsaReddedilirVeEskiSurumDegistirilemez(t *testing.T) {
	// NEDEN: Ağırlık toplamı tam 100 olmayan kriter sürümü atomik olarak reddedilmeli ve yayınlanan sürümler değiştirilememeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kriter-test")
	org := kullanici(t, c, "kriter-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	path := etkinlikYolu(evID) + "/kriterler"

	// Ağırlık toplamı 90 -> reddedilir ve hiçbir satır eklenmez.
	orgBrowser.From(path).Post(path, url.Values{
		"criteria_json": {`[{"key":"teknik","label":"Teknik","max_score":"10","weight":"60"},{"key":"tasarim","label":"Tasarım","max_score":"10","weight":"30"}]`},
	}).AssertRedirectBackWithErrors("criteria")
	c.AssertDatabaseEmpty("evaluation_criteria")

	// Sistem yöneticisi (organizer değil) kriter yayınlayamaz (404).
	c.Post(path, url.Values{
		"criteria_json": {`[{"key":"teknik","label":"Teknik","max_score":"10","weight":"100"}]`},
	}).AssertNotFound()

	// Geçerli toplam 100 -> v1 yayınlanır ve aktif_kriter_surumu ayarlanır.
	ids := kriterYayinla(t, orgBrowser, evID, `[{"key":"teknik","label":"Teknik","max_score":"10","weight":"60"},{"key":"motivasyon","label":"Motivasyon","max_score":"20","weight":"40"}]`)
	c.AssertDatabaseHas("event_settings", db.Values{"event_id": evID, "setting_key": "aktif_kriter_surumu", "value": "1"})

	// Eski sürüm satırı UPDATE veya DELETE edilemez (trigger 23514).
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE evaluation_criteria SET weight = 50 WHERE id = ?", ids[0])
	veritabaniEtkinlikHatasi(t, c, "23514", "DELETE FROM evaluation_criteria WHERE id = ?", ids[0])
}

func TestPuanlamaYetkisiVeBaskaOrganizatorPuaniniKoruma(t *testing.T) {
	// NEDEN: Organizatör yalnız kendi etkinliğinde kendi puan satırını yazabilmeli; başka organizatör veya sistem yöneticisi müdahale edememeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evA := basvuruEtkinligiHazirla(t, c, "puan-yetki-a")
	evB := basvuruEtkinligiHazirla(t, c, "puan-yetki-b")

	orgA1 := kullanici(t, c, "puan-org-a1", true, false)
	orgA2 := kullanici(t, c, "puan-org-a2", true, false)
	orgB := kullanici(t, c, "puan-org-b", true, false)
	etkinlikRolVer(c, evA, orgA1.Email, "organizer")
	etkinlikRolVer(c, evA, orgA2.Email, "organizer")
	etkinlikRolVer(c, evB, orgB.Email, "organizer")
	basvuruPenceresineGit(t, c)

	appA := ozelBasvuruGonder(t, c, epostalar, "puan-yetki-a", "puan1@"+ornekEpostaAlani, "Aday Bir", "20271001", "programci", 3, facID, deptID, "")
	appB := ozelBasvuruGonder(t, c, epostalar, "puan-yetki-b", "puan2@"+ornekEpostaAlani, "Aday İki", "20271002", "programci", 3, facID, deptID, "")

	bA1 := c.NewBrowser()
	bA2 := c.NewBrowser()
	bB := c.NewBrowser()
	girisYap(bA1, orgA1.Email, eskiParola)
	girisYap(bA2, orgA2.Email, eskiParola)
	girisYap(bB, orgB.Email, eskiParola)

	critA := kriterYayinla(t, bA1, evA, `[{"key":"genel","label":"Genel","max_score":"10","weight":"100"}]`)

	scoreURL := fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(evA), appA)
	bA1.Post(scoreURL, url.Values{"criterion_id": {strconv.FormatInt(critA[0], 10)}, "score": {"8"}}).
		AssertRedirect(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evA), appA))

	scoreRowID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM application_scores WHERE application_id = ? AND organizer_user_id = ?`, appA, orgA1.ID)
	if err != nil {
		t.Fatal(err)
	}

	// OrgA2, OrgA1'in puan satırını PUT ile değiştiremez (404).
	bA2.Put(fmt.Sprintf("%s/%d", scoreURL, scoreRowID), url.Values{"score": {"1"}}).AssertNotFound()
	// OrgA2, organizer_user_id göndererek OrgA1 adına yazamaz (404).
	bA2.Post(scoreURL, url.Values{
		"organizer_user_id": {strconv.FormatInt(orgA1.ID, 10)},
		"criterion_id":      {strconv.FormatInt(critA[0], 10)},
		"score":             {"1"},
	}).AssertNotFound()
	c.AssertDatabaseHas("application_scores", db.Values{"id": scoreRowID, "score": "8.00"})

	// Başka etkinliğin başvurusuna puan girişimi 404 döner.
	bA1.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(evA), appB), url.Values{
		"criterion_id": {strconv.FormatInt(critA[0], 10)},
		"score":        {"5"},
	}).AssertNotFound()
	bB.Post(scoreURL, url.Values{
		"criterion_id": {strconv.FormatInt(critA[0], 10)},
		"score":        {"5"},
	}).AssertNotFound()

	// Sistem yöneticisi etkinliğe organizer atanmadığı için puan veremez (404).
	c.Post(scoreURL, url.Values{
		"criterion_id": {strconv.FormatInt(critA[0], 10)},
		"score":        {"5"},
	}).AssertNotFound()
}

func TestPuanAzamiSiniriAsarsaReddedilir(t *testing.T) {
	// NEDEN: Azami puanı aşan giriş hem uygulama doğrulamasında hem de veritabanı CHECK kısıtında reddedilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "puan-sinir")
	org := kullanici(t, c, "sinir-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	appID := ozelBasvuruGonder(t, c, epostalar, "puan-sinir", "sinir@"+ornekEpostaAlani, "Sınır Adayı", "20271101", "programci", 2, facID, deptID, "")
	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	crit := kriterYayinla(t, orgBrowser, evID, `[{"key":"kod","label":"Kod","max_score":"10","weight":"100"}]`)

	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)
	orgBrowser.From(detailURL).Post(detailURL+"/puanlar", url.Values{
		"criterion_id": {strconv.FormatInt(crit[0], 10)},
		"score":        {"10.50"},
	}).AssertRedirectBackWithErrors("score")
	c.AssertDatabaseEmpty("application_scores")

	// DB CHECK kısıtını iç transaction içinde doğrula.
	veritabaniEtkinlikHatasi(t, c, "23514", `INSERT INTO application_scores
		(event_id, application_id, organizer_user_id, criterion_id, max_score, score)
		VALUES (?, ?, ?, ?, 10.00, 11.00)`, evID, appID, org.ID, crit[0])
}

func TestToplamPuanIkiOrganizatorluOrnekteDogruHesaplanir(t *testing.T) {
	// NEDEN: Toplam puan her organizatörün ağırlıklı yüzdesinin ortalaması olmalı ve denetimde ham puan değeri bulunmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "puan-hesap")

	org1 := kullanici(t, c, "hesap-org1", true, false)
	org2 := kullanici(t, c, "hesap-org2", true, false)
	etkinlikRolVer(c, evID, org1.Email, "organizer")
	etkinlikRolVer(c, evID, org2.Email, "organizer")
	basvuruPenceresineGit(t, c)

	appID := ozelBasvuruGonder(t, c, epostalar, "puan-hesap", "hesap@"+ornekEpostaAlani, "Hesap Adayı", "20271201", "programci", 3, facID, deptID, "")
	b1 := c.NewBrowser()
	b2 := c.NewBrowser()
	girisYap(b1, org1.Email, eskiParola)
	girisYap(b2, org2.Email, eskiParola)

	// C1: max=10, weight=60; C2: max=20, weight=40
	crit := kriterYayinla(t, b1, evID, `[{"key":"c1","label":"Kriter 1","max_score":"10","weight":"60"},{"key":"c2","label":"Kriter 2","max_score":"20","weight":"40"}]`)
	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)

	// Org1: 8/10*60 + 10/20*40 = 48 + 20 = 68.00
	b1.Post(detailURL+"/puanlar", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"8"},{"criterion_id":%d,"score":"10"}]`, crit[0], crit[1])},
	}).AssertRedirect(detailURL)
	// Org2: 10/10*60 + 15/20*40 = 60 + 30 = 90.00 -> ortalama = 79.00
	b2.Post(detailURL+"/puanlar", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"10"},{"criterion_id":%d,"score":"15"}]`, crit[0], crit[1])},
	}).AssertRedirect(detailURL)

	b1.Get(detailURL).AssertOK().
		AssertProp("evaluation.total_score", "79.00").
		AssertProp("evaluation.scorer_count", 2)

	// Denetim kaydında puan değeri olmamalı.
	snaps, err := db.Select[string](c.Context(), `SELECT coalesce(after_state::text, '') FROM audit_logs WHERE event_id = ? AND action = 'basvuru_puanlandi'`, evID)
	if err != nil || len(snaps) < 4 {
		t.Fatalf("puan denetim kayıtları eksik: len=%d err=%v", len(snaps), err)
	}
	// Kimlik numaraları (criterion_id 15 gibi) rastgele puanla çakışabilir; metin değil anahtarlar denetlenir.
	for _, snap := range snaps {
		var state map[string]any
		if snap != "" {
			if err := json.Unmarshal([]byte(snap), &state); err != nil {
				t.Fatalf("denetim durumu çözülemedi: %v", err)
			}
		}
		for key := range state {
			if key != "criterion_id" && key != "application_id" {
				t.Fatalf("puan değeri denetim kaydına sızdı: %s", snap)
			}
		}
	}
}

func TestKategoriDegisinceEskiPuanSilinir(t *testing.T) {
	// NEDEN: Programcı olarak puanlanan aday kategorisini değiştirince eski puanıyla yeni kategoride sıralanmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "puan-kategori")
	org := kullanici(t, c, "puan-kategori-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	aday := c.NewBrowser()
	basvuranOturumuAc(t, aday, epostalar, "puan-kategori", "kategori@"+ornekEpostaAlani)
	values := basvuruFormuDegerleri(facID, deptID, "20271301", "programci")
	appID := basvuruGonder(t, aday, "puan-kategori", values, ornekPDF())

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	crit := kriterYayinla(t, orgBrowser, evID, `[{"key":"c1","label":"Kriter 1","max_score":"10","weight":"100"}]`)
	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)
	orgBrowser.Post(detailURL+"/puanlar", url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"8"}]`, crit[0])},
	}).AssertRedirect(detailURL)

	guncelle := "/etkinlikler/puan-kategori/basvurum"
	values.Set("phone", "05559998877")
	aday.Upload(guncelle+"/guncelle", values).AssertRedirect(guncelle)
	c.AssertDatabaseCount("application_scores", 1)

	values.Set("category", "tasarimci")
	aday.Upload(guncelle+"/guncelle", values).AssertRedirect(guncelle)
	c.AssertDatabaseHas("applications", db.Values{"id": appID, "category": "tasarimci"})
	c.AssertDatabaseEmpty("application_scores")
	c.AssertDatabaseHas("audit_logs", db.Values{"event_id": evID, "action": "basvuru_puanlari_sifirlandi"})
}

func TestOzelNotBaskaOrganizatoreGorunmezAyarAcilincaGorunur(t *testing.T) {
	// NEDEN: Organizatör notları varsayılan olarak yazarına özel olmalı, notlar_paylasimli açılınca diğer organizatör görebilmeli ve not metni denetime yazılmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "ozel-not")

	org1 := kullanici(t, c, "not-org1", true, false)
	org2 := kullanici(t, c, "not-org2", true, false)
	etkinlikRolVer(c, evID, org1.Email, "organizer")
	etkinlikRolVer(c, evID, org2.Email, "organizer")
	basvuruPenceresineGit(t, c)

	appID := ozelBasvuruGonder(t, c, epostalar, "ozel-not", "notaday@"+ornekEpostaAlani, "Not Adayı", "20271301", "programci", 2, facID, deptID, "")
	b1 := c.NewBrowser()
	b2 := c.NewBrowser()
	girisYap(b1, org1.Email, eskiParola)
	girisYap(b2, org2.Email, eskiParola)

	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)
	gizliMetin := "Gizli degerlendirme notu 98765"
	b1.Post(detailURL+"/notlar", url.Values{"body": {gizliMetin}}).AssertRedirect(detailURL)

	// Org1 kendi notunu görür, Org2 görmez, sistem yöneticisi görmez.
	b1.Get(detailURL).AssertOK().AssertProp("evaluation.notes.0.body", gizliMetin)
	b2.Get(detailURL).AssertOK().AssertPropMissing("evaluation.notes.0")
	c.Get(detailURL).AssertOK().AssertPropMissing("evaluation.notes.0")
	c.Post(detailURL+"/notlar", url.Values{"body": {"Admin notu"}}).AssertNotFound()

	// Ayar açılınca Org2 notu görebilir.
	b1.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{"key": {"notlar_paylasimli"}, "value": {"true"}}).
		AssertRedirect(etkinlikYolu(evID))
	b2.Get(detailURL).AssertOK().AssertProp("evaluation.notes.0.body", gizliMetin)

	// Denetim kayıtlarında not metni bulunmaz.
	snaps, err := db.Select[string](c.Context(), `SELECT coalesce(before_state::text, '') || coalesce(after_state::text, '') FROM audit_logs WHERE event_id = ? AND action = 'basvuru_notu_eklendi'`, evID)
	if err != nil || len(snaps) == 0 {
		t.Fatalf("not denetim kaydı bulunamadı: %v", err)
	}
	for _, snap := range snaps {
		if strings.Contains(snap, gizliMetin) {
			t.Fatalf("özel not metni denetim kaydına yazıldı: %s", snap)
		}
	}
}

func TestKabul03OncekiYilReddedilenOgrenciOncelikliSiralanir(t *testing.T) {
	// NEDEN: Kabul 03 — önceki etkinlikte son kararı rejected olan öğrenci yeni etkinlikte işaretlenip öncelikli sıralanmalı; önceki kararı selected olan ve aynı etkinlikteki ret sayılmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)

	// 2026 etkinliği (2026-03-16'da sonuçlanır, 2027 etkinliğinin açılışından önce)
	form2026 := etkinlikFormu("jam-2026", "public")
	form2026.Set("event_year", "2026")
	form2026.Set("application_opens_at", "2026-03-01T09:00:00+03:00")
	form2026.Set("application_closes_at", "2026-03-07T18:00:00+03:00")
	form2026.Set("training_starts_at", "2026-03-07T18:00:00+03:00")
	form2026.Set("training_ends_at", "2026-03-14T18:00:00+03:00")
	form2026.Set("jam_starts_at", "2026-03-14T18:00:00+03:00")
	form2026.Set("submission_closes_at", "2026-03-16T12:00:00+03:00")
	form2026.Set("results_publish_at", "2026-03-16T12:00:00+03:00")
	c.Post(etkinlikYonetimi, form2026)
	ev2026 := etkinlikID(t, c, "jam-2026")
	p2026 := etkinlikYolu(ev2026)
	c.Post(p2026+"/ayarlar", url.Values{"key": {"izinli_eposta_alanlari"}, "value": {`["ogr.ornek.edu.tr"]`}}).AssertRedirect(p2026)
	c.Post(p2026+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"5"}}).AssertRedirect(p2026)
	etkinlikDurum(c, ev2026, "published")

	ev2027 := basvuruEtkinligiHazirla(t, c, "jam-2027")
	org := kullanici(t, c, "kabul03-org", true, false)
	etkinlikRolVer(c, ev2026, org.Email, "organizer")
	etkinlikRolVer(c, ev2027, org.Email, "organizer")
	orgBrowser := c.NewBrowser()

	// 2026 başvuru penceresinde A ve B başvurur.
	zamanaGitVeGirisYap(t, c, "2026-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	app2026A := ozelBasvuruGonder(t, c, epostalar, "jam-2026", "aday-a@"+ornekEpostaAlani, "Aday A", "20260001", "programci", 2, facID, deptID, "")
	app2026B := ozelBasvuruGonder(t, c, epostalar, "jam-2026", "aday-b@"+ornekEpostaAlani, "Aday B", "20260002", "programci", 2, facID, deptID, "")

	// 2026 seçim penceresi: A rejected, B önce rejected sonra selected (son karar selected).
	zamanaGitVeGirisYap(t, c, "2026-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", p2026, app2026A), url.Values{
		"outcome": {"rejected"}, "reason": {"Kontenjan dolu"},
	}).AssertRedirect(fmt.Sprintf("%s/basvurular/%d", p2026, app2026A))
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", p2026, app2026B), url.Values{
		"outcome": {"rejected"}, "reason": {"İlk değerlendirme"},
	}).AssertRedirect(fmt.Sprintf("%s/basvurular/%d", p2026, app2026B))
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", p2026, app2026B), url.Values{
		"outcome": {"selected"}, "reason": {"İkinci değerlendirmede kabul"},
	}).AssertRedirect(fmt.Sprintf("%s/basvurular/%d", p2026, app2026B))

	// 2027 başvuru penceresinde A, B ve yeni aday C başvurur.
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	app2027A := ozelBasvuruGonder(t, c, epostalar, "jam-2027", "aday-a@"+ornekEpostaAlani, "Aday A", "20260001", "programci", 3, facID, deptID, "")
	app2027B := ozelBasvuruGonder(t, c, epostalar, "jam-2027", "aday-b@"+ornekEpostaAlani, "Aday B", "20260002", "programci", 3, facID, deptID, "")
	app2027C := ozelBasvuruGonder(t, c, epostalar, "jam-2027", "aday-c@"+ornekEpostaAlani, "Aday C", "20260003", "programci", 3, facID, deptID, "")

	crit := kriterYayinla(t, orgBrowser, ev2027, `[{"key":"puan","label":"Genel","max_score":"100","weight":"100"}]`)
	// A daha düşük puanlı (50), B yüksek puanlı (90), C yüksek puanlı (95).
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(ev2027), app2027A), url.Values{"criterion_id": {strconv.FormatInt(crit[0], 10)}, "score": {"50"}})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(ev2027), app2027B), url.Values{"criterion_id": {strconv.FormatInt(crit[0], 10)}, "score": {"90"}})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(ev2027), app2027C), url.Values{"criterion_id": {strconv.FormatInt(crit[0], 10)}, "score": {"95"}})

	// 2027 seçim penceresinde C'ye aynı etkinlikte ret verilsin; aynı etkinlikteki ret "önceki yıl reddi" sayılmamalı.
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(ev2027), app2027C), url.Values{
		"outcome": {"rejected"}, "reason": {"Aynı etkinlik testi"},
	}).AssertRedirect(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(ev2027), app2027C))

	// Sıralama: A (önceki ret -> 1.), C (95 puan, önceki ret false -> 2.), B (90 puan, önceki ret false -> 3.).
	orgBrowser.Get(etkinlikYolu(ev2027)+"/basvurular").AssertOK().
		AssertProp("applications.0.id", app2027A).
		AssertProp("applications.0.previously_rejected", true).
		AssertProp("applications.1.id", app2027C).
		AssertProp("applications.1.previously_rejected", false).
		AssertProp("applications.2.id", app2027B).
		AssertProp("applications.2.previously_rejected", false)
}

func TestIkinciVeUcuncuSinifOnceligiSiralamayiEtkiler(t *testing.T) {
	// NEDEN: 2. ve 3. sınıf öğrencileri öncelikli sıralanmalı ve öncelik sırası etkinlik ayarıyla değiştirilebilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "sinif-oncelik")
	org := kullanici(t, c, "sinif-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	app1Sinif := ozelBasvuruGonder(t, c, epostalar, "sinif-oncelik", "sinif1@"+ornekEpostaAlani, "Birinci Sınıf", "20272001", "programci", 1, facID, deptID, "")
	app2Sinif := ozelBasvuruGonder(t, c, epostalar, "sinif-oncelik", "sinif2@"+ornekEpostaAlani, "İkinci Sınıf", "20272002", "programci", 2, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	crit := kriterYayinla(t, orgBrowser, evID, `[{"key":"puan","label":"Genel","max_score":"100","weight":"100"}]`)

	// 1. sınıf daha yüksek puan alsa da varsayılan sırada 2. sınıf öne geçer.
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(evID), app1Sinif), url.Values{"criterion_id": {strconv.FormatInt(crit[0], 10)}, "score": {"95"}})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(evID), app2Sinif), url.Values{"criterion_id": {strconv.FormatInt(crit[0], 10)}, "score": {"60"}})

	orgBrowser.Get(etkinlikYolu(evID)+"/basvurular").AssertOK().
		AssertProp("applications.0.id", app2Sinif).
		AssertProp("applications.0.priority_class", true).
		AssertProp("applications.1.id", app1Sinif).
		AssertProp("applications.1.priority_class", false)

	// Öncelik sırası ["puan","onceki_ret","oncelikli_sinif"] yapıldığında yüksek puan öne geçer.
	orgBrowser.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"oncelik_sirasi"},
		"value": {`["puan","onceki_ret","oncelikli_sinif"]`},
	}).AssertRedirect(etkinlikYolu(evID))

	orgBrowser.Get(etkinlikYolu(evID)+"/basvurular").AssertOK().
		AssertProp("applications.0.id", app1Sinif).
		AssertProp("applications.1.id", app2Sinif)
}

func TestKabul21GitHubKesintisindeSistemCalisirVeBasariliYanittaKaydedilir(t *testing.T) {
	// NEDEN: Kabul 21 — GitHub API 500 veya bağlantı hatasında job status=unavailable yazmalı, sayfalar 200 dönmeli; 200 yanıtında public_repos kaydedilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	httpclienttest.New(c).
		Respond("api.github.com/users/hatali-hesap", httpclienttest.Status(500)).
		Respond("api.github.com/users/kopuk-hesap", httpclienttest.FailedConnection()).
		Respond("api.github.com/users/basarili-hesap", httpclienttest.JSON(map[string]any{
			"public_repos": 17,
			"followers":    42,
		}))

	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "github-test")
	org := kullanici(t, c, "github-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	app500 := ozelBasvuruGonder(t, c, epostalar, "github-test", "gh1@"+ornekEpostaAlani, "GH Hata", "20273001", "programci", 3, facID, deptID, "https://github.com/hatali-hesap")
	appConn := ozelBasvuruGonder(t, c, epostalar, "github-test", "gh2@"+ornekEpostaAlani, "GH Kopuk", "20273002", "programci", 3, facID, deptID, "https://github.com/kopuk-hesap")
	appOK := ozelBasvuruGonder(t, c, epostalar, "github-test", "gh3@"+ornekEpostaAlani, "GH Basari", "20273003", "programci", 3, facID, deptID, "https://github.com/basarili-hesap")

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	// 500 dönen hesap: job status=unavailable yazar, sayfalar 200 döner.
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/github-yenile", etkinlikYolu(evID), app500), nil).
		AssertRedirect(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), app500))
	c.AssertDatabaseHas("github_profiles", db.Values{"application_id": app500, "username": "hatali-hesap", "status": "unavailable"})

	// Bağlantı/zaman aşımı hatası: job doğrudan çalıştırıldığında da status=unavailable yazar.
	c.Attempt(jobs.RefreshGitHubProfile{EventID: evID, ApplicationID: appConn}).AssertSucceeded()
	c.AssertDatabaseHas("github_profiles", db.Values{"application_id": appConn, "username": "kopuk-hesap", "status": "unavailable"})

	// Başarılı yanıt: public_repos ve followers kaydedilir.
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/github-yenile", etkinlikYolu(evID), appOK), nil).
		AssertRedirect(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appOK))
	c.AssertDatabaseHas("github_profiles", db.Values{"application_id": appOK, "username": "basarili-hesap", "status": "ok", "public_repos": 17, "followers": 42})

	// Liste, detay ve seçim önerisi kesintiye rağmen 200 döner.
	orgBrowser.Get(etkinlikYolu(evID) + "/basvurular").AssertOK()
	orgBrowser.Get(fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), app500)).AssertOK().
		AssertProp("evaluation.github.status", "unavailable")
	orgBrowser.Get(etkinlikYolu(evID) + "/secim").AssertOK()
}

func TestOtomatikOneriKontenjanVeYedekSirasiManuelKontenjanEngeli(t *testing.T) {
	// NEDEN: Otomatik öneri kapasite kadar asil, yedek_sayisi kadar 1..N yedek ve kalanları ret üretmeli; kontenjanı aşan manuel asil kararı reddedilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "secim-oneri")
	// programci kontenjanını 2, yedek_sayisi'ni 2 yap.
	c.Post(etkinlikYolu(evID)+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"2"}}).AssertRedirect(etkinlikYolu(evID))
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{"key": {"yedek_sayisi"}, "value": {"2"}}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "secim-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	apps := make([]int64, 5)
	for i := 0; i < 5; i++ {
		apps[i] = ozelBasvuruGonder(t, c, epostalar, "secim-oneri",
			fmt.Sprintf("aday%d@%s", i+1, ornekEpostaAlani),
			fmt.Sprintf("Aday %d", i+1),
			fmt.Sprintf("2027400%d", i+1),
			"programci", 3, facID, deptID, "")
	}
	crit := kriterYayinla(t, orgBrowser, evID, `[{"key":"puan","label":"Genel","max_score":"100","weight":"100"}]`)
	scores := []string{"95", "85", "75", "65", "55"}
	for i, appID := range apps {
		orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/puanlar", etkinlikYolu(evID), appID), url.Values{
			"criterion_id": {strconv.FormatInt(crit[0], 10)},
			"score":        {scores[i]},
		})
	}

	// Seçim penceresine geç ve otomatik öneriyi onayla.
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(etkinlikYolu(evID)+"/secim/onayla", nil).AssertRedirect(etkinlikYolu(evID) + "/secim")

	c.AssertDatabaseHas("selection_decisions", db.Values{"application_id": apps[0], "outcome": "selected", "reason": "otomatik sıralama: v1"})
	c.AssertDatabaseHas("selection_decisions", db.Values{"application_id": apps[1], "outcome": "selected"})
	c.AssertDatabaseHas("selection_decisions", db.Values{"application_id": apps[2], "outcome": "waitlisted", "waitlist_position": 1})
	c.AssertDatabaseHas("selection_decisions", db.Values{"application_id": apps[3], "outcome": "waitlisted", "waitlist_position": 2})
	c.AssertDatabaseHas("selection_decisions", db.Values{"application_id": apps[4], "outcome": "rejected"})

	// Kontenjan (2) doluyken 3. başvuruyu manuel asil yapma girişimi reddedilir.
	detail3 := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), apps[2])
	orgBrowser.From(detail3).Post(detail3+"/karar", url.Values{
		"outcome": {"selected"},
		"reason":  {"Kontenjan aşımı denemesi"},
	}).AssertRedirectBackWithErrors("outcome")
}

func TestManuelKararGerekcesizReddedilirVeGecmisEklemelidir(t *testing.T) {
	// NEDEN: Manuel seçim kararı gerekçesiz kabul edilmemeli ve karar geçmişi yalnız eklemeli (UPDATE/DELETE yasak) olmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "manuel-karar")
	org := kullanici(t, c, "manuel-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	appID := ozelBasvuruGonder(t, c, epostalar, "manuel-karar", "manuel@"+ornekEpostaAlani, "Manuel Aday", "20275001", "programci", 3, facID, deptID, "")
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)
	// Gerekçesiz reddedilir.
	orgBrowser.From(detailURL).Post(detailURL+"/karar", url.Values{
		"outcome": {"selected"},
		"reason":  {"   "},
	}).AssertRedirectBackWithErrors("reason")
	c.AssertDatabaseEmpty("selection_decisions")

	// İki ardışık karar eklenir; son karar günceldir.
	orgBrowser.Post(detailURL+"/karar", url.Values{"outcome": {"waitlisted"}, "waitlist_position": {"1"}, "reason": {"İlk karar"}}).AssertRedirect(detailURL)
	orgBrowser.Post(detailURL+"/karar", url.Values{"outcome": {"selected"}, "reason": {"Kontenjan açıldı"}}).AssertRedirect(detailURL)
	c.AssertDatabaseCount("selection_decisions", 2)
	orgBrowser.Get(detailURL).AssertOK().AssertProp("evaluation.current_outcome", "selected")

	// Eski satır UPDATE veya DELETE edilemez (trigger 23514).
	firstID, err := db.SelectOne[int64](c.Context(), `SELECT min(id) FROM selection_decisions WHERE application_id = ?`, appID)
	if err != nil {
		t.Fatal(err)
	}
	veritabaniEtkinlikHatasi(t, c, "23514", "UPDATE selection_decisions SET outcome = 'rejected' WHERE id = ?", firstID)
	veritabaniEtkinlikHatasi(t, c, "23514", "DELETE FROM selection_decisions WHERE id = ?", firstID)
}

func TestSecimBasvuruPenceresiAcikkenYapilamaz(t *testing.T) {
	// NEDEN: Başvuru penceresi kapanmadan seçim kararı veya otomatik onay verilememeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "secim-pencere")
	org := kullanici(t, c, "pencere-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	appID := ozelBasvuruGonder(t, c, epostalar, "secim-pencere", "pencere-s@"+ornekEpostaAlani, "Erken Aday", "20276001", "programci", 3, facID, deptID, "")
	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(evID), appID)

	// Başvuru penceresi açıkken reddedilir.
	orgBrowser.From(detailURL).Post(detailURL+"/karar", url.Values{"outcome": {"selected"}, "reason": {"Erken karar"}}).
		AssertRedirectBackWithErrors("window")
	orgBrowser.From(etkinlikYolu(evID)+"/secim").Post(etkinlikYolu(evID)+"/secim/onayla", nil).
		AssertRedirectBackWithErrors("window")
	c.AssertDatabaseEmpty("selection_decisions")

	// Başvuru kapandıktan sonra kabul edilir.
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(detailURL+"/karar", url.Values{"outcome": {"selected"}, "reason": {"Pencere kapandı"}}).AssertRedirect(detailURL)
	c.AssertDatabaseCount("selection_decisions", 1)
}

func TestCsvDisaAktarmaKapsamVeriMinimizasyonuVeEnjeksiyonKorumasi(t *testing.T) {
	// NEDEN: CSV yalnız kendi etkinliğinin organizatörüne açılmalı, öğrenci no ve telefon içermemeli ve formül enjeksiyonunu kaçışlamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evA := basvuruEtkinligiHazirla(t, c, "csv-a")
	evB := basvuruEtkinligiHazirla(t, c, "csv-b")

	orgA := kullanici(t, c, "csv-org-a", true, false)
	orgB := kullanici(t, c, "csv-org-b", true, false)
	etkinlikRolVer(c, evA, orgA.Email, "organizer")
	etkinlikRolVer(c, evB, orgB.Email, "organizer")
	basvuruPenceresineGit(t, c)

	_ = ozelBasvuruGonder(t, c, epostalar, "csv-a", "csv1@"+ornekEpostaAlani, "=SUM(A1:A2) Aday", "20277001", "programci", 3, facID, deptID, "")
	exportURL := etkinlikYolu(evA) + "/basvurular/disa-aktar"

	// Sistem yöneticisi ve başka etkinliğin organizatörü 404 alır.
	c.Get(exportURL).AssertNotFound()
	bB := c.NewBrowser()
	girisYap(bB, orgB.Email, eskiParola)
	bB.Get(exportURL).AssertNotFound()

	// Kendi organizatörü indirir; UTF-8 BOM, ; ayırıcı, kaçışlama ve veri minimizasyonu sağlanır.
	bA := c.NewBrowser()
	girisYap(bA, orgA.Email, eskiParola)
	res := bA.Get(exportURL).AssertOK()
	body := res.Body
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") {
		t.Fatalf("CSV UTF-8 BOM ile başlamıyor")
	}
	if !strings.Contains(body, ";") {
		t.Fatalf("CSV ';' ayırıcı içermiyor")
	}
	if !strings.Contains(body, "'=SUM(A1:A2) Aday") {
		t.Fatalf("CSV formül enjeksiyonu kaçışlanmadı: %s", body)
	}
	if strings.Contains(body, "20277001") || strings.Contains(body, "05550000001") {
		t.Fatalf("CSV içinde öğrenci no veya telefon sızdı: %s", body)
	}
	c.AssertDatabaseHas("audit_logs", db.Values{"event_id": evA, "actor_user_id": orgA.ID, "action": "basvurular_disa_aktarildi"})
}

func TestBasvuranSonucuYayinZamanindanOnceGizliSonraGorunur(t *testing.T) {
	// NEDEN: Başvuran sonuç yayın zamanı gelmeden "değerlendiriliyor", sonrasında ise asil/yedek/ret kararını görmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "sonuc-yayin")
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{"key": {"basvuru_sonuc_tarihi"}, "value": {`"2027-03-10T12:00:00+03:00"`}}).AssertRedirect(etkinlikYolu(evID))
	org := kullanici(t, c, "sonuc-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	appAsil := ozelBasvuruGonder(t, c, epostalar, "sonuc-yayin", "asil@"+ornekEpostaAlani, "Asil Aday", "20278001", "programci", 3, facID, deptID, "")
	appYedek := ozelBasvuruGonder(t, c, epostalar, "sonuc-yayin", "yedek@"+ornekEpostaAlani, "Yedek Aday", "20278002", "programci", 3, facID, deptID, "")
	appRet := ozelBasvuruGonder(t, c, epostalar, "sonuc-yayin", "ret@"+ornekEpostaAlani, "Ret Aday", "20278003", "programci", 3, facID, deptID, "")

	// Seçim penceresinde kararları ver (sonuç tarihi henüz gelmedi).
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(evID), appAsil), url.Values{"outcome": {"selected"}, "reason": {"Kabul"}})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(evID), appYedek), url.Values{"outcome": {"waitlisted"}, "waitlist_position": {"2"}, "reason": {"Yedek"}})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(evID), appRet), url.Values{"outcome": {"rejected"}, "reason": {"Ret"}})

	// Yayın öncesi: başvuran "değerlendiriliyor" görür.
	ogrenciAsil := c.NewBrowser()
	basvuranOturumuAc(t, ogrenciAsil, epostalar, "sonuc-yayin", "asil@"+ornekEpostaAlani)
	ogrenciAsil.Get("/etkinlikler/sonuc-yayin/basvurum").AssertOK().
		AssertProp("workspace.application.selection_outcome", "değerlendiriliyor").
		AssertProp("workspace.selection_at", "2027-03-10T12:00:00+03:00")

	// Aday sonucunu etkinliğin sonunu (16 Mart) beklemeden, ayarlanan tarihte görür.
	zamanaGitVeGirisYap(t, c, "2027-03-10T12:05:00+03:00", nil)
	basvuranOturumuAc(t, ogrenciAsil, epostalar, "sonuc-yayin", "asil@"+ornekEpostaAlani)
	ogrenciAsil.Get("/etkinlikler/sonuc-yayin/basvurum").AssertOK().
		AssertProp("workspace.application.selection_outcome", "kabul edildi")

	ogrenciYedek := c.NewBrowser()
	basvuranOturumuAc(t, ogrenciYedek, epostalar, "sonuc-yayin", "yedek@"+ornekEpostaAlani)
	ogrenciYedek.Get("/etkinlikler/sonuc-yayin/basvurum").AssertOK().
		AssertProp("workspace.application.selection_outcome", "yedek listede 2. sıra")

	ogrenciRet := c.NewBrowser()
	basvuranOturumuAc(t, ogrenciRet, epostalar, "sonuc-yayin", "ret@"+ornekEpostaAlani)
	ogrenciRet.Get("/etkinlikler/sonuc-yayin/basvurum").AssertOK().
		AssertProp("workspace.application.selection_outcome", "kabul edilmedi")
}

func TestSecimSonucuTarihiAyarlanmadiysaEgitimBaslayincaGorunur(t *testing.T) {
	// NEDEN: Organizatör tarih girmese de aday, sonucu etkinlik bittikten sonra öğrenmemeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "sonuc-varsayilan")
	if _, err := db.Exec(c.Context(), "UPDATE events SET training_starts_at = '2027-03-10T09:00:00+03:00' WHERE id = ?", evID); err != nil {
		t.Fatal(err)
	}
	org := kullanici(t, c, "varsayilan-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-02T10:00:00+03:00", nil)
	basvuru := ozelBasvuruGonder(t, c, epostalar, "sonuc-varsayilan", "aday@"+ornekEpostaAlani, "Aday", "20278011", "programci", 3, facID, deptID, "")
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(evID), basvuru), url.Values{"outcome": {"selected"}, "reason": {"Kabul"}})

	aday := c.NewBrowser()
	for _, adim := range []struct{ zaman, sonuc string }{
		{"2027-03-10T08:55:00+03:00", "değerlendiriliyor"}, {"2027-03-10T09:05:00+03:00", "kabul edildi"},
	} {
		zamanaGitVeGirisYap(t, c, adim.zaman, nil)
		basvuranOturumuAc(t, aday, epostalar, "sonuc-varsayilan", "aday@"+ornekEpostaAlani)
		aday.Get("/etkinlikler/sonuc-varsayilan/basvurum").AssertOK().AssertProp("workspace.application.selection_outcome", adim.sonuc)
	}
}
