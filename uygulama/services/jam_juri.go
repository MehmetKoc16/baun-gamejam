package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const juryRubricSetting = "aktif_juri_kriter_surumu"

type JuryCriterionInput struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	MinScore string `json:"min_score"`
	MaxScore string `json:"max_score"`
	Weight   string `json:"weight"`
}

type JuryCriterion struct {
	ID            int64 `json:"id"`
	RubricVersion int   `json:"rubric_version"`
	JuryCriterionInput
}

type JamAwardCategory struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Source string `json:"kaynak"`
	Count  int    `json:"adet"`
}

type publicVoteWindow struct {
	Start time.Time `json:"baslangic"`
	End   time.Time `json:"bitis"`
}

func validateJamJurySetting(key, value string) error {
	switch key {
	case juryRubricSetting:
		var version int32
		if json.Unmarshal([]byte(value), &version) == nil && version > 0 {
			return nil
		}
		return eventInput("value", "Aktif jüri kriter sürümü pozitif bir tam sayı olmalıdır.")
	case "esitlik_kurallari":
		var rules []string
		if json.Unmarshal([]byte(value), &rules) == nil && rules != nil {
			seen := make(map[string]bool)
			for _, rule := range rules {
				if seen[rule] || !slices.Contains([]string{"en_yuksek_medyan", "en_cok_onayli_juri", "erken_teslim"}, rule) {
					return eventInput("value", "Eşitlik kurallarını izin verilen, tekrarsız değerlerle sıralayın.")
				}
				seen[rule] = true
			}
			return nil
		}
		return eventInput("value", "Eşitlik kuralları bir JSON dizisi olmalıdır.")
	case "odul_kategorileri":
		var categories []JamAwardCategory
		if json.Unmarshal([]byte(value), &categories) == nil && categories != nil {
			seen := make(map[string]bool)
			for _, category := range categories {
				criterion, isCriterion := strings.CutPrefix(category.Source, "kriter:")
				validSource := category.Source == "genel" || category.Source == "halk_oyu" ||
					(isCriterion && criterionKeyFormat.MatchString(criterion))
				if !validSource || !criterionKeyFormat.MatchString(category.Key) || seen[category.Key] ||
					strings.TrimSpace(category.Title) == "" || len([]rune(category.Title)) > 150 ||
					strings.ContainsRune(category.Title, 0) || category.Count < 1 || category.Count > 10 {
					return eventInput("value", "Ödül anahtarı benzersiz, başlığı dolu, kaynağı geçerli ve ödül adedi 1–10 olmalıdır.")
				}
				seen[category.Key] = true
			}
			return nil
		}
		return eventInput("value", "Ödül kategorileri bir JSON dizisi olmalıdır.")
	case "halk_oyu_penceresi":
		var window publicVoteWindow
		if json.Unmarshal([]byte(value), &window) == nil && !window.Start.IsZero() && window.Start.Before(window.End) {
			return nil
		}
		return eventInput("value", "Oylama başlangıcı ve bitişini artan sırayla RFC3339 biçiminde girin.")
	}
	return eventInput("key", "Geçerli bir jüri ayarı seçin.")
}

func verifyJamJuryOpen(ctx context.Context, event models.Event) error {
	if event.Status == models.EventArchived || !date.Now(ctx).Before(event.ResultsPublishAt) {
		return eventInput("results", "Sonuç zamanı geldiği veya etkinlik arşivlendiği için bu işlem kapalıdır.")
	}
	return nil
}

func activeJuryVersion(ctx context.Context, eventID int64) (int, error) {
	return db.SelectOne[int](ctx, `SELECT coalesce((SELECT value::text::integer FROM event_settings
		WHERE event_id = ? AND setting_key = 'aktif_juri_kriter_surumu'), 0)`, eventID)
}

func juryCriteria(ctx context.Context, eventID int64, version int) ([]JuryCriterion, error) {
	rows, err := db.Select[struct {
		ID            int64
		RubricVersion int
		Key           string
		Label         string
		MinScore      string
		MaxScore      string
		Weight        string
	}](ctx, `SELECT id, rubric_version, criterion_key AS key, label, min_score::text, max_score::text, weight::text
		FROM judging_criteria WHERE event_id = ? AND (? = 0 OR rubric_version = ?) ORDER BY rubric_version DESC, id`, eventID, version, version)
	out := make([]JuryCriterion, 0, len(rows))
	for _, row := range rows {
		out = append(out, JuryCriterion{ID: row.ID, RubricVersion: row.RubricVersion, JuryCriterionInput: JuryCriterionInput{
			Key: row.Key, Label: row.Label, MinScore: row.MinScore, MaxScore: row.MaxScore, Weight: row.Weight,
		}})
	}
	return out, err
}

func (Jam) JuryCriteria(ctx context.Context, eventID int64) (EventSummary, int, []JuryCriterion, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return EventSummary{}, 0, nil, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return event, 0, nil, err
	}
	version, err := activeJuryVersion(ctx, eventID)
	if err != nil {
		return event, 0, nil, err
	}
	rows, err := juryCriteria(ctx, eventID, 0)
	return event, version, rows, err
}

func (Jam) PublishJuryCriteria(ctx context.Context, eventID int64, items []JuryCriterionInput) error {
	if len(items) == 0 || len(items) > 50 {
		return eventInput("criteria", "1 ile 50 arasında kriter girin.")
	}
	seen := make(map[string]bool)
	clean := make([]JuryCriterionInput, 0, len(items))
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item.Key))
		label := strings.TrimSpace(item.Label)
		min, minText, minOK := parseDecimalHundredths(item.MinScore)
		max, maxText, maxOK := parseDecimalHundredths(item.MaxScore)
		weight, weightText, weightOK := parseDecimalHundredths(item.Weight)
		if !criterionKeyFormat.MatchString(key) || seen[key] || label == "" || len([]rune(label)) > 150 || strings.ContainsRune(label, 0) {
			return eventInput("criteria", "Her kriterin benzersiz bir anahtarı ve geçerli bir etiketi olmalıdır.")
		}
		if !minOK || !maxOK || min >= max {
			return eventInput("criteria", "Puan alt sınırı en az sıfır olmalı ve üst sınırdan küçük olmalıdır.")
		}
		if !weightOK || weight < 1 || weight > 10000 {
			return eventInput("criteria", "Ağırlık 0'dan büyük ve en fazla 100 olmalıdır.")
		}
		seen[key] = true
		clean = append(clean, JuryCriterionInput{key, label, minText, maxText, weightText})
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := verifyJamJuryOpen(tx, event); err != nil {
			return err
		}
		version, err := db.SelectOne[int](tx, `SELECT coalesce(max(rubric_version), 0) + 1 FROM judging_criteria WHERE event_id = ?`, eventID)
		if err != nil {
			return err
		}
		for _, item := range clean {
			if _, err := db.Exec(tx, `INSERT INTO judging_criteria
				(event_id, rubric_version, criterion_key, label, min_score, max_score, weight)
				VALUES (?, ?, ?, ?, ?::numeric, ?::numeric, ?::numeric)`,
				eventID, version, item.Key, item.Label, item.MinScore, item.MaxScore, item.Weight); err != nil {
				return err
			}
		}
		if err := activateJuryVersion(tx, eventID, version); err != nil {
			return err
		}
		return eventAudit(tx, eventID, eventID, "juri_kriter_surumu_yayinlandi", "judging_criteria", nil, nil)
	})
}

func activateJuryVersion(tx context.Context, eventID int64, version int) error {
	exact, err := db.SelectOne[bool](tx, `SELECT coalesce(sum(weight), 0) = 100::numeric
		FROM judging_criteria WHERE event_id = ? AND rubric_version = ?`, eventID, version)
	if err != nil {
		return err
	}
	if !exact {
		return eventInput("criteria", "Kriter ağırlıklarının toplamı tam olarak 100 olmalıdır.")
	}
	now := date.Now(tx)
	// Etkin atamaları yeni sürüme taşı, önceki değerlendirmelerin bağlantılarını koru.
	if _, err := db.Exec(tx, `WITH previous AS (
		UPDATE judge_assignments SET revoked_at = ?
		WHERE event_id = ? AND rubric_version <> ? AND revoked_at IS NULL
		RETURNING event_id, game_id, judge_user_id
	)
	INSERT INTO judge_assignments (event_id, game_id, judge_user_id, rubric_version, assigned_at)
	SELECT event_id, game_id, judge_user_id, ?, ? FROM previous
	ON CONFLICT (event_id, game_id, judge_user_id, rubric_version)
	DO UPDATE SET revoked_at = NULL, assigned_at = EXCLUDED.assigned_at`, now, eventID, version, version, now); err != nil {
		return err
	}
	_, err = db.Exec(tx, `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
		VALUES (?, 'aktif_juri_kriter_surumu', ?::jsonb, ?)
		ON CONFLICT (event_id, setting_key) DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at`,
		eventID, strconv.Itoa(version), now)
	return err
}

type JuryGame struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type JuryAssignmentInput struct {
	JudgeIDs []int64 `json:"judge_ids"`
	GameIDs  []int64 `json:"game_ids"`
	AllGames bool    `json:"all_games"`
}

const juryGamesSQL = `FROM games g JOIN game_versions gv
	ON gv.event_id = g.event_id AND gv.game_id = g.id AND gv.is_jury_submission`

func (Jam) AssignJuries(ctx context.Context, eventID int64, input JuryAssignmentInput) error {
	if len(input.JudgeIDs) == 0 || (!input.AllGames && len(input.GameIDs) == 0) {
		return eventInput("assignment", "Jüri ve oyun seçin.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := verifyJamJuryOpen(tx, event); err != nil {
			return err
		}
		version, err := activeJuryVersion(tx, eventID)
		if err != nil {
			return err
		}
		if version == 0 {
			return eventInput("assignment", "Önce jüri kriterlerini yayımlayın.")
		}
		type targetGame struct{ ID, TeamID int64 }
		games, err := db.Select[targetGame](tx, `SELECT g.id, g.team_id `+juryGamesSQL+` WHERE g.event_id = ? ORDER BY g.id`, eventID)
		if err != nil {
			return err
		}
		if !input.AllGames {
			wanted := make(map[int64]bool)
			for _, id := range input.GameIDs {
				wanted[id] = true
			}
			games = slices.DeleteFunc(games, func(game targetGame) bool { return !wanted[game.ID] })
			if len(games) != len(wanted) {
				return sql.ErrNoRows
			}
		}
		if len(games) == 0 {
			return eventInput("assignment", "Jüri sürümü seçilmiş oyun bulunamadı.")
		}
		now := date.Now(tx)
		for _, judge := range input.JudgeIDs {
			_, err := db.SelectOne[int64](tx, `SELECT m.id FROM event_memberships m JOIN users u ON u.id = m.user_id
				WHERE m.event_id = ? AND m.user_id = ? AND m.role = 'judge' AND m.revoked_at IS NULL AND u.is_active
				FOR SHARE OF m, u`, eventID, judge)
			if db.IsNotFound(err) {
				return eventInput("assignment", "Seçilen kullanıcının etkinlikte aktif jüri rolü olmalıdır.")
			}
			if err != nil {
				return err
			}
			for _, game := range games {
				member, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM team_members
					WHERE event_id = ? AND team_id = ? AND user_id = ?)`, eventID, game.TeamID, judge)
				if err != nil {
					return err
				}
				if member {
					return eventInput("assignment", "Jüri, geçmişte veya şu anda üyesi olduğu takımın oyununa atanamaz.")
				}
				id, err := db.SelectOne[int64](tx, `INSERT INTO judge_assignments
					(event_id, game_id, judge_user_id, rubric_version, assigned_at)
					VALUES (?, ?, ?, ?, ?) ON CONFLICT (event_id, game_id, judge_user_id, rubric_version)
					DO UPDATE SET revoked_at = NULL, assigned_at = EXCLUDED.assigned_at
					WHERE judge_assignments.revoked_at IS NOT NULL RETURNING id`, eventID, game.ID, judge, version, now)
				if db.IsNotFound(err) {
					continue
				}
				if err != nil {
					return err
				}
				if err := eventAudit(tx, eventID, id, "juri_atandi", "judge_assignment", nil, nil); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (Jam) RevokeJuryAssignment(ctx context.Context, eventID, assignmentID int64) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := verifyJamJuryOpen(tx, event); err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `UPDATE judge_assignments SET revoked_at = ?
			WHERE event_id = ? AND id = ? AND revoked_at IS NULL RETURNING id`, date.Now(tx), eventID, assignmentID)
		if err != nil {
			return err
		}
		return eventAudit(tx, eventID, id, "juri_atamasi_geri_alindi", "judge_assignment", nil, nil)
	})
}

func juryReviewURL(slug string, gameID int64) string {
	return fmt.Sprintf("/etkinlikler/%s/juri/oyunlar/%d", slug, gameID)
}
