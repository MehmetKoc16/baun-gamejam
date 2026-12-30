package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestOrnekOyunlarTarayicidaOynanir(t *testing.T) {
	t.Setenv("DEMO_PAROLA", "OrnekDemo-2026!#")
	client := tests.New(t, laraveltest.FakeDisk())
	client.Seed("ornek_veri")
	ctx := client.Context()

	eksik, err := db.Select[string](ctx, `SELECT g.slug FROM games g WHERE NOT EXISTS (
		SELECT 1 FROM game_versions v WHERE v.game_id = g.id AND v.html5_bundle_key IS NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	if len(eksik) > 0 {
		t.Errorf("HTML5 paketi olmayan örnek oyunlar: %v", eksik)
	}

	guest := client.NewBrowser()
	for _, slug := range []string{"frekans-94", "son-istasyon", "mors-kulesi"} {
		page := guest.Get("/etkinlikler/baun-game-jam-2025-kis/oyunlar/" + slug).AssertOK()
		playURL := page.Prop[string]("game.version.html5_play_url")
		base, found := strings.CutSuffix(playURL, "index.html")
		if !found {
			t.Fatalf("%s oynatma adresi = %q", slug, playURL)
		}
		for _, file := range []string{"index.html", "oyun.js", "ortak.js", "ortak.css"} {
			guest.Get(base + file).AssertOK()
		}
		guest.Get(base + "kapak.jpg").AssertNotFound()
	}
}
