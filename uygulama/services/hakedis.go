package services

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Hakedis struct{}

type RateCardInput struct {
	UserID       int64
	TrainingID   int64
	Role         string
	HourlyAmount string
	Currency     string
	ValidFrom    time.Time
	ValidUntil   *time.Time
}

var (
	hourlyAmountPattern = regexp.MustCompile(`^[0-9]{1,10}(\.[0-9]{1,2})?$`)
	currencyPattern     = regexp.MustCompile(`^[A-Z]{3}$`)
)

func (Hakedis) CreateRate(ctx context.Context, eventID int64, in RateCardInput, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if in.Role != models.EventInstructor && in.Role != models.EventAssistantInstructor {
			return eventInput("role", "Geçerli bir eğitmen rolü seçin.")
		}
		in.HourlyAmount = strings.ReplaceAll(strings.TrimSpace(in.HourlyAmount), ",", ".")
		if !hourlyAmountPattern.MatchString(in.HourlyAmount) {
			return eventInput("hourly_amount", "Saatlik ücreti en fazla iki ondalık basamakla ve sıfır veya daha büyük girin.")
		}
		in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
		if in.Currency == "" {
			in.Currency = "TRY"
		}
		if !currencyPattern.MatchString(in.Currency) {
			return eventInput("currency", "Üç harfli para birimi kodu girin.")
		}
		if in.ValidFrom.IsZero() {
			return eventInput("valid_from", "Geçerlilik başlangıcını girin.")
		}
		if in.ValidUntil != nil && !in.ValidUntil.After(in.ValidFrom) {
			return eventInput("valid_until", "Bitiş başlangıçtan sonra olmalıdır.")
		}
		if in.TrainingID != 0 {
			if _, err := db.SelectOne[int64](tx, `SELECT id FROM trainings WHERE event_id = ? AND id = ? FOR SHARE`, eventID, in.TrainingID); err != nil {
				return err
			}
		}
		_, err = db.SelectOne[int64](tx, `SELECT m.id FROM event_memberships m JOIN users u ON u.id = m.user_id
			WHERE m.event_id = ? AND m.user_id = ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active
			FOR SHARE OF m, u`, eventID, in.UserID, in.Role)
		if db.IsNotFound(err) {
			return eventInput("user_id", "Kişinin bu etkinlikte seçilen eğitmen rolü aktif olmalıdır.")
		}
		if err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO rate_cards
			(event_id, training_id, user_id, role, valid_from, valid_until, hourly_amount, currency)
			VALUES (?, NULLIF(?::bigint, 0), ?, ?, ?, ?, CAST(? AS numeric), ?) RETURNING id`,
			eventID, in.TrainingID, in.UserID, in.Role, in.ValidFrom, in.ValidUntil, in.HourlyAmount, in.Currency)
		if db.IsUniqueViolation(err) {
			return eventInput("valid_from", "Bu kapsam ve başlangıç için bir tarife zaten var.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "tarife_olusturuldu", "rate_card", nil, nil)
	})
}

func (Hakedis) CreatePayouts(ctx context.Context, eventID, trainingID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		training, err := db.SelectOne[TrainingView](tx, `SELECT starts_at, ends_at, planned_minutes, status
			FROM trainings WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, trainingID)
		if err != nil {
			return err
		}
		now := date.Now(tx)
		if training.Status == models.TrainingCancelled || (training.Status != models.TrainingCompleted && training.EndsAt.After(now)) {
			return eventInput("training", "Hakediş için eğitimin tamamlanmış olması gerekir.")
		}
		// Çakışan yoklama aralıkları aynı dakikayı iki kez öneriye katmamalı.
		minutes, err := db.SelectOne[int](tx, `WITH session_windows AS (
				SELECT range_agg(tstzrange(opens_at, LEAST(closes_at, ?))) AS periods
				FROM attendance_sessions
				WHERE event_id = ? AND training_id = ? AND status <> 'cancelled'
				  AND opens_at < ? AND (closes_at <= ? OR status = 'closed')
			)
			SELECT COALESCE(NULLIF(floor(sum(extract(epoch FROM upper(period) - lower(period))) / 60), 0), ?)::integer
			FROM session_windows CROSS JOIN LATERAL unnest(periods) p(period)`,
			now, eventID, trainingID, now, now, training.PlannedMinutes)
		if err != nil {
			return err
		}
		ids, err := db.Select[int64](tx, `INSERT INTO payouts
			(event_id, training_instructor_id, user_id, role, performed_at, actual_minutes)
			SELECT event_id, id, user_id, role, ?, ? FROM training_instructors WHERE event_id = ? AND training_id = ?
			ON CONFLICT (training_instructor_id) DO NOTHING RETURNING id`, training.StartsAt, minutes, eventID, trainingID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := auditScoped(tx, info, &actor.ID, &id, &eventID, "hakedis_olusturuldu", "payout", nil, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

func lockPayout(ctx context.Context, eventID, payoutID int64) (string, error) {
	return db.SelectOne[string](ctx, `SELECT status FROM payouts WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, payoutID)
}

func (Hakedis) UpdateMinutes(ctx context.Context, eventID, payoutID int64, minutes int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		payout, err := lockPayout(tx, eventID, payoutID)
		if err != nil {
			return err
		}
		if payout != "pending" {
			return eventInput("actual_minutes", "Onaylı süre için düzeltme ekleyin.")
		}
		if minutes <= 0 || minutes > 2147483647 {
			return eventInput("actual_minutes", "Gerçekleşen süreyi pozitif tam dakika olarak girin.")
		}
		if _, err := db.Exec(tx, `UPDATE payouts SET actual_minutes = ? WHERE event_id = ? AND id = ?`, minutes, eventID, payoutID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &payoutID, &eventID, "hakedis_suresi_duzenlendi", "payout", nil, nil)
	})
}

func (Hakedis) Approve(ctx context.Context, eventID, payoutID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		payout, err := lockPayout(tx, eventID, payoutID)
		if err != nil {
			return err
		}
		if payout != "pending" {
			return eventInput("payout", "Hakediş zaten onaylandı.")
		}
		_, err = db.Exec(tx, `UPDATE payouts p SET status = 'approved', approved_by = ?, approved_at = ?,
			rate_card_id = (
				SELECT r.id FROM rate_cards r
				WHERE r.event_id = p.event_id AND r.user_id = p.user_id AND r.role = p.role
				  AND (r.training_id = ti.training_id OR r.training_id IS NULL)
				  AND r.valid_from <= p.performed_at AND (r.valid_until IS NULL OR p.performed_at < r.valid_until)
				ORDER BY (r.training_id IS NOT NULL) DESC, r.valid_from DESC LIMIT 1
			)
			FROM training_instructors ti WHERE ti.id = p.training_instructor_id AND p.event_id = ? AND p.id = ?`,
			actor.ID, date.Now(tx), eventID, payoutID)
		if isSQLState(err, "23514") {
			return eventInput("rate_card_id", "Gerçekleşen eğitim tarihinde kişi, rol ve eğitim için geçerli bir tarife bulunamadı.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &payoutID, &eventID, "hakedis_onaylandi", "payout", nil, nil)
	})
}

func (Hakedis) AddAdjustment(ctx context.Context, eventID, payoutID, delta int64, reason string, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		payout, err := lockPayout(tx, eventID, payoutID)
		if err != nil {
			return err
		}
		if payout != "approved" {
			return eventInput("payout", "Düzeltme için hakediş onaylanmış olmalıdır.")
		}
		if delta == 0 || delta < -2147483648 || delta > 2147483647 {
			return eventInput("minutes_delta", "Sıfırdan farklı bir tam dakika farkı girin.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" {
			return eventInput("reason", "Düzeltme gerekçesini girin.")
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO payout_adjustments
			(event_id, payout_id, minutes_delta, hourly_amount, currency, reason, approved_by, approved_at)
			SELECT event_id, id, ?, hourly_amount, currency, ?, ?, ? FROM payouts
			WHERE event_id = ? AND id = ? RETURNING id`, delta, reason, actor.ID, date.Now(tx), eventID, payoutID)
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "hakedis_duzeltildi", "payout_adjustment", nil, nil)
	})
}

func (Hakedis) RecordPayment(ctx context.Context, eventID, payoutID, adjustmentID int64, paidAt time.Time, description string, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		payout, err := lockPayout(tx, eventID, payoutID)
		if err != nil {
			return err
		}
		if payout != "approved" {
			return eventInput("payout", "Ödeme için hakediş onaylanmış olmalıdır.")
		}
		if adjustmentID != 0 {
			if _, err := db.SelectOne[int64](tx, `SELECT id FROM payout_adjustments WHERE event_id = ? AND payout_id = ? AND id = ?`,
				eventID, payoutID, adjustmentID); err != nil {
				return err
			}
		}
		if paidAt.IsZero() {
			return eventInput("paid_at", "Ödeme tarihini girin.")
		}
		description = strings.TrimSpace(description)
		if description == "" {
			return eventInput("description", "Ödeme açıklamasını girin.")
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO payout_payments
			(event_id, payout_id, adjustment_id, hourly_amount, currency, recorded_by, paid_at, description)
			SELECT event_id, id, NULLIF(?::bigint, 0), hourly_amount, currency, ?, ?, ? FROM payouts
			WHERE event_id = ? AND id = ? RETURNING id`, adjustmentID, actor.ID, paidAt, description, eventID, payoutID)
		if db.IsUniqueViolation(err) {
			return eventInput("paid_at", "Bu ödeme zaten kaydedildi.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "hakedis_odendi", "payout_payment", nil, nil)
	})
}

func (Hakedis) Mine(ctx context.Context, slug string) (PayoutReport, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return PayoutReport{}, err
	}
	if !access.IsInstructor && !access.IsOrganizer {
		return PayoutReport{}, sql.ErrNoRows
	}
	return loadPayoutReport(ctx, access.Event, &access.User.ID, nil)
}
