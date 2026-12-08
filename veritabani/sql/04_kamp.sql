BEGIN;

CREATE TABLE trainings (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    title text NOT NULL,
    description text,
    location text,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK (ends_at > starts_at),
    planned_minutes integer NOT NULL CHECK (planned_minutes > 0),
    status text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'completed', 'cancelled')),
    UNIQUE (event_id, id)
);

CREATE TABLE training_instructors (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_id bigint NOT NULL,
    user_id bigint NOT NULL,
    role text NOT NULL CHECK (role IN ('instructor', 'assistant_instructor')),
    UNIQUE (training_id, user_id, role),
    UNIQUE (event_id, id, user_id, role),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
    FOREIGN KEY (event_id, user_id, role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE training_materials (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_id bigint NOT NULL,
    file_id bigint,
    external_url text,
    title text NOT NULL,
    material_type text NOT NULL CHECK (material_type IN ('notes', 'slides', 'pdf', 'code', 'video', 'link')),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
    FOREIGN KEY (event_id, file_id) REFERENCES files(event_id, id),
    CHECK (num_nonnulls(file_id, external_url) = 1)
);

CREATE TABLE training_questions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_id bigint NOT NULL,
    author_user_id bigint NOT NULL REFERENCES users(id),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, id),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
);

CREATE TABLE training_answers (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    question_id bigint NOT NULL,
    author_user_id bigint NOT NULL REFERENCES users(id),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, question_id) REFERENCES training_questions(event_id, id)
);

CREATE TABLE training_feedback (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_id bigint NOT NULL,
    user_id bigint NOT NULL,
    participant_role text NOT NULL DEFAULT 'participant' CHECK (participant_role = 'participant'),
    rating smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment_body text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (training_id, user_id),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
    FOREIGN KEY (event_id, user_id, participant_role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE attendance_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_id bigint NOT NULL,
    opens_at timestamptz NOT NULL,
    closes_at timestamptz NOT NULL CHECK (closes_at > opens_at),
    late_after timestamptz CHECK (late_after >= opens_at AND late_after < closes_at),
    status text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'closed', 'cancelled')),
    UNIQUE (event_id, id),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
);

CREATE TABLE attendance_qr_tokens (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    attendance_session_id bigint NOT NULL,
    token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32),
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (expires_at > issued_at),
    revoked_at timestamptz CHECK (revoked_at >= issued_at),
    UNIQUE (event_id, attendance_session_id, id),
    FOREIGN KEY (event_id, attendance_session_id) REFERENCES attendance_sessions(event_id, id)
);

CREATE TABLE attendance_records (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    attendance_session_id bigint NOT NULL,
    participant_user_id bigint NOT NULL,
    participant_role text NOT NULL DEFAULT 'participant' CHECK (participant_role = 'participant'),
    qr_token_id bigint,
    source text NOT NULL CHECK (source IN ('manual', 'qr')),
    status text NOT NULL CHECK (status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
    changed_by bigint NOT NULL REFERENCES users(id),
    change_reason text,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT attendance_records_session_person_key UNIQUE (attendance_session_id, participant_user_id),
    FOREIGN KEY (event_id, attendance_session_id) REFERENCES attendance_sessions(event_id, id),
    FOREIGN KEY (event_id, participant_user_id, participant_role) REFERENCES event_memberships(event_id, user_id, role),
    FOREIGN KEY (event_id, attendance_session_id, qr_token_id)
        REFERENCES attendance_qr_tokens(event_id, attendance_session_id, id),
    CHECK ((source = 'qr') = (qr_token_id IS NOT NULL))
);

CREATE TABLE attendance_changes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    attendance_record_id bigint NOT NULL REFERENCES attendance_records(id),
    changed_by bigint NOT NULL REFERENCES users(id),
    old_status text NOT NULL CHECK (old_status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
    new_status text NOT NULL CHECK (new_status IN ('present', 'late', 'excused_absence', 'unexcused_absence')),
    reason text NOT NULL CHECK (btrim(reason) <> ''),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK (old_status <> new_status)
);

-- QR denetimi, iptal ve oturum durumu değişiklikleriyle satır kilitleriyle sıralanır.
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
            checked_at := clock_timestamp();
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
        VALUES (OLD.id, NEW.changed_by, OLD.status, NEW.status, NEW.change_reason);
        RETURN NEW;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yoklama düzeltmesi yeni durum ve gerekçe gerektirir';
END;
$$;
CREATE TRIGGER attendance_records_guard BEFORE INSERT OR UPDATE OR DELETE ON attendance_records
FOR EACH ROW EXECUTE FUNCTION guard_attendance_record();
CREATE TRIGGER attendance_records_no_truncate BEFORE TRUNCATE ON attendance_records
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TABLE rate_cards (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    training_id bigint,
    user_id bigint NOT NULL,
    role text NOT NULL CHECK (role IN ('instructor', 'assistant_instructor')),
    valid_from timestamptz NOT NULL,
    valid_until timestamptz CHECK (valid_until > valid_from),
    hourly_amount numeric(12,2) NOT NULL CHECK (hourly_amount >= 0 AND hourly_amount <> 'NaN'::numeric),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    UNIQUE NULLS NOT DISTINCT (event_id, user_id, role, training_id, valid_from),
    FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
    FOREIGN KEY (event_id, user_id, role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE payouts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    training_instructor_id bigint NOT NULL UNIQUE,
    user_id bigint NOT NULL,
    role text NOT NULL,
    rate_card_id bigint REFERENCES rate_cards(id),
    performed_at timestamptz NOT NULL,
    actual_minutes integer NOT NULL CHECK (actual_minutes > 0),
    approved_minutes integer,
    hourly_amount numeric(12,2),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    amount numeric(22,2) GENERATED ALWAYS AS (round(approved_minutes * hourly_amount / 60, 2)) STORED,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved')),
    approved_by bigint REFERENCES users(id),
    approved_at timestamptz,
    UNIQUE (event_id, id),
    UNIQUE (event_id, id, hourly_amount, currency),
    FOREIGN KEY (event_id, training_instructor_id, user_id, role)
        REFERENCES training_instructors(event_id, id, user_id, role),
    CHECK ((status = 'pending' AND num_nonnulls(approved_minutes, hourly_amount, currency, approved_at, approved_by) = 0)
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
            NEW.approved_at := clock_timestamp();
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
    minutes_delta integer NOT NULL CHECK (minutes_delta <> 0),
    hourly_amount numeric(12,2) NOT NULL,
    currency text NOT NULL,
    amount_delta numeric(22,2) GENERATED ALWAYS AS (round(minutes_delta * hourly_amount / 60, 2)) STORED,
    reason text NOT NULL CHECK (btrim(reason) <> ''),
    approved_by bigint NOT NULL REFERENCES users(id),
    approved_at timestamptz NOT NULL DEFAULT clock_timestamp(),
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
       ) THEN 'paid' ELSE p.status END AS status
FROM payouts p;

-- Etkinliğin kamp takvimini duruma göre getirir.
CREATE INDEX trainings_schedule_idx ON trainings (event_id, status, starts_at);

-- Eğitmenin etkinlikteki derslerini bulur.
CREATE INDEX training_instructors_member_idx ON training_instructors (event_id, user_id, role);

-- Eğitimle ilişkili eğitmen ve yardımcıları getirir.
CREATE INDEX training_instructors_training_idx ON training_instructors (event_id, training_id);

-- Ders materyallerini getirir.
CREATE INDEX training_materials_training_idx ON training_materials (event_id, training_id);

-- Materyale bağlı dosyayı bulur.
CREATE INDEX training_materials_file_idx ON training_materials (event_id, file_id);

-- Eğitimdeki soruları zamana göre getirir.
CREATE INDEX training_questions_training_idx ON training_questions (event_id, training_id, created_at);

-- Soru sahibinin yabancı anahtar kontrolünü destekler.
CREATE INDEX training_questions_author_idx ON training_questions (author_user_id);

-- Sorunun yanıtlarını getirir.
CREATE INDEX training_answers_question_idx ON training_answers (event_id, question_id, created_at);

-- Yanıt sahibinin yabancı anahtar kontrolünü destekler.
CREATE INDEX training_answers_author_idx ON training_answers (author_user_id);

-- Katılımcının geri bildirimlerini bulur.
CREATE INDEX training_feedback_member_idx ON training_feedback (event_id, user_id, participant_role);

-- Eğitim bazındaki katılımcı geri bildirimlerini getirir.
CREATE INDEX training_feedback_training_idx ON training_feedback (event_id, training_id);

-- Eğitimin yoklama oturumlarını sıralar.
CREATE INDEX attendance_sessions_training_idx ON attendance_sessions (event_id, training_id, opens_at);

-- Katılımcının devam geçmişini getirir.
CREATE INDEX attendance_records_member_idx ON attendance_records (event_id, participant_user_id, participant_role);

-- QR ile oluşan kayıtları bulur.
CREATE INDEX attendance_records_token_idx ON attendance_records (event_id, attendance_session_id, qr_token_id);

-- Yoklamayı giren hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX attendance_records_editor_idx ON attendance_records (changed_by);

-- Yoklama düzeltme geçmişini sıralar.
CREATE INDEX attendance_changes_record_idx ON attendance_changes (attendance_record_id, changed_at);

-- Düzeltmeyi yapan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX attendance_changes_actor_idx ON attendance_changes (changed_by);

-- Eğitime özel tarifeleri getirir.
CREATE INDEX rate_cards_training_idx ON rate_cards (event_id, training_id);

-- Kişinin ve etkinliğin hakedişlerini duruma göre süzer.
CREATE INDEX payouts_user_idx ON payouts (event_id, user_id, status);

-- Tarifeye başvuran hakedişleri bulur.
CREATE INDEX payouts_rate_idx ON payouts (rate_card_id);

-- Onaylayan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX payouts_approver_idx ON payouts (approved_by);

-- Hakediş düzeltme geçmişini getirir.
CREATE INDEX payout_adjustments_payout_idx ON payout_adjustments (event_id, payout_id, hourly_amount, currency, approved_at);

-- Düzeltmeyi onaylayan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX payout_adjustments_approver_idx ON payout_adjustments (approved_by);

-- Ödemeyi kaydeden hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX payout_payments_recorder_idx ON payout_payments (recorded_by);

-- Onaylı hakedişe bağlı ödeme hareketlerini bulur.
CREATE INDEX payout_payments_payout_idx ON payout_payments (event_id, payout_id, hourly_amount, currency);

CREATE TRIGGER attendance_changes_append_only BEFORE UPDATE OR DELETE ON attendance_changes
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER attendance_changes_no_truncate BEFORE TRUNCATE ON attendance_changes
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER payout_adjustments_append_only BEFORE UPDATE OR DELETE ON payout_adjustments
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER payout_adjustments_no_truncate BEFORE TRUNCATE ON payout_adjustments
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER payout_payments_append_only BEFORE UPDATE OR DELETE ON payout_payments
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER payout_payments_no_truncate BEFORE TRUNCATE ON payout_payments
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

COMMIT;
