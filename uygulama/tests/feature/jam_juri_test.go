package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
)

type jamJuriTestOyunu struct {
	ID    int64
	Slug  string
	Title string
}

func jamJuriTestOyunuOlustur(t *testing.T, env jamTeslimOrtam, teamID int64, slug, title, bundle string, published bool, submitted time.Time) jamJuriTestOyunu {
	t.Helper()
	ctx := env.c.Context()
	if teamID == 0 {
		var err error
		teamID, err = db.SelectOne[int64](ctx, `INSERT INTO teams (event_id, slug, name) VALUES (?, ?, ?) RETURNING id`, env.evID, slug, title)
		if err != nil {
			t.Fatal(err)
		}
	}
	status := "draft"
	var publishedAt *time.Time
	if published {
		status = "published"
		publishedAt = &submitted
	}
	game, err := db.SelectOne[int64](ctx, `INSERT INTO games (event_id, team_id, slug, status, published_at)
		VALUES (?, ?, ?, ?, ?) RETURNING id`, env.evID, teamID, slug, status, publishedAt)
	if err != nil {
		t.Fatal(err)
	}
	version, err := db.SelectOne[int64](ctx, `INSERT INTO game_versions (event_id, game_id, version_no, title, html5_bundle_key)
		VALUES (?, ?, 1, ?, nullif(?, '')) RETURNING id`, env.evID, game, title, bundle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE game_versions SET submitted_at = ?, submitted_by = ?, is_jury_submission = true WHERE id = ?`,
		submitted, env.u1.ID, version); err != nil {
		t.Fatal(err)
	}
	return jamJuriTestOyunu{ID: game, Slug: slug, Title: title}
}

func jamRolTarayicisi(t *testing.T, env jamTeslimOrtam, suffix, role string) (models.User, *laraveltest.Client) {
	t.Helper()
	user := kullanici(t, env.c, env.slug+"-"+suffix, true, false)
	etkinlikRolVer(env.c, env.evID, user.Email, role)
	browser := env.c.NewBrowser()
	girisYap(browser, user.Email, eskiParola)
	return user, browser
}

func jamJuriKriterYayinla(t *testing.T, env jamTeslimOrtam, criteria string) []int64 {
	t.Helper()
	path := etkinlikYolu(env.evID) + "/juri-kriterleri"
	env.orgBrowser.Post(path, url.Values{"criteria_json": {criteria}}).AssertRedirect(path)
	ids, err := db.Select[int64](env.c.Context(), `SELECT c.id FROM judging_criteria c JOIN event_settings s
		ON s.event_id = c.event_id AND s.value::text::integer = c.rubric_version
		WHERE c.event_id = ? AND s.setting_key = 'aktif_juri_kriter_surumu' ORDER BY c.id`, env.evID)
	if err != nil || len(ids) == 0 {
		t.Fatalf("Aktif jüri kriterleri bulunamadı: %v", err)
	}
	return ids
}

const tekJamKriteri = `[{"key":"tasarim","label":"Tasarım","min_score":"2","max_score":"12","weight":"100"}]`
const ikiJamKriteri = `[{"key":"teknik","label":"Teknik","min_score":"2","max_score":"12","weight":"60"},{"key":"tasarim","label":"Tasarım","min_score":"0","max_score":"10","weight":"40"}]`

func jamJuriAtamaYolu(env jamTeslimOrtam) string { return etkinlikYolu(env.evID) + "/juri-atamalari" }

func jamJuriAtama(t *testing.T, env jamTeslimOrtam, judges []int64, games ...int64) {
	t.Helper()
	path := jamJuriAtamaYolu(env)
	env.orgBrowser.PostJSON(path, services.JuryAssignmentInput{JudgeIDs: judges, GameIDs: games, AllGames: len(games) == 0}).AssertRedirect(path)
}

func jamDegerlendirmeYolu(env jamTeslimOrtam, gameID int64) string {
	return fmt.Sprintf("/etkinlikler/%s/juri/oyunlar/%d", env.slug, gameID)
}

func jamPuanGonder(browser *laraveltest.Client, path string, approve bool, scores ...services.JuryScoreInput) *webtest.Response {
	return browser.PostJSON(path, map[string]any{"scores": scores, "approve": approve})
}

func jamAyarKaydet(env jamTeslimOrtam, key, value string) {
	path := etkinlikYolu(env.evID)
	env.orgBrowser.Post(path+"/ayarlar", url.Values{"key": {key}, "value": {value}}).AssertRedirect(path)
}

func TestKabul15JamJuriKriterleriHatalariAtomikReddedilir(t *testing.T) {
	// NEDEN: Hatalı ağırlık ve puan aralığı yeni sürüm veya etkin ayar bırakmamalı, önceki kriterler olduğu gibi kalmalı.
	env := jamTeslimOrtamHazirla(t, "jam-juri-kabul15")
	old := jamJuriKriterYayinla(t, env, tekJamKriteri)[0]
	path := etkinlikYolu(env.evID) + "/juri-kriterleri"
	for _, raw := range []string{
		strings.Replace(ikiJamKriteri, `"40"`, `"30"`, 1),
		strings.Replace(tekJamKriteri, `"12"`, `"2"`, 1),
	} {
		env.orgBrowser.PostJSON(path, map[string]string{"criteria_json": raw}).AssertUnprocessable().AssertInvalid("criteria")
	}
	env.c.AssertDatabaseCount("judging_criteria", 1)
	env.c.AssertDatabaseHas("judging_criteria", db.Values{"id": old, "rubric_version": 1, "weight": "100.00"})
	env.c.AssertDatabaseHas("event_settings", db.Values{"event_id": env.evID, "setting_key": "aktif_juri_kriter_surumu", "value": "1"})
	jamJuriKriterYayinla(t, env, ikiJamKriteri)
	env.c.AssertDatabaseCount("judging_criteria", 3)
	env.c.AssertDatabaseHas("judging_criteria", db.Values{"id": old, "rubric_version": 1, "weight": "100.00"})
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE judging_criteria SET weight = 90 WHERE id = ?`, old)
}

func TestKabul14JamSadeceAtananJuriKendiPuaniniDüzenler(t *testing.T) {
	// NEDEN: IDOR, atamasız puanlama, taslak sızıntısı ve onaylı geçmişin uygulama/SQL üzerinden değiştirilmesi engellenmeli.
	env := jamTeslimOrtamHazirla(t, "jam-juri-kabul14")
	now := date.Now(env.c.Context())
	first := jamJuriTestOyunuOlustur(t, env, env.team1ID, "gizli", "JURI-GIZLI-TESLIM", "", false, now)
	other := jamJuriTestOyunuOlustur(t, env, env.team2ID, "diger", "JURI-ATANMAMIS", "", false, now)
	criterion := jamJuriKriterYayinla(t, env, tekJamKriteri)[0]
	a, browserA := jamRolTarayicisi(t, env, "a", "judge")
	b, browserB := jamRolTarayicisi(t, env, "b", "judge")
	jamJuriAtama(t, env, []int64{a.ID, b.ID}, first.ID)
	path := jamDegerlendirmeYolu(env, first.ID)
	missing := jamDegerlendirmeYolu(env, other.ID)
	input := services.JuryScoreInput{CriterionID: criterion, Score: "7", Feedback: "Sadece B'nin taslağı JAM-911"}
	jamPuanGonder(browserA, missing, false, input).AssertNotFound()
	jamPuanGonder(env.orgBrowser, path, false, input).AssertNotFound()
	browserA.Get(missing).AssertNotFound()
	browserA.Get("/etkinlikler/" + env.slug + "/juri/oyunlar").AssertOK().AssertDontSee(other.Title)
	jamPuanGonder(browserB, path, false, input).AssertRedirect(path)
	bPage := browserB.Get(path).AssertOK().AssertInertia("Juri/Degerlendir")
	bScore := bPage.Prop[[]services.JuryScore]("review.scores")[0]
	jamPuanGonder(browserA, path, false, services.JuryScoreInput{ID: bScore.ID, CriterionID: criterion, Score: "9"}).AssertNotFound()
	browserA.PutJSON(fmt.Sprintf("%s/puanlar/%d", path, bScore.ID), map[string]string{"score": "9"}).AssertNotFound()
	browserA.PostJSON(fmt.Sprintf("%s/puanlar/%d", path, bScore.ID), map[string]string{"score": "9"}).AssertNotFound()
	env.c.AssertDatabaseHas("evaluations", db.Values{"id": bScore.ID, "score": "7.00", "feedback": input.Feedback, "status": "draft"})
	aPage := browserA.Get(path).AssertOK().AssertDontSee(input.Feedback)
	if scores := aPage.Prop[[]services.JuryScore]("review.scores"); len(scores) != 0 {
		t.Fatalf("A başka jürinin puanını gördü: %d satır", len(scores))
	}
	env.orgBrowser.Get(jamJuriAtamaYolu(env)).AssertOK().AssertDontSee(input.Feedback)
	browserB.PutJSON(fmt.Sprintf("%s/puanlar/%d", path, bScore.ID), map[string]string{"score": "13"}).
		AssertUnprocessable().AssertInvalid("scores")
	browserB.PutJSON(fmt.Sprintf("%s/puanlar/%d", path, bScore.ID), map[string]string{"score": "8.25", "feedback": input.Feedback}).
		AssertRedirect(path)
	jamPuanGonder(browserB, path, true).AssertRedirect(path)
	jamPuanGonder(browserB, path, false, input).AssertUnprocessable().AssertInvalid("scores")
	browserA.Get(path).AssertOK().AssertDontSee(input.Feedback)
	env.orgBrowser.Get(jamJuriAtamaYolu(env)).AssertOK().AssertSee("JAM-911")
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE evaluations SET score = 9 WHERE id = ?`, bScore.ID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM evaluations WHERE id = ?`, bScore.ID)
	env.c.AssertDatabaseHas("evaluations", db.Values{"id": bScore.ID, "status": "approved", "score": "8.25"})
	leaks, err := db.SelectOne[int](env.c.Context(), `SELECT count(*) FROM audit_logs
		WHERE event_id = ? AND resource_type = 'evaluation' AND (before_state IS NOT NULL OR after_state IS NOT NULL)`, env.evID)
	if err != nil || leaks != 0 {
		t.Fatalf("Puan işlemi denetim alanlarına yazıldı veya sorgu başarısız: %d, %v", leaks, err)
	}
}

func TestJamJuriAyarDegerleriVeEtkinSurumDogrulanir(t *testing.T) {
	// NEDEN: Hatalı ayarlar sonuç hesabını veya oy penceresini geçersiz kılamamalı, aktif sürüm etkinliğe ait olmalı.
	env := jamTeslimOrtamHazirla(t, "jam-juri-ayar")
	path := etkinlikYolu(env.evID) + "/ayarlar"
	for _, item := range []struct{ key, value, field string }{
		{"aktif_juri_kriter_surumu", "1.5", "value"},
		{"aktif_juri_kriter_surumu", "1", "criteria"},
		{"esitlik_kurallari", `["erken_teslim","erken_teslim"]`, "value"},
		{"esitlik_kurallari", `["yasak"]`, "value"},
		{"odul_kategorileri", `[{"key":"odul","title":"Ödül","kaynak":"kriter:","adet":1}]`, "value"},
		{"odul_kategorileri", `[{"key":"odul","title":"Ödül","kaynak":"genel","adet":11}]`, "value"},
		{"halk_oyu_penceresi", `{"baslangic":"2027-03-16T09:00:00+03:00","bitis":"2027-03-15T11:00:00+03:00"}`, "value"},
	} {
		env.orgBrowser.PostJSON(path, map[string]string{"key": item.key, "value": item.value}).
			AssertUnprocessable().AssertInvalid(item.field)
	}
	jamJuriKriterYayinla(t, env, tekJamKriteri)
	jamJuriKriterYayinla(t, env, ikiJamKriteri)
	jamAyarKaydet(env, "aktif_juri_kriter_surumu", "1")
	jamAyarKaydet(env, "esitlik_kurallari", `["en_cok_onayli_juri","erken_teslim"]`)
	env.c.AssertDatabaseHas("event_settings", db.Values{
		"event_id": env.evID, "setting_key": "aktif_juri_kriter_surumu", "value": "1",
	})
}

func TestJamJuriAtamaCikarCatismasiVeImzaliOynatici(t *testing.T) {
	// NEDEN: Üyelik geçmişi çıkar çatışmasıdır; atanmış jüriye özel oynatma ve geri alma anında kapsam değişmelidir.
	env := jamTeslimOrtamHazirla(t, "jam-juri-atama")
	now := date.Now(env.c.Context())
	bundle := strings.Repeat("a", 48)
	game := jamJuriTestOyunuOlustur(t, env, env.team1ID, "html", "JURI-IMZALI-77", bundle, false, now)
	if err := storage.From(env.c.Context()).Put(env.c.Context(), services.HTML5BundleStorageKey(bundle, "index.html"), []byte("<html>JURI-HTML5-77</html>")); err != nil {
		t.Fatal(err)
	}
	jamJuriKriterYayinla(t, env, tekJamKriteri)
	etkinlikRolVer(env.c, env.evID, env.u1.Email, "judge")
	adminPath := jamJuriAtamaYolu(env)
	env.orgBrowser.PostJSON(adminPath, services.JuryAssignmentInput{JudgeIDs: []int64{env.u1.ID}, AllGames: true}).
		AssertUnprocessable().AssertInvalid("assignment")
	env.u1Browser.Post(fmt.Sprintf("/etkinlikler/%s/ayril", env.slug), url.Values{"reason": {"Test için ayrıldı"}}).AssertRedirect("/panelim")
	env.orgBrowser.PostJSON(adminPath, services.JuryAssignmentInput{JudgeIDs: []int64{env.u1.ID}, AllGames: true}).
		AssertUnprocessable().AssertInvalid("assignment")
	env.orgBrowser.PostJSON(adminPath, services.JuryAssignmentInput{JudgeIDs: []int64{env.org.ID}, AllGames: true}).
		AssertUnprocessable().AssertInvalid("assignment")

	jury, browser := jamRolTarayicisi(t, env, "html-juri", "judge")
	jamJuriAtama(t, env, []int64{jury.ID})
	path := jamDegerlendirmeYolu(env, game.ID)
	page := browser.Get(path).AssertOK().AssertInertia("Juri/Degerlendir")
	link := page.Prop[string]("review.version.html5_play_url")
	playURL, err := url.Parse(link)
	if err != nil || !strings.HasPrefix(playURL.Path, "/oyun-alani-imzali/"+bundle+"/") {
		t.Fatalf("Yol içi imzalı oynatma adresi oluşmadı: %q %v", link, err)
	}
	guest := env.c.NewBrowser()
	guest.Get("/oyun-alani/" + bundle + "/index.html").AssertForbidden()
	guest.Get(link).AssertOK().AssertSee("JURI-HTML5-77")
	guest.Get("/etkinlikler/" + env.slug + "/oyunlar/" + game.Slug).AssertNotFound()
	matrix := env.orgBrowser.Get(adminPath).AssertOK().Prop[services.JuryAssignmentOverview]("page")
	if matrix.Missing != 1 || len(matrix.Cells) != 1 || matrix.Cells[0].Status != "assigned" {
		t.Fatalf("Beklenen atama yok: %#v", matrix.Cells)
	}
	env.orgBrowser.Delete(fmt.Sprintf("%s/%d", adminPath, matrix.Cells[0].ID)).AssertRedirect(adminPath)
	browser.Get(path).AssertNotFound()
}

func TestJamJuriSurumuVeHatirlatmaTekilligi(t *testing.T) {
	// NEDEN: Yeni sürüm önceki onayı saklar, etkin atamaları taşır ve eksik jüriye aynı hatırlatma bir kez gönderilir.
	env := jamTeslimOrtamHazirla(t, "jam-juri-hatirlatma")
	now := date.Now(env.c.Context())
	game := jamJuriTestOyunuOlustur(t, env, env.team1ID, "oyun", "Sürüm Oyunu", "", false, now)
	observer := mailtest.New(env.c)
	etkinlikRolVer(env.c, env.evID, env.org.Email, "judge")
	v1 := jamJuriKriterYayinla(t, env, tekJamKriteri)[0]
	jamJuriAtama(t, env, []int64{env.org.ID}, game.ID)
	path := jamDegerlendirmeYolu(env, game.ID)
	jamPuanGonder(env.orgBrowser, path, true, services.JuryScoreInput{CriterionID: v1, Score: "7", Feedback: "Önceki onay"}).AssertRedirect(path)
	ids := jamJuriKriterYayinla(t, env, ikiJamKriteri)
	env.c.AssertDatabaseHas("evaluations", db.Values{"criterion_id": v1, "status": "approved"})
	env.c.AssertDatabaseHas("judge_assignments", db.Values{"game_id": game.ID, "rubric_version": 2, "revoked_at": nil})
	jamPuanGonder(env.orgBrowser, path, true, services.JuryScoreInput{CriterionID: ids[0], Score: "7", Feedback: "Eksik onay"}).
		AssertUnprocessable().AssertInvalid("scores")
	env.c.AssertDatabaseCount("evaluations", 1)
	jamPuanGonder(env.orgBrowser, path, false, services.JuryScoreInput{CriterionID: ids[0], Score: "7", Feedback: "Taslak"}).AssertRedirect(path)
	adminPath := jamJuriAtamaYolu(env)
	page := env.orgBrowser.Get(adminPath).AssertOK().Prop[services.JuryAssignmentOverview]("page")
	if page.Missing != 1 || len(page.Cells) != 1 || page.Cells[0].Status != "draft" {
		t.Fatalf("Eksik değerlendirme matrisi: %#v", page)
	}
	for range 2 {
		env.orgBrowser.Post(adminPath+"/hatirlatmalar", nil).AssertRedirect(adminPath)
	}
	env.c.AssertDatabaseCount("mail_deliveries", 1)
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"event_id": env.evID, "recipient_user_id": env.org.ID, "kind": "juri_hatirlatma", "status": "sent"})
	observer.AssertSentTimes[services.JuryReminderMail](1)

	// Kuyruktayken tüm değerlendirmelerini onaylayan jüriye hatırlatma gitmez; satır gerekçeyle son duruma geçer.
	tamamlayan, tamamlayanB := jamRolTarayicisi(t, env, "tamamlayan", "judge")
	jamJuriAtama(t, env, []int64{tamamlayan.ID}, game.ID)
	bekleyen, err := db.SelectOne[int64](env.c.Context(), `INSERT INTO mail_deliveries (event_id, kind, recipient_user_id, created_at)
		VALUES (?, 'juri_hatirlatma', ?, now()) RETURNING id`, env.evID, tamamlayan.ID)
	if err != nil {
		t.Fatal(err)
	}
	jamPuanGonder(tamamlayanB, path, true, services.JuryScoreInput{CriterionID: ids[0], Score: "9", Feedback: "Tamam"},
		services.JuryScoreInput{CriterionID: ids[1], Score: "5"}).AssertRedirect(path)
	env.c.Attempt(services.SendJuryReminderMail{DeliveryID: bekleyen}).AssertSucceeded()
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": bekleyen, "status": models.MailStatusSkipped,
		"last_error": "Jüri atandığı tüm değerlendirmeleri onayladı."})
	observer.AssertSentTimes[services.JuryReminderMail](1)
}

func TestJamNihaiPuanEsitlikKategorilerVeSaatliAciklama(t *testing.T) {
	// NEDEN: Ağırlıklı ortalama, medyan ve erken teslim ölçülebilmeli; ödüller ve özel geri bildirim zamanında ve doğru kapsamda görünmeli.
	env := jamTeslimOrtamHazirla(t, "jam-juri-sonuc")
	now := date.Now(env.c.Context())
	a := jamJuriTestOyunuOlustur(t, env, env.team1ID, "a", "JAM-SONUC-GIZLI-A-841", "", true, now.Add(-3*time.Minute))
	b := jamJuriTestOyunuOlustur(t, env, env.team2ID, "b", "JAM-SONUC-GIZLI-B-842", "", true, now.Add(-time.Minute))
	c := jamJuriTestOyunuOlustur(t, env, 0, "c", "JAM-SONUC-GIZLI-C-843", "", true, now.Add(-2*time.Minute))
	d := jamJuriTestOyunuOlustur(t, env, 0, "d", "JAM-IKI-JURI-844", "", true, now)
	e := jamJuriTestOyunuOlustur(t, env, 0, "e", "JAM-EKSIK-YAYINSIZ-845", "", false, now)
	ids := jamJuriKriterYayinla(t, env, ikiJamKriteri)
	var judges []int64
	var browsers []*laraveltest.Client
	logins := map[*laraveltest.Client]string{env.orgBrowser: env.org.Email, env.u1Browser: env.u1.Email, env.u2Browser: env.u2.Email}
	for i := range 3 {
		user, browser := jamRolTarayicisi(t, env, fmt.Sprintf("juri%d", i), "judge")
		judges = append(judges, user.ID)
		browsers = append(browsers, browser)
		logins[browser] = user.Email
	}
	voter, visitor := jamRolTarayicisi(t, env, "ziyaretci", "visitor")
	logins[visitor] = voter.Email
	jamJuriAtama(t, env, judges, a.ID, b.ID, c.ID, e.ID)
	jamJuriAtama(t, env, judges[:2], d.ID)
	const feedback = "JAM-TAKIM-A-OZEL-METIN-564"
	for _, example := range []struct {
		game     jamJuriTestOyunu
		scores   [][2]string
		feedback string
	}{
		{a, [][2]string{{"12", "10"}, {"7", "5"}, {"2", "0"}}, feedback},
		{b, [][2]string{{"12", "0"}, {"12", "0"}, {"7", "0"}}, "Geri bildirim B"},
		{c, [][2]string{{"7", "7.5"}, {"7", "7.5"}, {"7", "0"}}, "Geri bildirim C"},
		{d, [][2]string{{"4", "2"}, {"8", "3"}}, "Geri bildirim D"},
		{e, [][2]string{{"12", "10"}}, "Eksik onaylı oyun"},
	} {
		path := jamDegerlendirmeYolu(env, example.game.ID)
		for i, pair := range example.scores {
			jamPuanGonder(browsers[i], path, true, services.JuryScoreInput{CriterionID: ids[0], Score: pair[0], Feedback: example.feedback},
				services.JuryScoreInput{CriterionID: ids[1], Score: pair[1]}).AssertRedirect(path)
		}
	}
	jamAyarKaydet(env, "odul_kategorileri", `[{"key":"genel","title":"Genel","kaynak":"genel","adet":1},
		{"key":"teknik","title":"Teknik","kaynak":"kriter:teknik","adet":1},{"key":"halk","title":"Halkın Favorisi","kaynak":"halk_oyu","adet":1}]`)
	jamAyarKaydet(env, "halk_oyu_penceresi", `{"baslangic":"2027-03-15T09:00:00+03:00","bitis":"2027-03-15T11:00:00+03:00"}`)
	public := "/etkinlikler/" + env.slug
	visitor.Post(public+"/oyunlar/a/oy", nil).AssertRedirect(public + "/oyunlar/a")
	path := etkinlikYolu(env.evID) + "/sonuclar"
	env.orgBrowser.Post(path, nil).AssertRedirect(path)
	zamanaGitVeGirisYap(t, env.c, "2027-03-15T11:00:00+03:00", logins)
	env.orgBrowser.Post(path, nil).AssertRedirect(path)
	env.orgBrowser.Post(path, nil).AssertRedirect(path)
	preview := env.orgBrowser.Get(path).AssertOK().AssertInertia("Etkinlik/Sonuclar").Prop[services.JamResultOverview]("page")
	if len(preview.Ranking) != 5 || len(preview.Awards) != 3 {
		t.Fatalf("Beklenen sonuçlar üretilmedi: %#v", preview)
	}
	for i, want := range []jamJuriTestOyunu{c, b, a, d, e} {
		if preview.Ranking[i].GameID != want.ID {
			t.Fatalf("%d. satırda beklenen oyun %s, gelen %#v", i, want.Title, preview.Ranking[i])
		}
	}
	if row := preview.Ranking[3]; row.FinalScore == nil || *row.FinalScore != "34.0000" || row.Approved != 2 {
		t.Fatalf("İki jürinin nihai puanı hatalı: %#v", row)
	}
	if row := preview.Ranking[4]; row.Placement != nil || row.FinalScore != nil || row.Approved != 1 {
		t.Fatalf("Eksik oyun sıralandı: %#v", row)
	}
	for _, award := range preview.Awards {
		want := map[string]int64{"genel": c.ID, "teknik": b.ID, "halk": a.ID}[award.AwardKey]
		if award.GameID != want || award.Placement != 1 {
			t.Fatalf("Beklenmeyen kazanan: %#v", award)
		}
	}
	env.c.Get(path).AssertOK().AssertSee(c.Title)
	guest := env.c.NewBrowser()
	for _, browser := range []*laraveltest.Client{guest, env.u1Browser, visitor, browsers[0]} {
		browser.Get(public + "/sonuclar").AssertNotFound().AssertDontSee(a.Title).AssertDontSee(feedback)
		detail := browser.Get(public).AssertOK().AssertDontSee(a.Title).AssertDontSee(feedback)
		detail.AssertProp("jam_links.results", false)
		browser.Get(public + "/oyunlar/a").AssertOK().AssertDontSee(feedback).AssertDontSee("result_score")
	}
	for _, browser := range []*laraveltest.Client{env.u1Browser, visitor, browsers[0]} {
		browser.Get(path).AssertNotFound().AssertDontSee(a.Title)
	}
	env.u1Browser.Get(public + "/oyun").AssertOK().AssertDontSee(feedback)
	zamanaGitVeGirisYap(t, env.c, "2027-03-16T12:00:00+03:00", logins)
	sonuclariKesinlestir(t, env.c)
	for _, browser := range []*laraveltest.Client{guest, env.u1Browser, visitor, browsers[0]} {
		view := browser.Get(public + "/sonuclar").AssertOK().AssertInertia("Sonuclar/Sayfa").AssertSee(a.Title).
			AssertDontSee(e.Title).AssertDontSee(feedback).AssertDontSee("result_score").AssertDontSee("judge_user_id")
		props := view.Prop[map[string]json.RawMessage]("page")
		if _, hasRanking := props["ranking"]; hasRanking {
			t.Fatal("Kamusal yanıtta sıralama sızdı")
		}
	}
	env.u1Browser.Get(public + "/oyun").AssertOK().AssertSee(feedback).AssertDontSee(logins[browsers[0]])
	env.u2Browser.Get(public + "/oyun").AssertOK().AssertDontSee(feedback)
	env.orgBrowser.PostJSON(path, nil).AssertUnprocessable().AssertInvalid("results")
	env.c.AssertDatabaseCount("awards", 3)
}

func TestJamHalkOyuYetkisiTekillikVeGecmisKoruma(t *testing.T) {
	// NEDEN: Yalnız açık pencerede, uygun seçmenin farklı takımın yayınlanmış oyununa verdiği ilk oy kalıcı olmalıdır.
	env := jamTeslimOrtamHazirla(t, "jam-halk-oyu")
	now := date.Now(env.c.Context())
	a := jamJuriTestOyunuOlustur(t, env, env.team1ID, "a", "Yayınlanan oyun", "", true, now)
	jamJuriTestOyunuOlustur(t, env, env.team2ID, "b", "Taslak oyun", "", false, now)
	jamJuriTestOyunuOlustur(t, env, 0, "c", "Başka yayınlanmış oyun", "", true, now)
	voter, visitor := jamRolTarayicisi(t, env, "ziyaretci", "visitor")
	base := "/etkinlikler/" + env.slug + "/oyunlar/"
	env.c.NewBrowser().Post(base+"a/oy", nil).AssertRedirect("/giris")
	visitor.PostJSON(base+"a/oy", nil).AssertUnprocessable().AssertInvalid("vote")
	jamAyarKaydet(env, "halk_oyu_penceresi", `{"baslangic":"2027-03-15T09:00:00+03:00","bitis":"2027-03-15T11:00:00+03:00"}`)
	env.orgBrowser.PostJSON(base+"a/oy", nil).AssertNotFound()
	env.u1Browser.PostJSON(base+"a/oy", nil).AssertUnprocessable().AssertInvalidMessage("vote", "Kendi takımınızın")
	visitor.PostJSON(base+"b/oy", nil).AssertNotFound()
	visitor.Get(base+"a").AssertOK().AssertProp("vote.can_vote", true)
	visitor.Post(base+"a/oy", nil).AssertRedirect(base + "a")
	visitor.PostJSON(base+"c/oy", nil).AssertUnprocessable().AssertInvalidMessage("vote", "zaten oy verdiniz")
	visitor.Get(base+"c").AssertOK().AssertProp("vote.already_voted", true).AssertProp("vote.can_vote", false)
	env.c.AssertDatabaseCount("public_votes", 1)
	env.c.AssertDatabaseHas("public_votes", db.Values{"event_id": env.evID, "game_id": a.ID, "voter_user_id": voter.ID})
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE public_votes SET created_at = created_at WHERE event_id = ?`, env.evID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM public_votes WHERE event_id = ?`, env.evID)
}
