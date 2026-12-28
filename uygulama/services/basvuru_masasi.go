package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type ApplicationQueueRow struct {
	ID               int64  `json:"id"`
	FullName         string `json:"full_name"`
	ClassYear        int    `json:"class_year"`
	DepartmentName   string `json:"department_name"`
	CurrentOutcome   string `json:"current_outcome"`
	WaitlistPosition *int   `json:"waitlist_position"`
	HasScore         bool   `json:"has_score"`
	TotalScore       string `json:"total_score"`
	ScoredByMe       bool   `json:"scored_by_me"`
}

type ApplicationQuota struct {
	Category   string `json:"category"`
	Capacity   int    `json:"capacity"`
	Selected   int    `json:"selected"`
	Waitlisted int    `json:"waitlisted"`
	Rejected   int    `json:"rejected"`
	Pending    int    `json:"pending"`
}

type ApplicationDesk struct {
	Event            models.Event
	Applications     []RankedApplication
	Quotas           []ApplicationQuota
	SelectedCategory string
	Queue            []ApplicationQueueRow
	RosterQueue      []ApplicationQueueRow
	ApplicationsPage ApplicationPagination
	RosterPage       ApplicationPagination
	Sort             string
	Dir              string
	IsOrganizer      bool
}

func (Degerlendirme) ApplicationDesk(ctx context.Context, eventID int64, filter ApplicationFilter) (ApplicationDesk, error) {
	var desk ApplicationDesk
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return desk, err
	}
	desk.Event = event
	desk.IsOrganizer, err = models.IsEventOrganizer(ctx, models.CurrentUser(ctx), eventID)
	if err != nil {
		return desk, err
	}
	sortBy, sortDir := NormalizeApplicationSort(filter.Sort, filter.Dir)
	page := NormalizeApplicationPage(filter.Page)
	desk.Sort = sortBy
	desk.Dir = sortDir

	all, err := loadRankedApplications(ctx, event)
	if err != nil {
		return desk, err
	}
	filtered := filterApplications(all, filter)
	sortApplications(filtered, sortBy, sortDir)
	desk.Applications, desk.ApplicationsPage = paginateSlice(filtered, page, ApplicationPageSize)

	desk.Quotas, err = applicationQuotas(ctx, eventID, all)
	if err != nil {
		return desk, err
	}
	desk.SelectedCategory = filter.Category
	if desk.SelectedCategory == "" && len(desk.Quotas) > 0 {
		desk.SelectedCategory = desk.Quotas[0].Category
		for _, quota := range desk.Quotas {
			if quota.Pending > 0 {
				desk.SelectedCategory = quota.Category
				break
			}
		}
	}
	desk.Queue, err = applicationQueue(ctx, eventID, models.CurrentUser(ctx).ID, desk.SelectedCategory, all)
	if err != nil {
		return desk, err
	}

	scoredByID := make(map[int64]bool, len(desk.Queue))
	for _, row := range desk.Queue {
		if row.ScoredByMe {
			scoredByID[row.ID] = true
		}
	}
	rosterApps := make([]RankedApplication, 0, len(desk.Queue))
	for _, app := range all {
		if app.Category == desk.SelectedCategory && app.Status == models.ApplicationSubmitted {
			rosterApps = append(rosterApps, app)
		}
	}
	sortApplications(rosterApps, sortBy, sortDir)
	rosterSlice, rosterPage := paginateSlice(rosterApps, page, ApplicationPageSize)
	desk.RosterPage = rosterPage
	desk.RosterQueue = make([]ApplicationQueueRow, 0, len(rosterSlice))
	for _, app := range rosterSlice {
		desk.RosterQueue = append(desk.RosterQueue, ApplicationQueueRow{
			ID: app.ID, FullName: app.FullName, ClassYear: app.ClassYear, DepartmentName: app.DepartmentName,
			CurrentOutcome: app.CurrentOutcome, WaitlistPosition: app.WaitlistPosition,
			HasScore: app.HasScore, TotalScore: app.TotalScore, ScoredByMe: scoredByID[app.ID],
		})
	}
	return desk, nil
}

func applicationQuotas(ctx context.Context, eventID int64, all []RankedApplication) ([]ApplicationQuota, error) {
	quotas, err := db.Select[ApplicationQuota](ctx, `SELECT category, capacity FROM event_quotas
		WHERE event_id = ?
		ORDER BY CASE category WHEN 'programci' THEN 1 WHEN 'tasarimci' THEN 2 WHEN 'ses' THEN 3 ELSE 4 END, category`, eventID)
	if err != nil {
		return nil, err
	}
	byCategory := make(map[string]*ApplicationQuota, len(quotas))
	for i := range quotas {
		byCategory[quotas[i].Category] = &quotas[i]
	}
	for _, app := range all {
		quota := byCategory[app.Category]
		if quota == nil || app.Status != models.ApplicationSubmitted {
			continue // Geri çekilen başvuru kontenjanı doldurmaz.
		}
		switch app.CurrentOutcome {
		case models.DecisionSelected:
			quota.Selected++
		case models.DecisionWaitlisted:
			quota.Waitlisted++
		case models.DecisionRejected:
			quota.Rejected++
		case "":
			quota.Pending++
		}
	}
	return quotas, nil
}

func applicationQueue(ctx context.Context, eventID, userID int64, category string, all []RankedApplication) ([]ApplicationQueueRow, error) {
	queue := make([]ApplicationQueueRow, 0)
	apps := make([]RankedApplication, 0)
	for _, app := range all {
		if app.Category == category && app.Status == models.ApplicationSubmitted {
			apps = append(apps, app)
		}
	}
	if len(apps) == 0 {
		return queue, nil
	}
	slices.SortFunc(apps, compareSubmission)

	version, err := activeRubricVersion(ctx, eventID)
	if err != nil {
		return nil, err
	}
	scored := make(map[int64]bool)
	if version > 0 {
		ids, err := db.Select[int64](ctx, `WITH criteria AS (
			SELECT id FROM evaluation_criteria WHERE event_id = ? AND rubric_version = ?
		)
		SELECT s.application_id FROM application_scores s
		JOIN criteria c ON c.id = s.criterion_id
		WHERE s.event_id = ? AND s.organizer_user_id = ?
		GROUP BY s.application_id
		HAVING COUNT(*) = (SELECT COUNT(*) FROM criteria)`, eventID, version, eventID, userID)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			scored[id] = true
		}
	}
	for _, app := range apps {
		queue = append(queue, ApplicationQueueRow{
			ID: app.ID, FullName: app.FullName, ClassYear: app.ClassYear, DepartmentName: app.DepartmentName,
			CurrentOutcome: app.CurrentOutcome, WaitlistPosition: app.WaitlistPosition,
			HasScore: app.HasScore, TotalScore: app.TotalScore, ScoredByMe: scored[app.ID],
		})
	}
	return queue, nil
}

type ApplicationReview struct {
	ScoresJSON       string `json:"scores_json"`
	Note             string `json:"note"`
	Outcome          string `json:"outcome"`
	Reason           string `json:"reason"`
	WaitlistPosition string `json:"waitlist_position"`
	OrganizerUserID  int64  `json:"organizer_user_id"`
}

type ApplicationReviewResult struct {
	Category string
	NextID   int64
	Notice   string
}

func (d Degerlendirme) ReviewApplication(ctx context.Context, eventID, appID int64, input ApplicationReview) (ApplicationReviewResult, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (ApplicationReviewResult, error) {
		var result ApplicationReviewResult
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return result, err
		}
		if input.OrganizerUserID != 0 && input.OrganizerUserID != user.ID {
			return result, sql.ErrNoRows
		}
		app, err := db.SelectOne[RankedApplication](tx, `SELECT a.id, a.category, a.submitted_at, coalesce(d.full_name, 'Silinmiş kayıt') AS full_name
			FROM applications a JOIN application_private_details d ON d.application_id = a.id
			WHERE a.event_id = ? AND a.id = ?`, eventID, appID)
		if err != nil {
			return result, err
		}

		var scores []ScoreInput
		if strings.TrimSpace(input.ScoresJSON) != "" {
			if err := json.Unmarshal([]byte(input.ScoresJSON), &scores); err != nil {
				return result, eventInput("scores", "Puan listesi geçerli bir JSON dizisi olmalıdır.")
			}
		}
		note := strings.TrimSpace(input.Note)
		outcome := strings.TrimSpace(input.Outcome)
		if len(scores) == 0 && note == "" && outcome == "" {
			return result, eventInput("review", "Puan, not ya da karar girin.")
		}

		notice := "not kaydedildi."
		if len(scores) > 0 {
			if err := d.SaveScores(tx, eventID, appID, scores); err != nil {
				return result, err
			}
			notice = "puan kaydedildi."
		}
		if note != "" {
			if err := d.AddNote(tx, eventID, appID, note); err != nil {
				return result, err
			}
		}
		if outcome != "" {
			var waitlistPosition *int
			if raw := strings.TrimSpace(input.WaitlistPosition); raw != "" && outcome == models.DecisionWaitlisted {
				position, err := strconv.Atoi(raw)
				if err != nil || position <= 0 {
					return result, eventInput("waitlist_position", "Yedek sırası pozitif bir tam sayı olmalıdır.")
				}
				waitlistPosition = &position
			}
			reason := strings.TrimSpace(input.Reason)
			if outcome == models.DecisionSelected && reason == "" {
				reason = "Aday dosyası incelendi, asil seçildi."
			}
			if err := d.DecideManual(tx, eventID, appID, outcome, reason, waitlistPosition); err != nil {
				return result, err
			}
			labels := map[string]string{models.DecisionSelected: "Asil", models.DecisionWaitlisted: "Yedek", models.DecisionRejected: "Ret"}
			notice = labels[outcome] + ". Kaydedildi."
		}

		all, err := loadRankedApplications(tx, event)
		if err != nil {
			return result, err
		}
		queue, err := applicationQueue(tx, eventID, user.ID, app.Category, all)
		if err != nil {
			return result, err
		}
		open := selectionWindowOpen(tx, event)
		after := make(map[int64]bool, len(queue))
		for _, candidate := range all {
			after[candidate.ID] = compareSubmission(candidate, app) > 0
		}
		result = ApplicationReviewResult{Category: app.Category, Notice: app.FullName + ": " + notice}
		for _, candidate := range queue {
			if candidate.ID == appID || (open && candidate.CurrentOutcome != "") || (!open && candidate.ScoredByMe) {
				continue
			}
			if result.NextID == 0 || after[candidate.ID] {
				result.NextID = candidate.ID
			}
			if after[candidate.ID] {
				break
			}
		}
		return result, nil
	})
}
