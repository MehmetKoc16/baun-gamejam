package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func TestOrnekHesapGirisiYalnizDemoOrtamindaVeListedekilere(t *testing.T) {
	// NEDEN: Parolasız giriş gerçek kurulumda hiç olmamalı; demoda da listedeki hesapların dışına çıkamamalı.
	c := tests.New(t)
	kullanici(t, c, "yonetici", true, true)
	kullanici(t, c, "egitmen", false, false)
	gizli := kullanici(t, c, "liste-disi", true, true)

	t.Setenv("DEMO_SIFIRLA", "")
	if n := len(c.Get("/giris").AssertInertia("Kimlik/Giris").Prop[[]services.OrnekHesap]("samples")); n != 0 {
		t.Fatalf("demo kapalıyken %d örnek hesap gösterildi", n)
	}
	c.PostJSON("/giris/ornek/yonetici", nil).AssertNotFound()
	c.Get("/yonetim/kullanicilar").AssertRedirect("/giris")

	t.Setenv("DEMO_SIFIRLA", "true")
	sayfa := c.Get("/giris").AssertOK()
	if n := len(sayfa.Prop[[]services.OrnekHesap]("samples")); n != 8 {
		t.Fatalf("örnek hesap sayısı %d, 8 bekleniyordu", n)
	}
	sayfa.AssertDontSee("@ornek.edu.tr")
	for _, anahtar := range []string{"liste-disi", url.PathEscape(gizli.Email), "egitmen", "juri"} {
		c.PostJSON("/giris/ornek/"+anahtar, nil).AssertNotFound()
	}
	c.Get("/yonetim/kullanicilar").AssertRedirect("/giris")

	c.PostJSON("/giris/ornek/yonetici", nil).AssertNoContent()
	c.Get("/yonetim/kullanicilar").AssertOK()
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.GirisOrnekHesap})
	c.AssertDatabaseMissing("audit_logs", db.Values{"action": services.GirisBasarili})
}

func TestOrnekHesapDemodaKimseyeKapatilamaz(t *testing.T) {
	// NEDEN: Ortak hesabı bir ziyaretçi kapatabilirse sonraki ziyaretçi (hoca) içeri giremez.
	t.Setenv("DEMO_SIFIRLA", "true")
	c := tests.New(t)
	admin := kullanici(t, c, "yonetici", true, true)
	juri := kullanici(t, c, "juri1", true, false)
	katilimci := kullanici(t, c, "katilimci01", true, false)
	siradan := kullanici(t, c, "siradan", true, false)
	c.PostJSON("/giris/ornek/yonetici", nil).AssertNoContent()
	id := etkinlikOlustur(t, c, "ornek-koruma", "public")
	for _, u := range []models.User{juri, siradan} {
		etkinlikRolVer(c, id, u.Email, models.EventJudge)
	}
	etkinlikRolVer(c, id, katilimci.Email, models.EventParticipant)
	sil := func(userID int64, rol string) string {
		return fmt.Sprintf("%s/uyeler/%d", etkinlikYolu(id), uyelikID(t, c, id, userID, rol))
	}

	for _, u := range []models.User{admin, juri} {
		c.PostJSON(fmt.Sprintf("/yonetim/kullanicilar/%d/pasiflestir", u.ID), nil).AssertUnprocessable()
	}
	c.DeleteJSON(sil(juri.ID, models.EventJudge), nil).AssertUnprocessable()
	c.DeleteJSON(sil(katilimci.ID, models.EventParticipant), nil).AssertUnprocessable()
	c.DeleteJSON(sil(siradan.ID, models.EventJudge), nil).AssertRedirect(etkinlikYolu(id))
	c.PostJSON(fmt.Sprintf("/yonetim/kullanicilar/%d/pasiflestir", siradan.ID), nil).AssertRedirect("/yonetim/kullanicilar")
	c.AssertDatabaseHas("users", db.Values{"id": juri.ID, "is_active": true})
	c.AssertDatabaseHas("users", db.Values{"id": siradan.ID, "is_active": false})

	// Demo kapalıyken aynı hesap sıradan bir hesaptır.
	t.Setenv("DEMO_SIFIRLA", "")
	c.DeleteJSON(sil(juri.ID, models.EventJudge), nil).AssertRedirect(etkinlikYolu(id))
}

func TestOrnekHesaptaOtekiZiyaretciKorunur(t *testing.T) {
	// NEDEN: Aynı hesabı kullanan yabancılar birbirinin oturumunu kapatamamalı, IP adresini görememeli.
	t.Setenv("DEMO_SIFIRLA", "true")
	c := tests.New(t).WithIP("203.0.113.10")
	admin := kullanici(t, c, "yonetici", true, true)
	hoca := c.NewBrowser().WithIP("198.51.100.77")
	hoca.PostJSON("/giris/ornek/yonetici", nil).AssertNoContent()
	hocaRef := oturumReferansi(t, c, admin.ID)
	c.PostJSON("/giris/ornek/yonetici", nil).AssertNoContent()

	satirlar := c.Get("/oturumlar").AssertProp("shared", true).Prop[[]services.SessionRow]("sessions")
	if len(satirlar) != 2 {
		t.Fatalf("oturum sayısı %d, 2 bekleniyordu", len(satirlar))
	}
	var kendi string
	for _, s := range satirlar {
		beklenen := "198.51.*.*"
		if s.Current {
			beklenen, kendi = "203.0.113.10", s.Reference
		}
		if s.IPAddress == nil || *s.IPAddress != beklenen {
			t.Fatalf("IP %v, %s bekleniyordu", s.IPAddress, beklenen)
		}
	}
	c.Get("/yonetim/denetim").AssertOK().AssertSee("198.51.*.*").AssertDontSee("198.51.100.77")

	c.PostJSON("/oturumlar/digerlerini-kapat", nil).AssertUnprocessable()
	c.DeleteJSON("/oturumlar/"+hocaRef, nil).AssertUnprocessable()
	hoca.Get("/oturumlar").AssertOK()
	c.DeleteJSON("/oturumlar/"+kendi, nil).AssertNoContent()
	c.Get("/oturumlar").AssertRedirect("/giris")
	hoca.Get("/oturumlar").AssertOK()
}

func TestOrnekKatilimciEtkinliktenAyrilamaz(t *testing.T) {
	// NEDEN: Örnek katılımcı ayrılırsa takım ve oyun sayfası sonraki ziyaretçiye kapanır.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	katilimci := kullanici(t, c, "katilimci01", true, false)
	id := etkinlikOlustur(t, c, "ornek-ayrilma", "public")
	etkinlikRolVer(c, id, katilimci.Email, models.EventParticipant)
	t.Setenv("DEMO_SIFIRLA", "true")
	k := c.NewBrowser()
	k.PostJSON("/giris/ornek/katilimci", nil).AssertNoContent()
	k.PostJSON("/etkinlikler/ornek-ayrilma/ayril", map[string]any{"reason": "deneme"}).AssertUnprocessable()
	c.AssertDatabaseHas("event_memberships", db.Values{"event_id": id, "user_id": katilimci.ID, "revoked_at": nil})
}

func TestOrnekHesaplarinHepsiOrnekVeriyleAcilir(t *testing.T) {
	// NEDEN: Tohumda olmayan bir hesap listede kalırsa giriş düğmesi boşa çıkar; açılan ilk sayfa da
	// rolün işini göstermeli (eğitmen, eğitimi olmayan yeni etkinliğin boş takvimine düşüyordu).
	suren := "/etkinlikler/baun-game-jam-2"
	ilkSayfa := map[string]string{
		"yonetici": "/yonetim/etkinlikler", "organizator": "/yonetim/etkinlikler", "egitmen": suren + "/kamp",
		"yardimci-egitmen": suren + "/kamp", "juri": suren + "/juri/oyunlar", "katilimci": suren + "/takim",
		"basvuru-sahibi": "/etkinlikler/baun-game-jam-3/basvurum", "ziyaretci": "/etkinlikler",
	}
	t.Setenv("DEMO_PAROLA", "OrnekDemo-2026!#")
	t.Setenv("DEMO_SIFIRLA", "true")
	c := tests.New(t, laraveltest.FakeDisk())
	c.Seed("ornek_veri")
	for _, h := range services.SampleAccounts() {
		tarayici := c.NewBrowser()
		tarayici.PostJSON("/giris/ornek/"+h.Key, nil).AssertNoContent()
		tarayici.Get("/panelim").AssertRedirect(ilkSayfa[h.Key])
		tarayici.Get("/profil").AssertOK().AssertProp("profile.email", h.Email)
		// Etkinlik sayfasının ana düğmesi bu iki bilgiden seçilir.
		tarayici.Get("/etkinlikler/baun-game-jam-3").AssertOK().AssertProp("jam_links.applied", h.Key == "basvuru-sahibi")
		tarayici.Get(suren).AssertOK().AssertProp("jam_links.camp",
			slices.Contains([]string{"organizator", "egitmen", "yardimci-egitmen", "katilimci"}, h.Key))
	}
}

func TestOrnekHesaptaParolaDenenemez(t *testing.T) {
	// NEDEN: Örnek hesapların parolası ortaktır; parolasız giren biri değiştirme sayfasında deneyerek
	// bulabilirse hepsini ele geçirir. Gerçek hesapta da deneme sayısı sınırlı olmalı.
	t.Setenv("DEMO_SIFIRLA", "true")
	c := tests.New(t)
	kullanici(t, c, "yonetici", true, true)
	siradan := kullanici(t, c, "siradan", true, false)
	c.PostJSON("/giris/ornek/yonetici", nil).AssertNoContent()
	dogru := map[string]any{"current_password": eskiParola, "password": yeniParola}
	c.PostJSON("/parola-degistir", dogru).AssertUnprocessable()
	c.AssertDatabaseMissing("audit_logs", db.Values{"action": services.ParolaDegistirildi})

	s := c.NewBrowser().WithIP("203.0.113.40")
	girisYap(s, siradan.Email, eskiParola)
	for range 10 {
		s.PostJSON("/parola-degistir", map[string]any{"current_password": "yanlis-deneme", "password": yeniParola}).AssertUnprocessable()
	}
	s.PostJSON("/parola-degistir", dogru).AssertTooManyRequests()
}

func TestOrnekHesaplarinEtkinligiDemodaArsivlenemez(t *testing.T) {
	// NEDEN: Yönetici tarihleri geçmişe alıp etkinliği arşivlerse eğitmen, jüri ve katılımcı
	// hesapları boş sayfaya düşüyordu; arşiv geri alınamaz.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	juri := kullanici(t, c, "juri1", true, false)
	siradan := kullanici(t, c, "siradan", true, false)
	t.Setenv("DEMO_SIFIRLA", "true")
	arsivle := func(slug, email string) int64 {
		id := etkinlikOlustur(t, c, slug, "public")
		etkinlikRolVer(c, id, email, models.EventJudge)
		c.Post(etkinlikYolu(id)+"/durum", url.Values{"status": {models.EventPublished}}).AssertRedirect(etkinlikYolu(id))
		f := etkinlikFormu(slug, "public")
		for i, k := range []string{"application_opens_at", "application_closes_at", "training_starts_at", "training_ends_at",
			"jam_starts_at", "submission_closes_at", "results_publish_at"} {
			f.Set(k, fmt.Sprintf("2020-01-0%dT10:00:00+03:00", i+1))
		}
		c.Put(etkinlikYolu(id), f)
		c.Post(etkinlikYolu(id)+"/durum", url.Values{"status": {models.EventArchived}})
		return id
	}
	korunan := arsivle("ornekli", juri.Email)
	c.AssertDatabaseHas("events", db.Values{"id": korunan, "status": models.EventPublished})
	serbest := arsivle("orneksiz", siradan.Email)
	c.AssertDatabaseHas("events", db.Values{"id": serbest, "status": models.EventArchived})
}

func TestDemodaToplamDepolamaSinirlanir(t *testing.T) {
	// NEDEN: Herkes yönetici olabildiği için etkinlik kotası yükseltilip sunucunun diski doldurulabilirdi.
	e := butceOrtamiHazirla(t, "demo-disk")
	gorunum := e.base + "/gorunum"
	logo := webtest.File{Field: "logo", Name: "logo.jpg", Content: medyaJPEG(t, 48, 48, 1, "")}
	if _, err := db.Exec(e.c.Context(), `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
		VALUES (?, 'depolama_kotasi_mb', '{"etkinlik":10240,"takim":100,"kisi":50}', now())`, e.evID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(e.c.Context(), `INSERT INTO files (event_id, owner_user_id, storage_key, visibility, mime_type, size_bytes, sha256, created_at)
		VALUES (?, ?, 'demo-disk/dolu.jpg', 'public', 'image/jpeg', ?, sha256('dolu'), now())`, e.evID, e.orgUser.ID, int64(1<<30)); err != nil {
		t.Fatal(err)
	}
	form := temaFormu("#1e3a8a", "#ffffff", "#0f172a")
	t.Setenv("DEMO_SIFIRLA", "true")
	once := diskDosyaSayisi(t, e.c.Context())
	e.org.From(gorunum).Upload(gorunum, form, logo).AssertRedirectBackWithErrors("logo")
	if sonra := diskDosyaSayisi(t, e.c.Context()); sonra != once {
		t.Fatalf("reddedilen dosya diskte kaldı: %d → %d", once, sonra)
	}
	t.Setenv("DEMO_SIFIRLA", "")
	e.org.Upload(gorunum, form, logo).AssertRedirect(gorunum)
}
