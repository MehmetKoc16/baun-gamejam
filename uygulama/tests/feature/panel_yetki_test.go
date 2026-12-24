package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestPanelYoneticiyeOrganizatorBaglantilariniGostermeyiSoyler(t *testing.T) {
	// NEDEN: Sistem yöneticisi organizatör olmadığı etkinliğin panelini açabiliyor ama 14 ekranda
	// 404 alıyordu; panel bu bağlantıları can_organize bilgisine göre gizler. Bilgi, sunucunun
	// gerçek kararıyla aynı olmalı: false iken ekran 404, true iken 200.
	c := tests.New(t)
	admin := kullanici(t, c, "panel-admin", true, true)
	ev := anaSayfaEtkinligi(c, "panel-jam", "Panel Jam", models.EventPublished, models.EventPublic, 0)
	girisYap(c, admin.Email, eskiParola)
	base := etkinlikYolu(ev.ID)
	organizatorEkranlari := []string{"/kriterler", "/secim", "/kabul", "/egitimler", "/devam", "/takimlar", "/tema", "/izleme",
		"/juri-kriterleri", "/juri-atamalari", "/duyurular", "/eposta-sablonlari", "/envanter", "/gorevler"}

	if c.Get(base).AssertOK().Prop[bool]("can_organize") {
		t.Fatal("organizatör olmayan yöneticiye can_organize=true döndü")
	}
	for _, path := range organizatorEkranlari {
		c.Get(base + path).AssertNotFound()
	}
	for _, path := range []string{"/basvurular", "/form", "/sonuclar", "/medya", "/sertifikalar", "/gorunum", "/istatistik", "/kopyala"} {
		c.Get(base + path).AssertOK()
	}

	if _, err := db.Exec(c.Context(), `INSERT INTO event_memberships (event_id, user_id, public_name, role, granted_at)
		VALUES (?, ?, 'Panel Yöneticisi', 'organizer', ?)`, ev.ID, admin.ID, date.Now(c.Context())); err != nil {
		t.Fatal(err)
	}
	if !c.Get(base).AssertOK().Prop[bool]("can_organize") {
		t.Fatal("organizatöre can_organize=false döndü")
	}
	for _, path := range organizatorEkranlari {
		c.Get(base + path).AssertOK()
	}
}
