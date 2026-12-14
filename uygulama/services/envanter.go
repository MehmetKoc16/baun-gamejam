package services

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Envanter struct{}

type InventoryItemView struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Category          string `json:"category"`
	Unit              string `json:"unit"`
	TotalQuantity     int    `json:"total_quantity"`
	AvailableQuantity int    `json:"available_quantity"`
	AssignedQuantity  int    `json:"assigned_quantity"`
}

type InventoryAssignmentView struct {
	ID           int64      `json:"id"`
	ItemID       int64      `json:"item_id"`
	ItemName     string     `json:"item_name"`
	Quantity     int        `json:"quantity"`
	AssigneeKind string     `json:"assignee_kind"`
	AssigneeName string     `json:"assignee_name"`
	Note         string     `json:"note"`
	AssignedAt   time.Time  `json:"assigned_at"`
	ReturnedAt   *time.Time `json:"returned_at"`
	ReturnNote   *string    `json:"return_note"`
}

type InventoryMovementView struct {
	ID         int64     `json:"id"`
	ItemName   string    `json:"item_name"`
	Kind       string    `json:"kind"`
	Quantity   int       `json:"quantity"`
	Reason     string    `json:"reason"`
	ActorName  string    `json:"actor_name"`
	OccurredAt time.Time `json:"occurred_at"`
}

type InventoryAssigneeOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type InventoryPage struct {
	Event       EventSummary              `json:"event"`
	TimeZone    string                    `json:"time_zone"`
	Items       []InventoryItemView       `json:"items"`
	Assignments []InventoryAssignmentView `json:"assignments"`
	Movements   []InventoryMovementView   `json:"movements"`
	People      []InventoryAssigneeOption `json:"people"`
	Teams       []InventoryAssigneeOption `json:"teams"`
	ReadOnly    bool                      `json:"read_only"`
}

func (Envanter) Page(ctx context.Context, eventID int64) (InventoryPage, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return InventoryPage{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	items, err := db.Select[InventoryItemView](ctx, `SELECT id, name, category, unit, total_quantity, available_quantity,
		total_quantity - available_quantity AS assigned_quantity FROM inventory_items WHERE event_id = ? ORDER BY category, name`, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	assignments, err := db.Select[InventoryAssignmentView](ctx, `SELECT a.id, a.item_id, i.name AS item_name, a.quantity,
		CASE WHEN a.assignee_team_id IS NULL THEN 'kisi' ELSE 'takim' END AS assignee_kind,
		COALESCE(t.name, (SELECT m.public_name FROM event_memberships m WHERE m.event_id = a.event_id
			AND m.user_id = a.assignee_user_id ORDER BY m.revoked_at NULLS FIRST, m.id LIMIT 1), u.name) AS assignee_name,
		a.note, a.assigned_at, a.returned_at, a.return_note
		FROM inventory_assignments a
		JOIN inventory_items i ON i.event_id = a.event_id AND i.id = a.item_id
		LEFT JOIN teams t ON t.event_id = a.event_id AND t.id = a.assignee_team_id
		LEFT JOIN users u ON u.id = a.assignee_user_id
		WHERE a.event_id = ? ORDER BY a.returned_at IS NOT NULL, a.assigned_at DESC, a.id DESC LIMIT 200`, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	movements, err := db.Select[InventoryMovementView](ctx, `SELECT v.id, i.name AS item_name, v.kind, v.quantity, v.reason,
		u.name AS actor_name, v.occurred_at FROM inventory_movements v
		JOIN inventory_items i ON i.event_id = v.event_id AND i.id = v.item_id
		JOIN users u ON u.id = v.actor_user_id WHERE v.event_id = ? ORDER BY v.id DESC LIMIT 100`, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	people, err := db.Select[InventoryAssigneeOption](ctx, `SELECT DISTINCT ON (m.user_id) m.user_id AS id, m.public_name AS name
		FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.revoked_at IS NULL AND u.is_active
			AND m.role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant')
		ORDER BY m.user_id, m.public_name`, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	teams, err := db.Select[InventoryAssigneeOption](ctx, `SELECT id, name FROM teams WHERE event_id = ? AND archived_at IS NULL ORDER BY name`, eventID)
	if err != nil {
		return InventoryPage{}, err
	}
	return InventoryPage{
		Event: event, TimeZone: eventTimeZone(ctx, eventID),
		Items: append([]InventoryItemView{}, items...), Assignments: append([]InventoryAssignmentView{}, assignments...),
		Movements: append([]InventoryMovementView{}, movements...), People: append([]InventoryAssigneeOption{}, people...),
		Teams: append([]InventoryAssigneeOption{}, teams...), ReadOnly: event.Status == models.EventArchived,
	}, nil
}

func validQuantity(field string, q int) error {
	if q <= 0 || q > models.MaxInventoryMove {
		return eventInput(field, "Miktar 1 ile 100000 arasında bir tam sayı olmalıdır.")
	}
	return nil
}

func (Envanter) CreateItem(ctx context.Context, eventID int64, name, category, unit string, initial int, info IstekBilgisi) (int64, error) {
	var err error
	if name, err = cleanText("name", name, 150, true, "Malzeme adı"); err != nil {
		return 0, err
	}
	if category, err = cleanText("category", category, 80, false, "Kategori"); err != nil {
		return 0, err
	}
	if unit, err = cleanText("unit", unit, 20, false, "Birim"); err != nil {
		return 0, err
	}
	if unit == "" {
		unit = "adet"
	}
	if initial < 0 || initial > models.MaxInventoryMove {
		return 0, eventInput("quantity", "Başlangıç stoku 0 ile 100000 arasında olmalıdır.")
	}
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		now := date.Now(tx)
		id, err := db.SelectOne[int64](tx, `INSERT INTO inventory_items (event_id, name, category, unit, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?) RETURNING id`, eventID, name, category, unit, actor.ID, now)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("name", "Bu adla bir envanter kalemi zaten var.")
		}
		if err != nil {
			return 0, err
		}
		if initial > 0 {
			if _, err := db.Exec(tx, `INSERT INTO inventory_movements (event_id, item_id, kind, quantity, reason, actor_user_id, occurred_at)
				VALUES (?, ?, 'stok_giris', ?, 'İlk stok', ?, ?)`, eventID, id, initial, actor.ID, now); err != nil {
				return 0, err
			}
		}
		return id, auditScoped(tx, info, &actor.ID, &id, &eventID, "envanter_kalemi_eklendi", "inventory_item", nil,
			&AuditState{InventoryItemID: &id, Quantity: &initial})
	})
}

func (Envanter) AddMovement(ctx context.Context, eventID, itemID int64, kind string, quantity int, reason string, info IstekBilgisi) error {
	if kind != models.InventoryStockIn && kind != models.InventoryStockOut {
		return eventInput("kind", "Hareket türü stok girişi veya stok çıkışı olmalıdır.")
	}
	if err := validQuantity("quantity", quantity); err != nil {
		return err
	}
	reason, err := cleanText("reason", reason, 300, kind == models.InventoryStockOut, "Gerekçe")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM inventory_items WHERE event_id = ? AND id = ?`, eventID, itemID); err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO inventory_movements (event_id, item_id, kind, quantity, reason, actor_user_id, occurred_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`, eventID, itemID, kind, quantity, reason, actor.ID, date.Now(tx))
		if isSQLState(err, "23514") {
			return eventInput("quantity", "Stok yetersiz: çıkış, depoda kalan (zimmetlenmemiş) miktarı aşamaz.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "envanter_hareketi_eklendi", "inventory_movement", nil,
			&AuditState{InventoryItemID: &itemID, Quantity: &quantity, Category: kind})
	})
}

type InventoryAssignInput struct {
	Quantity int
	UserID   int64
	TeamID   int64
	Note     string
}

// Assign zimmeti kaydeder. Stok düşümü DB trigger'ında tek UPDATE ile yapılır; eş zamanlı iki
// zimmet aynı malzeme satırında sıraya girer ve stok sıfırın altına inerse CHECK reddeder.
func (Envanter) Assign(ctx context.Context, eventID, itemID int64, in InventoryAssignInput, info IstekBilgisi) (int64, error) {
	if err := validQuantity("quantity", in.Quantity); err != nil {
		return 0, err
	}
	if (in.UserID == 0) == (in.TeamID == 0) {
		return 0, eventInput("assignee", "Zimmet için bir kişi veya bir takım seçin.")
	}
	note, err := cleanText("note", in.Note, 300, false, "Not")
	if err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		available, err := db.SelectOne[int](tx, `SELECT available_quantity FROM inventory_items
			WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, itemID)
		if err != nil {
			return 0, err
		}
		if available < in.Quantity {
			return 0, eventInput("quantity", "Stok yetersiz: zimmet, depoda kalan miktarı aşamaz.")
		}
		var user, team *int64
		if in.UserID != 0 {
			ok, err := models.HasEventRole(tx, &models.User{ID: in.UserID, IsActive: true}, eventID, models.EventOrganizer,
				models.EventInstructor, models.EventAssistantInstructor, models.EventJudge, models.EventParticipant)
			if err != nil {
				return 0, err
			}
			if !ok {
				return 0, eventInput("assignee", "Zimmet yalnız etkinliğin aktif üyesine verilir.")
			}
			user = &in.UserID
		} else {
			ok, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM teams WHERE event_id = ? AND id = ? AND archived_at IS NULL)`,
				eventID, in.TeamID)
			if err != nil {
				return 0, err
			}
			if !ok {
				return 0, eventInput("assignee", "Seçilen takım bu etkinlikte bulunamadı.")
			}
			team = &in.TeamID
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO inventory_assignments
			(event_id, item_id, quantity, assignee_user_id, assignee_team_id, note, assigned_by, assigned_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`, eventID, itemID, in.Quantity, user, team, note, actor.ID, date.Now(tx))
		if isSQLState(err, "23514") {
			return 0, eventInput("quantity", "Zimmet kaydedilemedi: stok veya alıcı koşulu sağlanmıyor.")
		}
		if err != nil {
			return 0, err
		}
		return id, auditScoped(tx, info, &actor.ID, &id, &eventID, "zimmet_verildi", "inventory_assignment", nil,
			&AuditState{InventoryItemID: &itemID, AssignmentID: &id, Quantity: &in.Quantity, TeamID: team})
	})
}

func (Envanter) Return(ctx context.Context, eventID, assignmentID int64, note string, info IstekBilgisi) error {
	note, err := cleanText("return_note", note, 300, false, "İade notu")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockOrganizerWriteEvent(tx, eventID)
		if err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			ItemID     int64
			Quantity   int
			ReturnedAt *time.Time
		}](tx, `SELECT item_id, quantity, returned_at FROM inventory_assignments WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, assignmentID)
		if err != nil {
			return err
		}
		if row.ReturnedAt != nil {
			return eventInput("assignment", "Bu zimmet zaten iade edildi.")
		}
		if _, err := db.Exec(tx, `UPDATE inventory_assignments SET returned_at = ?, returned_by = ?, return_note = ?
			WHERE event_id = ? AND id = ?`, date.Now(tx), actor.ID, note, eventID, assignmentID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &assignmentID, &eventID, "zimmet_iade_alindi", "inventory_assignment", nil,
			&AuditState{InventoryItemID: &row.ItemID, AssignmentID: &assignmentID, Quantity: &row.Quantity})
	})
}
