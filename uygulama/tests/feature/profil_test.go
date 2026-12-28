package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/services"
	"app/tests"
)

func TestProfilYalnizOturumSahibiniGuncellerVeYetkiAlanlariniYokSay(t *testing.T) {
	c := tests.New(t)
	owner := kullanici(t, c, "profil-sahibi", true, false)
	other := kullanici(t, c, "profil-digeri", true, true)
	girisYap(c, owner.Email, eskiParola)
	c.Get("/profil").AssertOK().AssertInertia("Kimlik/Profil").AssertProp("profile.email", owner.Email)
	c.Put("/profil", url.Values{
		"id": {fmt.Sprint(other.ID)}, "email": {other.Email}, "is_system_admin": {"true"}, "is_active": {"false"},
		"name": {"Yeni Profil Adı"}, "phone": {"+90 (555) 123-4567"},
	}).AssertRedirect("/profil").AssertFlash("notice", "Profiliniz güncellendi.")
	c.AssertDatabaseHas("users", db.Values{"id": owner.ID, "name": "Yeni Profil Adı", "phone": "+90 (555) 123-4567"})
	c.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name, "email": other.Email, "is_system_admin": true, "is_active": true})
	state, err := db.SelectOne[string](c.Context(), "SELECT after_state::text FROM audit_logs WHERE action = ? AND resource_id = ?", services.ProfilGuncellendi, owner.ID)
	if err != nil || state == "" || containsAny(state, "+90", "555", "123-4567") || !containsAny(state, "name", "phone") {
		t.Fatalf("profil denetimi alan adlarıyla sınırlı değil: %v", err)
	}
}

func TestProfilGecersizAlanlariReddeder(t *testing.T) {
	c := tests.New(t)
	u := kullanici(t, c, "profil-gecersiz", true, false)
	girisYap(c, u.Email, eskiParola)
	for _, tc := range []struct {
		field string
		value string
	}{
		{"name", " A "},
		{"name", "Geçersiz\nAd"},
		{"phone", "0555abc1234"},
		{"phone", "12345"},
		{"github_url", "https://github.com/user/repo"},
		{"github_url", "https://user@github.com/user"},
		{"github_url", "https://github.com/user?tab=projects"},
	} {
		form := url.Values{"name": {"Örnek Kullanıcı"}, tc.field: {tc.value}}
		c.From("/profil").Put("/profil", form).AssertRedirectBackWithErrors(tc.field)
	}
}

func TestProfilAdDegisikligiUyelikAdiniDegistirmez(t *testing.T) {
	c := tests.New(t)
	etkinlikAdmin(t, c)
	u := kullanici(t, c, "profil-uye", true, false)
	id := etkinlikOlustur(t, c, "profil-uyelik", "private")
	etkinlikRolVer(c, id, u.Email, "participant")
	if _, err := db.Exec(c.Context(), "UPDATE event_memberships SET public_name = ? WHERE event_id = ? AND user_id = ?", "Eski Görünen Ad", id, u.ID); err != nil {
		t.Fatal(err)
	}
	browser := c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	browser.Put("/profil", url.Values{"name": {"Yeni Görünen Ad"}}).AssertRedirect("/profil")
	c.AssertDatabaseHas("event_memberships", db.Values{"event_id": id, "user_id": u.ID, "public_name": "Eski Görünen Ad"})
}

func TestMisafirProfilGirisSayfasinaYonlenir(t *testing.T) {
	tests.New(t).Get("/profil").AssertRedirect("/giris")
}

func containsAny(value string, parts ...string) bool {
	for _, part := range parts {
		if strings.Contains(value, part) {
			return true
		}
	}
	return false
}
