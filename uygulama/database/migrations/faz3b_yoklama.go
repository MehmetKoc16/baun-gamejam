package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createYoklamaTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE attendance_sessions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			training_id bigint NOT NULL,
			opens_at timestamptz NOT NULL,
			closes_at timestamptz NOT NULL
				CONSTRAINT attendance_sessions_time_order_check CHECK (closes_at > opens_at),
			late_after timestamptz
				CONSTRAINT attendance_sessions_late_after_check CHECK (late_after IS NULL OR (late_after >= opens_at AND late_after < closes_at)),
			status text NOT NULL DEFAULT 'scheduled'
				CONSTRAINT attendance_sessions_status_check CHECK (status IN ('scheduled', 'closed', 'cancelled')),
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
		);
		CREATE INDEX attendance_sessions_training_idx ON attendance_sessions (event_id, training_id, opens_at);

		CREATE TABLE attendance_qr_tokens (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			attendance_session_id bigint NOT NULL,
			token_digest bytea NOT NULL UNIQUE
				CONSTRAINT attendance_qr_tokens_digest_len_check CHECK (octet_length(token_digest) = 32),
			issued_at timestamptz NOT NULL DEFAULT now(),
			expires_at timestamptz NOT NULL
				CONSTRAINT attendance_qr_tokens_expires_check CHECK (expires_at > issued_at),
			revoked_at timestamptz
				CONSTRAINT attendance_qr_tokens_revoked_check CHECK (revoked_at IS NULL OR revoked_at >= issued_at),
			UNIQUE (event_id, attendance_session_id, id),
			FOREIGN KEY (event_id, attendance_session_id) REFERENCES attendance_sessions(event_id, id)
		);
		CREATE INDEX attendance_qr_tokens_session_idx ON attendance_qr_tokens (event_id, attendance_session_id, expires_at DESC);

		-- event_memberships tablosunda aktif rol kısmi unique indeksle korunduğundan bileşik FK yerine users(id) FK kullanılır;
		-- aktif participant rolü aynı transaction içinde servis katmanında doğrulanır.
		CREATE TABLE attendance_records (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			attendance_session_id bigint NOT NULL,
			participant_user_id bigint NOT NULL REFERENCES users(id),
			participant_role text NOT NULL DEFAULT 'participant'
				CONSTRAINT attendance_records_role_check CHECK (participant_role = 'participant'),
			qr_token_id bigint,
			source text NOT NULL
				CONSTRAINT attendance_records_source_check CHECK (source IN ('manual', 'qr')),
			status text NOT NULL
				CONSTRAINT attendance_records_status_check CHECK (status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
			changed_by bigint NOT NULL REFERENCES users(id),
			change_reason text,
			recorded_at timestamptz NOT NULL DEFAULT now(),
			CONSTRAINT attendance_records_session_person_key UNIQUE (attendance_session_id, participant_user_id),
			FOREIGN KEY (event_id, attendance_session_id) REFERENCES attendance_sessions(event_id, id),
			FOREIGN KEY (event_id, attendance_session_id, qr_token_id)
				REFERENCES attendance_qr_tokens(event_id, attendance_session_id, id),
			CONSTRAINT attendance_records_qr_source_check CHECK ((source = 'qr') = (qr_token_id IS NOT NULL))
		);
		CREATE INDEX attendance_records_member_idx ON attendance_records (event_id, participant_user_id, participant_role);
		CREATE INDEX attendance_records_token_idx ON attendance_records (event_id, attendance_session_id, qr_token_id)
			WHERE qr_token_id IS NOT NULL;
		CREATE INDEX attendance_records_editor_idx ON attendance_records (changed_by);

		CREATE TABLE attendance_changes (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			attendance_record_id bigint NOT NULL REFERENCES attendance_records(id),
			changed_by bigint NOT NULL REFERENCES users(id),
			old_status text NOT NULL
				CONSTRAINT attendance_changes_old_status_check CHECK (old_status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
			new_status text NOT NULL
				CONSTRAINT attendance_changes_new_status_check CHECK (new_status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
			reason text NOT NULL
				CONSTRAINT attendance_changes_reason_nonempty CHECK (btrim(reason) <> ''),
			changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
			CONSTRAINT attendance_changes_status_diff_check CHECK (old_status <> new_status)
		);
		CREATE INDEX attendance_changes_record_idx ON attendance_changes (attendance_record_id, changed_at);
		CREATE INDEX attendance_changes_actor_idx ON attendance_changes (changed_by);

		-- QR denetimi, iptal ve oturum durumu değişiklikleriyle satır kilitleriyle sıralanır.
		-- Uygulama NEW.recorded_at alanını date.Now(ctx) ile verir; NULL gelirse clock_timestamp() kullanılır.
		CREATE FUNCTION guard_attendance_record() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			session_row attendance_sessions%ROWTYPE;
			token_row attendance_qr_tokens%ROWTYPE;
			checked_at timestamptz;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				IF NEW.source = 'qr' THEN
					SELECT * INTO session_row FROM attendance_sessions
					WHERE event_id = NEW.event_id AND id = NEW.attendance_session_id FOR SHARE;
					SELECT * INTO token_row FROM attendance_qr_tokens
					WHERE event_id = NEW.event_id AND attendance_session_id = NEW.attendance_session_id
					  AND id = NEW.qr_token_id FOR SHARE;
					checked_at := coalesce(NEW.recorded_at, clock_timestamp());
					IF token_row.id IS NULL OR session_row.id IS NULL OR token_row.revoked_at IS NOT NULL
					   OR session_row.status <> 'scheduled' OR checked_at < token_row.issued_at
					   OR checked_at >= token_row.expires_at OR checked_at < session_row.opens_at
					   OR checked_at >= session_row.closes_at THEN
						RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'QR yoklama penceresi kapalı';
					END IF;
					IF session_row.late_after IS NOT NULL AND checked_at >= session_row.late_after THEN
						NEW.status := 'late';
					ELSE
						NEW.status := 'present';
					END IF;
					NEW.recorded_at := checked_at;
				ELSIF NEW.recorded_at IS NULL THEN
					NEW.recorded_at := clock_timestamp();
				END IF;
				RETURN NEW;
			ELSIF TG_OP = 'UPDATE'
				  AND ROW(NEW.id, NEW.event_id, NEW.attendance_session_id, NEW.participant_user_id,
						  NEW.participant_role, NEW.qr_token_id, NEW.source, NEW.recorded_at)
					  IS NOT DISTINCT FROM
					  ROW(OLD.id, OLD.event_id, OLD.attendance_session_id, OLD.participant_user_id,
						  OLD.participant_role, OLD.qr_token_id, OLD.source, OLD.recorded_at)
				  AND NEW.status <> OLD.status AND nullif(btrim(NEW.change_reason), '') IS NOT NULL THEN
				INSERT INTO attendance_changes (attendance_record_id, changed_by, old_status, new_status, reason)
				VALUES (OLD.id, NEW.changed_by, OLD.status, NEW.status, btrim(NEW.change_reason));
				RETURN NEW;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yoklama düzeltmesi yeni durum ve gerekçe gerektirir';
		END;
		$$;

		CREATE TRIGGER attendance_records_guard BEFORE INSERT OR UPDATE OR DELETE ON attendance_records
			FOR EACH ROW EXECUTE FUNCTION guard_attendance_record();
		CREATE TRIGGER attendance_records_no_truncate BEFORE TRUNCATE ON attendance_records
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TRIGGER attendance_changes_append_only BEFORE UPDATE OR DELETE ON attendance_changes
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER attendance_changes_no_truncate BEFORE TRUNCATE ON attendance_changes
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_kind_check;
		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_target_check;
		ALTER TABLE mail_deliveries
			ADD CONSTRAINT mail_deliveries_kind_check
				CHECK (kind IN ('invitation', 'reminder', 'program_degisikligi', 'devamsizlik_uyarisi')),
			ADD CONSTRAINT mail_deliveries_target_check CHECK (
				(kind IN ('invitation', 'reminder') AND invitation_id IS NOT NULL AND training_id IS NULL)
				OR (kind = 'program_degisikligi' AND invitation_id IS NULL AND training_id IS NOT NULL AND schedule_version IS NOT NULL)
				OR (kind = 'devamsizlik_uyarisi' AND invitation_id IS NULL AND training_id IS NULL AND schedule_version IS NULL)
			);
		CREATE UNIQUE INDEX mail_deliveries_attendance_warning_unique
			ON mail_deliveries (event_id, recipient_user_id, kind)
			WHERE kind = 'devamsizlik_uyarisi';
	`)
	return err
}
