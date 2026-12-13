package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Arsiv struct{}

// Arşiv anlık görüntüsü yalnız bu yapılarda adı geçen alanlardan oluşur (izin listesi).
// E-posta, telefon, öğrenci numarası, not ortalaması, transkript, özel not, ücret ve
// sponsor iletişim bilgisi bu yapılara hiç eklenmez; DB CHECK'i bu anahtarları ayrıca reddeder.
type ArchiveEventInfo struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	EventYear   int    `json:"event_year"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Rules       string `json:"rules"`
	models.EventDates
}

type ArchiveTraining struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Location string    `json:"location"`
}

type ArchiveTeam struct {
	Name      string  `json:"name"`
	GameTitle *string `json:"game_title"`
	GameSlug  *string `json:"game_slug"`
}

type ArchiveAward struct {
	Title     string `json:"title"`
	Placement int    `json:"placement"`
	GameTitle string `json:"game_title"`
	GameSlug  string `json:"game_slug"`
}

type ArchiveMedia struct {
	PostID  int64   `json:"post_id"`
	Kind    string  `json:"kind"`
	Caption string  `json:"caption"`
	LinkURL *string `json:"link_url"`
}

type ArchiveJamTheme struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ArchiveStats struct {
	Applications   int     `json:"applications"`
	Participants   int     `json:"participants"`
	Teams          int     `json:"teams"`
	Games          int     `json:"games"`
	Trainings      int     `json:"trainings"`
	TrainingHours  string  `json:"training_hours"`
	AttendanceRate *string `json:"attendance_rate"`
}

type ArchiveSnapshot struct {
	Event            ArchiveEventInfo    `json:"event"`
	TimeZone         string              `json:"time_zone"`
	Theme            *VisualThemeView    `json:"theme"`
	JamTheme         *ArchiveJamTheme    `json:"jam_theme"`
	Organizers       []string            `json:"organizers"`
	Instructors      []string            `json:"instructors"`
	Judges           []string            `json:"judges"`
	Program          []ArchiveTraining   `json:"program"`
	Teams            []ArchiveTeam       `json:"teams"`
	ResultsPublished bool                `json:"results_published"`
	Awards           []ArchiveAward      `json:"awards"`
	Media            []ArchiveMedia      `json:"media"`
	Sponsors         []PublicSponsorView `json:"sponsors"`
	Stats            ArchiveStats        `json:"stats"`
}

func publicNames(ctx context.Context, eventID int64, role string) ([]string, error) {
	names, err := db.Select[string](ctx, `SELECT DISTINCT m.public_name FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active ORDER BY 1`, eventID, role)
	return append([]string{}, names...), err
}

// buildArchiveSnapshot arşivleme işlemi içinde, kilitli etkinlik üzerinde çalışır.
func buildArchiveSnapshot(tx context.Context, event models.Event) (ArchiveSnapshot, *int64, error) {
	now := date.Now(tx)
	s := ArchiveSnapshot{
		Event: ArchiveEventInfo{Slug: event.Slug, Name: event.Name, EventYear: event.EventYear, Description: event.Description,
			Location: event.Location, Rules: event.Rules, EventDates: event.EventDates},
		TimeZone: eventTimeZone(tx, event.ID),
	}
	theme, err := activeVisualTheme(tx, event.ID)
	if err != nil {
		return s, nil, err
	}
	var themeID *int64
	if theme != nil {
		s.Theme, themeID = theme, &theme.ID
	}
	jamTheme, err := (Jam{}).RevealedTheme(tx, event.ID)
	if err != nil {
		return s, nil, err
	}
	if jamTheme != nil {
		s.JamTheme = &ArchiveJamTheme{Title: jamTheme.Title, Description: jamTheme.Description}
	}
	for role, target := range map[string]*[]string{models.EventOrganizer: &s.Organizers,
		models.EventInstructor: &s.Instructors, models.EventJudge: &s.Judges} {
		if *target, err = publicNames(tx, event.ID, role); err != nil {
			return s, nil, err
		}
	}
	program, err := db.Select[ArchiveTraining](tx, `SELECT title, starts_at, ends_at, COALESCE(location, '') AS location
		FROM trainings WHERE event_id = ? AND status <> 'cancelled' ORDER BY starts_at, id`, event.ID)
	if err != nil {
		return s, nil, err
	}
	s.Program = append([]ArchiveTraining{}, program...)
	// Takım adları kamuya açıktır; üye adları yalnız yayımlanmış oyun sayfasında zaten görünür
	// olduğundan arşive ayrıca kopyalanmaz.
	teams, err := db.Select[ArchiveTeam](tx, `SELECT t.name,
		(SELECT gv.title `+juryGamesSQL+` WHERE g.event_id = t.event_id AND g.team_id = t.id AND g.status = 'published') AS game_title,
		(SELECT g.slug FROM games g WHERE g.event_id = t.event_id AND g.team_id = t.id AND g.status = 'published') AS game_slug
		FROM teams t WHERE t.event_id = ? AND t.archived_at IS NULL ORDER BY t.name`, event.ID)
	if err != nil {
		return s, nil, err
	}
	s.Teams = append([]ArchiveTeam{}, teams...)
	s.ResultsPublished = !now.Before(event.ResultsPublishAt)
	s.Awards = []ArchiveAward{}
	if s.ResultsPublished {
		awards, err := db.Select[ArchiveAward](tx, `SELECT a.title, a.placement, gv.title AS game_title, g.slug AS game_slug
			`+juryGamesSQL+` JOIN awards a ON a.event_id = g.event_id AND a.game_id = g.id
			WHERE g.event_id = ? AND g.status = 'published' ORDER BY a.award_key, a.placement`, event.ID)
		if err != nil {
			return s, nil, err
		}
		s.Awards = append(s.Awards, awards...)
	}
	media, err := db.Select[ArchiveMedia](tx, `SELECT id AS post_id, kind, caption, link_url FROM media_posts
		WHERE event_id = ? AND status = 'approved' AND visibility = 'public' ORDER BY created_at DESC, id DESC LIMIT ?`,
		event.ID, models.MaxArchiveMediaRows)
	if err != nil {
		return s, nil, err
	}
	s.Media = append([]ArchiveMedia{}, media...)
	if s.Sponsors, err = publicSponsors(tx, event.ID); err != nil {
		return s, nil, err
	}
	att, err := attendanceStats(tx, event.ID)
	if err != nil {
		return s, nil, err
	}
	jam, err := jamStats(tx, event.ID)
	if err != nil {
		return s, nil, err
	}
	apps, err := applicationStats(tx, event.ID, StatsFilter{})
	if err != nil {
		return s, nil, err
	}
	s.Stats = ArchiveStats{Applications: apps.Submitted, Participants: att.Participants, Teams: jam.Teams,
		Games: jam.PublishedGames, Trainings: att.TrainingCount, TrainingHours: att.TrainingHours, AttendanceRate: att.AverageRate}
	return s, themeID, nil
}

func writeArchiveSnapshot(tx context.Context, event models.Event, actorID int64) error {
	snapshot, themeID, err := buildArchiveSnapshot(tx, event)
	if err != nil {
		return err
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = db.Exec(tx, `INSERT INTO event_archives (event_id, visual_theme_id, snapshot, archived_by, archived_at)
		VALUES (?, ?, CAST(? AS jsonb), ?, ?)`, event.ID, themeID, string(data), actorID, date.Now(tx))
	return err
}

type ArchiveListRow struct {
	Slug       string    `json:"slug"`
	Name       string    `json:"name"`
	EventYear  int       `json:"event_year"`
	ArchivedAt time.Time `json:"archived_at"`
}

type ArchiveList struct {
	Query string           `json:"query"`
	Year  int              `json:"year"`
	Years []int            `json:"years"`
	Rows  []ArchiveListRow `json:"rows"`
}

// List yalnız herkese açık arşivlenmiş etkinlikleri yıl ve ada göre arar.
func (Arsiv) List(ctx context.Context, query string, year int) (ArchiveList, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) > 100 {
		query = string([]rune(query)[:100])
	}
	like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(query) + "%"
	rows, err := db.Select[ArchiveListRow](ctx, `SELECT e.slug, e.name, e.event_year, a.archived_at
		FROM event_archives a JOIN events e ON e.id = a.event_id
		WHERE e.status = 'archived' AND e.visibility = 'public' AND (?::int = 0 OR e.event_year = ?)
			AND (? = '' OR e.name ILIKE ?)
		ORDER BY e.event_year DESC, e.name`, year, year, query, like)
	if err != nil {
		return ArchiveList{}, err
	}
	years, err := db.Select[int](ctx, `SELECT DISTINCT e.event_year FROM event_archives a JOIN events e ON e.id = a.event_id
		WHERE e.status = 'archived' AND e.visibility = 'public' ORDER BY 1 DESC`)
	return ArchiveList{Query: query, Year: year, Years: append([]int{}, years...), Rows: append([]ArchiveListRow{}, rows...)}, err
}

type ArchivePage struct {
	Slug       string                   `json:"slug"`
	ArchivedAt time.Time                `json:"archived_at"`
	Snapshot   db.JSON[ArchiveSnapshot] `json:"snapshot"`
}

type archiveRow struct {
	EventID       int64
	Visibility    string
	VisualThemeID *int64
	ArchivedAt    time.Time
	Snapshot      db.JSON[ArchiveSnapshot]
}

// resolveArchive herkese açık arşivi herkese, özel etkinliğin arşivini yalnız etkinlik üyelerine
// ve sistem yöneticisine açar; diğerleri 404 alır.
func resolveArchive(ctx context.Context, slug string) (archiveRow, error) {
	row, err := db.SelectOne[archiveRow](ctx, `SELECT a.event_id, e.visibility, a.visual_theme_id, a.archived_at, a.snapshot
		FROM event_archives a JOIN events e ON e.id = a.event_id WHERE e.slug = ? AND e.status = 'archived'`, slug)
	if err != nil {
		return row, err
	}
	if row.Visibility == models.EventPublic {
		return row, nil
	}
	user := models.CurrentUser(ctx)
	if user != nil && user.IsActive && user.IsSystemAdmin {
		return row, nil
	}
	ok, err := models.HasEventRole(ctx, user, row.EventID, models.EventOrganizer, models.EventInstructor,
		models.EventAssistantInstructor, models.EventJudge, models.EventParticipant)
	if err != nil {
		return row, err
	}
	if !ok {
		return row, sql.ErrNoRows
	}
	return row, nil
}

func (Arsiv) Show(ctx context.Context, slug string) (ArchivePage, error) {
	row, err := resolveArchive(ctx, slug)
	if err != nil {
		return ArchivePage{}, err
	}
	return ArchivePage{Slug: slug, ArchivedAt: row.ArchivedAt, Snapshot: row.Snapshot}, nil
}

// ThemeImage arşivin bağlı olduğu tema sürümünün görselini verir; etkinliğe sonradan eklenen
// sürümler (örneğin kopyadan) arşivi etkilemez.
func (Arsiv) ThemeImage(ctx context.Context, slug, kind string) (string, bool, error) {
	row, err := resolveArchive(ctx, slug)
	if err != nil {
		return "", false, err
	}
	if row.VisualThemeID == nil {
		return "", false, sql.ErrNoRows
	}
	key, err := themeImageKey(ctx, row.EventID, *row.VisualThemeID, kind)
	return key, row.Visibility == models.EventPublic, err
}

// SponsorLogo yalnız arşiv anında kamuya açık listelenen sponsorun logosunu verir.
func (Arsiv) SponsorLogo(ctx context.Context, slug string, sponsorID int64) (string, bool, error) {
	row, err := resolveArchive(ctx, slug)
	if err != nil {
		return "", false, err
	}
	listed := false
	for _, s := range row.Snapshot.V.Sponsors {
		if s.ID == sponsorID && s.HasLogo {
			listed = true
		}
	}
	if !listed {
		return "", false, sql.ErrNoRows
	}
	key, err := db.SelectOne[string](ctx, `SELECT f.storage_key FROM sponsors s
		JOIN files f ON f.event_id = s.event_id AND f.id = s.logo_file_id AND f.visibility = 'public'
		WHERE s.event_id = ? AND s.id = ?`, row.EventID, sponsorID)
	return key, row.Visibility == models.EventPublic, err
}
