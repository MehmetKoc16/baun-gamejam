package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createKabulTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE invitations (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			application_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			category text NOT NULL,
			decision_id bigint NOT NULL,
			decision_outcome text NOT NULL DEFAULT 'selected'
				CONSTRAINT invitations_decision_outcome_check CHECK (decision_outcome = 'selected'),
			status text NOT NULL DEFAULT 'pending'
				CONSTRAINT invitations_status_check CHECK (status IN ('pending', 'confirmed', 'declined', 'expired', 'withdrawn')),
			created_at timestamptz NOT NULL DEFAULT now(),
			expires_at timestamptz NOT NULL,
			responded_at timestamptz,
			FOREIGN KEY (event_id, application_id, category) REFERENCES applications(event_id, id, category),
			FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
			FOREIGN KEY (event_id, application_id, decision_id, decision_outcome)
				REFERENCES selection_decisions(event_id, application_id, id, outcome),
			CONSTRAINT invitations_expires_check CHECK (expires_at > created_at),
			CONSTRAINT invitations_responded_at_check CHECK ((status = 'pending') = (responded_at IS NULL))
		);

		-- Başvuru başına aynı anda tek etkin (pending veya confirmed) davet bırakır.
		CREATE UNIQUE INDEX invitations_active_idx ON invitations (application_id)
			WHERE status IN ('pending', 'confirmed');
		CREATE INDEX invitations_application_idx ON invitations (event_id, application_id, category, decision_id);
		CREATE INDEX invitations_decision_idx ON invitations (event_id, application_id, decision_id, decision_outcome);
		CREATE INDEX invitations_quota_idx ON invitations (event_id, category);
		CREATE INDEX invitations_status_idx ON invitations (event_id, status, expires_at);
		CREATE INDEX invitations_user_idx ON invitations (user_id, event_id);

		-- Sadece onaylanan katılım koltuk tüketir; koşullu UPDATE kota satırında yarışı çözer.
		CREATE FUNCTION apply_invitation_status() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'INSERT' THEN
				IF NEW.status = 'pending' AND NEW.responded_at IS NULL THEN
					RETURN NEW;
				END IF;
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Geçersiz davet başlangıç durumu';
			ELSIF TG_OP = 'UPDATE' THEN
				IF ROW(NEW.id, NEW.event_id, NEW.application_id, NEW.user_id, NEW.category,
					   NEW.decision_id, NEW.decision_outcome, NEW.created_at, NEW.expires_at)
				   IS DISTINCT FROM
				   ROW(OLD.id, OLD.event_id, OLD.application_id, OLD.user_id, OLD.category,
					   OLD.decision_id, OLD.decision_outcome, OLD.created_at, OLD.expires_at) THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davet kimliği ve koşulları sabittir';
				END IF;

				IF NEW.responded_at IS NULL THEN
					NEW.responded_at := clock_timestamp();
				END IF;

				IF OLD.status = 'pending' AND NEW.status = 'confirmed' THEN
					IF NEW.responded_at >= OLD.expires_at THEN
						RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davetin süresi dolmuş';
					END IF;
					UPDATE event_quotas SET accepted_count = accepted_count + 1
					WHERE event_id = NEW.event_id AND category = NEW.category AND accepted_count < capacity;
					IF NOT FOUND THEN
						RAISE EXCEPTION USING ERRCODE = '23514',
							CONSTRAINT = 'event_quotas_capacity_check', MESSAGE = 'Boş kontenjan yok';
					END IF;
					RETURN NEW;
				ELSIF OLD.status = 'pending' AND NEW.status = 'declined' THEN
					IF NEW.responded_at >= OLD.expires_at THEN
						RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davetin süresi dolmuş';
					END IF;
					RETURN NEW;
				ELSIF OLD.status = 'pending' AND NEW.status = 'expired' THEN
					IF NEW.responded_at < OLD.expires_at THEN
						RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davetin süresi henüz dolmadı';
					END IF;
					RETURN NEW;
				ELSIF OLD.status = 'pending' AND NEW.status = 'withdrawn' THEN
					RETURN NEW;
				ELSIF OLD.status = 'confirmed' AND NEW.status = 'withdrawn' THEN
					UPDATE event_quotas SET accepted_count = accepted_count - 1
					WHERE event_id = OLD.event_id AND category = OLD.category;
					RETURN NEW;
				END IF;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Geçersiz davet durum geçişi';
		END;
		$$;

		CREATE TRIGGER invitations_status_guard BEFORE INSERT OR UPDATE OR DELETE ON invitations
			FOR EACH ROW EXECUTE FUNCTION apply_invitation_status();
		CREATE TRIGGER invitations_no_truncate BEFORE TRUNCATE ON invitations
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE mail_deliveries (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			invitation_id bigint REFERENCES invitations(id),
			kind text NOT NULL
				CONSTRAINT mail_deliveries_kind_check CHECK (kind IN ('invitation', 'reminder')),
			recipient_user_id bigint NOT NULL REFERENCES users(id),
			status text NOT NULL DEFAULT 'queued'
				CONSTRAINT mail_deliveries_status_check CHECK (status IN ('queued', 'sent', 'failed')),
			attempts integer NOT NULL DEFAULT 0
				CONSTRAINT mail_deliveries_attempts_check CHECK (attempts >= 0),
			last_error text
				CONSTRAINT mail_deliveries_last_error_len CHECK (last_error IS NULL OR char_length(last_error) <= 200),
			next_attempt_at timestamptz,
			sent_at timestamptz,
			created_at timestamptz NOT NULL DEFAULT now(),
			CONSTRAINT mail_deliveries_invitation_kind_key UNIQUE (invitation_id, kind),
			CONSTRAINT mail_deliveries_sent_at_check CHECK ((status = 'sent') = (sent_at IS NOT NULL))
		);

		CREATE INDEX mail_deliveries_retry_idx ON mail_deliveries (next_attempt_at, id)
			WHERE status = 'failed' AND next_attempt_at IS NOT NULL;
		CREATE INDEX mail_deliveries_event_idx ON mail_deliveries (event_id, status, id);
		CREATE INDEX mail_deliveries_recipient_idx ON mail_deliveries (recipient_user_id);
	`)
	return err
}
