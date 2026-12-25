package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/services"
)

func menu(t *testing.T, c *laraveltest.Client) []services.NavItem {
	t.Helper()
	return c.Get("/bildirimler").AssertOK().Prop[[]services.NavItem]("nav")
}

func TestGiristenSonraHerkesKendiIsineGiderVeMenudekiHerBaglantiAcilir(t *testing.T) {
	// NEDEN: Giriş sonrası sayfa menünün ilk maddesidir. Menüdeki bir bağlantı o role 404 verirse
	// kullanıcı daha ilk ekranda çıkmaza girer; bu yüzden her madde gerçekten açılmalı.
	env := jamTeslimOrtamHazirla(t, "gezinme-jam")
	c := env.c
	juri := kullanici(t, c, "gezinme-juri", true, false)
	egitmen := kullanici(t, c, "gezinme-egitmen", true, false)
	ziyaretci := kullanici(t, c, "gezinme-ziyaretci", true, false)
	yonetici := kullanici(t, c, "gezinme-yonetici", true, true)
	etkinlikRolVer(env.orgBrowser, env.evID, juri.Email, "judge")
	etkinlikRolVer(env.orgBrowser, env.evID, egitmen.Email, "instructor")
	base := "/etkinlikler/gezinme-jam"

	for _, test := range []struct {
		user  *models.User
		first string
	}{
		{&env.org, "/yonetim/etkinlikler"}, {&yonetici, "/yonetim/etkinlikler"}, {&env.u1, base + "/takim"},
		{&juri, base + "/juri/oyunlar"}, {&egitmen, base + "/kamp"}, {&ziyaretci, "/etkinlikler"},
	} {
		browser := c.NewBrowser()
		browser.Post("/giris", url.Values{"email": {test.user.Email}, "password": {eskiParola}}).AssertRedirect(test.first)
		items := menu(t, browser)
		if items[0].Href != test.first {
			t.Fatalf("%s: ilk sayfa %s ama menünün ilk maddesi %s", test.user.Name, test.first, items[0].Href)
		}
		for _, item := range items {
			browser.Get(item.Href).AssertOK()
		}
	}

	// Rol geri alınınca bağlantı da kalkar.
	if _, err := db.Exec(c.Context(), `UPDATE event_memberships SET revoked_at = ? WHERE event_id = ? AND user_id = ?`,
		date.Now(c.Context()), env.evID, juri.ID); err != nil {
		t.Fatal(err)
	}
	browser := c.NewBrowser()
	browser.Post("/giris", url.Values{"email": {juri.Email}, "password": {eskiParola}}).AssertRedirect("/etkinlikler")
}

func TestEtkinlikMenusuYalnizYetkiliyeGiderVeOzetBekleyenIsleriSayar(t *testing.T) {
	// NEDEN: Sol menü ortak veriyle gider; yetkisiz birine özel etkinliğin adını sızdırmamalı.
	// Özetteki sayılar da gerçek kayıtlardan gelmeli, yoksa organizatörü yanıltır.
	env := jamTeslimOrtamHazirla(t, "ozet-jam")
	c := env.c
	path := etkinlikYolu(env.evID)

	page := env.orgBrowser.Get(path).AssertOK().AssertProp("section", "ozet").AssertProp("event_nav.slug", "ozet-jam")
	before := page.Prop[services.PendingWork]("pending")
	env.orgBrowser.Get(path+"/ayarlar").AssertOK().AssertProp("section", "ayarlar").AssertProp("pending", nil)
	env.orgBrowser.Get("/yonetim/etkinlikler").AssertOK().AssertProp("event_nav", nil)
	env.u1Browser.Get(path).AssertNotFound().AssertProp("event_nav", nil)

	if _, err := db.Exec(c.Context(), `INSERT INTO media_posts (event_id, author_user_id, kind, link_url, caption, visibility, status, created_at)
		VALUES (?, ?, 'link', 'https://ornek.edu.tr/paylasim', 'Sınama paylaşımı', 'event', 'pending', ?)`, env.evID, env.u1.ID, date.Now(c.Context())); err != nil {
		t.Fatal(err)
	}
	after := env.orgBrowser.Get(path).AssertOK().Prop[services.PendingWork]("pending")
	if after.PendingPosts != before.PendingPosts+1 {
		t.Fatalf("onay bekleyen paylaşım sayılmadı: önce %d, sonra %d", before.PendingPosts, after.PendingPosts)
	}
	teams, err := db.SelectOne[int](c.Context(), `SELECT count(*)::int FROM teams WHERE event_id = ? AND archived_at IS NULL`, env.evID)
	if err != nil || teams == 0 || after.TeamsNotSubmitted != teams {
		t.Fatalf("teslim etmeyen takım: %d, beklenen %d (%v)", after.TeamsNotSubmitted, teams, err)
	}

	// Ayarlar sayfasından kaydeden kişi aynı sayfada kalır, özetten gelen özete döner.
	quota := url.Values{"category": {"yeni"}, "capacity": {"3"}}
	env.orgBrowser.WithHeader("Referer", "http://localhost"+path+"/ayarlar").Post(path+"/kontenjanlar", quota).AssertRedirect(path + "/ayarlar")
	env.orgBrowser.WithHeader("Referer", fmt.Sprintf("https://baska.example%s/kopyala", path)).Post(path+"/kontenjanlar", quota).AssertRedirect(path)
}
