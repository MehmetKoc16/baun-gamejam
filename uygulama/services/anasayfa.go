package services

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type HomeCrew struct {
	Organizers  []string
	Instructors []string
	Judges      []string
}

type HomePastGame struct {
	EventSlug    string
	EventName    string
	EventYear    int
	GameID       int64
	GameSlug     string
	Title        string
	TeamName     string
	CoverAssetID *int64
	AwardTitle   string
	Placement    int
}

type FeaturedEvent struct {
	PublicEventForApplication
	TrainingStartsAt    time.Time
	TrainingEndsAt      time.Time
	JamStartsAt         time.Time
	SubmissionClosesAt  time.Time
	Description         string
	ContactDetails      string
	TimeZone            string
	Quotas              []EventQuota
	TeamRules           *TeamRulesConfig
	TeamSizeMin         *int
	TeamSizeMax         *int
	AttendanceThreshold *int
	ConfirmHours        int
	PriorityClasses     []int
	Sponsors            []PublicSponsorView
	Crew                HomeCrew
}

func (Etkinlik) Featured(ctx context.Context) (*FeaturedEvent, error) {
	now := date.Now(ctx)
	rows, err := publicEvents().Select("id", "slug", "name", "event_year").
		SelectRaw(`coalesce(description, '') AS description, coalesce(contact_details, '') AS contact_details,
			coalesce((SELECT value #>> '{}' FROM event_settings WHERE event_id = events.id AND setting_key = 'saat_dilimi'), 'UTC') AS time_zone, `+eventDateColumns).
		OrderByRaw(`CASE
			WHEN application_opens_at <= ? AND application_closes_at > ? THEN 0
			WHEN results_publish_at > ? THEN 1
			ELSE 2 END`, now, now, now).
		OrderByRaw(`CASE
			WHEN application_closes_at > ? AND application_opens_at <= ? THEN application_closes_at
			WHEN application_opens_at > ? THEN application_opens_at
			WHEN training_starts_at > ? THEN training_starts_at
			WHEN jam_starts_at > ? THEN jam_starts_at
			WHEN results_publish_at > ? THEN results_publish_at
			END ASC NULLS LAST`, now, now, now, now, now, now).
		OrderByDesc("results_publish_at").OrderByDesc("id").Limit(1).Get[FeaturedEvent](ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	event := rows[0]
	event.ConfirmHours = defaultConfirmHours

	event.Quotas, err = db.Select[EventQuota](ctx, `SELECT category, capacity FROM event_quotas WHERE event_id = ? ORDER BY category`, event.ID)
	if err != nil {
		return nil, err
	}

	settings, err := db.Select[struct {
		Key   string
		Value string
	}](ctx, `SELECT setting_key AS key, value::text AS value FROM event_settings
		WHERE event_id = ? AND setting_key IN ('takim_kurallari', 'takim_boyutu', 'devam_esigi_yuzde', 'onay_suresi_saat', 'oncelikli_siniflar')`, event.ID)
	if err != nil {
		return nil, err
	}
	for _, s := range settings {
		switch s.Key {
		case "takim_kurallari":
			var rules TeamRulesConfig
			if json.Unmarshal([]byte(s.Value), &rules) == nil && rules.TeamCount > 0 && len(rules.CategoryDistribution) > 0 {
				event.TeamRules = &rules
			}
		case "takim_boyutu":
			var bounds struct {
				Min *int `json:"min"`
				Max *int `json:"max"`
			}
			if json.Unmarshal([]byte(s.Value), &bounds) == nil && bounds.Min != nil && bounds.Max != nil && *bounds.Min > 0 && *bounds.Max >= *bounds.Min {
				event.TeamSizeMin = bounds.Min
				event.TeamSizeMax = bounds.Max
			}
		case "devam_esigi_yuzde":
			var pct int
			if json.Unmarshal([]byte(s.Value), &pct) == nil && pct >= 0 && pct <= 100 {
				v := pct
				event.AttendanceThreshold = &v
			}
		case "onay_suresi_saat":
			var hours int
			if json.Unmarshal([]byte(s.Value), &hours) == nil && hours >= 1 && hours <= 720 {
				event.ConfirmHours = hours
			}
		case "oncelikli_siniflar":
			var classes []int
			if json.Unmarshal([]byte(s.Value), &classes) == nil && len(classes) > 0 {
				valid := make([]int, 0, len(classes))
				for _, c := range classes {
					if c > 0 {
						valid = append(valid, c)
					}
				}
				sort.Ints(valid)
				event.PriorityClasses = valid
			}
		}
	}

	event.Sponsors, err = publicSponsors(ctx, event.ID)
	if err != nil {
		return nil, err
	}

	crewRows, err := db.Select[struct {
		Role       string
		PublicName string
	}](ctx, `SELECT DISTINCT m.role, m.public_name
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role IN (?, ?, ?) AND m.revoked_at IS NULL AND u.is_active
		ORDER BY m.role ASC, m.public_name ASC`,
		event.ID, models.EventOrganizer, models.EventInstructor, models.EventJudge)
	if err != nil {
		return nil, err
	}
	for _, row := range crewRows {
		name := strings.TrimSpace(row.PublicName)
		if name == "" || archivePersonalData.MatchString(name) {
			continue
		}
		switch row.Role {
		case models.EventOrganizer:
			event.Crew.Organizers = append(event.Crew.Organizers, name)
		case models.EventInstructor:
			event.Crew.Instructors = append(event.Crew.Instructors, name)
		case models.EventJudge:
			event.Crew.Judges = append(event.Crew.Judges, name)
		}
	}

	return &event, nil
}

// HomePastGames arşivlenmiş veya sonuçları açıklanmış herkese açık etkinliklerdeki
// yayınlanmış oyunları (varsa kapak görseli ve en yüksek ödül rozetiyle) döner.
func (Etkinlik) HomePastGames(ctx context.Context, limit int) ([]HomePastGame, error) {
	if limit <= 0 {
		limit = 6
	}
	now := date.Now(ctx)
	rows, err := db.Select[HomePastGame](ctx, `SELECT
		e.slug AS event_slug, e.name AS event_name, e.event_year,
		g.id AS game_id, g.slug AS game_slug, gv.title, t.name AS team_name,
		cov.id AS cover_asset_id,
		coalesce(aw.title, '') AS award_title,
		coalesce(aw.placement, 0) AS placement
		`+juryGamesSQL+`
		JOIN events e ON e.id = g.event_id
		JOIN teams t ON t.event_id = g.event_id AND t.id = g.team_id
		LEFT JOIN LATERAL (
			SELECT a.id FROM game_version_assets a
			WHERE a.event_id = gv.event_id AND a.game_version_id = gv.id AND a.asset_type = ?
			ORDER BY a.position ASC, a.id ASC LIMIT 1
		) cov ON true
		LEFT JOIN LATERAL (
			SELECT aw.title, aw.placement FROM awards aw
			WHERE aw.event_id = g.event_id AND aw.game_id = g.id
			ORDER BY aw.placement ASC, aw.award_key ASC LIMIT 1
		) aw ON true
		WHERE `+publishedJamResultsSQL+` AND g.status = 'published'
		ORDER BY e.event_year DESC, (aw.placement IS NULL) ASC, aw.placement ASC NULLS LAST, g.published_at DESC NULLS LAST, g.id DESC
		LIMIT ?`, models.GameAssetCover, now, limit)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].EventName = archiveText(rows[i].EventName)
		rows[i].Title = archiveText(rows[i].Title)
		rows[i].TeamName = archiveText(rows[i].TeamName)
		rows[i].AwardTitle = archiveText(rows[i].AwardTitle)
	}
	return append([]HomePastGame{}, rows...), nil
}
