BEGIN;

CREATE TABLE faculties (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE,
    is_active boolean NOT NULL DEFAULT true
);

CREATE TABLE departments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    faculty_id bigint NOT NULL REFERENCES faculties(id),
    name text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    UNIQUE (faculty_id, name),
    UNIQUE (faculty_id, id)
);

-- Kişiyi yıllar arasında belirleyen özel dizin.
CREATE TABLE students (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint UNIQUE REFERENCES users(id),
    student_number text NOT NULL UNIQUE CHECK (student_number = btrim(student_number) AND student_number <> ''),
    university_email text NOT NULL UNIQUE CHECK (university_email = lower(btrim(university_email)) AND university_email <> ''),
    email_verified_at timestamptz
);

CREATE TABLE application_form_versions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    version_no integer NOT NULL CHECK (version_no > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, version_no),
    UNIQUE (event_id, id)
);

CREATE TABLE application_form_fields (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    form_version_id bigint NOT NULL REFERENCES application_form_versions(id),
    field_key text NOT NULL,
    label text NOT NULL,
    field_type text NOT NULL CHECK (field_type IN ('text', 'number', 'boolean', 'choice', 'multi_choice', 'url')),
    is_required boolean NOT NULL DEFAULT false,
    sort_order integer NOT NULL CHECK (sort_order >= 0),
    options jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(options) = 'object'),
    UNIQUE (form_version_id, field_key),
    UNIQUE (form_version_id, id)
);

CREATE TABLE applications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    student_id bigint NOT NULL REFERENCES students(id),
    form_version_id bigint NOT NULL,
    category text NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'withdrawn')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    CONSTRAINT applications_event_student_key UNIQUE (event_id, student_id),
    UNIQUE (event_id, id),
    UNIQUE (id, form_version_id),
    UNIQUE (event_id, id, category),
    FOREIGN KEY (event_id, form_version_id) REFERENCES application_form_versions(event_id, id),
    FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
    CHECK (status <> 'submitted' OR submitted_at IS NOT NULL)
);

-- Bilgiler başvuruya aittir, profil değişikliği eski başvurunun verisini etkilemez.
CREATE TABLE application_private_details (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    application_id bigint NOT NULL UNIQUE,
    full_name text NOT NULL CHECK (btrim(full_name) <> ''),
    phone text NOT NULL CHECK (btrim(phone) <> ''),
    university_email text NOT NULL CHECK (university_email = lower(btrim(university_email)) AND university_email <> ''),
    student_number text NOT NULL CHECK (btrim(student_number) <> ''),
    faculty_id bigint NOT NULL REFERENCES faculties(id),
    department_id bigint NOT NULL,
    faculty_name text NOT NULL,
    department_name text NOT NULL,
    class_year smallint NOT NULL CHECK (class_year > 0),
    grade_average numeric(3,2) NOT NULL CHECK (grade_average BETWEEN 0 AND 4),
    transcript_file_id bigint NOT NULL,
    transcript_visibility text NOT NULL DEFAULT 'private' CHECK (transcript_visibility = 'private'),
    transcript_mime text NOT NULL DEFAULT 'application/pdf' CHECK (transcript_mime = 'application/pdf'),
    transcript_size_bytes bigint NOT NULL CHECK (transcript_size_bytes BETWEEN 1 AND 10000000),
    FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
    FOREIGN KEY (faculty_id, department_id) REFERENCES departments(faculty_id, id),
    FOREIGN KEY (event_id, transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes)
        REFERENCES files(event_id, id, visibility, mime_type, size_bytes)
);

CREATE TABLE application_answers (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    application_id bigint NOT NULL,
    form_version_id bigint NOT NULL,
    field_id bigint NOT NULL,
    value jsonb NOT NULL CHECK (jsonb_typeof(value) <> 'null'),
    UNIQUE (application_id, field_id),
    FOREIGN KEY (application_id, form_version_id) REFERENCES applications(id, form_version_id),
    FOREIGN KEY (form_version_id, field_id) REFERENCES application_form_fields(form_version_id, id)
);

CREATE TABLE evaluation_criteria (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    rubric_version integer NOT NULL CHECK (rubric_version > 0),
    criterion_key text NOT NULL,
    label text NOT NULL,
    max_score numeric(8,2) NOT NULL CHECK (max_score > 0 AND max_score <> 'NaN'::numeric),
    weight numeric(5,2) NOT NULL CHECK (weight > 0 AND weight <= 100),
    UNIQUE (event_id, rubric_version, criterion_key),
    UNIQUE (event_id, id, max_score)
);

CREATE TABLE application_scores (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    application_id bigint NOT NULL,
    organizer_user_id bigint NOT NULL,
    organizer_role text NOT NULL DEFAULT 'organizer' CHECK (organizer_role = 'organizer'),
    criterion_id bigint NOT NULL,
    max_score numeric(8,2) NOT NULL,
    score numeric(8,2) NOT NULL CHECK (score BETWEEN 0 AND max_score),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (application_id, organizer_user_id, criterion_id),
    FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
    FOREIGN KEY (event_id, organizer_user_id, organizer_role) REFERENCES event_memberships(event_id, user_id, role),
    FOREIGN KEY (event_id, criterion_id, max_score) REFERENCES evaluation_criteria(event_id, id, max_score)
);

CREATE TABLE application_notes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    application_id bigint NOT NULL,
    organizer_user_id bigint NOT NULL,
    organizer_role text NOT NULL DEFAULT 'organizer' CHECK (organizer_role = 'organizer'),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
    FOREIGN KEY (event_id, organizer_user_id, organizer_role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE selection_decisions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    application_id bigint NOT NULL,
    organizer_user_id bigint NOT NULL,
    organizer_role text NOT NULL DEFAULT 'organizer' CHECK (organizer_role = 'organizer'),
    outcome text NOT NULL CHECK (outcome IN ('selected', 'waitlisted', 'rejected')),
    reason text NOT NULL CHECK (btrim(reason) <> ''),
    waitlist_position integer CHECK (waitlist_position > 0),
    decided_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, application_id, id, outcome),
    FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
    FOREIGN KEY (event_id, organizer_user_id, organizer_role) REFERENCES event_memberships(event_id, user_id, role),
    CHECK ((outcome = 'waitlisted') = (waitlist_position IS NOT NULL))
);

CREATE TABLE invitations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    application_id bigint NOT NULL,
    category text NOT NULL,
    decision_id bigint NOT NULL,
    decision_outcome text NOT NULL DEFAULT 'selected' CHECK (decision_outcome = 'selected'),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'declined', 'expired', 'withdrawn')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    responded_at timestamptz,
    FOREIGN KEY (event_id, application_id, category) REFERENCES applications(event_id, id, category),
    FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
    FOREIGN KEY (event_id, application_id, decision_id, decision_outcome)
        REFERENCES selection_decisions(event_id, application_id, id, outcome),
    CHECK ((status = 'pending') = (responded_at IS NULL))
);

-- Sadece onaylanan katılım koltuk tüketir. Koşullu UPDATE kota satırında yarışı çözer.
CREATE FUNCTION apply_invitation_status() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.status = 'pending' THEN
            RETURN NEW;
        END IF;
    ELSIF TG_OP = 'UPDATE' THEN
        IF ROW(NEW.id, NEW.event_id, NEW.application_id, NEW.category, NEW.decision_id,
               NEW.decision_outcome, NEW.created_at, NEW.expires_at)
           IS DISTINCT FROM
           ROW(OLD.id, OLD.event_id, OLD.application_id, OLD.category, OLD.decision_id,
               OLD.decision_outcome, OLD.created_at, OLD.expires_at) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davet kimliği ve koşulları sabittir';
        END IF;

        NEW.responded_at := clock_timestamp();
        IF OLD.status = 'pending' AND NEW.status = 'confirmed' AND NEW.responded_at < OLD.expires_at THEN
            UPDATE event_quotas SET accepted_count = accepted_count + 1
            WHERE event_id = NEW.event_id AND category = NEW.category AND accepted_count < capacity;
            IF NOT FOUND THEN
                RAISE EXCEPTION USING ERRCODE = '23514',
                    CONSTRAINT = 'event_quotas_capacity_check', MESSAGE = 'Boş kontenjan yok';
            END IF;
            NEW.responded_at := clock_timestamp();
            IF NEW.responded_at >= OLD.expires_at THEN
                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Davetin süresi dolmuş';
            END IF;
            RETURN NEW;
        ELSIF OLD.status = 'pending' AND
            ((NEW.status = 'declined' AND NEW.responded_at < OLD.expires_at)
             OR (NEW.status = 'expired' AND NEW.responded_at >= OLD.expires_at)) THEN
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

CREATE TABLE email_messages (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    recipient_user_id bigint REFERENCES users(id),
    application_id bigint,
    template_key text NOT NULL,
    template_version_no integer NOT NULL CHECK (template_version_no > 0),
    idempotency_key text NOT NULL UNIQUE,
    render_data jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(render_data) = 'object'),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sending', 'sent', 'failed')),
    attempt_count integer NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    last_error text,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    lease_until timestamptz,
    sent_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
    CHECK (recipient_user_id IS NOT NULL OR application_id IS NOT NULL),
    CHECK ((status = 'sending') = (lease_until IS NOT NULL)),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL))
);

-- Bir öğrencinin önceki etkinliklerdeki başvurularını bulur.
CREATE INDEX applications_student_idx ON applications (student_id, event_id);

-- Etkinlikteki başvuruları durum ve kategori bazında süzer.
CREATE INDEX applications_event_status_idx ON applications (event_id, status, category);

-- Bir form sürümünü kullanan başvuruları bulur.
CREATE INDEX applications_form_version_idx ON applications (event_id, form_version_id);

-- Kategori kontenjanına bağlı başvuruları bulur.
CREATE INDEX applications_quota_idx ON applications (event_id, category);

-- Akademik birime göre yetkili raporları destekler.
CREATE INDEX application_private_details_department_idx ON application_private_details (faculty_id, department_id);

-- Dosyaya bağlı transkript kaydını bulur.
CREATE INDEX application_private_details_transcript_idx ON application_private_details (event_id, transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes);

-- Başvuru sürümüne bağlı yanıtları bulur.
CREATE INDEX application_answers_application_idx ON application_answers (application_id, form_version_id);

-- Alan tanımına bağlı yanıtları bulur.
CREATE INDEX application_answers_field_idx ON application_answers (form_version_id, field_id);

-- Organizatörün bağımsız puanlarını bulur.
CREATE INDEX application_scores_organizer_idx ON application_scores (event_id, organizer_user_id, organizer_role);

-- Kriter bazında puanları getirir.
CREATE INDEX application_scores_criterion_idx ON application_scores (event_id, criterion_id, max_score);

-- Bir başvurunun bağımsız organizatör puanlarını getirir.
CREATE INDEX application_scores_application_idx ON application_scores (event_id, application_id);

-- Başvurunun özel notlarını zaman sırasına koyar.
CREATE INDEX application_notes_application_idx ON application_notes (event_id, application_id, created_at);

-- Not sahibinin üyelik bağlantısını bulur.
CREATE INDEX application_notes_organizer_idx ON application_notes (event_id, organizer_user_id, organizer_role);

-- Başvurunun son kararını ve geçmişini getirir.
CREATE INDEX selection_decisions_latest_idx ON selection_decisions (application_id, decided_at DESC, id DESC);

-- Kararı veren organizatörün üyelik bağlantısını bulur.
CREATE INDEX selection_decisions_organizer_idx ON selection_decisions (event_id, organizer_user_id, organizer_role);

-- Başvuruya aynı anda tek bekleyen veya onaylı davet bırakır.
CREATE UNIQUE INDEX invitations_active_idx ON invitations (application_id) WHERE status IN ('pending', 'confirmed');

-- Başvuru ve kararın davet geçmişini bulur.
CREATE INDEX invitations_application_idx ON invitations (event_id, application_id, category, decision_id);

-- Bir seçim kararının davet bağlantılarını bulur.
CREATE INDEX invitations_decision_idx ON invitations (event_id, application_id, decision_id, decision_outcome);

-- Kontenjanın davetlerini bulur.
CREATE INDEX invitations_quota_idx ON invitations (event_id, category);

-- Davetleri duruma ve son tarihe göre sıralar.
CREATE INDEX invitations_status_idx ON invitations (event_id, status, expires_at);

-- Gönderilmeyi veya yeniden denenmeyi bekleyen işleri bulur.
CREATE INDEX email_messages_ready_idx ON email_messages (next_attempt_at, id) WHERE status IN ('pending', 'failed');

-- Süresi dolmuş gönderim sahipliklerini bulur.
CREATE INDEX email_messages_lease_idx ON email_messages (lease_until) WHERE status = 'sending';

-- Etkinlikteki e-posta gönderim durumlarını sayar.
CREATE INDEX email_messages_event_idx ON email_messages (event_id, status);

-- Başvuruya ait e-posta işlerini bulur.
CREATE INDEX email_messages_application_idx ON email_messages (event_id, application_id);

-- Hesaba ait e-posta işlerini bulur.
CREATE INDEX email_messages_recipient_idx ON email_messages (recipient_user_id);

CREATE TRIGGER application_form_versions_append_only BEFORE UPDATE OR DELETE ON application_form_versions
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER application_form_versions_no_truncate BEFORE TRUNCATE ON application_form_versions
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER application_form_fields_append_only BEFORE UPDATE OR DELETE ON application_form_fields
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER application_form_fields_no_truncate BEFORE TRUNCATE ON application_form_fields
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER evaluation_criteria_append_only BEFORE UPDATE OR DELETE ON evaluation_criteria
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER evaluation_criteria_no_truncate BEFORE TRUNCATE ON evaluation_criteria
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER selection_decisions_append_only BEFORE UPDATE OR DELETE ON selection_decisions
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER selection_decisions_no_truncate BEFORE TRUNCATE ON selection_decisions
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

COMMIT;
