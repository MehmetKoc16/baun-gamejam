package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const eligibleJurySQL = `a.revoked_at IS NULL
	AND EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = a.event_id AND m.user_id = a.judge_user_id AND m.role = 'judge'
		AND m.revoked_at IS NULL AND u.is_active)
	AND NOT EXISTS (SELECT 1 FROM team_members tm
		WHERE tm.event_id = g.event_id AND tm.team_id = g.team_id AND tm.user_id = a.judge_user_id)`

const juryAccessSQL = ` FROM judge_assignments a JOIN events e ON e.id = a.event_id
	JOIN games g ON g.event_id = a.event_id AND g.id = a.game_id
	JOIN game_versions gv ON gv.event_id = g.event_id AND gv.game_id = g.id AND gv.is_jury_submission
	WHERE e.slug = ? AND a.judge_user_id = ? AND e.status IN ('published', 'archived')
	AND ` + eligibleJurySQL

type JuryScore struct {
	ID          int64  `json:"id"`
	CriterionID int64  `json:"criterion_id"`
	Score       string `json:"score"`
	Feedback    string `json:"feedback"`
	Status      string `json:"status"`
}

type JuryScoreInput struct {
	ID          int64  `json:"id"`
	CriterionID int64  `json:"criterion_id"`
	Score       string `json:"score"`
	Feedback    string `json:"feedback"`
}

type JuryReview struct {
	EventID  int64           `json:"event_id"`
	GameID   int64           `json:"game_id"`
	Version  GameVersionView `json:"version"`
	Criteria []JuryCriterion `json:"criteria"`
	Scores   []JuryScore     `json:"scores"`
	Locked   bool            `json:"locked"`
}

type juryAccess struct {
	EventID       int64
	VersionID     int64
	RubricVersion int
	Closed        bool
}

func resolveJuryReview(ctx context.Context, slug string, gameID int64) (juryAccess, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return juryAccess{}, sql.ErrNoRows
	}
	return db.SelectOne[juryAccess](ctx, `SELECT e.id AS event_id, gv.id AS version_id, a.rubric_version,
		(e.status = 'archived' OR e.results_publish_at <= ?) AS closed`+juryAccessSQL+` AND g.id = ?`,
		date.Now(ctx), slug, user.ID, gameID)
}

func (Jam) MyJuryGames(ctx context.Context, slug string) (string, []JuryGame, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return "", nil, sql.ErrNoRows
	}
	name, err := db.SelectOne[string](ctx, `SELECT e.name FROM events e
		WHERE e.slug = ? AND e.status IN ('published', 'archived') AND EXISTS (
			SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
			WHERE m.event_id = e.id AND m.user_id = ? AND m.role = 'judge' AND m.revoked_at IS NULL AND u.is_active
		)`, slug, user.ID)
	if err != nil {
		return "", nil, err
	}
	rows, err := db.Select[JuryGame](ctx, `SELECT g.id, gv.title, coalesce((
		SELECT CASE WHEN bool_and(v.status = 'approved') THEN 'approved' ELSE 'draft' END
		FROM evaluations v WHERE v.event_id = a.event_id AND v.game_id = a.game_id
			AND v.judge_user_id = a.judge_user_id AND v.rubric_version = a.rubric_version
		GROUP BY v.game_id), 'assigned') AS status`+juryAccessSQL+` ORDER BY gv.title, g.id`, slug, user.ID)
	return name, append([]JuryGame{}, rows...), err
}

func (Jam) JuryReview(ctx context.Context, slug string, gameID int64) (JuryReview, error) {
	access, err := resolveJuryReview(ctx, slug, gameID)
	if err != nil {
		return JuryReview{}, err
	}
	criteria, err := juryCriteria(ctx, access.EventID, access.RubricVersion)
	if err != nil {
		return JuryReview{}, err
	}
	scores, err := juryScores(ctx, access, gameID, models.CurrentUser(ctx).ID)
	if err != nil {
		return JuryReview{}, err
	}

	versions, err := loadGameVersionsWithAssets(ctx, access.EventID, gameID, juryReviewURL(slug, gameID)+"/dosyalar")
	if err != nil {
		return JuryReview{}, err
	}
	for _, version := range versions {
		if version.ID == access.VersionID && version.IsJurySubmission {
			return JuryReview{EventID: access.EventID, GameID: gameID, Version: version, Criteria: criteria, Scores: scores,
				Locked: access.Closed || hasApprovedJuryScore(scores)}, nil
		}
	}
	return JuryReview{}, sql.ErrNoRows
}

func juryScores(ctx context.Context, access juryAccess, gameID, userID int64) ([]JuryScore, error) {
	rows, err := db.Select[JuryScore](ctx, `SELECT id, criterion_id, score::text, coalesce(feedback, '') AS feedback, status
		FROM evaluations WHERE event_id = ? AND game_id = ? AND rubric_version = ? AND judge_user_id = ?
		ORDER BY criterion_id`, access.EventID, gameID, access.RubricVersion, userID)
	return append([]JuryScore{}, rows...), err
}

func hasApprovedJuryScore(scores []JuryScore) bool {
	for _, row := range scores {
		if row.Status == "approved" {
			return true
		}
	}
	return false
}

func (Jam) SaveJuryReview(ctx context.Context, slug string, gameID int64, items []JuryScoreInput, approve bool) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		// Etkinlik kilidi sürüm, atama, sonuç hesabı ve rol değişikliklerini puan yazımıyla sıralar.
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE slug = ? FOR UPDATE`, slug); err != nil {
			return err
		}
		access, err := resolveJuryReview(tx, slug, gameID)
		if err != nil {
			return err
		}
		userID := models.CurrentUser(tx).ID
		existing, err := juryScores(tx, access, gameID, userID)
		if err != nil {
			return err
		}
		owned := make(map[int64]int64, len(existing))
		for _, row := range existing {
			owned[row.ID] = row.CriterionID
		}
		for i := range items {
			item := &items[i]
			if item.ID == 0 {
				continue
			}
			criterionID, found := owned[item.ID]
			if !found || (item.CriterionID != 0 && item.CriterionID != criterionID) {
				return sql.ErrNoRows
			}
			item.CriterionID = criterionID
		}
		if access.Closed || hasApprovedJuryScore(existing) {
			return eventInput("scores", "Onaylı veya kapanmış değerlendirme değiştirilemez.")
		}
		criteria, err := juryCriteria(tx, access.EventID, access.RubricVersion)
		if err != nil {
			return err
		}
		byID := make(map[int64]JuryCriterion, len(criteria))
		for _, c := range criteria {
			byID[c.ID] = c
		}
		if len(items) > len(criteria) || (len(items) == 0 && !approve) {
			return eventInput("scores", "Geçerli kriterler için puan girin.")
		}
		now := date.Now(tx)
		seen := make(map[int64]bool)
		for _, item := range items {
			criterion, found := byID[item.CriterionID]
			if !found {
				return sql.ErrNoRows
			}
			score, scoreText, ok := parseDecimalHundredths(item.Score)
			min, _, _ := parseDecimalHundredths(criterion.MinScore)
			max, _, _ := parseDecimalHundredths(criterion.MaxScore)
			feedback := strings.TrimSpace(item.Feedback)
			if seen[item.CriterionID] || !ok || score < min || score > max {
				return eventInput("scores", fmt.Sprintf("%s puanı %s–%s arasında olmalıdır ve bir kez girilebilir.", criterion.Label, criterion.MinScore, criterion.MaxScore))
			}
			if len([]rune(feedback)) > 4000 || strings.ContainsRune(feedback, 0) {
				return eventInput("scores", "Geri bildirim en fazla 4000 karakter olmalıdır.")
			}
			seen[item.CriterionID] = true
			if _, err := db.Exec(tx, `INSERT INTO evaluations
				(event_id, game_id, game_version_id, judge_user_id, rubric_version, criterion_id, min_score, max_score, score, feedback, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?::numeric, ?::numeric, ?::numeric, nullif(?, ''), ?)
				ON CONFLICT (judge_user_id, game_id, criterion_id) DO UPDATE SET score = EXCLUDED.score, feedback = EXCLUDED.feedback`,
				access.EventID, gameID, access.VersionID, userID, access.RubricVersion, item.CriterionID,
				criterion.MinScore, criterion.MaxScore, scoreText, feedback, now); err != nil {
				return err
			}
		}
		action := "juri_taslagi_kaydedildi"
		if approve {
			state, err := db.SelectOne[struct {
				Total       int
				HasFeedback bool
			}](tx, `SELECT count(*) AS total, coalesce(bool_or(feedback IS NOT NULL), false) AS has_feedback
				FROM evaluations WHERE event_id = ? AND game_id = ? AND rubric_version = ? AND judge_user_id = ?`,
				access.EventID, gameID, access.RubricVersion, userID)
			if err != nil {
				return err
			}
			if len(criteria) == 0 || state.Total != len(criteria) || !state.HasFeedback {
				return eventInput("scores", "Onay için her kritere puan ve en az bir yazılı geri bildirim girin.")
			}
			if _, err := db.Exec(tx, `UPDATE evaluations SET status = 'approved', approved_at = ?
				WHERE event_id = ? AND game_id = ? AND rubric_version = ? AND judge_user_id = ?`,
				now, access.EventID, gameID, access.RubricVersion, userID); err != nil {
				return err
			}
			action = "juri_degerlendirmesi_onaylandi"
		}
		return eventAudit(tx, access.EventID, gameID, action, "evaluation", nil, nil)
	})
}

func (Jam) JuryGameAsset(ctx context.Context, slug string, gameID, assetID int64) (key, mime, filename, kind string, err error) {
	access, err := resolveJuryReview(ctx, slug, gameID)
	if err != nil {
		return "", "", "", "", err
	}
	row, err := db.SelectOne[struct {
		Key, Mime, Filename, Kind string
	}](ctx, `SELECT f.storage_key AS key, f.mime_type AS mime, coalesce(a.original_filename, '') AS filename, a.asset_type AS kind
		FROM game_version_assets a JOIN files f ON f.event_id = a.event_id AND f.id = a.file_id
		WHERE a.event_id = ? AND a.game_version_id = ? AND a.id = ?`, access.EventID, access.VersionID, assetID)
	return row.Key, row.Mime, row.Filename, row.Kind, err
}
