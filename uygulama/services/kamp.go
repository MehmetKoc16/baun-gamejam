package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/queue"

	"app/models"
)

type Kamp struct {
	// MailSender testlerde e-posta gönderim hatasını taklit etmek için değiştirilebilir.
	MailSender func(ctx context.Context, to string, message laravelmail.Mailable) error
}

type ScheduleChangeMail struct {
	EventName     string
	TrainingTitle string
	Location      string
	StartsAt      time.Time
	EndsAt        time.Time
	Status        string
	CampLink      string
	Ozel          *RenderedMail
}

func (m ScheduleChangeMail) Build() laravelmail.Message {
	if m.Ozel != nil {
		return m.Ozel.message()
	}
	startText := m.StartsAt.UTC().Format("2006-01-02 15:04 UTC")
	endText := m.EndsAt.UTC().Format("2006-01-02 15:04 UTC")
	loc := strings.TrimSpace(m.Location)
	if loc == "" {
		loc = "Belirtilmedi"
	}
	var subject string
	var body strings.Builder
	if m.Status == models.TrainingCancelled {
		subject = m.EventName + " — Eğitim İptali: " + m.TrainingTitle
		fmt.Fprintf(&body, "%s etkinliğindeki \"%s\" eğitimi iptal edilmiştir.\n\n", m.EventName, m.TrainingTitle)
	} else {
		subject = m.EventName + " — Program Değişikliği: " + m.TrainingTitle
		fmt.Fprintf(&body, "%s etkinliğindeki \"%s\" eğitiminin programında değişiklik yapılmıştır.\n\n", m.EventName, m.TrainingTitle)
	}
	fmt.Fprintf(&body, "Başlangıç: %s\nBitiş: %s\nKonum: %s\n\nGüncel kamp takvimi:\n%s\n",
		startText, endText, loc, m.CampLink)
	return laravelmail.Message{
		Subject: subject,
		Text:    body.String(),
	}
}

type SendScheduleChangeMail struct {
	DeliveryID int64
}

func (SendScheduleChangeMail) JobName() string {
	return "kamp.program_degisikligi_epostasi_gonder"
}

func (SendScheduleChangeMail) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 30 * time.Second,
	}
}

func (j SendScheduleChangeMail) Handle(ctx context.Context) error {
	return From(ctx).Kamp.ProcessScheduleChangeMail(ctx, j.DeliveryID)
}

type TrainingInput struct {
	Title          string
	Description    string
	Location       string
	StartsAt       time.Time
	EndsAt         time.Time
	PlannedMinutes int
	Status         string
}

type TrainingInstructorView struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Role       string `json:"role"`
}

type EligibleInstructorOption struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Role       string `json:"role"`
}

type TrainingView struct {
	ID              int64                    `json:"id"`
	EventID         int64                    `json:"event_id"`
	Title           string                   `json:"title"`
	Description     string                   `json:"description"`
	Location        string                   `json:"location"`
	StartsAt        time.Time                `json:"starts_at"`
	EndsAt          time.Time                `json:"ends_at"`
	PlannedMinutes  int                      `json:"planned_minutes"`
	Status          string                   `json:"status"`
	ScheduleVersion int                      `json:"schedule_version"`
	Instructors     []TrainingInstructorView `json:"instructors"`
}

type TrainingManagementView struct {
	Event               models.Event               `json:"event"`
	TimeZone            string                     `json:"time_zone"`
	Trainings           []TrainingView             `json:"trainings"`
	EligibleInstructors []EligibleInstructorOption `json:"eligible_instructors"`
}

type CampDayGroup struct {
	Date      string         `json:"date"`
	Trainings []TrainingView `json:"trainings"`
}

type CampScheduleView struct {
	Event          EventSummary   `json:"event"`
	TimeZone       string         `json:"time_zone"`
	IsOrganizer    bool           `json:"is_organizer"`
	IsInstructor   bool           `json:"is_instructor"`
	IsParticipant  bool           `json:"is_participant"`
	OnlyMine       bool           `json:"only_mine"`
	Days           []CampDayGroup `json:"days"`
	TotalTrainings int            `json:"total_trainings"`
}

type TrainingMaterialView struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	Kind             string    `json:"kind"`
	Visibility       string    `json:"visibility"`
	HasFile          bool      `json:"has_file"`
	OriginalFilename string    `json:"original_filename"`
	ExternalURL      string    `json:"external_url"`
	CanDownload      bool      `json:"can_download"`
	CreatedAt        time.Time `json:"created_at"`
}

type TrainingAnswerView struct {
	ID         int64     `json:"id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

type TrainingQuestionView struct {
	ID         int64                `json:"id"`
	AuthorName string               `json:"author_name"`
	Body       string               `json:"body"`
	CreatedAt  time.Time            `json:"created_at"`
	CanDelete  bool                 `json:"can_delete"`
	Answers    []TrainingAnswerView `json:"answers"`
}

type TrainingFeedbackItem struct {
	ID         int64     `json:"id"`
	Rating     int       `json:"rating"`
	Comment    string    `json:"comment"`
	AuthorName string    `json:"author_name,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type TrainingFeedbackSummary struct {
	Count         int                    `json:"count"`
	AverageRating float64                `json:"average_rating"`
	Items         []TrainingFeedbackItem `json:"items"`
}

type TrainingDetailView struct {
	Event               EventSummary               `json:"event"`
	TimeZone            string                     `json:"time_zone"`
	Training            TrainingView               `json:"training"`
	IsOrganizer         bool                       `json:"is_organizer"`
	IsAssigned          bool                       `json:"is_assigned"`
	IsParticipant       bool                       `json:"is_participant"`
	CanManageMaterials  bool                       `json:"can_manage_materials"`
	CanAskQuestions     bool                       `json:"can_ask_questions"`
	CanAnswerQuestions  bool                       `json:"can_answer_questions"`
	CanSubmitFeedback   bool                       `json:"can_submit_feedback"`
	CanManageAttendance bool                       `json:"can_manage_attendance"`
	Materials           []TrainingMaterialView     `json:"materials"`
	Questions           []TrainingQuestionView     `json:"questions"`
	MyFeedback          *TrainingFeedbackItem      `json:"my_feedback"`
	FeedbackSummary     *TrainingFeedbackSummary   `json:"feedback_summary"`
	AttendanceSessions  []AttendanceSessionSummary `json:"attendance_sessions"`
}

func eventTimeZone(ctx context.Context, eventID int64) string {
	tz, err := db.SelectOne[string](ctx, `SELECT coalesce(
		(SELECT value #>> '{}' FROM event_settings WHERE event_id = ? AND setting_key = 'saat_dilimi'),
		'Europe/Istanbul')`, eventID)
	if err != nil || tz == "" {
		return "UTC"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return "UTC"
	}
	return tz
}

func validateTrainingInput(event models.Event, in TrainingInput, allowStatus bool) (TrainingInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.Location = strings.TrimSpace(in.Location)
	if in.Title == "" || len([]rune(in.Title)) > 200 {
		return in, eventInput("title", "Eğitim başlığı 1 ile 200 karakter arasında olmalıdır.")
	}
	if len([]rune(in.Description)) > 10000 {
		return in, eventInput("description", "Açıklama en fazla 10000 karakter olabilir.")
	}
	if len([]rune(in.Location)) > 250 {
		return in, eventInput("location", "Konum en fazla 250 karakter olabilir.")
	}
	if !in.EndsAt.After(in.StartsAt) {
		return in, eventInput("ends_at", "Bitiş zamanı başlangıç zamanından sonra olmalıdır.")
	}
	if in.StartsAt.Before(event.TrainingStartsAt) || in.EndsAt.After(event.TrainingEndsAt) {
		return in, eventInput("starts_at", "Eğitim zamanı etkinliğin eğitim kampı tarih aralığında olmalıdır.")
	}
	if in.PlannedMinutes == 0 {
		mins := int(in.EndsAt.Sub(in.StartsAt).Minutes())
		if mins < 1 {
			mins = 1
		}
		in.PlannedMinutes = mins
	}
	if in.PlannedMinutes <= 0 || in.PlannedMinutes > 10080 {
		return in, eventInput("planned_minutes", "Planlanan süre 1 ile 10080 dakika arasında olmalıdır.")
	}
	if allowStatus {
		if in.Status == "" {
			in.Status = models.TrainingScheduled
		}
		if !slices.Contains([]string{models.TrainingScheduled, models.TrainingCompleted, models.TrainingCancelled}, in.Status) {
			return in, eventInput("status", "Geçerli bir eğitim durumu seçin.")
		}
	} else {
		in.Status = models.TrainingScheduled
	}
	return in, nil
}

func loadTrainingInstructorsMap(ctx context.Context, eventID int64) (map[int64][]TrainingInstructorView, error) {
	rows, err := db.Select[struct {
		TrainingID int64
		ID         int64
		UserID     int64
		PublicName string
		Role       string
	}](ctx, `SELECT ti.training_id, ti.id, ti.user_id,
		coalesce(m.public_name, u.name) AS public_name, ti.role
		FROM training_instructors ti
		JOIN users u ON u.id = ti.user_id
		LEFT JOIN event_memberships m
			ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role AND m.revoked_at IS NULL
		WHERE ti.event_id = ?
		ORDER BY CASE ti.role WHEN 'instructor' THEN 0 ELSE 1 END, ti.id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]TrainingInstructorView)
	for _, r := range rows {
		out[r.TrainingID] = append(out[r.TrainingID], TrainingInstructorView{
			ID:         r.ID,
			UserID:     r.UserID,
			PublicName: r.PublicName,
			Role:       r.Role,
		})
	}
	return out, nil
}

func loadEventTrainings(ctx context.Context, eventID int64) ([]TrainingView, error) {
	rows, err := db.Select[TrainingView](ctx, `SELECT id, event_id, title,
		coalesce(description, '') AS description, coalesce(location, '') AS location,
		starts_at, ends_at, planned_minutes, status, schedule_version
		FROM trainings
		WHERE event_id = ?
		ORDER BY starts_at ASC, id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	instMap, err := loadTrainingInstructorsMap(ctx, eventID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Instructors = instMap[rows[i].ID]
		if rows[i].Instructors == nil {
			rows[i].Instructors = []TrainingInstructorView{}
		}
	}
	return rows, nil
}

func (Kamp) ManagementOverview(ctx context.Context, eventID int64) (TrainingManagementView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return TrainingManagementView{}, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return TrainingManagementView{}, err
	}
	trainings, err := loadEventTrainings(ctx, eventID)
	if err != nil {
		return TrainingManagementView{}, err
	}
	eligible, err := db.Select[EligibleInstructorOption](ctx, `SELECT m.user_id, m.public_name, m.role
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.revoked_at IS NULL AND u.is_active
		  AND m.role IN ('instructor', 'assistant_instructor')
		ORDER BY CASE m.role WHEN 'instructor' THEN 0 ELSE 1 END, m.public_name ASC`, eventID)
	if err != nil {
		return TrainingManagementView{}, err
	}
	return TrainingManagementView{
		Event:               event,
		TimeZone:            eventTimeZone(ctx, eventID),
		Trainings:           trainings,
		EligibleInstructors: eligible,
	}, nil
}

func (Kamp) CreateTraining(ctx context.Context, eventID int64, in TrainingInput, info IstekBilgisi) (int64, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return 0, err
		}
		if event.Status == models.EventArchived {
			return 0, eventInput("status", "Arşivlenmiş etkinlikte eğitim oluşturulamaz.")
		}
		clean, err := validateTrainingInput(event, in, false)
		if err != nil {
			return 0, err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO trainings
			(event_id, title, description, location, starts_at, ends_at, planned_minutes, status, schedule_version)
			VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, 1) RETURNING id`,
			eventID, clean.Title, clean.Description, clean.Location, clean.StartsAt, clean.EndsAt, clean.PlannedMinutes, models.TrainingScheduled)
		if err != nil {
			return 0, err
		}
		if err := auditScoped(tx, info, &user.ID, &id, &eventID, "egitim_olusturuldu", "training", nil,
			&AuditState{TrainingID: &id, TrainingStatus: models.TrainingScheduled}); err != nil {
			return 0, err
		}
		return id, nil
	})
}

func queueScheduleChangeDeliveriesTx(tx context.Context, eventID, trainingID int64, version int) ([]int64, error) {
	recipientIDs, err := db.Select[int64](tx, `SELECT DISTINCT u.id
		FROM users u
		WHERE u.is_active AND (
			EXISTS (
				SELECT 1 FROM event_memberships m
				WHERE m.event_id = ? AND m.user_id = u.id AND m.role = 'participant' AND m.revoked_at IS NULL
			)
			OR EXISTS (
				SELECT 1 FROM training_instructors ti
				JOIN event_memberships m
					ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role AND m.revoked_at IS NULL
				WHERE ti.event_id = ? AND ti.training_id = ? AND ti.user_id = u.id
			)
		)
		ORDER BY u.id ASC`, eventID, eventID, trainingID)
	if err != nil {
		return nil, err
	}
	now := date.Now(tx)
	deliveryIDs := make([]int64, 0, len(recipientIDs))
	for _, uid := range recipientIDs {
		delID, err := db.SelectOne[int64](tx, `INSERT INTO mail_deliveries
			(event_id, invitation_id, training_id, schedule_version, kind, recipient_user_id, status, attempts, created_at)
			VALUES (?, NULL, ?, ?, ?, ?, ?, 0, ?) RETURNING id`,
			eventID, trainingID, version, models.MailKindScheduleChange, uid, models.MailStatusQueued, now)
		if err != nil {
			return nil, err
		}
		deliveryIDs = append(deliveryIDs, delID)
	}
	return deliveryIDs, nil
}

func (Kamp) UpdateTraining(ctx context.Context, eventID, trainingID int64, in TrainingInput, info IstekBilgisi) (int, error) {
	var deliveryIDs []int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		deliveryIDs = nil
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte eğitim düzenlenemez.")
		}
		old, err := db.SelectOne[struct {
			ID              int64
			Title           string
			Description     string
			Location        string
			StartsAt        time.Time
			EndsAt          time.Time
			PlannedMinutes  int
			Status          string
			ScheduleVersion int
		}](tx, `SELECT id, title, coalesce(description, '') AS description, coalesce(location, '') AS location,
			starts_at, ends_at, planned_minutes, status, schedule_version
			FROM trainings WHERE id = ? AND event_id = ? FOR UPDATE`, trainingID, eventID)
		if err != nil {
			return err
		}
		clean, err := validateTrainingInput(event, in, true)
		if err != nil {
			return err
		}

		var scheduleChanged []string
		if !old.StartsAt.Equal(clean.StartsAt) {
			scheduleChanged = append(scheduleChanged, "starts_at")
		}
		if !old.EndsAt.Equal(clean.EndsAt) {
			scheduleChanged = append(scheduleChanged, "ends_at")
		}
		if strings.TrimSpace(old.Location) != clean.Location {
			scheduleChanged = append(scheduleChanged, "location")
		}
		newlyCancelled := old.Status != models.TrainingCancelled && clean.Status == models.TrainingCancelled
		if newlyCancelled {
			scheduleChanged = append(scheduleChanged, "status")
		}

		newVersion := old.ScheduleVersion
		if len(scheduleChanged) > 0 {
			newVersion++
		}

		if _, err := db.Exec(tx, `UPDATE trainings
			SET title = ?, description = NULLIF(?, ''), location = NULLIF(?, ''),
				starts_at = ?, ends_at = ?, planned_minutes = ?, status = ?, schedule_version = ?
			WHERE id = ? AND event_id = ?`,
			clean.Title, clean.Description, clean.Location,
			clean.StartsAt, clean.EndsAt, clean.PlannedMinutes, clean.Status, newVersion,
			trainingID, eventID); err != nil {
			return err
		}

		if len(scheduleChanged) > 0 {
			deliveryIDs, err = queueScheduleChangeDeliveriesTx(tx, eventID, trainingID, newVersion)
			if err != nil {
				return err
			}
			recCount := len(deliveryIDs)
			action := "egitim_programi_degisti"
			if newlyCancelled {
				action = "egitim_iptal_edildi"
			}
			return auditScoped(tx, info, &user.ID, &trainingID, &eventID, action, "training",
				&AuditState{TrainingID: &trainingID, TrainingStatus: old.Status},
				&AuditState{
					TrainingID:     &trainingID,
					TrainingStatus: clean.Status,
					ChangedFields:  scheduleChanged,
					RecipientCount: &recCount,
				})
		}

		return auditScoped(tx, info, &user.ID, &trainingID, &eventID, "egitim_duzenlendi", "training",
			&AuditState{TrainingID: &trainingID, TrainingStatus: old.Status},
			&AuditState{TrainingID: &trainingID, TrainingStatus: clean.Status})
	})
	if err != nil {
		return 0, err
	}
	for _, id := range deliveryIDs {
		if _, err := queue.Dispatch(ctx, SendScheduleChangeMail{DeliveryID: id}); err != nil {
			return len(deliveryIDs), err
		}
	}
	return len(deliveryIDs), nil
}

func (Kamp) CancelTraining(ctx context.Context, eventID, trainingID int64, info IstekBilgisi) (int, error) {
	var deliveryIDs []int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		deliveryIDs = nil
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte eğitim iptal edilemez.")
		}
		old, err := db.SelectOne[struct {
			Status          string
			ScheduleVersion int
		}](tx, `SELECT status, schedule_version FROM trainings WHERE id = ? AND event_id = ? FOR UPDATE`, trainingID, eventID)
		if err != nil {
			return err
		}
		if old.Status == models.TrainingCancelled {
			return nil
		}
		newVersion := old.ScheduleVersion + 1
		if _, err := db.Exec(tx, `UPDATE trainings SET status = ?, schedule_version = ? WHERE id = ? AND event_id = ?`,
			models.TrainingCancelled, newVersion, trainingID, eventID); err != nil {
			return err
		}
		deliveryIDs, err = queueScheduleChangeDeliveriesTx(tx, eventID, trainingID, newVersion)
		if err != nil {
			return err
		}
		recCount := len(deliveryIDs)
		return auditScoped(tx, info, &user.ID, &trainingID, &eventID, "egitim_iptal_edildi", "training",
			&AuditState{TrainingID: &trainingID, TrainingStatus: old.Status},
			&AuditState{
				TrainingID:     &trainingID,
				TrainingStatus: models.TrainingCancelled,
				ChangedFields:  []string{"status"},
				RecipientCount: &recCount,
			})
	})
	if err != nil {
		return 0, err
	}
	for _, id := range deliveryIDs {
		if _, err := queue.Dispatch(ctx, SendScheduleChangeMail{DeliveryID: id}); err != nil {
			return len(deliveryIDs), err
		}
	}
	return len(deliveryIDs), nil
}

func (Kamp) AssignInstructor(ctx context.Context, eventID, trainingID, userID int64, role string, info IstekBilgisi) (int64, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return 0, err
		}
		if event.Status == models.EventArchived {
			return 0, eventInput("status", "Arşivlenmiş etkinlikte eğitmen atanamaz.")
		}
		if role != models.EventInstructor && role != models.EventAssistantInstructor {
			return 0, eventInput("role", "Geçerli bir eğitmen rolü seçin.")
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM trainings WHERE id = ? AND event_id = ? FOR UPDATE`, trainingID, eventID); err != nil {
			return 0, err
		}
		eligible, err := db.SelectOne[bool](tx, `SELECT EXISTS (
			SELECT 1 FROM event_memberships m
			JOIN users u ON u.id = m.user_id
			WHERE m.event_id = ? AND m.user_id = ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active
		)`, eventID, userID, role)
		if err != nil {
			return 0, err
		}
		if !eligible {
			return 0, eventInput("user_id", "Atanacak kullanıcının bu etkinlikte ilgili aktif eğitmen rolü bulunmalıdır.")
		}

		assignmentID, err := db.SelectOne[int64](tx, `INSERT INTO training_instructors (event_id, training_id, user_id, role)
			VALUES (?, ?, ?, ?) RETURNING id`, eventID, trainingID, userID, role)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("user_id", "Bu kişi bu eğitime zaten atanmış.")
		}
		if err != nil {
			return 0, err
		}
		if err := auditScoped(tx, info, &actor.ID, &assignmentID, &eventID, "egitmen_atandi", "training_instructor", nil,
			&AuditState{TrainingID: &trainingID, Role: role}); err != nil {
			return 0, err
		}
		return assignmentID, nil
	})
}

func (Kamp) RemoveInstructor(ctx context.Context, eventID, trainingID, assignmentID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte eğitmen çıkarılamaz.")
		}
		row, err := db.SelectOne[struct {
			ID   int64
			Role string
		}](tx, `SELECT id, role FROM training_instructors WHERE id = ? AND event_id = ? AND training_id = ? FOR UPDATE`,
			assignmentID, eventID, trainingID)
		if err != nil {
			return err
		}
		if _, err := db.Exec(tx, `DELETE FROM training_instructors WHERE id = ?`, row.ID); err != nil {
			if isSQLState(err, "23503") {
				return eventInput("assignment", "Hakedişi oluşturulmuş eğitmen ataması kaldırılamaz.")
			}
			return err
		}
		return auditScoped(tx, info, &actor.ID, &row.ID, &eventID, "egitmen_cikarildi", "training_instructor",
			&AuditState{TrainingID: &trainingID, Role: row.Role}, nil)
	})
}

func (k Kamp) ProcessScheduleChangeMail(ctx context.Context, deliveryID int64) error {
	var (
		recipientEmail string
		mailable       ScheduleChangeMail
		found          bool
	)

	err := db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.SelectOne[struct {
			ID            int64
			EventID       int64
			Email         string
			RecipientName string
			EventSlug     string
			EventName     string
			TrainingTitle string
			Location      string
			StartsAt      time.Time
			EndsAt        time.Time
			Status        string
		}](tx, `SELECT m.id, m.event_id, u.email, u.name AS recipient_name, e.slug AS event_slug, e.name AS event_name,
			t.title AS training_title, coalesce(t.location, '') AS location,
			t.starts_at, t.ends_at, t.status
			FROM mail_deliveries m
			JOIN users u ON u.id = m.recipient_user_id
			JOIN events e ON e.id = m.event_id
			JOIN trainings t ON t.id = m.training_id AND t.event_id = m.event_id
			WHERE m.id = ? AND m.kind = ? AND m.status IN ('queued', 'failed')
			FOR UPDATE OF m SKIP LOCKED`, deliveryID, models.MailKindScheduleChange)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		recipientEmail = row.Email
		baseURL := strings.TrimRight(config.From(tx).App.URL, "/")
		mailable = ScheduleChangeMail{
			EventName:     row.EventName,
			TrainingTitle: row.TrainingTitle,
			Location:      row.Location,
			StartsAt:      row.StartsAt,
			EndsAt:        row.EndsAt,
			Status:        row.Status,
			CampLink:      baseURL + "/etkinlikler/" + row.EventSlug + "/kamp",
		}
		durum := "Güncellendi"
		if row.Status == models.TrainingCancelled {
			durum = "İptal edildi"
		}
		konum := strings.TrimSpace(row.Location)
		if konum == "" {
			konum = "Belirtilmedi"
		}
		loc := eventLocation(tx, row.EventID)
		mailable.Ozel, err = customEventMail(tx, row.EventID, models.MailKindScheduleChange, map[string]string{
			"etkinlik": row.EventName, "ad_soyad": row.RecipientName, "egitim": row.TrainingTitle,
			"baslangic": formatEventTime(row.StartsAt, loc), "bitis": formatEventTime(row.EndsAt, loc),
			"konum": konum, "durum": durum, "baglanti": mailable.CampLink})
		return err
	})
	if err != nil || !found {
		return err
	}

	var sendErr error
	if k.MailSender != nil {
		sendErr = k.MailSender(ctx, recipientEmail, mailable)
	} else {
		sendErr = laravelmail.To(laravelmail.Addr(recipientEmail)).Send(ctx, mailable)
	}

	now := date.Now(ctx)
	return db.Transaction(ctx, func(tx context.Context) error {
		if sendErr == nil {
			_, err := db.Exec(tx, `UPDATE mail_deliveries
				SET status = 'sent', attempts = attempts + 1, sent_at = ?, last_error = NULL, next_attempt_at = NULL
				WHERE id = ?`, now, deliveryID)
			return err
		}
		currentAttempts, err := db.SelectOne[int](tx, `SELECT attempts FROM mail_deliveries WHERE id = ? FOR UPDATE`, deliveryID)
		if err != nil {
			return err
		}
		nextAttempts := currentAttempts + 1
		var nextAt any
		if nextAttempts < maxMailAttempts {
			nextAt = now.Add(mailRetryBackoff(nextAttempts))
		}
		_, err = db.Exec(tx, `UPDATE mail_deliveries
			SET status = 'failed', attempts = ?, sent_at = NULL, last_error = ?, next_attempt_at = ?
			WHERE id = ?`, nextAttempts, sanitizeMailError(sendErr), nextAt, deliveryID)
		return err
	})
}

type campAccessContext struct {
	Event         EventSummary
	User          *models.User
	IsOrganizer   bool
	IsInstructor  bool
	IsParticipant bool
}

func resolveCampAccess(ctx context.Context, slug string) (campAccessContext, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return campAccessContext{}, sql.ErrNoRows
	}
	event, err := db.SelectOne[EventSummary](ctx, `SELECT id, slug, name, event_year, status FROM events WHERE slug = ?`, slug)
	if err != nil {
		return campAccessContext{}, err
	}
	isOrg, err := models.IsEventOrganizer(ctx, user, event.ID)
	if err != nil {
		return campAccessContext{}, err
	}
	isInst, err := models.HasEventRole(ctx, user, event.ID, models.EventInstructor, models.EventAssistantInstructor)
	if err != nil {
		return campAccessContext{}, err
	}
	isPart, err := models.HasEventRole(ctx, user, event.ID, models.EventParticipant)
	if err != nil {
		return campAccessContext{}, err
	}
	if !isOrg && !isInst && !isPart {
		return campAccessContext{}, sql.ErrNoRows
	}
	if event.Status == models.EventDraft && !isOrg {
		return campAccessContext{}, sql.ErrNoRows
	}
	return campAccessContext{
		Event:         event,
		User:          user,
		IsOrganizer:   isOrg,
		IsInstructor:  isInst,
		IsParticipant: isPart,
	}, nil
}

func (Kamp) Schedule(ctx context.Context, slug string, onlyMine bool) (CampScheduleView, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return CampScheduleView{}, err
	}
	trainings, err := loadEventTrainings(ctx, access.Event.ID)
	if err != nil {
		return CampScheduleView{}, err
	}
	if onlyMine {
		filtered := make([]TrainingView, 0, len(trainings))
		for _, tr := range trainings {
			for _, inst := range tr.Instructors {
				if inst.UserID == access.User.ID {
					filtered = append(filtered, tr)
					break
				}
			}
		}
		trainings = filtered
	}

	tz := eventTimeZone(ctx, access.Event.ID)
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
		tz = "UTC"
	}

	var days []CampDayGroup
	dayIndex := make(map[string]int)
	for _, tr := range trainings {
		dayKey := tr.StartsAt.In(loc).Format("2006-01-02")
		idx, ok := dayIndex[dayKey]
		if !ok {
			idx = len(days)
			dayIndex[dayKey] = idx
			days = append(days, CampDayGroup{Date: dayKey})
		}
		days[idx].Trainings = append(days[idx].Trainings, tr)
	}
	if days == nil {
		days = []CampDayGroup{}
	}

	return CampScheduleView{
		Event:          access.Event,
		TimeZone:       tz,
		IsOrganizer:    access.IsOrganizer,
		IsInstructor:   access.IsInstructor,
		IsParticipant:  access.IsParticipant,
		OnlyMine:       onlyMine,
		Days:           days,
		TotalTrainings: len(trainings),
	}, nil
}
