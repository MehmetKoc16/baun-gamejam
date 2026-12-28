package services

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const (
	ApplicationSortRank  = "oncelik"
	ApplicationSortScore = "puan"
	ApplicationSortName  = "ad"
	ApplicationSortDate  = "tarih"
	ApplicationSortClass = "sinif"

	SortDirAsc  = "artan"
	SortDirDesc = "azalan"
)

type ApplicationPagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
	From       int `json:"from"`
	To         int `json:"to"`
}

type ApplicationFilter struct {
	Category string
	Status   string
	Class    int
	Decision string
	MinScore string
	MaxScore string
	Search   string
	Sort     string
	Dir      string
	Page     int
}

func (f ApplicationFilter) HasFilters() bool {
	return f.Status != "" || f.Class > 0 || f.Decision != "" || f.MinScore != "" || f.MaxScore != "" || f.Search != ""
}

func NormalizeApplicationSort(sortBy, dir string) (string, string) {
	switch sortBy {
	case ApplicationSortScore, ApplicationSortName, ApplicationSortDate, ApplicationSortClass:
	default:
		sortBy = ApplicationSortRank
	}
	switch {
	case dir == SortDirAsc || dir == SortDirDesc:
	case sortBy == ApplicationSortRank || sortBy == ApplicationSortName:
		dir = SortDirAsc
	default:
		dir = SortDirDesc
	}
	return sortBy, dir
}

func NormalizeApplicationPage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

type RankedApplication struct {
	Rank               int        `json:"rank"`
	ID                 int64      `json:"id"`
	StudentID          int64      `json:"-"`
	FullName           string     `json:"full_name"`
	StudentNumber      string     `json:"student_number"`
	Category           string     `json:"category"`
	Status             string     `json:"status"`
	FacultyName        string     `json:"faculty_name"`
	DepartmentName     string     `json:"department_name"`
	ClassYear          int        `json:"class_year"`
	GradeAverage       string     `json:"grade_average"`
	SubmittedAt        *time.Time `json:"submitted_at"`
	HasScore           bool       `json:"has_score"`
	TotalScore         string     `json:"total_score"`
	ScoreHundredths    int64      `json:"-"`
	ScorerCount        int        `json:"scorer_count"`
	PreviouslyRejected bool       `json:"previously_rejected"`
	PriorityClass      bool       `json:"priority_class"`
	PriorityScore      int        `json:"priority_score"`
	CurrentOutcome     string     `json:"current_outcome"`
	WaitlistPosition   *int       `json:"waitlist_position"`
	GitHubStatus       string     `json:"github_status"`
	GitHubRepos        *int       `json:"github_repos"`
}

type DecisionHistoryItem struct {
	ID               int64     `json:"id"`
	OrganizerUserID  int64     `json:"organizer_user_id"`
	OrganizerName    string    `json:"organizer_name"`
	Outcome          string    `json:"outcome"`
	Reason           string    `json:"reason"`
	WaitlistPosition *int      `json:"waitlist_position"`
	DecidedAt        time.Time `json:"decided_at"`
}

type ApplicationEvaluation struct {
	IsOrganizer        bool                  `json:"is_organizer"`
	ActiveRubric       int                   `json:"active_rubric"`
	Criteria           []EvaluationCriterion `json:"criteria"`
	OwnScores          []OrganizerScoreView  `json:"own_scores"`
	HasScore           bool                  `json:"has_score"`
	TotalScore         string                `json:"total_score"`
	ScorerCount        int                   `json:"scorer_count"`
	PreviouslyRejected bool                  `json:"previously_rejected"`
	PriorityClass      bool                  `json:"priority_class"`
	NotesShared        bool                  `json:"notes_shared"`
	Notes              []ApplicationNoteView `json:"notes"`
	GitHub             *GitHubProfileView    `json:"github"`
	GitHubUsername     string                `json:"github_username"`
	Decisions          []DecisionHistoryItem `json:"decisions"`
	CurrentOutcome     string                `json:"current_outcome"`
	WaitlistPosition   *int                  `json:"waitlist_position"`
	SelectionOpen      bool                  `json:"selection_open"`
	DataPurged         bool                  `json:"data_purged"`
}

type ProposalItem struct {
	Rank               int    `json:"rank"`
	ApplicationID      int64  `json:"application_id"`
	FullName           string `json:"full_name"`
	Category           string `json:"category"`
	ClassYear          int    `json:"class_year"`
	HasScore           bool   `json:"has_score"`
	TotalScore         string `json:"total_score"`
	PreviouslyRejected bool   `json:"previously_rejected"`
	PriorityClass      bool   `json:"priority_class"`
	ProposedOutcome    string `json:"proposed_outcome"`
	WaitlistPosition   *int   `json:"waitlist_position"`
	CurrentOutcome     string `json:"current_outcome"`
}

type CategoryProposal struct {
	Category string         `json:"category"`
	Capacity int32          `json:"capacity"`
	Items    []ProposalItem `json:"items"`
}

type SelectionProposal struct {
	Event         models.Event       `json:"event"`
	ActiveRubric  int                `json:"active_rubric"`
	WaitlistLimit int                `json:"waitlist_limit"`
	PriorityOrder []string           `json:"priority_order"`
	SelectionOpen bool               `json:"selection_open"`
	Categories    []CategoryProposal `json:"categories"`
}

func selectionWindowOpen(ctx context.Context, event models.Event) bool {
	if event.Status == models.EventArchived {
		return false
	}
	now := date.Now(ctx)
	return !now.Before(event.ApplicationClosesAt) && now.Before(event.ResultsPublishAt)
}

func checkSelectionWindow(ctx context.Context, event models.Event) error {
	if event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte seçim kararı verilemez.")
	}
	now := date.Now(ctx)
	if now.Before(event.ApplicationClosesAt) {
		return eventInput("window", "Seçim işlemi başvuru penceresi kapandıktan sonra yapılabilir.")
	}
	if !now.Before(event.ResultsPublishAt) {
		return eventInput("window", "Sonuçlar yayınlandıktan sonra seçim kararı değiştirilemez.")
	}
	return nil
}

func loadPreviouslyRejectedStudents(ctx context.Context, event models.Event) (map[int64]bool, error) {
	ids, err := db.Select[int64](ctx, `SELECT DISTINCT prev_app.student_id
		FROM applications prev_app
		JOIN events prev_ev ON prev_ev.id = prev_app.event_id
		JOIN LATERAL (
			SELECT sd.outcome
			FROM selection_decisions sd
			WHERE sd.application_id = prev_app.id
			ORDER BY sd.decided_at DESC, sd.id DESC
			LIMIT 1
		) latest ON true
		WHERE prev_app.event_id <> ?
		  AND prev_ev.results_publish_at < ?
		  AND latest.outcome = 'rejected'
		  AND prev_app.student_id IN (SELECT student_id FROM applications WHERE event_id = ?)`,
		event.ID, event.ApplicationOpensAt, event.ID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

type appScoreSummary struct {
	ApplicationID int64
	TotalScore    string
	ScorerCount   int
}

func loadEventScoreSummaries(ctx context.Context, eventID int64, rubricVersion int) (map[int64]appScoreSummary, error) {
	out := make(map[int64]appScoreSummary)
	if rubricVersion <= 0 {
		return out, nil
	}
	rows, err := db.Select[appScoreSummary](ctx, `WITH org_totals AS (
			SELECT s.application_id,
			       s.organizer_user_id,
			       SUM((s.score / c.max_score) * c.weight) AS weighted_total
			FROM application_scores s
			JOIN evaluation_criteria c ON c.id = s.criterion_id
			WHERE s.event_id = ? AND c.rubric_version = ?
			GROUP BY s.application_id, s.organizer_user_id
		)
		SELECT application_id,
		       ROUND(AVG(weighted_total), 2)::text AS total_score,
		       COUNT(*)::int AS scorer_count
		FROM org_totals
		GROUP BY application_id`, eventID, rubricVersion)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ApplicationID] = r
	}
	return out, nil
}

type latestDecisionRow struct {
	ApplicationID    int64
	Outcome          string
	WaitlistPosition *int
}

func loadLatestDecisions(ctx context.Context, eventID int64) (map[int64]latestDecisionRow, error) {
	rows, err := db.Select[latestDecisionRow](ctx, `SELECT DISTINCT ON (application_id)
		application_id, outcome, waitlist_position
		FROM selection_decisions
		WHERE event_id = ?
		ORDER BY application_id, decided_at DESC, id DESC`, eventID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]latestDecisionRow, len(rows))
	for _, r := range rows {
		out[r.ApplicationID] = r
	}
	return out, nil
}

func loadRankedApplications(ctx context.Context, event models.Event) ([]RankedApplication, error) {
	activeVer, err := activeRubricVersion(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	priorityClasses, err := priorityClassesSetting(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	priorityOrder, err := priorityOrderSetting(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	prevRejected, err := loadPreviouslyRejectedStudents(ctx, event)
	if err != nil {
		return nil, err
	}
	scores, err := loadEventScoreSummaries(ctx, event.ID, activeVer)
	if err != nil {
		return nil, err
	}
	decisions, err := loadLatestDecisions(ctx, event.ID)
	if err != nil {
		return nil, err
	}

	rows, err := db.Select[RankedApplication](ctx, `SELECT a.id, a.student_id, coalesce(d.full_name, 'Silinmiş kayıt') AS full_name,
		coalesce(d.student_number, '') AS student_number,
		a.category, a.status, d.faculty_name, d.department_name, d.class_year,
		coalesce(d.grade_average::text, '') AS grade_average, a.submitted_at,
		coalesce(gp.status, '') AS github_status,
		CASE WHEN gp.status = 'ok' THEN gp.public_repos ELSE NULL END AS github_repos
		FROM applications a
		JOIN application_private_details d ON d.application_id = a.id
		LEFT JOIN github_profiles gp ON gp.application_id = a.id
		WHERE a.event_id = ?`, event.ID)
	if err != nil {
		return nil, err
	}

	for i := range rows {
		r := &rows[i]
		r.PreviouslyRejected = prevRejected[r.StudentID]
		r.PriorityClass = slices.Contains(priorityClasses, r.ClassYear)
		if r.PreviouslyRejected {
			r.PriorityScore++
		}
		if r.PriorityClass {
			r.PriorityScore++
		}
		if sc, ok := scores[r.ID]; ok {
			cents, formatted, valid := parseDecimalHundredths(sc.TotalScore)
			if valid {
				r.HasScore = true
				r.TotalScore = formatted
				r.ScoreHundredths = cents
				r.ScorerCount = sc.ScorerCount
			}
		}
		if dec, ok := decisions[r.ID]; ok {
			r.CurrentOutcome = dec.Outcome
			r.WaitlistPosition = dec.WaitlistPosition
		}
	}

	slices.SortStableFunc(rows, func(a, b RankedApplication) int {
		for _, rule := range priorityOrder {
			switch rule {
			case "onceki_ret":
				if a.PreviouslyRejected != b.PreviouslyRejected {
					if a.PreviouslyRejected {
						return -1
					}
					return 1
				}
			case "oncelikli_sinif":
				if a.PriorityClass != b.PriorityClass {
					if a.PriorityClass {
						return -1
					}
					return 1
				}
			case "puan":
				if a.ScoreHundredths != b.ScoreHundredths {
					return cmp.Compare(b.ScoreHundredths, a.ScoreHundredths)
				}
			}
		}
		return compareSubmission(a, b)
	})

	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows, nil
}

func compareSubmission(a, b RankedApplication) int {
	switch {
	case a.SubmittedAt != nil && b.SubmittedAt != nil:
		if order := a.SubmittedAt.Compare(*b.SubmittedAt); order != 0 {
			return order
		}
	case a.SubmittedAt != nil:
		return -1
	case b.SubmittedAt != nil:
		return 1
	}
	return cmp.Compare(a.ID, b.ID)
}

func filterApplications(all []RankedApplication, filter ApplicationFilter) []RankedApplication {
	search := strings.ToLowerSpecial(unicode.TurkishCase, filter.Search)

	var minCents, maxCents int64
	hasMin := false
	hasMax := false
	if strings.TrimSpace(filter.MinScore) != "" {
		if c, _, ok := parseDecimalHundredths(filter.MinScore); ok {
			minCents = c
			hasMin = true
		}
	}
	if strings.TrimSpace(filter.MaxScore) != "" {
		if c, _, ok := parseDecimalHundredths(filter.MaxScore); ok {
			maxCents = c
			hasMax = true
		}
	}

	filtered := make([]RankedApplication, 0, len(all))
	for _, item := range all {
		if search != "" {
			if !strings.Contains(strings.ToLowerSpecial(unicode.TurkishCase, item.FullName), search) &&
				!strings.Contains(strings.ToLowerSpecial(unicode.TurkishCase, item.StudentNumber), search) {
				continue
			}
		} else if filter.Category != "" && item.Category != filter.Category {
			continue
		}
		if filter.Status != "" && item.Status != filter.Status {
			continue
		}
		if filter.Class > 0 && item.ClassYear != filter.Class {
			continue
		}
		if filter.Decision != "" {
			if filter.Decision == "kararsiz" {
				if item.CurrentOutcome != "" {
					continue
				}
			} else if item.CurrentOutcome != filter.Decision {
				continue
			}
		}
		if hasMin && (!item.HasScore || item.ScoreHundredths < minCents) {
			continue
		}
		if hasMax && (!item.HasScore || item.ScoreHundredths > maxCents) {
			continue
		}
		filtered = append(filtered, item)
	}

	return filtered
}

const turkishAlphabet = "abcçdefgğhıijklmnoöpqrsştuüvwxyz"

func turkishRuneOrder(r rune) int {
	switch r {
	case 'â':
		r = 'a'
	case 'î':
		r = 'i'
	case 'û':
		r = 'u'
	}
	if i := strings.IndexRune(turkishAlphabet, r); i >= 0 {
		return 1000 + i
	}
	if r < 'a' {
		return int(r)
	}
	return 2000 + int(r)
}

func compareTurkish(a, b string) int {
	ra := []rune(strings.ToLowerSpecial(unicode.TurkishCase, a))
	rb := []rune(strings.ToLowerSpecial(unicode.TurkishCase, b))
	limit := min(len(ra), len(rb))
	for i := range limit {
		if order := cmp.Compare(turkishRuneOrder(ra[i]), turkishRuneOrder(rb[i])); order != 0 {
			return order
		}
	}
	if order := cmp.Compare(len(ra), len(rb)); order != 0 {
		return order
	}
	return cmp.Compare(a, b)
}

func sortApplications(items []RankedApplication, sortBy, dir string) {
	sortBy, dir = NormalizeApplicationSort(sortBy, dir)
	slices.SortFunc(items, func(a, b RankedApplication) int {
		switch sortBy {
		case ApplicationSortRank:
			if dir == SortDirDesc {
				return cmp.Compare(b.Rank, a.Rank)
			}
			return cmp.Compare(a.Rank, b.Rank)
		case ApplicationSortScore:
			if !a.HasScore && !b.HasScore {
				return cmp.Compare(a.ID, b.ID)
			}
			if !a.HasScore {
				return 1
			}
			if !b.HasScore {
				return -1
			}
			if a.ScoreHundredths != b.ScoreHundredths {
				if dir == SortDirAsc {
					return cmp.Compare(a.ScoreHundredths, b.ScoreHundredths)
				}
				return cmp.Compare(b.ScoreHundredths, a.ScoreHundredths)
			}
		case ApplicationSortName:
			if order := compareTurkish(a.FullName, b.FullName); order != 0 {
				if dir == SortDirDesc {
					return -order
				}
				return order
			}
		case ApplicationSortDate:
			if a.SubmittedAt == nil && b.SubmittedAt == nil {
				return cmp.Compare(a.ID, b.ID)
			}
			if a.SubmittedAt == nil {
				return 1
			}
			if b.SubmittedAt == nil {
				return -1
			}
			if order := a.SubmittedAt.Compare(*b.SubmittedAt); order != 0 {
				if dir == SortDirDesc {
					return -order
				}
				return order
			}
		case ApplicationSortClass:
			if order := cmp.Compare(a.ClassYear, b.ClassYear); order != 0 {
				if dir == SortDirDesc {
					return -order
				}
				return order
			}
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func paginateSlice[T any](items []T, page, perPage int) ([]T, ApplicationPagination) {
	if perPage <= 0 {
		perPage = ApplicationPageSize
	}
	total := len(items)
	totalPages := 1
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	page = NormalizeApplicationPage(page)
	if page > totalPages {
		page = totalPages
	}
	if total == 0 {
		return make([]T, 0), ApplicationPagination{
			Page:       1,
			PerPage:    perPage,
			Total:      0,
			TotalPages: 1,
			From:       0,
			To:         0,
		}
	}
	start := (page - 1) * perPage
	end := min(start+perPage, total)
	pageItems := make([]T, end-start)
	copy(pageItems, items[start:end])
	return pageItems, ApplicationPagination{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		From:       start + 1,
		To:         end,
	}
}

func (Degerlendirme) ApplicationDetail(ctx context.Context, event models.Event, detail ApplicationDetail) (ApplicationEvaluation, error) {
	user := models.CurrentUser(ctx)
	isOrg, err := models.IsEventOrganizer(ctx, user, event.ID)
	if err != nil {
		return ApplicationEvaluation{}, err
	}
	activeVer, err := activeRubricVersion(ctx, event.ID)
	if err != nil {
		return ApplicationEvaluation{}, err
	}
	priorityClasses, err := priorityClassesSetting(ctx, event.ID)
	if err != nil {
		return ApplicationEvaluation{}, err
	}
	prevRejected, err := loadPreviouslyRejectedStudents(ctx, event)
	if err != nil {
		return ApplicationEvaluation{}, err
	}
	scores, err := loadEventScoreSummaries(ctx, event.ID, activeVer)
	if err != nil {
		return ApplicationEvaluation{}, err
	}

	eval := ApplicationEvaluation{
		IsOrganizer:        isOrg,
		ActiveRubric:       activeVer,
		PreviouslyRejected: prevRejected[detail.StudentID],
		PriorityClass:      slices.Contains(priorityClasses, detail.ClassYear),
		SelectionOpen:      selectionWindowOpen(ctx, event),
	}

	eval.DataPurged, err = db.SelectOne[bool](ctx, `SELECT purged_at IS NOT NULL FROM application_private_details
		WHERE event_id = ? AND application_id = ?`, event.ID, detail.ID)
	if err != nil {
		return ApplicationEvaluation{}, err
	}

	if sc, ok := scores[detail.ID]; ok {
		if _, formatted, valid := parseDecimalHundredths(sc.TotalScore); valid {
			eval.HasScore = true
			eval.TotalScore = formatted
			eval.ScorerCount = sc.ScorerCount
		}
	}

	if activeVer > 0 {
		eval.Criteria, err = db.Select[EvaluationCriterion](ctx, `SELECT id, event_id, rubric_version,
			criterion_key AS key, label, max_score::text AS max_score, weight::text AS weight
			FROM evaluation_criteria WHERE event_id = ? AND rubric_version = ? ORDER BY id`, event.ID, activeVer)
		if err != nil {
			return ApplicationEvaluation{}, err
		}
	}

	for _, ans := range detail.Answers {
		if ans.FieldKey == "github" {
			if rawStr, ok := ans.Value.(string); ok {
				if uname, valid := ExtractGitHubUsername(rawStr); valid {
					eval.GitHubUsername = uname
				}
			}
		}
	}

	gp, err := db.SelectOne[GitHubProfileView](ctx, `SELECT application_id, username, public_repos, followers, fetched_at, status
		FROM github_profiles WHERE event_id = ? AND application_id = ?`, event.ID, detail.ID)
	if err == nil {
		eval.GitHub = &gp
	} else if !errors.Is(err, sql.ErrNoRows) {
		return ApplicationEvaluation{}, err
	}

	decisions, err := db.Select[DecisionHistoryItem](ctx, `SELECT sd.id, sd.organizer_user_id, u.name AS organizer_name,
		sd.outcome, sd.reason, sd.waitlist_position, sd.decided_at
		FROM selection_decisions sd
		JOIN users u ON u.id = sd.organizer_user_id
		WHERE sd.event_id = ? AND sd.application_id = ?
		ORDER BY sd.decided_at DESC, sd.id DESC`, event.ID, detail.ID)
	if err != nil {
		return ApplicationEvaluation{}, err
	}
	eval.Decisions = decisions
	if len(decisions) > 0 {
		eval.CurrentOutcome = decisions[0].Outcome
		eval.WaitlistPosition = decisions[0].WaitlistPosition
	}

	if isOrg && user != nil {
		if activeVer > 0 {
			eval.OwnScores, err = db.Select[OrganizerScoreView](ctx, `SELECT s.id, s.criterion_id,
				s.score::text AS score, s.max_score::text AS max_score, s.updated_at
				FROM application_scores s
				JOIN evaluation_criteria c ON c.id = s.criterion_id
				WHERE s.event_id = ? AND s.application_id = ? AND s.organizer_user_id = ? AND c.rubric_version = ?
				ORDER BY s.criterion_id`, event.ID, detail.ID, user.ID, activeVer)
			if err != nil {
				return ApplicationEvaluation{}, err
			}
		}
		notesShared, err := notesSharedSetting(ctx, event.ID)
		if err != nil {
			return ApplicationEvaluation{}, err
		}
		eval.NotesShared = notesShared
		noteQuery := `SELECT n.id, n.organizer_user_id, u.name AS author_name,
			(n.organizer_user_id = ?) AS is_mine, n.body, n.created_at
			FROM application_notes n
			JOIN users u ON u.id = n.organizer_user_id
			WHERE n.event_id = ? AND n.application_id = ?`
		noteArgs := []any{user.ID, event.ID, detail.ID}
		if !notesShared {
			noteQuery += ` AND n.organizer_user_id = ?`
			noteArgs = append(noteArgs, user.ID)
		}
		noteQuery += ` ORDER BY n.created_at DESC, n.id DESC`
		eval.Notes, err = db.Select[ApplicationNoteView](ctx, noteQuery, noteArgs...)
		if err != nil {
			return ApplicationEvaluation{}, err
		}
	}

	return eval, nil
}

func buildProposal(ctx context.Context, event models.Event) (SelectionProposal, error) {
	activeVer, err := activeRubricVersion(ctx, event.ID)
	if err != nil {
		return SelectionProposal{}, err
	}
	waitlistLimit, err := waitlistLimitSetting(ctx, event.ID)
	if err != nil {
		return SelectionProposal{}, err
	}
	priorityOrder, err := priorityOrderSetting(ctx, event.ID)
	if err != nil {
		return SelectionProposal{}, err
	}
	quotas, err := db.Select[EventQuota](ctx, `SELECT category, capacity, accepted_count
		FROM event_quotas WHERE event_id = ? ORDER BY category`, event.ID)
	if err != nil {
		return SelectionProposal{}, err
	}
	ranked, err := loadRankedApplications(ctx, event)
	if err != nil {
		return SelectionProposal{}, err
	}

	byCategory := make(map[string][]RankedApplication)
	for _, r := range ranked {
		if r.Status != models.ApplicationSubmitted {
			continue
		}
		byCategory[r.Category] = append(byCategory[r.Category], r)
	}

	categories := make([]CategoryProposal, 0, len(quotas))
	for _, q := range quotas {
		list := byCategory[q.Category]
		items := make([]ProposalItem, 0, len(list))
		capacity := int(q.Capacity)
		for idx, app := range list {
			outcome := models.DecisionRejected
			var waitPos *int
			if idx < capacity {
				outcome = models.DecisionSelected
			} else if idx < capacity+waitlistLimit {
				outcome = models.DecisionWaitlisted
				pos := idx - capacity + 1
				waitPos = &pos
			}
			items = append(items, ProposalItem{
				Rank:               idx + 1,
				ApplicationID:      app.ID,
				FullName:           app.FullName,
				Category:           app.Category,
				ClassYear:          app.ClassYear,
				HasScore:           app.HasScore,
				TotalScore:         app.TotalScore,
				PreviouslyRejected: app.PreviouslyRejected,
				PriorityClass:      app.PriorityClass,
				ProposedOutcome:    outcome,
				WaitlistPosition:   waitPos,
				CurrentOutcome:     app.CurrentOutcome,
			})
		}
		categories = append(categories, CategoryProposal{
			Category: q.Category,
			Capacity: q.Capacity,
			Items:    items,
		})
	}

	return SelectionProposal{
		Event:         event,
		ActiveRubric:  activeVer,
		WaitlistLimit: waitlistLimit,
		PriorityOrder: priorityOrder,
		SelectionOpen: selectionWindowOpen(ctx, event),
		Categories:    categories,
	}, nil
}

func (Degerlendirme) ProposeSelection(ctx context.Context, eventID int64) (SelectionProposal, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return SelectionProposal{}, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return SelectionProposal{}, err
	}
	return buildProposal(ctx, event)
}

func (Degerlendirme) ApplyProposal(ctx context.Context, eventID int64) (int, error) {
	var written int
	err := db.Transaction(ctx, func(tx context.Context) error {
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := checkSelectionWindow(tx, event); err != nil {
			return err
		}
		proposal, err := buildProposal(tx, event)
		if err != nil {
			return err
		}
		reason := fmt.Sprintf("otomatik sıralama: v%d", proposal.ActiveRubric)
		now := date.Now(tx)
		for _, cat := range proposal.Categories {
			for _, item := range cat.Items {
				if item.ProposedOutcome != models.DecisionSelected {
					confirmed, err := withdrawPendingInvitation(tx, eventID, item.ApplicationID, user.ID)
					if err != nil {
						return err
					}
					if confirmed {
						continue // Katılımını onaylamış adayın kararı toplu öneriyle geri alınmaz.
					}
				}
				if _, err := db.Exec(tx, `INSERT INTO selection_decisions
					(event_id, application_id, organizer_user_id, outcome, reason, waitlist_position, decided_at)
					VALUES (?, ?, ?, ?, ?, ?, ?)`,
					eventID, item.ApplicationID, user.ID, item.ProposedOutcome, reason, item.WaitlistPosition, now); err != nil {
					return err
				}
				written++
			}
		}
		rubric := proposal.ActiveRubric
		return eventAudit(tx, eventID, eventID, "otomatik_secim_onaylandi", "event",
			nil, &AuditState{RubricVersion: &rubric})
	})
	return written, err
}

// withdrawPendingInvitation asil olmaktan çıkan adayın yanıt bekleyen davetini geri çeker; yoksa aday
// reddedildikten sonra eski bağlantıyla katılımcı olabilirdi. Aday daveti zaten onayladıysa true döner.
// Etkinlik satırı çağıran tarafından kilitlidir; davet onayı da aynı kilidi bekler.
func withdrawPendingInvitation(tx context.Context, eventID, applicationID, actorID int64) (bool, error) {
	rows, err := db.Select[struct {
		ID     int64
		Status string
	}](tx, `SELECT id, status FROM invitations WHERE event_id = ? AND application_id = ?
		AND status IN ('pending', 'confirmed') FOR UPDATE`, eventID, applicationID)
	if err != nil || len(rows) == 0 {
		return false, err
	}
	inv := rows[0]
	if inv.Status == models.InvitationConfirmed {
		return true, nil
	}
	if _, err := db.Exec(tx, `UPDATE invitations SET status = 'withdrawn', responded_at = ? WHERE id = ?`, date.Now(tx), inv.ID); err != nil {
		return false, err
	}
	return false, auditScoped(tx, IstekBilgisi{}, &actorID, &inv.ID, &eventID, "davet_geri_cekildi", "invitation",
		&AuditState{InvitationStatus: models.InvitationPending}, &AuditState{InvitationStatus: models.InvitationWithdrawn})
}

func (Degerlendirme) DecideManual(ctx context.Context, eventID, applicationID int64, outcome, reason string, waitlistPos *int) error {
	outcome = strings.TrimSpace(outcome)
	if !slices.Contains([]string{models.DecisionSelected, models.DecisionWaitlisted, models.DecisionRejected}, outcome) {
		return eventInput("outcome", "Geçerli bir seçim kararı seçin (asil, yedek veya ret).")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return eventInput("reason", "Seçim kararı için 1 ile 1000 karakter arasında gerekçe zorunludur.")
	}
	if outcome == models.DecisionWaitlisted {
		if waitlistPos == nil || *waitlistPos <= 0 {
			return eventInput("waitlist_position", "Yedek kararında pozitif bir yedek sırası girilmelidir.")
		}
	} else {
		waitlistPos = nil
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := checkSelectionWindow(tx, event); err != nil {
			return err
		}
		app, err := db.SelectOne[struct {
			ID       int64
			Category string
			Status   string
		}](tx, `SELECT id, category, status FROM applications WHERE id = ? AND event_id = ?`, applicationID, eventID)
		if err != nil {
			return err
		}
		if app.Status != models.ApplicationSubmitted {
			return eventInput("outcome", "Yalnızca gönderilmiş başvurular için seçim kararı verilebilir.")
		}
		if outcome == models.DecisionSelected {
			capacity, err := db.SelectOne[int](tx, `SELECT capacity FROM event_quotas WHERE event_id = ? AND category = ?`, eventID, app.Category)
			if err != nil {
				return err
			}
			currentSelected, err := db.SelectOne[int](tx, `SELECT COUNT(*)::int
				FROM applications a
				JOIN LATERAL (
					SELECT sd.outcome
					FROM selection_decisions sd
					WHERE sd.application_id = a.id
					ORDER BY sd.decided_at DESC, sd.id DESC
					LIMIT 1
				) latest ON true
				WHERE a.event_id = ? AND a.category = ? AND a.id <> ? AND latest.outcome = 'selected'`,
				eventID, app.Category, app.ID)
			if err != nil {
				return err
			}
			if currentSelected+1 > capacity {
				return eventInput("outcome", "Bu kategori için kontenjan dolu; daha fazla asil seçilemez.")
			}
		}

		if outcome != models.DecisionSelected {
			confirmed, err := withdrawPendingInvitation(tx, eventID, app.ID, user.ID)
			if err != nil {
				return err
			}
			if confirmed {
				return eventInput("outcome", "Aday katılımını onayladı. Kararı değiştirmeden önce Etkinlik bilgileri sayfasından katılımcı rolünü geri alın.")
			}
		}

		if _, err := db.Exec(tx, `INSERT INTO selection_decisions
			(event_id, application_id, organizer_user_id, outcome, reason, waitlist_position, decided_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			eventID, app.ID, user.ID, outcome, reason, waitlistPos, date.Now(tx)); err != nil {
			return err
		}
		return eventAudit(tx, eventID, app.ID, "secim_karari_verildi", "selection_decision", nil,
			&AuditState{
				Category:         app.Category,
				DecisionOutcome:  outcome,
				WaitlistPosition: waitlistPos,
			})
	})
}

func sanitizeCSVCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func outcomeLabelTR(outcome string) string {
	switch outcome {
	case models.DecisionSelected:
		return "Asil"
	case models.DecisionWaitlisted:
		return "Yedek"
	case models.DecisionRejected:
		return "Reddedildi"
	default:
		return "Kararsız"
	}
}

func (Degerlendirme) ExportCSV(ctx context.Context, eventID int64, info IstekBilgisi) (string, string, error) {
	user, err := requireEventOrganizer(ctx, eventID)
	if err != nil {
		return "", "", err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return "", "", err
	}
	rows, err := loadRankedApplications(ctx, event)
	if err != nil {
		return "", "", err
	}

	var buf strings.Builder
	// Excel'de UTF-8 Türkçe karakterlerin doğru açılması için BOM yazılır.
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{
		"Sıra",
		"Ad Soyad",
		"Kategori",
		"Sınıf",
		"Toplam Puan",
		"Öncelik İşaretleri",
		"Güncel Karar",
		"Yedek Sırası",
	})

	for _, r := range rows {
		var flags []string
		if r.PreviouslyRejected {
			flags = append(flags, "Önceki ret")
		}
		if r.PriorityClass {
			flags = append(flags, "Öncelikli sınıf")
		}
		waitPos := ""
		if r.WaitlistPosition != nil {
			waitPos = strconv.Itoa(*r.WaitlistPosition)
		}
		scoreStr := ""
		if r.HasScore {
			scoreStr = r.TotalScore
		}
		_ = w.Write([]string{
			strconv.Itoa(r.Rank),
			sanitizeCSVCell(r.FullName),
			sanitizeCSVCell(r.Category),
			strconv.Itoa(r.ClassYear),
			scoreStr,
			sanitizeCSVCell(strings.Join(flags, ", ")),
			outcomeLabelTR(r.CurrentOutcome),
			waitPos,
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", "", err
	}

	count := len(rows)
	if err := auditScoped(ctx, info, &user.ID, &eventID, &eventID, "basvurular_disa_aktarildi", "event",
		nil, &AuditState{ExportCount: &count}); err != nil {
		return "", "", err
	}

	filename := "basvurular-" + event.Slug + ".csv"
	return filename, buf.String(), nil
}

func publishedSelectionLabel(ctx context.Context, applicationID int64) (string, error) {
	row, err := db.SelectOne[struct {
		Outcome          string
		WaitlistPosition *int
	}](ctx, `SELECT outcome, waitlist_position FROM selection_decisions
		WHERE application_id = ? ORDER BY decided_at DESC, id DESC LIMIT 1`, applicationID)
	if errors.Is(err, sql.ErrNoRows) {
		return "değerlendiriliyor", nil
	}
	if err != nil {
		return "", err
	}
	switch row.Outcome {
	case models.DecisionSelected:
		return "kabul edildi", nil
	case models.DecisionWaitlisted:
		if row.WaitlistPosition != nil {
			return fmt.Sprintf("yedek listede %d. sıra", *row.WaitlistPosition), nil
		}
		return "yedek listede", nil
	case models.DecisionRejected:
		return "kabul edilmedi", nil
	default:
		return "değerlendiriliyor", nil
	}
}
