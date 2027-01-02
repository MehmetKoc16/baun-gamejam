package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func sayfaKullanicisi(t *testing.T, c *laraveltest.Client, slug, name string) models.User {
	t.Helper()
	user := kullanici(t, c, slug, true, false)
	if _, err := db.Exec(c.Context(), "UPDATE users SET name = ? WHERE id = ?", name, user.ID); err != nil {
		t.Fatal(err)
	}
	user.Name = name
	return user
}

func TestEtkinlikSSSSiraYetkiVeArsiv(t *testing.T) {
	e := butceOrtamiHazirla(t, "etkinlik-sss")
	path := e.base + "/sss"
	public := "/etkinlikler/" + e.slug
	rows := []services.EventFAQ{{Question: "Nerede?", Answer: "Salonda."}, {Question: "Ne zaman?", Answer: "Mart ayında."}}
	e.org.Get(path).AssertOK().AssertInertia("Etkinlik/Sss")
	e.org.PutJSON(path, map[string]any{"faqs": rows}).AssertRedirect(path)
	slices.Reverse(rows)
	e.org.PutJSON(path, map[string]any{"faqs": rows}).AssertRedirect(path)
	e.org.Get(path).AssertOK().AssertProp("faqs.0.question", "Ne zaman?").AssertProp("faqs.1.question", "Nerede?")
	e.c.NewBrowser().Get(public).AssertOK().AssertProp("event.faqs.0.question", "Ne zaman?")

	tooMany := make([]services.EventFAQ, 31)
	e.org.PutJSON(path, map[string]any{"faqs": tooMany}).AssertUnprocessable().AssertInvalid("faqs")
	e.org.PutJSON(path, map[string]any{"faqs": []services.EventFAQ{rows[0], {Question: " ", Answer: "Yanıt"}}}).
		AssertUnprocessable().AssertInvalid("faqs.1.question")
	e.org.Get(path).AssertOK().AssertProp("faqs.1.question", "Nerede?")
	veritabaniEtkinlikHatasi(t, e.c, "23505", `INSERT INTO event_faqs (event_id, question, answer, position) VALUES (?, 'Soru', 'Yanıt', 1)`, e.evID)
	veritabaniEtkinlikHatasi(t, e.c, "23514", `INSERT INTO event_faqs (event_id, question, answer, position) VALUES (?, 'Soru', 'Yanıt', 31)`, e.evID)

	other := kullanici(t, e.c, "sss-baska-organizator", true, false)
	otherID := etkinlikOlustur(t, e.c, "sss-baska-etkinlik", models.EventPrivate)
	etkinlikRolVer(e.c, otherID, other.Email, models.EventOrganizer)
	otherBrowser := e.c.NewBrowser()
	girisYap(otherBrowser, other.Email, eskiParola)
	otherBrowser.Get(path).AssertNotFound()
	otherBrowser.PutJSON(path, map[string]any{"faqs": rows}).AssertNotFound()

	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, models.EventArchived)
	e.org.Get(path).AssertOK().AssertProp("event.status", models.EventArchived).AssertProp("faqs.1.question", "Nerede?")
	e.org.PutJSON(path, map[string]any{"faqs": []services.EventFAQ{}}).AssertUnprocessable().AssertInvalid("status")
	veritabaniEtkinlikHatasi(t, e.c, "23514", "DELETE FROM event_faqs WHERE event_id = ?", e.evID)
}

func TestEtkinlikKopyasininSSSListesiBagimsiz(t *testing.T) {
	e := butceOrtamiHazirla(t, "sss-kaynak")
	source := e.base + "/sss"
	faqs := []services.EventFAQ{{Question: "İlk soru?", Answer: "İlk yanıt."}, {Question: "İkinci soru?", Answer: "İkinci yanıt."}}
	e.org.PutJSON(source, map[string]any{"faqs": faqs}).AssertRedirect(source)
	copied := e.org.Post(e.base+"/kopyala", etkinlikFormu("sss-kopya", models.EventPublic))
	base := etkinlikYolu(etkinlikID(t, e.c, "sss-kopya"))
	copied.AssertRedirect(base)
	path := base + "/sss"
	e.org.Get(path).AssertOK().AssertProp("faqs.0.question", "İlk soru?").AssertProp("faqs.1.question", "İkinci soru?")
	e.org.PutJSON(path, map[string]any{"faqs": []services.EventFAQ{}}).AssertRedirect(path)
	e.org.Get(path).AssertOK().AssertPropMissing("faqs.0")
	e.org.Get(source).AssertOK().AssertProp("faqs.0.question", "İlk soru?").AssertProp("faqs.1.question", "İkinci soru?")
}

func TestEtkinlikOnIzlemeYetkiGorsellerVeKamusalEkip(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	id := etkinlikOlustur(t, c, "taslak-onizleme", models.EventPublic)
	base := etkinlikYolu(id)
	public := "/etkinlikler/taslak-onizleme"
	orgUser := sayfaKullanicisi(t, c, "onizleme-org", "Organizatör Örnek")
	instructor := sayfaKullanicisi(t, c, "onizleme-egitmen", "Eğitmen Örnek")
	assistant := sayfaKullanicisi(t, c, "onizleme-yardimci", "Yardımcı Eğitmen Örnek")
	other := kullanici(t, c, "onizleme-baska", true, false)
	otherID := etkinlikOlustur(t, c, "onizleme-baska-etkinlik", models.EventPrivate)
	etkinlikRolVer(c, otherID, other.Email, models.EventOrganizer)
	etkinlikRolVer(c, id, orgUser.Email, models.EventOrganizer)
	etkinlikRolVer(c, id, orgUser.Email, models.EventInstructor)
	etkinlikRolVer(c, id, instructor.Email, models.EventInstructor)
	etkinlikRolVer(c, id, assistant.Email, models.EventAssistantInstructor)
	org := c.NewBrowser()
	girisYap(org, orgUser.Email, eskiParola)
	otherBrowser := c.NewBrowser()
	girisYap(otherBrowser, other.Email, eskiParola)
	if _, err := db.Exec(c.Context(), `INSERT INTO jam_themes (event_id, title, description, reveal_at)
		VALUES (?, 'Gizli Jam teması', 'Açıklanmayı bekliyor', '2099-01-01T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	img := webtest.File{Field: "logo", Name: "logo.jpg", Content: medyaJPEG(t, 40, 40, 1, "")}
	org.Upload(base+"/gorunum", temaFormu("#1e3a8a", "#ffffff", "#0f172a"), img).AssertRedirect(base + "/gorunum")
	e := butceOrtam{c: c, org: org, evID: id, base: base, butce: base + "/butce"}
	sponsor := e.sponsorEkle(t, "Taslak sponsoru", true)
	sponsorAsset := fmt.Sprintf("/sponsorlar/%d/logo", sponsor)
	visitor := c.NewBrowser()
	visitor.Get(public).AssertNotFound()
	org.Get(public + "/gorunum/logo").AssertNotFound()
	org.Get(public + sponsorAsset).AssertNotFound()
	otherBrowser.Get(base + "/onizleme").AssertNotFound()
	preview := org.Get(base+"/onizleme").AssertOK().AssertInertia("Etkinlik/Detay").
		AssertProp("preview.published", false).AssertProp("preview.base", base).
		AssertProp("event.visual_theme.has_logo", true).AssertProp("event.sponsors.0.id", sponsor).
		AssertProp("event.theme", nil)
	themeAsset := fmt.Sprintf("%s/gorunum/%d/logo", base, preview.Prop[int64]("event.visual_theme.id"))
	org.Get(themeAsset).AssertOK().AssertHeader("Content-Type", "image/jpeg").AssertHeader("Cache-Control", "private, no-store")
	org.Get(base+"/onizleme"+sponsorAsset).AssertOK().AssertHeader("Content-Type", "image/jpeg").
		AssertHeader("Cache-Control", "private, no-store")
	otherBrowser.Get(themeAsset).AssertNotFound()
	otherBrowser.Get(base + "/onizleme" + sponsorAsset).AssertNotFound()

	etkinlikDurum(c, id, models.EventPublished)
	visitor.Get(public + sponsorAsset).AssertOK()
	page := visitor.Get(public).AssertOK().AssertPropMissing("preview").
		AssertProp("event.contact_details", "iletisim@ornek.edu.tr").
		AssertProp("event.staff.organizers.0", orgUser.Name).
		AssertProp("event.staff.instructors.0", instructor.Name).AssertProp("event.staff.instructors.1", orgUser.Name).
		AssertProp("event.staff.assistant_instructors.0", assistant.Name)
	for _, email := range []string{orgUser.Email, instructor.Email, assistant.Email} {
		page.AssertDontSee(email)
	}
	org.Get(base+"/onizleme").AssertOK().AssertProp("preview.published", true)
}

func TestArsivYalnizIzniOlanAktifKatilimcininAdiniSaklar(t *testing.T) {
	e := butceOrtamiHazirla(t, "arsiv-isim-izni")
	consented := sayfaKullanicisi(t, e.c, "arsiv-ad-izinli", "İzinli Katılımcı")
	unconsented := sayfaKullanicisi(t, e.c, "arsiv-ad-izinsiz", "İzinsiz Katılımcı")
	revoked := sayfaKullanicisi(t, e.c, "arsiv-ad-geri-alindi", "Ayrılan Katılımcı")
	for _, user := range []models.User{consented, unconsented, revoked} {
		etkinlikRolVer(e.c, e.evID, user.Email, models.EventParticipant)
	}
	etkinlikRolVer(e.c, e.evID, unconsented.Email, models.EventInstructor)
	if _, err := db.Exec(e.c.Context(), "UPDATE users SET archive_name_consent = true WHERE id IN (?, ?)", consented.ID, revoked.ID); err != nil {
		t.Fatal(err)
	}
	role := uyelikID(t, e.c, e.evID, revoked.ID, models.EventParticipant)
	e.c.Delete(fmt.Sprintf("%s/uyeler/%d", e.base, role)).AssertRedirect(e.base)
	arsivIcinZamanaGit(t, e.c, nil)
	etkinlikDurum(e.c, e.evID, models.EventArchived)
	archive := e.c.NewBrowser().Get("/arsiv/"+e.slug).AssertOK().AssertInertia("Arsiv/Sayfa").
		AssertProp("archive.snapshot.stats.participants", 2).
		AssertProp("archive.snapshot.participant_names.0", consented.Name).
		AssertPropMissing("archive.snapshot.participant_names.1")
	archive.AssertDontSee(unconsented.Name).AssertDontSee(revoked.Name).AssertDontSee(consented.Email)
}

func TestArsivlenenDuvarIzinsizKatilimciAdiniGizler(t *testing.T) {
	// NEDEN: Arşiv sayfasında gizlenen ad, aynı etkinliğin paylaşım duvarından okunmamalı.
	e := butceOrtamiHazirla(t, "arsiv-duvar-izni")
	consented := sayfaKullanicisi(t, e.c, "duvar-izinli", "İzinli Katılımcı")
	unconsented := sayfaKullanicisi(t, e.c, "duvar-izinsiz", "İzinsiz Katılımcı")
	for _, user := range []models.User{consented, unconsented} {
		etkinlikRolVer(e.c, e.evID, user.Email, models.EventParticipant)
	}
	if _, err := db.Exec(e.c.Context(), "UPDATE users SET archive_name_consent = true WHERE id = ?", consented.ID); err != nil {
		t.Fatal(err)
	}
	duvar := duvarYolu(e.slug)
	etiket := url.Values{"tags[]": {fmt.Sprint(unconsented.ID)}}
	var postID int64
	for _, user := range []models.User{consented, unconsented} {
		browser := e.c.NewBrowser()
		girisYap(browser, user.Email, eskiParola)
		medyaBaglantiPaylas(browser, e.slug, "Kamp günü", "public", etiket).AssertRedirect(duvar)
		postID = sonMedyaID(t, e.c)
		e.org.Post(medyaKararYolu(e.evID, postID), url.Values{"decision": {"onayla"}})
		browser.Post(fmt.Sprintf("%s/%d/yorumlar", duvar, postID), url.Values{"body": {"Güzel gündü"}})
	}
	gonderi := fmt.Sprintf("%s/%d", duvar, postID)
	visitor := e.c.NewBrowser()
	visitor.Get(duvar).AssertOK().AssertProp("posts.0.author_name", unconsented.Name).AssertProp("posts.1.author_name", consented.Name)
	visitor.Get(gonderi).AssertOK().AssertProp("page.comments.0.author_name", unconsented.Name)

	arsivIcinZamanaGit(t, e.c, nil)
	etkinlikDurum(e.c, e.evID, models.EventArchived)
	visitor.Get(duvar).AssertOK().AssertProp("posts.0.author_name", "Etkinlik üyesi").
		AssertProp("posts.1.author_name", consented.Name).AssertDontSee(unconsented.Name)
	visitor.Get(gonderi).AssertOK().AssertProp("page.comments.0.author_name", "Etkinlik üyesi").AssertDontSee(unconsented.Name)
}

func TestEtkinlikSaatiVeUzatilanTeslimTarihi(t *testing.T) {
	e := butceOrtamiHazirla(t, "etkinlik-saat")
	now := time.Date(2027, 3, 16, 10, 0, 0, 0, time.UTC)
	deadline := now.Add(time.Hour)
	if _, err := db.Exec(e.c.Context(), `INSERT INTO jam_extensions (event_id, extended_until, reason, created_by, created_at)
		VALUES (?, ?, 'Teslim süresi uzatıldı', ?, ?)`, e.evID, deadline, e.orgUser.ID, now); err != nil {
		t.Fatal(err)
	}
	e.c.TravelTo(now)
	page := e.c.NewBrowser().Get("/etkinlikler/" + e.slug).AssertOK()
	if got := page.Prop[time.Time]("event.server_now"); !got.Equal(now) {
		t.Errorf("Sunucu saati = %v, beklenen %v", got, now)
	}
	if got := page.Prop[time.Time]("event.effective_submission_deadline"); !got.Equal(deadline) {
		t.Errorf("Güncel teslim tarihi = %v, beklenen %v", got, deadline)
	}
}
