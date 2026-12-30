package feature_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func zipOlustur(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type jamTeslimOrtam struct {
	c          *laraveltest.Client
	evID       int64
	slug       string
	org        models.User
	orgBrowser *laraveltest.Client
	u1         models.User
	u2         models.User
	u1Browser  *laraveltest.Client
	u2Browser  *laraveltest.Client
	team1ID    int64
	team2ID    int64
}

func jamTeslimOrtamHazirla(t *testing.T, slug string, opts ...laraveltest.Option) jamTeslimOrtam {
	t.Helper()
	c := tests.New(t, append([]laraveltest.Option{laraveltest.FakeDisk()}, opts...)...).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, slug)
	jamKotaEkle(t, c, evID, "programci", 10)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":2,"kategori_dagilimi":{"programci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, slug+"-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	u1 := jamKatilimciHazirla(t, c, evID, slug+"-u1", "programci")
	u2 := jamKatilimciHazirla(t, c, evID, slug+"-u2", "programci")

	orgBrowser := c.NewBrowser()
	u1Browser := c.NewBrowser()
	u2Browser := c.NewBrowser()

	// Jam penceresi içinde bir zamana git (jam_starts_at: 2027-03-14T18:00, submission_closes_at: 2027-03-16T12:00).
	zamanaGitVeGirisYap(t, c, "2027-03-15T10:00:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
		u1Browser:  u1.Email,
		u2Browser:  u2.Email,
	})
	c.Post("/cikis", url.Values{})
	girisYap(c, "etkinlik-yoneticisi@ornek.edu.tr", eskiParola)

	runID := jamOnizlemeOlustur(t, orgBrowser, evID, slug+"-seed", "")
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).
		AssertRedirect(etkinlikYolu(evID) + "/takimlar")

	team1ID, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	team2ID, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}

	return jamTeslimOrtam{
		c:          c,
		evID:       evID,
		slug:       slug,
		org:        org,
		orgBrowser: orgBrowser,
		u1:         u1,
		u2:         u2,
		u1Browser:  u1Browser,
		u2Browser:  u2Browser,
		team1ID:    team1ID,
		team2ID:    team2ID,
	}
}

func TestKabul13SureSonrasiTeslimEngellenirVeUzatmaKabulEdilir(t *testing.T) {
	// NEDEN: Kabul 13 — efektif son tarihten sonra teslim uygulamada (403) ve DB trigger'ında (23514) reddedilir; süre uzatması varsa uzatma içinde teslim kabul edilir; teslim edilen sürümün içeriği ve dosya bağlantısı trigger ile değiştirilemez.
	env := jamTeslimOrtamHazirla(t, "jam-kabul13")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)

	// Taslak oluştur ve kapak görseli yükle.
	creditsJSON, _ := json.Marshal([]services.GameCreditItem{{UserID: env.u1.ID, Role: "Programcı"}})
	env.u1Browser.Post(gameURL, url.Values{
		"title":             {"Karanlık Labirent"},
		"description":       {"Zaman tabanlı bulmaca oyunu."},
		"genre":             {"Bulmaca"},
		"engine":            {"Godot"},
		"technologies":      {"GDScript, Aseprite"},
		"repository_url":    {"https://github.com/baun-ekip/karanlik-labirent"},
		"download_url":      {"https://example.com/indir/v1.zip"},
		"video_url":         {"https://example.com/video/fragman"},
		"play_instructions": {"WASD ile hareket edin."},
		"credits_json":      {string(creditsJSON)},
	}).AssertRedirect(gameURL)

	env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{
		"asset_type": {"cover"},
	}, webtest.File{Field: "file", Name: "kapak.png", Content: ornekPNG()}).AssertRedirect(gameURL)

	// Teslim penceresi içindeyken v1 teslim edilir.
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL)

	v1ID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE event_id = ? AND version_no = 1`, env.evID)
	if err != nil {
		t.Fatal(err)
	}
	assetID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_version_assets WHERE game_version_id = ? LIMIT 1`, v1ID)
	if err != nil {
		t.Fatal(err)
	}

	// Teslim edilen sürümün içeriği ve dosya bağlantısı DB trigger'ı tarafından değiştirilemez (23514).
	err = db.Transaction(env.c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE game_versions SET title = 'Degistirilmis' WHERE id = ?`, v1ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	err = db.Transaction(env.c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `DELETE FROM game_version_assets WHERE id = ?`, assetID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// v2 taslağı son tarihten önce oluşturulur.
	env.u1Browser.Post(gameURL, url.Values{
		"title":        {"Karanlık Labirent v2"},
		"description":  {"İkinci sürüm taslağı."},
		"download_url": {"https://example.com/indir/v2.zip"},
	}).AssertRedirect(gameURL)
	v2ID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE event_id = ? AND version_no = 2`, env.evID)
	if err != nil {
		t.Fatal(err)
	}

	// Saati submission_closes_at (2027-03-16T12:00+03:00) sonrasına sar.
	zamanaGitVeGirisYap(t, env.c, "2027-03-16T12:05:00+03:00", map[*laraveltest.Client]string{
		env.orgBrowser: env.org.Email,
		env.u1Browser:  env.u1.Email,
	})

	// Uygulama teslimi 403 ile reddeder.
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertForbidden()

	// DB trigger'ı doğrudan UPDATE submitted_at ile son tarih sonrası teslimi 23514 ile reddeder.
	lateTime, _ := time.Parse(time.RFC3339, "2027-03-16T12:05:00+03:00")
	err = db.Transaction(env.c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE game_versions SET submitted_by = ?, submitted_at = ? WHERE id = ?`, env.u1.ID, lateTime, v2ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// Organizatör süreyi 2027-03-16T15:00+03:00'e uzatır -> uzatma penceresi içinde v2 teslimi kabul edilir!
	temaURL := etkinlikYolu(env.evID) + "/tema"
	env.orgBrowser.Post(temaURL+"/sure-uzat", url.Values{
		"extended_until": {"2027-03-16T15:00:00+03:00"},
		"reason":         {"Ağ kesintisi telafisi"},
	}).AssertRedirect(temaURL)

	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL)

	var submittedAt *time.Time
	submittedAt, err = db.SelectOne[*time.Time](env.c.Context(), `SELECT submitted_at FROM game_versions WHERE id = ?`, v2ID)
	if err != nil || submittedAt == nil {
		t.Fatalf("uzatma içinde v2 teslim edilmeliydi: err=%v submitted_at=%v", err, submittedAt)
	}
}

func TestOyunDosyasizTeslimReddedilir(t *testing.T) {
	// NEDEN: Yalnız başlığı olan taslak "teslim edildi" sayılıyor, jüriye oynanamayan oyun gidiyordu.
	// Kapak görseli ve kaynak kod oynanabilir içerik değildir; derleme paketi ya da indirme bağlantısı yeterlidir.
	env := jamTeslimOrtamHazirla(t, "jam-dosyasiz")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)
	env.u1Browser.Post(gameURL, url.Values{"title": {"Boş Oyun"}}).AssertRedirect(gameURL)
	paket := zipOlustur(t, map[string]string{"main.gd": "extends Node"})
	yukle := func(tur, ad string, icerik []byte) {
		env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {tur}}, webtest.File{Field: "file", Name: ad, Content: icerik}).
			AssertRedirect(gameURL)
	}

	env.u1Browser.From(gameURL).Post(gameURL+"/teslim", url.Values{}).AssertRedirectBackWithErrors("game_file")
	yukle("cover", "kapak.png", ornekPNG())
	yukle("source", "kaynak.zip", paket)
	env.u1Browser.From(gameURL).Post(gameURL+"/teslim", url.Values{}).AssertRedirectBackWithErrors("game_file")
	env.c.AssertDatabaseMissing("audit_logs", db.Values{"action": "oyun_teslim_edildi"})

	yukle("build", "oyun.zip", paket)
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL)
	env.c.AssertDatabaseHas("game_versions", db.Values{"event_id": env.evID, "title": "Boş Oyun", "is_jury_submission": true})
}

func TestJuriSurumuTekOlurVeSureSonrasiYalnizOrganizatorGerekceyleDegistirir(t *testing.T) {
	// NEDEN: Oyun başına tek jüri sürümü olabilir; yeni seçim eskisini kaldırır; son tarihten sonra takım değiştiremez (403), organizatör gerekçeyle değiştirebilir ve denetim kaydı oluşur.
	env := jamTeslimOrtamHazirla(t, "jam-juri")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)

	indirme := []string{"https://example.com/indir/yildiz.zip"}
	env.u1Browser.Post(gameURL, url.Values{"title": {"Yıldız Sürüm 1"}, "download_url": indirme}).AssertRedirect(gameURL)
	gameID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM games WHERE event_id = ? AND team_id = ?`, env.evID, env.team1ID)
	if err != nil {
		t.Fatal(err)
	}
	// Jüri sürümü olmadan (yalnız taslak varken) oyun yayınlanamaz.
	izlemeURL := etkinlikYolu(env.evID) + "/izleme"
	env.orgBrowser.From(izlemeURL).Post(fmt.Sprintf("%s/oyunlar/%d/yayinla", etkinlikYolu(env.evID), gameID), url.Values{}).
		AssertRedirectBackWithErrors("game")

	// İlk teslim kendiliğinden jüri sürümü olur; ikincisi seçimi sessizce değiştirmez ve takıma söylenir.
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL).
		AssertFlash("notice", "v1 teslim edildi ve jüri sürümü oldu.")
	env.u1Browser.Post(gameURL, url.Values{"title": {"Yıldız Sürüm 2"}, "download_url": indirme}).AssertRedirect(gameURL)
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL).
		AssertFlash("notice", "v2 teslim edildi. Jüri hâlâ v1 sürümünü görecek; yenisini göstermek için teslim geçmişinden seçin.")

	v1ID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE game_id = ? AND version_no = 1`, gameID)
	if err != nil {
		t.Fatal(err)
	}
	v2ID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE game_id = ? AND version_no = 2`, gameID)
	if err != nil {
		t.Fatal(err)
	}

	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v1ID, "is_jury_submission": true})
	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v2ID, "is_jury_submission": false})
	env.c.AssertDatabaseHas("audit_logs", db.Values{"action": "juri_surumu_secildi", "resource_id": v1ID, "actor_user_id": env.u1.ID})

	// Takım v2'yi jüri sürümü seçer -> v1 otomatik false, v2 true olur.
	env.u1Browser.Post(fmt.Sprintf("%s/surumler/%d/juri", gameURL, v2ID), url.Values{}).AssertRedirect(gameURL)

	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v1ID, "is_jury_submission": false})
	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v2ID, "is_jury_submission": true})

	// Son tarihten sonraya sar: takım artık değiştiremez (403).
	zamanaGitVeGirisYap(t, env.c, "2027-03-16T13:00:00+03:00", map[*laraveltest.Client]string{
		env.orgBrowser: env.org.Email,
		env.u1Browser:  env.u1.Email,
	})
	env.u1Browser.Post(fmt.Sprintf("%s/surumler/%d/juri", gameURL, v1ID), url.Values{}).AssertForbidden()

	// Organizatör gerekçesiz değiştiremez, gerekçeyle değiştirebilir ve denetim kaydı yazılır.
	orgJuryURL := fmt.Sprintf("%s/oyunlar/%d/surumler/%d/juri", etkinlikYolu(env.evID), gameID, v1ID)
	env.orgBrowser.From(izlemeURL).Post(orgJuryURL, url.Values{"reason": {"  "}}).
		AssertRedirectBackWithErrors("reason")

	env.orgBrowser.Post(orgJuryURL, url.Values{
		"reason": {"v2 derlemesi bozuk olduğundan jüri talebiyle v1 seçildi"},
	}).AssertRedirect(izlemeURL)

	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v1ID, "is_jury_submission": true})
	env.c.AssertDatabaseHas("game_versions", db.Values{"id": v2ID, "is_jury_submission": false})
	env.c.AssertDatabaseHas("audit_logs", db.Values{
		"event_id":    env.evID,
		"action":      "juri_surumu_organizator_secti",
		"resource_id": v1ID,
	})
}

func TestKabul23HTML5OyunIzolasyonuZipGuvenligiVeImzaliErisim(t *testing.T) {
	// NEDEN: Kabul 23 — HTML5 oyun dosyaları CSP sandbox (allow-same-origin YOK), nosniff, Set-Cookie YOK ile sunulur; zip-slip, mutlak yol, izinsiz uzantı, index.html'siz ve >500 dosyalı paketler reddedilir; yayınlanmamış sürüm imzasız 403, geçerli imzalı 200, süresi geçmiş imzada 403; yayınlanmış oyun herkese açık 200.
	env := jamTeslimOrtamHazirla(t, "jam-kabul23")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)

	env.u1Browser.Post(gameURL, url.Values{"title": {"HTML5 Uzay"}}).AssertRedirect(gameURL)

	// 1) ZIP-SLIP (../evil.js) reddedilir.
	zipSlip := zipOlustur(t, map[string]string{
		"index.html": "<h1>Oyun</h1>",
		"../evil.js": "alert(1)",
	})
	env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "slip.zip", Content: zipSlip}).AssertRedirectBackWithErrors("file")

	// 2) Mutlak yol reddedilir.
	absZip := zipOlustur(t, map[string]string{
		"index.html":  "<h1>Oyun</h1>",
		"/etc/passwd": "root:x:0:0",
	})
	env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "abs.zip", Content: absZip}).AssertRedirectBackWithErrors("file")

	// 3) İzinsiz uzantılar (.exe, .php) reddedilir.
	for _, badName := range []string{"payload.exe", "shell.php"} {
		badZip := zipOlustur(t, map[string]string{
			"index.html": "<h1>Oyun</h1>",
			badName:      "zararli",
		})
		env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
			webtest.File{Field: "file", Name: "bad.zip", Content: badZip}).AssertRedirectBackWithErrors("file")
	}

	// 4) index.html'siz paket reddedilir.
	noIndexZip := zipOlustur(t, map[string]string{"game.js": "console.log(1);"})
	env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "noindex.zip", Content: noIndexZip}).AssertRedirectBackWithErrors("file")

	// 5) 500'den fazla dosya içeren paket reddedilir.
	manyFiles := map[string]string{"index.html": "<h1>ok</h1>"}
	for i := range 501 {
		manyFiles[fmt.Sprintf("a/f%d.txt", i)] = "x"
	}
	env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "many.zip", Content: zipOlustur(t, manyFiles)}).AssertRedirectBackWithErrors("file")

	// 6) Geçerli HTML5 paketi yüklenir.
	goodZip := zipOlustur(t, map[string]string{
		"index.html": "<!doctype html><html><body><script src=\"app.js\"></script></body></html>",
		"app.js":     "console.log('izole oyun');",
	})
	env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "oyun.zip", Content: goodZip}).AssertRedirect(gameURL)

	// Oyun sayfasından imzalı önizleme URL'sini al: belirteç sorgu dizesinde değil yolda olmalı.
	gamePage := env.u1Browser.Get(gameURL).AssertOK().AssertInertia("Jam/Oyun")
	signedPlayURL := gamePage.Prop[string]("page.draft.html5_play_url")
	parsedSigned, err := url.Parse(signedPlayURL)
	if err != nil {
		t.Fatal(err)
	}
	segments := strings.Split(strings.TrimPrefix(parsedSigned.Path, "/"), "/")
	if len(segments) != 4 || segments[0] != "oyun-alani-imzali" || segments[3] != "index.html" || parsedSigned.RawQuery != "" {
		t.Fatalf("yayınlanmamış HTML5 sürümü için yol içi imzalı URL bekleniyordu, gelen: %q", signedPlayURL)
	}
	bundle, token := segments[1], segments[2]
	unsignedPath := "/oyun-alani/" + bundle + "/index.html"
	appJSRef := &url.URL{Path: "app.js"}
	signedAppJS := parsedSigned.ResolveReference(appJSRef).String()
	tokenliYol := func(tok, file string) string {
		return "/oyun-alani-imzali/" + bundle + "/" + tok + "/" + file
	}

	// Yayınlanmamış sürüm: imzasız erişim (index.html ve app.js) 403!
	guest := env.c.NewBrowser()
	guest.Get(unsignedPath).AssertForbidden()
	guest.Get("/oyun-alani/" + bundle + "/app.js").AssertForbidden()

	// Yayınlanmamış sürüm: geçerli imzalı erişim 200 + güvenlik başlıkları + Set-Cookie YOK!
	playRes := guest.Get(signedPlayURL).AssertOK()
	csp := playRes.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "sandbox allow-scripts") {
		t.Fatalf("CSP sandbox eksik: %q", csp)
	}
	if strings.Contains(csp, "allow-same-origin") {
		t.Fatalf("CSP allow-same-origin İÇERMEMELİ: %q", csp)
	}
	playRes.AssertHeader("X-Content-Type-Options", "nosniff")
	// CORP same-origin opak (null) kökenli sandbox belgesinin alt kaynaklarını engeller; başlık olmamalı.
	playRes.AssertHeaderMissing("Cross-Origin-Resource-Policy")
	playRes.AssertHeader("Referrer-Policy", "no-referrer")
	if setCookies := playRes.Header.Values("Set-Cookie"); len(setCookies) != 0 {
		t.Fatalf("Oyun alanı yanıtında Set-Cookie olmamalı, gelen: %v", setCookies)
	}

	// Göreli alt kaynak (app.js) oynatma adresine göre çözüldüğünde belirteci miras alır ve 200 döner.
	jsRes := guest.Get(signedAppJS).AssertOK().AssertSee("izole oyun")
	jsRes.AssertHeader("X-Content-Type-Options", "nosniff")
	jsRes.AssertHeaderMissing("Cross-Origin-Resource-Policy")
	if !strings.Contains(jsRes.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("app.js JavaScript türüyle sunulmalı, gelen: %q", jsRes.Header.Get("Content-Type"))
	}
	if len(jsRes.Header.Values("Set-Cookie")) != 0 {
		t.Fatal("app.js yanıtında Set-Cookie olmamalı")
	}

	// Kurcalanmış belirteçler 403: imza değişmiş, bitiş zamanı uzatılmış, biçimsiz.
	exp, sig, _ := strings.Cut(token, "-")
	lastChar := "0"
	if strings.HasSuffix(sig, "0") {
		lastChar = "1"
	}
	expInt, err := strconv.ParseInt(exp, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		exp + "-" + sig[:len(sig)-1] + lastChar,
		strconv.FormatInt(expInt+3600, 10) + "-" + sig,
		sig,
		"0-" + sig,
	} {
		guest.Get(tokenliYol(bad, "index.html")).AssertForbidden()
		guest.Get(tokenliYol(bad, "app.js")).AssertForbidden()
	}

	// Süresi dolmuş belirteç reddedilir (11 dakika ileri sar).
	env.c.Travel(11 * time.Minute)
	guest.Get(signedPlayURL).AssertForbidden()
	guest.Get(signedAppJS).AssertForbidden()

	// Şimdi teslim et, jüri sürümü seç ve yayınla -> yayınlanmış oyun imzasız herkese açık 200!
	zamanaGitVeGirisYap(t, env.c, "2027-03-15T12:00:00+03:00", map[*laraveltest.Client]string{
		env.orgBrowser: env.org.Email,
		env.u1Browser:  env.u1.Email,
	})
	env.u1Browser.Post(gameURL+"/teslim", url.Values{}).AssertRedirect(gameURL)

	gameID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM games WHERE event_id = ? AND team_id = ?`, env.evID, env.team1ID)
	if err != nil {
		t.Fatal(err)
	}
	verID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE game_id = ? ORDER BY version_no DESC LIMIT 1`, gameID)
	if err != nil {
		t.Fatal(err)
	}
	env.u1Browser.Post(fmt.Sprintf("%s/surumler/%d/juri", gameURL, verID), url.Values{}).AssertRedirect(gameURL)
	env.orgBrowser.Post(fmt.Sprintf("%s/oyunlar/%d/yayinla", etkinlikYolu(env.evID), gameID), url.Values{}).
		AssertRedirect(etkinlikYolu(env.evID) + "/izleme")

	// Yayınlanmış oyun imzasız erişimde 200 ve yine Set-Cookie yok, CSP sandbox sağlam.
	pubPlayRes := guest.Get(unsignedPath).AssertOK()
	pubPlayRes.AssertHeaderMissing("Cross-Origin-Resource-Policy")
	parsedPublic, err := url.Parse(unsignedPath)
	if err != nil {
		t.Fatal(err)
	}
	guest.Get(parsedPublic.ResolveReference(appJSRef).String()).AssertOK().AssertSee("izole oyun")
	// Yayınlanmış oyunun kalıcı sayfasındaki oynatma adresi imzasızdır ve göreli app.js'i de yükler.
	gameSlug, err := db.SelectOne[string](env.c.Context(), `SELECT slug FROM games WHERE id = ?`, gameID)
	if err != nil {
		t.Fatal(err)
	}
	permalinkPlay := guest.Get("/etkinlikler/" + env.slug + "/oyunlar/" + gameSlug).AssertOK().
		AssertInertia("Oyun/Sayfa").Prop[string]("game.version.html5_play_url")
	parsedPermalink, err := url.Parse(permalinkPlay)
	if err != nil || parsedPermalink.Path != unsignedPath {
		t.Fatalf("yayınlanmış oyun için imzasız oynatma adresi bekleniyordu, gelen: %q", permalinkPlay)
	}
	guest.Get(permalinkPlay).AssertOK()
	guest.Get(parsedPermalink.ResolveReference(appJSRef).String()).AssertOK().AssertSee("izole oyun")
	if strings.Contains(pubPlayRes.Header.Get("Content-Security-Policy"), "allow-same-origin") {
		t.Fatal("yayınlanmış oyun yanıtında allow-same-origin olmamalı")
	}
	if len(pubPlayRes.Header.Values("Set-Cookie")) != 0 {
		t.Fatal("yayınlanmış oyun yanıtında Set-Cookie olmamalı")
	}

	// Oynatıcı bileşeninin (Oyun/Sayfa.tsx) iframe sandbox özniteliği allow-same-origin içermez.
	sayfaSrc, err := os.ReadFile(filepath.Join("..", "..", "resources", "js", "pages", "Oyun", "Sayfa.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	srcStr := string(sayfaSrc)
	if !strings.Contains(srcStr, `sandbox="allow-scripts allow-pointer-lock"`) || strings.Contains(srcStr, "allow-same-origin") || strings.Contains(srcStr, "allow-top-navigation") {
		t.Fatal("Oyun/Sayfa.tsx iframe sandbox özniteliği güvenli değil")
	}
}

func TestImzaliOynatmaBelirteciYalnizKendiPaketindeGecerlidir(t *testing.T) {
	// NEDEN: İmzalı oynatma belirteci HMAC girdisinde paket anahtarını taşır; A paketi için alınmış geçerli ve süresi dolmamış bir belirteç, yolu değiştirilerek yayınlanmamış başka bir takımın B paketini açmak için kullanılamaz (403).
	env := jamTeslimOrtamHazirla(t, "jam-imza-paket")
	paketYukle := func(browser *laraveltest.Client, teamID int64, title, marker string) (string, string) {
		t.Helper()
		gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, teamID)
		browser.Post(gameURL, url.Values{"title": {title}}).AssertRedirect(gameURL)
		browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}}, webtest.File{Field: "file", Name: "oyun.zip",
			Content: zipOlustur(t, map[string]string{"index.html": "<!doctype html><p>" + marker + "</p>", "app.js": "console.log('" + marker + "');"})}).
			AssertRedirect(gameURL)
		playURL, err := url.Parse(browser.Get(gameURL).AssertOK().Prop[string]("page.draft.html5_play_url"))
		if err != nil {
			t.Fatal(err)
		}
		segments := strings.Split(strings.TrimPrefix(playURL.Path, "/"), "/")
		if len(segments) != 4 || segments[0] != "oyun-alani-imzali" {
			t.Fatalf("imzalı oynatma adresi bekleniyordu: %q", playURL)
		}
		return segments[1], segments[2]
	}
	paketA, belirtecA := paketYukle(env.u1Browser, env.team1ID, "A Oyunu", "PAKET-A-GIZLI")
	paketB, belirtecB := paketYukle(env.u2Browser, env.team2ID, "B Oyunu", "PAKET-B-GIZLI")
	if paketA == paketB || belirtecA == belirtecB {
		t.Fatalf("iki takımın paketi ve belirteci farklı olmalı: %s/%s", paketA, paketB)
	}
	imzali := func(bundle, token, file string) string {
		return "/oyun-alani-imzali/" + bundle + "/" + token + "/" + file
	}

	guest := env.c.NewBrowser()
	guest.Get(imzali(paketA, belirtecA, "index.html")).AssertOK().AssertSee("PAKET-A-GIZLI")
	guest.Get(imzali(paketB, belirtecB, "index.html")).AssertOK().AssertSee("PAKET-B-GIZLI")
	for _, file := range []string{"index.html", "app.js"} {
		guest.Get(imzali(paketB, belirtecA, file)).AssertForbidden().AssertDontSee("PAKET-B-GIZLI")
		guest.Get(imzali(paketA, belirtecB, file)).AssertForbidden().AssertDontSee("PAKET-A-GIZLI")
	}
	// A takımının oturum açmış üyesi de kendi belirteciyle B paketine erişemez.
	env.u1Browser.Get(imzali(paketB, belirtecA, "index.html")).AssertForbidden()
	guest.Get("/oyun-alani/" + paketB + "/index.html").AssertForbidden()
}

func TestJamTeslimYetkiIzolasyonuAyrilanUyeVeKaliciSayfa(t *testing.T) {
	// NEDEN: Başka takımın üyesi oyunu/görevleri/devlog'u göremez ve teslim edemez (404); ayrılan üye teslim edemez (404); yayınlanmamış oyunun kalıcı sayfası ziyaretçiye 404, yayınlanınca 200 döner.
	env := jamTeslimOrtamHazirla(t, "jam-yetki4b")
	team1URL := fmt.Sprintf("/etkinlikler/%s/takim/%d", env.slug, env.team1ID)
	game1URL := team1URL + "/oyun"

	// Takım 1 görev, devlog ve oyun taslağı oluşturur.
	env.u1Browser.Post(team1URL+"/gorevler", url.Values{
		"title":            {"GIZLI-GOREV-TAKIM1-991"},
		"assignee_user_id": {strconv.FormatInt(env.u1.ID, 10)},
	}).AssertRedirect(team1URL)
	env.u1Browser.Post(team1URL+"/devlog", url.Values{
		"body": {"GIZLI-DEVLOG-TAKIM1-882"},
	}).AssertRedirect(team1URL)
	env.u1Browser.Post(game1URL, url.Values{"download_url": {"https://example.com/indir/oyun.zip"},
		"title": {"Piksel Macerası"},
	}).AssertRedirect(game1URL)

	// Başka takımın üyesi (u2) takım 1'in görev/devlog/oyun uçlarına erişemez (404).
	env.u2Browser.Get(team1URL).AssertNotFound()
	env.u2Browser.Post(team1URL+"/gorevler", url.Values{"title": {"Yetkisiz"}}).AssertNotFound()
	env.u2Browser.Post(team1URL+"/devlog", url.Values{"body": {"Yetkisiz"}}).AssertNotFound()
	env.u2Browser.Get(game1URL).AssertNotFound()
	env.u2Browser.Post(game1URL, url.Values{"title": {"Yetkisiz"}}).AssertNotFound()
	env.u2Browser.Post(game1URL+"/teslim", url.Values{}).AssertNotFound()

	// Katılımcı olmayan kullanıcı (jüri) teslim edemez (404).
	juri := kullanici(t, env.c, "yetki4b-juri", true, false)
	etkinlikRolVer(env.c, env.evID, juri.Email, "judge")
	juriBrowser := env.c.NewBrowser()
	girisYap(juriBrowser, juri.Email, eskiParola)
	juriBrowser.Get(game1URL).AssertNotFound()
	juriBrowser.Post(game1URL+"/teslim", url.Values{}).AssertNotFound()

	// Oyun teslim edilip jüri sürümü seçilir ama henüz yayınlanmadı -> kalıcı sayfa ziyaretçiye 404.
	env.u1Browser.Post(game1URL+"/teslim", url.Values{}).AssertRedirect(game1URL)
	gameRow, err := db.SelectOne[struct {
		ID   int64
		Slug string
	}](env.c.Context(), `SELECT id, slug FROM games WHERE event_id = ? AND team_id = ?`, env.evID, env.team1ID)
	if err != nil {
		t.Fatal(err)
	}
	verID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM game_versions WHERE game_id = ? LIMIT 1`, gameRow.ID)
	if err != nil {
		t.Fatal(err)
	}
	env.u1Browser.Post(fmt.Sprintf("%s/surumler/%d/juri", game1URL, verID), url.Values{}).AssertRedirect(game1URL)

	publicURL := fmt.Sprintf("/etkinlikler/%s/oyunlar/%s", env.slug, gameRow.Slug)
	guest := env.c.NewBrowser()
	guest.Get(publicURL).AssertNotFound()

	// Organizatör izleme ekranında durumu görür ve oyunu yayınlar -> kalıcı sayfa 200!
	izlemeURL := etkinlikYolu(env.evID) + "/izleme"
	env.orgBrowser.Get(izlemeURL).AssertOK().AssertInertia("Etkinlik/JamIzleme")
	env.orgBrowser.Post(fmt.Sprintf("%s/oyunlar/%d/yayinla", etkinlikYolu(env.evID), gameRow.ID), url.Values{}).
		AssertRedirect(izlemeURL)

	guest.Get(publicURL).AssertOK().AssertInertia("Oyun/Sayfa").
		AssertProp("game.version.title", "Piksel Macerası")

	// Ayrılan üye artık görev, devlog ve oyun teslimine erişemez (404).
	env.u1Browser.Post(fmt.Sprintf("/etkinlikler/%s/ayril", env.slug), url.Values{"reason": {"Ayrıldım"}}).
		AssertRedirect("/panelim")
	env.u1Browser.Post(team1URL+"/gorevler", url.Values{"title": {"Ayrılan Görev"}}).AssertNotFound()
	env.u1Browser.Post(team1URL+"/devlog", url.Values{"body": {"Ayrılan Devlog"}}).AssertNotFound()
	env.u1Browser.Get(game1URL).AssertNotFound()
	env.u1Browser.Post(game1URL+"/teslim", url.Values{}).AssertNotFound()
}

func TestDestekTalebiAkisiVeTakimIzolasyonu(t *testing.T) {
	// NEDEN: Takım üyesi destek talebi açar, eğitmen üstlenir ve çözer; takım kendi talebinin durumunu görür; başka takım göremez ve katılımcı eğitmen kuyruğuna erişemez (404).
	env := jamTeslimOrtamHazirla(t, "jam-destek")
	inst := kullanici(t, env.c, "destek-egitmen", true, false)
	etkinlikRolVer(env.c, env.evID, inst.Email, models.EventInstructor)
	instBrowser := env.c.NewBrowser()
	girisYap(instBrowser, inst.Email, eskiParola)

	team1URL := fmt.Sprintf("/etkinlikler/%s/takim/%d", env.slug, env.team1ID)
	const destekBaslik = "SHADER-DERLEME-HATASI-774"

	// Takım 1 destek talebi açar.
	env.u1Browser.Post(team1URL+"/destek", url.Values{
		"title": {destekBaslik},
		"body":  {"WebGL export sırasında shader hatası alıyoruz."},
	}).AssertRedirect(team1URL)

	// Başka takım (u2) kendi çalışma alanında takım 1'in talebini göremez ve takım 1 adına açamaz (404).
	u2Page := env.u2Browser.Get(fmt.Sprintf("/etkinlikler/%s/takim/%d", env.slug, env.team2ID)).AssertOK()
	if strings.Contains(u2Page.Body, destekBaslik) {
		t.Fatal("başka takım destek talebini gördü")
	}
	env.u2Browser.Post(team1URL+"/destek", url.Values{"title": {"Yetkisiz"}, "body": {"Yetkisiz"}}).AssertNotFound()

	// Katılımcı eğitmen destek kuyruğuna erişemez (404).
	destekQueueURL := fmt.Sprintf("/etkinlikler/%s/destek", env.slug)
	env.u1Browser.Get(destekQueueURL).AssertNotFound()

	// Eğitmen destek kuyruğunu görür, talebi üstlenir ve çözer.
	instBrowser.Get(destekQueueURL).AssertOK().AssertInertia("Kamp/Destek")
	reqID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM support_requests WHERE event_id = ? AND team_id = ? ORDER BY id DESC LIMIT 1`, env.evID, env.team1ID)
	if err != nil {
		t.Fatal(err)
	}
	instBrowser.Post(fmt.Sprintf("%s/%d/ustlen", destekQueueURL, reqID), url.Values{}).AssertRedirect(destekQueueURL)
	env.c.AssertDatabaseHas("support_requests", db.Values{"id": reqID, "status": models.SupportStatusAssigned, "assigned_to": inst.ID})

	instBrowser.Post(fmt.Sprintf("%s/%d/coz", destekQueueURL, reqID), url.Values{}).AssertRedirect(destekQueueURL)
	env.c.AssertDatabaseHas("support_requests", db.Values{"id": reqID, "status": models.SupportStatusResolved})

	// Takım 1 kendi sayfasında talebin çözüldüğünü görür.
	t1Page := env.u1Browser.Get(team1URL).AssertOK().AssertInertia("Jam/Takim")
	reqs := t1Page.Prop[[]services.SupportRequestView]("workspace.support_requests")
	if len(reqs) != 1 || reqs[0].Status != models.SupportStatusResolved {
		t.Fatalf("takım çözülen destek talebini görmeliydi, gelen: %+v", reqs)
	}
}

func TestGitHubDepoVeVideoBaglantisiGuvenligi(t *testing.T) {
	// NEDEN: GitHub depo bağlantısı yalnız https://github.com/<sahip>/<depo> biçiminde kabul edilir; javascript:/data: video ve indirme bağlantıları reddedilir.
	env := jamTeslimOrtamHazirla(t, "jam-urlguv")
	team1URL := fmt.Sprintf("/etkinlikler/%s/takim/%d", env.slug, env.team1ID)
	game1URL := team1URL + "/oyun"

	// Takım profilinde geçersiz GitHub depo adresleri reddedilir.
	for _, badRepo := range []string{
		"http://github.com/sahip/depo",
		"https://gitlab.com/sahip/depo",
		"https://github.com/sadece-sahip",
		"https://github.com/sahip/depo/ekstra",
		"javascript:alert(1)",
	} {
		env.u1Browser.From(team1URL).Post(team1URL, url.Values{
			"name":           {"Ekip 1"},
			"repository_url": {badRepo},
		}).AssertRedirectBackWithErrors("repository_url")
	}

	// Geçerli GitHub depo adresi kabul edilir.
	env.u1Browser.Post(team1URL, url.Values{
		"name":           {"Ekip 1"},
		"repository_url": {"https://github.com/baun-jam/harika-oyun"},
	}).AssertRedirect(team1URL)

	// Oyun taslağında javascript: ve data: video/indirme bağlantıları reddedilir.
	for _, badVideo := range []string{"javascript:alert(1)", "data:text/html,<script>alert(1)</script>"} {
		env.u1Browser.From(game1URL).Post(game1URL, url.Values{
			"title":     {"Güvenli Oyun"},
			"video_url": {badVideo},
		}).AssertRedirectBackWithErrors("video_url")
		env.u1Browser.From(game1URL).Post(game1URL, url.Values{
			"title":        {"Güvenli Oyun"},
			"download_url": {badVideo},
		}).AssertRedirectBackWithErrors("download_url")
	}

	// Geçerli https bağlantıları kabul edilir.
	env.u1Browser.Post(game1URL, url.Values{
		"title":          {"Güvenli Oyun"},
		"repository_url": {"https://github.com/baun-jam/harika-oyun"},
		"video_url":      {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"},
		"download_url":   {"https://example.com/oyun.zip"},
	}).AssertRedirect(game1URL)
}

// Unity ve Godot oyunlarının .wasm/.data dosyaları çoğu zaman 8 MB'ı aşar; hem oynanmalı hem indirilmelidir.
func TestSekizMBUstuOyunDosyasiOynanirVeIndirilir(t *testing.T) {
	env := jamTeslimOrtamHazirla(t, "jam-buyuk-oyun")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)
	env.u1Browser.Post(gameURL, url.Values{"title": {"Büyük Oyun"}}).AssertRedirect(gameURL)

	random := make([]byte, 9<<20)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	wasm := string(random)
	pkg := zipOlustur(t, map[string]string{"index.html": "<!doctype html><title>x</title>", "oyun.wasm": wasm})
	env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "oyun.zip", Content: pkg}).AssertRedirect(gameURL)

	page := env.u1Browser.Get(gameURL).AssertOK()
	play := strings.TrimSuffix(page.Prop[string]("page.draft.html5_play_url"), "index.html") + "oyun.wasm"
	res := env.c.NewBrowser().Get(play).AssertOK()
	if got := res.Body; got != wasm {
		t.Fatalf("oyun dosyası eksik ya da bozuk: %d bayt, beklenen %d", len(got), len(wasm))
	}
	res.AssertHeader("Content-Type", "application/wasm")
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "sandbox allow-scripts") {
		t.Fatalf("akışlı yanıtta oyun CSP'si yok: %q", csp)
	}

	download := env.u1Browser.Get(page.Prop[string]("page.draft.assets.0.url")).AssertOK()
	if got := download.Body; got != string(pkg) {
		t.Fatalf("indirilen paket eksik ya da bozuk: %d bayt, beklenen %d", len(got), len(pkg))
	}
	if d := download.Header.Get("Content-Disposition"); !strings.HasPrefix(d, "attachment") || !strings.Contains(d, "oyun.zip") {
		t.Fatalf("paket ek olarak inmeli: %q", d)
	}
}

// Açılınca sınırı aşan paket, o ana kadar yazdığı dosyaları diskte bırakmamalıdır.
func TestAcilincaSiniriAsanPaketArtikBirakmaz(t *testing.T) {
	env := jamTeslimOrtamHazirla(t, "jam-sisen-paket")
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)
	env.u1Browser.Post(gameURL, url.Values{"title": {"Büyük Oyun"}}).AssertRedirect(gameURL)
	part := strings.Repeat("0", 31<<20)
	pkg := zipOlustur(t, map[string]string{"index.html": "<!doctype html>", "a.data": part, "b.data": part})
	env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}},
		webtest.File{Field: "file", Name: "sisen.zip", Content: pkg}).AssertRedirectBackWithErrors("file")
	for path, err := range storage.From(env.c.Context()).AllFiles(env.c.Context(), "html5-bundles") {
		t.Fatalf("reddedilen paketten dosya kaldı: %s (%v)", path, err)
	}
}
