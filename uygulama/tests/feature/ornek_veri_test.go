package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func TestOrnekVeriTohumlayiciAkisVeIdempotency(t *testing.T) {
	const testParola = "OrnekDemo-2026!#"
	t.Setenv("DEMO_PAROLA", testParola)

	client := tests.New(t, laraveltest.FakeDisk())
	client.Seed("ornek_veri")

	ctx := client.Context()
	now := date.Now(ctx)

	// 1. 3 etkinliğin durumları ve zaman pencereleri.
	type eventRow struct {
		ID                  int64
		Status              string
		ApplicationOpensAt  time.Time
		ApplicationClosesAt time.Time
	}
	evA, err := db.SelectOne[eventRow](ctx, `SELECT id, status, application_opens_at, application_closes_at FROM events WHERE slug = ?`, "baun-game-jam-2026-guz")
	if err != nil {
		t.Fatalf("etkinlik A bulunamadı: %v", err)
	}
	if evA.Status != models.EventPublished {
		t.Errorf("etkinlik A durumu = %q, beklenen %q", evA.Status, models.EventPublished)
	}
	if now.Before(evA.ApplicationOpensAt) || !now.Before(evA.ApplicationClosesAt) {
		t.Errorf("etkinlik A başvuru penceresi açık olmalı: now=%v, opens=%v, closes=%v", now, evA.ApplicationOpensAt, evA.ApplicationClosesAt)
	}

	evB, err := db.SelectOne[eventRow](ctx, `SELECT id, status, application_opens_at, application_closes_at FROM events WHERE slug = ?`, "baun-game-jam-2026-bahar")
	if err != nil {
		t.Fatalf("etkinlik B bulunamadı: %v", err)
	}
	if evB.Status != models.EventPublished {
		t.Errorf("etkinlik B durumu = %q, beklenen %q", evB.Status, models.EventPublished)
	}

	evC, err := db.SelectOne[eventRow](ctx, `SELECT id, status, application_opens_at, application_closes_at FROM events WHERE slug = ?`, "baun-game-jam-2025-kis")
	if err != nil {
		t.Fatalf("etkinlik C bulunamadı: %v", err)
	}
	if evC.Status != models.EventArchived {
		t.Errorf("etkinlik C durumu = %q, beklenen %q", evC.Status, models.EventArchived)
	}
	client.AssertDatabaseHas("event_archives", db.Values{"event_id": evC.ID})

	// Etkinlik A'da başvurular ve en az 1 değerlendirilmiş başvuru olmalı.
	appCountA, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM applications WHERE event_id = ?`, evA.ID)
	if err != nil || appCountA < 3 {
		t.Errorf("etkinlik A başvuru sayısı = %d (err=%v), en az 3 olmalı", appCountA, err)
	}
	scoreCountA, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM application_scores WHERE event_id = ?`, evA.ID)
	if err != nil || scoreCountA == 0 {
		t.Errorf("etkinlik A değerlendirme puanı sayısı = %d (err=%v), >0 olmalı", scoreCountA, err)
	}

	// Etkinlik B'de en az 2 teslim edilmiş oyun sürümü ve taslak jüri değerlendirmesi olmalı.
	submittedB, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM game_versions WHERE event_id = ? AND submitted_at IS NOT NULL`, evB.ID)
	if err != nil || submittedB < 2 {
		t.Errorf("etkinlik B teslim edilmiş oyun sürümü = %d (err=%v), en az 2 olmalı", submittedB, err)
	}
	draftEvalB, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM evaluations WHERE event_id = ? AND status = 'draft'`, evB.ID)
	if err != nil || draftEvalB == 0 {
		t.Errorf("etkinlik B taslak jüri değerlendirmesi = %d (err=%v), >0 olmalı", draftEvalB, err)
	}

	// Yönetim sayfaları boş açılmasın: envanter, görev, bütçe ve albüm örnekleri.
	for _, table := range []string{"inventory_items", "organizer_tasks"} {
		for _, id := range []int64{evA.ID, evB.ID, evC.ID} {
			client.AssertDatabaseHas(table, db.Values{"event_id": id})
		}
	}
	client.AssertDatabaseHas("budget_lines", db.Values{"event_id": evB.ID})
	client.AssertDatabaseHas("media_albums", db.Values{"event_id": evB.ID, "visibility": "public"})

	// Arşivlenen etkinliğin eski adresi arşiv sayfasına gider; olmayan adres 404 kalır.
	client.Get("/etkinlikler/baun-game-jam-2025-kis").AssertRedirect("/arsiv/baun-game-jam-2025-kis")
	client.Get("/etkinlikler/olmayan-etkinlik").AssertNotFound()

	// 2. Demo rol hesaplarının sayısı (35 @ornek.edu.tr hesabı).
	demoUserCount, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM users WHERE email LIKE '%@ornek.edu.tr' AND is_active`)
	if err != nil {
		t.Fatalf("demo kullanıcıları sayılamadı: %v", err)
	}
	if demoUserCount != 35 {
		t.Errorf("aktif demo kullanıcı sayısı = %d, beklenen 35", demoUserCount)
	}
	participantCountB, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM event_memberships WHERE event_id = ? AND role = 'participant' AND revoked_at IS NULL`, evB.ID)
	if err != nil || participantCountB != 24 {
		t.Errorf("etkinlik B aktif katılımcı sayısı = %d (err=%v), beklenen 24", participantCountB, err)
	}

	// Demo hesabıyla gerçek giriş ve mali yetki ayrımı kontrolü.
	maliBrowser := client.NewBrowser()
	maliBrowser.Post("/giris", url.Values{
		"email":    {"org.mali@ornek.edu.tr"},
		"password": {testParola},
	}).AssertAuthenticated()
	maliBrowser.Get("/yonetim/etkinlikler/" + strconv.FormatInt(evC.ID, 10) + "/butce").AssertOK()

	genelBrowser := client.NewBrowser()
	genelBrowser.Post("/giris", url.Values{
		"email":    {"org.genel@ornek.edu.tr"},
		"password": {testParola},
	}).AssertAuthenticated()
	genelBrowser.Get("/yonetim/etkinlikler/" + strconv.FormatInt(evC.ID, 10) + "/butce").AssertNotFound()

	// 3. Etkinlik C'de iptal edilmiş sertifika doğrulamada "iptal", geçerli sertifika "gecerli" görünmeli.
	revokedNo, err := db.SelectOne[string](ctx, `SELECT certificate_no FROM certificates WHERE event_id = ? AND revoked_at IS NOT NULL LIMIT 1`, evC.ID)
	if err != nil {
		t.Fatalf("etkinlik C iptal edilmiş sertifika bulunamadı: %v", err)
	}
	client.NewBrowser().Get("/sertifika-dogrula/"+revokedNo).
		AssertOK().
		AssertInertia("Sertifika/Dogrula").
		AssertProp("verification.status", "iptal")

	validNo, err := db.SelectOne[string](ctx, `SELECT certificate_no FROM certificates WHERE event_id = ? AND revoked_at IS NULL LIMIT 1`, evC.ID)
	if err != nil {
		t.Fatalf("etkinlik C geçerli sertifika bulunamadı: %v", err)
	}
	client.NewBrowser().Get("/sertifika-dogrula/"+validNo).
		AssertOK().
		AssertInertia("Sertifika/Dogrula").
		AssertProp("verification.status", "gecerli")

	// 4. Kabul 20: Arşivin tema rengi Etkinlik A'nın yeni temasından farklı olmalı.
	archivePrimary, err := db.SelectOne[string](ctx, `SELECT snapshot #>> '{theme,primary_color}' FROM event_archives WHERE event_id = ?`, evC.ID)
	if err != nil {
		t.Fatalf("arşiv tema rengi okunamadı: %v", err)
	}
	eventAPrimary, err := db.SelectOne[string](ctx, `SELECT primary_color FROM event_visual_themes WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, evA.ID)
	if err != nil {
		t.Fatalf("etkinlik A güncel tema rengi okunamadı: %v", err)
	}
	if archivePrimary == "" || eventAPrimary == "" || archivePrimary == eventAPrimary {
		t.Errorf("arşiv tema rengi (%q) ile etkinlik A güncel tema rengi (%q) farklı ve dolu olmalı", archivePrimary, eventAPrimary)
	}

	// 5. Kamuya açık Etkinlik C arşiv sayfası gövdesinde hiçbir @ornek.edu.tr adresi geçmemeli.
	archiveRes := client.NewBrowser().Get("/arsiv/baun-game-jam-2025-kis").AssertOK()
	if strings.Contains(strings.ToLower(string(archiveRes.Body)), "@ornek.edu.tr") {
		t.Errorf("kamuya açık arşiv sayfası gövdesinde @ornek.edu.tr adresi sızdı")
	}

	// SSS, lojistik, profil ve arşivde yalnız izin veren katılımcı adları.
	for _, id := range []int64{evA.ID, evB.ID, evC.ID} {
		n, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM event_faqs WHERE event_id = ?`, id)
		if err != nil || n < 4 {
			t.Errorf("etkinlik %d SSS sayısı = %d (err=%v), en az 4 olmalı", id, n, err)
		}
	}
	seeded := snapshotCounts(t, ctx)
	if seeded.meals != 10 || seeded.workspaces != 3 || seeded.allocations != 12 || seeded.profiles != 6 {
		t.Errorf("lojistik veya profil örnekleri eksik: %+v", seeded)
	}
	names, err := db.SelectOne[string](ctx, `SELECT (snapshot -> 'participant_names')::text FROM event_archives WHERE event_id = ?`, evC.ID)
	if err != nil || strings.Count(names, `"`) != 10 || strings.Contains(names, "Miray Çetin") {
		t.Errorf("arşivde yalnız izin veren 5 katılımcı görünmeli: %s (err=%v)", names, err)
	}

	// 6. İkinci çalıştırmada çoğaltma yapmamalı (idempotent).
	before := snapshotCounts(t, ctx)
	client.Seed("ornek_veri")
	after := snapshotCounts(t, ctx)
	if before != after {
		t.Errorf("ikinci tohumlama satır sayılarını değiştirdi: önce=%+v, sonra=%+v", before, after)
	}
}

type tableCounts struct {
	users        int
	events       int
	applications int
	teams        int
	games        int
	certificates int
	archives     int
	faqs         int
	meals        int
	workspaces   int
	allocations  int
	profiles     int
}

func snapshotCounts(t *testing.T, ctx context.Context) tableCounts {
	t.Helper()
	mustCount := func(table string) int {
		n, err := db.SelectOne[int](ctx, "SELECT COUNT(*)::int FROM "+table)
		if err != nil {
			t.Fatalf("%s sayılamadı: %v", table, err)
		}
		return n
	}
	return tableCounts{
		users:        mustCount("users"),
		events:       mustCount("events"),
		applications: mustCount("applications"),
		teams:        mustCount("teams"),
		games:        mustCount("games"),
		certificates: mustCount("certificates"),
		archives:     mustCount("event_archives"),
		faqs:         mustCount("event_faqs"),
		meals:        mustCount("event_meals"),
		workspaces:   mustCount("event_workspaces"),
		allocations:  mustCount("workspace_allocations"),
		profiles:     mustCount("users WHERE github_url IS NOT NULL"),
	}
}
