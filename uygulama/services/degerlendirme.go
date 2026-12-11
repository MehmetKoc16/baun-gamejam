package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"

	"app/models"
)

type Degerlendirme struct{}

var (
	criterionKeyFormat = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)
	githubUserFormat   = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)
	reservedGitHubPath = []string{
		"about", "collections", "contact", "explore", "features", "issues",
		"login", "marketplace", "new", "notifications", "orgs", "pricing",
		"pulls", "search", "security", "settings", "signup", "sponsors",
		"topics", "trending",
	}
)

type CriterionInput struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	MaxScore string `json:"max_score"`
	Weight   string `json:"weight"`
}

type EvaluationCriterion struct {
	ID            int64  `json:"id"`
	EventID       int64  `json:"event_id"`
	RubricVersion int    `json:"rubric_version"`
	Key           string `json:"key"`
	Label         string `json:"label"`
	MaxScore      string `json:"max_score"`
	Weight        string `json:"weight"`
}

type RubricVersionGroup struct {
	RubricVersion int                   `json:"rubric_version"`
	IsActive      bool                  `json:"is_active"`
	Criteria      []EvaluationCriterion `json:"criteria"`
}

type ScoreInput struct {
	CriterionID int64  `json:"criterion_id"`
	Score       string `json:"score"`
}

type OrganizerScoreView struct {
	ID          int64     `json:"id"`
	CriterionID int64     `json:"criterion_id"`
	Score       string    `json:"score"`
	MaxScore    string    `json:"max_score"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ApplicationNoteView struct {
	ID              int64     `json:"id"`
	OrganizerUserID int64     `json:"organizer_user_id"`
	AuthorName      string    `json:"author_name"`
	IsMine          bool      `json:"is_mine"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"created_at"`
}

type GitHubProfileView struct {
	ApplicationID int64     `json:"application_id"`
	Username      string    `json:"username"`
	PublicRepos   int       `json:"public_repos"`
	Followers     int       `json:"followers"`
	FetchedAt     time.Time `json:"fetched_at"`
	Status        string    `json:"status"`
}

func requireEventOrganizer(ctx context.Context, eventID int64) (models.User, error) {
	user := models.CurrentUser(ctx)
	if err := auth.Authorize(ctx, models.EventOrganizerOnly(eventID)); err != nil {
		return models.User{}, err
	}
	return *user, nil
}

func lockEventForOrganizer(ctx context.Context, eventID int64) (models.Event, models.User, error) {
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ? FOR UPDATE", eventID)
	if err != nil {
		return event, models.User{}, err
	}
	user, err := requireEventOrganizer(ctx, eventID)
	if err != nil {
		return event, models.User{}, err
	}
	return event, user, nil
}

// parseDecimalHundredths negatif olmayan ve en fazla iki ondalık haneli sayıyı yüzdelik tam sayıya çevirir.
func parseDecimalHundredths(raw string) (int64, string, bool) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return 0, "", false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, "", false
	}
	intPartStr := parts[0]
	if intPartStr == "" {
		return 0, "", false
	}
	for i := 0; i < len(intPartStr); i++ {
		if intPartStr[i] < '0' || intPartStr[i] > '9' {
			return 0, "", false
		}
	}
	intPart, err := strconv.ParseInt(intPartStr, 10, 64)
	if err != nil || intPart < 0 || intPart > 999999 {
		return 0, "", false
	}
	var fracPart int64
	if len(parts) == 2 {
		fracStr := parts[1]
		if len(fracStr) == 0 || len(fracStr) > 2 {
			return 0, "", false
		}
		for i := 0; i < len(fracStr); i++ {
			if fracStr[i] < '0' || fracStr[i] > '9' {
				return 0, "", false
			}
		}
		if len(fracStr) == 1 {
			fracStr += "0"
		}
		fracPart, err = strconv.ParseInt(fracStr, 10, 64)
		if err != nil {
			return 0, "", false
		}
	}
	total := intPart*100 + fracPart
	return total, fmt.Sprintf("%d.%02d", total/100, total%100), true
}

func activeRubricVersion(ctx context.Context, eventID int64) (int, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'aktif_kriter_surumu'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var ver int
	if err := json.Unmarshal([]byte(raw), &ver); err != nil || ver <= 0 {
		return 0, nil
	}
	return ver, nil
}

func notesSharedSetting(ctx context.Context, eventID int64) (bool, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'notlar_paylasimli'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var shared bool
	if err := json.Unmarshal([]byte(raw), &shared); err != nil {
		return false, nil
	}
	return shared, nil
}

func priorityClassesSetting(ctx context.Context, eventID int64) ([]int, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'oncelikli_siniflar'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return []int{2, 3}, nil
	}
	if err != nil {
		return nil, err
	}
	var classes []int
	if err := json.Unmarshal([]byte(raw), &classes); err != nil {
		return []int{2, 3}, nil
	}
	return classes, nil
}

func priorityOrderSetting(ctx context.Context, eventID int64) ([]string, error) {
	defaults := []string{"onceki_ret", "oncelikli_sinif", "puan"}
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'oncelik_sirasi'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return defaults, nil
	}
	if err != nil {
		return nil, err
	}
	var order []string
	if err := json.Unmarshal([]byte(raw), &order); err != nil || len(order) == 0 {
		return defaults, nil
	}
	return order, nil
}

func waitlistLimitSetting(ctx context.Context, eventID int64) (int, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'yedek_sayisi'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return 5, nil
	}
	if err != nil {
		return 0, err
	}
	var count int
	if err := json.Unmarshal([]byte(raw), &count); err != nil || count < 0 {
		return 5, nil
	}
	return count, nil
}

func (Degerlendirme) CriteriaVersions(ctx context.Context, eventID int64) (models.Event, []RubricVersionGroup, int, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return models.Event{}, nil, 0, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return event, nil, 0, err
	}
	activeVer, err := activeRubricVersion(ctx, eventID)
	if err != nil {
		return event, nil, 0, err
	}
	rows, err := db.Select[EvaluationCriterion](ctx, `SELECT id, event_id, rubric_version, criterion_key AS key,
		label, max_score::text AS max_score, weight::text AS weight
		FROM evaluation_criteria WHERE event_id = ?
		ORDER BY rubric_version DESC, id ASC`, eventID)
	if err != nil {
		return event, nil, activeVer, err
	}
	var groups []RubricVersionGroup
	for _, row := range rows {
		if len(groups) == 0 || groups[len(groups)-1].RubricVersion != row.RubricVersion {
			groups = append(groups, RubricVersionGroup{
				RubricVersion: row.RubricVersion,
				IsActive:      row.RubricVersion == activeVer,
			})
		}
		groups[len(groups)-1].Criteria = append(groups[len(groups)-1].Criteria, row)
	}
	return event, groups, activeVer, nil
}

type cleanCriterion struct {
	key      string
	label    string
	maxScore string
	weight   string
}

func validateCriteriaInput(items []CriterionInput) ([]cleanCriterion, error) {
	if len(items) == 0 {
		return nil, eventInput("criteria", "En az bir değerlendirme kriteri tanımlanmalıdır.")
	}
	if len(items) > 30 {
		return nil, eventInput("criteria", "Bir sürümde en fazla 30 kriter bulunabilir.")
	}
	seen := make(map[string]bool, len(items))
	clean := make([]cleanCriterion, 0, len(items))
	var weightSum int64
	for i, item := range items {
		key := strings.ToLower(strings.TrimSpace(item.Key))
		if !criterionKeyFormat.MatchString(key) {
			return nil, eventInput(fmt.Sprintf("criteria.%d.key", i), "Kriter anahtarı küçük harf, rakam ve alt çizgiden oluşmalıdır.")
		}
		if seen[key] {
			return nil, eventInput(fmt.Sprintf("criteria.%d.key", i), "Aynı kriter anahtarı bir sürümde tekrarlanamaz.")
		}
		seen[key] = true

		label := strings.TrimSpace(item.Label)
		if label == "" || len([]rune(label)) > 150 {
			return nil, eventInput(fmt.Sprintf("criteria.%d.label", i), "Kriter etiketi 1 ile 150 karakter arasında olmalıdır.")
		}

		maxCents, maxFmt, ok := parseDecimalHundredths(item.MaxScore)
		if !ok || maxCents <= 0 {
			return nil, eventInput(fmt.Sprintf("criteria.%d.max_score", i), "Azami puan 0'dan büyük olmalıdır.")
		}

		weightCents, weightFmt, ok := parseDecimalHundredths(item.Weight)
		if !ok || weightCents <= 0 || weightCents > 10000 {
			return nil, eventInput(fmt.Sprintf("criteria.%d.weight", i), "Kriter ağırlığı 0'dan büyük ve en fazla 100 olmalıdır.")
		}
		weightSum += weightCents

		clean = append(clean, cleanCriterion{
			key:      key,
			label:    label,
			maxScore: maxFmt,
			weight:   weightFmt,
		})
	}
	if weightSum != 10000 {
		return nil, eventInput("criteria", "Kriter ağırlıklarının toplamı tam olarak 100 olmalıdır.")
	}
	return clean, nil
}

func (Degerlendirme) PublishCriteria(ctx context.Context, eventID int64, items []CriterionInput) (int, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return 0, err
	}
	clean, err := validateCriteriaInput(items)
	if err != nil {
		return 0, err
	}
	var newVersion int
	err = db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlik değiştirilemez.")
		}
		nextVer, err := db.SelectOne[int](tx, `SELECT coalesce(max(rubric_version), 0) + 1
			FROM evaluation_criteria WHERE event_id = ?`, eventID)
		if err != nil {
			return err
		}
		for _, c := range clean {
			if _, err := db.Exec(tx, `INSERT INTO evaluation_criteria
				(event_id, rubric_version, criterion_key, label, max_score, weight)
				VALUES (?, ?, ?, ?, CAST(? AS numeric(8,2)), CAST(? AS numeric(5,2)))`,
				eventID, nextVer, c.key, c.label, c.maxScore, c.weight); err != nil {
				return err
			}
		}
		exactSum, err := db.SelectOne[bool](tx, `SELECT coalesce(sum(weight), 0) = 100::numeric
			FROM evaluation_criteria WHERE event_id = ? AND rubric_version = ?`, eventID, nextVer)
		if err != nil {
			return err
		}
		if !exactSum {
			return eventInput("criteria", "Kriter ağırlıklarının toplamı tam olarak 100 olmalıdır.")
		}
		if _, err := db.Exec(tx, `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
			VALUES (?, 'aktif_kriter_surumu', CAST(? AS jsonb), ?)
			ON CONFLICT (event_id, setting_key)
			DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at`,
			eventID, strconv.Itoa(nextVer), date.Now(tx)); err != nil {
			return err
		}
		newVersion = nextVer
		return eventAudit(tx, eventID, eventID, "kriter_surumu_yayinlandi", "evaluation_criteria",
			nil, &AuditState{RubricVersion: &nextVer})
	})
	return newVersion, err
}

func (Degerlendirme) SaveScores(ctx context.Context, eventID, applicationID int64, items []ScoreInput) error {
	if len(items) == 0 {
		return eventInput("scores", "En az bir puan değeri girilmelidir.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		evStatus, err := db.SelectOne[string](tx, `SELECT status FROM events WHERE id = ?`, eventID)
		if err != nil {
			return err
		}
		if evStatus == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte puanlama yapılamaz.")
		}
		appExists, err := db.Table("applications").Where("id", "=", applicationID).Where("event_id", "=", eventID).Exists(tx)
		if err != nil {
			return err
		}
		if !appExists {
			return sql.ErrNoRows
		}
		activeVer, err := activeRubricVersion(tx, eventID)
		if err != nil {
			return err
		}
		if activeVer <= 0 {
			return eventInput("scores", "Etkinlik için aktif değerlendirme kriteri tanımlanmamış.")
		}
		criteria, err := db.Select[EvaluationCriterion](tx, `SELECT id, event_id, rubric_version,
			criterion_key AS key, label, max_score::text AS max_score, weight::text AS weight
			FROM evaluation_criteria WHERE event_id = ? AND rubric_version = ?`, eventID, activeVer)
		if err != nil {
			return err
		}
		byID := make(map[int64]EvaluationCriterion, len(criteria))
		for _, c := range criteria {
			byID[c.ID] = c
		}
		now := date.Now(tx)
		for _, item := range items {
			crit, ok := byID[item.CriterionID]
			if !ok {
				return eventInput("scores", "Seçilen kriter aktif değerlendirme sürümüne ait değil.")
			}
			maxCents, _, okMax := parseDecimalHundredths(crit.MaxScore)
			scoreCents, scoreFmt, okScore := parseDecimalHundredths(item.Score)
			if !okMax || !okScore || scoreCents < 0 || scoreCents > maxCents {
				return eventInput("score", fmt.Sprintf("%s puanı 0 ile %s arasında olmalıdır.", crit.Label, crit.MaxScore))
			}
			if _, err := db.Exec(tx, `INSERT INTO application_scores
				(event_id, application_id, organizer_user_id, criterion_id, max_score, score, updated_at)
				VALUES (?, ?, ?, ?, CAST(? AS numeric(8,2)), CAST(? AS numeric(8,2)), ?)
				ON CONFLICT (application_id, organizer_user_id, criterion_id)
				DO UPDATE SET score = EXCLUDED.score, updated_at = EXCLUDED.updated_at`,
				eventID, applicationID, user.ID, crit.ID, crit.MaxScore, scoreFmt, now); err != nil {
				return err
			}
			critID := crit.ID
			if err := eventAudit(tx, eventID, applicationID, "basvuru_puanlandi", "application_score",
				nil, &AuditState{CriterionID: &critID}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (Degerlendirme) UpdateOwnScore(ctx context.Context, eventID, applicationID, scoreID int64, rawScore string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			ID          int64
			CriterionID int64
			MaxScore    string
		}](tx, `SELECT id, criterion_id, max_score::text AS max_score
			FROM application_scores
			WHERE id = ? AND event_id = ? AND application_id = ? AND organizer_user_id = ?`,
			scoreID, eventID, applicationID, user.ID)
		if err != nil {
			return err
		}
		maxCents, _, okMax := parseDecimalHundredths(row.MaxScore)
		scoreCents, scoreFmt, okScore := parseDecimalHundredths(rawScore)
		if !okMax || !okScore || scoreCents < 0 || scoreCents > maxCents {
			return eventInput("score", fmt.Sprintf("Puan 0 ile %s arasında olmalıdır.", row.MaxScore))
		}
		if _, err := db.Exec(tx, `UPDATE application_scores SET score = CAST(? AS numeric(8,2)), updated_at = ?
			WHERE id = ? AND organizer_user_id = ?`, scoreFmt, date.Now(tx), row.ID, user.ID); err != nil {
			return err
		}
		critID := row.CriterionID
		return eventAudit(tx, eventID, applicationID, "basvuru_puanlandi", "application_score",
			nil, &AuditState{CriterionID: &critID})
	})
}

func (Degerlendirme) AddNote(ctx context.Context, eventID, applicationID int64, body string) error {
	clean := strings.TrimSpace(body)
	if clean == "" || len([]rune(clean)) > 4000 {
		return eventInput("body", "Not 1 ile 4000 karakter arasında olmalıdır.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		evStatus, err := db.SelectOne[string](tx, `SELECT status FROM events WHERE id = ?`, eventID)
		if err != nil {
			return err
		}
		if evStatus == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte not eklenemez.")
		}
		appExists, err := db.Table("applications").Where("id", "=", applicationID).Where("event_id", "=", eventID).Exists(tx)
		if err != nil {
			return err
		}
		if !appExists {
			return sql.ErrNoRows
		}
		if _, err := db.Exec(tx, `INSERT INTO application_notes
			(event_id, application_id, organizer_user_id, body, created_at)
			VALUES (?, ?, ?, ?, ?)`, eventID, applicationID, user.ID, clean, date.Now(tx)); err != nil {
			return err
		}
		return eventAudit(tx, eventID, applicationID, "basvuru_notu_eklendi", "application_note", nil, nil)
	})
}

// ExtractGitHubUsername https://github.com/<ad> veya <ad> değerinden geçerli GitHub kullanıcı adını ayıklar.
func ExtractGitHubUsername(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	if strings.Contains(s, "://") || strings.HasPrefix(strings.ToLower(s), "github.com/") || strings.HasPrefix(strings.ToLower(s), "www.github.com/") {
		if !strings.Contains(s, "://") {
			s = "https://" + s
		}
		u, err := url.Parse(s)
		if err != nil {
			return "", false
		}
		host := strings.ToLower(u.Hostname())
		if host != "github.com" && host != "www.github.com" {
			return "", false
		}
		trimmed := strings.Trim(u.Path, "/")
		if trimmed == "" {
			return "", false
		}
		s = strings.SplitN(trimmed, "/", 2)[0]
	}
	s = strings.TrimPrefix(s, "@")
	if strings.Contains(s, "--") || !githubUserFormat.MatchString(s) {
		return "", false
	}
	if slices.Contains(reservedGitHubPath, strings.ToLower(s)) {
		return "", false
	}
	return s, true
}

func (Degerlendirme) FetchGitHubProfile(ctx context.Context, eventID, applicationID int64) error {
	rawVal, err := db.SelectOne[string](ctx, `SELECT ans.value::text
		FROM application_answers ans
		JOIN application_form_fields f ON f.id = ans.field_id
		JOIN applications a ON a.id = ans.application_id
		WHERE a.id = ? AND a.event_id = ? AND f.field_key = 'github'`, applicationID, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var rawStr string
	if err := json.Unmarshal([]byte(rawVal), &rawStr); err != nil {
		return nil
	}
	username, ok := ExtractGitHubUsername(rawStr)
	if !ok {
		return nil
	}

	req := httpclient.Timeout(3*time.Second).
		Accept("application/vnd.github+json").
		Header("User-Agent", "BAUN-GameJam-Platform/1.0").
		URLParameters("username", username)
	if token := From(ctx).GitHubToken; token != "" {
		req = req.Token(token)
	}

	status := models.GitHubStatusUnavailable
	publicRepos := 0
	followers := 0

	res, reqErr := req.Get(ctx, "https://api.github.com/users/{username}")
	if reqErr == nil {
		switch {
		case res.Status == http.StatusNotFound:
			status = models.GitHubStatusNotFound
		case res.Successful():
			var payload struct {
				PublicRepos int `json:"public_repos"`
				Followers   int `json:"followers"`
			}
			if decErr := json.Unmarshal(res.Body, &payload); decErr == nil && payload.PublicRepos >= 0 && payload.Followers >= 0 {
				status = models.GitHubStatusOK
				publicRepos = payload.PublicRepos
				followers = payload.Followers
			}
		default:
			// 403/429/5xx durumlarında sistem çalışmaya devam eder, durum unavailable kaydedilir.
			status = models.GitHubStatusUnavailable
		}
	}

	_, err = db.Exec(ctx, `INSERT INTO github_profiles
		(application_id, event_id, username, public_repos, followers, fetched_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (application_id) DO UPDATE SET
			username = EXCLUDED.username,
			public_repos = EXCLUDED.public_repos,
			followers = EXCLUDED.followers,
			fetched_at = EXCLUDED.fetched_at,
			status = EXCLUDED.status`,
		applicationID, eventID, username, publicRepos, followers, date.Now(ctx), status)
	return err
}
