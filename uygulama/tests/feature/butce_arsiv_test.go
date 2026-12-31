package feature_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

type butceOrtam struct {
	c, org            *laraveltest.Client
	orgUser           models.User
	evID              int64
	slug, base, butce string
}

func butceOrtamiHazirla(t *testing.T, slug string) butceOrtam {
	t.Helper()
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, slug)
	orgUser := kullanici(t, c, slug+"-org", true, false)
	etkinlikRolVer(c, evID, orgUser.Email, models.EventOrganizer)
	org := c.NewBrowser()
	girisYap(org, orgUser.Email, eskiParola)
	base := etkinlikYolu(evID)
	return butceOrtam{c: c, org: org, orgUser: orgUser, evID: evID, slug: slug, base: base, butce: base + "/butce"}
}

func (e butceOrtam) kimlik(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](e.c.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e butceOrtam) kalemEkle(t *testing.T, kind, category, title, planned string) int64 {
	t.Helper()
	e.org.Post(e.butce+"/kalemler", url.Values{"kind": {kind}, "category": {category}, "title": {title},
		"planned_amount": {planned}, "currency": {"TRY"}}).AssertRedirect(e.butce)
	return e.kimlik(t, "SELECT id FROM budget_lines WHERE event_id = ? AND title = ?", e.evID, title)
}

func (e butceOrtam) sponsorEkle(t *testing.T, name string, public bool) int64 {
	t.Helper()
	values := url.Values{"name": {name}, "level": {"altin"}, "support_type": {"nakdi"},
		"website_url": {"https://sponsor.example.com"}, "contact_name": {"Gizli Kişi"},
		"contact_email": {"gizli-sponsor@sirket.example.com"}, "contact_phone": {"+90 555 000 11 22"}}
	if public {
		values.Set("is_public", "1")
	}
	e.org.Upload(e.base+"/sponsorlar", values, webtest.File{Field: "logo", Name: "logo.jpg",
		Content: medyaJPEG(t, 40, 40, 1, "")}).AssertRedirect(e.butce)
	return e.kimlik(t, "SELECT id FROM sponsors WHERE event_id = ? AND name = ?", e.evID, name)
}

func (e butceOrtam) kayitEkle(t *testing.T, lineID, sponsorID int64, amount, description string) int64 {
	t.Helper()
	values := url.Values{"budget_line_id": {fmt.Sprint(lineID)}, "amount": {amount},
		"occurred_on": {"2027-03-10"}, "description": {description}}
	if sponsorID > 0 {
		values.Set("sponsor_id", fmt.Sprint(sponsorID))
	}
	e.org.Post(e.butce+"/kayitlar", values).AssertRedirect(e.butce)
	return e.kimlik(t, "SELECT id FROM finance_entries WHERE event_id = ? AND description = ?", e.evID, description)
}

func sqlHatasiIcerir(t *testing.T, c *laraveltest.Client, parca, query string, args ...any) {
	t.Helper()
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, query, args...)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "23514") || !strings.Contains(err.Error(), parca) {
		t.Fatalf("Beklenen 23514 (%s), gelen hata %v", parca, err)
	}
}

func temaFormu(primary, background, text string) url.Values {
	return url.Values{"primary_color": {primary}, "accent_color": {"#b45309"}, "background_color": {background},
		"text_color": {text}, "font_family": {"serif"}, "layout": {"vitrin"}}
}

func TestKabul20YeniTemaArsivlenmisEtkinliginTemasiniDegistirmez(t *testing.T) {
	// NEDEN: Kabul 20 — arşivlenen etkinlik arşiv anındaki tema sürümüyle görüntülenmeli; kopyadan
	// türeyen yeni etkinliğin yeni teması (veya sonradan denenen değişiklik) eski arşivi değiştirmemeli.
	e := butceOrtamiHazirla(t, "tema-eski")
	gorunum := e.base + "/gorunum"
	logo := medyaJPEG(t, 48, 48, 1, "")

	// Kontrastı yetersiz tema reddedilir.
	e.org.From(gorunum).Post(gorunum, temaFormu("#1e3a8a", "#ffffff", "#eeeeee")).AssertRedirectBackWithErrors("text_color")
	e.org.Upload(gorunum, temaFormu("#1e3a8a", "#ffffff", "#0f172a"),
		webtest.File{Field: "logo", Name: "logo.jpg", Content: logo}).AssertRedirect(gorunum)
	eskiTema := e.kimlik(t, "SELECT id FROM event_visual_themes WHERE event_id = ? AND version_no = 1", e.evID)
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "gorsel_tema_kaydedildi"})
	e.org.Get("/etkinlikler/"+e.slug).AssertOK().AssertProp("event.visual_theme.primary_color", "#1e3a8a")
	eskiLogo := e.org.Get("/etkinlikler/"+e.slug+"/gorunum/logo").AssertOK().
		AssertHeader("Content-Type", "image/jpeg").AssertHeader("X-Content-Type-Options", "nosniff").Body

	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	e.c.AssertDatabaseHas("event_archives", db.Values{"event_id": e.evID, "visual_theme_id": eskiTema})

	// Arşivlenen etkinliğe yeni tema yazılamaz: HTTP doğrulama hatası ve DB tetikleyicisi.
	e.org.From(gorunum).Post(gorunum, temaFormu("#7f1d1d", "#ffffff", "#000000")).AssertRedirectBackWithErrors("status")
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", `INSERT INTO event_visual_themes
		(event_id, version_no, primary_color, accent_color, background_color, text_color, font_family, layout, created_by, created_at)
		VALUES (?, 2, '#7f1d1d', '#000000', '#ffffff', '#000000', 'sans', 'klasik', ?, now())`, e.evID, e.orgUser.ID)
	sqlHatasiIcerir(t, e.c, "", "UPDATE event_visual_themes SET primary_color = '#7f1d1d' WHERE id = ?", eskiTema)
	sqlHatasiIcerir(t, e.c, "", "UPDATE event_archives SET visual_theme_id = NULL WHERE event_id = ?", e.evID)

	// Kopya etkinlik eski temanın renklerini yeni bir sürüm olarak alır; yeni tema yalnız kopyayı etkiler.
	form := etkinlikFormu("tema-yeni", "public")
	form.Set("event_year", "2028")
	for key, values := range form {
		if strings.HasSuffix(key, "_at") {
			form.Set(key, strings.Replace(values[0], "2027", "2028", 1))
		}
	}
	e.org.Post(e.base+"/kopyala", form)
	yeniID := etkinlikID(t, e.c, "tema-yeni")
	e.c.AssertDatabaseHas("event_visual_themes", db.Values{"event_id": yeniID, "version_no": 1, "primary_color": "#1e3a8a",
		"logo_file_id": nil})
	yeniGorunum := etkinlikYolu(yeniID) + "/gorunum"
	e.org.Upload(yeniGorunum, temaFormu("#14532d", "#ffffff", "#111111"),
		webtest.File{Field: "logo", Name: "yeni.jpg", Content: medyaJPEG(t, 64, 32, 1, "")}).AssertRedirect(yeniGorunum)
	e.c.AssertDatabaseHas("event_visual_themes", db.Values{"event_id": yeniID, "version_no": 2, "primary_color": "#14532d"})

	ziyaretci := e.c.NewBrowser()
	ziyaretci.Get("/arsiv").AssertOK().AssertInertia("Arsiv/Liste").AssertProp("archive.rows.0.slug", e.slug)
	ziyaretci.Get("/arsiv/"+e.slug).AssertOK().AssertInertia("Arsiv/Sayfa").
		AssertProp("archive.snapshot.theme.id", eskiTema).
		AssertProp("archive.snapshot.theme.primary_color", "#1e3a8a").
		AssertProp("archive.snapshot.theme.font_family", "serif").
		AssertProp("archive.snapshot.theme.layout", "vitrin")
	arsivLogo := ziyaretci.Get("/arsiv/" + e.slug + "/gorsel/logo").AssertOK().Body
	if arsivLogo != eskiLogo {
		t.Fatal("Arşiv logosu arşiv anındaki tema sürümünden gelmeli")
	}
	ziyaretci.Get("/arsiv/" + e.slug + "/gorsel/kapak").AssertNotFound()
	e.c.AssertDatabaseHas("event_visual_themes", db.Values{"id": eskiTema, "primary_color": "#1e3a8a", "version_no": 1})
}

func TestButceVeIhracatYalnizEtkinlikOrganizatorunuAcik(t *testing.T) {
	// NEDEN: Mali veriler ve dışa aktarımlar yalnız etkinliğin aktif organizatörüne açık; diğer roller,
	// sistem yöneticisi ve başka etkinliğin organizatörü kaydın varlığını bile öğrenmemeli.
	e := butceOrtamiHazirla(t, "butce-yetki")
	lineID := e.kalemEkle(t, "gelir", "sponsorluk", "Sponsor geliri", "5000")
	entryID := e.kayitEkle(t, lineID, 0, "1000", "Kurum katkısı")
	e.org.Upload(e.butce+"/kayitlar/"+fmt.Sprint(entryID)+"/belgeler", nil,
		webtest.File{Field: "receipt", Name: "makbuz.pdf", Content: ornekPDF()}).AssertRedirect(e.butce)
	receiptID := e.kimlik(t, "SELECT id FROM finance_entry_receipts WHERE event_id = ?", e.evID)
	e.c.AssertDatabaseHas("files", db.Values{"event_id": e.evID, "visibility": "private"})
	makbuz := fmt.Sprintf("%s/belgeler/%d", e.butce, receiptID)
	e.org.Get(makbuz).AssertOK().AssertHeader("X-Content-Type-Options", "nosniff").AssertHeader("Cache-Control", "no-store")
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "makbuz_indirildi"})

	diger := kampEtkinligiHazirla(t, e.c, "butce-diger")
	digerOrg := kullanici(t, e.c, "butce-diger-org", true, false)
	etkinlikRolVer(e.c, diger, digerOrg.Email, models.EventOrganizer)
	tarayicilar := map[string]*laraveltest.Client{"sistem yöneticisi": e.c}
	for role, email := range map[string]string{
		models.EventInstructor: "butce-egitmen", models.EventJudge: "butce-juri", models.EventParticipant: "butce-katilimci",
	} {
		u := kullanici(t, e.c, email, true, false)
		etkinlikRolVer(e.c, e.evID, u.Email, role)
		b := e.c.NewBrowser()
		girisYap(b, u.Email, eskiParola)
		tarayicilar[role] = b
	}
	b := e.c.NewBrowser()
	girisYap(b, digerOrg.Email, eskiParola)
	tarayicilar["başka etkinliğin organizatörü"] = b

	for ad, browser := range tarayicilar {
		for _, path := range []string{e.butce, e.butce + "/disa-aktar?bicim=csv", e.butce + "/disa-aktar?bicim=xlsx",
			makbuz, e.base + "/envanter", e.base + "/gorevler"} {
			if browser.Get(path).Status != 404 {
				t.Fatalf("%s %s yoluna erişebildi", ad, path)
			}
		}
		browser.Post(e.base+"/sponsorlar", url.Values{"name": {"İzinsiz"}}).AssertNotFound()
		browser.Post(e.butce+"/kalemler", url.Values{"kind": {"gider"}}).AssertNotFound()
		browser.Post(fmt.Sprintf("%s/kayitlar/%d/duzeltmeler", e.butce, entryID), url.Values{"amount_delta": {"-1"}}).AssertNotFound()
	}
	// Başka etkinliğin organizatörü kendi etkinliğinin yolundan da bu kaydın belgesine ulaşamaz.
	b.Get(fmt.Sprintf("%s/butce/belgeler/%d", etkinlikYolu(diger), receiptID)).AssertNotFound()
	b.Post(fmt.Sprintf("%s/butce/kayitlar/%d/duzeltmeler", etkinlikYolu(diger), entryID),
		url.Values{"amount_delta": {"-1"}, "reason": {"izinsiz"}}).AssertNotFound()
	e.c.AssertDatabaseMissing("finance_entry_corrections", db.Values{"entry_id": entryID})

	// İstatistik sayfası sistem yöneticisine açıktır ama mali bölüm yalnız organizatöre gösterilir.
	e.c.Get(e.base+"/istatistik").AssertOK().AssertInertia("Etkinlik/Istatistik").
		AssertProp("stats.can_see_finance", false).AssertProp("stats.budget", nil)
	e.org.Get(e.base+"/istatistik").AssertOK().AssertProp("stats.can_see_finance", true).
		AssertProp("stats.budget.totals.0.actual_income", "1000.00")
	tarayicilar[models.EventParticipant].Get(e.base + "/istatistik").AssertNotFound()
	tarayicilar[models.EventParticipant].Get("/yonetim/istatistik").AssertForbidden()
	tarayicilar[models.EventParticipant].Get("/yonetim/istatistik/disa-aktar?bicim=csv").AssertForbidden()
	b.Get(e.base + "/istatistik/disa-aktar?bicim=csv").AssertNotFound()
	b.Get("/yonetim/istatistik").AssertOK().AssertInertia("Yonetim/Istatistik").AssertProp("stats.rows.0.event_id", diger).
		AssertPropMissing("stats.rows.1")
}

func TestButceDuzeltmesiEklemeliVeNegatifNetReddedilir(t *testing.T) {
	// NEDEN: Para kayıtları değiştirilemez; düzeltme ayrı, gerekçeli kayıttır ve net tutar eksiye düşemez.
	e := butceOrtamiHazirla(t, "butce-duzeltme")
	sponsorID := e.sponsorEkle(t, "Ana Destekçi", true)
	gelir := e.kalemEkle(t, "gelir", "sponsorluk", "Sponsorluk", "2000")
	gider := e.kalemEkle(t, "gider", "yemek", "Yemek", "750.50")
	egitmen := e.kalemEkle(t, "gider", "egitmen", "Eğitmen ücretleri", "1000")
	entry := e.kayitEkle(t, gelir, sponsorID, "1000,50", "Sponsor ödemesi")
	e.c.AssertDatabaseHas("finance_entries", db.Values{"id": entry, "amount": "1000.50", "sponsor_id": sponsorID})
	e.org.From(e.butce).Post(e.butce+"/kayitlar", url.Values{"budget_line_id": {fmt.Sprint(gider)}, "sponsor_id": {fmt.Sprint(sponsorID)},
		"amount": {"10"}, "occurred_on": {"2027-03-10"}, "description": {"x"}}).AssertRedirectBackWithErrors("sponsor_id")
	e.org.From(e.butce).Post(e.butce+"/kayitlar", url.Values{"budget_line_id": {fmt.Sprint(egitmen)},
		"amount": {"10"}, "occurred_on": {"2027-03-10"}, "description": {"x"}}).AssertRedirectBackWithErrors("budget_line_id")
	e.org.From(e.butce).Post(e.butce+"/kayitlar", url.Values{"budget_line_id": {fmt.Sprint(gider)},
		"amount": {"1e3"}, "occurred_on": {"2027-03-10"}, "description": {"x"}}).AssertRedirectBackWithErrors("amount")
	e.kayitEkle(t, gider, 0, "300", "Kahvaltı")

	duzeltme := fmt.Sprintf("%s/kayitlar/%d/duzeltmeler", e.butce, entry)
	e.org.Post(duzeltme, url.Values{"amount_delta": {"-200.25"}, "reason": {"Banka kesintisi"}}).AssertRedirect(e.butce)
	e.org.From(e.butce).Post(duzeltme, url.Values{"amount_delta": {"-900"}, "reason": {"Fazla"}}).AssertRedirectBackWithErrors("amount_delta")
	e.org.From(e.butce).Post(duzeltme, url.Values{"amount_delta": {"5"}}).AssertRedirectBackWithErrors("reason")
	e.c.AssertDatabaseHas("finance_entry_totals", db.Values{"entry_id": entry, "net_amount": "800.25", "correction_count": 1})
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "butce_kaydi_duzeltildi"})
	e.org.Get(e.butce).AssertOK().AssertInertia("Etkinlik/Butce").
		AssertProp("page.summary.totals.0.actual_income", "800.25").
		AssertProp("page.summary.totals.0.actual_expense", "300.00").
		AssertProp("page.summary.totals.0.balance", "500.25")

	sqlHatasiIcerir(t, e.c, "", "UPDATE finance_entries SET amount = 1 WHERE id = ?", entry)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM finance_entries WHERE id = ?", entry)
	sqlHatasiIcerir(t, e.c, "", "UPDATE finance_entry_corrections SET amount_delta = 1 WHERE entry_id = ?", entry)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM finance_entry_corrections WHERE entry_id = ?", entry)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM budget_lines WHERE id = ?", gider)
	sqlHatasiIcerir(t, e.c, "", "UPDATE budget_lines SET kind = 'gelir' WHERE id = ?", gider)
	sqlHatasiIcerir(t, e.c, "negatif", `INSERT INTO finance_entry_corrections (event_id, entry_id, currency, amount_delta, reason, recorded_by, recorded_at)
		VALUES (?, ?, 'TRY', -900, 'doğrudan', ?, now())`, e.evID, entry, e.orgUser.ID)
	veritabaniEtkinlikHatasi(t, e.c, "23514", `INSERT INTO finance_entries
		(event_id, budget_line_id, kind, currency, sponsor_id, amount, occurred_on, description, recorded_by, recorded_at)
		VALUES (?, ?, 'gider', 'TRY', ?, 5, '2027-03-10', 'sponsorlu gider', ?, now())`, e.evID, gider, sponsorID, e.orgUser.ID)
}

func TestButceDisaAktarimiFormulEnjeksiyonunuEtkisizlestirirVeGecerliDosyaUretir(t *testing.T) {
	// NEDEN: Kullanıcı metni hesap tablosunda formül olarak çalışmamalı; xlsx ve pdf geçerli dosya olmalı
	// ve dışa aktarım sponsor iletişim bilgisini taşımadan denetim kaydına yazılmalı.
	e := butceOrtamiHazirla(t, "butce-disa")
	sponsorID := e.sponsorEkle(t, "=CMD|' /C calc'!A0", false)
	gelir := e.kalemEkle(t, "gelir", "sponsorluk", "+Sponsor", "100")
	e.kayitEkle(t, gelir, sponsorID, "42", `=HYPERLINK("http://saldirgan.example","tikla")`)
	e.kayitEkle(t, gelir, 0, "8", "@SUM(A1:A2)")
	e.kayitEkle(t, gelir, 0, "1", "-2+3")

	csvRes := e.org.Get(e.butce+"/disa-aktar?bicim=csv").AssertOK().
		AssertHeader("Content-Type", "text/csv; charset=utf-8").AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("Cache-Control", "no-store")
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvRes.Body, "\xEF\xBB\xBF")))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	cells := map[string]bool{}
	for _, row := range rows {
		for _, cell := range row {
			cells[cell] = true
			if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
				t.Fatalf("CSV hücresi formül karakteriyle başlıyor: %q", cell)
			}
		}
	}
	for _, want := range []string{`'=HYPERLINK("http://saldirgan.example","tikla")`, "'@SUM(A1:A2)", "'-2+3", "'+Sponsor", "'=CMD|' /C calc'!A0"} {
		if !cells[want] {
			t.Fatalf("CSV'de etkisizleştirilmiş %q hücresi bulunamadı", want)
		}
	}
	if strings.Contains(csvRes.Body, "gizli-sponsor@") || strings.Contains(csvRes.Body, "555 000") {
		t.Fatal("Dışa aktarım sponsor iletişim bilgisi içermemeli")
	}

	xlsxRes := e.org.Get(e.butce+"/disa-aktar?bicim=xlsx").AssertOK().
		AssertHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	if !strings.HasPrefix(xlsxRes.Body, "PK") {
		t.Fatal("xlsx dosyası ZIP imzasıyla başlamalı")
	}
	book, err := excelize.OpenReader(bytes.NewReader([]byte(xlsxRes.Body)))
	if err != nil {
		t.Fatalf("xlsx açılamadı: %v", err)
	}
	defer func() { _ = book.Close() }()
	found := false
	for _, sheet := range book.GetSheetList() {
		sheetRows, err := book.GetRows(sheet)
		if err != nil {
			t.Fatal(err)
		}
		for r, row := range sheetRows {
			for col, cell := range row {
				name, _ := excelize.CoordinatesToCellName(col+1, r+1)
				if formula, _ := book.GetCellFormula(sheet, name); formula != "" {
					t.Fatalf("xlsx hücresinde formül bulunmamalı: %s!%s = %s", sheet, name, formula)
				}
				if cell == `'=HYPERLINK("http://saldirgan.example","tikla")` {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatal("xlsx içinde etkisizleştirilmiş açıklama bulunamadı")
	}

	pdfRes := e.org.Get(e.butce+"/disa-aktar?bicim=pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")
	if !strings.HasPrefix(pdfRes.Body, "%PDF-") || !strings.Contains(pdfRes.Body, "%%EOF") {
		t.Fatal("PDF dışa aktarımı geçerli bir PDF değil")
	}
	e.org.From(e.butce).Get(e.butce + "/disa-aktar?bicim=exe").AssertRedirectBackWithErrors("bicim")
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "butce_disa_aktarildi"})
	denetim, err := db.SelectOne[string](e.c.Context(), `SELECT string_agg(coalesce(after_state::text, ''), ' ') FROM audit_logs
		WHERE event_id = ? AND action = 'butce_disa_aktarildi'`, e.evID)
	if err != nil || !strings.Contains(denetim, "xlsx") || strings.Contains(denetim, "gizli-sponsor@") {
		t.Fatalf("Dışa aktarım denetim kaydı beklenmedik: %q %v", denetim, err)
	}

	// İstatistik dışa aktarımı da kişisel veri taşımaz ve geçerli dosya üretir.
	for _, bicim := range []string{"csv", "xlsx", "pdf"} {
		res := e.org.Get(e.base + "/istatistik/disa-aktar?bicim=" + bicim).AssertOK()
		if strings.Contains(res.Body, e.orgUser.Email) {
			t.Fatalf("%s istatistik dışa aktarımı e-posta içermemeli", bicim)
		}
		if bicim == "csv" && !strings.Contains(res.Body, "Eğitmen hakedişleri") {
			t.Fatal("İstatistik dışa aktarımında hakediş özeti yok")
		}
	}
	e.c.Get("/yonetim/istatistik/disa-aktar?bicim=xlsx").AssertOK()
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "istatistik_disa_aktarildi"})
}

func TestEnvanterNegatifStokVeDogrudanMiktarDegisikligiReddedilir(t *testing.T) {
	// NEDEN: Stok yalnız eklemeli hareketlerle değişir; zimmet ve çıkış depodaki miktarı aşamaz.
	e := butceOrtamiHazirla(t, "envanter-stok")
	katilimci := kullanici(t, e.c, "envanter-katilimci", true, false)
	etkinlikRolVer(e.c, e.evID, katilimci.Email, models.EventParticipant)
	disari := kullanici(t, e.c, "envanter-disari", true, false)
	envanter := e.base + "/envanter"
	e.org.Post(envanter, url.Values{"name": {"Oyun kolu"}, "unit": {"adet"}, "quantity": {"5"}}).AssertRedirect(envanter)
	item := e.kimlik(t, "SELECT id FROM inventory_items WHERE event_id = ?", e.evID)
	e.c.AssertDatabaseHas("inventory_items", db.Values{"id": item, "total_quantity": 5, "available_quantity": 5})
	zimmet := fmt.Sprintf("%s/%d/zimmetler", envanter, item)
	e.org.Post(zimmet, url.Values{"quantity": {"3"}, "user_id": {fmt.Sprint(katilimci.ID)}}).AssertRedirect(envanter)
	e.org.From(envanter).Post(zimmet, url.Values{"quantity": {"3"}, "user_id": {fmt.Sprint(katilimci.ID)}}).AssertRedirectBackWithErrors("quantity")
	e.org.From(envanter).Post(zimmet, url.Values{"quantity": {"1"}, "user_id": {fmt.Sprint(disari.ID)}}).AssertRedirectBackWithErrors("assignee")
	hareket := fmt.Sprintf("%s/%d/hareketler", envanter, item)
	e.org.From(envanter).Post(hareket, url.Values{"kind": {"stok_cikis"}, "quantity": {"3"}, "reason": {"Kayıp"}}).AssertRedirectBackWithErrors("quantity")
	e.org.Post(hareket, url.Values{"kind": {"stok_cikis"}, "quantity": {"1"}, "reason": {"Kırık"}}).AssertRedirect(envanter)
	e.c.AssertDatabaseHas("inventory_items", db.Values{"id": item, "total_quantity": 4, "available_quantity": 1})

	sqlHatasiIcerir(t, e.c, "", "UPDATE inventory_items SET available_quantity = 4 WHERE id = ?", item)
	sqlHatasiIcerir(t, e.c, "", "UPDATE inventory_items SET total_quantity = 100, available_quantity = 97 WHERE id = ?", item)
	sqlHatasiIcerir(t, e.c, "", `INSERT INTO inventory_movements (event_id, item_id, kind, quantity, reason, actor_user_id, occurred_at)
		VALUES (?, ?, 'stok_cikis', 2, 'doğrudan', ?, now())`, e.evID, item, e.orgUser.ID)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM inventory_movements WHERE event_id = ?", e.evID)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM inventory_assignments WHERE event_id = ?", e.evID)

	assignment := e.kimlik(t, "SELECT id FROM inventory_assignments WHERE event_id = ?", e.evID)
	iade := fmt.Sprintf("%s/zimmetler/%d/iade", envanter, assignment)
	e.org.Post(iade, url.Values{"return_note": {"Sağlam"}}).AssertRedirect(envanter)
	e.org.From(envanter).Post(iade, nil).AssertRedirectBackWithErrors("assignment")
	e.c.AssertDatabaseHas("inventory_items", db.Values{"id": item, "total_quantity": 4, "available_quantity": 4})
	sqlHatasiIcerir(t, e.c, "", "UPDATE inventory_assignments SET returned_at = NULL, returned_by = NULL WHERE id = ?", assignment)
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "zimmet_iade_alindi"})
	e.org.Get(envanter).AssertOK().AssertInertia("Etkinlik/Envanter").AssertProp("page.movements.0.kind", "iade")
}

func TestOrganizatorGorevleriYalnizEtkinlikOrganizatorlerineAtanir(t *testing.T) {
	// NEDEN: Görev panosunda sorumlu yalnız aynı etkinliğin aktif organizatörü olabilir; her değişiklik geçmişe yazılır.
	e := butceOrtamiHazirla(t, "gorev-panosu")
	diger := kullanici(t, e.c, "gorev-egitmen", true, false)
	etkinlikRolVer(e.c, e.evID, diger.Email, models.EventInstructor)
	gorevler := e.base + "/gorevler"
	e.org.Post(gorevler, url.Values{"title": {"Salon rezervasyonu"}, "assignee_id": {fmt.Sprint(e.orgUser.ID)},
		"due_at": {"2027-03-05T10:00:00+03:00"}, "status": {"acik"}}).AssertRedirect(gorevler)
	task := e.kimlik(t, "SELECT id FROM organizer_tasks WHERE event_id = ?", e.evID)
	e.org.From(gorevler).Post(gorevler, url.Values{"title": {"İzinsiz atama"}, "assignee_id": {fmt.Sprint(diger.ID)},
		"status": {"acik"}}).AssertRedirectBackWithErrors("assignee_id")
	e.org.Put(fmt.Sprintf("%s/%d", gorevler, task), url.Values{"title": {"Salon rezervasyonu"},
		"assignee_id": {fmt.Sprint(e.orgUser.ID)}, "status": {"tamamlandi"}}).AssertRedirect(gorevler)
	e.c.AssertDatabaseHas("organizer_task_events", db.Values{"task_id": task, "to_status": "tamamlandi"})
	sqlHatasiIcerir(t, e.c, "", "UPDATE organizer_tasks SET assignee_user_id = ? WHERE id = ?", diger.ID, task)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM organizer_tasks WHERE id = ?", task)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM organizer_task_events WHERE task_id = ?", task)
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "organizator_gorevi_guncellendi"})
	e.org.Get(gorevler).AssertOK().AssertInertia("Etkinlik/Gorevler").AssertProp("page.tasks.0.status", "tamamlandi")
}

func TestArsivKisiselVeriGizlerVeYazimlariReddeder(t *testing.T) {
	// NEDEN: Arşiv kamuya açık kalıcı kayıttır; iletişim ve kimlik verisi taşımamalı (gerçek bir başvurunun
	// e-postası, öğrenci numarası, telefonu, not ortalaması ve transkript dosyası dahil), arşivlenen etkinlik
	// HTTP ve doğrudan SQL ile değiştirilememeli.
	e := butceOrtamiHazirla(t, "arsiv-gizlilik")
	epostalar := mailtest.New(e.c)
	facID, deptID := fakulteVeBolumOlustur(t, e.c)
	e.c.Post(e.base+"/ayarlar", url.Values{"key": {"izinli_eposta_alanlari"}, "value": {`["` + ornekEpostaAlani + `"]`}}).AssertRedirect(e.base)
	e.c.Post(e.base+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"16"}}).AssertRedirect(e.base)
	zamanaGitVeGirisYap(t, e.c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	basvuranEposta := "arsiv-gizli-aday@" + ornekEpostaAlani
	basvuru := ozelBasvuruGonder(t, e.c, epostalar, e.slug, basvuranEposta, "Gizli Aday Soyadı", "20279871", "programci", 3, facID, deptID,
		"https://github.com/arsiv-gizli-aday")
	transkript, err := db.SelectOne[struct {
		ID         int64
		StorageKey string
	}](e.c.Context(), `SELECT f.id, f.storage_key FROM application_private_details d JOIN files f ON f.id = d.transcript_file_id
		WHERE d.application_id = ?`, basvuru)
	if err != nil {
		t.Fatal(err)
	}
	katilimci := kullanici(t, e.c, "arsiv-katilimci", true, false)
	etkinlikRolVer(e.c, e.evID, katilimci.Email, models.EventParticipant)
	yardimci := kullanici(t, e.c, "arsiv-yardimci", true, false)
	etkinlikRolVer(e.c, e.evID, yardimci.Email, models.EventAssistantInstructor)
	acik := e.sponsorEkle(t, "Açık Sponsor", true)
	gizli := e.sponsorEkle(t, "Gizli Sponsor", false)
	line := e.kalemEkle(t, "gider", "mekan", "Salon", "100")
	ziyaretci := e.c.NewBrowser()
	ziyaretci.Get("/etkinlikler/"+e.slug).AssertOK().AssertProp("event.sponsors.0.id", acik).
		AssertPropMissing("event.sponsors.1").AssertPropMissing("event.sponsors.0.contact_email")
	ziyaretci.Get(fmt.Sprintf("/etkinlikler/%s/sponsorlar/%d/logo", e.slug, acik)).AssertOK()
	ziyaretci.Get(fmt.Sprintf("/etkinlikler/%s/sponsorlar/%d/logo", e.slug, gizli)).AssertNotFound()
	ziyaretci.Get("/arsiv/" + e.slug).AssertNotFound()

	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	snapshot, err := db.SelectOne[string](e.c.Context(), "SELECT snapshot::text FROM event_archives WHERE event_id = ?", e.evID)
	if err != nil {
		t.Fatal(err)
	}
	basvuruVerisi := []string{basvuranEposta, "arsiv-gizli-aday", "Gizli Aday Soyadı", "20279871", "05550000001", "3.45",
		transkript.StorageKey, "transkript.pdf", "Katılmak istiyorum", `"transcript_file_id"`, `"grade_average"`, `"github.com/arsiv`}
	for _, gizliVeri := range append([]string{e.orgUser.Email, katilimci.Email, "gizli-sponsor@", "555 000", "Gizli Kişi", "Gizli Sponsor",
		"iletisim@ornek.edu.tr", `"email"`, `"phone"`, `"student_number"`}, basvuruVerisi...) {
		if strings.Contains(snapshot, gizliVeri) {
			t.Fatalf("Arşiv anlık görüntüsü kişisel veri içeriyor: %q", gizliVeri)
		}
	}
	// Başvuru arşive yalnız toplam sayı olarak girer.
	arsiv := ziyaretci.Get("/arsiv/"+e.slug).AssertOK().AssertProp("archive.snapshot.stats.applications", 1).
		AssertProp("archive.snapshot.sponsors.0.id", acik).AssertProp("archive.snapshot.assistant_instructors.0", yardimci.Name).
		AssertPropMissing("archive.snapshot.sponsors.1").AssertPropMissing("archive.snapshot.event.contact_details")
	for _, gizliVeri := range basvuruVerisi {
		arsiv.AssertDontSee(gizliVeri)
	}
	if strings.Contains(arsiv.Body, fmt.Sprintf(`"transcript_file_id":%d`, transkript.ID)) || strings.Contains(arsiv.Body, "/basvurum") {
		t.Fatal("Arşiv sayfası başvuru dosyasına veya başvuru sayfasına işaret ediyor")
	}
	ziyaretci.Get("/arsiv").AssertOK().AssertDontSee(basvuranEposta).AssertDontSee("20279871")
	e.c.AssertDatabaseHas("applications", db.Values{"id": basvuru, "event_id": e.evID})
	ziyaretci.Get(fmt.Sprintf("/arsiv/%s/sponsorlar/%d/logo", e.slug, acik)).AssertOK()
	ziyaretci.Get(fmt.Sprintf("/arsiv/%s/sponsorlar/%d/logo", e.slug, gizli)).AssertNotFound()

	sqlHatasiIcerir(t, e.c, "event_archives_personal_data_check", `INSERT INTO event_archives (event_id, snapshot, archived_by, archived_at)
		SELECT id, '{"teams":[{"name":"x","email":"a@b.c"}]}'::jsonb, ?, now() FROM events WHERE id = ?`, e.orgUser.ID, e.evID)
	sqlHatasiIcerir(t, e.c, "", "UPDATE event_archives SET snapshot = '{}'::jsonb WHERE event_id = ?", e.evID)
	sqlHatasiIcerir(t, e.c, "", "DELETE FROM event_archives WHERE event_id = ?", e.evID)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", "INSERT INTO teams (event_id, slug, name) VALUES (?, 'gec-takim', 'Geç')", e.evID)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", "UPDATE event_memberships SET public_name = 'x' WHERE event_id = ?", e.evID)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", "UPDATE sponsors SET is_public = true WHERE id = ?", gizli)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", "INSERT INTO event_settings (event_id, setting_key, value, updated_at) VALUES (?, 'gec_ayar', '1'::jsonb, now())", e.evID)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", `INSERT INTO finance_entries
		(event_id, budget_line_id, kind, currency, amount, occurred_on, description, recorded_by, recorded_at)
		VALUES (?, ?, 'gider', 'TRY', 5, '2027-03-10', 'geç gider', ?, now())`, e.evID, line, e.orgUser.ID)

	e.org.From(e.butce).Post(e.butce+"/kalemler", url.Values{"kind": {"gider"}, "category": {"mekan"}, "title": {"Yeni"},
		"planned_amount": {"1"}, "currency": {"TRY"}}).AssertRedirectBackWithErrors("status")
	e.org.From(e.butce).Post(e.base+"/sponsorlar", url.Values{"name": {"Geç"}, "level": {"bronz"}, "support_type": {"nakdi"}}).
		AssertRedirectBackWithErrors("status")
	e.org.From(e.base+"/envanter").Post(e.base+"/envanter", url.Values{"name": {"Geç"}, "unit": {"adet"}}).
		AssertRedirectBackWithErrors("status")
	e.org.From(e.base+"/gorevler").Post(e.base+"/gorevler", url.Values{"title": {"Geç"}, "status": {"acik"}}).
		AssertRedirectBackWithErrors("status")
	e.org.Get(e.butce).AssertOK().AssertProp("page.read_only", true)
}
