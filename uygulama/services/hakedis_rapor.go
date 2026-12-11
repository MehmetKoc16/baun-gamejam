package services

import (
	"context"
	"database/sql"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type RateCardView struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	Email         string     `json:"email"`
	Role          string     `json:"role"`
	TrainingID    *int64     `json:"training_id"`
	TrainingTitle *string    `json:"training_title"`
	HourlyAmount  string     `json:"hourly_amount"`
	Currency      string     `json:"currency"`
	ValidFrom     time.Time  `json:"valid_from"`
	ValidUntil    *time.Time `json:"valid_until"`
}

type RatePersonOption struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Email      string `json:"email"`
	Role       string `json:"role"`
}

type PayoutTrainingOption struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type RateCardPage struct {
	Event     EventSummary           `json:"event"`
	Rates     []RateCardView         `json:"rates"`
	People    []RatePersonOption     `json:"people"`
	Trainings []PayoutTrainingOption `json:"trainings"`
}

func payoutEvent(ctx context.Context, eventID int64) (EventSummary, error) {
	return db.SelectOne[EventSummary](ctx, `SELECT id, slug, name, event_year, status FROM events WHERE id = ?`, eventID)
}

const rateCardColumns = `SELECT r.id, r.user_id, u.email, r.role, r.training_id, t.title AS training_title,
	r.hourly_amount::text, r.currency, r.valid_from, r.valid_until
	FROM rate_cards r JOIN users u ON u.id = r.user_id
	LEFT JOIN trainings t ON t.event_id = r.event_id AND t.id = r.training_id WHERE r.event_id = ?`

func (Hakedis) Rate(ctx context.Context, eventID, rateID int64) (RateCardView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return RateCardView{}, err
	}
	return db.SelectOne[RateCardView](ctx, rateCardColumns+` AND r.id = ?`, eventID, rateID)
}

func (Hakedis) Rates(ctx context.Context, eventID int64) (RateCardPage, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return RateCardPage{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return RateCardPage{}, err
	}
	rates, err := db.Select[RateCardView](ctx, rateCardColumns+`
		ORDER BY u.email, r.role, r.training_id NULLS FIRST, r.valid_from DESC`, eventID)
	if err != nil {
		return RateCardPage{}, err
	}
	people, err := db.Select[RatePersonOption](ctx, `SELECT m.user_id, m.public_name, u.email, m.role
		FROM event_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.event_id = ? AND m.revoked_at IS NULL AND u.is_active
		  AND m.role IN ('instructor', 'assistant_instructor') ORDER BY m.public_name, u.email, m.role`, eventID)
	if err != nil {
		return RateCardPage{}, err
	}
	trainings, err := db.Select[PayoutTrainingOption](ctx, `SELECT id, title FROM trainings WHERE event_id = ? ORDER BY starts_at, id`, eventID)
	return RateCardPage{Event: event, Rates: rates, People: people, Trainings: trainings}, err
}

type PayoutAdjustmentView struct {
	ID           int64      `json:"id"`
	MinutesDelta int64      `json:"minutes_delta"`
	AmountDelta  string     `json:"amount_delta"`
	Reason       string     `json:"reason"`
	ApprovedAt   time.Time  `json:"approved_at"`
	PaidAt       *time.Time `json:"paid_at"`
	Description  *string    `json:"description"`
}

type PayoutView struct {
	ID                   int64                  `json:"id"`
	UserID               int64                  `json:"user_id"`
	Email                string                 `json:"email"`
	Role                 string                 `json:"role"`
	TrainingID           int64                  `json:"training_id"`
	TrainingTitle        string                 `json:"training_title"`
	PerformedAt          time.Time              `json:"performed_at"`
	PlannedMinutes       int64                  `json:"planned_minutes"`
	ActualMinutes        int64                  `json:"actual_minutes"`
	ApprovedMinutes      *int64                 `json:"approved_minutes"`
	HourlyAmount         *string                `json:"hourly_amount"`
	Currency             *string                `json:"currency"`
	Amount               *string                `json:"amount"`
	Status               string                 `json:"status"`
	ApprovedAt           *time.Time             `json:"approved_at"`
	PaidAt               *time.Time             `json:"paid_at"`
	Description          *string                `json:"description"`
	HasUnpaidAdjustments bool                   `json:"has_unpaid_adjustments"`
	Adjustments          []PayoutAdjustmentView `json:"adjustments"`
}

type PayoutTotals struct {
	Currency string `json:"currency"`
	Minutes  int64  `json:"minutes"`
	Amount   string `json:"amount"`
	Paid     string `json:"paid"`
	Unpaid   string `json:"unpaid"`
}

type PayoutPersonTotals struct {
	UserID       int64  `json:"user_id"`
	PublicName   string `json:"public_name"`
	Email        string `json:"email"`
	TotalMinutes int64  `json:"total_minutes"`
	PayoutTotals
}

type PayoutReport struct {
	Event     EventSummary                  `json:"event"`
	Rows      db.JSON[[]PayoutView]         `json:"rows"`
	People    db.JSON[[]PayoutPersonTotals] `json:"people"`
	Totals    db.JSON[[]PayoutTotals]       `json:"totals"`
	Trainings []PayoutTrainingOption        `json:"trainings,omitempty"`
}

func loadPayoutReport(ctx context.Context, event EventSummary, userID, payoutID *int64) (PayoutReport, error) {
	// Tek sorgu, satır ve toplamların aynı ödeme anını göstermesini sağlar.
	report, err := db.SelectOne[PayoutReport](ctx, `WITH detail AS (
		SELECT p.id, p.user_id, u.email, u.name AS public_name, p.role, t.id AS training_id,
			t.title AS training_title, p.performed_at, t.planned_minutes, p.actual_minutes, p.approved_minutes,
			p.hourly_amount::text, p.currency, p.amount::text, s.status, p.approved_at,
			m.paid_at, m.description, s.has_unpaid_adjustments,
			COALESCE(a.history, '[]'::jsonb) AS adjustments,
			p.approved_minutes + COALESCE(a.minutes, 0) AS net_minutes,
			p.amount + COALESCE(a.amount, 0.00) AS net_amount,
			CASE WHEN m.id IS NOT NULL THEN p.amount ELSE 0.00 END + COALESCE(a.paid, 0.00) AS paid_amount
		FROM payouts p
		JOIN payout_statuses s ON s.payout_id = p.id
		JOIN training_instructors ti ON ti.id = p.training_instructor_id
		JOIN trainings t ON t.id = ti.training_id
		JOIN users u ON u.id = p.user_id
		LEFT JOIN payout_payments m ON m.payout_id = p.id AND m.adjustment_id IS NULL
		LEFT JOIN LATERAL (
			SELECT sum(a.minutes_delta) AS minutes, sum(a.amount_delta) AS amount,
				sum(a.amount_delta) FILTER (WHERE am.id IS NOT NULL) AS paid,
				jsonb_agg(jsonb_build_object(
					'id', a.id, 'minutes_delta', a.minutes_delta, 'amount_delta', a.amount_delta::text,
					'reason', a.reason, 'approved_at', a.approved_at,
					'paid_at', am.paid_at, 'description', am.description
				) ORDER BY a.id) AS history
			FROM payout_adjustments a
			LEFT JOIN payout_payments am ON am.payout_id = a.payout_id AND am.adjustment_id = a.id
			WHERE a.payout_id = p.id
		) a ON true
		WHERE p.event_id = ? AND (?::bigint IS NULL OR p.user_id = ?) AND (?::bigint IS NULL OR p.id = ?)
	), totals AS (
		SELECT user_id, email, public_name, currency,
			sum(net_minutes)::bigint AS minutes, sum(net_amount)::text AS amount,
			sum(paid_amount)::text AS paid, sum(net_amount - paid_amount)::text AS unpaid
		FROM detail WHERE currency IS NOT NULL
		GROUP BY GROUPING SETS ((user_id, email, public_name, currency), (currency))
	), people AS (
		SELECT *, sum(minutes) OVER (PARTITION BY user_id) AS total_minutes
		FROM totals WHERE user_id IS NOT NULL
	)
	SELECT COALESCE((SELECT jsonb_agg(to_jsonb(d) - ARRAY['public_name','net_minutes','net_amount','paid_amount']
		ORDER BY performed_at, id) FROM detail d), '[]') AS rows,
		COALESCE((SELECT jsonb_agg(to_jsonb(p) ORDER BY public_name, user_id, currency) FROM people p), '[]') AS people,
		COALESCE((SELECT jsonb_agg(to_jsonb(t) - ARRAY['user_id','email','public_name']
			ORDER BY currency) FROM totals t WHERE user_id IS NULL), '[]') AS totals`, event.ID, userID, userID, payoutID, payoutID)
	report.Event = event
	return report, err
}

func (Hakedis) Detail(ctx context.Context, eventID, payoutID int64) (PayoutView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return PayoutView{}, err
	}
	report, err := loadPayoutReport(ctx, EventSummary{ID: eventID}, nil, &payoutID)
	if err != nil {
		return PayoutView{}, err
	}
	if len(report.Rows.V) == 0 {
		return PayoutView{}, sql.ErrNoRows
	}
	return report.Rows.V[0], nil
}

func (Hakedis) Report(ctx context.Context, eventID int64) (PayoutReport, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return PayoutReport{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return PayoutReport{}, err
	}
	report, err := loadPayoutReport(ctx, event, nil, nil)
	if err != nil {
		return PayoutReport{}, err
	}
	report.Trainings, err = db.Select[PayoutTrainingOption](ctx, `SELECT t.id, t.title FROM trainings t
		WHERE t.event_id = ? AND t.status <> 'cancelled' AND (t.status = 'completed' OR t.ends_at <= ?)
		AND EXISTS (
			SELECT 1 FROM training_instructors ti LEFT JOIN payouts p ON p.training_instructor_id = ti.id
			WHERE ti.training_id = t.id AND p.id IS NULL
		) ORDER BY t.starts_at, t.id`, eventID, date.Now(ctx))
	return report, err
}

func (Hakedis) ExportCSV(ctx context.Context, eventID int64, info IstekBilgisi) (string, string, error) {
	actor, err := requireEventOrganizer(ctx, eventID)
	if err != nil {
		return "", "", err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return "", "", err
	}
	report, err := loadPayoutReport(ctx, event, nil, nil)
	if err != nil {
		return "", "", err
	}
	var buf strings.Builder
	buf.WriteString("\xEF\xBB\xBF")
	writer := csv.NewWriter(&buf)
	writer.Comma = ';'
	_ = writer.Write([]string{"Kapsam", "Ad soyad", "E-posta", "Para birimi", "Net onaylı dakika", "Toplam hakediş", "Ödenen", "Bekleyen"})
	for _, person := range report.People.V {
		_ = writer.Write([]string{"Kişi", sanitizeCSVCell(person.PublicName), sanitizeCSVCell(person.Email), person.Currency,
			strconv.FormatInt(person.Minutes, 10), person.Amount, person.Paid, person.Unpaid})
	}
	for _, total := range report.Totals.V {
		_ = writer.Write([]string{"Etkinlik", "", "", total.Currency, strconv.FormatInt(total.Minutes, 10),
			total.Amount, total.Paid, total.Unpaid})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", "", err
	}
	if err := auditScoped(ctx, info, &actor.ID, &eventID, &eventID, "hakedis_raporu_disa_aktarildi", "event", nil, nil); err != nil {
		return "", "", err
	}
	return "hakedisler-" + event.Slug + ".csv", buf.String(), nil
}
