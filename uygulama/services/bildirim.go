package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

type Bildirim struct {
	// MailSender testlerde e-posta gönderim hatasını taklit etmek için değiştirilebilir.
	MailSender func(ctx context.Context, to string, message laravelmail.Mailable) error
}

// NotificationMail duyuru ve hatırlatma e-postalarının şablondan doldurulmuş hâlidir.
type NotificationMail struct {
	Kind    string
	Content RenderedMail
}

func (m NotificationMail) Build() laravelmail.Message { return m.Content.message() }

type SendNotificationMail struct{ DeliveryID int64 }

func (SendNotificationMail) JobName() string { return "bildirim.eposta_gonder" }

func (SendNotificationMail) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 30 * time.Second}
}

func (j SendNotificationMail) Handle(ctx context.Context) error {
	return From(ctx).Bildirim.ProcessNotificationMail(ctx, j.DeliveryID)
}

func mailJobFor(kind string, id int64) any {
	switch kind {
	case models.MailKindScheduleChange:
		return SendScheduleChangeMail{DeliveryID: id}
	case models.MailKindAttendanceWarning:
		return SendAttendanceWarningMail{DeliveryID: id}
	case juryReminderKind:
		return SendJuryReminderMail{DeliveryID: id}
	case models.MailKindAnnouncement, models.MailKindTrainingReminder, models.MailKindSubmissionReminder, models.MailKindApplicationReminder:
		return SendNotificationMail{DeliveryID: id}
	}
	return SendInvitationMail{DeliveryID: id}
}

type queuedMail struct {
	ID   int64
	Kind string
}

func dispatchMailIDs(ctx context.Context, ids []int64, kind string) error {
	mails := make([]queuedMail, 0, len(ids))
	for _, id := range ids {
		mails = append(mails, queuedMail{ID: id, Kind: kind})
	}
	return dispatchQueuedMails(ctx, mails)
}

// dispatchQueuedMails outbox satırları kaydedildikten sonra işleri kuyruğa alır; kuyruğa
// alınamayan satır tekrar deneme zamanlayıcısının bulacağı biçimde başarısız işaretlenir.
func dispatchQueuedMails(ctx context.Context, mails []queuedMail) error {
	var dispatchErr error
	for _, m := range mails {
		if _, err := queue.Dispatch(ctx, mailJobFor(m.Kind, m.ID)); err != nil {
			if _, updateErr := db.Exec(ctx, `UPDATE mail_deliveries SET status = 'failed', last_error = ?, next_attempt_at = ?
				WHERE id = ? AND status = 'queued'`, sanitizeMailError(err), date.Now(ctx), m.ID); updateErr != nil {
				dispatchErr = errors.Join(dispatchErr, updateErr)
			}
		}
	}
	return dispatchErr
}

const mailDeliveryLease = 2 * time.Minute

func claimMailDelivery(tx context.Context, id int64, kind string) (time.Time, error) {
	now := date.Now(tx)
	return db.SelectOne[time.Time](tx, `UPDATE mail_deliveries SET status = 'sending', lease_until = ?, next_attempt_at = NULL
  WHERE id = ? AND (status = 'queued' OR (status = 'failed' AND attempts < ? AND next_attempt_at <= ?))
  AND (kind = ? OR (? = 'invitation' AND kind = 'reminder') OR
   (? = 'duyuru' AND kind IN ('hatirlatma_egitim', 'hatirlatma_teslim', 'hatirlatma_basvuru')))
  RETURNING lease_until`, now.Add(mailDeliveryLease), id, maxMailAttempts, now, kind, kind, kind)
}

func finishMailDelivery(ctx context.Context, deliveryID int64, lease time.Time, sendErr error) error {
	now := date.Now(ctx)
	return db.Transaction(ctx, func(tx context.Context) error {
		if sendErr == nil {
			_, err := db.Exec(tx, `UPDATE mail_deliveries
				SET status = 'sent', attempts = attempts + 1, sent_at = ?, last_error = NULL, next_attempt_at = NULL, lease_until = NULL
 WHERE id = ? AND status = 'sending' AND lease_until = ?`, now, deliveryID, lease)
			return err
		}
		attempts, err := db.SelectOne[int](tx, `SELECT attempts FROM mail_deliveries WHERE id = ? AND status = 'sending' AND lease_until = ? FOR UPDATE`, deliveryID, lease)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var nextAt any
		if attempts+1 < maxMailAttempts {
			nextAt = now.Add(mailRetryBackoff(attempts + 1))
		}
		_, err = db.Exec(tx, `UPDATE mail_deliveries
			SET status = 'failed', attempts = ?, sent_at = NULL, last_error = ?, next_attempt_at = ?, lease_until = NULL
 WHERE id = ? AND status = 'sending' AND lease_until = ?`, attempts+1, sanitizeMailError(sendErr), nextAt, deliveryID, lease)
		return err
	})
}

func eventLocation(ctx context.Context, eventID int64) *time.Location {
	loc, err := time.LoadLocation(eventTimeZone(ctx, eventID))
	if err != nil {
		return time.UTC
	}
	return loc
}

func formatEventTime(t time.Time, loc *time.Location) string {
	return t.In(loc).Format("02.01.2006 15:04")
}

// ProcessNotificationMail duyuru ve hatırlatma e-postasını gönderir. Hatırlatmanın
// konusu artık geçerli değilse ileti gönderilmez.
func (b Bildirim) ProcessNotificationMail(ctx context.Context, deliveryID int64) error {
	var (
		recipient string
		message   NotificationMail
		found     bool
		lease     time.Time
	)
	err := db.Transaction(ctx, func(tx context.Context) error {
		var err error
		_, err = db.SelectOne[int64](tx, `SELECT e.id FROM events e JOIN mail_deliveries d ON d.event_id = e.id
  WHERE d.id = ? FOR SHARE OF e`, deliveryID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		lease, err = claimMailDelivery(tx, deliveryID, models.MailKindAnnouncement)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			EventID             int64
			Kind                string
			RecipientUserID     int64
			RecipientStudentID  *int64
			AnnouncementID      *int64
			TrainingID          *int64
			ScheduleVersion     *int
			Email               string
			UserName            string
			EventName           string
			EventSlug           string
			IsActive            bool
			EventStatus         string
			IsPublic            bool
			ApplicationOpensAt  time.Time
			ApplicationClosesAt time.Time
		}](tx, `SELECT m.event_id, m.kind, coalesce(m.recipient_user_id, 0) AS recipient_user_id,
			m.recipient_student_id, m.announcement_id, m.training_id, m.schedule_version,
			coalesce(u.email, s.university_email) AS email, coalesce(u.name, '') AS user_name,
			e.name AS event_name, e.slug AS event_slug, coalesce(u.is_active, false) AS is_active,
			e.status AS event_status, e.visibility = 'public' AS is_public, e.application_opens_at, e.application_closes_at
			FROM mail_deliveries m JOIN events e ON e.id = m.event_id
			LEFT JOIN users u ON u.id = m.recipient_user_id
			LEFT JOIN students s ON s.id = m.recipient_student_id
			WHERE m.id = ?`, deliveryID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if row.EventStatus != models.EventPublished || (row.Kind != models.MailKindApplicationReminder && !row.IsActive) {
			return skipMailDelivery(tx, deliveryID, "Alıcı hesabı etkin değil veya etkinlik yayında değil.")
		}
		now := date.Now(tx)
		base := strings.TrimRight(config.From(tx).App.URL, "/")
		eventBase := base + "/etkinlikler/" + row.EventSlug
		vars := map[string]string{"etkinlik": row.EventName, "ad_soyad": row.UserName}
		switch row.Kind {
		case models.MailKindApplicationReminder:
			hours, err := loadReminderHours(tx, row.EventID)
			if err != nil {
				return err
			}
			if !row.IsPublic || !applicationReminderDue(now, row.ApplicationOpensAt, row.ApplicationClosesAt, hours.Application) {
				return skipMailDelivery(tx, deliveryID, "Başvuru hatırlatması artık geçerli değil.")
			}
			eligible, err := db.SelectOne[bool](tx, `SELECT EXISTS (
				SELECT 1 FROM students s WHERE s.id = ? AND `+applicationReminderCandidateSQL+`)`,
				row.RecipientStudentID, row.EventID, row.EventID)
			if err != nil {
				return err
			}
			if !eligible {
				return skipMailDelivery(tx, deliveryID, "Aday artık başvuru hatırlatmasına uygun değil.")
			}
			vars["son_tarih"] = formatEventTime(row.ApplicationClosesAt, eventLocation(tx, row.EventID))
			vars["baglanti"] = eventBase + "/basvuru"
		case models.MailKindAnnouncement:
			a, err := db.SelectOne[struct{ Title, Body string }](tx, `SELECT a.title, a.body FROM announcements a
    WHERE a.event_id = ? AND a.id = ? AND a.published_at IS NOT NULL
      AND EXISTS (SELECT 1 FROM event_memberships m WHERE m.event_id = a.event_id AND m.user_id = ?
       AND m.revoked_at IS NULL AND m.role = ANY(a.target_roles))`, row.EventID, row.AnnouncementID, row.RecipientUserID)
			if errors.Is(err, sql.ErrNoRows) {
				return skipMailDelivery(tx, deliveryID, "Alıcının duyuruya erişim yetkisi kalmadı.")
			}
			if err != nil {
				return err
			}
			vars["baslik"], vars["icerik"], vars["baglanti"] = a.Title, a.Body, base+"/bildirimler"
		case models.MailKindTrainingReminder:
			t, err := db.SelectOne[struct {
				Title    string
				Location string
				StartsAt time.Time
			}](tx, `SELECT title, coalesce(location, '') AS location, starts_at FROM trainings
				WHERE event_id = ? AND id = ? AND status = 'scheduled' AND schedule_version = ? AND starts_at > ?
 AND EXISTS (SELECT 1 FROM event_memberships m WHERE m.event_id = trainings.event_id AND m.user_id = ? AND m.revoked_at IS NULL
  AND (m.role = 'participant' OR EXISTS (SELECT 1 FROM training_instructors ti WHERE ti.event_id = m.event_id
    AND ti.training_id = trainings.id AND ti.user_id = m.user_id AND ti.role = m.role)))`,
				row.EventID, row.TrainingID, row.ScheduleVersion, now, row.RecipientUserID)
			if errors.Is(err, sql.ErrNoRows) {
				return skipMailDelivery(tx, deliveryID, "Eğitim programı değişti veya alıcının eğitim erişimi kalmadı.")
			}
			if err != nil {
				return err
			}
			vars["egitim"], vars["konum"], vars["baglanti"] = t.Title, t.Location, eventBase+"/kamp"
			vars["baslangic"] = formatEventTime(t.StartsAt, eventLocation(tx, row.EventID))
		case models.MailKindSubmissionReminder:
			deadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, row.EventID)
			if err != nil {
				return err
			}
			pending, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM team_members tm
				JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id AND t.archived_at IS NULL
 JOIN event_memberships m ON m.event_id = tm.event_id AND m.user_id = tm.user_id AND m.role = 'participant' AND m.revoked_at IS NULL
 WHERE tm.event_id = ? AND tm.user_id = ? AND tm.left_at IS NULL AND NOT `+teamSubmittedSQL+`)`,
				row.EventID, row.RecipientUserID)
			if err != nil {
				return err
			}
			if !pending {
				return skipMailDelivery(tx, deliveryID, "Takım oyununu teslim etti veya alıcı artık takımda değil.")
			}
			if !now.Before(deadline) {
				return skipMailDelivery(tx, deliveryID, "Teslim süresi doldu.")
			}
			vars["son_tarih"], vars["baglanti"] = formatEventTime(deadline, eventLocation(tx, row.EventID)), eventBase+"/takim"
		}
		message = NotificationMail{Kind: row.Kind}
		if message.Content, err = eventMail(tx, row.EventID, row.Kind, vars); err != nil {
			return err
		}
		recipient, found = row.Email, true
		return nil
	})
	if err != nil || !found {
		return err
	}
	var sendErr error
	if b.MailSender != nil {
		sendErr = b.MailSender(ctx, recipient, message)
	} else {
		sendErr = laravelmail.To(laravelmail.Addr(recipient)).Send(ctx, message)
	}
	return finishMailDelivery(ctx, deliveryID, lease, sendErr)
}

// skipMailDelivery konusu artık geçerli olmayan iletiyi gönderilmeden son duruma alır;
// aksi hâlde satır hiçbir işin almayacağı bir 'queued' kayıt olarak kalırdı. Gerekçe
// yönetim ekranındaki son not alanında görünür.
func skipMailDelivery(tx context.Context, deliveryID int64, reason string) error {
	_, err := db.Exec(tx, `UPDATE mail_deliveries SET status = 'skipped', last_error = ?, next_attempt_at = NULL, lease_until = NULL
 WHERE id = ? AND status IN ('queued', 'failed', 'sending')`, reason, deliveryID)
	return err
}

const teamSubmittedSQL = `EXISTS (SELECT 1 FROM games g JOIN game_versions gv ON gv.event_id = g.event_id AND gv.game_id = g.id
	WHERE g.event_id = tm.event_id AND g.team_id = tm.team_id AND gv.submitted_at IS NOT NULL)`

// --- Uygulama içi bildirimler ---

type NotificationView struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      *string    `json:"link"`
	EventName *string    `json:"event_name"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

type NotificationsView struct {
	Notifications []NotificationView `json:"notifications"`
	Unread        int                `json:"unread"`
}

func currentActiveUser(ctx context.Context) (*models.User, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return nil, sql.ErrNoRows
	}
	return user, nil
}

const visibleNotificationSQL = `(n.kind <> 'duyuru' OR EXISTS (
 SELECT 1 FROM announcements a JOIN event_memberships m ON m.event_id = a.event_id AND m.role = ANY(a.target_roles)
 WHERE a.id = n.announcement_id AND a.event_id = n.event_id AND a.published_at IS NOT NULL
 AND m.user_id = n.user_id AND m.revoked_at IS NULL))`

func UnreadNotificationCount(ctx context.Context, userID int64) (int, error) {
	return db.SelectOne[int](ctx, `SELECT count(*)::int FROM notifications n WHERE n.user_id = ? AND n.read_at IS NULL AND `+visibleNotificationSQL, userID)
}

func (Bildirim) Mine(ctx context.Context) (NotificationsView, error) {
	user, err := currentActiveUser(ctx)
	if err != nil {
		return NotificationsView{}, err
	}
	rows, err := db.Select[NotificationView](ctx, `SELECT n.id, n.kind, n.title, n.body, n.link, e.name AS event_name,
		n.created_at, n.read_at
		FROM notifications n LEFT JOIN events e ON e.id = n.event_id
		WHERE n.user_id = ? AND `+visibleNotificationSQL+` ORDER BY n.id DESC LIMIT ?`, user.ID, models.NotificationPageSize)
	if err != nil {
		return NotificationsView{}, err
	}
	unread, err := UnreadNotificationCount(ctx, user.ID)
	return NotificationsView{Notifications: append([]NotificationView{}, rows...), Unread: unread}, err
}

// MarkRead yalnız oturumdaki kullanıcının bildirimini işaretler; başkasının bildirimi
// kimliği tahmin edilse bile bulunamadı olarak döner.
func (Bildirim) MarkRead(ctx context.Context, notificationID int64) error {
	user, err := currentActiveUser(ctx)
	if err != nil {
		return err
	}
	_, err = db.SelectOne[int64](ctx, `WITH visible AS (
  SELECT n.id FROM notifications n WHERE n.id = ? AND n.user_id = ? AND `+visibleNotificationSQL+`
 ), marked AS (
  UPDATE notifications n SET read_at = ? FROM visible v WHERE n.id = v.id AND n.read_at IS NULL
 ) SELECT id FROM visible`, notificationID, user.ID, date.Now(ctx))
	return err
}

func (Bildirim) MarkAllRead(ctx context.Context) error {
	user, err := currentActiveUser(ctx)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `UPDATE notifications n SET read_at = ? WHERE n.user_id = ? AND n.read_at IS NULL AND `+visibleNotificationSQL, date.Now(ctx), user.ID)
	return err
}

// --- Duyurular ---

type AnnouncementInput struct {
	Title     string
	Body      string
	Roles     []string
	SendEmail bool
	PublishAt string
}

type AnnouncementView struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	TargetRoles    []string   `json:"target_roles"`
	SendEmail      bool       `json:"send_email"`
	PublishAt      time.Time  `json:"publish_at"`
	PublishedAt    *time.Time `json:"published_at"`
	RecipientCount *int       `json:"recipient_count"`
	ReadCount      int        `json:"read_count"`
	MailSent       int        `json:"mail_sent"`
	AuthorName     string     `json:"author_name"`
}

type AnnouncementsView struct {
	Event         EventSummary       `json:"event"`
	TimeZone      string             `json:"time_zone"`
	Roles         []string           `json:"roles"`
	Announcements []AnnouncementView `json:"announcements"`
}

func (Bildirim) Announcements(ctx context.Context, eventID int64) (AnnouncementsView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return AnnouncementsView{}, err
	}
	ev, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return AnnouncementsView{}, err
	}
	rows, err := db.Select[AnnouncementView](ctx, `SELECT a.id, a.title, a.body, a.target_roles, a.send_email, a.publish_at,
		a.published_at, a.recipient_count, u.name AS author_name,
		(SELECT count(*) FROM notifications n WHERE n.event_id = a.event_id AND n.announcement_id = a.id AND n.read_at IS NOT NULL)::int AS read_count,
		(SELECT count(*) FROM mail_deliveries d WHERE d.event_id = a.event_id AND d.announcement_id = a.id AND d.status = 'sent')::int AS mail_sent
		FROM announcements a JOIN users u ON u.id = a.author_user_id
		WHERE a.event_id = ? ORDER BY a.id DESC LIMIT 100`, eventID)
	return AnnouncementsView{Event: eventSummaryOf(ev), TimeZone: eventTimeZone(ctx, eventID), Roles: models.AnnouncementRoles,
		Announcements: append([]AnnouncementView{}, rows...)}, err
}

func (Bildirim) CreateAnnouncement(ctx context.Context, eventID int64, in AnnouncementInput, info IstekBilgisi) (int64, error) {
	title, err := cleanTemplateText("title", in.Title, 150, true, "Başlık")
	if err != nil {
		return 0, err
	}
	body, err := cleanTemplateText("body", in.Body, 5000, false, "Duyuru metni")
	if err != nil {
		return 0, err
	}
	var roles []string
	for _, role := range in.Roles {
		if !slices.Contains(models.AnnouncementRoles, role) {
			return 0, eventInput("roles", "Duyuru yalnız etkinlik rollerine gönderilebilir.")
		}
		if !slices.Contains(roles, role) {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		return 0, eventInput("roles", "En az bir hedef rol seçin.")
	}
	var id int64
	var mails []queuedMail
	err = writeEvent(ctx, eventID, func(tx context.Context, ev models.Event) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if ev.Status != models.EventPublished {
			return eventInput("status", "Duyuru yalnız yayındaki etkinlikte yapılabilir.")
		}
		now := date.Now(tx)
		publishAt := now
		if raw := strings.TrimSpace(in.PublishAt); raw != "" {
			parsed, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return eventInput("publish_at", "Yayın zamanını saat farkıyla girin. Örnek: 2027-03-08T09:00:00+03:00")
			}
			if parsed.After(now.Add(90 * 24 * time.Hour)) {
				return eventInput("publish_at", "Planlı duyuru en fazla 90 gün sonrasına kurulabilir.")
			}
			if parsed.After(now) {
				publishAt = parsed
			}
		}
		id, err = db.SelectOne[int64](tx, `INSERT INTO announcements
			(event_id, author_user_id, title, body, target_roles, send_email, publish_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`, eventID, user.ID, title, body, roles, in.SendEmail, publishAt, now)
		if err != nil {
			return err
		}
		sendEmail := in.SendEmail
		if err := auditScoped(tx, info, &user.ID, &id, &eventID, "duyuru_olusturuldu", "announcement", nil,
			&AuditState{TargetRoles: roles, SendEmail: &sendEmail}); err != nil {
			return err
		}
		if publishAt.After(now) {
			return nil
		}
		mails, err = deliverAnnouncementTx(tx, eventID, id)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, dispatchQueuedMails(ctx, mails)
}

// deliverAnnouncementTx duyuruyu yalnız hedef rollerde aktif üyeliği olan aktif
// kullanıcılara dağıtır; bildirim ve e-posta tekilliği DB kısıtlarıyla korunur.
func deliverAnnouncementTx(tx context.Context, eventID, announcementID int64) ([]queuedMail, error) {
	a, err := db.SelectOne[struct {
		SendEmail bool
	}](tx, `SELECT send_email FROM announcements WHERE event_id = ? AND id = ? AND published_at IS NULL FOR UPDATE`, eventID, announcementID)
	if err != nil {
		return nil, err
	}
	now := date.Now(tx)
	const recipients = `SELECT DISTINCT m.user_id FROM announcements a
		JOIN event_memberships m ON m.event_id = a.event_id AND m.revoked_at IS NULL AND m.role = ANY(a.target_roles)
		JOIN users u ON u.id = m.user_id AND u.is_active
		WHERE a.event_id = ? AND a.id = ?`
	res, err := db.Exec(tx, `INSERT INTO notifications (user_id, event_id, kind, title, body, dedupe_key, announcement_id, created_at)
		SELECT r.user_id, a.event_id, 'duyuru', a.title, a.body, 'duyuru:' || a.id, a.id, ?::timestamptz
		FROM (`+recipients+`) r CROSS JOIN announcements a WHERE a.event_id = ? AND a.id = ?
		ON CONFLICT (user_id, dedupe_key) DO NOTHING`, now, eventID, announcementID, eventID, announcementID)
	if err != nil {
		return nil, err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	var mails []queuedMail
	if a.SendEmail {
		ids, err := db.Select[int64](tx, `INSERT INTO mail_deliveries (event_id, kind, announcement_id, recipient_user_id, created_at)
			SELECT ?::bigint, 'duyuru', ?::bigint, r.user_id, ?::timestamptz FROM (`+recipients+`) r
			ON CONFLICT (announcement_id, recipient_user_id) WHERE kind = 'duyuru' DO NOTHING RETURNING id`, eventID, announcementID, now, eventID, announcementID)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			mails = append(mails, queuedMail{ID: id, Kind: models.MailKindAnnouncement})
		}
	}
	_, err = db.Exec(tx, `UPDATE announcements SET published_at = ?, recipient_count = ? WHERE event_id = ? AND id = ?`,
		now, count, eventID, announcementID)
	return mails, err
}

// PublishDueAnnouncements planlı yayın zamanı gelen duyuruları dağıtır.
func (Bildirim) PublishDueAnnouncements(ctx context.Context) (int, error) {
	var mails []queuedMail
	published := 0
	err := db.Transaction(ctx, func(tx context.Context) error {
		due, err := db.Select[struct{ ID, EventID int64 }](tx, `SELECT a.id, a.event_id FROM announcements a
			JOIN events e ON e.id = a.event_id AND e.status = 'published'
			WHERE a.published_at IS NULL AND a.publish_at <= ? ORDER BY a.publish_at, a.id LIMIT 50
			FOR UPDATE OF a SKIP LOCKED`, date.Now(tx))
		if err != nil {
			return err
		}
		for _, a := range due {
			batch, err := deliverAnnouncementTx(tx, a.EventID, a.ID)
			if err != nil {
				return err
			}
			mails = append(mails, batch...)
			published++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return published, dispatchQueuedMails(ctx, mails)
}

// --- Hatırlatmalar ---

type reminderHours struct {
	Training    int `json:"egitim"`
	Submission  int `json:"teslim"`
	Acceptance  int `json:"kabul"`
	Application int `json:"basvuru"`
}

func validateReminderHours(value string) error {
	var raw map[string]*int
	if json.Unmarshal([]byte(value), &raw) == nil && len(raw) > 0 {
		for key, hours := range raw {
			if !slices.Contains([]string{"egitim", "teslim", "kabul", "basvuru"}, key) || hours == nil || *hours < 0 || *hours > models.MaxReminderHours {
				return eventInput("value", "Hatırlatma saatleri \"egitim\", \"teslim\", \"kabul\" veya \"basvuru\" için 0 ile 168 arasında tam sayı olmalı (0 kapatır).")
			}
		}
		return nil
	}
	return eventInput("value", "Hatırlatma saatlerini JSON nesnesi olarak girin. Örnek: {\"egitim\":24,\"teslim\":12,\"kabul\":24,\"basvuru\":24}.")
}

func loadReminderHours(ctx context.Context, eventID int64) (reminderHours, error) {
	hours := reminderHours{
		Training: models.DefaultReminderHours, Submission: models.DefaultReminderHours,
		Acceptance: models.DefaultReminderHours, Application: models.DefaultReminderHours,
	}
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings WHERE event_id = ? AND setting_key = 'hatirlatma_saatleri'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return hours, nil
	}
	if err != nil {
		return hours, err
	}
	_ = json.Unmarshal([]byte(raw), &hours)
	return hours, nil
}

func applicationReminderDue(now, opens, closes time.Time, hours int) bool {
	return hours > 0 && !now.Before(opens) && now.Before(closes) && !closes.After(now.Add(time.Duration(hours)*time.Hour))
}

const applicationReminderCandidateSQL = `s.email_verified_at IS NOT NULL
	AND EXISTS (SELECT 1 FROM applicant_access_tokens v
		WHERE v.event_id = ? AND v.university_email = s.university_email AND v.used_at IS NOT NULL)
	AND NOT EXISTS (SELECT 1 FROM applications a
		WHERE a.event_id = ? AND a.student_id = s.id AND a.status <> 'draft')`

// insertReminderNotification uygulama içi hatırlatmayı (kullanıcı, anahtar) tekilliğiyle yazar.
func insertReminderNotification(tx context.Context, userID, eventID int64, title, body, link, key string) error {
	_, err := db.Exec(tx, `INSERT INTO notifications (user_id, event_id, kind, title, body, link, dedupe_key, created_at)
		VALUES (?, ?, 'hatirlatma', ?, ?, ?, ?, ?) ON CONFLICT (user_id, dedupe_key) DO NOTHING`,
		userID, eventID, title, body, link, key, date.Now(tx))
	return err
}

// QueueReminders eğitim, teslim, kabul ve başvuru için hatırlatmaları
// bir kez kuyruğa alır. Zamanlayıcı her çalıştığında aynı hedef için yeni satır oluşmaz:
// e-posta satırı kısmi UNIQUE indekslerle, bildirim (kullanıcı, anahtar) tekilliğiyle korunur.
func (Bildirim) QueueReminders(ctx context.Context) (int, error) {
	eventIDs, err := db.Select[int64](ctx, `SELECT id FROM events WHERE status = 'published' ORDER BY id`)
	if err != nil {
		return 0, err
	}
	var mails []queuedMail
	for _, eventID := range eventIDs {
		batch, err := db.TransactionValue(ctx, func(tx context.Context) ([]queuedMail, error) {
			return queueEventReminders(tx, eventID)
		})
		if err != nil {
			return len(mails), err
		}
		mails = append(mails, batch...)
	}
	return len(mails), dispatchQueuedMails(ctx, mails)
}

func queueEventReminders(tx context.Context, eventID int64) ([]queuedMail, error) {
	ev, err := db.SelectOne[struct {
		Slug                string
		IsPublic            bool
		ApplicationOpensAt  time.Time
		ApplicationClosesAt time.Time
	}](tx, `SELECT slug, visibility = 'public' AS is_public, application_opens_at, application_closes_at
		FROM events WHERE id = ? AND status = 'published' FOR SHARE`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	hours, err := loadReminderHours(tx, eventID)
	if err != nil {
		return nil, err
	}
	now := date.Now(tx)
	loc := eventLocation(tx, eventID)
	var mails []queuedMail
	if ev.IsPublic && applicationReminderDue(now, ev.ApplicationOpensAt, ev.ApplicationClosesAt, hours.Application) {
		ids, err := db.Select[int64](tx, `INSERT INTO mail_deliveries (event_id, kind, recipient_student_id, created_at)
			SELECT ?, 'hatirlatma_basvuru', s.id, ? FROM students s
			WHERE `+applicationReminderCandidateSQL+` ORDER BY s.id
			ON CONFLICT (event_id, recipient_student_id) WHERE kind = 'hatirlatma_basvuru' DO NOTHING RETURNING id`,
			eventID, now, eventID, eventID)
		if err != nil {
			return nil, err
		}
		if count := len(ids); count > 0 {
			if err := auditScoped(tx, IstekBilgisi{}, nil, &eventID, &eventID, "basvuru_hatirlatmasi_kuyruga_alindi", "event", nil,
				&AuditState{MailKind: models.MailKindApplicationReminder, RecipientCount: &count}); err != nil {
				return nil, err
			}
		}
		for _, id := range ids {
			mails = append(mails, queuedMail{ID: id, Kind: models.MailKindApplicationReminder})
		}
	}
	insert := func(kind, query string, args ...any) error {
		id, err := db.SelectOne[int64](tx, query, args...)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err == nil {
			mails = append(mails, queuedMail{ID: id, Kind: kind})
		}
		return err
	}

	if hours.Training > 0 {
		rows, err := db.Select[struct {
			TrainingID      int64
			Title           string
			StartsAt        time.Time
			ScheduleVersion int
			UserID          int64
		}](tx, `SELECT t.id AS training_id, t.title, t.starts_at, t.schedule_version, r.user_id
			FROM trainings t CROSS JOIN LATERAL (
				SELECT m.user_id FROM event_memberships m
				WHERE m.event_id = t.event_id AND m.role = 'participant' AND m.revoked_at IS NULL
				UNION
				SELECT ti.user_id FROM training_instructors ti
				JOIN event_memberships m ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role AND m.revoked_at IS NULL
				WHERE ti.event_id = t.event_id AND ti.training_id = t.id
			) r JOIN users u ON u.id = r.user_id AND u.is_active
			WHERE t.event_id = ? AND t.status = 'scheduled' AND t.starts_at > ? AND t.starts_at <= ?
			ORDER BY t.id, r.user_id`, eventID, now, now.Add(time.Duration(hours.Training)*time.Hour))
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if err := insert(models.MailKindTrainingReminder, `INSERT INTO mail_deliveries (event_id, kind, training_id, schedule_version, recipient_user_id, created_at)
				VALUES (?, 'hatirlatma_egitim', ?, ?, ?, ?)
				ON CONFLICT (training_id, schedule_version, recipient_user_id) WHERE kind = 'hatirlatma_egitim' DO NOTHING RETURNING id`,
				eventID, r.TrainingID, r.ScheduleVersion, r.UserID, now); err != nil {
				return nil, err
			}
			if err := insertReminderNotification(tx, r.UserID, eventID, "Yaklaşan eğitim: "+r.Title,
				"Başlangıç: "+formatEventTime(r.StartsAt, loc), "/etkinlikler/"+ev.Slug+"/kamp",
				fmt.Sprintf("hatirlatma_egitim:%d:%d", r.TrainingID, r.ScheduleVersion)); err != nil {
				return nil, err
			}
		}
	}

	if hours.Submission > 0 {
		deadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, eventID)
		if err != nil {
			return nil, err
		}
		if now.Before(deadline) && !deadline.After(now.Add(time.Duration(hours.Submission)*time.Hour)) {
			users, err := db.Select[int64](tx, `SELECT DISTINCT tm.user_id FROM team_members tm
				JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id AND t.archived_at IS NULL
				JOIN event_memberships m ON m.event_id = tm.event_id AND m.user_id = tm.user_id AND m.role = 'participant' AND m.revoked_at IS NULL
				JOIN users u ON u.id = tm.user_id AND u.is_active
				WHERE tm.event_id = ? AND tm.left_at IS NULL AND NOT `+teamSubmittedSQL+` ORDER BY tm.user_id`, eventID)
			if err != nil {
				return nil, err
			}
			for _, userID := range users {
				if err := insert(models.MailKindSubmissionReminder, `INSERT INTO mail_deliveries (event_id, kind, recipient_user_id, created_at)
					VALUES (?, 'hatirlatma_teslim', ?, ?)
					ON CONFLICT (event_id, recipient_user_id) WHERE kind = 'hatirlatma_teslim' DO NOTHING RETURNING id`,
					eventID, userID, now); err != nil {
					return nil, err
				}
				if err := insertReminderNotification(tx, userID, eventID, "Oyun teslim süresi yaklaşıyor",
					"Takımınız henüz sürüm teslim etmedi. Son tarih: "+formatEventTime(deadline, loc),
					"/etkinlikler/"+ev.Slug+"/takim", "hatirlatma_teslim:"+strconv.FormatInt(eventID, 10)); err != nil {
					return nil, err
				}
			}
		}
	}

	if hours.Acceptance > 0 {
		invitations, err := db.Select[struct {
			ID        int64
			UserID    int64
			IsActive  bool
			ExpiresAt time.Time
		}](tx, `SELECT i.id, i.user_id, u.is_active, i.expires_at FROM invitations i JOIN users u ON u.id = i.user_id
			WHERE i.event_id = ? AND i.status = 'pending' AND i.expires_at > ? AND i.expires_at <= ? ORDER BY i.id`,
			eventID, now, now.Add(time.Duration(hours.Acceptance)*time.Hour))
		if err != nil {
			return nil, err
		}
		for _, inv := range invitations {
			if err := insert(models.MailKindReminder, `INSERT INTO mail_deliveries (event_id, invitation_id, kind, recipient_user_id, created_at)
				VALUES (?, ?, 'reminder', ?, ?) ON CONFLICT (invitation_id, kind) DO NOTHING RETURNING id`,
				eventID, inv.ID, inv.UserID, now); err != nil {
				return nil, err
			}
			if inv.IsActive {
				if err := insertReminderNotification(tx, inv.UserID, eventID, "Katılım onayınızı bekliyoruz",
					"Davet son tarihi: "+formatEventTime(inv.ExpiresAt, loc), "/etkinlikler/"+ev.Slug+"/davet",
					"hatirlatma_kabul:"+strconv.FormatInt(inv.ID, 10)); err != nil {
					return nil, err
				}
			}
		}
	}
	return mails, nil
}
