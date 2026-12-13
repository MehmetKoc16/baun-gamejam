package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/queue"

	"app/models"
)

const juryReminderKind = "juri_hatirlatma"

type JuryPerson struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type JuryAssignmentCell struct {
	ID          int64  `json:"id"`
	GameID      int64  `json:"game_id"`
	JudgeUserID int64  `json:"judge_user_id"`
	Status      string `json:"status"`
}

type JuryApprovedScore struct {
	GameID      int64  `json:"game_id"`
	JudgeUserID int64  `json:"judge_user_id"`
	Criterion   string `json:"criterion"`
	Score       string `json:"score"`
	Feedback    string `json:"feedback"`
}

type JuryAssignmentOverview struct {
	Event          EventSummary         `json:"event"`
	Judges         []JuryPerson         `json:"judges"`
	Games          []JuryGame           `json:"games"`
	Cells          []JuryAssignmentCell `json:"cells"`
	Missing        int                  `json:"missing"`
	ApprovedScores []JuryApprovedScore  `json:"approved_scores"`
	Locked         bool                 `json:"locked"`
}

const juryCellsSQL = `SELECT a.id, a.game_id, a.judge_user_id, CASE
	WHEN stats.approved = (SELECT count(*) FROM judging_criteria c
		WHERE c.event_id = a.event_id AND c.rubric_version = a.rubric_version) AND stats.approved > 0 THEN 'approved'
	WHEN stats.total > 0 THEN 'draft' ELSE 'assigned' END AS status
	FROM judge_assignments a JOIN games g ON g.event_id = a.event_id AND g.id = a.game_id
	CROSS JOIN LATERAL (
		SELECT count(*) AS total, count(*) FILTER (WHERE v.status = 'approved') AS approved
		FROM evaluations v WHERE v.event_id = a.event_id AND v.game_id = a.game_id
			AND v.judge_user_id = a.judge_user_id AND v.rubric_version = a.rubric_version
	) stats WHERE a.event_id = ? AND ` + eligibleJurySQL

func (Jam) JuryAssignmentOverview(ctx context.Context, eventID int64) (JuryAssignmentOverview, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return JuryAssignmentOverview{}, err
	}
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return JuryAssignmentOverview{}, err
	}
	judges, err := db.Select[JuryPerson](ctx, `SELECT m.user_id, m.public_name AS name, u.email
		FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.role = 'judge' AND m.revoked_at IS NULL AND u.is_active ORDER BY u.email`, eventID)
	if err != nil {
		return JuryAssignmentOverview{}, err
	}
	games, err := db.Select[JuryGame](ctx, `SELECT g.id, gv.title, g.status `+juryGamesSQL+` WHERE g.event_id = ? ORDER BY gv.title, g.id`, eventID)
	if err != nil {
		return JuryAssignmentOverview{}, err
	}
	cells, err := db.Select[JuryAssignmentCell](ctx, juryCellsSQL+` ORDER BY a.id`, eventID)
	if err != nil {
		return JuryAssignmentOverview{}, err
	}
	missing := 0
	for _, cell := range cells {
		if cell.Status != "approved" {
			missing++
		}
	}
	scores, err := db.Select[JuryApprovedScore](ctx, `SELECT v.game_id, v.judge_user_id, c.label AS criterion,
		v.score::text, coalesce(v.feedback, '') AS feedback
		FROM evaluations v JOIN judging_criteria c ON c.id = v.criterion_id
		JOIN (`+juryCellsSQL+`) cell ON cell.game_id = v.game_id AND cell.judge_user_id = v.judge_user_id
		JOIN judge_assignments a ON a.id = cell.id AND a.rubric_version = v.rubric_version
		WHERE v.event_id = ? AND v.status = 'approved' AND cell.status = 'approved'
		ORDER BY v.game_id, v.judge_user_id, c.id`, eventID, eventID)
	return JuryAssignmentOverview{
		Event:  EventSummary{ID: event.ID, Name: event.Name, Slug: event.Slug, EventYear: event.EventYear, Status: event.Status},
		Judges: append([]JuryPerson{}, judges...), Games: append([]JuryGame{}, games...),
		Cells: append([]JuryAssignmentCell{}, cells...), Missing: missing,
		ApprovedScores: append([]JuryApprovedScore{}, scores...), Locked: verifyJamJuryOpen(ctx, event) != nil,
	}, err
}

type JuryReminderMail struct {
	EventName string
	Link      string
	Ozel      *RenderedMail
}

func (m JuryReminderMail) Build() mail.Message {
	if m.Ozel != nil {
		return m.Ozel.message()
	}
	return mail.Message{Subject: m.EventName + " — Jüri değerlendirme hatırlatması",
		Text: m.EventName + " etkinliğinde onay bekleyen değerlendirmeleriniz var. Atandığınız oyunlara giriş yaptıktan sonra ulaşabilirsiniz.\n\n" + m.Link}
}

type SendJuryReminderMail struct{ DeliveryID int64 }

func (SendJuryReminderMail) JobName() string { return "jam.juri_hatirlatma_gonder" }

func (SendJuryReminderMail) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 30 * time.Second}
}

func (job SendJuryReminderMail) Handle(ctx context.Context) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.SelectOne[struct {
			EventID         int64
			RecipientUserID int64
			Email           string
			EventName       string
			EventSlug       string
			RecipientName   string
			Attempts        int
			Applies         bool
		}](tx, `SELECT m.event_id, m.recipient_user_id, u.email, e.name AS event_name, e.slug AS event_slug,
			u.name AS recipient_name, m.attempts,
			(e.results_publish_at > ? AND e.status <> 'archived' AND u.is_active) AS applies
			FROM mail_deliveries m JOIN events e ON e.id = m.event_id JOIN users u ON u.id = m.recipient_user_id
			WHERE m.id = ? AND m.kind = 'juri_hatirlatma' AND m.status IN ('queued','failed')
			FOR UPDATE OF m`, date.Now(tx), job.DeliveryID)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !row.Applies {
			return skipMailDelivery(tx, job.DeliveryID, "Sonuçlar açıklandı, etkinlik arşivlendi veya jüri hesabı etkin değil.")
		}
		missing, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM (`+juryCellsSQL+`) cell
			WHERE cell.judge_user_id = ? AND cell.status <> 'approved')`, row.EventID, row.RecipientUserID)
		if err != nil {
			return err
		}
		if !missing {
			return skipMailDelivery(tx, job.DeliveryID, "Jüri atandığı tüm değerlendirmeleri onayladı.")
		}
		link := strings.TrimRight(config.From(tx).App.URL, "/") + "/etkinlikler/" + row.EventSlug + "/juri/oyunlar"
		custom, err := customEventMail(tx, row.EventID, models.MailKindJuryReminder, map[string]string{
			"etkinlik": row.EventName, "ad_soyad": row.RecipientName, "baglanti": link})
		if err != nil {
			return err
		}
		sendErr := mail.To(mail.Addr(row.Email)).Send(tx, JuryReminderMail{EventName: row.EventName, Link: link, Ozel: custom})
		now := date.Now(tx)
		if sendErr == nil {
			_, err = db.Exec(tx, `UPDATE mail_deliveries SET status = 'sent', attempts = attempts + 1,
				sent_at = ?, last_error = NULL, next_attempt_at = NULL WHERE id = ?`, now, job.DeliveryID)
			return err
		}
		var nextAt any
		if row.Attempts+1 < maxMailAttempts {
			nextAt = now.Add(mailRetryBackoff(row.Attempts + 1))
		}
		_, err = db.Exec(tx, `UPDATE mail_deliveries SET status = 'failed', attempts = attempts + 1,
			last_error = ?, next_attempt_at = ? WHERE id = ?`, sanitizeMailError(sendErr), nextAt, job.DeliveryID)
		return err
	})
}

func (Jam) QueueJuryReminders(ctx context.Context, eventID int64) (int, error) {
	var deliveries []int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		event, _, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if err := verifyJamJuryOpen(tx, event); err != nil {
			return err
		}
		deliveries, err = db.Select[int64](tx, `INSERT INTO mail_deliveries (event_id, kind, recipient_user_id, created_at)
			SELECT DISTINCT ?::bigint, 'juri_hatirlatma', cell.judge_user_id, ?::timestamptz FROM (`+juryCellsSQL+`) cell
			WHERE cell.status <> 'approved' ON CONFLICT DO NOTHING RETURNING id`, eventID, date.Now(tx), eventID)
		if err != nil || len(deliveries) == 0 {
			return err
		}
		return eventAudit(tx, eventID, eventID, "juri_hatirlatmalari_kuyruga_alindi", "mail_delivery", nil, nil)
	})
	if err != nil {
		return 0, err
	}
	for _, id := range deliveries {
		if _, err := queue.Dispatch(ctx, SendJuryReminderMail{DeliveryID: id}); err != nil {
			_, updateErr := db.Exec(ctx, `UPDATE mail_deliveries SET status = 'failed', last_error = ?, next_attempt_at = ?
				WHERE id = ? AND status = 'queued'`, sanitizeMailError(err), date.Now(ctx), id)
			if updateErr != nil {
				return len(deliveries), updateErr
			}
		}
	}
	return len(deliveries), nil
}
