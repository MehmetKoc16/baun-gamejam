package services

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Gorev struct{}

type OrganizerTaskInput struct {
	Title       string
	Description string
	AssigneeID  int64
	DueAt       *time.Time
	Status      string
}

type OrganizerTaskHistory struct {
	FromStatus   *string   `json:"from_status"`
	ToStatus     string    `json:"to_status"`
	AssigneeName *string   `json:"assignee_name"`
	ActorName    string    `json:"actor_name"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type OrganizerTaskView struct {
	ID           int64                           `json:"id"`
	Title        string                          `json:"title"`
	Description  string                          `json:"description"`
	AssigneeID   *int64                          `json:"assignee_id"`
	AssigneeName *string                         `json:"assignee_name"`
	DueAt        *time.Time                      `json:"due_at"`
	Status       string                          `json:"status"`
	IsOverdue    bool                            `json:"is_overdue"`
	CreatedAt    time.Time                       `json:"created_at"`
	CompletedAt  *time.Time                      `json:"completed_at"`
	History      db.JSON[[]OrganizerTaskHistory] `json:"history"`
}

type OrganizerTaskPage struct {
	Event      EventSummary              `json:"event"`
	TimeZone   string                    `json:"time_zone"`
	Tasks      []OrganizerTaskView       `json:"tasks"`
	Organizers []InventoryAssigneeOption `json:"organizers"`
	Statuses   []string                  `json:"statuses"`
	ReadOnly   bool                      `json:"read_only"`
}

func (Gorev) Page(ctx context.Context, eventID int64) (OrganizerTaskPage, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return OrganizerTaskPage{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return OrganizerTaskPage{}, err
	}
	tasks, err := db.Select[OrganizerTaskView](ctx, `SELECT t.id, t.title, t.description, t.assignee_user_id AS assignee_id,
		(SELECT m.public_name FROM event_memberships m WHERE m.event_id = t.event_id AND m.user_id = t.assignee_user_id
			AND m.role = 'organizer' ORDER BY m.revoked_at NULLS FIRST, m.id LIMIT 1) AS assignee_name,
		t.due_at, t.status, (t.due_at IS NOT NULL AND t.due_at < ? AND t.status IN ('acik', 'devam')) AS is_overdue,
		t.created_at, t.completed_at,
		COALESCE((SELECT jsonb_agg(jsonb_build_object('from_status', h.from_status, 'to_status', h.to_status,
			'assignee_name', (SELECT m.public_name FROM event_memberships m WHERE m.event_id = h.event_id
				AND m.user_id = h.assignee_user_id AND m.role = 'organizer' ORDER BY m.id LIMIT 1),
			'actor_name', u.name, 'occurred_at', h.occurred_at) ORDER BY h.id)
			FROM organizer_task_events h JOIN users u ON u.id = h.actor_user_id
			WHERE h.event_id = t.event_id AND h.task_id = t.id), '[]') AS history
		FROM organizer_tasks t WHERE t.event_id = ?
		ORDER BY array_position(ARRAY['devam','acik','tamamlandi','iptal'], t.status), t.due_at NULLS LAST, t.id`,
		date.Now(ctx), eventID)
	if err != nil {
		return OrganizerTaskPage{}, err
	}
	organizers, err := db.Select[InventoryAssigneeOption](ctx, `SELECT m.user_id AS id, m.public_name AS name
		FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'organizer' AND m.revoked_at IS NULL AND u.is_active ORDER BY m.public_name`, eventID)
	if err != nil {
		return OrganizerTaskPage{}, err
	}
	return OrganizerTaskPage{Event: event, TimeZone: eventTimeZone(ctx, eventID), Tasks: append([]OrganizerTaskView{}, tasks...),
		Organizers: append([]InventoryAssigneeOption{}, organizers...), Statuses: models.TaskStatuses,
		ReadOnly: event.Status == models.EventArchived}, nil
}

func validateTask(tx context.Context, eventID int64, in *OrganizerTaskInput) error {
	var err error
	if in.Title, err = cleanText("title", in.Title, 150, true, "Görev başlığı"); err != nil {
		return err
	}
	if in.Description, err = cleanText("description", in.Description, 2000, false, "Açıklama"); err != nil {
		return err
	}
	if in.Status == "" {
		in.Status = models.TaskOpen
	}
	if !slices.Contains(models.TaskStatuses, in.Status) {
		return eventInput("status", "Geçerli bir görev durumu seçin.")
	}
	if in.AssigneeID != 0 {
		ok, err := models.IsEventOrganizer(tx, &models.User{ID: in.AssigneeID, IsActive: true}, eventID)
		if err != nil {
			return err
		}
		active, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = ? AND is_active)`, in.AssigneeID)
		if err != nil {
			return err
		}
		if !ok || !active {
			return eventInput("assignee_id", "Görev yalnız etkinliğin aktif organizatörüne atanabilir.")
		}
	}
	return nil
}

func taskAssignee(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

func (Gorev) Create(ctx context.Context, eventID int64, in OrganizerTaskInput, info IstekBilgisi) (int64, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		in.Status = models.TaskOpen
		if err := validateTask(tx, eventID, &in); err != nil {
			return 0, err
		}
		now := date.Now(tx)
		id, err := db.SelectOne[int64](tx, `INSERT INTO organizer_tasks
			(event_id, title, description, assignee_user_id, due_at, status, created_by, created_at, updated_by, updated_at)
			VALUES (?, ?, ?, ?, ?, 'acik', ?, ?, ?, ?) RETURNING id`,
			eventID, in.Title, in.Description, taskAssignee(in.AssigneeID), in.DueAt, actor.ID, now, actor.ID, now)
		if err != nil {
			return 0, err
		}
		return id, auditScoped(tx, info, &actor.ID, &id, &eventID, "organizator_gorevi_olusturuldu", "organizer_task", nil,
			&AuditState{TaskStatus: models.TaskOpen})
	})
}

func (Gorev) Update(ctx context.Context, eventID, taskID int64, in OrganizerTaskInput, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return err
		}
		before, err := db.SelectOne[string](tx, `SELECT status FROM organizer_tasks WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, taskID)
		if err != nil {
			return err
		}
		if err := validateTask(tx, eventID, &in); err != nil {
			return err
		}
		now := date.Now(tx)
		var completed *time.Time
		if in.Status == models.TaskDone {
			completed = &now
		}
		if _, err := db.Exec(tx, `UPDATE organizer_tasks SET title = ?, description = ?, assignee_user_id = ?, due_at = ?,
			status = ?, completed_at = CASE WHEN ? = 'tamamlandi' THEN COALESCE(completed_at, ?) ELSE NULL END,
			updated_by = ?, updated_at = ? WHERE event_id = ? AND id = ?`,
			in.Title, in.Description, taskAssignee(in.AssigneeID), in.DueAt, in.Status, in.Status, completed,
			actor.ID, now, eventID, taskID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &taskID, &eventID, "organizator_gorevi_guncellendi", "organizer_task",
			&AuditState{TaskStatus: before}, &AuditState{TaskStatus: in.Status})
	})
}
