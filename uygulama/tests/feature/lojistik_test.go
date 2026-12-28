package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/services"
)

const lojistikTahsisSQL = `INSERT INTO workspace_allocations (event_id, workspace_id, team_id, starts_at, ends_at)
	VALUES (?, ?, ?, ?, ?)`

func lojistikTakim(t *testing.T, e butceOrtam, eventID int64, slug string) int64 {
	t.Helper()
	return e.kimlik(t, "INSERT INTO teams (event_id, slug, name) VALUES (?, ?, ?) RETURNING id", eventID, slug, slug)
}

func lojistikAlan(t *testing.T, e butceOrtam, name string, capacity int) int64 {
	t.Helper()
	base := e.base + "/lojistik"
	e.org.Post(base+"/alanlar", url.Values{"name": {name}, "capacity": {fmt.Sprint(capacity)}}).AssertRedirect(base)
	return e.kimlik(t, "SELECT id FROM event_workspaces WHERE event_id = ? AND name = ?", e.evID, name)
}

func lojistikTahsisFormu(workspace, team int64, start, end string) url.Values {
	return url.Values{
		"workspace_id": {fmt.Sprint(workspace)}, "team_id": {fmt.Sprint(team)},
		"starts_at": {start}, "ends_at": {end},
	}
}

func TestLojistikTahsisCakismalariVeBitisikSaatler(t *testing.T) {
	e := butceOrtamiHazirla(t, "lojistik-cakisma")
	base := e.base + "/lojistik"
	a := lojistikAlan(t, e, "A Salonu", 4)
	b := lojistikAlan(t, e, "B Salonu", 4)
	bir := lojistikTakim(t, e, e.evID, "bir")
	iki := lojistikTakim(t, e, e.evID, "iki")
	const start, next, end = "2027-03-15T10:00", "2027-03-15T11:00", "2027-03-15T12:00"

	e.org.Post(base+"/tahsisler", lojistikTahsisFormu(a, bir, start, next)).AssertRedirect(base)
	e.org.From(base).Post(base+"/tahsisler", lojistikTahsisFormu(a, iki, start, next)).
		AssertRedirectBackWithErrors("starts_at").AssertInvalidMessage("starts_at", "Bu saatlerde alanın başka bir tahsisi var.")
	e.org.From(base).Post(base+"/tahsisler", lojistikTahsisFormu(b, bir, start, next)).
		AssertRedirectBackWithErrors("starts_at").AssertInvalidMessage("starts_at", "Bu saatlerde takımın başka bir tahsisi var.")
	e.org.Post(base+"/tahsisler", lojistikTahsisFormu(a, bir, next, end)).AssertRedirect(base)
	id := e.kimlik(t, "SELECT min(id) FROM workspace_allocations WHERE event_id = ?", e.evID)
	path := fmt.Sprintf("%s/tahsisler/%d", base, id)
	e.org.Put(path, lojistikTahsisFormu(b, bir, start, next)).AssertRedirect(base)
	e.org.From(base).Put(path, lojistikTahsisFormu(b, bir, start, end)).
		AssertRedirectBackWithErrors("starts_at").AssertInvalidMessage("starts_at", "Bu saatlerde takımın başka bir tahsisi var.")

	page := e.org.Get(base).AssertOK().AssertInertia("Etkinlik/Lojistik").Prop[services.LogisticsPage]("page")
	if len(page.Allocations) != 2 || len(page.Workspaces) != 2 {
		t.Fatalf("İki alan ve iki tahsis bekleniyordu: %+v", page)
	}
	e.org.From(base).Delete(fmt.Sprintf("%s/alanlar/%d", base, b)).
		AssertRedirectBackWithErrors("workspace_id").AssertInvalidMessage("workspace_id", "Tahsisli alan silinemez. Önce tahsisleri silin.")
	e.org.Delete(path).AssertRedirect(base)
	e.org.Delete(fmt.Sprintf("%s/alanlar/%d", base, b)).AssertRedirect(base)
	e.c.AssertDatabaseMissing("workspace_allocations", db.Values{"id": id})
	e.c.AssertDatabaseMissing("event_workspaces", db.Values{"id": b})
}

func TestLojistikKapasiteVeSonradanEklenenUye(t *testing.T) {
	e := butceOrtamiHazirla(t, "lojistik-kapasite")
	base := e.base + "/lojistik"
	jamKotaEkle(t, e.c, e.evID, "programci", 8)
	team := lojistikTakim(t, e, e.evID, "takim")
	alan := lojistikAlan(t, e, "Salon", 1)
	alanYolu := fmt.Sprintf("%s/alanlar/%d", base, alan)
	addMember := func(prefix string) {
		t.Helper()
		user := kullanici(t, e.c, prefix, true, false)
		etkinlikRolVer(e.c, e.evID, user.Email, models.EventParticipant)
		if _, err := db.Exec(e.c.Context(), `INSERT INTO team_members (event_id, team_id, user_id, category, joined_at, changed_by)
			VALUES (?, ?, ?, 'programci', ?, ?)`, e.evID, team, user.ID, date.Now(e.c.Context()), e.orgUser.ID); err != nil {
			t.Fatal(err)
		}
	}
	addMember("lojistik-uye-bir")
	zone, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		t.Fatal(err)
	}
	first := date.Now(e.c.Context()).In(zone).Truncate(time.Minute).Add(time.Hour)
	next := first.Add(time.Hour)
	const local = "2006-01-02T15:04"
	start, end := first.Format(local), next.Format(local)
	e.org.Post(base+"/tahsisler", lojistikTahsisFormu(alan, team, start, end)).AssertRedirect(base)
	addMember("lojistik-uye-iki")

	page := e.org.Get(base).AssertOK().Prop[services.LogisticsPage]("page")
	if len(page.Allocations) != 1 || page.Allocations[0].MemberCount != 2 || page.Workspaces[0].Capacity != 1 {
		t.Fatalf("Sonradan katılan üye doluluğa yansımadı: %+v", page)
	}
	teamPage := e.org.Get("/etkinlikler/" + e.slug + "/takim/" + fmt.Sprint(team)).AssertOK().
		AssertInertia("Jam/Takim").Prop[*services.TeamWorkspaceAllocation]("workspace.workspace_allocation")
	if teamPage == nil || teamPage.Name != "Salon" || !teamPage.StartsAt.Equal(first) {
		t.Fatalf("Takım sayfasında sıradaki alan bekleniyordu: %+v", teamPage)
	}
	sonraki := lojistikTahsisFormu(alan, team, end, next.Add(time.Hour).Format(local))
	e.org.From(base).Post(base+"/tahsisler", sonraki).AssertRedirectBackWithErrors("workspace_id")

	startsAt := next.UTC()
	sqlHatasiIcerir(t, e.c, "kapasitesini aşıyor", lojistikTahsisSQL, e.evID, alan, team, startsAt, startsAt.Add(time.Hour))

	e.org.Put(alanYolu, url.Values{"name": {"Salon"}, "capacity": {"2"}}).AssertRedirect(base)
	e.org.From(base).Put(alanYolu, url.Values{"name": {"Salon"}, "capacity": {"1"}}).
		AssertRedirectBackWithErrors("capacity")
	sqlHatasiIcerir(t, e.c, "üye sayısının altına", "UPDATE event_workspaces SET capacity = 1 WHERE id = ?", alan)
}

func TestLojistikYetkiEtkinlikKapsamiVeArsiv(t *testing.T) {
	e := butceOrtamiHazirla(t, "lojistik-yetki")
	base := e.base + "/lojistik"
	digerEvent := kampEtkinligiHazirla(t, e.c, "lojistik-diger")
	a := lojistikAlan(t, e, "Salon", 4)
	team := lojistikTakim(t, e, e.evID, "bizim")
	digerTeam := lojistikTakim(t, e, digerEvent, "diger")
	digerAlan := e.kimlik(t, "INSERT INTO event_workspaces (event_id, name, capacity) VALUES (?, 'Dış alan', 9) RETURNING id", digerEvent)
	digerOrg := kullanici(t, e.c, "lojistik-diger-org", true, false)
	etkinlikRolVer(e.c, digerEvent, digerOrg.Email, models.EventOrganizer)
	browser := e.c.NewBrowser()
	girisYap(browser, digerOrg.Email, eskiParola)

	const start, end = "2027-03-15T10:00", "2027-03-15T11:00"
	form := lojistikTahsisFormu(a, team, start, end)
	browser.Get(base).AssertNotFound()
	browser.Post(base+"/tahsisler", form).AssertNotFound()
	e.org.Post(base+"/tahsisler", lojistikTahsisFormu(a, digerTeam, start, end)).AssertNotFound()
	e.org.Post(base+"/tahsisler", lojistikTahsisFormu(digerAlan, team, start, end)).AssertNotFound()

	from := time.Date(2027, 3, 15, 7, 0, 0, 0, time.UTC)
	for _, ids := range [][2]int64{{a, digerTeam}, {digerAlan, team}} {
		err := db.Transaction(e.c.Context(), func(tx context.Context) error {
			_, err := db.Exec(tx, lojistikTahsisSQL, e.evID, ids[0], ids[1], from, from.Add(time.Hour))
			return err
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
			t.Fatalf("Bileşik yabancı anahtar ihlali bekleniyordu: %v", err)
		}
	}
	e.org.Post(base+"/tahsisler", form).AssertRedirect(base)
	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	e.org.From(base).Post(base+"/tahsisler", form).AssertRedirectBackWithErrors("status")
	if !e.org.Get(base).AssertOK().Prop[bool]("page.read_only") {
		t.Fatal("Arşivlenmiş lojistik sayfası salt okunur olmalı.")
	}
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", lojistikTahsisSQL, e.evID, a, team, from.Add(time.Hour), from.Add(2*time.Hour))
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", "UPDATE event_workspaces SET name = 'Yeni' WHERE id = ?", a)
	sqlHatasiIcerir(t, e.c, "Arşivlenmiş", `INSERT INTO event_meals (event_id, served_at, kind, headcount, created_by)
		VALUES (?, ?, 'ikram', 1, ?)`, e.evID, from, e.orgUser.ID)
}

func TestLojistikYemekSaatDilimiVeSorumlu(t *testing.T) {
	e := butceOrtamiHazirla(t, "lojistik-yemek")
	base := e.base + "/lojistik"
	e.org.Post(e.base+"/ayarlar", url.Values{"key": {"saat_dilimi"}, "value": {`"Europe/Istanbul"`}}).AssertRedirect(e.base)
	other := kullanici(t, e.c, "lojistik-sorumlu-degil", true, false)
	form := url.Values{
		"served_at": {"2027-03-15T00:15"}, "kind": {"ikram"}, "headcount": {"30"}, "note": {"Çay"},
		"responsible_user_id": {fmt.Sprint(other.ID)},
	}
	e.org.From(base).Post(base+"/yemekler", form).AssertRedirectBackWithErrors("responsible_user_id")
	form.Set("responsible_user_id", fmt.Sprint(e.orgUser.ID))
	e.org.Post(base+"/yemekler", form).AssertRedirect(base).AssertFlash("notice", "Yemek kaydedildi.")
	page := e.org.Get(base).AssertOK().Prop[services.LogisticsPage]("page")
	want := time.Date(2027, 3, 14, 21, 15, 0, 0, time.UTC)
	if len(page.Meals) != 1 || !page.Meals[0].ServedAt.Equal(want) || page.Meals[0].ServedAt.Day() != 15 {
		t.Fatalf("Servis saati etkinlik saat diliminde bekleniyordu: %+v", page.Meals)
	}
	id := page.Meals[0].ID
	path := fmt.Sprintf("%s/yemekler/%d", base, id)
	form.Set("headcount", "35")
	form.Del("responsible_user_id")
	e.org.Put(path, form).AssertRedirect(base)
	e.c.AssertDatabaseHas("event_meals", db.Values{"id": id, "headcount": 35})
	e.org.Delete(path).AssertRedirect(base)
	e.c.AssertDatabaseMissing("event_meals", db.Values{"id": id})
}
