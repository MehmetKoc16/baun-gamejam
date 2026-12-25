package services

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Etkinlik struct{}

type EventInputError struct {
	Field   string
	Message string
}

func (e *EventInputError) Error() string { return e.Message }

func eventInput(field, message string) error {
	return &EventInputError{Field: field, Message: message}
}

type EventSummary struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	EventYear int    `json:"event_year"`
	Status    string `json:"status"`
}

type PublicSummary struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	EventYear int    `json:"event_year"`
}

type PublicEvent struct {
	PublicSummary
	Description                 string              `json:"description"`
	Location                    string              `json:"location"`
	Rules                       string              `json:"rules"`
	TimeZone                    string              `json:"time_zone"`
	EffectiveSubmissionDeadline time.Time           `json:"effective_submission_deadline"`
	Theme                       *RevealedThemeView  `json:"theme"`
	VisualTheme                 *VisualThemeView    `json:"visual_theme"`
	Sponsors                    []PublicSponsorView `json:"sponsors"`
	models.EventDates
}

const eventDateColumns = `application_opens_at, application_closes_at, training_starts_at, training_ends_at,
	jam_starts_at, submission_closes_at, results_publish_at`

const eventColumns = `id, slug, name, event_year, coalesce(description, '') AS description,
	coalesce(location, '') AS location, coalesce(contact_details, '') AS contact_details,
	coalesce(rules, '') AS rules, status, visibility, copied_from_event_id, ` + eventDateColumns

func (Etkinlik) Managed(ctx context.Context) ([]EventSummary, error) {
	user := models.CurrentUser(ctx)
	query := db.Table("events").Select("id", "slug", "name", "event_year", "status")
	if !user.IsSystemAdmin {
		query = query.WhereRaw(`EXISTS (SELECT 1 FROM event_memberships m WHERE m.event_id = events.id
			AND m.user_id = ? AND m.role = ? AND m.revoked_at IS NULL)`, user.ID, models.EventOrganizer)
	}
	return query.OrderByDesc("event_year").OrderByDesc("id").Get[EventSummary](ctx)
}

func publicEvents() *db.Query {
	return db.Table("events").Where("status", "=", models.EventPublished).Where("visibility", "=", models.EventPublic)
}

func (Etkinlik) PublicList(ctx context.Context) ([]PublicSummary, error) {
	return publicEvents().Select("slug", "name", "event_year").OrderByDesc("event_year").OrderBy("name").Get[PublicSummary](ctx)
}

func (Etkinlik) Public(ctx context.Context, slug string) (PublicEvent, error) {
	row, err := publicEvents().Where("slug", "=", slug).Select("id", "slug", "name", "event_year").
		SelectRaw(`coalesce(description, '') AS description, coalesce(location, '') AS location, coalesce(rules, '') AS rules,
			coalesce((SELECT value #>> '{}' FROM event_settings WHERE event_id = events.id AND setting_key = 'saat_dilimi'), 'UTC') AS time_zone, ` + eventDateColumns).
		First[struct {
		ID int64
		PublicEvent
	}](ctx)
	if err != nil {
		return PublicEvent{}, err
	}
	ev := row.PublicEvent
	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, row.ID)
	if err != nil {
		return PublicEvent{}, err
	}
	ev.EffectiveSubmissionDeadline = deadline
	theme, err := (Jam{}).RevealedTheme(ctx, row.ID)
	if err != nil {
		return PublicEvent{}, err
	}
	ev.Theme = theme
	if ev.VisualTheme, err = activeVisualTheme(ctx, row.ID); err != nil {
		return PublicEvent{}, err
	}
	if ev.Sponsors, err = publicSponsors(ctx, row.ID); err != nil {
		return PublicEvent{}, err
	}
	return ev, nil
}

func (Etkinlik) Find(ctx context.Context, id int64) (models.Event, error) {
	if err := auth.Authorize(ctx, models.ManageEvent(id)); err != nil {
		return models.Event{}, err
	}
	return db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ?", id)
}

func lockEvent(ctx context.Context, id int64) (models.Event, error) {
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ? FOR UPDATE", id)
	if err != nil {
		return event, err
	}
	return event, auth.Authorize(ctx, models.ManageEvent(id))
}

func eventAudit(ctx context.Context, eventID, resourceID int64, action, resource string, before, after *AuditState) error {
	actor := models.CurrentUser(ctx).ID
	return auditScoped(ctx, IstekBilgisi{}, &actor, &resourceID, &eventID, action, resource, before, after)
}

func writeEvent(ctx context.Context, id int64, write func(context.Context, models.Event) error) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, err := lockEvent(tx, id)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlik değiştirilemez.")
		}
		return write(tx, event)
	})
}

func eventDateArgs(d models.EventDates) []any {
	return []any{d.ApplicationOpensAt, d.ApplicationClosesAt, d.TrainingStartsAt, d.TrainingEndsAt,
		d.JamStartsAt, d.SubmissionClosesAt, d.ResultsPublishAt}
}

func insertEvent(ctx context.Context, event models.Event) (int64, error) {
	if !event.EventDates.Ordered() {
		return 0, eventInput("dates", "Aşama tarihleri açılış, kapanış, eğitim, jam, teslim ve sonuç sırasını izlemeli.")
	}
	args := []any{event.Slug, event.Name, event.EventYear, event.Description, event.Location, event.ContactDetails,
		event.Rules, event.Visibility, event.CopiedFromEventID, date.Now(ctx)}
	id, err := db.SelectOne[int64](ctx, `INSERT INTO events
		(slug, name, event_year, description, location, contact_details, rules, visibility, copied_from_event_id, created_at, `+eventDateColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`, append(args, eventDateArgs(event.EventDates)...)...)
	if db.IsUniqueViolation(err) {
		return 0, eventInput("slug", "Bu adres adı zaten kullanılıyor.")
	}
	return id, err
}

func (Etkinlik) Create(ctx context.Context, event models.Event) (int64, error) {
	if err := auth.Authorize(ctx, models.SystemAdmin); err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		event.CopiedFromEventID = nil
		id, err := insertEvent(tx, event)
		if err != nil {
			return 0, err
		}
		if err := createDefaultFormVersion(tx, id); err != nil {
			return 0, err
		}
		return id, eventAudit(tx, id, id, "etkinlik_olusturuldu", "event", nil, &AuditState{EventStatus: models.EventDraft})
	})
}

func (Etkinlik) Update(ctx context.Context, id int64, updated models.Event) error {
	return writeEvent(ctx, id, func(tx context.Context, current models.Event) error {
		if !updated.EventDates.Ordered() {
			return eventInput("dates", "Aşama tarihleri açılış, kapanış, eğitim, jam, teslim ve sonuç sırasını izlemeli.")
		}
		if !updated.ResultsPublishAt.Equal(current.ResultsPublishAt) && !date.Now(tx).Before(current.ResultsPublishAt) {
			exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM jam_result_snapshots WHERE event_id = ? AND calculated_at >= ?)`,
				id, current.ResultsPublishAt)
			if err != nil {
				return err
			}
			if exists {
				return eventInput("dates", "Açıklanmış sonuçların yayın zamanı değiştirilemez.")
			}
		}
		args := []any{updated.Slug, updated.Name, updated.EventYear, updated.Description, updated.Location,
			updated.ContactDetails, updated.Rules, updated.Visibility}
		args = append(args, eventDateArgs(updated.EventDates)...)
		_, err := db.Exec(tx, `UPDATE events SET slug = ?, name = ?, event_year = ?, description = ?, location = ?,
			contact_details = ?, rules = ?, visibility = ?, application_opens_at = ?, application_closes_at = ?,
			training_starts_at = ?, training_ends_at = ?, jam_starts_at = ?, submission_closes_at = ?, results_publish_at = ?
			WHERE id = ?`, append(args, id)...)
		if db.IsUniqueViolation(err) {
			return eventInput("slug", "Bu adres adı zaten kullanılıyor.")
		}
		if err != nil {
			return err
		}
		return eventAudit(tx, id, id, "etkinlik_duzenlendi", "event", nil, nil)
	})
}

func (Etkinlik) Transition(ctx context.Context, id int64, status string) error {
	return writeEvent(ctx, id, func(tx context.Context, event models.Event) error {
		valid := event.Status == models.EventDraft && status == models.EventPublished ||
			event.Status == models.EventPublished && status == models.EventArchived
		if !valid {
			return eventInput("status", "Bu durum geçişine izin verilmiyor.")
		}
		previous := event.Status
		if status == models.EventArchived {
			end := event.ResultsPublishAt
			if end.IsZero() {
				end = event.SubmissionClosesAt
			}
			if date.Now(tx).Before(end) {
				return eventInput("status", "Etkinlik tamamlanmadan arşivlenemez.")
			}
			// Arşiv ödülleri dondurur; son oy ve puanları içermeyen hesap dondurulmasın.
			if err := finalizeResults(tx, event, &models.CurrentUser(tx).ID); err != nil {
				return err
			}
		}
		if _, err := db.Exec(tx, "UPDATE events SET status = ? WHERE id = ?", status, id); err != nil {
			return err
		}
		// Arşiv anlık görüntüsü durum değişikliğiyle aynı işlemde yazılır: tema sürümü ve kamuya
		// açık içerik bu anda dondurulur, sonraki değişiklikler arşivi etkilemez.
		if status == models.EventArchived {
			event.Status = status
			if err := writeArchiveSnapshot(tx, event, models.CurrentUser(tx).ID); err != nil {
				return err
			}
		}
		return eventAudit(tx, id, id, "etkinlik_durumu_degisti", "event",
			&AuditState{EventStatus: previous}, &AuditState{EventStatus: status})
	})
}

func (Etkinlik) Copy(ctx context.Context, sourceID int64, slug string, year int, dates models.EventDates) (int64, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		source, err := lockEvent(tx, sourceID)
		if err != nil {
			return 0, err
		}
		source.Slug, source.EventYear, source.EventDates, source.CopiedFromEventID = slug, year, dates, &sourceID
		id, err := insertEvent(tx, source)
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(tx, `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
			SELECT ?, setting_key, value, ? FROM event_settings WHERE event_id = ? AND setting_key <> ?`, id, date.Now(tx), sourceID, financeUsersSetting); err != nil {
			return 0, err
		}
		if _, err := db.Exec(tx, `INSERT INTO event_quotas (event_id, category, capacity)
			SELECT ?, category, capacity FROM event_quotas WHERE event_id = ?`, id, sourceID); err != nil {
			return 0, err
		}
		if err := copyLatestFormVersion(tx, sourceID, id); err != nil {
			return 0, err
		}
		actor := models.CurrentUser(tx)
		if err := copyVisualTheme(tx, sourceID, id, actor.ID); err != nil {
			return 0, err
		}
		if !actor.IsSystemAdmin {
			if err := grantEventRole(tx, id, actor.ID, actor.Name, models.EventOrganizer); err != nil {
				return 0, err
			}
		}
		return id, eventAudit(tx, id, id, "etkinlik_kopyalandi", "event", nil, &AuditState{EventStatus: models.EventDraft})
	})
}
