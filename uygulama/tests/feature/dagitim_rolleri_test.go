package feature_test

import (
	"encoding/json"
	"fmt"
	"go.laravel.com/config"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestZamanlayiciHatirlatmaVeOutboxGorevleriniKaydeder(t *testing.T) {
	// NEDEN: Render'da yalnız "her dakika schedule:run" çalışır (render.yaml game-jam-zamanlayici);
	// hatırlatma, planlı duyuru, e-posta yeniden denemesi ve davet süresi görevleri zamanlayıcıya
	// kayıtlı değilse üretimde hiç çalışmaz. Liste, schedule:run'ın göreceği görevlerin aynısıdır.
	c := tests.New(t)
	res := c.Command("schedule:list --json").AssertSuccessful()
	var tasks []struct {
		Expression string `json:"expression"`
		Command    string `json:"command"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &tasks); err != nil {
		t.Fatalf("schedule:list --json çözülemedi: %v\n%s", err, res.Stdout)
	}
	got := map[string]string{}
	for _, task := range tasks {
		got[task.Command] = task.Expression
	}
	want := map[string]string{
		"sertifika-kuyrugunu-kurtar":    "* * * * *",
		"hatirlatmalar":                 "*/5 * * * *",
		"planli-duyurular":              "* * * * *",
		"jam-sonuclarini-kesinlestir":   "* * * * *",
		"kabul-posta-yeniden-dene":      "* * * * *",
		"kabul-suresi-dolan-davetler":   "* * * * *",
		"yoklama-devamsizlik-uyarilari": "0 0 * * *",
	}
	for name, expr := range want {
		if got[name] != expr {
			t.Errorf("%s görevi %q ile zamanlanmalı, bulunan: %q (tüm liste: %v)", name, expr, got[name], got)
		}
	}
}

func TestOyunAlaniAyriAlanAdindaSunulurVeAnaAlanAdindaYanitVermez(t *testing.T) {
	// NEDEN: Üretimde GAME_SANDBOX_HOST tanımlanınca (YAYIN.md) oynatma adresi o alan adını
	// ve APP_URL şemasını kullanmalı, oyun yalnız o adda yanıt vermeli ve frame-ancestors
	// yalnız APP_URL kökenine izin vermelidir; aksi hâlde ana sitedeki iframe boş kalır.
	env := jamTeslimOrtamHazirla(t, "jam-oyun-alani", laraveltest.Env(map[string]string{
		"GAME_SANDBOX_HOST": "oyun.example.test",
	}))
	gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)
	env.u1Browser.Post(gameURL, url.Values{"title": {"Ayrı Alan"}}).AssertRedirect(gameURL)
	env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}}, webtest.File{Field: "file", Name: "oyun.zip",
		Content: zipOlustur(t, map[string]string{"index.html": "<!doctype html><p>AYRI-ALAN</p>", "app.js": "console.log(1);"})}).
		AssertRedirect(gameURL)

	playURL := env.u1Browser.Get(gameURL).AssertOK().Prop[string]("page.draft.html5_play_url")
	parsed, err := url.Parse(playURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Host != "oyun.example.test" || parsed.Scheme != "http" || !strings.HasPrefix(parsed.Path, "/oyun-alani-imzali/") {
		t.Fatalf("oynatma adresi oyun alanı adında ve APP_URL şemasında olmalı: %q", playURL)
	}

	guest := env.c.NewBrowser()
	res := guest.Get(playURL).AssertOK().AssertSee("AYRI-ALAN")
	csp := res.Header.Get("Content-Security-Policy")
	appOrigin := strings.TrimRight(config.From(env.c.Context()).App.URL, "/")
	if !strings.HasSuffix(csp, "frame-ancestors 'self' "+appOrigin) {
		t.Fatalf("frame-ancestors APP_URL kökenine izin vermeli: %q", csp)
	}
	res.AssertHeaderMissing("Set-Cookie")
	guest.Get(parsed.Path).AssertNotFound()
}
