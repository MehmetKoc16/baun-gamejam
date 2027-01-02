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
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/queue"

	"app/models"
)

const (
	defaultConfirmHours = 72
	activationTokenTTL  = 72 * time.Hour
	maxMailAttempts     = 5
	maxDeadlockRetries  = 3
)

var (
	ErrQuotaFull = errors.New("Bu kategori için kontenjan doldu.")

	mailErrEmailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	mailErrURLPattern   = regexp.MustCompile(`https?://\S+`)
	mailErrTokenPattern = regexp.MustCompile(`[A-Za-z0-9_-]{24,}`)
)

type Kabul struct {
	// MailSender testlerde e-posta gönderim hatasını taklit etmek için değiştirilebilir.
	MailSender func(ctx context.Context, to string, message laravelmail.Mailable) error
}

type InvitationMail struct {
	EventName       string
	Reminder        bool
	NeedsActivation bool
	ActivationLink  string
	InvitationLink  string
	ExpiresAt       time.Time
}

func (m InvitationMail) Build() laravelmail.Message {
	deadline := m.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC")
	var body strings.Builder
	subject := m.EventName + " — Katılım Daveti"
	if m.Reminder {
		subject = m.EventName + " — Katılım onayı hatırlatması"
		fmt.Fprintf(&body, "Katılım davetinize henüz yanıt vermediniz; onay süresi dolmak üzere.\n\n")
	}
	fmt.Fprintf(&body, "%s etkinliğine kabul edildiniz.\n\n", m.EventName)
	if m.NeedsActivation && m.ActivationLink != "" {
		fmt.Fprintf(&body, "1) Önce hesabınızı etkinleştirip parolanızı belirleyin (72 saat geçerlidir):\n%s\n\n", m.ActivationLink)
		fmt.Fprintf(&body, "2) Giriş yaptıktan sonra katılımınızı onaylayın veya reddedin (son tarih: %s):\n%s\n", deadline, m.InvitationLink)
	} else {
		fmt.Fprintf(&body, "Katılımınızı onaylamak veya reddetmek için giriş yapıp şu bağlantıyı açın (son tarih: %s):\n%s\n", deadline, m.InvitationLink)
	}
	return laravelmail.Message{
		Subject: subject,
		Text:    body.String(),
	}
}

// SendInvitationMail, mail_deliveries satırındaki davet e-postasını gönderir.
// Import döngüsünü önlemek için services paketinde tanımlanır ve jobs.All listesine kaydedilir.
type SendInvitationMail struct {
	DeliveryID int64
}

func (SendInvitationMail) JobName() string {
	return "kabul.davet_epostasi_gonder"
}

func (SendInvitationMail) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 30 * time.Second,
	}
}

func (j SendInvitationMail) Handle(ctx context.Context) error {
	return From(ctx).Kabul.ProcessMailDelivery(ctx, j.DeliveryID)
}

type CategoryAcceptanceSummary struct {
	Category        string `json:"category"`
	Capacity        int32  `json:"capacity"`
	AcceptedCount   int32  `json:"accepted_count"`
	PendingCount    int32  `json:"pending_count"`
	EmptyCount      int32  `json:"empty_count"`
	WaitlistedCount int32  `json:"waitlisted_count"`
}

type InvitationListItem struct {
	ID                int64      `json:"id"`
	ApplicationID     int64      `json:"application_id"`
	FullName          string     `json:"full_name"`
	Category          string     `json:"category"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	ExpiresAt         time.Time  `json:"expires_at"`
	RespondedAt       *time.Time `json:"responded_at"`
	MailDeliveryID    *int64     `json:"mail_delivery_id"`
	MailStatus        string     `json:"mail_status"`
	MailAttempts      int        `json:"mail_attempts"`
	MailLastError     string     `json:"mail_last_error"`
	MailSentAt        *time.Time `json:"mail_sent_at"`
	MailNextAttemptAt *time.Time `json:"mail_next_attempt_at"`
}

type AcceptanceOverview struct {
	Event               models.Event                `json:"event"`
	ConfirmHours        int                         `json:"confirm_hours"`
	UninvitedSelected   int                         `json:"uninvited_selected"`
	OverduePendingCount int                         `json:"overdue_pending_count"`
	Categories          []CategoryAcceptanceSummary `json:"categories"`
	Invitations         []InvitationListItem        `json:"invitations"`
}

type ParticipantInvitationView struct {
	EventSlug   string     `json:"event_slug"`
	EventName   string     `json:"event_name"`
	EventYear   int        `json:"event_year"`
	ID          int64      `json:"id"`
	Category    string     `json:"category"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	RespondedAt *time.Time `json:"responded_at"`
	IsExpired   bool       `json:"is_expired"`
	CanRespond  bool       `json:"can_respond"`
}

type sqlStateError interface {
	SQLState() string
}

func isSQLState(err error, code string) bool {
	var stateErr sqlStateError
	if errors.As(err, &stateErr) && stateErr.SQLState() == code {
		return true
	}
	if code == "23514" && db.FailureOf(err) == db.CheckViolation {
		return true
	}
	if (code == "40001" || code == "40P01") && db.FailureOf(err) == db.Deadlock {
		return true
	}
	return false
}

func runWithDeadlockRetry(ctx context.Context, fn func(tx context.Context) error) error {
	var err error
	for attempt := range maxDeadlockRetries {
		err = db.Transaction(ctx, fn)
		if err == nil {
			return nil
		}
		if !isSQLState(err, "40001") && !isSQLState(err, "40P01") {
			return err
		}
		if attempt == maxDeadlockRetries-1 {
			return err
		}
	}
	return err
}

func sanitizeMailError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	msg = mailErrURLPattern.ReplaceAllString(msg, "[gizli]")
	msg = mailErrEmailPattern.ReplaceAllString(msg, "[gizli]")
	msg = mailErrTokenPattern.ReplaceAllString(msg, "[gizli]")
	msg = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, msg)
	msg = strings.Join(strings.Fields(msg), " ")
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "E-posta gönderimi başarısız oldu."
	}
	runes := []rune(msg)
	if len(runes) > 200 {
		msg = string(runes[:200])
	}
	return msg
}

func mailRetryBackoff(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	minutes := 1 << (attempts - 1)
	if minutes > 60 {
		minutes = 60
	}
	return time.Duration(minutes) * time.Minute
}

func confirmHoursSetting(ctx context.Context, eventID int64) (int, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'onay_suresi_saat'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultConfirmHours, nil
	}
	if err != nil {
		return 0, err
	}
	var hours int
	if err := json.Unmarshal([]byte(raw), &hours); err != nil || hours < 1 || hours > 720 {
		return defaultConfirmHours, nil
	}
	return hours, nil
}

func generateActivationToken(tx context.Context, userID int64, ttl time.Duration) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	digest := sha256.Sum256([]byte(token))
	now := date.Now(tx)
	_, err := db.Exec(tx, `INSERT INTO auth_tokens (user_id, token_digest, purpose, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?)`, userID, digest[:], Activation, now, now.Add(ttl))
	if err != nil {
		return "", err
	}
	return token, nil
}

func revokeActivationTokens(tx context.Context, userID int64) error {
	_, err := db.Table("auth_tokens").
		Where("user_id", "=", userID).
		Where("purpose", "=", Activation).
		WhereNull("used_at").
		WhereNull("revoked_at").
		Update(tx, db.Values{"revoked_at": date.Now(tx)})
	return err
}

func ensureApplicantUserTx(tx context.Context, info IstekBilgisi, actorID, studentID int64, fullName, email string) (int64, bool, error) {
	email = NormalizeEmail(email)
	existing, err := db.SelectOne[struct {
		ID       int64
		IsActive bool
	}](tx, `SELECT id, is_active FROM users WHERE email = ? FOR UPDATE`, email)
	if err == nil {
		if _, linkErr := db.Exec(tx, `UPDATE students SET user_id = ? WHERE id = ? AND user_id IS NULL`, existing.ID, studentID); linkErr != nil {
			return 0, false, linkErr
		}
		return existing.ID, existing.IsActive, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}

	now := date.Now(tx)
	userID, err := db.SelectOne[int64](tx, `INSERT INTO users
		(name, email, password, is_system_admin, is_active, created_at, updated_at)
		VALUES (?, ?, '', false, false, ?, ?) RETURNING id`,
		strings.TrimSpace(fullName), email, now, now)
	if err != nil {
		return 0, false, err
	}
	if _, err := db.Exec(tx, `UPDATE students SET user_id = ? WHERE id = ? AND user_id IS NULL`, userID, studentID); err != nil {
		return 0, false, err
	}
	if err := audit(tx, info, &actorID, &userID, KullaniciOlusturuldu, "user", nil,
		&AuditState{Active: new(false), SystemAdmin: new(false)}); err != nil {
		return 0, false, err
	}
	return userID, false, nil
}

type inviteTarget struct {
	ApplicationID   int64
	StudentID       int64
	Category        string
	DecisionID      int64
	FullName        string
	UniversityEmail string
}

// notYetInvitedSQL bir asil kararının tek davet üretmesini sağlar: daveti reddeden, süresini geçiren ya da
// etkinlikten çıkarılan kişi toplu gönderimle geri dönemez, önce yeni bir seçim kararı gerekir.
const notYetInvitedSQL = `NOT EXISTS (SELECT 1 FROM invitations i WHERE i.application_id = a.id
	AND (i.status IN ('pending', 'confirmed') OR i.decision_id = latest.id))`

func createInvitationForApplicationTx(
	tx context.Context,
	info IstekBilgisi,
	actorID int64,
	eventID int64,
	confirmHours int,
	target inviteTarget,
) (int64, error) {
	userID, isActive, err := ensureApplicantUserTx(tx, info, actorID, target.StudentID, target.FullName, target.UniversityEmail)
	if err != nil {
		return 0, err
	}
	if !isActive {
		if _, err := generateActivationToken(tx, userID, activationTokenTTL); err != nil {
			return 0, err
		}
	}

	now := date.Now(tx)
	expiresAt := now.Add(time.Duration(confirmHours) * time.Hour)
	invID, err := db.SelectOne[int64](tx, `INSERT INTO invitations
		(event_id, application_id, user_id, category, decision_id, decision_outcome, status, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, 'selected', 'pending', ?, ?) RETURNING id`,
		eventID, target.ApplicationID, userID, target.Category, target.DecisionID, now, expiresAt)
	if err != nil {
		return 0, err
	}

	deliveryID, err := db.SelectOne[int64](tx, `INSERT INTO mail_deliveries
		(event_id, invitation_id, kind, recipient_user_id, status, attempts, created_at)
		VALUES (?, ?, ?, ?, ?, 0, ?) RETURNING id`,
		eventID, invID, models.MailKindInvitation, userID, models.MailStatusQueued, now)
	if err != nil {
		return 0, err
	}

	if err := auditScoped(tx, info, &actorID, &invID, &eventID, "davet_olusturuldu", "invitation",
		nil, &AuditState{
			Category:         target.Category,
			InvitationStatus: models.InvitationPending,
			MailDeliveryID:   &deliveryID,
		}); err != nil {
		return 0, err
	}
	return deliveryID, nil
}

func (Kabul) Overview(ctx context.Context, eventID int64) (AcceptanceOverview, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return AcceptanceOverview{}, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}
	hours, err := confirmHoursSetting(ctx, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}
	quotas, err := db.Select[EventQuota](ctx, `SELECT category, capacity, accepted_count
		FROM event_quotas WHERE event_id = ? ORDER BY category`, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}

	pendingRows, err := db.Select[struct {
		Category string
		Count    int32
	}](ctx, `SELECT category, COUNT(*)::int AS count FROM invitations
		WHERE event_id = ? AND status = 'pending' GROUP BY category`, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}
	pendingByCat := make(map[string]int32, len(pendingRows))
	for _, r := range pendingRows {
		pendingByCat[r.Category] = r.Count
	}

	waitlistRows, err := db.Select[struct {
		Category string
		Count    int32
	}](ctx, `SELECT a.category, COUNT(*)::int AS count
		FROM applications a
		JOIN LATERAL (
			SELECT sd.outcome FROM selection_decisions sd
			WHERE sd.application_id = a.id
			ORDER BY sd.decided_at DESC, sd.id DESC
			LIMIT 1
		) latest ON true
		WHERE a.event_id = ? AND a.status = 'submitted' AND latest.outcome = 'waitlisted'
		  AND NOT EXISTS (
			SELECT 1 FROM invitations i WHERE i.application_id = a.id AND i.status IN ('pending', 'confirmed')
		  )
		GROUP BY a.category`, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}
	waitlistByCat := make(map[string]int32, len(waitlistRows))
	for _, r := range waitlistRows {
		waitlistByCat[r.Category] = r.Count
	}

	categories := make([]CategoryAcceptanceSummary, 0, len(quotas))
	for _, q := range quotas {
		pending := pendingByCat[q.Category]
		empty := q.Capacity - q.AcceptedCount - pending
		if empty < 0 {
			empty = 0
		}
		categories = append(categories, CategoryAcceptanceSummary{
			Category:        q.Category,
			Capacity:        q.Capacity,
			AcceptedCount:   q.AcceptedCount,
			PendingCount:    pending,
			EmptyCount:      empty,
			WaitlistedCount: waitlistByCat[q.Category],
		})
	}

	uninvited, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int
		FROM applications a
		JOIN LATERAL (
			SELECT sd.id, sd.outcome FROM selection_decisions sd
			WHERE sd.application_id = a.id
			ORDER BY sd.decided_at DESC, sd.id DESC
			LIMIT 1
		) latest ON true
		WHERE a.event_id = ? AND a.status = 'submitted' AND latest.outcome = 'selected'
		  AND `+notYetInvitedSQL, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}

	overdue, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM invitations
		WHERE event_id = ? AND status = 'pending' AND expires_at <= ?`, eventID, date.Now(ctx))
	if err != nil {
		return AcceptanceOverview{}, err
	}

	invitations, err := db.Select[InvitationListItem](ctx, `SELECT
		i.id, i.application_id, coalesce(d.full_name, 'Silinmiş kayıt') AS full_name, i.category, i.status,
		i.created_at, i.expires_at, i.responded_at,
		m.id AS mail_delivery_id,
		coalesce(m.status, '') AS mail_status,
		coalesce(m.attempts, 0) AS mail_attempts,
		coalesce(m.last_error, '') AS mail_last_error,
		m.sent_at AS mail_sent_at,
		m.next_attempt_at AS mail_next_attempt_at
		FROM invitations i
		JOIN application_private_details d ON d.application_id = i.application_id
		LEFT JOIN mail_deliveries m ON m.invitation_id = i.id AND m.kind = 'invitation'
		WHERE i.event_id = ?
		ORDER BY i.id DESC`, eventID)
	if err != nil {
		return AcceptanceOverview{}, err
	}

	return AcceptanceOverview{
		Event:               event,
		ConfirmHours:        hours,
		UninvitedSelected:   uninvited,
		OverduePendingCount: overdue,
		Categories:          categories,
		Invitations:         invitations,
	}, nil
}

func (Kabul) SendInvitations(ctx context.Context, eventID int64, info IstekBilgisi) (int, error) {
	var deliveryIDs []int64
	err := runWithDeadlockRetry(ctx, func(tx context.Context) error {
		deliveryIDs = nil
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte davet gönderilemez.")
		}
		confirmHours, err := confirmHoursSetting(tx, eventID)
		if err != nil {
			return err
		}

		// Kilit sırası: etkinlik -> başvurular (id sırasıyla FOR UPDATE).
		appIDs, err := db.Select[int64](tx, `SELECT a.id FROM applications a
			WHERE a.event_id = ? AND a.status = 'submitted'
			ORDER BY a.id ASC FOR UPDATE`, eventID)
		if err != nil {
			return err
		}
		if len(appIDs) == 0 {
			return nil
		}

		targets, err := db.Select[inviteTarget](tx, `SELECT
			a.id AS application_id, a.student_id, a.category,
			latest.id AS decision_id,
			d.full_name, d.university_email
			FROM applications a
			JOIN application_private_details d ON d.application_id = a.id
			JOIN LATERAL (
				SELECT sd.id, sd.outcome
				FROM selection_decisions sd
				WHERE sd.application_id = a.id
				ORDER BY sd.decided_at DESC, sd.id DESC
				LIMIT 1
			) latest ON true
			WHERE a.event_id = ? AND a.status = 'submitted' AND latest.outcome = 'selected'
			  AND `+notYetInvitedSQL+`
			ORDER BY a.id ASC`, eventID)
		if err != nil {
			return err
		}

		for _, target := range targets {
			deliveryID, err := createInvitationForApplicationTx(tx, info, user.ID, eventID, confirmHours, target)
			if err != nil {
				return err
			}
			deliveryIDs = append(deliveryIDs, deliveryID)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return len(deliveryIDs), dispatchMailIDs(ctx, deliveryIDs, models.MailKindInvitation)
}

func (k Kabul) ProcessMailDelivery(ctx context.Context, deliveryID int64) error {
	var (
		recipientEmail string
		mailable       InvitationMail
		found          bool
		lease          time.Time
	)

	err := db.Transaction(ctx, func(tx context.Context) error {
		var err error
		lease, err = claimMailDelivery(tx, deliveryID, models.MailKindInvitation)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			ID              int64
			EventID         int64
			InvitationID    *int64
			Kind            string
			RecipientUserID int64
			Status          string
			Attempts        int
			Email           string
			IsActive        bool
			EventSlug       string
			EventName       string
			ExpiresAt       *time.Time
		}](tx, `SELECT m.id, m.event_id, m.invitation_id, m.kind, m.recipient_user_id, m.status, m.attempts,
			u.email, u.is_active, e.slug AS event_slug, e.name AS event_name, i.expires_at
			FROM mail_deliveries m
			JOIN users u ON u.id = m.recipient_user_id
			JOIN events e ON e.id = m.event_id
			LEFT JOIN invitations i ON i.id = m.invitation_id
			WHERE m.id = ? AND ((m.kind = 'invitation' AND i.status <> 'withdrawn') OR i.status = 'pending')`, deliveryID)
		if errors.Is(err, sql.ErrNoRows) {
			// Davet yanıtlandıysa, geri çekildiyse veya süresi dolduysa hatırlatma, geri çekildiyse davet de geçersizdir.
			return skipMailDelivery(tx, deliveryID, "Davet artık yanıt beklemiyor.")
		}
		if err != nil {
			return err
		}

		found = true
		recipientEmail = row.Email
		baseURL := strings.TrimRight(config.From(tx).App.URL, "/")
		var activationLink string
		needsActivation := !row.IsActive
		if needsActivation {
			// Ham token DB'de saklanmadığı için gönderim anında eski aktivasyon token'ları
			// iptal edilir ve yeni bir tek kullanımlık token üretilir (DB'ye yalnız özet yazılır).
			if err := revokeActivationTokens(tx, row.RecipientUserID); err != nil {
				return err
			}
			rawToken, err := generateActivationToken(tx, row.RecipientUserID, activationTokenTTL)
			if err != nil {
				return err
			}
			activationLink = baseURL + "/aktivasyon#" + rawToken
		}
		expiresAt := date.Now(tx).Add(defaultConfirmHours * time.Hour)
		if row.ExpiresAt != nil {
			expiresAt = *row.ExpiresAt
		}
		mailable = InvitationMail{
			EventName:       row.EventName,
			Reminder:        row.Kind == models.MailKindReminder,
			NeedsActivation: needsActivation,
			ActivationLink:  activationLink,
			InvitationLink:  baseURL + "/etkinlikler/" + row.EventSlug + "/davet",
			ExpiresAt:       expiresAt,
		}
		return nil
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

	return finishMailDelivery(ctx, deliveryID, lease, sendErr)
}

const queuedWorkRetryDelay = 10 * time.Minute

const dueMailDelivery = `((d.status = 'failed' AND d.attempts < ? AND d.next_attempt_at <= ?)
	OR (d.status = 'sending' AND d.lease_until <= ?)
	OR (d.status = 'queued' AND COALESCE(d.next_attempt_at, d.created_at) <= ?))
	AND (d.announcement_id IS NULL OR EXISTS (
		SELECT 1 FROM announcements a WHERE a.id = d.announcement_id AND a.event_id = d.event_id
			AND a.published_at IS NOT NULL AND a.publish_at <= ?))`

func (Kabul) RetryDueMailDeliveries(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	cutoff := now.Add(-queuedWorkRetryDelay)
	rows, err := db.Select[struct{ ID, EventID int64 }](ctx, `SELECT d.id, d.event_id FROM mail_deliveries d
		JOIN events e ON e.id = d.event_id AND e.status <> 'archived'
		WHERE `+dueMailDelivery+`
		ORDER BY COALESCE(d.next_attempt_at, d.lease_until, d.created_at), d.id LIMIT 100`,
		maxMailAttempts, now, now, cutoff, now)
	if err != nil {
		return 0, err
	}
	var due []queuedMail
	var retryErr error
	for _, row := range rows {
		mail, err := db.TransactionValue(ctx, func(tx context.Context) (queuedMail, error) {
			if _, err := db.SelectOne[int64](tx, `SELECT id FROM events
				WHERE id = ? AND status <> 'archived' FOR SHARE SKIP LOCKED`, row.EventID); err != nil {
				return queuedMail{}, err
			}
			return db.SelectOne[queuedMail](tx, `UPDATE mail_deliveries d
				SET status = 'queued', next_attempt_at = ?, lease_until = NULL
				WHERE d.id = (SELECT d.id FROM mail_deliveries d WHERE d.id = ? AND `+dueMailDelivery+`
					FOR UPDATE SKIP LOCKED) RETURNING d.id, d.kind`,
				now, row.ID, maxMailAttempts, now, now, cutoff, now)
		})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			retryErr = errors.Join(retryErr, fmt.Errorf("posta %d yeniden kuyruğa alınamadı: %w", row.ID, err))
			continue
		}
		due = append(due, mail)
	}
	return len(due), errors.Join(retryErr, dispatchQueuedMails(ctx, due))
}

func (Kabul) ResendMail(ctx context.Context, eventID, deliveryID int64, info IstekBilgisi) error {
	err := db.Transaction(ctx, func(tx context.Context) error {
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte e-posta yeniden gönderilemez.")
		}
		row, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM mail_deliveries WHERE id = ? AND event_id = ? AND kind IN ('invitation', 'reminder') FOR UPDATE`, deliveryID, eventID)
		if err != nil {
			return err
		}
		if row.Status != models.MailStatusFailed && row.Status != models.MailStatusSent {
			return eventInput("delivery", "Yalnızca başarısız veya gönderilmiş e-postalar yeniden gönderilebilir.")
		}
		if _, err := db.Exec(tx, `UPDATE mail_deliveries
			SET status = 'queued', sent_at = NULL, next_attempt_at = ?
			WHERE id = ?`, date.Now(tx), row.ID); err != nil {
			return err
		}
		return auditScoped(tx, info, &user.ID, &row.ID, &eventID, "davet_epostasi_yeniden_gonderildi", "mail_delivery",
			nil, &AuditState{MailDeliveryID: &row.ID})
	})
	if err != nil {
		return err
	}
	return dispatchQueuedMails(ctx, []queuedMail{{ID: deliveryID, Kind: models.MailKindInvitation}})
}

func (Kabul) ExpireOverdueInvitations(ctx context.Context, eventID int64, info IstekBilgisi) (int, error) {
	var expiredCount int
	err := db.Transaction(ctx, func(tx context.Context) error {
		var actorID *int64
		if eventID > 0 {
			event, user, err := lockEventForOrganizer(tx, eventID)
			if err != nil {
				return err
			}
			if event.Status == models.EventArchived {
				return eventInput("status", "Arşivlenmiş etkinlikte davet güncellenemez.")
			}
			actorID = &user.ID
		}
		now := date.Now(tx)
		var (
			res sql.Result
			err error
		)
		if eventID > 0 {
			res, err = db.Exec(tx, `UPDATE invitations SET status = 'expired', responded_at = ?
				WHERE event_id = ? AND status = 'pending' AND expires_at <= ?`, now, eventID, now)
		} else {
			res, err = db.Exec(tx, `UPDATE invitations SET status = 'expired', responded_at = ?
				WHERE status = 'pending' AND expires_at <= ?`, now, now)
		}
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		expiredCount = int(n)
		if eventID > 0 && expiredCount > 0 {
			cnt := expiredCount
			return auditScoped(tx, info, actorID, &eventID, &eventID, "suresi_dolan_davetler_islendi", "event",
				nil, &AuditState{InvitationCount: &cnt})
		}
		return nil
	})
	return expiredCount, err
}

func (Kabul) InviteWaitlisted(ctx context.Context, eventID int64, info IstekBilgisi) (int, error) {
	var deliveryIDs []int64
	err := runWithDeadlockRetry(ctx, func(tx context.Context) error {
		deliveryIDs = nil
		event, user, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte yedek davet gönderilemez.")
		}
		confirmHours, err := confirmHoursSetting(tx, eventID)
		if err != nil {
			return err
		}

		// Kilit sırası: etkinlik -> başvurular (id sırasıyla FOR UPDATE).
		if _, err := db.Select[int64](tx, `SELECT id FROM applications WHERE event_id = ? AND status = 'submitted' ORDER BY id ASC FOR UPDATE`, eventID); err != nil {
			return err
		}

		quotas, err := db.Select[EventQuota](tx, `SELECT category, capacity, accepted_count
			FROM event_quotas WHERE event_id = ? ORDER BY category ASC`, eventID)
		if err != nil {
			return err
		}

		now := date.Now(tx)
		for _, q := range quotas {
			pendingCount, err := db.SelectOne[int32](tx, `SELECT COUNT(*)::int FROM invitations
				WHERE event_id = ? AND category = ? AND status = 'pending'`, eventID, q.Category)
			if err != nil {
				return err
			}
			emptySlots := int(q.Capacity - q.AcceptedCount - pendingCount)
			if emptySlots <= 0 {
				continue
			}

			candidates, err := db.Select[struct {
				ApplicationID    int64
				StudentID        int64
				Category         string
				WaitlistPosition int
				FullName         string
				UniversityEmail  string
			}](tx, `SELECT a.id AS application_id, a.student_id, a.category,
				latest.waitlist_position, d.full_name, d.university_email
				FROM applications a
				JOIN application_private_details d ON d.application_id = a.id
				JOIN LATERAL (
					SELECT sd.outcome, sd.waitlist_position
					FROM selection_decisions sd
					WHERE sd.application_id = a.id
					ORDER BY sd.decided_at DESC, sd.id DESC
					LIMIT 1
				) latest ON true
				WHERE a.event_id = ? AND a.category = ? AND a.status = 'submitted'
				  AND latest.outcome = 'waitlisted'
				  AND NOT EXISTS (
					SELECT 1 FROM invitations i WHERE i.application_id = a.id AND i.status IN ('pending', 'confirmed')
				  )
				ORDER BY latest.waitlist_position ASC, a.id ASC
				LIMIT ?`, eventID, q.Category, emptySlots)
			if err != nil {
				return err
			}

			for _, cand := range candidates {
				reason := fmt.Sprintf("yedekten davet: sıra %d", cand.WaitlistPosition)
				decisionID, err := db.SelectOne[int64](tx, `INSERT INTO selection_decisions
					(event_id, application_id, organizer_user_id, outcome, reason, waitlist_position, decided_at)
					VALUES (?, ?, ?, 'selected', ?, NULL, ?) RETURNING id`,
					eventID, cand.ApplicationID, user.ID, reason, now)
				if err != nil {
					return err
				}
				deliveryID, err := createInvitationForApplicationTx(tx, info, user.ID, eventID, confirmHours, inviteTarget{
					ApplicationID:   cand.ApplicationID,
					StudentID:       cand.StudentID,
					Category:        cand.Category,
					DecisionID:      decisionID,
					FullName:        cand.FullName,
					UniversityEmail: cand.UniversityEmail,
				})
				if err != nil {
					return err
				}
				deliveryIDs = append(deliveryIDs, deliveryID)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return len(deliveryIDs), dispatchMailIDs(ctx, deliveryIDs, models.MailKindInvitation)
}

func (Kabul) ParticipantInvitation(ctx context.Context, slug string) (ParticipantInvitationView, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return ParticipantInvitationView{}, sql.ErrNoRows
	}
	row, err := db.SelectOne[ParticipantInvitationView](ctx, `SELECT
		e.slug AS event_slug, e.name AS event_name, e.event_year,
		i.id, i.category, i.status, i.created_at, i.expires_at, i.responded_at
		FROM invitations i
		JOIN events e ON e.id = i.event_id
		WHERE e.slug = ? AND i.user_id = ?
		ORDER BY i.created_at DESC, i.id DESC
		LIMIT 1`, slug, user.ID)
	if err != nil {
		return ParticipantInvitationView{}, err
	}
	now := date.Now(ctx)
	row.IsExpired = row.Status == models.InvitationExpired || (row.Status == models.InvitationPending && !now.Before(row.ExpiresAt))
	row.CanRespond = row.Status == models.InvitationPending && now.Before(row.ExpiresAt)
	return row, nil
}

func (Kabul) ConfirmInvitation(ctx context.Context, slug string, info IstekBilgisi) error {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return sql.ErrNoRows
	}
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM events WHERE slug = ? FOR SHARE`, slug)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("invitation", "Arşivlenmiş etkinlik için davete yanıt verilemez.")
		}

		// Kilit sırası: etkinlik -> başvuru -> davet -> kota (trigger).
		appID, err := db.SelectOne[int64](tx, `SELECT application_id FROM invitations
			WHERE event_id = ? AND user_id = ?
			ORDER BY created_at DESC, id DESC LIMIT 1`, event.ID, user.ID)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM applications WHERE id = ? FOR UPDATE`, appID); err != nil {
			return err
		}

		inv, err := db.SelectOne[struct {
			ID        int64
			Category  string
			Status    string
			ExpiresAt time.Time
		}](tx, `SELECT id, category, status, expires_at FROM invitations
			WHERE event_id = ? AND application_id = ? AND user_id = ?
			ORDER BY created_at DESC, id DESC LIMIT 1
			FOR UPDATE`, event.ID, appID, user.ID)
		if err != nil {
			return err
		}

		if inv.Status != models.InvitationPending {
			return eventInput("invitation", "Bu davete daha önce yanıt verilmiş veya davet geçersiz.")
		}
		now := date.Now(tx)
		if !now.Before(inv.ExpiresAt) {
			return eventInput("invitation", "Davetin onay süresi dolmuş.")
		}
		outcome, err := db.SelectOne[string](tx, `SELECT outcome FROM selection_decisions
			WHERE application_id = ? ORDER BY decided_at DESC, id DESC LIMIT 1`, appID)
		if err != nil {
			return err
		}
		if outcome != models.DecisionSelected {
			return eventInput("invitation", "Başvurunuzla ilgili karar değiştiği için bu davet artık geçerli değil.")
		}

		_, err = db.Exec(tx, `UPDATE invitations SET status = 'confirmed', responded_at = ?
			WHERE id = ? AND user_id = ? AND status = 'pending'`, now, inv.ID, user.ID)
		if err != nil {
			if isSQLState(err, "23514") {
				return ErrQuotaFull
			}
			return err
		}

		hasMembership, err := db.Table("event_memberships").
			Where("event_id", "=", event.ID).
			Where("user_id", "=", user.ID).
			Where("role", "=", models.EventParticipant).
			WhereNull("revoked_at").
			Exists(tx)
		if err != nil {
			return err
		}
		if !hasMembership {
			if _, err := db.Exec(tx, `INSERT INTO event_memberships (event_id, user_id, public_name, role, granted_at)
				VALUES (?, ?, ?, ?, ?)`, event.ID, user.ID, user.Name, models.EventParticipant, now); err != nil {
				return err
			}
		}

		return auditScoped(tx, info, &user.ID, &inv.ID, &event.ID, "davet_onaylandi", "invitation",
			&AuditState{InvitationStatus: models.InvitationPending},
			&AuditState{Category: inv.Category, InvitationStatus: models.InvitationConfirmed, Role: models.EventParticipant})
	})
}

func (Kabul) DeclineInvitation(ctx context.Context, slug string, info IstekBilgisi) error {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return sql.ErrNoRows
	}
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM events WHERE slug = ? FOR SHARE`, slug)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("invitation", "Arşivlenmiş etkinlik için davete yanıt verilemez.")
		}

		appID, err := db.SelectOne[int64](tx, `SELECT application_id FROM invitations
			WHERE event_id = ? AND user_id = ?
			ORDER BY created_at DESC, id DESC LIMIT 1`, event.ID, user.ID)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM applications WHERE id = ? FOR UPDATE`, appID); err != nil {
			return err
		}

		inv, err := db.SelectOne[struct {
			ID        int64
			Category  string
			Status    string
			ExpiresAt time.Time
		}](tx, `SELECT id, category, status, expires_at FROM invitations
			WHERE event_id = ? AND application_id = ? AND user_id = ?
			ORDER BY created_at DESC, id DESC LIMIT 1
			FOR UPDATE`, event.ID, appID, user.ID)
		if err != nil {
			return err
		}

		if inv.Status != models.InvitationPending {
			return eventInput("invitation", "Bu davete daha önce yanıt verilmiş veya davet geçersiz.")
		}
		now := date.Now(tx)
		if !now.Before(inv.ExpiresAt) {
			return eventInput("invitation", "Davetin onay süresi dolmuş.")
		}

		if _, err := db.Exec(tx, `UPDATE invitations SET status = 'declined', responded_at = ?
			WHERE id = ? AND user_id = ? AND status = 'pending'`, now, inv.ID, user.ID); err != nil {
			return err
		}

		return auditScoped(tx, info, &user.ID, &inv.ID, &event.ID, "davet_reddedildi", "invitation",
			&AuditState{InvitationStatus: models.InvitationPending},
			&AuditState{Category: inv.Category, InvitationStatus: models.InvitationDeclined})
	})
}
