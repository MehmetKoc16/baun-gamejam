package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var githubRepoSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// validateGitHubRepoURL yalnızca https://github.com/<sahip>/<depo> biçimini kabul eder.
func validateGitHubRepoURL(field, raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", nil
	}
	if len(cleaned) > 500 || strings.ContainsAny(cleaned, "\x00\r\n") {
		return "", eventInput(field, "GitHub depo bağlantısı https://github.com/<sahip>/<depo> biçiminde olmalıdır.")
	}
	parsed, err := url.Parse(cleaned)
	if err != nil || parsed.Scheme != "https" || strings.ToLower(parsed.Host) != "github.com" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", eventInput(field, "GitHub depo bağlantısı yalnız https://github.com/<sahip>/<depo> biçiminde olmalıdır.")
	}
	trimmedPath := strings.Trim(parsed.Path, "/")
	parts := strings.Split(trimmedPath, "/")
	if len(parts) != 2 || !githubRepoSegmentPattern.MatchString(parts[0]) || !githubRepoSegmentPattern.MatchString(parts[1]) ||
		parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." {
		return "", eventInput(field, "GitHub depo bağlantısı yalnız https://github.com/<sahip>/<depo> biçiminde olmalıdır.")
	}
	return "https://github.com/" + parts[0] + "/" + parts[1], nil
}

// validateSafeHTTPURL yalnızca http veya https şemalı bağlantıları kabul eder;
// javascript: ve data: gibi şemaları reddeder.
func validateSafeHTTPURL(field, raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", nil
	}
	if len(cleaned) > 2000 {
		return "", eventInput(field, "Bağlantı en fazla 2000 karakter olabilir.")
	}
	for _, r := range cleaned {
		if r < 32 || r == 127 {
			return "", eventInput(field, "Bağlantı geçersiz karakter içeriyor.")
		}
	}
	parsed, err := url.Parse(cleaned)
	if err != nil {
		return "", eventInput(field, "Geçerli bir http veya https bağlantısı girin.")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return "", eventInput(field, "Yalnızca http veya https bağlantıları kabul edilir.")
	}
	return cleaned, nil
}

type TeamTaskView struct {
	ID             int64      `json:"id"`
	AssigneeUserID *int64     `json:"assignee_user_id"`
	AssigneeName   string     `json:"assignee_name"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	Status         string     `json:"status"`
	DueAt          *time.Time `json:"due_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type DevlogView struct {
	ID           int64     `json:"id"`
	AuthorUserID int64     `json:"author_user_id"`
	AuthorName   string    `json:"author_name"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
}

type SupportRequestView struct {
	ID           int64      `json:"id"`
	TeamID       int64      `json:"team_id"`
	TeamName     string     `json:"team_name"`
	OpenedBy     int64      `json:"opened_by"`
	OpenedByName string     `json:"opened_by_name"`
	AssignedTo   *int64     `json:"assigned_to"`
	AssignedName string     `json:"assigned_name"`
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	ResolvedAt   *time.Time `json:"resolved_at"`
}

type SupportQueueView struct {
	Event         EventSummary         `json:"event"`
	TimeZone      string               `json:"time_zone"`
	CurrentUserID int64                `json:"current_user_id"`
	IsOrganizer   bool                 `json:"is_organizer"`
	Requests      []SupportRequestView `json:"requests"`
}

type MonitoringTeamRow struct {
	TeamID            int64                     `json:"team_id"`
	TeamName          string                    `json:"team_name"`
	RepositoryURL     string                    `json:"repository_url"`
	MemberCount       int                       `json:"member_count"`
	TasksOpen         int                       `json:"tasks_open"`
	TasksInProgress   int                       `json:"tasks_in_progress"`
	TasksDone         int                       `json:"tasks_done"`
	LastDevlogAt      *time.Time                `json:"last_devlog_at"`
	OpenSupportCount  int                       `json:"open_support_count"`
	GameID            *int64                    `json:"game_id"`
	GameSlug          string                    `json:"game_slug"`
	GameStatus        string                    `json:"game_status"`
	SubmissionStage   string                    `json:"submission_stage"`
	LastSubmittedAt   *time.Time                `json:"last_submitted_at"`
	SubmittedCount    int                       `json:"submitted_count"`
	JuryVersionID     *int64                    `json:"jury_version_id"`
	JuryVersionNo     *int                      `json:"jury_version_no"`
	JuryVersionTitle  string                    `json:"jury_version_title"`
	SubmittedVersions []MonitoringVersionOption `json:"submitted_versions"`
}

type MonitoringVersionOption struct {
	ID               int64     `json:"id"`
	VersionNo        int       `json:"version_no"`
	Title            string    `json:"title"`
	SubmittedAt      time.Time `json:"submitted_at"`
	IsJurySubmission bool      `json:"is_jury_submission"`
}

type JamMonitoringView struct {
	Event                       models.Event        `json:"event"`
	TimeZone                    string              `json:"time_zone"`
	JamStartsAt                 time.Time           `json:"jam_starts_at"`
	EffectiveSubmissionDeadline time.Time           `json:"effective_submission_deadline"`
	ServerNow                   time.Time           `json:"server_now"`
	Teams                       []MonitoringTeamRow `json:"teams"`
}

func listTeamTasks(ctx context.Context, eventID, teamID int64) ([]TeamTaskView, error) {
	rows, err := db.Select[TeamTaskView](ctx, `SELECT tt.id, tt.assignee_user_id,
		coalesce(
			(SELECT em.public_name FROM event_memberships em
			 WHERE em.event_id = tt.event_id AND em.user_id = tt.assignee_user_id AND em.role = 'participant' AND em.revoked_at IS NULL
			 LIMIT 1),
			u.name, ''
		) AS assignee_name,
		tt.title, coalesce(tt.body, '') AS body, tt.status, tt.due_at, tt.created_at
		FROM team_tasks tt
		LEFT JOIN users u ON u.id = tt.assignee_user_id
		WHERE tt.event_id = ? AND tt.team_id = ?
		ORDER BY CASE tt.status WHEN 'open' THEN 0 WHEN 'in_progress' THEN 1 ELSE 2 END, tt.id DESC`, eventID, teamID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []TeamTaskView{}
	}
	return rows, nil
}

func listDevlogs(ctx context.Context, eventID, teamID int64) ([]DevlogView, error) {
	rows, err := db.Select[DevlogView](ctx, `SELECT d.id, d.author_user_id,
		coalesce(
			(SELECT em.public_name FROM event_memberships em
			 WHERE em.event_id = d.event_id AND em.user_id = d.author_user_id AND em.role = 'participant' AND em.revoked_at IS NULL
			 LIMIT 1),
			u.name
		) AS author_name,
		d.body, d.created_at
		FROM devlogs d
		JOIN users u ON u.id = d.author_user_id
		WHERE d.event_id = ? AND d.team_id = ?
		ORDER BY d.created_at DESC, d.id DESC`, eventID, teamID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []DevlogView{}
	}
	return rows, nil
}

func listTeamSupportRequests(ctx context.Context, eventID, teamID int64) ([]SupportRequestView, error) {
	rows, err := db.Select[SupportRequestView](ctx, `SELECT sr.id, sr.team_id, t.name AS team_name,
		sr.opened_by, uo.name AS opened_by_name,
		sr.assigned_to, coalesce(ua.name, '') AS assigned_name,
		sr.title, sr.body, sr.status, sr.created_at, sr.resolved_at
		FROM support_requests sr
		JOIN teams t ON t.event_id = sr.event_id AND t.id = sr.team_id
		JOIN users uo ON uo.id = sr.opened_by
		LEFT JOIN users ua ON ua.id = sr.assigned_to
		WHERE sr.event_id = ? AND sr.team_id = ?
		ORDER BY sr.id DESC`, eventID, teamID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []SupportRequestView{}
	}
	return rows, nil
}

func (Jam) CreateTeamTask(ctx context.Context, slug string, teamID int64, title, body string, assigneeUserID *int64, dueAt *time.Time, info IstekBilgisi) (int64, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || len([]rune(title)) > 200 || strings.ContainsRune(title, 0) {
		return 0, eventInput("title", "Görev başlığı 1 ile 200 karakter arasında olmalıdır.")
	}
	if len([]rune(body)) > 4000 || strings.ContainsRune(body, 0) {
		return 0, eventInput("body", "Görev açıklaması en fazla 4000 karakter olabilir.")
	}

	var taskID int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Görevleri yalnızca takımın aktif üyeleri oluşturabilir."}
		}
		if access.Event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte görev eklenemez.")
		}
		if assigneeUserID != nil && *assigneeUserID > 0 {
			isMember, err := db.SelectOne[bool](tx, `SELECT EXISTS (
				SELECT 1 FROM team_members
				WHERE event_id = ? AND team_id = ? AND user_id = ? AND left_at IS NULL
			)`, access.Event.ID, access.TeamID, *assigneeUserID)
			if err != nil {
				return err
			}
			if !isMember {
				return eventInput("assignee_user_id", "Görev yalnızca takımın aktif bir üyesine atanabilir.")
			}
		} else {
			assigneeUserID = nil
		}

		id, err := db.SelectOne[int64](tx, `INSERT INTO team_tasks
			(event_id, team_id, assignee_user_id, title, body, status, due_at, created_at)
			VALUES (?, ?, ?, ?, NULLIF(?, ''), 'open', ?, ?) RETURNING id`,
			access.Event.ID, access.TeamID, assigneeUserID, title, body, dueAt, date.Now(tx))
		if err != nil {
			return err
		}
		taskID = id
		tid := access.TeamID
		return auditScoped(tx, info, &access.User.ID, &id, &access.Event.ID, "takim_gorevi_olusturuldu", "team_task",
			nil, &AuditState{TeamID: &tid})
	})
	return taskID, err
}

func (Jam) UpdateTeamTask(ctx context.Context, slug string, teamID, taskID int64, status string, assigneeUserID *int64, updateAssignee bool, info IstekBilgisi) error {
	status = strings.TrimSpace(status)
	if status != models.TaskStatusOpen && status != models.TaskStatusInProgress && status != models.TaskStatusDone {
		return eventInput("status", "Geçersiz görev durumu.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Görevleri yalnızca takımın aktif üyeleri güncelleyebilir."}
		}
		if access.Event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte görev güncellenemez.")
		}
		exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (
			SELECT 1 FROM team_tasks WHERE event_id = ? AND team_id = ? AND id = ?
		)`, access.Event.ID, access.TeamID, taskID)
		if err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}

		if updateAssignee {
			if assigneeUserID != nil && *assigneeUserID > 0 {
				isMember, err := db.SelectOne[bool](tx, `SELECT EXISTS (
					SELECT 1 FROM team_members
					WHERE event_id = ? AND team_id = ? AND user_id = ? AND left_at IS NULL
				)`, access.Event.ID, access.TeamID, *assigneeUserID)
				if err != nil {
					return err
				}
				if !isMember {
					return eventInput("assignee_user_id", "Görev yalnızca takımın aktif bir üyesine atanabilir.")
				}
			} else {
				assigneeUserID = nil
			}
			if _, err := db.Exec(tx, `UPDATE team_tasks SET status = ?, assignee_user_id = ?
				WHERE event_id = ? AND team_id = ? AND id = ?`, status, assigneeUserID, access.Event.ID, access.TeamID, taskID); err != nil {
				return err
			}
		} else {
			if _, err := db.Exec(tx, `UPDATE team_tasks SET status = ?
				WHERE event_id = ? AND team_id = ? AND id = ?`, status, access.Event.ID, access.TeamID, taskID); err != nil {
				return err
			}
		}
		tid := access.TeamID
		return auditScoped(tx, info, &access.User.ID, &taskID, &access.Event.ID, "takim_gorevi_guncellendi", "team_task",
			nil, &AuditState{TeamID: &tid})
	})
}

func (Jam) CreateDevlog(ctx context.Context, slug string, teamID int64, body string, info IstekBilgisi) (int64, error) {
	body = strings.TrimSpace(body)
	if body == "" || len([]rune(body)) > 5000 || strings.ContainsRune(body, 0) {
		return 0, eventInput("body", "Devlog girişi 1 ile 5000 karakter arasında olmalıdır.")
	}
	var devlogID int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Devlog girişini yalnızca takımın aktif üyeleri yazabilir."}
		}
		if access.Event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte devlog yazılamaz.")
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO devlogs (event_id, team_id, author_user_id, body, created_at)
			VALUES (?, ?, ?, ?, ?) RETURNING id`,
			access.Event.ID, access.TeamID, access.User.ID, body, date.Now(tx))
		if err != nil {
			return err
		}
		devlogID = id
		tid := access.TeamID
		return auditScoped(tx, info, &access.User.ID, &id, &access.Event.ID, "takim_devlog_eklendi", "devlog",
			nil, &AuditState{TeamID: &tid})
	})
	return devlogID, err
}

func (Jam) CreateSupportRequest(ctx context.Context, slug string, teamID int64, title, body string, info IstekBilgisi) (int64, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || len([]rune(title)) > 200 || strings.ContainsRune(title, 0) {
		return 0, eventInput("title", "Destek talebi başlığı 1 ile 200 karakter arasında olmalıdır.")
	}
	if body == "" || len([]rune(body)) > 4000 || strings.ContainsRune(body, 0) {
		return 0, eventInput("body", "Destek talebi açıklaması 1 ile 4000 karakter arasında olmalıdır.")
	}
	var reqID int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Destek talebini yalnızca takımın aktif üyeleri açabilir."}
		}
		if access.Event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte destek talebi açılamaz.")
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO support_requests
			(event_id, team_id, opened_by, title, body, status, created_at)
			VALUES (?, ?, ?, ?, ?, 'open', ?) RETURNING id`,
			access.Event.ID, access.TeamID, access.User.ID, title, body, date.Now(tx))
		if err != nil {
			return err
		}
		reqID = id
		tid := access.TeamID
		return auditScoped(tx, info, &access.User.ID, &id, &access.Event.ID, "destek_talebi_acildi", "support_request",
			nil, &AuditState{TeamID: &tid, SupportRequestID: &id, SupportStatus: models.SupportStatusOpen})
	})
	return reqID, err
}

func resolveSupportStaffAccess(ctx context.Context, slug string) (models.Event, *models.User, bool, error) {
	event, user, err := loadEventBySlugForMember(ctx, slug)
	if err != nil {
		return models.Event{}, nil, false, err
	}
	isOrg, err := models.IsEventOrganizer(ctx, user, event.ID)
	if err != nil {
		return models.Event{}, nil, false, err
	}
	isInst, err := models.HasEventRole(ctx, user, event.ID, models.EventInstructor, models.EventAssistantInstructor)
	if err != nil {
		return models.Event{}, nil, false, err
	}
	if !isOrg && !isInst {
		return models.Event{}, nil, false, sql.ErrNoRows
	}
	if event.Status == models.EventDraft && !isOrg {
		return models.Event{}, nil, false, sql.ErrNoRows
	}
	return event, user, isOrg, nil
}

func (Jam) SupportQueue(ctx context.Context, slug string) (SupportQueueView, error) {
	event, user, isOrg, err := resolveSupportStaffAccess(ctx, slug)
	if err != nil {
		return SupportQueueView{}, err
	}
	rows, err := db.Select[SupportRequestView](ctx, `SELECT sr.id, sr.team_id, t.name AS team_name,
		sr.opened_by, uo.name AS opened_by_name,
		sr.assigned_to, coalesce(ua.name, '') AS assigned_name,
		sr.title, sr.body, sr.status, sr.created_at, sr.resolved_at
		FROM support_requests sr
		JOIN teams t ON t.event_id = sr.event_id AND t.id = sr.team_id
		JOIN users uo ON uo.id = sr.opened_by
		LEFT JOIN users ua ON ua.id = sr.assigned_to
		WHERE sr.event_id = ?
		ORDER BY CASE sr.status WHEN 'open' THEN 0 WHEN 'assigned' THEN 1 WHEN 'resolved' THEN 2 ELSE 3 END, sr.id DESC`, event.ID)
	if err != nil {
		return SupportQueueView{}, err
	}
	if rows == nil {
		rows = []SupportRequestView{}
	}
	return SupportQueueView{
		Event: EventSummary{
			ID:        event.ID,
			Slug:      event.Slug,
			Name:      event.Name,
			EventYear: event.EventYear,
			Status:    event.Status,
		},
		TimeZone:      eventTimeZone(ctx, event.ID),
		CurrentUserID: user.ID,
		IsOrganizer:   isOrg,
		Requests:      rows,
	}, nil
}

func (Jam) AssignSupportRequest(ctx context.Context, slug string, requestID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, user, _, err := resolveSupportStaffAccess(tx, slug)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte destek talebi güncellenemez.")
		}
		cur, err := db.SelectOne[struct {
			ID     int64
			TeamID int64
			Status string
		}](tx, `SELECT id, team_id, status FROM support_requests
			WHERE event_id = ? AND id = ? FOR UPDATE`, event.ID, requestID)
		if err != nil {
			return err
		}
		if cur.Status == models.SupportStatusResolved || cur.Status == models.SupportStatusClosed {
			return eventInput("status", "Çözülmüş veya kapanmış destek talebi üstlenilemez.")
		}
		if _, err := db.Exec(tx, `UPDATE support_requests SET assigned_to = ?, status = 'assigned'
			WHERE event_id = ? AND id = ?`, user.ID, event.ID, requestID); err != nil {
			return err
		}
		return auditScoped(tx, info, &user.ID, &requestID, &event.ID, "destek_talebi_ustlenildi", "support_request",
			&AuditState{SupportStatus: cur.Status},
			&AuditState{TeamID: &cur.TeamID, SupportRequestID: &requestID, SupportStatus: models.SupportStatusAssigned})
	})
}

func (Jam) ResolveSupportRequest(ctx context.Context, slug string, requestID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, user, _, err := resolveSupportStaffAccess(tx, slug)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte destek talebi güncellenemez.")
		}
		cur, err := db.SelectOne[struct {
			ID         int64
			TeamID     int64
			Status     string
			AssignedTo *int64
		}](tx, `SELECT id, team_id, status, assigned_to FROM support_requests
			WHERE event_id = ? AND id = ? FOR UPDATE`, event.ID, requestID)
		if err != nil {
			return err
		}
		if cur.Status == models.SupportStatusResolved || cur.Status == models.SupportStatusClosed {
			return eventInput("status", "Bu destek talebi zaten çözülmüş.")
		}
		assignedTo := user.ID
		if cur.AssignedTo != nil {
			assignedTo = *cur.AssignedTo
		}
		if _, err := db.Exec(tx, `UPDATE support_requests SET status = 'resolved', assigned_to = ?, resolved_at = ?
			WHERE event_id = ? AND id = ?`, assignedTo, date.Now(tx), event.ID, requestID); err != nil {
			return err
		}
		return auditScoped(tx, info, &user.ID, &requestID, &event.ID, "destek_talebi_cozuldu", "support_request",
			&AuditState{SupportStatus: cur.Status},
			&AuditState{TeamID: &cur.TeamID, SupportRequestID: &requestID, SupportStatus: models.SupportStatusResolved})
	})
}

func (Jam) JamMonitoringOverview(ctx context.Context, eventID int64) (JamMonitoringView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return JamMonitoringView{}, err
	}
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ?", eventID)
	if err != nil {
		return JamMonitoringView{}, err
	}
	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, eventID)
	if err != nil {
		return JamMonitoringView{}, err
	}

	rows, err := db.Select[struct {
		TeamID           int64
		TeamName         string
		RepositoryURL    string
		MemberCount      int
		TasksOpen        int
		TasksInProgress  int
		TasksDone        int
		LastDevlogAt     *time.Time
		OpenSupportCount int
		GameID           *int64
		GameSlug         string
		GameStatus       string
		LastSubmittedAt  *time.Time
		SubmittedCount   int
		JuryVersionID    *int64
		JuryVersionNo    *int
		JuryVersionTitle string
	}](ctx, `SELECT t.id AS team_id, t.name AS team_name, coalesce(t.repository_url, '') AS repository_url,
		(SELECT COUNT(*)::int FROM team_members tm WHERE tm.event_id = t.event_id AND tm.team_id = t.id AND tm.left_at IS NULL) AS member_count,
		(SELECT COUNT(*)::int FROM team_tasks tt WHERE tt.event_id = t.event_id AND tt.team_id = t.id AND tt.status = 'open') AS tasks_open,
		(SELECT COUNT(*)::int FROM team_tasks tt WHERE tt.event_id = t.event_id AND tt.team_id = t.id AND tt.status = 'in_progress') AS tasks_in_progress,
		(SELECT COUNT(*)::int FROM team_tasks tt WHERE tt.event_id = t.event_id AND tt.team_id = t.id AND tt.status = 'done') AS tasks_done,
		(SELECT MAX(d.created_at) FROM devlogs d WHERE d.event_id = t.event_id AND d.team_id = t.id) AS last_devlog_at,
		(SELECT COUNT(*)::int FROM support_requests sr WHERE sr.event_id = t.event_id AND sr.team_id = t.id AND sr.status IN ('open', 'assigned')) AS open_support_count,
		g.id AS game_id,
		coalesce(g.slug, '') AS game_slug,
		coalesce(g.status, '') AS game_status,
		(SELECT MAX(gv.submitted_at) FROM game_versions gv WHERE gv.event_id = t.event_id AND gv.game_id = g.id AND gv.submitted_at IS NOT NULL) AS last_submitted_at,
		(SELECT COUNT(*)::int FROM game_versions gv WHERE gv.event_id = t.event_id AND gv.game_id = g.id AND gv.submitted_at IS NOT NULL) AS submitted_count,
		(SELECT gv.id FROM game_versions gv WHERE gv.event_id = t.event_id AND gv.game_id = g.id AND gv.is_jury_submission LIMIT 1) AS jury_version_id,
		(SELECT gv.version_no FROM game_versions gv WHERE gv.event_id = t.event_id AND gv.game_id = g.id AND gv.is_jury_submission LIMIT 1) AS jury_version_no,
		coalesce((SELECT gv.title FROM game_versions gv WHERE gv.event_id = t.event_id AND gv.game_id = g.id AND gv.is_jury_submission LIMIT 1), '') AS jury_version_title
		FROM teams t
		LEFT JOIN games g ON g.event_id = t.event_id AND g.team_id = t.id
		WHERE t.event_id = ? AND t.archived_at IS NULL
		ORDER BY t.id ASC`, eventID)
	if err != nil {
		return JamMonitoringView{}, err
	}

	verRows, err := db.Select[struct {
		GameID           int64
		ID               int64
		VersionNo        int
		Title            string
		SubmittedAt      time.Time
		IsJurySubmission bool
	}](ctx, `SELECT game_id, id, version_no, title, submitted_at, is_jury_submission
		FROM game_versions
		WHERE event_id = ? AND submitted_at IS NOT NULL
		ORDER BY version_no DESC`, eventID)
	if err != nil {
		return JamMonitoringView{}, err
	}
	versionsByGame := make(map[int64][]MonitoringVersionOption)
	for _, v := range verRows {
		versionsByGame[v.GameID] = append(versionsByGame[v.GameID], MonitoringVersionOption{
			ID:               v.ID,
			VersionNo:        v.VersionNo,
			Title:            v.Title,
			SubmittedAt:      v.SubmittedAt,
			IsJurySubmission: v.IsJurySubmission,
		})
	}

	teams := make([]MonitoringTeamRow, 0, len(rows))
	for _, r := range rows {
		stage := "taslak"
		if r.GameID != nil {
			switch {
			case r.GameStatus == models.GameStatusPublished:
				stage = "yayinda"
			case r.JuryVersionID != nil:
				stage = "juri_secildi"
			case r.SubmittedCount > 0:
				stage = "teslim_edildi"
			default:
				stage = "taslak"
			}
		}
		var subVers []MonitoringVersionOption
		if r.GameID != nil {
			subVers = versionsByGame[*r.GameID]
		}
		if subVers == nil {
			subVers = []MonitoringVersionOption{}
		}
		teams = append(teams, MonitoringTeamRow{
			TeamID:            r.TeamID,
			TeamName:          r.TeamName,
			RepositoryURL:     r.RepositoryURL,
			MemberCount:       r.MemberCount,
			TasksOpen:         r.TasksOpen,
			TasksInProgress:   r.TasksInProgress,
			TasksDone:         r.TasksDone,
			LastDevlogAt:      r.LastDevlogAt,
			OpenSupportCount:  r.OpenSupportCount,
			GameID:            r.GameID,
			GameSlug:          r.GameSlug,
			GameStatus:        r.GameStatus,
			SubmissionStage:   stage,
			LastSubmittedAt:   r.LastSubmittedAt,
			SubmittedCount:    r.SubmittedCount,
			JuryVersionID:     r.JuryVersionID,
			JuryVersionNo:     r.JuryVersionNo,
			JuryVersionTitle:  r.JuryVersionTitle,
			SubmittedVersions: subVers,
		})
	}

	return JamMonitoringView{
		Event:                       event,
		TimeZone:                    eventTimeZone(ctx, eventID),
		JamStartsAt:                 event.JamStartsAt,
		EffectiveSubmissionDeadline: deadline,
		ServerNow:                   date.Now(ctx),
		Teams:                       teams,
	}, nil
}

// teamGameSummaryForWorkspace takım çalışma alanında oyunun kısa durumunu gösterir.
type TeamGameSummary struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Status        string `json:"status"`
	VersionCount  int    `json:"version_count"`
	HasJuryChoice bool   `json:"has_jury_choice"`
}

func loadTeamGameSummary(ctx context.Context, eventID, teamID int64) (*TeamGameSummary, error) {
	row, err := db.SelectOne[TeamGameSummary](ctx, `SELECT g.id, g.slug, g.status,
		(SELECT COUNT(*)::int FROM game_versions gv WHERE gv.event_id = g.event_id AND gv.game_id = g.id AND gv.submitted_at IS NOT NULL) AS version_count,
		EXISTS (SELECT 1 FROM game_versions gv WHERE gv.event_id = g.event_id AND gv.game_id = g.id AND gv.is_jury_submission) AS has_jury_choice
		FROM games g
		WHERE g.event_id = ? AND g.team_id = ?`, eventID, teamID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}
