package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type JamRank struct {
	GameID     int64   `json:"game_id"`
	Title      string  `json:"title"`
	FinalScore *string `json:"final_score"`
	Median     *string `json:"median"`
	Assigned   int     `json:"assigned"`
	Approved   int     `json:"approved"`
	Placement  *int    `json:"placement"`
}

type JamAward struct {
	GameID      int64   `json:"game_id"`
	GameSlug    string  `json:"game_slug"`
	GameTitle   string  `json:"game_title"`
	AwardKey    string  `json:"award_key"`
	Title       string  `json:"title"`
	Placement   int     `json:"placement"`
	ResultScore *string `json:"result_score,omitempty"`
}

type JamResultOverview struct {
	Event     EventSummary `json:"event"`
	Published bool         `json:"published"`
	// Yayın saati geldi, kesin hesap henüz yapılmadı.
	Finalizing       bool       `json:"finalizing"`
	ResultsPublishAt time.Time  `json:"results_publish_at"`
	CalculatedAt     *time.Time `json:"calculated_at"`
	Ranking          []JamRank  `json:"ranking"`
	Awards           []JamAward `json:"awards"`
}

func (Jam) CanManageJamResults(ctx context.Context, eventID int64) (bool, error) {
	return models.IsEventOrganizer(ctx, models.CurrentUser(ctx), eventID)
}

type jamResultSettings struct {
	Version    int
	TieRules   string
	Categories string
}

func loadJamResultSettings(ctx context.Context, eventID int64) (jamResultSettings, error) {
	return db.SelectOne[jamResultSettings](ctx, `SELECT
		coalesce(max(value::text) FILTER (WHERE setting_key = 'aktif_juri_kriter_surumu'), '0')::integer AS version,
		coalesce(max(value::text) FILTER (WHERE setting_key = 'esitlik_kurallari'), '["en_yuksek_medyan","erken_teslim"]') AS tie_rules,
		coalesce(max(value::text) FILTER (WHERE setting_key = 'odul_kategorileri'), '[]') AS categories
		FROM event_settings WHERE event_id = ?`, eventID)
}

func jamTieOrder(rules []string) string {
	var order []string
	for _, rule := range rules {
		switch rule {
		case "en_yuksek_medyan":
			order = append(order, "median DESC NULLS LAST")
		case "en_cok_onayli_juri":
			order = append(order, "approved DESC")
		case "erken_teslim":
			order = append(order, "submitted_at ASC")
		}
	}
	return strings.Join(append(order, "game_id ASC"), ", ")
}

const jamRankingSQL = `WITH selected AS (
	SELECT g.id AS game_id, g.team_id, g.event_id, gv.title, gv.submitted_at
	` + juryGamesSQL + ` WHERE g.event_id = ?
), criteria AS (
	SELECT * FROM judging_criteria WHERE event_id = ? AND rubric_version = ?
), assignments AS (
	SELECT a.event_id, a.game_id, a.judge_user_id
	FROM judge_assignments a JOIN selected g ON g.event_id = a.event_id AND g.game_id = a.game_id
	WHERE a.rubric_version = ? AND ` + eligibleJurySQL + `
), approved_scores AS (
	SELECT a.game_id, a.judge_user_id, c.criterion_key, v.score,
		(v.score - c.min_score)::numeric(50,30) / (c.max_score - c.min_score) * c.weight AS weighted
	FROM assignments a JOIN evaluations v ON v.event_id = a.event_id AND v.game_id = a.game_id
		AND v.judge_user_id = a.judge_user_id AND v.status = 'approved'
	JOIN criteria c ON c.id = v.criterion_id
), totals AS (
	SELECT game_id, judge_user_id, sum(weighted) AS total FROM approved_scores
	GROUP BY game_id, judge_user_id HAVING count(*) = (SELECT count(*) FROM criteria)
), ordered_totals AS (
	SELECT game_id, total, row_number() OVER (PARTITION BY game_id ORDER BY total) AS n,
		count(*) OVER (PARTITION BY game_id) AS size FROM totals
), summaries AS (
	SELECT game_id, round(avg(total), 4) AS final_score, count(*) AS approved,
		avg(total) FILTER (WHERE n BETWEEN (size + 1) / 2 AND (size + 2) / 2) AS median
	FROM ordered_totals GROUP BY game_id
), counts AS (
	SELECT game_id, count(*) AS assigned FROM assignments GROUP BY game_id
), complete AS (
	SELECT g.game_id, g.title, g.submitted_at, s.final_score, s.median, s.approved, a.assigned
	FROM selected g JOIN counts a USING (game_id) JOIN summaries s USING (game_id)
	WHERE s.approved = a.assigned
) `

func (Jam) CalculateResults(ctx context.Context, eventID int64) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		pending, err := resultsAwaitFinal(tx, event)
		if err != nil {
			return err
		}
		// Yayın saati geldiyse yalnız henüz kesinleşmemiş hesap yenilenebilir.
		if !pending {
			if err := verifyJamJuryOpen(tx, event); err != nil {
				return err
			}
		}
		if err := computeResults(tx, eventID); err != nil {
			return err
		}
		return eventAudit(tx, eventID, eventID, "jam_sonuclari_hesaplandi", "awards", nil, nil)
	})
}

// resultsAwaitFinal, yayın saati geçtiği hâlde son hesabı yayın saatinden önce kalan etkinlikte true
// döner. Oy ve jüri puanı yayın saatine kadar kabul edildiğinden o hesap son kayıtları içermeyebilir.
func resultsAwaitFinal(ctx context.Context, event models.Event) (bool, error) {
	if event.Status != models.EventPublished || date.Now(ctx).Before(event.ResultsPublishAt) {
		return false, nil
	}
	return db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM jam_result_snapshots
		WHERE event_id = ? AND calculated_at < ?)`, event.ID, event.ResultsPublishAt)
}

// finalizeResults (actor: arşivleyen kişi, zamanlayıcıda nil) girişler kapandıktan sonraki kesin hesabı yapar. Etkinlik satırı FOR UPDATE ile
// kilitli olmalıdır: oylar aynı satırı FOR SHARE ile tuttuğundan yarım kalan oy önce tamamlanır.
func finalizeResults(tx context.Context, event models.Event, actor *int64) error {
	pending, err := resultsAwaitFinal(tx, event)
	if err != nil || !pending {
		return err
	}
	if err := computeResults(tx, event.ID); err != nil {
		return err
	}
	return auditScoped(tx, IstekBilgisi{}, actor, &event.ID, &event.ID, "jam_sonuclari_kesinlesti", "awards", nil, nil)
}

// FinalizeDueResults zamanlayıcıdan her dakika çalışır. Bir etkinliğin hatası diğerlerini durdurmaz.
func (Jam) FinalizeDueResults(ctx context.Context) error {
	ids, err := db.Select[int64](ctx, `SELECT e.id FROM events e WHERE e.status = 'published' AND e.results_publish_at <= ?
		AND NOT (`+finalJamResultsSQL+`) ORDER BY e.id`, date.Now(ctx))
	if err != nil {
		return err
	}
	var failed []error
	for _, id := range ids {
		if err := db.Transaction(ctx, func(tx context.Context) error {
			event, err := db.SelectOne[models.Event](tx, "SELECT "+eventColumns+" FROM events WHERE id = ? FOR UPDATE", id)
			if err != nil {
				return err
			}
			return finalizeResults(tx, event, nil)
		}); err != nil {
			failed = append(failed, fmt.Errorf("etkinlik %d sonuçları kesinleştirilemedi: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

func computeResults(tx context.Context, eventID int64) error {
	settings, err := loadJamResultSettings(tx, eventID)
	if err != nil {
		return err
	}
	var rules []string
	if err := json.Unmarshal([]byte(settings.TieRules), &rules); err != nil {
		return err
	}
	var categories []JamAwardCategory
	if err := json.Unmarshal([]byte(settings.Categories), &categories); err != nil {
		return err
	}
	order := jamTieOrder(rules)
	args := []any{eventID, eventID, settings.Version, settings.Version}
	ranking, err := db.Select[JamRank](tx, jamRankingSQL+`, ranked AS (
			SELECT game_id, title, final_score::text, round(median, 4)::text AS median, assigned, approved,
				row_number() OVER (ORDER BY final_score DESC, `+order+`) AS placement
			FROM complete
		)
		SELECT * FROM ranked UNION ALL
		SELECT g.game_id, g.title, NULL, NULL, coalesce(a.assigned, 0), coalesce(s.approved, 0), NULL
		FROM selected g LEFT JOIN ranked r USING (game_id)
		LEFT JOIN counts a USING (game_id) LEFT JOIN summaries s USING (game_id)
		WHERE r.game_id IS NULL ORDER BY placement NULLS LAST, game_id`, args...)
	if err != nil {
		return err
	}
	now := date.Now(tx)
	if _, err := db.Exec(tx, `DELETE FROM awards WHERE event_id = ?`, eventID); err != nil {
		return err
	}
	for _, category := range categories {
		if err := saveJamAwards(tx, eventID, category, order, args, now); err != nil {
			return err
		}
	}
	data, err := json.Marshal(append([]JamRank{}, ranking...))
	if err != nil {
		return err
	}
	if _, err := db.Exec(tx, `INSERT INTO jam_result_snapshots (event_id, rubric_version, ranking, calculated_at)
			VALUES (?, ?, ?::jsonb, ?) ON CONFLICT (event_id) DO UPDATE SET rubric_version = EXCLUDED.rubric_version,
			ranking = EXCLUDED.ranking, calculated_at = EXCLUDED.calculated_at`, eventID, settings.Version, string(data), now); err != nil {
		return err
	}
	return nil
}

func saveJamAwards(tx context.Context, eventID int64, category JamAwardCategory, order string, rankArgs []any, now time.Time) error {
	const insert = `INSERT INTO awards (event_id, game_id, award_key, title, placement, result_score, awarded_at)
		SELECT ?, game_id, ?, ?, placement, score, ? FROM winners WHERE placement <= ?`
	if category.Source == "halk_oyu" {
		_, err := db.Exec(tx, `WITH winners AS (
			SELECT g.id AS game_id, count(*) AS score,
				row_number() OVER (ORDER BY count(*) DESC, gv.submitted_at, g.id) AS placement
			`+juryGamesSQL+` JOIN public_votes v ON v.event_id = g.event_id AND v.game_id = g.id
			WHERE g.event_id = ? AND g.status = 'published' GROUP BY g.id, gv.submitted_at
		) `+insert, eventID, eventID, category.Key, category.Title, now, category.Count)
		return err
	}
	query := jamRankingSQL
	args := append([]any{}, rankArgs...)
	if criterion, ok := strings.CutPrefix(category.Source, "kriter:"); ok {
		exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM judging_criteria
			WHERE event_id = ? AND rubric_version = ? AND criterion_key = ?)`, eventID, rankArgs[2], criterion)
		if err != nil {
			return err
		}
		if !exists {
			return eventInput("results", fmt.Sprintf("Ödül kategorisinin kriteri etkin sürümde yok: %s", criterion))
		}
		query += `, criterion_means AS (
			SELECT game_id, avg(score) AS score FROM approved_scores WHERE criterion_key = ? GROUP BY game_id
		), winners AS (
			SELECT game_id, round(score, 4) AS score,
				row_number() OVER (ORDER BY score DESC, ` + order + `) AS placement
			FROM complete JOIN criterion_means USING (game_id)
		) `
		args = append(args, criterion)
	} else {
		query += `, winners AS (
			SELECT game_id, final_score AS score,
				row_number() OVER (ORDER BY final_score DESC, ` + order + `) AS placement FROM complete
		) `
	}
	_, err := db.Exec(tx, query+insert, append(args, eventID, category.Key, category.Title, now, category.Count)...)
	return err
}

func (Jam) ResultOverview(ctx context.Context, eventID int64) (JamResultOverview, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return JamResultOverview{}, sql.ErrNoRows
	}
	if !user.IsSystemAdmin {
		if _, err := requireEventOrganizer(ctx, eventID); err != nil {
			return JamResultOverview{}, err
		}
	}
	var page JamResultOverview
	err := db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, eventID); err != nil {
			return err
		}
		var err error
		page, err = readJamResultOverview(tx, eventID)
		return err
	})
	return page, err
}

func readJamResultOverview(ctx context.Context, eventID int64) (JamResultOverview, error) {
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return JamResultOverview{}, err
	}
	state, err := db.SelectOne[struct {
		ResultsPublishAt time.Time
		CalculatedAt     *time.Time
		Ranking          string
		Final            bool
	}](ctx, `SELECT `+finalJamResultsSQL+` AS final, e.results_publish_at, s.calculated_at, coalesce(s.ranking::text, '[]') AS ranking
		FROM events e LEFT JOIN jam_result_snapshots s ON s.event_id = e.id WHERE e.id = ?`, eventID)
	if err != nil {
		return JamResultOverview{}, err
	}
	var ranking []JamRank
	if err := json.Unmarshal([]byte(state.Ranking), &ranking); err != nil {
		return JamResultOverview{}, err
	}
	awards, err := db.Select[JamAward](ctx, `SELECT a.game_id, g.slug AS game_slug, gv.title AS game_title,
		a.award_key, a.title, a.placement, a.result_score::text FROM awards a
		JOIN games g ON g.event_id = a.event_id AND g.id = a.game_id
		JOIN game_versions gv ON gv.event_id = g.event_id AND gv.game_id = g.id AND gv.is_jury_submission
		WHERE a.event_id = ? ORDER BY a.award_key, a.placement`, eventID)
	due := !date.Now(ctx).Before(state.ResultsPublishAt)
	return JamResultOverview{Event: event, ResultsPublishAt: state.ResultsPublishAt, CalculatedAt: state.CalculatedAt,
		Published: due && state.Final, Finalizing: due && !state.Final, Ranking: ranking, Awards: append([]JamAward{}, awards...)}, err
}

type JamPublicGameResult struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type JamPublicResults struct {
	Event  EventSummary          `json:"event"`
	Awards []JamAward            `json:"awards"`
	Games  []JamPublicGameResult `json:"games"`
	Covers map[string]string     `json:"covers"`
}

// finalJamResultsSQL: hesap yayın saatinden sonra yenilenmişse (ya da hiç hesap yoksa) sonuç kesindir.
// Arşivde ödüller dondurulmuştur.
const finalJamResultsSQL = `(e.status = 'archived' OR NOT EXISTS (SELECT 1 FROM jam_result_snapshots rs
	WHERE rs.event_id = e.id AND rs.calculated_at < e.results_publish_at))`

const publishedJamResultsSQL = `e.status IN ('published', 'archived') AND e.visibility = 'public' AND e.results_publish_at <= ?
	AND ` + finalJamResultsSQL

// PublicJamLinksView etkinlik sayfasında bu kişiye gösterilecek bağlantıları belirtir.
type PublicJamLinksView struct {
	Results bool `json:"results"`
	Jury    bool `json:"jury"`
	Albums  bool `json:"albums"`
	Camp    bool `json:"camp"`
	Applied bool `json:"applied"`
}

func (Jam) PublicJamLinks(ctx context.Context, slug string) (PublicJamLinksView, error) {
	var userID int64
	if user := models.CurrentUser(ctx); user != nil {
		userID = user.ID
	}
	return db.SelectOne[PublicJamLinksView](ctx, `SELECT (`+publishedJamResultsSQL+`) AS results, EXISTS (
		SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = e.id AND m.user_id = ? AND m.role = 'judge' AND m.revoked_at IS NULL AND u.is_active
	) AS jury, EXISTS (
		SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = e.id AND m.user_id = ? AND m.revoked_at IS NULL AND u.is_active
			AND m.role IN ('organizer', 'instructor', 'assistant_instructor', 'participant')
	) AS camp, EXISTS (
		SELECT 1 FROM applications a JOIN students s ON s.id = a.student_id
		WHERE a.event_id = e.id AND s.user_id = ? AND a.status = 'submitted'
	) AS applied, EXISTS (SELECT 1 FROM media_albums al WHERE al.event_id = e.id) AS albums
	FROM events e WHERE e.slug = ?`, date.Now(ctx), userID, userID, userID, slug)
}

func (Jam) PublicResults(ctx context.Context, slug string) (JamPublicResults, error) {
	now := date.Now(ctx)
	event, err := db.SelectOne[EventSummary](ctx, `SELECT e.id, e.slug, e.name, e.event_year, e.status FROM events e
		WHERE e.slug = ? AND `+publishedJamResultsSQL, slug, now)
	if err != nil {
		return JamPublicResults{}, err
	}
	awards, err := db.Select[JamAward](ctx, `SELECT a.game_id, g.slug AS game_slug, gv.title AS game_title,
		a.award_key, a.title, a.placement `+juryGamesSQL+`
		JOIN events e ON e.id = g.event_id JOIN awards a ON a.event_id = g.event_id AND a.game_id = g.id
		WHERE e.id = ? AND g.status = 'published' AND `+publishedJamResultsSQL+` ORDER BY a.award_key, a.placement`, event.ID, now)
	if err != nil {
		return JamPublicResults{}, err
	}
	games, err := db.Select[JamPublicGameResult](ctx, `SELECT g.slug, gv.title `+juryGamesSQL+`
		JOIN events e ON e.id = g.event_id WHERE e.id = ? AND g.status = 'published' AND `+publishedJamResultsSQL+
		` ORDER BY gv.title, g.id`, event.ID, now)
	if err != nil {
		return JamPublicResults{}, err
	}
	covers, err := publicGameCovers(ctx, event.ID)
	return JamPublicResults{Event: event, Awards: append([]JamAward{}, awards...),
		Games: append([]JamPublicGameResult{}, games...), Covers: covers}, err
}

// publicGameCovers yayınlanmış oyunların kapak adreslerini oyun adresine göre verir.
// Koşullar PublicGameAssetFile ile aynıdır: ziyaretçinin açamayacağı bir kapağa bağlantı verilmez.
func publicGameCovers(ctx context.Context, eventID int64) (map[string]string, error) {
	rows, err := db.Select[struct {
		EventSlug string
		GameSlug  string
		AssetID   int64
	}](ctx, `SELECT e.slug AS event_slug, g.slug AS game_slug, min(a.id) AS asset_id `+juryGamesSQL+`
		JOIN events e ON e.id = g.event_id
		JOIN game_version_assets a ON a.event_id = gv.event_id AND a.game_version_id = gv.id AND a.asset_type = ?
		WHERE e.id = ? AND g.status = 'published' AND e.status IN ('published', 'archived') AND e.visibility = 'public'
		GROUP BY e.slug, g.slug`, models.GameAssetCover, eventID)
	if err != nil {
		return nil, err
	}
	covers := make(map[string]string, len(rows))
	for _, row := range rows {
		covers[row.GameSlug] = fmt.Sprintf("/etkinlikler/%s/oyunlar/%s/dosyalar/%d", row.EventSlug, row.GameSlug, row.AssetID)
	}
	return covers, nil
}

type JamTeamFeedback struct {
	Criterion string `json:"criterion"`
	Feedback  string `json:"feedback"`
}

func (Jam) TeamJuryFeedback(ctx context.Context, slug string, teamID int64) ([]JamTeamFeedback, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}
	rows, err := db.Select[JamTeamFeedback](ctx, `SELECT c.label AS criterion, v.feedback
		FROM events e JOIN games g ON g.event_id = e.id
		JOIN evaluations v ON v.event_id = e.id AND v.game_id = g.id
		JOIN judging_criteria c ON c.id = v.criterion_id
		JOIN judge_assignments a ON a.event_id = v.event_id AND a.game_id = v.game_id
			AND a.judge_user_id = v.judge_user_id AND a.rubric_version = v.rubric_version
		WHERE e.slug = ? AND g.team_id = ? AND e.status IN ('published', 'archived') AND e.results_publish_at <= ?
			AND v.status = 'approved' AND v.feedback IS NOT NULL
			AND `+eligibleJurySQL+`
			AND EXISTS (SELECT 1 FROM team_members tm
				WHERE tm.event_id = e.id AND tm.team_id = g.team_id AND tm.user_id = ? AND tm.left_at IS NULL)
		ORDER BY c.id, v.feedback`, slug, teamID, date.Now(ctx), user.ID)
	return append([]JamTeamFeedback{}, rows...), err
}
