package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/queue"

	"app/models"
)

type Yoklama struct {
	// MailSender testlerde e-posta gönderim hatasını taklit etmek için değiştirilebilir.
	MailSender func(ctx context.Context, to string, message laravelmail.Mailable) error
}

type AttendanceWarningMail struct {
	EventName        string
	AttendanceRate   float64
	ThresholdPercent int
	WarningPercent   int
	AttendanceLink   string
	Ozel             *RenderedMail
}

func (m AttendanceWarningMail) Build() laravelmail.Message {
	if m.Ozel != nil {
		return m.Ozel.message()
	}
	var body strings.Builder
	fmt.Fprintf(&body, "%s etkinliğindeki güncel devam oranınız %%%.2f olarak hesaplanmıştır.\n\n", m.EventName, m.AttendanceRate)
	fmt.Fprintf(&body, "Devam koşulu: %%%d\nUyarı eşiği: %%%d\n\n", m.ThresholdPercent, m.WarningPercent)
	fmt.Fprintf(&body, "Devam durumunuzu incelemek için:\n%s\n", m.AttendanceLink)
	return laravelmail.Message{
		Subject: m.EventName + " — Devamsızlık Uyarısı",
		Text:    body.String(),
	}
}

type SendAttendanceWarningMail struct {
	DeliveryID int64
}

func (SendAttendanceWarningMail) JobName() string {
	return "yoklama.devamsizlik_uyarisi_gonder"
}

func (SendAttendanceWarningMail) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 30 * time.Second,
	}
}

func (j SendAttendanceWarningMail) Handle(ctx context.Context) error {
	return From(ctx).Yoklama.ProcessAttendanceWarningMail(ctx, j.DeliveryID)
}

type AttendanceSessionInput struct {
	OpensAt   time.Time
	ClosesAt  time.Time
	LateAfter *time.Time
}

type ManualAttendanceInput struct {
	ParticipantUserID int64
	Status            string
	Reason            string
}

type AttendanceSessionSummary struct {
	ID            int64      `json:"id"`
	TrainingID    int64      `json:"training_id"`
	OpensAt       time.Time  `json:"opens_at"`
	ClosesAt      time.Time  `json:"closes_at"`
	LateAfter     *time.Time `json:"late_after"`
	Status        string     `json:"status"`
	RecordedCount int        `json:"recorded_count"`
}

type AttendanceRecordRow struct {
	ParticipantUserID int64      `json:"participant_user_id"`
	PublicName        string     `json:"public_name"`
	RecordID          *int64     `json:"record_id"`
	Status            string     `json:"status"`
	Source            string     `json:"source"`
	RecordedAt        *time.Time `json:"recorded_at"`
	ChangeReason      string     `json:"change_reason"`
}

type AttendanceChangeView struct {
	ID              int64     `json:"id"`
	RecordID        int64     `json:"attendance_record_id"`
	ParticipantName string    `json:"participant_name"`
	ChangedByName   string    `json:"changed_by_name"`
	OldStatus       string    `json:"old_status"`
	NewStatus       string    `json:"new_status"`
	Reason          string    `json:"reason"`
	ChangedAt       time.Time `json:"changed_at"`
}

type AttendanceSessionCounts struct {
	TotalParticipants int `json:"total_participants"`
	Present           int `json:"present"`
	Late              int `json:"late"`
	Excused           int `json:"excused"`
	Unexcused         int `json:"unexcused"`
	Unrecorded        int `json:"unrecorded"`
}

type AttendanceQRTokenView struct {
	Token             string    `json:"token"`
	URL               string    `json:"url"`
	IssuedAt          time.Time `json:"issued_at"`
	ExpiresAt         time.Time `json:"expires_at"`
	TTLSeconds        int       `json:"ttl_seconds"`
	PresentCount      int       `json:"present_count"`
	LateCount         int       `json:"late_count"`
	TotalParticipants int       `json:"total_participants"`
}

type AttendanceSessionDetailView struct {
	Event            EventSummary             `json:"event"`
	TimeZone         string                   `json:"time_zone"`
	Training         TrainingView             `json:"training"`
	Session          AttendanceSessionSummary `json:"session"`
	QRValiditySecond int                      `json:"qr_validity_seconds"`
	CanEdit          bool                     `json:"can_edit"`
	Counts           AttendanceSessionCounts  `json:"counts"`
	InitialQR        *AttendanceQRTokenView   `json:"initial_qr"`
	Records          []AttendanceRecordRow    `json:"records"`
	Changes          []AttendanceChangeView   `json:"changes"`
}

type AttendanceQRPreview struct {
	Token           string     `json:"token"`
	Valid           bool       `json:"valid"`
	CanCheckIn      bool       `json:"can_check_in"`
	AlreadyRecorded bool       `json:"already_recorded"`
	ExistingStatus  string     `json:"existing_status"`
	EventSlug       string     `json:"event_slug"`
	EventName       string     `json:"event_name"`
	TrainingTitle   string     `json:"training_title"`
	SessionOpensAt  *time.Time `json:"session_opens_at"`
	SessionClosesAt *time.Time `json:"session_closes_at"`
	Message         string     `json:"message"`
}

type AttendanceCheckInResult struct {
	EventSlug     string `json:"event_slug"`
	EventName     string `json:"event_name"`
	TrainingTitle string `json:"training_title"`
	Status        string `json:"status"`
}

type AttendanceMetrics struct {
	ClosedSessions      int     `json:"closed_sessions"`
	CountedSessions     int     `json:"counted_sessions"`
	PresentCount        int     `json:"present_count"`
	LateCount           int     `json:"late_count"`
	ExcusedCount        int     `json:"excused_count"`
	UnexcusedCount      int     `json:"unexcused_count"`
	Rate                float64 `json:"rate"`
	ThresholdPercent    int     `json:"threshold_percent"`
	WarningPercent      int     `json:"warning_percent"`
	DistanceToThreshold float64 `json:"distance_to_threshold"`
	MeetsRequirement    bool    `json:"meets_requirement"`
	NeedsWarning        bool    `json:"needs_warning"`
}

type ParticipantSessionAttendance struct {
	SessionID     int64      `json:"session_id"`
	TrainingID    int64      `json:"training_id"`
	TrainingTitle string     `json:"training_title"`
	OpensAt       time.Time  `json:"opens_at"`
	ClosesAt      time.Time  `json:"closes_at"`
	SessionStatus string     `json:"session_status"`
	Status        string     `json:"status"`
	Source        string     `json:"source"`
	RecordedAt    *time.Time `json:"recorded_at"`
}

type ParticipantAttendanceView struct {
	Event    EventSummary                   `json:"event"`
	TimeZone string                         `json:"time_zone"`
	Metrics  AttendanceMetrics              `json:"metrics"`
	Sessions []ParticipantSessionAttendance `json:"sessions"`
}

type EventParticipantAttendanceRow struct {
	UserID        int64             `json:"user_id"`
	PublicName    string            `json:"public_name"`
	Metrics       AttendanceMetrics `json:"metrics"`
	WarningSent   bool              `json:"warning_sent"`
	WarningStatus string            `json:"warning_status"`
	WarningSentAt *time.Time        `json:"warning_sent_at"`
}

type EventAttendanceReportView struct {
	Event            models.Event                    `json:"event"`
	TimeZone         string                          `json:"time_zone"`
	Filter           string                          `json:"filter"`
	ThresholdPercent int                             `json:"threshold_percent"`
	WarningPercent   int                             `json:"warning_percent"`
	QRValiditySecond int                             `json:"qr_validity_seconds"`
	ClosedSessions   int                             `json:"closed_sessions"`
	TotalCount       int                             `json:"total_count"`
	BelowThreshold   int                             `json:"below_threshold_count"`
	BelowWarning     int                             `json:"below_warning_count"`
	Participants     []EventParticipantAttendanceRow `json:"participants"`
}

type attendanceEventConfig struct {
	ThresholdPercent int
	WarningPercent   int
	QRSeconds        int
}

func loadAttendanceEventConfig(ctx context.Context, eventID int64) (attendanceEventConfig, error) {
	cfg := attendanceEventConfig{
		ThresholdPercent: models.DefaultAttendanceThresholdPercent,
		QRSeconds:        models.DefaultQRValiditySeconds,
	}
	rows, err := db.Select[struct {
		Key   string
		Value string
	}](ctx, `SELECT setting_key AS key, value::text AS value
		FROM event_settings
		WHERE event_id = ? AND setting_key IN ('devam_esigi_yuzde', 'qr_gecerlilik_saniye', 'devamsizlik_uyari_yuzde')`, eventID)
	if err != nil {
		return cfg, err
	}
	var hasWarn bool
	var warnVal int
	for _, r := range rows {
		var iv int
		if json.Unmarshal([]byte(r.Value), &iv) != nil {
			continue
		}
		switch r.Key {
		case "devam_esigi_yuzde":
			if iv >= 0 && iv <= 100 {
				cfg.ThresholdPercent = iv
			}
		case "qr_gecerlilik_saniye":
			if iv >= 10 && iv <= 300 {
				cfg.QRSeconds = iv
			}
		case "devamsizlik_uyari_yuzde":
			if iv >= 0 && iv <= 100 {
				warnVal = iv
				hasWarn = true
			}
		}
	}
	if hasWarn {
		cfg.WarningPercent = warnVal
	} else {
		cfg.WarningPercent = min(100, cfg.ThresholdPercent+models.DefaultWarningMarginPercent)
	}
	return cfg, nil
}

func loadTrainingAttendanceSessions(ctx context.Context, eventID, trainingID int64) ([]AttendanceSessionSummary, error) {
	rows, err := db.Select[AttendanceSessionSummary](ctx, `SELECT s.id, s.training_id, s.opens_at, s.closes_at, s.late_after, s.status,
		(SELECT COUNT(*)::int FROM attendance_records ar WHERE ar.attendance_session_id = s.id) AS recorded_count
		FROM attendance_sessions s
		WHERE s.event_id = ? AND s.training_id = ?
		ORDER BY s.opens_at ASC, s.id ASC`, eventID, trainingID)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []AttendanceSessionSummary{}
	}
	return rows, nil
}

func resolveAttendanceManager(ctx context.Context, slug string, trainingID int64) (campAccessContext, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return campAccessContext{}, err
	}
	if _, err := db.SelectOne[int64](ctx, `SELECT id FROM trainings WHERE id = ? AND event_id = ?`, trainingID, access.Event.ID); err != nil {
		return campAccessContext{}, err
	}
	if access.IsOrganizer {
		return access, nil
	}
	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return campAccessContext{}, err
	}
	if !isAssigned {
		return campAccessContext{}, sql.ErrNoRows
	}
	return access, nil
}

func (Yoklama) CreateSession(ctx context.Context, slug string, trainingID int64, in AttendanceSessionInput, info IstekBilgisi) (int64, error) {
	access, err := resolveAttendanceManager(ctx, slug, trainingID)
	if err != nil {
		return 0, err
	}
	if access.Event.Status == models.EventArchived {
		return 0, eventInput("status", "Arşivlenmiş etkinlikte yoklama oturumu açılamaz.")
	}
	if !in.ClosesAt.After(in.OpensAt) {
		return 0, eventInput("closes_at", "Kapanış zamanı açılış zamanından sonra olmalıdır.")
	}
	if in.LateAfter != nil && (in.LateAfter.Before(in.OpensAt) || !in.LateAfter.Before(in.ClosesAt)) {
		return 0, eventInput("late_after", "Geç kalma eşiği açılış ile kapanış zamanı arasında olmalıdır.")
	}

	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return 0, err
		}
		tr, err := db.SelectOne[struct {
			ID       int64
			StartsAt time.Time
			EndsAt   time.Time
			Status   string
		}](tx, `SELECT id, starts_at, ends_at, status FROM trainings WHERE id = ? AND event_id = ? FOR SHARE`, trainingID, access.Event.ID)
		if err != nil {
			return 0, err
		}
		if tr.Status == models.TrainingCancelled {
			return 0, eventInput("status", "İptal edilmiş eğitim için yoklama oturumu açılamaz.")
		}
		if in.OpensAt.Before(tr.StartsAt) || in.ClosesAt.After(tr.EndsAt) {
			return 0, eventInput("opens_at", "Yoklama oturumu eğitim saat aralığı içinde olmalıdır.")
		}

		sessionID, err := db.SelectOne[int64](tx, `INSERT INTO attendance_sessions
			(event_id, training_id, opens_at, closes_at, late_after, status)
			VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
			access.Event.ID, trainingID, in.OpensAt, in.ClosesAt, in.LateAfter, models.AttendanceSessionScheduled)
		if err != nil {
			return 0, err
		}
		if err := auditScoped(tx, info, &access.User.ID, &sessionID, &access.Event.ID, "yoklama_oturumu_acildi", "attendance_session", nil,
			&AuditState{
				TrainingID:              &trainingID,
				AttendanceSessionID:     &sessionID,
				AttendanceSessionStatus: models.AttendanceSessionScheduled,
			}); err != nil {
			return 0, err
		}
		return sessionID, nil
	})
}

func cancelTrainingAttendanceTx(tx context.Context, eventID, trainingID int64) error {
	if _, err := db.Exec(tx, `UPDATE attendance_sessions SET status = 'cancelled'
		WHERE event_id = ? AND training_id = ? AND status = 'scheduled'`, eventID, trainingID); err != nil {
		return err
	}
	// Oturum kilidini beklerken tamamlanan QR kayıtları da ikinci sorguda görünür.
	_, err := db.Exec(tx, `UPDATE attendance_qr_tokens t SET revoked_at = GREATEST(t.issued_at, ?)
		FROM attendance_sessions s WHERE t.event_id = s.event_id AND t.attendance_session_id = s.id
			AND s.event_id = ? AND s.training_id = ? AND s.status = 'cancelled' AND t.revoked_at IS NULL`,
		date.Now(tx), eventID, trainingID)
	return err
}

func (Yoklama) transitionSession(ctx context.Context, slug string, trainingID, sessionID int64, targetStatus string, info IstekBilgisi) error {
	access, err := resolveAttendanceManager(ctx, slug, trainingID)
	if err != nil {
		return err
	}
	if access.Event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte yoklama oturumu değiştirilemez.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		// Kilit sırası: etkinlik -> oturum -> QR token'ları.
		sess, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM attendance_sessions
			WHERE id = ? AND event_id = ? AND training_id = ? FOR UPDATE`, sessionID, access.Event.ID, trainingID)
		if err != nil {
			return err
		}
		if sess.Status != models.AttendanceSessionScheduled {
			return eventInput("status", "Yalnızca açık yoklama oturumu kapatılabilir veya iptal edilebilir.")
		}
		now := date.Now(tx)
		if _, err := db.Exec(tx, `UPDATE attendance_sessions SET status = ? WHERE id = ?`, targetStatus, sess.ID); err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE attendance_qr_tokens
			SET revoked_at = GREATEST(issued_at, ?)
			WHERE event_id = ? AND attendance_session_id = ? AND revoked_at IS NULL`, now, access.Event.ID, sess.ID); err != nil {
			return err
		}
		action := "yoklama_oturumu_kapatildi"
		if targetStatus == models.AttendanceSessionCancelled {
			action = "yoklama_oturumu_iptal_edildi"
		}
		return auditScoped(tx, info, &access.User.ID, &sess.ID, &access.Event.ID, action, "attendance_session",
			&AuditState{TrainingID: &trainingID, AttendanceSessionID: &sess.ID, AttendanceSessionStatus: sess.Status},
			&AuditState{TrainingID: &trainingID, AttendanceSessionID: &sess.ID, AttendanceSessionStatus: targetStatus})
	})
}

func (y Yoklama) CloseSession(ctx context.Context, slug string, trainingID, sessionID int64, info IstekBilgisi) error {
	return y.transitionSession(ctx, slug, trainingID, sessionID, models.AttendanceSessionClosed, info)
}

func (y Yoklama) CancelSession(ctx context.Context, slug string, trainingID, sessionID int64, info IstekBilgisi) error {
	return y.transitionSession(ctx, slug, trainingID, sessionID, models.AttendanceSessionCancelled, info)
}

func loadSessionCounts(ctx context.Context, eventID, sessionID int64) (AttendanceSessionCounts, error) {
	total, err := db.SelectOne[int](ctx, `SELECT COUNT(DISTINCT m.user_id)::int
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active`, eventID)
	if err != nil {
		return AttendanceSessionCounts{}, err
	}
	rows, err := db.Select[struct {
		Status string
		Count  int
	}](ctx, `SELECT status, COUNT(*)::int AS count
		FROM attendance_records
		WHERE event_id = ? AND attendance_session_id = ?
		GROUP BY status`, eventID, sessionID)
	if err != nil {
		return AttendanceSessionCounts{}, err
	}
	c := AttendanceSessionCounts{TotalParticipants: total}
	recorded := 0
	for _, r := range rows {
		recorded += r.Count
		switch r.Status {
		case models.AttendancePresent:
			c.Present = r.Count
		case models.AttendanceLate:
			c.Late = r.Count
		case models.AttendanceExcused:
			c.Excused = r.Count
		case models.AttendanceUnexcused:
			c.Unexcused = r.Count
		}
	}
	if total > recorded {
		c.Unrecorded = total - recorded
	}
	return c, nil
}

func issueQRTokenTx(tx context.Context, eventID, sessionID int64, ttlSeconds int) (AttendanceQRTokenView, error) {
	// Kilit sırası: oturum -> QR token'ı.
	sess, err := db.SelectOne[struct {
		ID       int64
		OpensAt  time.Time
		ClosesAt time.Time
		Status   string
	}](tx, `SELECT id, opens_at, closes_at, status FROM attendance_sessions
		WHERE id = ? AND event_id = ? FOR SHARE`, sessionID, eventID)
	if err != nil {
		return AttendanceQRTokenView{}, err
	}
	if sess.Status != models.AttendanceSessionScheduled {
		return AttendanceQRTokenView{}, eventInput("session", "Kapalı veya iptal edilmiş oturum için QR kodu üretilemez.")
	}
	now := date.Now(tx)
	if !now.Before(sess.ClosesAt) {
		return AttendanceQRTokenView{}, eventInput("session", "Yoklama oturumunun süresi dolmuş.")
	}

	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return AttendanceQRTokenView{}, err
	}
	tokenStr := base64.RawURLEncoding.EncodeToString(raw[:])
	digest := sha256.Sum256([]byte(tokenStr))
	expiresAt := now.Add(time.Duration(ttlSeconds) * time.Second)

	if _, err := db.Exec(tx, `INSERT INTO attendance_qr_tokens
		(event_id, attendance_session_id, token_digest, issued_at, expires_at)
		VALUES (?, ?, ?, ?, ?)`, eventID, sessionID, digest[:], now, expiresAt); err != nil {
		return AttendanceQRTokenView{}, err
	}

	counts, err := loadSessionCounts(tx, eventID, sessionID)
	if err != nil {
		return AttendanceQRTokenView{}, err
	}
	baseURL := strings.TrimRight(config.From(tx).App.URL, "/")
	return AttendanceQRTokenView{
		Token:             tokenStr,
		URL:               baseURL + "/yoklama/" + tokenStr,
		IssuedAt:          now,
		ExpiresAt:         expiresAt,
		TTLSeconds:        ttlSeconds,
		PresentCount:      counts.Present,
		LateCount:         counts.Late,
		TotalParticipants: counts.TotalParticipants,
	}, nil
}

func (Yoklama) IssueQRToken(ctx context.Context, slug string, trainingID, sessionID int64) (AttendanceQRTokenView, error) {
	access, err := resolveAttendanceManager(ctx, slug, trainingID)
	if err != nil {
		return AttendanceQRTokenView{}, err
	}
	if _, err := db.SelectOne[int64](ctx, `SELECT id FROM attendance_sessions WHERE id = ? AND event_id = ? AND training_id = ?`,
		sessionID, access.Event.ID, trainingID); err != nil {
		return AttendanceQRTokenView{}, err
	}
	cfg, err := loadAttendanceEventConfig(ctx, access.Event.ID)
	if err != nil {
		return AttendanceQRTokenView{}, err
	}
	return db.TransactionValue(ctx, func(tx context.Context) (AttendanceQRTokenView, error) {
		return issueQRTokenTx(tx, access.Event.ID, sessionID, cfg.QRSeconds)
	})
}

func (Yoklama) SessionDetail(ctx context.Context, slug string, trainingID, sessionID int64) (AttendanceSessionDetailView, error) {
	access, err := resolveAttendanceManager(ctx, slug, trainingID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}
	tr, err := loadSingleTraining(ctx, access.Event.ID, trainingID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}
	sess, err := db.SelectOne[AttendanceSessionSummary](ctx, `SELECT s.id, s.training_id, s.opens_at, s.closes_at, s.late_after, s.status,
		(SELECT COUNT(*)::int FROM attendance_records ar WHERE ar.attendance_session_id = s.id) AS recorded_count
		FROM attendance_sessions s
		WHERE s.id = ? AND s.event_id = ? AND s.training_id = ?`, sessionID, access.Event.ID, trainingID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}
	cfg, err := loadAttendanceEventConfig(ctx, access.Event.ID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}

	records, err := db.Select[AttendanceRecordRow](ctx, `SELECT m.user_id AS participant_user_id,
		coalesce(m.public_name, u.name) AS public_name,
		ar.id AS record_id,
		coalesce(ar.status, '') AS status,
		coalesce(ar.source, '') AS source,
		ar.recorded_at,
		coalesce(ar.change_reason, '') AS change_reason
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN attendance_records ar
			ON ar.event_id = m.event_id AND ar.attendance_session_id = ? AND ar.participant_user_id = m.user_id
		WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
		ORDER BY coalesce(m.public_name, u.name) ASC, m.user_id ASC`, sessionID, access.Event.ID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}
	if records == nil {
		records = []AttendanceRecordRow{}
	}

	changes, err := db.Select[AttendanceChangeView](ctx, `SELECT c.id, c.attendance_record_id AS record_id,
		coalesce((SELECT m.public_name FROM event_memberships m
			WHERE m.event_id = ar.event_id AND m.user_id = ar.participant_user_id AND m.role = 'participant' AND m.revoked_at IS NULL
			ORDER BY m.id ASC LIMIT 1), pu.name) AS participant_name,
		cu.name AS changed_by_name,
		c.old_status, c.new_status, c.reason, c.changed_at
		FROM attendance_changes c
		JOIN attendance_records ar ON ar.id = c.attendance_record_id
		JOIN users pu ON pu.id = ar.participant_user_id
		JOIN users cu ON cu.id = c.changed_by
		WHERE ar.event_id = ? AND ar.attendance_session_id = ?
		ORDER BY c.changed_at DESC, c.id DESC`, access.Event.ID, sessionID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}
	if changes == nil {
		changes = []AttendanceChangeView{}
	}

	counts, err := loadSessionCounts(ctx, access.Event.ID, sessionID)
	if err != nil {
		return AttendanceSessionDetailView{}, err
	}

	var initialQR *AttendanceQRTokenView
	now := date.Now(ctx)
	if sess.Status == models.AttendanceSessionScheduled && now.Before(sess.ClosesAt) && access.Event.Status != models.EventArchived {
		tok, err := db.TransactionValue(ctx, func(tx context.Context) (AttendanceQRTokenView, error) {
			return issueQRTokenTx(tx, access.Event.ID, sessionID, cfg.QRSeconds)
		})
		if err == nil {
			initialQR = &tok
		}
	}

	return AttendanceSessionDetailView{
		Event:            access.Event,
		TimeZone:         eventTimeZone(ctx, access.Event.ID),
		Training:         tr,
		Session:          sess,
		QRValiditySecond: cfg.QRSeconds,
		CanEdit:          access.Event.Status != models.EventArchived && sess.Status != models.AttendanceSessionCancelled,
		Counts:           counts,
		InitialQR:        initialQR,
		Records:          records,
		Changes:          changes,
	}, nil
}

func (Yoklama) PreviewQRToken(ctx context.Context, rawToken string) (AttendanceQRPreview, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return AttendanceQRPreview{}, sql.ErrNoRows
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || len(rawToken) > 128 {
		return AttendanceQRPreview{
			Token:   rawToken,
			Valid:   false,
			Message: "QR kodu geçersiz veya süresi dolmuş.",
		}, nil
	}
	digest := sha256.Sum256([]byte(rawToken))
	row, err := db.SelectOne[struct {
		TokenID       int64
		EventID       int64
		SessionID     int64
		EventSlug     string
		EventName     string
		TrainingTitle string
		OpensAt       time.Time
		ClosesAt      time.Time
		SessionStatus string
		IssuedAt      time.Time
		ExpiresAt     time.Time
		RevokedAt     *time.Time
	}](ctx, `SELECT t.id AS token_id, t.event_id, t.attendance_session_id AS session_id,
		e.slug AS event_slug, e.name AS event_name, tr.title AS training_title,
		s.opens_at, s.closes_at, s.status AS session_status,
		t.issued_at, t.expires_at, t.revoked_at
		FROM attendance_qr_tokens t
		JOIN attendance_sessions s ON s.id = t.attendance_session_id AND s.event_id = t.event_id
		JOIN trainings tr ON tr.id = s.training_id AND tr.event_id = s.event_id
		JOIN events e ON e.id = t.event_id
		WHERE t.token_digest = ?`, digest[:])
	if errors.Is(err, sql.ErrNoRows) {
		return AttendanceQRPreview{
			Token:   rawToken,
			Valid:   false,
			Message: "QR kodu geçersiz veya süresi dolmuş.",
		}, nil
	}
	if err != nil {
		return AttendanceQRPreview{}, err
	}

	preview := AttendanceQRPreview{
		Token:           rawToken,
		EventSlug:       row.EventSlug,
		EventName:       row.EventName,
		TrainingTitle:   row.TrainingTitle,
		SessionOpensAt:  &row.OpensAt,
		SessionClosesAt: &row.ClosesAt,
	}

	isParticipant, err := models.HasEventRole(ctx, user, row.EventID, models.EventParticipant)
	if err != nil {
		return AttendanceQRPreview{}, err
	}
	if !isParticipant {
		preview.Message = "Bu etkinliğin onaylı katılımcısı olmadığınız için yoklamaya katılamazsınız."
		return preview, nil
	}

	existingStatus, err := db.SelectOne[string](ctx, `SELECT status FROM attendance_records
		WHERE attendance_session_id = ? AND participant_user_id = ?`, row.SessionID, user.ID)
	if err == nil {
		preview.Valid = true
		preview.AlreadyRecorded = true
		preview.ExistingStatus = existingStatus
		preview.Message = "Bu oturum için zaten yoklamaya kaydedildiniz."
		return preview, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return AttendanceQRPreview{}, err
	}

	now := date.Now(ctx)
	if row.RevokedAt != nil || row.SessionStatus != models.AttendanceSessionScheduled ||
		now.Before(row.IssuedAt) || !now.Before(row.ExpiresAt) ||
		now.Before(row.OpensAt) || !now.Before(row.ClosesAt) {
		preview.Message = "QR kodunun süresi dolmuş veya yoklama oturumu kapalı."
		return preview, nil
	}

	preview.Valid = true
	preview.CanCheckIn = true
	return preview, nil
}

func (Yoklama) CheckInByQR(ctx context.Context, rawToken string, info IstekBilgisi) (AttendanceCheckInResult, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return AttendanceCheckInResult{}, sql.ErrNoRows
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" || len(rawToken) > 128 {
		return AttendanceCheckInResult{}, eventInput("token", "QR kodu geçersiz veya süresi dolmuş.")
	}
	digest := sha256.Sum256([]byte(rawToken))

	var result AttendanceCheckInResult
	err := db.Transaction(ctx, func(tx context.Context) error {
		tok, err := db.SelectOne[struct {
			ID            int64
			EventID       int64
			SessionID     int64
			TrainingID    int64
			EventSlug     string
			EventName     string
			TrainingTitle string
		}](tx, `SELECT t.id, t.event_id, t.attendance_session_id AS session_id, tr.id AS training_id,
			e.slug AS event_slug, e.name AS event_name, tr.title AS training_title
			FROM attendance_qr_tokens t
			JOIN attendance_sessions s ON s.id = t.attendance_session_id AND s.event_id = t.event_id
			JOIN trainings tr ON tr.id = s.training_id AND tr.event_id = s.event_id
			JOIN events e ON e.id = t.event_id
			WHERE t.token_digest = ?`, digest[:])
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("token", "QR kodu geçersiz veya süresi dolmuş.")
		}
		if err != nil {
			return err
		}

		// Aktif katılımcı üyeliği aynı transaction içinde servis katmanında doğrulanır.
		isParticipant, err := models.HasEventRole(tx, user, tok.EventID, models.EventParticipant)
		if err != nil {
			return err
		}
		if !isParticipant {
			return ErrCampForbidden
		}

		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, tok.EventID); err != nil {
			return err
		}
		trainingStatus, err := db.SelectOne[string](tx, `SELECT status FROM trainings WHERE event_id = ? AND id = ? FOR SHARE`, tok.EventID, tok.TrainingID)
		if err != nil {
			return err
		}
		if trainingStatus == models.TrainingCancelled {
			return eventInput("token", "Eğitim iptal edildiği için yoklama alınamaz.")
		}

		// Trigger (guard_attendance_record) oturumu ve token'ı FOR SHARE ile kilitler,
		// süre/iptal/pencere kurallarını NEW.recorded_at üzerinden denetler ve late_after sonrası 'late' atar.
		// UNIQUE(attendance_session_id, participant_user_id) mükerrer kaydı DB seviyesinde engeller.
		now := date.Now(tx)
		inserted, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `INSERT INTO attendance_records
			(event_id, attendance_session_id, participant_user_id, participant_role, qr_token_id, source, status, changed_by, recorded_at)
			VALUES (?, ?, ?, 'participant', ?, 'qr', 'present', ?, ?)
			RETURNING id, status`, tok.EventID, tok.SessionID, user.ID, tok.ID, user.ID, now)
		if err != nil {
			return err
		}

		if err := auditScoped(tx, info, &user.ID, &inserted.ID, &tok.EventID, "yoklama_qr_kaydedildi", "attendance_record", nil,
			&AuditState{
				AttendanceSessionID: &tok.SessionID,
				AttendanceRecordID:  &inserted.ID,
				AttendanceStatus:    inserted.Status,
				AttendanceSource:    models.AttendanceSourceQR,
			}); err != nil {
			return err
		}

		result = AttendanceCheckInResult{
			EventSlug:     tok.EventSlug,
			EventName:     tok.EventName,
			TrainingTitle: tok.TrainingTitle,
			Status:        inserted.Status,
		}
		return nil
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return AttendanceCheckInResult{}, eventInput("token", "Bu oturum için zaten yoklamaya kaydedildiniz.")
		}
		if isSQLState(err, "23514") {
			return AttendanceCheckInResult{}, eventInput("token", "QR kodunun süresi dolmuş veya yoklama oturumu kapalı.")
		}
		return AttendanceCheckInResult{}, err
	}
	return result, nil
}

func (Yoklama) RecordManual(ctx context.Context, slug string, trainingID, sessionID int64, in ManualAttendanceInput, info IstekBilgisi) error {
	access, err := resolveAttendanceManager(ctx, slug, trainingID)
	if err != nil {
		return err
	}
	if access.Event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte yoklama kaydedilemez.")
	}
	validStatuses := []string{
		models.AttendancePresent,
		models.AttendanceLate,
		models.AttendanceExcused,
		models.AttendanceUnexcused,
	}
	if !slices.Contains(validStatuses, in.Status) {
		return eventInput("status", "Geçerli bir yoklama durumu seçin.")
	}
	reason := strings.TrimSpace(in.Reason)
	if len([]rune(reason)) > 500 {
		return eventInput("reason", "Gerekçe en fazla 500 karakter olabilir.")
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		sess, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM attendance_sessions
			WHERE id = ? AND event_id = ? AND training_id = ? FOR SHARE`, sessionID, access.Event.ID, trainingID)
		if err != nil {
			return err
		}
		if sess.Status == models.AttendanceSessionCancelled {
			return eventInput("status", "İptal edilmiş oturuma yoklama kaydedilemez.")
		}

		isParticipant, err := db.SelectOne[bool](tx, `SELECT EXISTS (
			SELECT 1 FROM event_memberships m
			JOIN users u ON u.id = m.user_id
			WHERE m.event_id = ? AND m.user_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
		)`, access.Event.ID, in.ParticipantUserID)
		if err != nil {
			return err
		}
		if !isParticipant {
			return eventInput("participant_user_id", "Seçilen kullanıcı bu etkinliğin aktif katılımcısı değil.")
		}

		existing, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM attendance_records
			WHERE event_id = ? AND attendance_session_id = ? AND participant_user_id = ? FOR UPDATE`,
			access.Event.ID, sessionID, in.ParticipantUserID)
		if errors.Is(err, sql.ErrNoRows) {
			recID, err := db.SelectOne[int64](tx, `INSERT INTO attendance_records
				(event_id, attendance_session_id, participant_user_id, participant_role, qr_token_id, source, status, changed_by, change_reason, recorded_at)
				VALUES (?, ?, ?, 'participant', NULL, 'manual', ?, ?, NULLIF(?, ''), ?) RETURNING id`,
				access.Event.ID, sessionID, in.ParticipantUserID, in.Status, access.User.ID, reason, date.Now(tx))
			if err != nil {
				return err
			}
			return auditScoped(tx, info, &access.User.ID, &recID, &access.Event.ID, "yoklama_manuel_kaydedildi", "attendance_record", nil,
				&AuditState{
					AttendanceSessionID: &sessionID,
					AttendanceRecordID:  &recID,
					AttendanceStatus:    in.Status,
					AttendanceSource:    models.AttendanceSourceManual,
				})
		}
		if err != nil {
			return err
		}

		if existing.Status == in.Status {
			return eventInput("status", "Yoklama durumu zaten bu değerde.")
		}
		if reason == "" {
			return eventInput("reason", "Var olan yoklama kaydını değiştirmek için gerekçe zorunludur.")
		}

		if _, err := db.Exec(tx, `UPDATE attendance_records
			SET status = ?, changed_by = ?, change_reason = ?
			WHERE id = ?`, in.Status, access.User.ID, reason, existing.ID); err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &existing.ID, &access.Event.ID, "yoklama_duzeltildi", "attendance_record",
			&AuditState{
				AttendanceSessionID: &sessionID,
				AttendanceRecordID:  &existing.ID,
				AttendanceStatus:    existing.Status,
			},
			&AuditState{
				AttendanceSessionID: &sessionID,
				AttendanceRecordID:  &existing.ID,
				AttendanceStatus:    in.Status,
			})
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return eventInput("participant_user_id", "Bu oturumda bu katılımcı için zaten kayıt var.")
		}
		if isSQLState(err, "23514") {
			return eventInput("reason", "Yoklama düzeltmesi yeni durum ve gerekçe gerektirir.")
		}
		return err
	}
	return nil
}

// computeAttendanceMetrics kapanmış ve iptal edilmemiş oturumlar üzerinden devam oranını hesaplar.
// Mazeretli devamsızlık (excused_absence) paydadan düşülür; kaydı olmayan kapanmış oturum mazeretsiz sayılır.
func computeAttendanceMetrics(closedSessionIDs []int64, statusBySession map[int64]string, threshold, warningThreshold int) AttendanceMetrics {
	m := AttendanceMetrics{
		ClosedSessions:   len(closedSessionIDs),
		ThresholdPercent: threshold,
		WarningPercent:   warningThreshold,
	}
	for _, sid := range closedSessionIDs {
		st, ok := statusBySession[sid]
		if !ok {
			m.UnexcusedCount++
			continue
		}
		switch st {
		case models.AttendancePresent:
			m.PresentCount++
		case models.AttendanceLate:
			m.LateCount++
		case models.AttendanceExcused:
			m.ExcusedCount++
		default:
			m.UnexcusedCount++
		}
	}
	m.CountedSessions = m.ClosedSessions - m.ExcusedCount
	if m.CountedSessions <= 0 {
		m.CountedSessions = 0
		m.Rate = 100
		m.MeetsRequirement = true
		m.NeedsWarning = false
		m.DistanceToThreshold = math.Round((m.Rate-float64(threshold))*100) / 100
		return m
	}
	attended := m.PresentCount + m.LateCount
	m.Rate = math.Round((float64(attended)/float64(m.CountedSessions))*10000) / 100
	m.DistanceToThreshold = math.Round((m.Rate-float64(threshold))*100) / 100
	attendedPercent := int64(attended) * 100
	counted := int64(m.CountedSessions)
	m.MeetsRequirement = attendedPercent >= counted*int64(threshold)
	m.NeedsWarning = attendedPercent < counted*int64(warningThreshold)
	return m
}

func (Yoklama) MyAttendance(ctx context.Context, slug string) (ParticipantAttendanceView, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return ParticipantAttendanceView{}, err
	}
	cfg, err := loadAttendanceEventConfig(ctx, access.Event.ID)
	if err != nil {
		return ParticipantAttendanceView{}, err
	}

	rows, err := db.Select[ParticipantSessionAttendance](ctx, `SELECT s.id AS session_id, s.training_id, tr.title AS training_title,
		s.opens_at, s.closes_at, s.status AS session_status,
		coalesce(ar.status, '') AS status,
		coalesce(ar.source, '') AS source,
		ar.recorded_at
		FROM attendance_sessions s
		JOIN trainings tr ON tr.id = s.training_id AND tr.event_id = s.event_id
		LEFT JOIN attendance_records ar
			ON ar.event_id = s.event_id AND ar.attendance_session_id = s.id AND ar.participant_user_id = ?
		WHERE s.event_id = ? AND s.status <> 'cancelled'
		ORDER BY s.opens_at ASC, s.id ASC`, access.User.ID, access.Event.ID)
	if err != nil {
		return ParticipantAttendanceView{}, err
	}
	if rows == nil {
		rows = []ParticipantSessionAttendance{}
	}

	var closedIDs []int64
	statusBySession := make(map[int64]string)
	for i := range rows {
		if rows[i].SessionStatus == models.AttendanceSessionClosed {
			closedIDs = append(closedIDs, rows[i].SessionID)
			if rows[i].Status != "" {
				statusBySession[rows[i].SessionID] = rows[i].Status
			} else {
				rows[i].Status = models.AttendanceUnexcused
			}
		}
	}

	return ParticipantAttendanceView{
		Event:    access.Event,
		TimeZone: eventTimeZone(ctx, access.Event.ID),
		Metrics:  computeAttendanceMetrics(closedIDs, statusBySession, cfg.ThresholdPercent, cfg.WarningPercent),
		Sessions: rows,
	}, nil
}

func (Yoklama) EventAttendanceReport(ctx context.Context, eventID int64, filter string) (EventAttendanceReportView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return EventAttendanceReportView{}, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return EventAttendanceReportView{}, err
	}
	cfg, err := loadAttendanceEventConfig(ctx, eventID)
	if err != nil {
		return EventAttendanceReportView{}, err
	}

	closedIDs, err := db.Select[int64](ctx, `SELECT id FROM attendance_sessions
		WHERE event_id = ? AND status = 'closed' ORDER BY id ASC`, eventID)
	if err != nil {
		return EventAttendanceReportView{}, err
	}

	participants, err := db.Select[struct {
		UserID     int64
		PublicName string
	}](ctx, `SELECT m.user_id, coalesce(m.public_name, u.name) AS public_name
		FROM event_memberships m
		JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
		ORDER BY coalesce(m.public_name, u.name) ASC, m.user_id ASC`, eventID)
	if err != nil {
		return EventAttendanceReportView{}, err
	}

	recRows, err := db.Select[struct {
		ParticipantUserID int64
		SessionID         int64
		Status            string
	}](ctx, `SELECT ar.participant_user_id, ar.attendance_session_id AS session_id, ar.status
		FROM attendance_records ar
		JOIN attendance_sessions s ON s.id = ar.attendance_session_id AND s.event_id = ar.event_id
		WHERE ar.event_id = ? AND s.status = 'closed'`, eventID)
	if err != nil {
		return EventAttendanceReportView{}, err
	}
	recByUser := make(map[int64]map[int64]string)
	for _, r := range recRows {
		if recByUser[r.ParticipantUserID] == nil {
			recByUser[r.ParticipantUserID] = make(map[int64]string)
		}
		recByUser[r.ParticipantUserID][r.SessionID] = r.Status
	}

	warnRows, err := db.Select[struct {
		RecipientUserID int64
		Status          string
		SentAt          *time.Time
	}](ctx, `SELECT recipient_user_id, status, sent_at
		FROM mail_deliveries
		WHERE event_id = ? AND kind = ?`, eventID, models.MailKindAttendanceWarning)
	if err != nil {
		return EventAttendanceReportView{}, err
	}
	warnByUser := make(map[int64]struct {
		Status string
		SentAt *time.Time
	})
	for _, w := range warnRows {
		warnByUser[w.RecipientUserID] = struct {
			Status string
			SentAt *time.Time
		}{Status: w.Status, SentAt: w.SentAt}
	}

	if filter != "esik_alti" && filter != "uyari" {
		filter = "hepsi"
	}

	var (
		filtered       []EventParticipantAttendanceRow
		belowThreshold int
		belowWarning   int
	)
	for _, p := range participants {
		metrics := computeAttendanceMetrics(closedIDs, recByUser[p.UserID], cfg.ThresholdPercent, cfg.WarningPercent)
		if !metrics.MeetsRequirement {
			belowThreshold++
		}
		if metrics.NeedsWarning {
			belowWarning++
		}
		if filter == "esik_alti" && metrics.MeetsRequirement {
			continue
		}
		if filter == "uyari" && !metrics.NeedsWarning {
			continue
		}
		w, hasWarn := warnByUser[p.UserID]
		filtered = append(filtered, EventParticipantAttendanceRow{
			UserID:        p.UserID,
			PublicName:    p.PublicName,
			Metrics:       metrics,
			WarningSent:   hasWarn,
			WarningStatus: w.Status,
			WarningSentAt: w.SentAt,
		})
	}
	if filtered == nil {
		filtered = []EventParticipantAttendanceRow{}
	}

	return EventAttendanceReportView{
		Event:            event,
		TimeZone:         eventTimeZone(ctx, eventID),
		Filter:           filter,
		ThresholdPercent: cfg.ThresholdPercent,
		WarningPercent:   cfg.WarningPercent,
		QRValiditySecond: cfg.QRSeconds,
		ClosedSessions:   len(closedIDs),
		TotalCount:       len(participants),
		BelowThreshold:   belowThreshold,
		BelowWarning:     belowWarning,
		Participants:     filtered,
	}, nil
}

// QueueAttendanceWarnings yayındaki etkinliklerde uyarı eşiğinin altına ilk kez düşen katılımcılara
// bir kez devamsızlık uyarısı e-postası kuyruğa ekler (DB kısmi UNIQUE indeksi çift gönderimi engeller).
func (Yoklama) QueueAttendanceWarnings(ctx context.Context) (int, error) {
	eventIDs, err := db.Select[int64](ctx, `SELECT id FROM events WHERE status = 'published' ORDER BY id ASC`)
	if err != nil {
		return 0, err
	}

	var deliveryIDs []int64
	for _, eventID := range eventIDs {
		cfg, err := loadAttendanceEventConfig(ctx, eventID)
		if err != nil {
			return 0, err
		}
		closedIDs, err := db.Select[int64](ctx, `SELECT id FROM attendance_sessions
			WHERE event_id = ? AND status = 'closed' ORDER BY id ASC`, eventID)
		if err != nil {
			return 0, err
		}
		if len(closedIDs) == 0 {
			continue
		}

		participantIDs, err := db.Select[int64](ctx, `SELECT DISTINCT m.user_id
			FROM event_memberships m
			JOIN users u ON u.id = m.user_id
			WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
			ORDER BY m.user_id ASC`, eventID)
		if err != nil {
			return 0, err
		}
		recRows, err := db.Select[struct {
			ParticipantUserID int64
			SessionID         int64
			Status            string
		}](ctx, `SELECT ar.participant_user_id, ar.attendance_session_id AS session_id, ar.status
			FROM attendance_records ar
			JOIN attendance_sessions s ON s.id = ar.attendance_session_id AND s.event_id = ar.event_id
			WHERE ar.event_id = ? AND s.status = 'closed'`, eventID)
		if err != nil {
			return 0, err
		}
		recByUser := make(map[int64]map[int64]string)
		for _, r := range recRows {
			if recByUser[r.ParticipantUserID] == nil {
				recByUser[r.ParticipantUserID] = make(map[int64]string)
			}
			recByUser[r.ParticipantUserID][r.SessionID] = r.Status
		}

		now := date.Now(ctx)
		for _, uid := range participantIDs {
			metrics := computeAttendanceMetrics(closedIDs, recByUser[uid], cfg.ThresholdPercent, cfg.WarningPercent)
			if !metrics.NeedsWarning {
				continue
			}
			delID, err := db.SelectOne[int64](ctx, `INSERT INTO mail_deliveries
				(event_id, invitation_id, training_id, schedule_version, kind, recipient_user_id, status, attempts, created_at)
				VALUES (?, NULL, NULL, NULL, ?, ?, ?, 0, ?)
				ON CONFLICT (event_id, recipient_user_id, kind) WHERE kind = 'devamsizlik_uyarisi' DO NOTHING
				RETURNING id`,
				eventID, models.MailKindAttendanceWarning, uid, models.MailStatusQueued, now)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return len(deliveryIDs), err
			}
			deliveryIDs = append(deliveryIDs, delID)
		}
	}

	return len(deliveryIDs), dispatchMailIDs(ctx, deliveryIDs, models.MailKindAttendanceWarning)
}

func (y Yoklama) ProcessAttendanceWarningMail(ctx context.Context, deliveryID int64) error {
	var (
		recipientEmail string
		mailable       AttendanceWarningMail
		found          bool
		lease          time.Time
	)

	err := db.Transaction(ctx, func(tx context.Context) error {
		var err error
		lease, err = claimMailDelivery(tx, deliveryID, models.MailKindAttendanceWarning)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			ID              int64
			EventID         int64
			RecipientUserID int64
			Email           string
			RecipientName   string
			EventSlug       string
			EventName       string
		}](tx, `SELECT m.id, m.event_id, m.recipient_user_id, u.email, u.name AS recipient_name,
			e.slug AS event_slug, e.name AS event_name
			FROM mail_deliveries m
			JOIN users u ON u.id = m.recipient_user_id
			JOIN events e ON e.id = m.event_id
			WHERE m.id = ?`, deliveryID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		cfg, err := loadAttendanceEventConfig(tx, row.EventID)
		if err != nil {
			return err
		}
		closedIDs, err := db.Select[int64](tx, `SELECT id FROM attendance_sessions
			WHERE event_id = ? AND status = 'closed'`, row.EventID)
		if err != nil {
			return err
		}
		recRows, err := db.Select[struct {
			SessionID int64
			Status    string
		}](tx, `SELECT ar.attendance_session_id AS session_id, ar.status
			FROM attendance_records ar
			JOIN attendance_sessions s ON s.id = ar.attendance_session_id AND s.event_id = ar.event_id
			WHERE ar.event_id = ? AND ar.participant_user_id = ? AND s.status = 'closed'`,
			row.EventID, row.RecipientUserID)
		if err != nil {
			return err
		}
		statusMap := make(map[int64]string, len(recRows))
		for _, r := range recRows {
			statusMap[r.SessionID] = r.Status
		}
		metrics := computeAttendanceMetrics(closedIDs, statusMap, cfg.ThresholdPercent, cfg.WarningPercent)

		found = true
		recipientEmail = row.Email
		baseURL := strings.TrimRight(config.From(tx).App.URL, "/")
		mailable = AttendanceWarningMail{
			EventName:        row.EventName,
			AttendanceRate:   metrics.Rate,
			ThresholdPercent: cfg.ThresholdPercent,
			WarningPercent:   cfg.WarningPercent,
			AttendanceLink:   baseURL + "/etkinlikler/" + row.EventSlug + "/kamp/devam",
		}
		mailable.Ozel, err = customEventMail(tx, row.EventID, models.MailKindAttendanceWarning, map[string]string{
			"etkinlik": row.EventName, "ad_soyad": row.RecipientName,
			"devam_orani": strconv.FormatFloat(metrics.Rate, 'f', 2, 64),
			"devam_esigi": strconv.Itoa(cfg.ThresholdPercent), "uyari_esigi": strconv.Itoa(cfg.WarningPercent),
			"baglanti": mailable.AttendanceLink})
		return err
	})
	if err != nil || !found {
		return err
	}

	var sendErr error
	if y.MailSender != nil {
		sendErr = y.MailSender(ctx, recipientEmail, mailable)
	} else {
		sendErr = laravelmail.To(laravelmail.Addr(recipientEmail)).Send(ctx, mailable)
	}

	return finishMailDelivery(ctx, deliveryID, lease, sendErr)
}
