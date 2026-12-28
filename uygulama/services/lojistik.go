package services

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Lojistik struct{}

type LogisticsMeal struct {
	ID                int64     `json:"id"`
	ServedAt          time.Time `json:"served_at"`
	Kind              string    `json:"kind"`
	Headcount         int       `json:"headcount"`
	Note              string    `json:"note"`
	ResponsibleUserID *int64    `json:"responsible_user_id"`
	ResponsibleName   string    `json:"responsible_name"`
}

type LogisticsWorkspace struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity int    `json:"capacity"`
}

type LogisticsAllocation struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	TeamID      int64     `json:"team_id"`
	TeamName    string    `json:"team_name"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	MemberCount int       `json:"member_count"`
}

type LogisticsPage struct {
	Event       EventSummary              `json:"event"`
	TimeZone    string                    `json:"time_zone"`
	Meals       []LogisticsMeal           `json:"meals"`
	Workspaces  []LogisticsWorkspace      `json:"workspaces"`
	Allocations []LogisticsAllocation     `json:"allocations"`
	Organizers  []InventoryAssigneeOption `json:"organizers"`
	Teams       []InventoryAssigneeOption `json:"teams"`
	ReadOnly    bool                      `json:"read_only"`
}

func (Lojistik) Page(ctx context.Context, eventID int64) (LogisticsPage, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return LogisticsPage{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	meals, err := db.Select[LogisticsMeal](ctx, `SELECT e.id, e.served_at, e.kind, e.headcount, e.note,
		e.responsible_user_id, COALESCE((
			SELECT m.public_name FROM event_memberships m
			WHERE m.event_id = e.event_id AND m.user_id = e.responsible_user_id AND m.role = 'organizer'
			ORDER BY m.revoked_at DESC NULLS FIRST, m.id DESC LIMIT 1
		), '') AS responsible_name
		FROM event_meals e WHERE e.event_id = ? ORDER BY e.served_at, e.id`, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	workspaces, err := db.Select[LogisticsWorkspace](ctx, `SELECT id, name, location, capacity FROM event_workspaces
		WHERE event_id = ? ORDER BY name, id`, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	allocations, err := db.Select[LogisticsAllocation](ctx, `SELECT a.id, a.workspace_id, a.team_id, t.name AS team_name,
		a.starts_at, a.ends_at, (SELECT count(*) FROM team_members m
			WHERE m.event_id = a.event_id AND m.team_id = a.team_id AND m.left_at IS NULL) AS member_count
		FROM workspace_allocations a JOIN teams t ON t.event_id = a.event_id AND t.id = a.team_id
		WHERE a.event_id = ? ORDER BY a.workspace_id, a.starts_at, a.id`, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	organizers, err := db.Select[InventoryAssigneeOption](ctx, `SELECT m.user_id AS id, m.public_name AS name
		FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'organizer' AND m.revoked_at IS NULL AND u.is_active ORDER BY m.public_name, m.user_id`, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	teams, err := db.Select[InventoryAssigneeOption](ctx, `SELECT id, name FROM teams
		WHERE event_id = ? ORDER BY name, id`, eventID)
	if err != nil {
		return LogisticsPage{}, err
	}
	zone := eventTimeZone(ctx, eventID)
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return LogisticsPage{}, err
	}
	for i := range meals {
		meals[i].ServedAt = meals[i].ServedAt.In(loc)
	}
	for i := range allocations {
		allocations[i].StartsAt = allocations[i].StartsAt.In(loc)
		allocations[i].EndsAt = allocations[i].EndsAt.In(loc)
	}
	return LogisticsPage{
		Event: event, TimeZone: zone, ReadOnly: event.Status == models.EventArchived,
		Meals: append([]LogisticsMeal{}, meals...), Workspaces: append([]LogisticsWorkspace{}, workspaces...),
		Allocations: append([]LogisticsAllocation{}, allocations...), Organizers: append([]InventoryAssigneeOption{}, organizers...),
		Teams: append([]InventoryAssigneeOption{}, teams...),
	}, nil
}

type LogisticsMealInput struct {
	ServedAt          string `json:"served_at"`
	Kind              string `json:"kind"`
	Headcount         string `json:"headcount"`
	Note              string `json:"note"`
	ResponsibleUserID string `json:"responsible_user_id"`
}

func (Lojistik) SaveMeal(ctx context.Context, eventID, id int64, in LogisticsMealInput) error {
	return writeLogistics(ctx, eventID, id, "event_meals", false, func(tx context.Context, actorID int64) (int64, error) {
		servedAt, err := logisticsTime("served_at", in.ServedAt, eventTimeZone(tx, eventID))
		if err != nil {
			return 0, err
		}
		switch in.Kind {
		case "kahvalti", "ogle", "aksam", "ara_ogun", "ikram":
		default:
			return 0, eventInput("kind", "Geçerli bir öğün seçin.")
		}
		headcount, err := strconv.Atoi(in.Headcount)
		if err != nil || headcount < 1 || headcount > 10000 {
			return 0, eventInput("headcount", "Kişi sayısı 1 ile 10.000 arasında olmalı.")
		}
		note, err := cleanText("note", in.Note, 500, false, "Not")
		if err != nil {
			return 0, err
		}
		var responsible *int64
		if in.ResponsibleUserID != "" {
			value, err := strconv.ParseInt(in.ResponsibleUserID, 10, 64)
			if err != nil || value < 1 {
				return 0, eventInput("responsible_user_id", "Geçerli bir organizatör seçin.")
			}
			responsible = &value
		}
		if id == 0 {
			return db.SelectOne[int64](tx, `INSERT INTO event_meals
				(event_id, served_at, kind, headcount, note, responsible_user_id, created_by, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
				eventID, servedAt, in.Kind, headcount, note, responsible, actorID, date.Now(tx))
		}
		return db.SelectOne[int64](tx, `UPDATE event_meals SET served_at = ?, kind = ?, headcount = ?,
			note = ?, responsible_user_id = ? WHERE event_id = ? AND id = ? RETURNING id`,
			servedAt, in.Kind, headcount, note, responsible, eventID, id)
	})
}

type LogisticsWorkspaceInput struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	Capacity string `json:"capacity"`
}

func (Lojistik) SaveWorkspace(ctx context.Context, eventID, id int64, in LogisticsWorkspaceInput) error {
	return writeLogistics(ctx, eventID, id, "event_workspaces", false, func(tx context.Context, _ int64) (int64, error) {
		name, err := cleanText("name", in.Name, 100, true, "Alan adı")
		if err != nil {
			return 0, err
		}
		location, err := cleanText("location", in.Location, 200, false, "Konum")
		if err != nil {
			return 0, err
		}
		capacity, err := strconv.Atoi(in.Capacity)
		if err != nil || capacity < 1 || capacity > 1000 {
			return 0, eventInput("capacity", "Kapasite 1 ile 1.000 arasında olmalı.")
		}
		if id == 0 {
			return db.SelectOne[int64](tx, `INSERT INTO event_workspaces (event_id, name, location, capacity)
				VALUES (?, ?, ?, ?) RETURNING id`, eventID, name, location, capacity)
		}
		return db.SelectOne[int64](tx, `UPDATE event_workspaces SET name = ?, location = ?, capacity = ?
			WHERE event_id = ? AND id = ? RETURNING id`, name, location, capacity, eventID, id)
	})
}

type LogisticsAllocationInput struct {
	WorkspaceID string `json:"workspace_id"`
	TeamID      string `json:"team_id"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
}

func (Lojistik) SaveAllocation(ctx context.Context, eventID, id int64, in LogisticsAllocationInput) error {
	return writeLogistics(ctx, eventID, id, "workspace_allocations", false, func(tx context.Context, _ int64) (int64, error) {
		workspaceID, err := strconv.ParseInt(in.WorkspaceID, 10, 64)
		if err != nil || workspaceID < 1 {
			return 0, eventInput("workspace_id", "Geçerli bir alan seçin.")
		}
		teamID, err := strconv.ParseInt(in.TeamID, 10, 64)
		if err != nil || teamID < 1 {
			return 0, eventInput("team_id", "Geçerli bir takım seçin.")
		}
		if err := requireLogisticsRecord(tx, "event_workspaces", eventID, workspaceID); err != nil {
			return 0, err
		}
		if err := requireLogisticsRecord(tx, "teams", eventID, teamID); err != nil {
			return 0, err
		}
		zone := eventTimeZone(tx, eventID)
		startsAt, err := logisticsTime("starts_at", in.StartsAt, zone)
		if err != nil {
			return 0, err
		}
		endsAt, err := logisticsTime("ends_at", in.EndsAt, zone)
		if err != nil {
			return 0, err
		}
		if !endsAt.After(startsAt) {
			return 0, eventInput("ends_at", "Bitiş, başlangıçtan sonra olmalı.")
		}
		if id == 0 {
			return db.SelectOne[int64](tx, `INSERT INTO workspace_allocations (event_id, workspace_id, team_id, starts_at, ends_at)
				VALUES (?, ?, ?, ?, ?) RETURNING id`, eventID, workspaceID, teamID, startsAt, endsAt)
		}
		return db.SelectOne[int64](tx, `UPDATE workspace_allocations SET workspace_id = ?, team_id = ?, starts_at = ?, ends_at = ?
			WHERE event_id = ? AND id = ? RETURNING id`, workspaceID, teamID, startsAt, endsAt, eventID, id)
	})
}

func (Lojistik) DeleteMeal(ctx context.Context, eventID, id int64) error {
	return deleteLogistics(ctx, eventID, id, "event_meals")
}

func (Lojistik) DeleteWorkspace(ctx context.Context, eventID, id int64) error {
	return deleteLogistics(ctx, eventID, id, "event_workspaces")
}

func (Lojistik) DeleteAllocation(ctx context.Context, eventID, id int64) error {
	return deleteLogistics(ctx, eventID, id, "workspace_allocations")
}

func deleteLogistics(ctx context.Context, eventID, id int64, table string) error {
	return writeLogistics(ctx, eventID, id, table, true, func(tx context.Context, _ int64) (int64, error) {
		return db.SelectOne[int64](tx, "DELETE FROM "+table+" WHERE event_id = ? AND id = ? RETURNING id", eventID, id)
	})
}

// Tablo adları yalnız bu dosyadaki sabit çağrılardan gelir.
func requireLogisticsRecord(ctx context.Context, table string, eventID, id int64) error {
	found, err := db.SelectOne[bool](ctx, "SELECT EXISTS (SELECT 1 FROM "+table+" WHERE event_id = ? AND id = ?)", eventID, id)
	if err == nil && !found {
		return auth.DenyAsNotFound()
	}
	return err
}

func writeLogistics(ctx context.Context, eventID, id int64, table string, deleting bool, write func(context.Context, int64) (int64, error)) error {
	err := db.Transaction(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		action := "olusturuldu"
		if id != 0 {
			if err := requireLogisticsRecord(tx, table, eventID, id); err != nil {
				return err
			}
			action = "guncellendi"
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlik değiştirilemez.")
		}
		if deleting {
			action = "silindi"
		}
		savedID, err := write(tx, actor.ID)
		if err != nil {
			return err
		}
		return eventAudit(tx, eventID, savedID, table+"_"+action, table, nil, nil)
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.ConstraintName {
	case "event_meals_responsible_active":
		return eventInput("responsible_user_id", "Sorumlu, etkinliğin aktif organizatörü olmalı.")
	case "event_workspaces_name_unique":
		return eventInput("name", "Bu adla bir alan zaten var.")
	case "event_workspaces_allocated_capacity":
		return eventInput("capacity", "Kapasite, tahsisli bir takımın aktif üye sayısının altına düşürülemez.")
	case "workspace_allocations_capacity":
		return eventInput("workspace_id", "Takımın aktif üye sayısı alanın kapasitesini aşıyor.")
	case "workspace_allocations_workspace_overlap":
		return eventInput("starts_at", "Bu saatlerde alanın başka bir tahsisi var.")
	case "workspace_allocations_team_overlap":
		return eventInput("starts_at", "Bu saatlerde takımın başka bir tahsisi var.")
	case "workspace_allocations_workspace_fk":
		if deleting {
			return eventInput("workspace_id", "Tahsisli alan silinemez. Önce tahsisleri silin.")
		}
		return auth.DenyAsNotFound()
	case "workspace_allocations_team_fk":
		return auth.DenyAsNotFound()
	}
	return err
}

func logisticsTime(field, value, zone string) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, err
	}
	layout := "2006-01-02T15:04"
	if len(value) == len("2006-01-02T15:04:05") {
		layout = "2006-01-02T15:04:05"
	}
	at, err := time.ParseInLocation(layout, value, loc)
	if err != nil || at.Year() < 1 || at.Format(layout) != value {
		return time.Time{}, eventInput(field, "Etkinliğin saat diliminde geçerli bir tarih ve saat girin.")
	}
	return at, nil
}

type TeamWorkspaceAllocation struct {
	Name     string    `json:"name"`
	Location string    `json:"location"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Capacity int       `json:"capacity"`
}

func currentTeamWorkspace(ctx context.Context, eventID, teamID int64, now time.Time) (*TeamWorkspaceAllocation, error) {
	allocation, err := db.SelectOne[TeamWorkspaceAllocation](ctx, `SELECT w.name, w.location, w.capacity, a.starts_at, a.ends_at
		FROM workspace_allocations a JOIN event_workspaces w ON w.event_id = a.event_id AND w.id = a.workspace_id
		WHERE a.event_id = ? AND a.team_id = ? AND a.ends_at > ?
		ORDER BY a.starts_at, a.id LIMIT 1`, eventID, teamID, now)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &allocation, nil
}
