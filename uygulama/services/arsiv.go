package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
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
	Assistants       []string            `json:"assistant_instructors"`
	Judges           []string            `json:"judges"`
	ParticipantNames []string            `json:"participant_names"`
	Program          []ArchiveTraining   `json:"program"`
	Teams            []ArchiveTeam       `json:"teams"`
	ResultsPublished bool                `json:"results_published"`
	Awards           []ArchiveAward      `json:"awards"`
	Media            []ArchiveMedia      `json:"media"`
	Sponsors         []PublicSponsorView `json:"sponsors"`
	Stats            ArchiveStats        `json:"stats"`
}

var archivePersonalData = regexp.MustCompile(`(?i)[\pL\pN.!#$%&'*+/=?^_\x60{|}~-]+@[\pL\pN-]+(?:\.[\pL\pN-]+)+|(?:^|[^0-9])(?:(?:(?:\+|00)90[ .-]*|0[ .-]*)?\(?[2-589][0-9]{2}\)?[ .-]*[0-9]{3}[ .-]*[0-9]{2}[ .-]*[0-9]{2}|[0-9]{9,11})(?:$|[^0-9])`)

func archiveText(value string) string {
	if archivePersonalData.MatchString(value) {
		return "[Gizlendi]"
	}
	return value
}

func redactArchiveSnapshot(s *ArchiveSnapshot) {
	s.Event.Name = archiveText(s.Event.Name)
	s.Event.Description = archiveText(s.Event.Description)
	s.Event.Location = archiveText(s.Event.Location)
	s.Event.Rules = archiveText(s.Event.Rules)
	if s.JamTheme != nil {
		s.JamTheme.Title = archiveText(s.JamTheme.Title)
		s.JamTheme.Description = archiveText(s.JamTheme.Description)
	}
	for _, names := range [][]string{s.Organizers, s.Instructors, s.Judges, s.ParticipantNames} {
		for i := range names {
			names[i] = archiveText(names[i])
		}
	}
	for i := range s.Program {
		s.Program[i].Title = archiveText(s.Program[i].Title)
		s.Program[i].Location = archiveText(s.Program[i].Location)
	}
	for i := range s.Teams {
		team := &s.Teams[i]
		team.Name = archiveText(team.Name)
		if team.GameTitle != nil {
			title := archiveText(*team.GameTitle)
			team.GameTitle = &title
		}
	}
	for i := range s.Awards {
		s.Awards[i].Title = archiveText(s.Awards[i].Title)
		s.Awards[i].GameTitle = archiveText(s.Awards[i].GameTitle)
	}
	for i := range s.Media {
		media := &s.Media[i]
		media.Caption = archiveText(media.Caption)
		if media.LinkURL != nil && archivePersonalData.MatchString(*media.LinkURL) {
			media.LinkURL = nil
		}
	}
	for i := range s.Sponsors {
		sponsor := &s.Sponsors[i]
		sponsor.Name = archiveText(sponsor.Name)
		sponsor.Category = archiveText(sponsor.Category)
		if archivePersonalData.MatchString(sponsor.WebsiteURL) {
			sponsor.WebsiteURL = ""
		}
	}
}

func (Arsiv) Remove(ctx context.Context, eventID int64, kind string, itemID int64, code, reason string, info IstekBilgisi) error {
	reason, err := cleanText("reason", reason, 500, true, "Kaldırma gerekçesi")
	if err != nil {
		return err
	}
	if kind != "media" && kind != "sponsor" {
		return eventInput("kind", "Geçersiz arşiv öğesi türü.")
	}
	if code != "kisisel_veri" && code != "yayin_izni" && code != "diger" {
		return eventInput("reason_code", "Geçersiz arşiv kaldırma gerekçesi.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		if err := auth.Authorize(tx, models.ManageEvent(eventID)); err != nil {
			return err
		}
		row, err := db.SelectOne[db.JSON[ArchiveSnapshot]](tx, `SELECT snapshot FROM event_archives WHERE event_id = ?`, eventID)
		if err != nil {
			return err
		}
		found := false
		if kind == "media" {
			found = slices.ContainsFunc(row.V.Media, func(item ArchiveMedia) bool { return item.PostID == itemID })
		} else {
			found = slices.ContainsFunc(row.V.Sponsors, func(item PublicSponsorView) bool { return item.ID == itemID })
		}
		if !found {
			return sql.ErrNoRows
		}
		actor := models.CurrentUser(tx).ID
		res, err := db.Exec(tx, `INSERT INTO archive_removals (event_id, item_kind, item_id, reason_code, reason, removed_by, removed_at)
   VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, eventID, kind, itemID, code, reason, actor, date.Now(tx))
		if err != nil {
			return err
		}
		count, err := res.RowsAffected()
		if err != nil || count == 0 {
			return err
		}
		return auditScoped(tx, info, &actor, &itemID, &eventID, "arsiv_ogesi_kaldirildi", kind, nil, &AuditState{ReasonCode: code})
	})
}

func (Arsiv) Backfill(ctx context.Context, actorID int64) (int, error) {
	actor, err := db.SelectOne[models.User](ctx, `SELECT id, is_system_admin, is_active FROM users WHERE id = ? AND is_system_admin AND is_active`, actorID)
	if err != nil {
		return 0, err
	}
	ctx = auth.WithUser(ctx, &actor)
	ids, err := db.Select[int64](ctx, `SELECT e.id FROM events e WHERE e.status = 'archived'
  AND NOT EXISTS (SELECT 1 FROM event_archives a WHERE a.event_id = e.id) ORDER BY e.id`)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, id := range ids {
		created, err := db.TransactionValue(ctx, func(tx context.Context) (bool, error) {
			event, err := lockEvent(tx, id)
			if err != nil {
				return false, err
			}
			exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM event_archives WHERE event_id = ?)`, id)
			if err != nil || exists || event.Status != models.EventArchived {
				return false, err
			}
			if err := writeArchiveSnapshot(tx, event, actorID); err != nil {
				return false, err
			}
			return true, auditScoped(tx, IstekBilgisi{}, &actorID, &id, &id, "arsiv_anlik_goruntusu_dolduruldu", "event", nil, nil)
		})
		if err != nil {
			return count, err
		}
		if created {
			count++
		}
	}
	return count, nil
}

func publicNames(ctx context.Context, eventID int64, role string) ([]string, error) {
	names, err := db.Select[string](ctx, `SELECT DISTINCT m.public_name FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active
		AND (u.archive_name_consent OR NOT EXISTS (
			SELECT 1 FROM event_memberships p WHERE p.event_id = m.event_id AND p.user_id = m.user_id
				AND p.role = 'participant' AND p.revoked_at IS NULL
		)) ORDER BY 1`, eventID, role)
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
		models.EventInstructor: &s.Instructors, models.EventAssistantInstructor: &s.Assistants, models.EventJudge: &s.Judges} {
		if *target, err = publicNames(tx, event.ID, role); err != nil {
			return s, nil, err
		}
	}
	s.ParticipantNames, err = db.Select[string](tx, `SELECT m.public_name FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active AND u.archive_name_consent
			AND btrim(m.public_name) <> '' ORDER BY m.public_name, m.user_id`, event.ID, models.EventParticipant)
	if err != nil {
		return s, nil, err
	}
	s.ParticipantNames = append([]string{}, s.ParticipantNames...)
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
	redactArchiveSnapshot(&s)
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
	rows, err := db.Select[ArchiveListRow](ctx, `SELECT e.slug, a.snapshot #>> '{event,name}' AS name, e.event_year, a.archived_at
		FROM event_archives a JOIN events e ON e.id = a.event_id
		WHERE e.status = 'archived' AND e.visibility = 'public' AND (?::int = 0 OR e.event_year = ?)
			ORDER BY e.event_year DESC, name`, year, year)
	if err != nil {
		return ArchiveList{}, err
	}
	for i := range rows {
		rows[i].Name = archiveText(rows[i].Name)
	}
	if query != "" {
		rows = slices.DeleteFunc(rows, func(row ArchiveListRow) bool {
			return !strings.Contains(strings.ToLower(row.Name), strings.ToLower(query))
		})
	}
	years, err := db.Select[int](ctx, `SELECT DISTINCT e.event_year FROM event_archives a JOIN events e ON e.id = a.event_id
		WHERE e.status = 'archived' AND e.visibility = 'public' ORDER BY 1 DESC`)
	return ArchiveList{Query: query, Year: year, Years: append([]int{}, years...), Rows: append([]ArchiveListRow{}, rows...)}, err
}

type ArchivePage struct {
	RemovalPath string                   `json:"removal_path,omitempty"`
	Slug        string                   `json:"slug"`
	ArchivedAt  time.Time                `json:"archived_at"`
	Snapshot    db.JSON[ArchiveSnapshot] `json:"snapshot"`
	Covers      map[string]string        `json:"covers"`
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
	redactArchiveSnapshot(&row.Snapshot.V)
	removals, err := db.Select[struct {
		ItemKind string
		ItemID   int64
	}](ctx,
		`SELECT item_kind, item_id FROM archive_removals WHERE event_id = ?`, row.EventID)
	if err != nil {
		return ArchivePage{}, err
	}
	media, sponsors := map[int64]bool{}, map[int64]bool{}
	for _, item := range removals {
		if item.ItemKind == "media" {
			media[item.ItemID] = true
		} else {
			sponsors[item.ItemID] = true
		}
	}
	row.Snapshot.V.Media = slices.DeleteFunc(row.Snapshot.V.Media, func(item ArchiveMedia) bool { return media[item.PostID] })
	row.Snapshot.V.Sponsors = slices.DeleteFunc(row.Snapshot.V.Sponsors, func(item PublicSponsorView) bool { return sponsors[item.ID] })
	covers, err := publicGameCovers(ctx, row.EventID)
	if err != nil {
		return ArchivePage{}, err
	}
	page := ArchivePage{Slug: slug, ArchivedAt: row.ArchivedAt, Snapshot: row.Snapshot, Covers: covers}
	if user := models.CurrentUser(ctx); user != nil && user.IsActive {
		organizer, err := models.IsEventOrganizer(ctx, user, row.EventID)
		if err != nil {
			return ArchivePage{}, err
		}
		if organizer || user.IsSystemAdmin {
			page.RemovalPath = "/yonetim/etkinlikler/" + strconv.FormatInt(row.EventID, 10) + "/arsivden-kaldirmalar"
		}
	}
	return page, nil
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
	removed, err := db.SelectOne[bool](ctx, `SELECT EXISTS(SELECT 1 FROM archive_removals WHERE event_id = ? AND item_kind = 'sponsor' AND item_id = ?)`, row.EventID, sponsorID)
	if err != nil {
		return "", false, err
	}
	if removed {
		return "", false, sql.ErrNoRows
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
	return key, false, err
}
