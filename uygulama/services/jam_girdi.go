package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type Jam struct{}

var (
	ErrJamForbidden = &web.Error{Status: http.StatusForbidden, Message: "Bu işlem için yetkiniz bulunmuyor."}
	hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

type CreativeInputTypeSpec struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type CreativeInputItem struct {
	InputType  string `json:"input_type"`
	Position   int    `json:"position"`
	InputValue string `json:"input_value"`
}

type MyCreativeInputsView struct {
	Event    EventSummary            `json:"event"`
	TimeZone string                  `json:"time_zone"`
	Deadline time.Time               `json:"deadline"`
	CanEdit  bool                    `json:"can_edit"`
	Specs    []CreativeInputTypeSpec `json:"specs"`
	Items    []CreativeInputItem     `json:"items"`
	HasTeam  bool                    `json:"has_team"`
	TeamID   *int64                  `json:"team_id"`
	TeamName string                  `json:"team_name"`
}

type MissingInputParticipant struct {
	UserID         int64  `json:"user_id"`
	PublicName     string `json:"public_name"`
	Category       string `json:"category"`
	RequiredCount  int    `json:"required_count"`
	SubmittedCount int    `json:"submitted_count"`
	MissingCount   int    `json:"missing_count"`
}

type RevealedThemeView struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	RevealAt    time.Time `json:"reveal_at"`
}

type JamExtensionView struct {
	ID            int64     `json:"id"`
	ExtendedUntil time.Time `json:"extended_until"`
	Reason        string    `json:"reason"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type OrganizerThemeView struct {
	Event                       models.Event       `json:"event"`
	TimeZone                    string             `json:"time_zone"`
	Theme                       *RevealedThemeView `json:"theme"`
	IsRevealed                  bool               `json:"is_revealed"`
	CanEditTheme                bool               `json:"can_edit_theme"`
	EffectiveSubmissionDeadline time.Time          `json:"effective_submission_deadline"`
	Extensions                  []JamExtensionView `json:"extensions"`
}

type TeamRulesConfig struct {
	TeamCount            int            `json:"takim_sayisi"`
	CategoryDistribution map[string]int `json:"kategori_dagilimi"`
}

type activeParticipantRow struct {
	UserID     int64
	PublicName string
	Category   string
}

func categoryLabelTR(cat string) string {
	switch cat {
	case "programci":
		return "programcı"
	case "tasarimci":
		return "tasarımcı"
	default:
		return cat
	}
}

func creativeInputTypesSetting(ctx context.Context, eventID int64) ([]CreativeInputTypeSpec, map[string]int, error) {
	defaults := map[string]int{"kavram": 2, "renk": 2, "cumle": 1}
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'yaratici_girdi_turleri'`, eventID)
	parsed := defaults
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, err
	}
	if err == nil {
		var m map[string]int
		if json.Unmarshal([]byte(raw), &m) == nil && len(m) > 0 {
			parsed = m
		}
	}
	keys := make([]string, 0, len(parsed))
	for k := range parsed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	specs := make([]CreativeInputTypeSpec, 0, len(keys))
	for _, k := range keys {
		specs = append(specs, CreativeInputTypeSpec{Type: k, Count: parsed[k]})
	}
	return specs, parsed, nil
}

func creativeInputDeadline(ctx context.Context, eventID int64, jamStartsAt time.Time) (time.Time, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value #>> '{}' FROM event_settings
		WHERE event_id = ? AND setting_key = 'yaratici_girdi_son_tarihi'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return jamStartsAt, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if err != nil {
		return jamStartsAt, nil
	}
	return parsed, nil
}

func teamRulesSetting(ctx context.Context, eventID int64) (*TeamRulesConfig, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'takim_kurallari'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg TeamRulesConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, nil
	}
	if cfg.TeamCount < 1 || len(cfg.CategoryDistribution) == 0 {
		return nil, nil
	}
	return &cfg, nil
}

func loadActiveParticipants(ctx context.Context, eventID int64) ([]activeParticipantRow, error) {
	rows, err := db.Select[activeParticipantRow](ctx, `SELECT m.user_id, m.public_name,
		COALESCE(
			(SELECT i.category FROM invitations i
			 WHERE i.event_id = m.event_id AND i.user_id = m.user_id AND i.status = 'confirmed'
			 ORDER BY i.responded_at DESC NULLS LAST, i.id DESC LIMIT 1),
			(SELECT a.category FROM applications a
			 JOIN students s ON s.id = a.student_id
			 WHERE a.event_id = m.event_id AND s.user_id = m.user_id
			 ORDER BY a.id DESC LIMIT 1),
			''
		) AS category
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
		ORDER BY m.user_id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []activeParticipantRow{}
	}
	return rows, nil
}

func loadEventBySlugForMember(ctx context.Context, slug string) (models.Event, *models.User, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return models.Event{}, nil, sql.ErrNoRows
	}
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE slug = ?", slug)
	if err != nil {
		return models.Event{}, nil, err
	}
	return event, user, nil
}

func (Jam) MyCreativeInputs(ctx context.Context, slug string) (MyCreativeInputsView, error) {
	event, user, err := loadEventBySlugForMember(ctx, slug)
	if err != nil {
		return MyCreativeInputsView{}, err
	}
	isPart, err := models.HasEventRole(ctx, user, event.ID, models.EventParticipant)
	if err != nil {
		return MyCreativeInputsView{}, err
	}
	if !isPart || event.Status == models.EventDraft {
		return MyCreativeInputsView{}, sql.ErrNoRows
	}

	specs, _, err := creativeInputTypesSetting(ctx, event.ID)
	if err != nil {
		return MyCreativeInputsView{}, err
	}
	deadline, err := creativeInputDeadline(ctx, event.ID, event.JamStartsAt)
	if err != nil {
		return MyCreativeInputsView{}, err
	}
	items, err := db.Select[CreativeInputItem](ctx, `SELECT input_type, position, input_value
		FROM creative_inputs
		WHERE event_id = ? AND user_id = ?
		ORDER BY input_type ASC, position ASC`, event.ID, user.ID)
	if err != nil {
		return MyCreativeInputsView{}, err
	}
	if items == nil {
		items = []CreativeInputItem{}
	}

	var teamID *int64
	var teamName string
	activeTeam, err := db.SelectOne[struct {
		ID   int64
		Name string
	}](ctx, `SELECT t.id, t.name
		FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
		WHERE tm.event_id = ? AND tm.user_id = ? AND tm.left_at IS NULL AND t.archived_at IS NULL
		LIMIT 1`, event.ID, user.ID)
	if err == nil {
		id := activeTeam.ID
		teamID = &id
		teamName = activeTeam.Name
	} else if !errors.Is(err, sql.ErrNoRows) {
		return MyCreativeInputsView{}, err
	}

	now := date.Now(ctx)
	canEdit := event.Status != models.EventArchived && now.Before(deadline)
	return MyCreativeInputsView{
		Event: EventSummary{
			ID:        event.ID,
			Slug:      event.Slug,
			Name:      event.Name,
			EventYear: event.EventYear,
			Status:    event.Status,
		},
		TimeZone: eventTimeZone(ctx, event.ID),
		Deadline: deadline,
		CanEdit:  canEdit,
		Specs:    specs,
		Items:    items,
		HasTeam:  teamID != nil,
		TeamID:   teamID,
		TeamName: teamName,
	}, nil
}

func (Jam) SaveCreativeInputs(ctx context.Context, slug string, items []CreativeInputItem, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, user, err := loadEventBySlugForMember(tx, slug)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, event.ID); err != nil {
			return err
		}
		isPart, err := models.HasEventRole(tx, user, event.ID, models.EventParticipant)
		if err != nil {
			return err
		}
		if !isPart || event.Status == models.EventDraft {
			return sql.ErrNoRows
		}
		if event.Status == models.EventArchived {
			return &web.Error{Status: http.StatusForbidden, Message: "Arşivlenmiş etkinlikte yaratıcı girdi düzenlenemez."}
		}

		deadline, err := creativeInputDeadline(tx, event.ID, event.JamStartsAt)
		if err != nil {
			return err
		}
		now := date.Now(tx)
		if !now.Before(deadline) {
			return &web.Error{Status: http.StatusForbidden, Message: "Yaratıcı girdi son tarihi geçtiği için artık düzenleme yapılamaz."}
		}

		_, typeMap, err := creativeInputTypesSetting(tx, event.ID)
		if err != nil {
			return err
		}

		type key struct {
			t string
			p int
		}
		seen := make(map[key]bool, len(items))
		cleanItems := make([]CreativeInputItem, 0, len(items))
		for _, item := range items {
			t := strings.TrimSpace(item.InputType)
			maxPos, ok := typeMap[t]
			if !ok {
				return eventInput("inputs", fmt.Sprintf("Geçersiz girdi türü: %s.", t))
			}
			if item.Position < 1 || item.Position > maxPos {
				return eventInput("inputs", fmt.Sprintf("%s türü için sıra numarası 1 ile %d arasında olmalıdır.", t, maxPos))
			}
			k := key{t: t, p: item.Position}
			if seen[k] {
				return eventInput("inputs", "Aynı tür ve sıra için yinelenen girdi gönderilemez.")
			}
			seen[k] = true

			val := strings.TrimSpace(item.InputValue)
			if val == "" {
				continue
			}
			if len([]rune(val)) > 500 || strings.ContainsRune(val, 0) {
				return eventInput("inputs", "Girdi metni en fazla 500 karakter olabilir.")
			}
			if t == "renk" || strings.HasPrefix(t, "renk_") {
				if !hexColorPattern.MatchString(val) {
					return eventInput("inputs", "Renk değeri #RRGGBB biçiminde olmalıdır (ör. #1A2B3C).")
				}
				val = strings.ToUpper(val)
			}
			cleanItems = append(cleanItems, CreativeInputItem{
				InputType:  t,
				Position:   item.Position,
				InputValue: val,
			})
		}

		if _, err := db.Exec(tx, `DELETE FROM creative_inputs WHERE event_id = ? AND user_id = ?`, event.ID, user.ID); err != nil {
			return err
		}
		for _, item := range cleanItems {
			if _, err := db.Exec(tx, `INSERT INTO creative_inputs (event_id, user_id, participant_role, input_type, position, input_value, updated_at)
				VALUES (?, ?, 'participant', ?, ?, ?, ?)`, event.ID, user.ID, item.InputType, item.Position, item.InputValue, now); err != nil {
				return err
			}
		}

		// Güvenlik kuralı: yaratıcı girdi içerikleri denetim kaydına yazılmaz, yalnız adet yazılır.
		cnt := len(cleanItems)
		return auditScoped(tx, info, &user.ID, &user.ID, &event.ID, "yaratici_girdi_kaydedildi", "creative_input",
			nil, &AuditState{InputCount: &cnt})
	})
}

func loadMissingInputsSummary(ctx context.Context, eventID int64) ([]MissingInputParticipant, error) {
	specs, _, err := creativeInputTypesSetting(ctx, eventID)
	if err != nil {
		return nil, err
	}
	requiredTotal := 0
	allowedTypes := make([]string, 0, len(specs))
	for _, s := range specs {
		requiredTotal += s.Count
		allowedTypes = append(allowedTypes, s.Type)
	}
	participants, err := loadActiveParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	counts, err := db.Select[struct {
		UserID    int64
		InputType string
		Cnt       int
	}](ctx, `SELECT user_id, input_type, COUNT(*)::int AS cnt
		FROM creative_inputs
		WHERE event_id = ?
		GROUP BY user_id, input_type`, eventID)
	if err != nil {
		return nil, err
	}
	specMap := make(map[string]int, len(specs))
	for _, s := range specs {
		specMap[s.Type] = s.Count
	}
	submittedByUser := make(map[int64]int)
	for _, c := range counts {
		if !slices.Contains(allowedTypes, c.InputType) {
			continue
		}
		add := c.Cnt
		if add > specMap[c.InputType] {
			add = specMap[c.InputType]
		}
		submittedByUser[c.UserID] += add
	}

	out := make([]MissingInputParticipant, 0, len(participants))
	for _, p := range participants {
		sub := submittedByUser[p.UserID]
		missing := requiredTotal - sub
		if missing < 0 {
			missing = 0
		}
		out = append(out, MissingInputParticipant{
			UserID:         p.UserID,
			PublicName:     p.PublicName,
			Category:       p.Category,
			RequiredCount:  requiredTotal,
			SubmittedCount: sub,
			MissingCount:   missing,
		})
	}
	return out, nil
}

// RevealedTheme yalnızca reveal_at <= date.Now(ctx) koşulu sağlandığında temayı döndürür.
// Sorgu seviyesinde koruma: açıklama zamanı gelmeden tema satırı veritabanından hiç çekilmez.
func (Jam) RevealedTheme(ctx context.Context, eventID int64) (*RevealedThemeView, error) {
	now := date.Now(ctx)
	theme, err := db.SelectOne[RevealedThemeView](ctx, `SELECT title, description, reveal_at
		FROM jam_themes
		WHERE event_id = ? AND reveal_at <= ?`, eventID, now)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &theme, nil
}

// EffectiveSubmissionDeadline etkinliğin uzatmalar dahil geçerli teslim son tarihini döndürür.
func (Jam) EffectiveSubmissionDeadline(ctx context.Context, eventID int64) (time.Time, error) {
	return db.SelectOne[time.Time](ctx, `SELECT GREATEST(
		e.submission_closes_at,
		COALESCE((SELECT MAX(ext.extended_until) FROM jam_extensions ext WHERE ext.event_id = e.id), e.submission_closes_at)
	)
	FROM events e
	WHERE e.id = ?`, eventID)
}

func listJamExtensions(ctx context.Context, eventID int64) ([]JamExtensionView, error) {
	rows, err := db.Select[JamExtensionView](ctx, `SELECT ext.id, ext.extended_until, ext.reason,
		u.name AS created_by_name, ext.created_at
		FROM jam_extensions ext
		JOIN users u ON u.id = ext.created_by
		WHERE ext.event_id = ?
		ORDER BY ext.id DESC`, eventID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []JamExtensionView{}
	}
	return rows, nil
}

// ThemeForOrganizer yalnızca etkinliğin aktif organizatörüne tema hazırlama görünümünü döner.
// Sistem yöneticisi etkinliğe organizatör atanmamışsa 404 alır.
func (Jam) ThemeForOrganizer(ctx context.Context, eventID int64) (OrganizerThemeView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return OrganizerThemeView{}, err
	}
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ?", eventID)
	if err != nil {
		return OrganizerThemeView{}, err
	}
	var themePtr *RevealedThemeView
	theme, err := db.SelectOne[RevealedThemeView](ctx, `SELECT title, description, reveal_at
		FROM jam_themes WHERE event_id = ?`, eventID)
	if err == nil {
		themePtr = &theme
	} else if !errors.Is(err, sql.ErrNoRows) {
		return OrganizerThemeView{}, err
	}

	now := date.Now(ctx)
	isRevealed := themePtr != nil && !now.Before(themePtr.RevealAt)
	canEdit := event.Status != models.EventArchived && !isRevealed

	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, eventID)
	if err != nil {
		return OrganizerThemeView{}, err
	}
	exts, err := listJamExtensions(ctx, eventID)
	if err != nil {
		return OrganizerThemeView{}, err
	}

	return OrganizerThemeView{
		Event:                       event,
		TimeZone:                    eventTimeZone(ctx, eventID),
		Theme:                       themePtr,
		IsRevealed:                  isRevealed,
		CanEditTheme:                canEdit,
		EffectiveSubmissionDeadline: deadline,
		Extensions:                  exts,
	}, nil
}

func (Jam) SaveTheme(ctx context.Context, eventID int64, title, description string, revealAt time.Time, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte tema düzenlenemez.")
		}
		title = strings.TrimSpace(title)
		description = strings.TrimSpace(description)
		if title == "" || len([]rune(title)) > 200 || strings.ContainsRune(title, 0) {
			return eventInput("title", "Tema başlığı 1 ile 200 karakter arasında olmalıdır.")
		}
		if description == "" || len([]rune(description)) > 5000 || strings.ContainsRune(description, 0) {
			return eventInput("description", "Tema açıklaması 1 ile 5000 karakter arasında olmalıdır.")
		}
		if revealAt.IsZero() {
			return eventInput("reveal_at", "Tema açıklama zamanını girin.")
		}

		now := date.Now(tx)
		existing, err := db.SelectOne[struct {
			ID       int64
			RevealAt time.Time
		}](tx, `SELECT id, reveal_at FROM jam_themes WHERE event_id = ? FOR UPDATE`, eventID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && !now.Before(existing.RevealAt) {
			return eventInput("reveal_at", "Açıklanmış tema artık düzenlenemez.")
		}

		themeID, err := db.SelectOne[int64](tx, `INSERT INTO jam_themes (event_id, title, description, reveal_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (event_id) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, reveal_at = EXCLUDED.reveal_at
			RETURNING id`, eventID, title, description, revealAt)
		if err != nil {
			return err
		}

		// Güvenlik kuralı: tema başlığı ve açıklaması denetim kaydına yazılmaz.
		return auditScoped(tx, info, &actor.ID, &themeID, &eventID, "jam_temasi_kaydedildi", "jam_theme", nil, nil)
	})
}

func (Jam) ExtendDeadline(ctx context.Context, eventID int64, extendedUntil time.Time, reason string, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte süre uzatılamaz.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Süre uzatma gerekçesi zorunludur (en fazla 500 karakter).")
		}
		if extendedUntil.IsZero() {
			return eventInput("extended_until", "Yeni teslim son tarihini girin.")
		}
		currentDeadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, eventID)
		if err != nil {
			return err
		}
		if !extendedUntil.After(currentDeadline) {
			return eventInput("extended_until", "Yeni teslim tarihi mevcut son tarihten sonra olmalıdır.")
		}

		extID, err := db.SelectOne[int64](tx, `INSERT INTO jam_extensions (event_id, extended_until, reason, created_by, created_at)
			VALUES (?, ?, ?, ?, ?) RETURNING id`, eventID, extendedUntil, reason, actor.ID, date.Now(tx))
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &extID, &eventID, "jam_suresi_uzatildi", "jam_extension", nil, nil)
	})
}
