package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func ornekPNG() []byte {
	return []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, 0x0D}
}

func jamKotaEkle(t *testing.T, c *laraveltest.Client, eventID int64, category string, capacity int) {
	t.Helper()
	path := etkinlikYolu(eventID)
	c.Post(path+"/kontenjanlar", url.Values{
		"category": {category},
		"capacity": {strconv.Itoa(capacity)},
	}).AssertRedirect(path)
}

func jamKatilimciHazirla(t *testing.T, c *laraveltest.Client, eventID int64, prefix, category string) models.User {
	t.Helper()
	u := kullanici(t, c, prefix, true, false)
	etkinlikRolVer(c, eventID, u.Email, models.EventParticipant)

	ctx := c.Context()
	formVerID, err := db.SelectOne[int64](ctx, `SELECT id FROM application_form_versions WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, eventID)
	if err != nil {
		t.Fatal(err)
	}
	studentID, err := db.SelectOne[int64](ctx, `INSERT INTO students (user_id, student_number, university_email, email_verified_at)
		VALUES (?, ?, ?, now()) RETURNING id`, u.ID, "2027"+strconv.FormatInt(u.ID, 10), u.Email)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO applications (event_id, student_id, form_version_id, category, status, submitted_at)
		VALUES (?, ?, ?, ?, 'submitted', now())`, eventID, studentID, formVerID, category); err != nil {
		t.Fatal(err)
	}
	return u
}

func jamOnizlemeOlustur(t *testing.T, orgBrowser *laraveltest.Client, eventID int64, seed, rulesJSON string) int64 {
	t.Helper()
	base := etkinlikYolu(eventID) + "/takimlar"
	vals := url.Values{}
	if seed != "" {
		vals.Set("seed", seed)
	}
	if rulesJSON != "" {
		vals.Set("rules_json", rulesJSON)
	}
	orgBrowser.Post(base+"/onizleme", vals).AssertRedirect(base)
	runID, err := db.SelectOne[int64](orgBrowser.Context(), `SELECT id FROM team_generation_runs WHERE event_id = ? ORDER BY id DESC LIMIT 1`, eventID)
	if err != nil {
		t.Fatal(err)
	}
	return runID
}

func TestKabul10YetersizTasarimcidaTutarsizTakimUretilmez(t *testing.T) {
	// NEDEN: Kabul 10 — 8 takım × (2 programcı + 1 tasarımcı) kuralında 16 programcı + 5 tasarımcı varken ön izleme bile üretilmez, hata mesajı eksik sayıyı söyler, teams/team_members boş kalır ve run failed kaydedilir; 16+8 olunca her takım tam 2+1 olur.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-kabul10")
	jamKotaEkle(t, c, evID, "programci", 30)
	jamKotaEkle(t, c, evID, "tasarimci", 30)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":8,"kategori_dagilimi":{"programci":2,"tasarimci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "k10-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)

	for i := range 16 {
		jamKatilimciHazirla(t, c, evID, fmt.Sprintf("k10-prog-%d", i), "programci")
	}
	for i := range 5 {
		jamKatilimciHazirla(t, c, evID, fmt.Sprintf("k10-tas-%d", i), "tasarimci")
	}

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	takimURL := etkinlikYolu(evID) + "/takimlar"
	orgBrowser.From(takimURL).Post(takimURL+"/onizleme", url.Values{"seed": {"k10-yetersiz"}}).
		AssertRedirectBackWithErrors("rules").
		AssertInvalidMessage("rules", "8 takım için 8 tasarımcı gerekiyor, 5 var.")

	c.AssertDatabaseCount("teams", 0)
	c.AssertDatabaseCount("team_members", 0)
	c.AssertDatabaseHas("team_generation_runs", db.Values{
		"event_id": evID,
		"status":   models.TeamRunFailed,
		"seed":     "k10-yetersiz",
	})

	// 3 tasarımcı daha eklenince (16 programcı + 8 tasarımcı) ön izleme ve uygulama başarılı olur.
	for i := 5; i < 8; i++ {
		jamKatilimciHazirla(t, c, evID, fmt.Sprintf("k10-tas-%d", i), "tasarimci")
	}
	runID := jamOnizlemeOlustur(t, orgBrowser, evID, "k10-tam", "")
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).AssertRedirect(takimURL)

	c.AssertDatabaseCount("teams", 8)
	c.AssertDatabaseCount("team_members", 24)

	counts, err := db.Select[struct {
		TeamID    int64
		Programci int
		Tasarimci int
	}](c.Context(), `SELECT team_id,
		COUNT(*) FILTER (WHERE category = 'programci')::int AS programci,
		COUNT(*) FILTER (WHERE category = 'tasarimci')::int AS tasarimci
		FROM team_members WHERE event_id = ? AND left_at IS NULL
		GROUP BY team_id`, evID)
	if err != nil || len(counts) != 8 {
		t.Fatalf("8 aktif takım bekleniyordu, gelen: %d (%v)", len(counts), err)
	}
	for _, row := range counts {
		if row.Programci != 2 || row.Tasarimci != 1 {
			t.Fatalf("takım %d dağılımı 2+1 değil: programci=%d tasarimci=%d", row.TeamID, row.Programci, row.Tasarimci)
		}
	}

	// Fazla kişi varken (17 programcı + 9 tasarımcı -> 26 kişi / 8 takım) takımlar arası boyut farkı <= 1 olur.
	jamKatilimciHazirla(t, c, evID, "k10-prog-extra", "programci")
	jamKatilimciHazirla(t, c, evID, "k10-tas-extra", "tasarimci")
	runExtra := jamOnizlemeOlustur(t, orgBrowser, evID, "k10-fazla", "")
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runExtra), url.Values{}).AssertRedirect(takimURL)

	sizes, err := db.Select[int](c.Context(), `SELECT COUNT(*)::int FROM team_members
		WHERE event_id = ? AND left_at IS NULL GROUP BY team_id`, evID)
	if err != nil || len(sizes) != 8 {
		t.Fatalf("8 takım bekleniyordu: %v", err)
	}
	minS, maxS := sizes[0], sizes[0]
	for _, s := range sizes {
		if s < minS {
			minS = s
		}
		if s > maxS {
			maxS = s
		}
	}
	if maxS-minS > 1 {
		t.Fatalf("fazla kişi dağıtımı dengesiz: min=%d max=%d", minS, maxS)
	}
}

func TestTakimOnizlemeTohumTekrarlanabilirligiVeUygulama(t *testing.T) {
	// NEDEN: Aynı tohum birebir aynı dağılımı üretmeli, uygulanmayan ön izleme teams/team_members tablosuna yazmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-tohum")
	jamKotaEkle(t, c, evID, "programci", 20)
	jamKotaEkle(t, c, evID, "tasarimci", 20)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":4,"kategori_dagilimi":{"programci":2,"tasarimci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "tohum-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	for i := range 8 {
		jamKatilimciHazirla(t, c, evID, fmt.Sprintf("tohum-p-%d", i), "programci")
	}
	for i := range 4 {
		jamKatilimciHazirla(t, c, evID, fmt.Sprintf("tohum-t-%d", i), "tasarimci")
	}

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	run1 := jamOnizlemeOlustur(t, orgBrowser, evID, "sabit-tohum-42", "")
	run2 := jamOnizlemeOlustur(t, orgBrowser, evID, "sabit-tohum-42", "")
	run3 := jamOnizlemeOlustur(t, orgBrowser, evID, "farkli-tohum-99", "")

	// Uygulanmadığı için teams ve team_members boş kalmalıdır.
	c.AssertDatabaseCount("teams", 0)
	c.AssertDatabaseCount("team_members", 0)

	snap := func(id int64) string {
		s, err := db.SelectOne[string](c.Context(), `SELECT result_snapshot::text FROM team_generation_runs WHERE id = ?`, id)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if snap(run1) != snap(run2) {
		t.Fatalf("aynı tohum farklı dağılım üretti:\n%s\nvs\n%s", snap(run1), snap(run2))
	}
	if snap(run1) == snap(run3) {
		t.Fatal("farklı tohum aynı dağılımı üretti")
	}
}

func TestKabul11TemaErkenOkunamazVeSaatGelinceAcilir(t *testing.T) {
	// NEDEN: Kabul 11 — reveal_at gelmeden katılımcı, jüri, ziyaretçi ve organizatör olmayan sistem yöneticisi temayı hiçbir sayfada/props'ta göremez; organizatör önceden görür; reveal_at gelince otomatik görünür ve artık düzenlenemez.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-kabul11")
	jamKotaEkle(t, c, evID, "programci", 5)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":1,"kategori_dagilimi":{"programci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "k11-org", true, false)
	juri := kullanici(t, c, "k11-juri", true, false)
	kat := jamKatilimciHazirla(t, c, evID, "k11-kat", "programci")
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, juri.Email, "judge")

	orgBrowser := c.NewBrowser()
	katBrowser := c.NewBrowser()
	juriBrowser := c.NewBrowser()
	ziyaretciBrowser := c.NewBrowser()

	// Açıklama saatinden 1 dakika önceye git.
	zamanaGitVeGirisYap(t, c, "2027-03-14T17:59:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		katBrowser:  kat.Email,
		juriBrowser: juri.Email,
	})
	// Admin oturumunu da yenile (organizatör değil!).
	c.Post("/cikis", url.Values{})
	girisYap(c, "etkinlik-yoneticisi@ornek.edu.tr", eskiParola)

	// Takım kur ki katılımcının takım çalışma alanı olsun.
	runID := jamOnizlemeOlustur(t, orgBrowser, evID, "k11-seed", "")
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).AssertRedirect(etkinlikYolu(evID) + "/takimlar")

	const gizliTema = "GIZLI-TEMA-BASLIGI-XQ9182"
	const gizliAciklama = "Bu tema reveal_at oncesi kesinlikle sizmamali."
	temaURL := etkinlikYolu(evID) + "/tema"
	orgBrowser.Post(temaURL, url.Values{
		"title":       {gizliTema},
		"description": {gizliAciklama},
		"reveal_at":   {"2027-03-14T18:00:00+03:00"},
	}).AssertRedirect(temaURL)

	// Organizatör tema sayfasında temayı önceden görür.
	orgBrowser.Get(temaURL).AssertOK().AssertInertia("Etkinlik/Tema").
		AssertProp("page.theme.title", gizliTema).
		AssertProp("page.can_edit_theme", true)

	// Sistem yöneticisi (organizatör değil) tema yönetim sayfasında 404 alır ve kamusal sayfada temayı göremez.
	c.Get(temaURL).AssertNotFound()
	adminPublic := c.Get("/etkinlikler/jam-kabul11").AssertOK().AssertInertia("Etkinlik/Detay")
	if got := adminPublic.Prop[*services.RevealedThemeView]("event.theme"); got != nil {
		t.Fatalf("sistem yöneticisi temayı erken gördü: %+v", got)
	}
	if strings.Contains(adminPublic.Body, gizliTema) {
		t.Fatal("sistem yöneticisi yanıt gövdesinde gizli tema geçti")
	}

	// Ziyaretçi, jüri ve katılımcı hiçbir uçtan temayı göremez.
	for name, br := range map[string]*laraveltest.Client{
		"ziyaretci": ziyaretciBrowser,
		"juri":      juriBrowser,
		"katilimci": katBrowser,
	} {
		pub := br.Get("/etkinlikler/jam-kabul11").AssertOK().AssertInertia("Etkinlik/Detay")
		if got := pub.Prop[*services.RevealedThemeView]("event.theme"); got != nil {
			t.Fatalf("%s kamusal sayfada temayı erken gördü: %+v", name, got)
		}
		if strings.Contains(pub.Body, gizliTema) {
			t.Fatalf("%s kamusal yanıt gövdesinde gizli tema geçti", name)
		}
	}
	juriBrowser.Get(temaURL).AssertNotFound()
	katBrowser.Get(temaURL).AssertNotFound()

	katTeam := katBrowser.Get("/etkinlikler/jam-kabul11/takim").AssertOK().AssertInertia("Jam/Takim")
	if got := katTeam.Prop[*services.RevealedThemeView]("workspace.theme"); got != nil {
		t.Fatalf("katılımcı takım çalışma alanında temayı erken gördü: %+v", got)
	}
	if strings.Contains(katTeam.Body, gizliTema) {
		t.Fatal("katılımcı takım çalışma alanı gövdesinde gizli tema geçti")
	}

	// Güvenlik kuralı: denetim kaydında tema başlığı veya açıklaması yer almaz.
	auditText, err := db.SelectOne[string](c.Context(), `SELECT coalesce(string_agg(coalesce(before_state::text, '') || ' ' || coalesce(after_state::text, ''), ' '), '')
		FROM audit_logs WHERE event_id = ?`, evID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditText, gizliTema) || strings.Contains(auditText, gizliAciklama) {
		t.Fatal("tema metni denetim kaydına sızdı")
	}

	// Sahte saat reveal_at anına sarılır -> tema otomatik görünür, organizatör artık düzenleyemez.
	zamanaGitVeGirisYap(t, c, "2027-03-14T18:00:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
		katBrowser: kat.Email,
	})

	ziyaretciBrowser.Get("/etkinlikler/jam-kabul11").AssertOK().AssertInertia("Etkinlik/Detay").
		AssertProp("event.theme.title", gizliTema)
	katBrowser.Get("/etkinlikler/jam-kabul11/takim").AssertOK().AssertInertia("Jam/Takim").
		AssertProp("workspace.theme.title", gizliTema)

	orgBrowser.From(temaURL).Post(temaURL, url.Values{
		"title":       {"Degistirilmis Tema"},
		"description": {"Yeni aciklama"},
		"reveal_at":   {"2027-03-14T19:00:00+03:00"},
	}).AssertRedirectBackWithErrors("reveal_at")
}

func TestKabul12AyrilanUyeninYetkileriAnindaKapanirVeGecmisKorunur(t *testing.T) {
	// NEDEN: Kabul 12 — ayrılan üyenin takım alanı, girdileri, takım profili düzenleme ve logo erişimi ANINDA 404 olmalı; eski üyelik left_at+gerekçeyle durmalı; team_members geçmişi UPDATE/DELETE ile değiştirilememeli (trigger); organizatör eksik takımı görüp yeniden düzenleyebilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-kabul12")
	jamKotaEkle(t, c, evID, "programci", 10)
	jamKotaEkle(t, c, evID, "tasarimci", 10)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":2,"kategori_dagilimi":{"programci":1,"tasarimci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "k12-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)

	p1 := jamKatilimciHazirla(t, c, evID, "k12-p1", "programci")
	p2 := jamKatilimciHazirla(t, c, evID, "k12-p2", "programci")
	d1 := jamKatilimciHazirla(t, c, evID, "k12-d1", "tasarimci")
	d2 := jamKatilimciHazirla(t, c, evID, "k12-d2", "tasarimci")

	orgBrowser := c.NewBrowser()
	p1Browser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)
	girisYap(p1Browser, p1.Email, eskiParola)

	runID := jamOnizlemeOlustur(t, orgBrowser, evID, "k12-seed", "")
	takimURL := etkinlikYolu(evID) + "/takimlar"
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).AssertRedirect(takimURL)

	p1TeamID, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, p1.ID)
	if err != nil {
		t.Fatal(err)
	}
	teamPath := fmt.Sprintf("/etkinlikler/jam-kabul12/takim/%d", p1TeamID)

	// Ayrılmadan önce erişebilir, adını düzenleyebilir ve PNG logo yükleyip indirebilir.
	p1Browser.Get("/etkinlikler/jam-kabul12/takim").AssertOK().AssertInertia("Jam/Takim")
	// Menüdeki "Takımım" bağlantısı yalnız çalıştığı sürece görünür: üye varken sayfaya, ayrılınca hiçbir yere.
	if got := p1Browser.Get("/bildirimler").AssertOK().Prop[string]("user.team_url"); got != "/etkinlikler/jam-kabul12/takim" {
		t.Fatalf("takım bağlantısı: %q", got)
	}
	if got := orgBrowser.Get("/bildirimler").AssertOK().Prop[string]("user.team_url"); got != "" {
		t.Fatalf("takımı olmayan organizatöre bağlantı verildi: %q", got)
	}
	p1Browser.Upload(teamPath, url.Values{
		"name":    {"Piksel Ekibi"},
		"profile": {"2D aksiyon"},
	}, webtest.File{Field: "logo", Name: "logo.png", Content: ornekPNG()}).AssertRedirect(teamPath)
	p1Browser.Get(teamPath+"/logo").AssertOK().AssertHeaderContains("Content-Type", "image/png")

	// Katılımcı etkinlikten ayrılır.
	p1Browser.Post("/etkinlikler/jam-kabul12/ayril", url.Values{
		"reason": {"Sağlık sorunu nedeniyle ayrıldım"},
	}).AssertRedirect("/oturumlar")

	if got := p1Browser.Get("/bildirimler").AssertOK().Prop[string]("user.team_url"); got != "" {
		t.Fatalf("ayrılan üyenin menüsünde takım bağlantısı kaldı: %q", got)
	}

	// ANINDA 404: takım alanı, takım ID yolu, profil düzenleme, logo ve girdilerim.
	p1Browser.Get("/etkinlikler/jam-kabul12/takim").AssertNotFound()
	p1Browser.Get(teamPath).AssertNotFound()
	p1Browser.Post(teamPath, url.Values{"name": {"Yetkisiz Ad"}}).AssertNotFound()
	p1Browser.Get(teamPath + "/logo").AssertNotFound()
	p1Browser.Get("/etkinlikler/jam-kabul12/girdilerim").AssertNotFound()

	// Eski üyelik silinmeden left_at + departure_reason ile durur.
	oldMemberID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM team_members
		WHERE event_id = ? AND user_id = ? AND left_at IS NOT NULL AND departure_reason = ?`,
		evID, p1.ID, "Sağlık sorunu nedeniyle ayrıldım")
	if err != nil {
		t.Fatalf("kapatılmış üyelik kaydı bulunamadı: %v", err)
	}

	// Trigger: kapatılmış team_members geçmişi UPDATE veya DELETE ile değiştirilemez (23514).
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE team_members SET departure_reason = 'Degistirildi' WHERE id = ?`, oldMemberID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `DELETE FROM team_members WHERE id = ?`, oldMemberID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// Organizatör eksik takım uyarısını görür ve boşta katılımcı ekleyerek yeniden düzenler.
	orgPage := orgBrowser.Get(takimURL).AssertOK().AssertInertia("Etkinlik/Takimlar")
	under := orgPage.Prop[[]services.ActiveTeamView]("overview.understaffed_teams")
	if len(under) != 1 || under[0].ID != p1TeamID {
		t.Fatalf("eksik takım uyarısı bekleniyordu, gelen: %+v", under)
	}

	// Yeni bir programcı boşta olarak etkinliğe dahil edilir ve eksik takıma atanır.
	_ = p2
	_ = d1
	_ = d2
	pYedek := jamKatilimciHazirla(t, c, evID, "k12-yedek-p", "programci")
	orgBrowser.Post(fmt.Sprintf("%s/%d/uye-ekle", takimURL, p1TeamID), url.Values{
		"user_id": {strconv.FormatInt(pYedek.ID, 10)},
		"reason":  {"Ayrılan programcının yerine yedekten atama"},
	}).AssertRedirect(takimURL)

	orgAfter := orgBrowser.Get(takimURL).AssertOK().AssertInertia("Etkinlik/Takimlar")
	if len(orgAfter.Prop[[]services.ActiveTeamView]("overview.understaffed_teams")) != 0 {
		t.Fatal("eksik takım tamamlandıktan sonra uyarı kalmamalıydı")
	}
}

func TestYaraticiGirdiSonTarihRenkVeGorunurlukKurallari(t *testing.T) {
	// NEDEN: Geçersiz renk reddedilir; girdi son tarihten sonra düzenlenemez; takım kurulmadan başka katılımcı göremez, kurulunca yalnız takım arkadaşı görür; organizatör eksik sayısını görür ama içerik sızmaz.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-girdiler")
	jamKotaEkle(t, c, evID, "programci", 10)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"yaratici_girdi_turleri"},
		"value": {`{"kavram":2,"renk":2,"cumle":1}`},
	}).AssertRedirect(etkinlikYolu(evID))
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"yaratici_girdi_son_tarihi"},
		"value": {`"2027-03-14T17:00:00+03:00"`},
	}).AssertRedirect(etkinlikYolu(evID))
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":2,"kategori_dagilimi":{"programci":2}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "girdi-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)

	u1 := jamKatilimciHazirla(t, c, evID, "girdi-u1", "programci")
	u2 := jamKatilimciHazirla(t, c, evID, "girdi-u2", "programci")
	u3 := jamKatilimciHazirla(t, c, evID, "girdi-u3", "programci")
	u4 := jamKatilimciHazirla(t, c, evID, "girdi-u4", "programci")

	orgBrowser := c.NewBrowser()
	u1Browser := c.NewBrowser()
	u2Browser := c.NewBrowser()
	u3Browser := c.NewBrowser()
	u4Browser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-14T16:00:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
		u1Browser:  u1.Email,
		u2Browser:  u2.Email,
		u3Browser:  u3.Email,
		u4Browser:  u4.Email,
	})

	girdiURL := "/etkinlikler/jam-girdiler/girdilerim"

	// Geçersiz renk reddedilir.
	badJSON, _ := json.Marshal([]services.CreativeInputItem{
		{InputType: "renk", Position: 1, InputValue: "kirmizi"},
	})
	u1Browser.From(girdiURL).Post(girdiURL, url.Values{"inputs_json": {string(badJSON)}}).
		AssertRedirectBackWithErrors("inputs")

	// Geçerli girdiler kaydedilir.
	const gizliKavram = "OZEL-KAVRAM-KODU-7711"
	goodJSON, _ := json.Marshal([]services.CreativeInputItem{
		{InputType: "kavram", Position: 1, InputValue: gizliKavram},
		{InputType: "kavram", Position: 2, InputValue: "Yankı"},
		{InputType: "renk", Position: 1, InputValue: "#1a2b3c"},
		{InputType: "renk", Position: 2, InputValue: "#FFAA00"},
		{InputType: "cumle", Position: 1, InputValue: "Gölgeler konuşmaya başladı."},
	})
	u1Browser.Post(girdiURL, url.Values{"inputs_json": {string(goodJSON)}}).AssertRedirect(girdiURL)

	// Takım kurulmadan başka katılımcı takım alanına giremez ve organizatör eksik listesinde içerik görünmez.
	u2Browser.Get("/etkinlikler/jam-girdiler/takim").AssertNotFound()
	orgTakimPage := orgBrowser.Get(etkinlikYolu(evID) + "/takimlar").AssertOK().AssertInertia("Etkinlik/Takimlar")
	if strings.Contains(orgTakimPage.Body, gizliKavram) {
		t.Fatal("organizatör eksik girdi listesinde girdi içeriği sızdı")
	}

	// Denetim kaydında girdi metni yok.
	auditText, err := db.SelectOne[string](c.Context(), `SELECT coalesce(string_agg(coalesce(before_state::text, '') || ' ' || coalesce(after_state::text, ''), ' '), '')
		FROM audit_logs WHERE event_id = ?`, evID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditText, gizliKavram) {
		t.Fatal("yaratıcı girdi metni denetim kaydına sızdı")
	}

	// Takım kurulduktan sonra u1'in takım arkadaşı girdiyi görür, diğer takımdakiler göremez.
	runID := jamOnizlemeOlustur(t, orgBrowser, evID, "girdi-seed", "")
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).AssertRedirect(etkinlikYolu(evID) + "/takimlar")

	u1TeamID, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}

	browsers := map[int64]*laraveltest.Client{u2.ID: u2Browser, u3.ID: u3Browser, u4.ID: u4Browser}
	for uid, br := range browsers {
		tid, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, uid)
		if err != nil {
			t.Fatal(err)
		}
		res := br.Get("/etkinlikler/jam-girdiler/takim").AssertOK().AssertInertia("Jam/Takim")
		if tid == u1TeamID {
			if !strings.Contains(res.Body, gizliKavram) {
				t.Fatal("aynı takım arkadaşı yaratıcı girdiyi göremedi")
			}
		} else {
			if strings.Contains(res.Body, gizliKavram) {
				t.Fatal("başka takımdaki katılımcı yaratıcı girdiyi gördü")
			}
			// Başka takımın URL'si 404 döner.
			br.Get(fmt.Sprintf("/etkinlikler/jam-girdiler/takim/%d", u1TeamID)).AssertNotFound()
		}
	}

	// Son tarih geçtikten sonra düzenleme 403 ile reddedilir.
	zamanaGitVeGirisYap(t, c, "2027-03-14T17:01:00+03:00", map[*laraveltest.Client]string{
		u1Browser: u1.Email,
	})
	u1Browser.Post(girdiURL, url.Values{"inputs_json": {string(goodJSON)}}).AssertForbidden()
}

func TestManuelTasimaVeSureUzatmaGerekceKurallari(t *testing.T) {
	// NEDEN: Manuel taşıma ve süre uzatma gerekçesiz reddedilmeli; gerekçeli taşıma geçmişte görünmeli; EffectiveSubmissionDeadline uzatmayı yansıtmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "jam-manuel-sure")
	jamKotaEkle(t, c, evID, "programci", 10)
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{
		"key":   {"takim_kurallari"},
		"value": {`{"takim_sayisi":2,"kategori_dagilimi":{"programci":1}}`},
	}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "ms-org", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	u1 := jamKatilimciHazirla(t, c, evID, "ms-u1", "programci")
	u2 := jamKatilimciHazirla(t, c, evID, "ms-u2", "programci")
	_ = u2

	orgBrowser := c.NewBrowser()
	girisYap(orgBrowser, org.Email, eskiParola)

	runID := jamOnizlemeOlustur(t, orgBrowser, evID, "ms-seed", "")
	takimURL := etkinlikYolu(evID) + "/takimlar"
	orgBrowser.Post(fmt.Sprintf("%s/takim-uretimleri/%d/uygula", etkinlikYolu(evID), runID), url.Values{}).AssertRedirect(takimURL)

	u1Team, err := db.SelectOne[int64](c.Context(), `SELECT team_id FROM team_members WHERE event_id = ? AND user_id = ? AND left_at IS NULL`, evID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	otherTeam, err := db.SelectOne[int64](c.Context(), `SELECT id FROM teams WHERE event_id = ? AND id <> ? AND archived_at IS NULL LIMIT 1`, evID, u1Team)
	if err != nil {
		t.Fatal(err)
	}

	// Gerekçesiz taşıma reddedilir.
	orgBrowser.From(takimURL).Post(takimURL+"/tasi", url.Values{
		"user_id":        {strconv.FormatInt(u1.ID, 10)},
		"target_team_id": {strconv.FormatInt(otherTeam, 10)},
		"reason":         {"   "},
	}).AssertRedirectBackWithErrors("reason")

	// Gerekçeli taşıma eski üyeliği kapatır, yeni üyelik açar ve geçmişte görünür.
	orgBrowser.Post(takimURL+"/tasi", url.Values{
		"user_id":        {strconv.FormatInt(u1.ID, 10)},
		"target_team_id": {strconv.FormatInt(otherTeam, 10)},
		"reason":         {"Dengeleme nedeniyle manuel aktarım"},
	}).AssertRedirect(takimURL)

	c.AssertDatabaseHas("team_members", db.Values{
		"event_id":         evID,
		"team_id":          u1Team,
		"user_id":          u1.ID,
		"departure_reason": "Dengeleme nedeniyle manuel aktarım",
	})
	c.AssertDatabaseHas("team_members", db.Values{
		"event_id": evID,
		"team_id":  otherTeam,
		"user_id":  u1.ID,
		"left_at":  nil,
	})

	// Süre uzatma gerekçesiz reddedilir.
	temaURL := etkinlikYolu(evID) + "/tema"
	orgBrowser.From(temaURL).Post(temaURL+"/sure-uzat", url.Values{
		"extended_until": {"2027-03-16T15:00:00+03:00"},
		"reason":         {""},
	}).AssertRedirectBackWithErrors("reason")

	// Gerekçeli süre uzatma EffectiveSubmissionDeadline değerini günceller.
	orgBrowser.Post(temaURL+"/sure-uzat", url.Values{
		"extended_until": {"2027-03-16T15:00:00+03:00"},
		"reason":         {"Elektrik kesintisi telafisi"},
	}).AssertRedirect(temaURL)

	gotDeadline, err := (services.Jam{}).EffectiveSubmissionDeadline(c.Context(), evID)
	if err != nil {
		t.Fatal(err)
	}
	wantDeadline, _ := time.Parse(time.RFC3339, "2027-03-16T15:00:00+03:00")
	if !gotDeadline.Equal(wantDeadline) {
		t.Fatalf("EffectiveSubmissionDeadline = %v, beklenen %v", gotDeadline, wantDeadline)
	}
}

func TestJamYetkiMatrisiVeEtkinlikIzolasyonu(t *testing.T) {
	// NEDEN: Başka etkinliğin organizatörü ve etkinliğe organizatör atanmamış sistem yöneticisi takım/tema uçlarında 404 almalıdır.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evA := kampEtkinligiHazirla(t, c, "jam-yetki-a")
	evB := kampEtkinligiHazirla(t, c, "jam-yetki-b")

	orgA := kullanici(t, c, "jyt-org-a", true, false)
	etkinlikRolVer(c, evA, orgA.Email, models.EventOrganizer)

	orgABrowser := c.NewBrowser()
	girisYap(orgABrowser, orgA.Email, eskiParola)

	// Başka etkinliğin organizatörü evB'nin takım ve tema uçlarında 404 alır.
	orgABrowser.Get(etkinlikYolu(evB) + "/takimlar").AssertNotFound()
	orgABrowser.Get(etkinlikYolu(evB) + "/tema").AssertNotFound()
	orgABrowser.Post(etkinlikYolu(evB)+"/tema", url.Values{
		"title": {"Yetkisiz"}, "description": {"Yetkisiz"}, "reveal_at": {"2027-03-14T18:00:00+03:00"},
	}).AssertNotFound()

	// Sistem yöneticisi organizatör olarak atanmadığı sürece takım ve tema uçlarında 404 alır.
	c.Get(etkinlikYolu(evA) + "/takimlar").AssertNotFound()
	c.Get(etkinlikYolu(evA) + "/tema").AssertNotFound()
}
