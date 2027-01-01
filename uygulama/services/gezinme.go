package services

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// NavItem üst menüdeki tek maddedir. Match, maddenin altında sayılan diğer adres önekleridir.
type NavItem struct {
	Href  string   `json:"href"`
	Label string   `json:"label"`
	Match []string `json:"match,omitempty"`
}

// Navigation her sayfada (ana sayfa dahil) aynı görünen üst menüdür. Kullanıcının işi en başta
// durur; girişten sonra açılan sayfa da ilk maddedir, bu yüzden menü ile ilk sayfa ayrışamaz.
// Bir rol birden çok etkinlikteyse jam'i en geç başlayan yayındaki etkinlik seçilir; jüride
// oyun, eğitmende eğitim atanmış etkinlik öne geçer, yoksa kişi boş listeye düşerdi.
func Navigation(ctx context.Context, user *models.User) ([]NavItem, error) {
	common := []NavItem{{Href: "/etkinlikler", Label: "Etkinlikler"}, {Href: "/arsiv", Label: "Arşiv"}}
	if user == nil {
		return append(common, NavItem{Href: "/sertifika-dogrula", Label: "Sertifika doğrula"}), nil
	}
	var items []NavItem

	invited, err := db.Select[string](ctx, `SELECT e.slug FROM invitations i JOIN events e ON e.id = i.event_id AND e.status = 'published'
		WHERE i.user_id = ? AND i.status = 'pending' AND i.expires_at > ? ORDER BY i.expires_at LIMIT 1`, user.ID, date.Now(ctx))
	if err != nil {
		return nil, err
	}
	for _, slug := range invited {
		items = append(items, NavItem{Href: eventPath(slug, "davet"), Label: "Davetim"})
	}

	manages, err := auth.Can(ctx, models.ManageEvents)
	if err != nil {
		return nil, err
	}
	if manages {
		items = append(items, NavItem{Href: "/yonetim/etkinlikler", Label: "Etkinlik yönetimi"},
			NavItem{Href: "/yonetim/istatistik", Label: "İstatistik"})
	}
	if user.IsSystemAdmin {
		items = append(items, NavItem{Href: "/yonetim/kullanicilar", Label: "Sistem",
			Match: []string{"/yonetim/fakulteler", "/yonetim/denetim"}})
	}

	teamURL, err := CurrentTeamURL(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if teamURL != "" {
		items = append(items, NavItem{Href: teamURL, Label: "Takımım"})
	}

	// Kabul edilip katılımcı olan kişinin işi artık kamp ve takımdır; başvurusu menüde yer tutmaz.
	applied, err := db.Select[string](ctx, `SELECT e.slug FROM applications a JOIN students s ON s.id = a.student_id
		JOIN events e ON e.id = a.event_id AND e.status = 'published' AND e.visibility = 'public'
		WHERE s.user_id = ? AND a.status = 'submitted' AND NOT EXISTS (SELECT 1 FROM event_memberships m
			WHERE m.event_id = e.id AND m.user_id = s.user_id AND m.role = 'participant' AND m.revoked_at IS NULL)
		ORDER BY e.jam_starts_at DESC, e.id DESC LIMIT 1`, user.ID)
	if err != nil {
		return nil, err
	}
	for _, slug := range applied {
		items = append(items, NavItem{Href: eventPath(slug, "basvurum"), Label: "Başvurum"})
	}

	roles, err := db.Select[struct {
		Role string
		Slug string
	}](ctx, `SELECT m.role, e.slug FROM event_memberships m JOIN events e ON e.id = m.event_id AND e.status = 'published'
		WHERE m.user_id = ? AND m.revoked_at IS NULL AND m.role IN ('judge', 'instructor', 'assistant_instructor', 'participant')
		ORDER BY (m.role = 'judge' AND EXISTS (SELECT 1 FROM judge_assignments j WHERE j.event_id = e.id
			AND j.judge_user_id = m.user_id AND j.revoked_at IS NULL)) DESC,
			(m.role IN ('instructor', 'assistant_instructor') AND EXISTS (SELECT 1 FROM training_instructors t
			WHERE t.event_id = e.id AND t.user_id = m.user_id)) DESC, e.jam_starts_at DESC, e.id DESC`, user.ID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	add := func(key string, item NavItem) {
		if !seen[key] {
			seen[key] = true
			items = append(items, item)
		}
	}
	for _, r := range roles {
		switch r.Role {
		case "judge":
			add("juri", NavItem{Href: eventPath(r.Slug, "juri/oyunlar"), Label: "Oyunlarım"})
		case "participant":
			add("kamp", NavItem{Href: eventPath(r.Slug, "kamp"), Label: "Eğitim kampı"})
		default:
			add("kamp", NavItem{Href: eventPath(r.Slug, "kamp"), Label: "Eğitim kampı"})
			add("destek", NavItem{Href: eventPath(r.Slug, "destek"), Label: "Destek talepleri"})
		}
	}
	return append(items, common...), nil
}

func eventPath(slug, page string) string {
	return "/etkinlikler/" + url.PathEscape(slug) + "/" + page
}

// LandingPath girişten sonra açılacak sayfadır: menünün ilk maddesi.
func LandingPath(ctx context.Context) (string, error) {
	items, err := Navigation(ctx, models.CurrentUser(ctx))
	if err != nil {
		return "", err
	}
	return items[0].Href, nil
}

// EventNav bir etkinliğin yönetim sayfalarındaki sol menünün bilgisidir.
type EventNav struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	CanOrganize   bool   `json:"can_organize"`
	CanSeeFinance bool   `json:"can_see_finance"`
}

// EventNavigation yalnız /yonetim/etkinlikler/{id} altındaki sayfalarda ve o etkinliği
// yönetebilen kullanıcıda dolar; diğer herkes için nil döner (etkinliğin adı sızmaz).
func EventNavigation(ctx context.Context, path string) (*EventNav, error) {
	rest, ok := strings.CutPrefix(path, "/yonetim/etkinlikler/")
	if !ok {
		return nil, nil
	}
	first, _, _ := strings.Cut(rest, "/")
	id, err := strconv.ParseInt(first, 10, 64)
	if err != nil || id <= 0 {
		return nil, nil
	}
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}
	organizer, err := models.IsEventOrganizer(ctx, user, id)
	if err != nil || (!organizer && !user.IsSystemAdmin) {
		return nil, err
	}
	rows, err := db.Select[EventNav](ctx, `SELECT id, slug, name, status FROM events WHERE id = ?`, id)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	nav := rows[0]
	nav.CanOrganize = organizer
	nav.CanSeeFinance, err = (Butce{}).CanAccess(ctx, id)
	return &nav, err
}

// PendingWork organizatörün etkinlik özetinde gördüğü, işlem bekleyen kayıt sayılarıdır.
type PendingWork struct {
	UndecidedApplications int       `json:"undecided_applications"`
	OpenSupport           int       `json:"open_support"`
	TeamsNotSubmitted     int       `json:"teams_not_submitted"`
	PendingPosts          int       `json:"pending_posts"`
	OpenReviews           int       `json:"open_reviews"`
	ServerNow             time.Time `json:"server_now"`
}

// PendingWork sayıları yalnız ilgili aşamada anlamlıdır: takım teslimi jam başlayınca, jüri
// puanı teslim kapanınca sayılır; öncesinde sıfırdır ki "bekleyen iş" gibi görünmesin.
func (Etkinlik) PendingWork(ctx context.Context, event models.Event) (*PendingWork, error) {
	now := date.Now(ctx)
	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	work, err := db.SelectOne[PendingWork](ctx, `SELECT
		(SELECT count(*) FROM applications a WHERE a.event_id = e.id AND a.status = 'submitted'
			AND NOT EXISTS (SELECT 1 FROM selection_decisions d WHERE d.application_id = a.id))::int AS undecided_applications,
		(SELECT count(*) FROM support_requests s WHERE s.event_id = e.id AND s.status = 'open')::int AS open_support,
		(CASE WHEN ? THEN (SELECT count(*) FROM (SELECT event_id, id AS team_id FROM teams WHERE archived_at IS NULL) tm
			WHERE tm.event_id = e.id AND NOT `+teamSubmittedSQL+`) ELSE 0 END)::int AS teams_not_submitted,
		(SELECT count(*) FROM media_posts p WHERE p.event_id = e.id AND p.status = 'pending')::int AS pending_posts,
		(CASE WHEN ? THEN (SELECT count(*) FROM judge_assignments j WHERE j.event_id = e.id AND j.revoked_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM evaluations v WHERE v.event_id = j.event_id AND v.game_id = j.game_id
				AND v.judge_user_id = j.judge_user_id AND v.status = 'approved')) ELSE 0 END)::int AS open_reviews
		FROM events e WHERE e.id = ?`,
		!now.Before(event.JamStartsAt) && now.Before(event.ResultsPublishAt),
		!now.Before(deadline) && now.Before(event.ResultsPublishAt), event.ID)
	work.ServerNow = now
	return &work, err
}
