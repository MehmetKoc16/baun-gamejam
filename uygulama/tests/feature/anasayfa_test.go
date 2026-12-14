package feature_test

import (
	"encoding/json"
	"mime"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnaSayfaAciliyor(t *testing.T) {
	// NEDEN: Ziyaretçi giriş yapmadan Game Jam ana sayfasına erişebilmeli.
	client := tests.New(t)
	client.Get("/").AssertOK().
		AssertHeaderContains("Content-Type", "text/html").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertSeeHTML(`<canvas id="sahne-tuval"`).
		AssertSeeHTML(`src="/anasayfa/arayuz.js"`)
}

func TestMisafireKullaniciBilgisiNullGider(t *testing.T) {
	// NEDEN: Boş nesne ({}) istemcide "girişli" sayılıyor ve misafire Çıkış/Oturumlar menüsü gösteriliyordu.
	client := tests.New(t)
	client.Get("/giris").AssertOK().AssertProp("user", nil)
}

func TestAnaSayfaAcikBasvuruyuOneCikarir(t *testing.T) {
	// NEDEN: Yaklaşan bir etkinlik, başvurusu açık etkinliğin gerçek bağlantısını perdelememeli.
	c := tests.New(t)
	event := anaSayfaEtkinligi(c, "acik-jam", "Açık Game Jam", models.EventPublished, models.EventPublic, 0)
	anaSayfaEtkinligi(c, "gelecek-jam", "Gelecek Game Jam", models.EventPublished, models.EventPublic, 1)
	c.TravelTo(event.ApplicationOpensAt.Add(time.Hour))

	res := c.Get("/").AssertOK().AssertSee(event.Name).
		AssertSeeHTML(`href="/etkinlikler/acik-jam/basvuru"`).
		AssertSeeHTML(`href="mailto:jam@ornek.edu.tr"`).
		AssertDontSee("Gelecek Game Jam")
	var data struct {
		Closing time.Time `json:"kapanis"`
		Phases  []struct {
			Start time.Time `json:"baslangic"`
			End   time.Time `json:"bitis"`
		} `json:"asamalar"`
	}
	if err := json.Unmarshal(anaSayfaEtkinlikJSON(t, res.Body), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Closing.Equal(event.ApplicationClosesAt) || len(data.Phases) != 4 ||
		!data.Phases[1].Start.Equal(event.TrainingStartsAt) || !data.Phases[2].End.Equal(event.SubmissionClosesAt) {
		t.Fatalf("Geri sayım ve görev tarihleri etkinliğe uymuyor: %+v", data)
	}
	c.Get("/etkinlikler/acik-jam/basvuru").AssertOK()
}

func TestAnaSayfaEnYakinGelecektekiSonraSonTamamlananEtkinligiSecer(t *testing.T) {
	// NEDEN: Başvurular kapalıyken ziyaretçiye önce en yakın program, sonra son tamamlanan etkinlik gösterilmeli.
	c := tests.New(t)
	anaSayfaEtkinligi(c, "eski", "Eski Game Jam", models.EventPublished, models.EventPublic, -1)
	son := anaSayfaEtkinligi(c, "son", "Son Game Jam", models.EventPublished, models.EventPublic, 0)
	anaSayfaEtkinligi(c, "uzak", "Uzak Game Jam", models.EventPublished, models.EventPublic, 1)
	c.TravelTo(son.ApplicationOpensAt.Add(-time.Hour))
	c.Get("/").AssertOK().AssertSee(son.Name).
		AssertSeeHTML(`href="/etkinlikler/son"`).AssertDontSeeHTML(`href="/etkinlikler/son/basvuru"`)

	c.TravelTo(son.ResultsPublishAt.AddDate(2, 0, 0))
	c.Get("/").AssertOK().AssertSee("Uzak Game Jam").
		AssertSeeHTML(`href="/etkinlikler/uzak/sonuclar"`)
}

func TestAnaSayfaTaslakVeOzelEtkinlikleriGostermez(t *testing.T) {
	// NEDEN: Bir başvuru aralığı açık olsa bile taslak ve özel etkinlikler kamuya açılmamalı.
	c := tests.New(t)
	e := anaSayfaEtkinligi(c, "taslak", "Gizli Taslak", models.EventDraft, models.EventPublic, 0)
	anaSayfaEtkinligi(c, "ozel", "Gizli Özel", models.EventPublished, models.EventPrivate, 0)
	c.TravelTo(e.ApplicationOpensAt.Add(time.Hour))
	c.Get("/").AssertOK().AssertDontSee("Gizli Taslak").AssertDontSee("Gizli Özel").
		AssertDontSeeHTML(`href="mailto:`)
	c.Get("/anasayfa/icerik.json").AssertOK().AssertDontSee("Gizli Taslak").AssertDontSee("Gizli Özel")
}

func TestAnaSayfaEtkinlikYokkenBasvuruEtkinlikListesineGider(t *testing.T) {
	// NEDEN: Boş veritabanında oyun açılmalı ve başvuru bağlantısı geçerli bir sayfaya gitmeli.
	c := tests.New(t)
	c.Get("/").AssertOK().AssertSeeHTML(`id="basvur-btn" class="dugme dugme-birincil basvur-tetik" href="/etkinlikler">Başvur`).
		AssertDontSeeHTML(`id="geri-sayim"`).AssertDontSeeHTML(`href="mailto:`)
	c.Get("/etkinlikler").AssertOK()
}

func TestAnaSayfaIcerigiSozlesmeyiVeEtkinlikKontenjaniniKorur(t *testing.T) {
	// NEDEN: Bölge panelleri, şişeler ve telsiz mevcut JSON biçimiyle çalışırken kotalar ve takvim yönetimden gelmeli.
	c := tests.New(t)
	e := anaSayfaEtkinligi(c, "kota", "Kontenjan Game Jam", models.EventPublished, models.EventPublic, 0)
	c.TravelTo(e.ApplicationOpensAt.Add(time.Hour))
	if _, err := db.Exec(c.Context(), `INSERT INTO event_quotas(event_id, category, capacity)
		VALUES (?, 'programci', 27), (?, 'tasarimci', 13)`, e.ID, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(c.Context(), `INSERT INTO event_settings(event_id, setting_key, value, updated_at)
		VALUES (?, 'saat_dilimi', '"Europe/Istanbul"', ?)`, e.ID, e.ApplicationOpensAt); err != nil {
		t.Fatal(err)
	}
	c.Get("/anasayfa/icerik.json").AssertOK().AssertHeaderContains("Content-Type", "application/json").
		AssertJSONCount("", 3).
		AssertJSONCount("bolgeler", 4).
		AssertJSONCount("siseler", 6).
		AssertJSONCount("telsiz", 3).
		AssertJSONPath("bolgeler.basvuru.panel.bolumler.0.liste.0", "Kontenjanlar: 27 programcı, 13 tasarımcı.").
		AssertJSONPath("bolgeler.basvuru.panel.bolumler.1.liste.0", "Başvuru açılışı: 1 Mart 2027 12:00").
		AssertJSONPath("bolgeler.basvuru.panel.eylem.hedef", "/etkinlikler/kota/basvuru")
	c.Get("/").AssertOK().AssertSee("27 programcı").AssertSee("13 tasarımcı")
}

func TestAnaSayfaEtkinlikAdiniHTMLVeJSONdaKacar(t *testing.T) {
	// NEDEN: Etkinlik adı başlıkta veya JSON veri bloğunda yeni bir script etiketi oluşturamamalı.
	c := tests.New(t)
	e := anaSayfaEtkinligi(c, "kacis", `Sınama </script><script>örnek</script>`, models.EventPublished, models.EventPublic, 0)
	res := c.Get("/").AssertOK().
		AssertSeeHTML(`Sınama &lt;/script&gt;&lt;script&gt;örnek&lt;/script&gt;`).
		AssertDontSeeHTML(`<script>örnek</script>`)
	var data struct {
		Name string `json:"ad"`
	}
	if err := json.Unmarshal(anaSayfaEtkinlikJSON(t, res.Body), &data); err != nil || data.Name != e.Name {
		t.Fatalf("Etkinlik adı JSON veri bloğunda korunmadı: %+v (%v)", data, err)
	}
}

func TestAnaSayfaOturumaGoreBaglantiGosterirVeEPostaSizdirmaz(t *testing.T) {
	// NEDEN: Oturum bilgisi menüyü değiştirebilir, ancak kullanıcı e-postaları HTML veya oyun JSON'unda bulunmamalı.
	c := tests.New(t)
	user := kullanici(t, c, "anasayfa-oturum", true, false)
	other := kullanici(t, c, "anasayfa-diger", true, false)
	c.Get("/").AssertOK().AssertSeeHTML(`href="/giris" class="menu-sade-link">Giriş yap</a>`).
		AssertDontSee("Panelim").AssertDontSee(user.Email).AssertDontSee(other.Email)
	c.Post("/giris", url.Values{"email": {user.Email}, "password": {eskiParola}}).AssertRedirect("/oturumlar")
	c.Get("/").AssertOK().AssertSeeHTML(`href="/oturumlar" class="menu-sade-link">Panelim</a>`).
		AssertDontSee("Giriş yap").AssertDontSee(user.Email).AssertDontSee(other.Email)
	c.Get("/anasayfa/icerik.json").AssertOK().AssertDontSee(user.Email).AssertDontSee(other.Email)
}

func TestAnaSayfaOyunDosyalariniDogruIcerikTuruyleSunar(t *testing.T) {
	// NEDEN: Tarayıcı yanlış MIME türündeki stil ve ES modüllerini yüklemeyebilir.
	c := tests.New(t)
	c.Get("/anasayfa/styles.css").AssertOK().AssertHeaderContains("Content-Type", "text/css")
	js := c.Get("/anasayfa/arayuz.js").AssertOK().Header.Get("Content-Type")
	contentType, _, err := mime.ParseMediaType(js)
	if err != nil || (contentType != "text/javascript" && contentType != "application/javascript") {
		t.Fatalf("JavaScript içerik türü hatalı: %q", js)
	}
}

func anaSayfaEtkinligi(c *laraveltest.Client, slug, name, status, visibility string, yearOffset int) models.Event {
	return c.Create(factories.Event, func(e *models.Event) {
		e.Slug, e.Name, e.Status, e.Visibility = slug, name, status, visibility
		e.ContactDetails = "Sorular için jam@ornek.edu.tr"
		e.EventYear += yearOffset
		e.ApplicationOpensAt = e.ApplicationOpensAt.AddDate(yearOffset, 0, 0)
		e.ApplicationClosesAt = e.ApplicationClosesAt.AddDate(yearOffset, 0, 0)
		e.TrainingStartsAt = e.TrainingStartsAt.AddDate(yearOffset, 0, 0)
		e.TrainingEndsAt = e.TrainingEndsAt.AddDate(yearOffset, 0, 0)
		e.JamStartsAt = e.JamStartsAt.AddDate(yearOffset, 0, 0)
		e.SubmissionClosesAt = e.SubmissionClosesAt.AddDate(yearOffset, 0, 0)
		e.ResultsPublishAt = e.ResultsPublishAt.AddDate(yearOffset, 0, 0)
	})
}

func anaSayfaEtkinlikJSON(t *testing.T, body string) []byte {
	t.Helper()
	_, block, ok := strings.Cut(body, `<script type="application/json" id="etkinlik-verisi">`)
	if !ok {
		t.Fatal("Etkinlik veri bloğu bulunamadı")
	}
	raw, _, ok := strings.Cut(block, "</script>")
	if !ok {
		t.Fatal("Etkinlik veri bloğu kapanmadı")
	}
	return []byte(raw)
}
