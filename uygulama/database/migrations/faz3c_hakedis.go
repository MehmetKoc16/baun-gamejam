package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createHakedisTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE rate_cards (
		    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		    event_id bigint NOT NULL REFERENCES events(id),
		    training_id bigint,
		    user_id bigint NOT NULL,
		    role text NOT NULL CONSTRAINT rate_cards_role_check CHECK (role IN ('instructor', 'assistant_instructor')),
		    valid_from timestamptz NOT NULL,
		    valid_until timestamptz CONSTRAINT rate_cards_period_check CHECK (valid_until > valid_from),
		    hourly_amount numeric(12,2) NOT NULL CONSTRAINT rate_cards_hourly_amount_check CHECK (hourly_amount >= 0 AND hourly_amount <> 'NaN'::numeric),
		    currency text NOT NULL DEFAULT 'TRY' CONSTRAINT rate_cards_currency_check CHECK (currency ~ '^[A-Z]{3}$'),
		    UNIQUE NULLS NOT DISTINCT (event_id, user_id, role, training_id, valid_from),
		    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
		    FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE payouts (
		    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		    event_id bigint NOT NULL,
		    training_instructor_id bigint NOT NULL UNIQUE,
		    user_id bigint NOT NULL,
		    role text NOT NULL,
		    rate_card_id bigint REFERENCES rate_cards(id),
		    performed_at timestamptz NOT NULL,
		    actual_minutes integer NOT NULL CONSTRAINT payouts_actual_minutes_check CHECK (actual_minutes > 0),
		    approved_minutes integer,
		    hourly_amount numeric(12,2),
		    currency text CONSTRAINT payouts_currency_check CHECK (currency ~ '^[A-Z]{3}$'),
		    amount numeric(22,2) GENERATED ALWAYS AS (round(approved_minutes * hourly_amount / 60, 2)) STORED,
		    status text NOT NULL DEFAULT 'pending' CONSTRAINT payouts_status_check CHECK (status IN ('pending', 'approved')),
		    approved_by bigint REFERENCES users(id),
		    approved_at timestamptz,
		    UNIQUE (event_id, id),
		    UNIQUE (event_id, id, hourly_amount, currency),
		    FOREIGN KEY (event_id, training_instructor_id, user_id, role)
		        REFERENCES training_instructors(event_id, id, user_id, role),
		    CONSTRAINT payouts_snapshot_check CHECK ((status = 'pending' AND num_nonnulls(approved_minutes, hourly_amount, currency, approved_at, approved_by) = 0)
		        OR (status = 'approved' AND num_nonnulls(approved_minutes, hourly_amount, currency, approved_at, approved_by) = 5
		            AND rate_card_id IS NOT NULL AND approved_minutes > 0 AND hourly_amount >= 0))
		);

		CREATE FUNCTION guard_payout() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
		    rate_row rate_cards%ROWTYPE;
		    target_training_id bigint;
		BEGIN
		    IF TG_OP = 'INSERT' THEN
		        IF NEW.status = 'pending' THEN
		            RETURN NEW;
		        END IF;
		    ELSIF TG_OP = 'UPDATE' AND OLD.status = 'pending'
		          AND ROW(NEW.id, NEW.event_id, NEW.training_instructor_id, NEW.user_id, NEW.role)
		              IS NOT DISTINCT FROM
		              ROW(OLD.id, OLD.event_id, OLD.training_instructor_id, OLD.user_id, OLD.role) THEN
		        IF NEW.status = 'approved' THEN
		            SELECT training_id INTO target_training_id FROM training_instructors
		            WHERE id = NEW.training_instructor_id FOR SHARE;

		            SELECT * INTO rate_row FROM rate_cards WHERE id = NEW.rate_card_id FOR SHARE;
		            IF rate_row.id IS NULL OR rate_row.event_id <> NEW.event_id OR rate_row.user_id <> NEW.user_id
		               OR rate_row.role <> NEW.role
		               OR (rate_row.training_id IS NOT NULL AND rate_row.training_id <> target_training_id)
		               OR NEW.performed_at < rate_row.valid_from
		               OR (rate_row.valid_until IS NOT NULL AND NEW.performed_at >= rate_row.valid_until) THEN
		                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Gerçekleşen eğitim için geçerli tarife gerekiyor';
		            END IF;
		            NEW.approved_minutes := NEW.actual_minutes;
		            NEW.hourly_amount := rate_row.hourly_amount;
		            NEW.currency := rate_row.currency;
		            NEW.approved_at := COALESCE(NEW.approved_at, clock_timestamp());
		        END IF;
		        RETURN NEW;
		    END IF;
		    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Hakediş onaydan sonra değiştirilemez';
		END;
		$$;
		CREATE TRIGGER payouts_guard BEFORE INSERT OR UPDATE OR DELETE ON payouts
		FOR EACH ROW EXECUTE FUNCTION guard_payout();
		CREATE TRIGGER payouts_no_truncate BEFORE TRUNCATE ON payouts
		FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE payout_adjustments (
		    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		    event_id bigint NOT NULL,
		    payout_id bigint NOT NULL,
		    minutes_delta integer NOT NULL CONSTRAINT payout_adjustments_minutes_delta_check CHECK (minutes_delta <> 0),
		    hourly_amount numeric(12,2) NOT NULL,
		    currency text NOT NULL,
		    amount_delta numeric(22,2) GENERATED ALWAYS AS (round(minutes_delta * hourly_amount / 60, 2)) STORED,
		    reason text NOT NULL CONSTRAINT payout_adjustments_reason_check CHECK (btrim(reason) <> ''),
		    approved_by bigint NOT NULL REFERENCES users(id),
		    approved_at timestamptz NOT NULL,
		    FOREIGN KEY (event_id, payout_id, hourly_amount, currency)
		        REFERENCES payouts(event_id, id, hourly_amount, currency)
		);

		-- Ödeme ayrı bir olaydır. İlk ödeme ve her süre düzeltmesinin ödemesi ayrı izlenir.
		CREATE TABLE payout_payments (
		    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		    event_id bigint NOT NULL,
		    payout_id bigint NOT NULL,
		    adjustment_id bigint,
		    hourly_amount numeric(12,2) NOT NULL,
		    currency text NOT NULL,
		    recorded_by bigint NOT NULL REFERENCES users(id),
		    paid_at timestamptz NOT NULL,
		    description text NOT NULL,
		    UNIQUE NULLS NOT DISTINCT (payout_id, adjustment_id),
		    FOREIGN KEY (event_id, payout_id, hourly_amount, currency)
		        REFERENCES payouts(event_id, id, hourly_amount, currency)
		);

		ALTER TABLE payout_adjustments ADD UNIQUE (payout_id, id);
		ALTER TABLE payout_payments ADD FOREIGN KEY (payout_id, adjustment_id)
		REFERENCES payout_adjustments(payout_id, id);

		CREATE VIEW payout_statuses AS
		SELECT p.id AS payout_id, p.event_id,
		       CASE WHEN EXISTS (
		           SELECT 1 FROM payout_payments m WHERE m.payout_id = p.id AND m.adjustment_id IS NULL
		       ) THEN 'paid' ELSE p.status END AS status,
		       EXISTS (
		           SELECT 1 FROM payout_adjustments a
		           WHERE a.payout_id = p.id AND NOT EXISTS (
		               SELECT 1 FROM payout_payments m WHERE m.payout_id = p.id AND m.adjustment_id = a.id
		           )
		       ) AS has_unpaid_adjustments
		FROM payouts p;

		CREATE INDEX rate_cards_training_idx ON rate_cards (event_id, training_id);
		CREATE INDEX payouts_user_idx ON payouts (event_id, user_id, status);
		CREATE INDEX payouts_rate_idx ON payouts (rate_card_id);
		CREATE INDEX payouts_approver_idx ON payouts (approved_by);
		CREATE INDEX payout_adjustments_payout_idx ON payout_adjustments (event_id, payout_id, hourly_amount, currency, approved_at);
		CREATE INDEX payout_adjustments_approver_idx ON payout_adjustments (approved_by);
		CREATE INDEX payout_payments_recorder_idx ON payout_payments (recorded_by);
		CREATE INDEX payout_payments_payout_idx ON payout_payments (event_id, payout_id, hourly_amount, currency);

		CREATE FUNCTION set_payout_adjustment_approved_at() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
		    NEW.approved_at := COALESCE(NEW.approved_at, clock_timestamp());
		    RETURN NEW;
		END;
		$$;
		CREATE TRIGGER payout_adjustments_approval_time BEFORE INSERT ON payout_adjustments
		FOR EACH ROW EXECUTE FUNCTION set_payout_adjustment_approved_at();

		CREATE TRIGGER payout_adjustments_append_only BEFORE UPDATE OR DELETE ON payout_adjustments
		FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER payout_adjustments_no_truncate BEFORE TRUNCATE ON payout_adjustments
		FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER payout_payments_append_only BEFORE UPDATE OR DELETE ON payout_payments
		FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER payout_payments_no_truncate BEFORE TRUNCATE ON payout_payments
		FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

	`)
	return err
}
