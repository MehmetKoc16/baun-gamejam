package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestBasvuruSayfalamaOtuzAdayIkiSayfadaTamVeTekrarsizGelir(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	const slug = "sayfalama-30"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "sayfalama-org", true, false)
	etkinlikRolVer(c, eventID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	expected := make(map[int]bool, 30)
	for i := 1; i <= 30; i++ {
		id := ozelBasvuruGonder(
			t, c, epostalar, slug,
			fmt.Sprintf("aday%02d@%s", i, ornekEpostaAlani),
			fmt.Sprintf("Aday %02d", i),
			fmt.Sprintf("202790%02d", i),
			"programci", (i%4)+1, facID, deptID, "",
		)
		expected[int(id)] = true
		if i%5 == 0 {
			c.Travel(time.Minute) // Doğrulama bağlantısı isteği dakikada 5 ile sınırlı.
		}
	}

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	path := etkinlikYolu(eventID) + "/basvurular"

	seen := make(map[int]bool, 30)
	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sayfa=1").
		AssertOK().
		AssertInertia("Etkinlik/Basvurular").
		AssertProp("current", nil).
		AssertProp("quotas.0.pending", 30).
		AssertProp("pagination.page", 1).
		AssertProp("pagination.per_page", 25).
		AssertProp("pagination.total", 30).
		AssertProp("pagination.total_pages", 2).
		AssertProp("pagination.from", 1).
		AssertProp("pagination.to", 25).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("queue", 25).Each("queue", func(item *webtest.JSON) {
				item.Where("id", func(id int) bool {
					if seen[id] {
						t.Errorf("1. sayfada yinelenen aday id: %d", id)
					}
					seen[id] = true
					return expected[id]
				}).Etc()
			})
		})

	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sayfa=2").
		AssertOK().
		AssertInertia("Etkinlik/Basvurular").
		AssertProp("current", nil).
		AssertProp("quotas.0.pending", 30).
		AssertProp("pagination.page", 2).
		AssertProp("pagination.total", 30).
		AssertProp("pagination.total_pages", 2).
		AssertProp("pagination.from", 26).
		AssertProp("pagination.to", 30).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("queue", 5).Each("queue", func(item *webtest.JSON) {
				item.Where("id", func(id int) bool {
					if seen[id] {
						t.Errorf("2. sayfada yinelenen aday id: %d", id)
					}
					seen[id] = true
					return expected[id]
				}).Etc()
			})
		})

	if len(seen) != 30 {
		t.Fatalf("1. ve 2. sayfa toplamı %d farklı aday verdi, 30 bekleniyordu", len(seen))
	}

	// Sayfa toplamı aşarsa son sayfa gösterilir.
	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sayfa=99").
		AssertOK().
		AssertProp("pagination.page", 2).
		AssertProp("pagination.from", 26).
		AssertProp("pagination.to", 30).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("queue", 5)
		})
}

func TestBasvuruSayfalamaGecersizSiralaVeSayfaVarsayilanaDuser(t *testing.T) {
	m := basvuruMasasiHazirla(t, false)
	m.org.Get(m.path+"?kategori=programci&gorunum=kadro&sirala=bozuk&yon=ters&sayfa=-5").
		AssertOK().
		AssertInertia("Etkinlik/Basvurular").
		AssertProp("sort", "oncelik").
		AssertProp("dir", "artan").
		AssertProp("pagination.page", 1)

	m.org.Get(m.path+"?kategori=programci&gorunum=kadro&sayfa=abc").
		AssertOK().
		AssertProp("pagination.page", 1)
}

func TestBasvuruSiralaTurkceAlfabetikVePuansizlarSonda(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	const slug = "sirala-tr"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "sirala-org", true, false)
	etkinlikRolVer(c, eventID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	names := []string{
		"Tarık Ak",
		"Şule Öztürk",
		"Selin Demir",
		"İpek Aydın",
		"Irmak Şahin",
		"Deniz Arslan",
		"Çınar Kaya",
		"Cem Yılmaz",
	}
	ids := make(map[string]int64, len(names))
	for i, name := range names {
		ids[name] = ozelBasvuruGonder(
			t, c, epostalar, slug,
			fmt.Sprintf("tr%02d@%s", i+1, ornekEpostaAlani),
			name,
			fmt.Sprintf("202791%02d", i+1),
			"programci", 2, facID, deptID, "",
		)
		if i%5 == 4 {
			c.Travel(time.Minute) // Doğrulama bağlantısı isteği dakikada 5 ile sınırlı.
		}
	}

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	path := etkinlikYolu(eventID) + "/basvurular"

	// Türkçe alfabetik artan sıralama: C < Ç < D < I < İ < S < Ş < T.
	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sirala=ad&yon=artan").
		AssertOK().
		AssertProp("sort", "ad").
		AssertProp("dir", "artan").
		AssertProp("queue.0.full_name", "Cem Yılmaz").
		AssertProp("queue.1.full_name", "Çınar Kaya").
		AssertProp("queue.2.full_name", "Deniz Arslan").
		AssertProp("queue.3.full_name", "Irmak Şahin").
		AssertProp("queue.4.full_name", "İpek Aydın").
		AssertProp("queue.5.full_name", "Selin Demir").
		AssertProp("queue.6.full_name", "Şule Öztürk").
		AssertProp("queue.7.full_name", "Tarık Ak")

	// Yalnız iki adaya puan ver; puansızlar her iki yönde de sonda olmalı.
	criteria := kriterYayinla(t, orgBrowser, eventID,
		`[{"key":"genel","label":"Genel","max_score":"10","weight":"100"}]`)
	orgBrowser.Post(fmt.Sprintf("%s/%d/degerlendir", path, ids["Cem Yılmaz"]), url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"9"}]`, criteria[0])},
	})
	orgBrowser.Post(fmt.Sprintf("%s/%d/degerlendir", path, ids["Deniz Arslan"]), url.Values{
		"scores_json": {fmt.Sprintf(`[{"criterion_id":%d,"score":"5"}]`, criteria[0])},
	})

	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sirala=puan&yon=azalan").
		AssertOK().
		AssertProp("queue.0.full_name", "Cem Yılmaz").
		AssertProp("queue.1.full_name", "Deniz Arslan").
		AssertProp("queue.2.has_score", false).
		AssertProp("queue.7.has_score", false)

	orgBrowser.Get(path+"?kategori=programci&gorunum=kadro&sirala=puan&yon=artan").
		AssertOK().
		AssertProp("queue.0.full_name", "Deniz Arslan").
		AssertProp("queue.1.full_name", "Cem Yılmaz").
		AssertProp("queue.2.has_score", false).
		AssertProp("queue.7.has_score", false)
}

func TestBasvuruSayfalamaSuzgecVeSayfaBirlikteCalisir(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	const slug = "sayfalama-suzgec"
	eventID := basvuruEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "suzgec-org", true, false)
	etkinlikRolVer(c, eventID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)

	expectedClass3 := make(map[int]bool, 28)
	for i := 1; i <= 28; i++ {
		id := ozelBasvuruGonder(
			t, c, epostalar, slug,
			fmt.Sprintf("s3-%02d@%s", i, ornekEpostaAlani),
			fmt.Sprintf("Üçüncü Sınıf %02d", i),
			fmt.Sprintf("202792%02d", i),
			"programci", 3, facID, deptID, "",
		)
		expectedClass3[int(id)] = true
		if i%5 == 0 {
			c.Travel(time.Minute) // Doğrulama bağlantısı isteği dakikada 5 ile sınırlı.
		}
	}
	for i := 1; i <= 2; i++ {
		ozelBasvuruGonder(
			t, c, epostalar, slug,
			fmt.Sprintf("s1-%02d@%s", i, ornekEpostaAlani),
			fmt.Sprintf("Birinci Sınıf %02d", i),
			fmt.Sprintf("202793%02d", i),
			"programci", 1, facID, deptID, "",
		)
	}

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	path := etkinlikYolu(eventID) + "/basvurular"

	seen := make(map[int]bool, 28)
	orgBrowser.Get(path+"?sinif=3&sirala=ad&yon=artan&sayfa=1").
		AssertOK().
		AssertInertia("Etkinlik/Basvurular").
		AssertProp("current", nil).
		AssertProp("pagination.page", 1).
		AssertProp("pagination.total", 28).
		AssertProp("pagination.total_pages", 2).
		AssertProp("pagination.from", 1).
		AssertProp("pagination.to", 25).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("applications", 25).Each("applications", func(item *webtest.JSON) {
				item.Equals("class_year", 3).Where("id", func(id int) bool {
					if seen[id] {
						t.Errorf("filtreli 1. sayfada yinelenen aday id: %d", id)
					}
					seen[id] = true
					return expectedClass3[id]
				}).Etc()
			})
		})

	orgBrowser.Get(path+"?sinif=3&sirala=ad&yon=artan&sayfa=2").
		AssertOK().
		AssertInertia("Etkinlik/Basvurular").
		AssertProp("current", nil).
		AssertProp("pagination.page", 2).
		AssertProp("pagination.total", 28).
		AssertProp("pagination.total_pages", 2).
		AssertProp("pagination.from", 26).
		AssertProp("pagination.to", 28).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("applications", 3).Each("applications", func(item *webtest.JSON) {
				item.Equals("class_year", 3).Where("id", func(id int) bool {
					if seen[id] {
						t.Errorf("filtreli 2. sayfada yinelenen aday id: %d", id)
					}
					seen[id] = true
					return expectedClass3[id]
				}).Etc()
			})
		})

	if len(seen) != 28 {
		t.Fatalf("süzgeçli 1. ve 2. sayfa toplamı %d farklı aday verdi, 28 bekleniyordu", len(seen))
	}
}
