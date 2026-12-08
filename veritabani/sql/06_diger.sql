BEGIN;

CREATE TABLE announcements (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    author_user_id bigint NOT NULL REFERENCES users(id),
    audience_role text CHECK (audience_role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant', 'applicant', 'visitor')),
    title text NOT NULL,
    body text NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'published', 'archived')),
    publish_at timestamptz,
    CHECK (status NOT IN ('scheduled', 'published') OR publish_at IS NOT NULL)
);

CREATE TABLE notifications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    user_id bigint NOT NULL REFERENCES users(id),
    kind text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    idempotency_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz CHECK (read_at >= created_at),
    UNIQUE (user_id, idempotency_key)
);

CREATE TABLE email_templates (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    template_key text NOT NULL,
    version_no integer NOT NULL CHECK (version_no > 0),
    subject text NOT NULL,
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, template_key, version_no)
);
ALTER TABLE email_messages ADD FOREIGN KEY (event_id, template_key, template_version_no)
REFERENCES email_templates(event_id, template_key, version_no);

CREATE TABLE media_albums (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    title text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (event_id, id)
);

CREATE TABLE media_items (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    album_id bigint,
    file_id bigint NOT NULL,
    uploaded_by bigint NOT NULL REFERENCES users(id),
    media_type text NOT NULL CHECK (media_type IN ('photo', 'video')),
    caption text,
    visibility text NOT NULL DEFAULT 'event' CHECK (visibility IN ('public', 'event')),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'published', 'hidden')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, id),
    FOREIGN KEY (event_id, file_id) REFERENCES files(event_id, id),
    FOREIGN KEY (event_id, album_id) REFERENCES media_albums(event_id, id)
);

CREATE TABLE media_tags (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    media_item_id bigint NOT NULL,
    tagged_user_id bigint REFERENCES users(id),
    tagged_team_id bigint,
    CHECK (num_nonnulls(tagged_user_id, tagged_team_id) = 1),
    UNIQUE NULLS NOT DISTINCT (media_item_id, tagged_user_id, tagged_team_id),
    FOREIGN KEY (event_id, media_item_id) REFERENCES media_items(event_id, id),
    FOREIGN KEY (event_id, tagged_team_id) REFERENCES teams(event_id, id)
);

CREATE TABLE media_comments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    media_item_id bigint NOT NULL REFERENCES media_items(id),
    user_id bigint NOT NULL REFERENCES users(id),
    body text NOT NULL,
    status text NOT NULL DEFAULT 'visible' CHECK (status IN ('visible', 'hidden')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE media_likes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    media_item_id bigint NOT NULL REFERENCES media_items(id),
    user_id bigint NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (media_item_id, user_id)
);

CREATE TABLE media_reports (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    media_item_id bigint NOT NULL REFERENCES media_items(id),
    reporter_user_id bigint NOT NULL REFERENCES users(id),
    reason text NOT NULL CHECK (btrim(reason) <> ''),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dismissed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    reviewed_at timestamptz,
    reviewed_by bigint REFERENCES users(id),
    UNIQUE (media_item_id, reporter_user_id),
    CHECK ((status = 'open' AND num_nonnulls(reviewed_at, reviewed_by) = 0)
        OR (status <> 'open' AND num_nonnulls(reviewed_at, reviewed_by) = 2))
);

CREATE TABLE certificate_templates (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    certificate_type text NOT NULL CHECK (certificate_type IN ('participant', 'instructor', 'assistant_instructor', 'judge', 'award')),
    version_no integer NOT NULL CHECK (version_no > 0),
    layout jsonb NOT NULL CHECK (jsonb_typeof(layout) = 'object'),
    background_file_id bigint,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, certificate_type, version_no),
    UNIQUE (event_id, id, certificate_type),
    FOREIGN KEY (event_id, background_file_id) REFERENCES files(event_id, id)
);

CREATE TABLE certificates (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    recipient_user_id bigint NOT NULL REFERENCES users(id),
    template_id bigint NOT NULL,
    certificate_type text NOT NULL,
    serial_no uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    verification_code uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    recipient_name text NOT NULL CHECK (btrim(recipient_name) <> ''),
    event_name text NOT NULL CHECK (btrim(event_name) <> ''),
    title text NOT NULL,
    pdf_file_id bigint NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz CHECK (revoked_at >= issued_at),
    revoked_by bigint REFERENCES users(id),
    revocation_reason text,
    FOREIGN KEY (event_id, template_id, certificate_type) REFERENCES certificate_templates(event_id, id, certificate_type),
    FOREIGN KEY (event_id, pdf_file_id) REFERENCES files(event_id, id),
    CHECK ((revoked_at IS NULL AND num_nonnulls(revoked_by, revocation_reason) = 0)
        OR (revoked_at IS NOT NULL AND revoked_by IS NOT NULL AND nullif(btrim(revocation_reason), '') IS NOT NULL))
);

CREATE FUNCTION guard_certificate() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL
       AND (to_jsonb(NEW) - ARRAY['revoked_at', 'revoked_by', 'revocation_reason'])
           = (to_jsonb(OLD) - ARRAY['revoked_at', 'revoked_by', 'revocation_reason']) THEN
        NEW.revoked_at := clock_timestamp();
        RETURN NEW;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Düzenlenen belge yalnızca iptal edilebilir';
END;
$$;
CREATE TRIGGER certificates_guard BEFORE UPDATE OR DELETE ON certificates
FOR EACH ROW EXECUTE FUNCTION guard_certificate();
CREATE TRIGGER certificates_no_truncate BEFORE TRUNCATE ON certificates
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE VIEW valid_certificates AS
SELECT serial_no, verification_code, event_name, certificate_type, title, issued_at
FROM certificates WHERE revoked_at IS NULL;

CREATE TABLE budgets (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    planned_amount numeric(16,2) NOT NULL DEFAULT 0 CHECK (planned_amount >= 0),
    UNIQUE (event_id, currency),
    UNIQUE (event_id, id)
);

ALTER TABLE payout_payments ADD UNIQUE (event_id, id);
CREATE TABLE budget_entries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    budget_id bigint NOT NULL,
    payout_payment_id bigint UNIQUE,
    created_by bigint NOT NULL REFERENCES users(id),
    direction text NOT NULL CHECK (direction IN ('income', 'expense')),
    category text NOT NULL,
    amount numeric(22,2) NOT NULL CHECK (amount > 0 AND amount <> 'NaN'::numeric),
    description text NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, budget_id) REFERENCES budgets(event_id, id),
    FOREIGN KEY (event_id, payout_payment_id) REFERENCES payout_payments(event_id, id)
);

CREATE TABLE inventory_items (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    item_code text NOT NULL,
    name text NOT NULL,
    item_type text NOT NULL CHECK (item_type IN ('equipment', 'workspace')),
    total_quantity integer NOT NULL CHECK (total_quantity >= 0),
    is_active boolean NOT NULL DEFAULT true,
    UNIQUE (event_id, id),
    UNIQUE (event_id, item_code)
);

CREATE TABLE inventory_allocations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    item_id bigint NOT NULL,
    team_id bigint NOT NULL,
    quantity integer NOT NULL CHECK (quantity > 0),
    allocated_at timestamptz NOT NULL DEFAULT now(),
    returned_at timestamptz CHECK (returned_at >= allocated_at),
    FOREIGN KEY (event_id, item_id) REFERENCES inventory_items(event_id, id),
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
);

CREATE TABLE meal_plans (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    service_at timestamptz NOT NULL,
    meal_type text NOT NULL,
    headcount integer NOT NULL CHECK (headcount >= 0),
    description text,
    UNIQUE (event_id, service_at, meal_type)
);

CREATE TABLE organizer_tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    assignee_user_id bigint,
    organizer_role text NOT NULL DEFAULT 'organizer' CHECK (organizer_role = 'organizer'),
    title text NOT NULL,
    description text,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'done', 'cancelled')),
    due_at timestamptz,
    completed_at timestamptz,
    FOREIGN KEY (event_id, assignee_user_id, organizer_role) REFERENCES event_memberships(event_id, user_id, role),
    CHECK ((status = 'done') = (completed_at IS NOT NULL))
);

-- Genel arşivin kimlik alanları yalnızca etkinliğe ait kamusal adlardan gelir.
CREATE VIEW public_archived_events AS
SELECT id, slug, name, event_year, description, location, published_theme_version_id
FROM events WHERE status = 'archived' AND visibility = 'public';

CREATE VIEW public_archive_members AS
SELECT DISTINCT m.event_id, m.user_id, m.role, m.public_name
FROM event_memberships m JOIN public_archived_events e ON e.id = m.event_id
WHERE m.revoked_at IS NULL AND m.role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant');

CREATE VIEW public_archive_media AS
SELECT m.event_id, m.id, m.media_type, m.caption, m.album_id, m.created_at, f.storage_key
FROM media_items m
JOIN public_archived_events e ON e.id = m.event_id
JOIN files f ON f.event_id = m.event_id AND f.id = m.file_id
WHERE m.status = 'published' AND m.visibility = 'public' AND f.visibility = 'public' AND f.scan_status = 'clean';

CREATE VIEW public_archive_games AS
SELECT g.event_id, g.id, g.slug, g.team_id, v.id AS game_version_id, v.title, v.description,
       v.genre, v.engine, v.technologies, v.play_instructions, v.credits
FROM games g JOIN public_archived_events e ON e.id = g.event_id
JOIN game_versions v ON v.event_id = g.event_id AND v.game_id = g.id AND v.is_jury_submission
WHERE g.status = 'published' AND g.published_at <= statement_timestamp();

-- Etkinliğin planlı ve yayınlanmış duyurularını bulur.
CREATE INDEX announcements_event_idx ON announcements (event_id, status, publish_at);

-- Duyuru yazarının yabancı anahtar kontrolünü destekler.
CREATE INDEX announcements_author_idx ON announcements (author_user_id);

-- Kullanıcının etkinlik bildirimlerini ve okunma durumunu getirir.
CREATE INDEX notifications_inbox_idx ON notifications (user_id, event_id, read_at, created_at DESC);

-- Etkinliğe bağlı bildirimleri bulur.
CREATE INDEX notifications_event_idx ON notifications (event_id);

-- E-posta işlerini kullanılan şablon sürümüyle bulur.
CREATE INDEX email_messages_template_idx ON email_messages (event_id, template_key, template_version_no);

-- Yetkili medya duvarını zamana göre sıralar.
CREATE INDEX media_items_feed_idx ON media_items (event_id, status, visibility, created_at DESC);

-- Albümdeki medya kayıtlarını getirir.
CREATE INDEX media_items_album_idx ON media_items (event_id, album_id);

-- Medyanın dosya bağlantısını bulur.
CREATE INDEX media_items_file_idx ON media_items (event_id, file_id);

-- Yükleyen hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX media_items_uploader_idx ON media_items (uploaded_by);

-- Bir takıma ait medya etiketlerini bulur.
CREATE INDEX media_tags_team_idx ON media_tags (event_id, tagged_team_id);

-- Kişiye ait medya etiketlerini bulur.
CREATE INDEX media_tags_user_idx ON media_tags (tagged_user_id);

-- Medya kaydına ait kişi ve takım etiketlerini bulur.
CREATE INDEX media_tags_item_idx ON media_tags (event_id, media_item_id);

-- Medya yorumlarını moderasyon durumuyla getirir.
CREATE INDEX media_comments_item_idx ON media_comments (media_item_id, status, created_at);

-- Yorum yapan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX media_comments_user_idx ON media_comments (user_id);

-- Bir hesabın beğenilerini bulur.
CREATE INDEX media_likes_user_idx ON media_likes (user_id);

-- Moderasyon kuyruğunu zaman sırasına koyar.
CREATE INDEX media_reports_status_idx ON media_reports (status, created_at);

-- Bildirimi yapan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX media_reports_reporter_idx ON media_reports (reporter_user_id);

-- İnceleyen hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX media_reports_reviewer_idx ON media_reports (reviewed_by);

-- Sertifika şablonuna bağlı dosyayı bulur.
CREATE INDEX certificate_templates_background_idx ON certificate_templates (event_id, background_file_id);

-- Aynı başlık ve tür için kişi başına tek geçerli belge bırakır.
CREATE UNIQUE INDEX certificates_active_kind_idx ON certificates (event_id, recipient_user_id, certificate_type, title) WHERE revoked_at IS NULL;

-- Kişinin geçmiş belgelerini getirir.
CREATE INDEX certificates_recipient_idx ON certificates (recipient_user_id, event_id);

-- Şablon sürümünü kullanan belgeleri bulur.
CREATE INDEX certificates_template_idx ON certificates (event_id, template_id, certificate_type);

-- Düzenlenen belgeye bağlı PDF dosyasını bulur.
CREATE INDEX certificates_file_idx ON certificates (event_id, pdf_file_id);

-- İptal eden hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX certificates_revoker_idx ON certificates (revoked_by);

-- Bütçenin gelir ve gider satırlarını getirir.
CREATE INDEX budget_entries_budget_idx ON budget_entries (event_id, budget_id, recorded_at);

-- Bütçe kaydını oluşturan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX budget_entries_actor_idx ON budget_entries (created_by);

-- Envanter için açık ve geçmiş tahsisleri getirir.
CREATE INDEX inventory_allocations_item_idx ON inventory_allocations (event_id, item_id, returned_at);

-- Takımın ekipman ve alan tahsislerini bulur.
CREATE INDEX inventory_allocations_team_idx ON inventory_allocations (event_id, team_id);

-- Etkinlikteki organizatör görevlerini sıralar.
CREATE INDEX organizer_tasks_schedule_idx ON organizer_tasks (event_id, status, due_at);

-- Organizatöre atanan görevleri bulur.
CREATE INDEX organizer_tasks_assignee_idx ON organizer_tasks (event_id, assignee_user_id, organizer_role);

CREATE TRIGGER email_templates_append_only BEFORE UPDATE OR DELETE ON email_templates
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER email_templates_no_truncate BEFORE TRUNCATE ON email_templates
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER certificate_templates_append_only BEFORE UPDATE OR DELETE ON certificate_templates
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER certificate_templates_no_truncate BEFORE TRUNCATE ON certificate_templates
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TRIGGER budget_entries_append_only BEFORE UPDATE OR DELETE ON budget_entries
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER budget_entries_no_truncate BEFORE TRUNCATE ON budget_entries
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

COMMIT;
