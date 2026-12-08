BEGIN;

CREATE TABLE events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug text NOT NULL UNIQUE,
    name text NOT NULL,
    event_year integer NOT NULL CHECK (event_year BETWEEN 1900 AND 9999),
    description text,
    location text,
    contact_details text,
    rules text,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    visibility text NOT NULL DEFAULT 'private' CHECK (visibility IN ('public', 'private')),
    application_opens_at timestamptz NOT NULL,
    application_closes_at timestamptz NOT NULL,
    training_starts_at timestamptz NOT NULL,
    training_ends_at timestamptz NOT NULL,
    jam_starts_at timestamptz NOT NULL,
    submission_closes_at timestamptz NOT NULL,
    results_publish_at timestamptz NOT NULL,
    published_theme_version_id bigint,
    copied_from_event_id bigint REFERENCES events(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (application_opens_at < application_closes_at
       AND application_closes_at <= training_starts_at AND training_starts_at < training_ends_at
       AND training_ends_at <= jam_starts_at AND jam_starts_at < submission_closes_at
       AND submission_closes_at <= results_publish_at),
    CHECK (status = 'draft' OR published_theme_version_id IS NOT NULL),
    CHECK (copied_from_event_id IS DISTINCT FROM id)
);

ALTER TABLE audit_logs ADD FOREIGN KEY (event_id) REFERENCES events(id);

CREATE TABLE event_memberships (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    user_id bigint NOT NULL REFERENCES users(id),
    role text NOT NULL CHECK (role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant', 'applicant', 'visitor')),
    granted_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    public_name text NOT NULL,
    UNIQUE (event_id, user_id, role),
    CHECK (revoked_at IS NULL OR revoked_at >= granted_at)
);

CREATE TABLE files (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    owner_user_id bigint REFERENCES users(id),
    storage_key text NOT NULL UNIQUE CHECK (btrim(storage_key) <> ''),
    visibility text NOT NULL CHECK (visibility IN ('private', 'public')),
    mime_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    sha256 bytea NOT NULL CHECK (octet_length(sha256) = 32),
    scan_status text NOT NULL DEFAULT 'pending' CHECK (scan_status IN ('pending', 'clean', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, id),
    UNIQUE (event_id, id, visibility, mime_type, size_bytes),
    CHECK (visibility <> 'public' OR scan_status = 'clean')
);

CREATE TABLE event_theme_versions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    version_no integer NOT NULL CHECK (version_no > 0),
    created_by bigint REFERENCES users(id),
    logo_file_id bigint,
    cover_file_id bigint,
    background_file_id bigint,
    design jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(design) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, version_no),
    UNIQUE (event_id, id),
    FOREIGN KEY (event_id, logo_file_id) REFERENCES files(event_id, id),
    FOREIGN KEY (event_id, cover_file_id) REFERENCES files(event_id, id),
    FOREIGN KEY (event_id, background_file_id) REFERENCES files(event_id, id)
);
ALTER TABLE events ADD FOREIGN KEY (id, published_theme_version_id)
REFERENCES event_theme_versions(event_id, id);

-- Fiziksel nesne değiştirilirse yeni dosya satırı ve depolama anahtarı gerekir.
CREATE FUNCTION guard_file_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF ROW(NEW.id, NEW.event_id, NEW.storage_key, NEW.mime_type, NEW.size_bytes, NEW.sha256)
       IS DISTINCT FROM ROW(OLD.id, OLD.event_id, OLD.storage_key, OLD.mime_type, OLD.size_bytes, OLD.sha256) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Dosya içeriğinin kimliği değiştirilemez';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER files_identity_guard BEFORE UPDATE ON files
FOR EACH ROW EXECUTE FUNCTION guard_file_identity();

-- Arşive alınan etkinliğin kamusal üst bilgileri ve tema işaretçisi sabitlenir.
CREATE TRIGGER events_archived_guard BEFORE UPDATE OR DELETE ON events
FOR EACH ROW WHEN (OLD.status = 'archived') EXECUTE FUNCTION reject_history_change();

CREATE TABLE event_settings (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    setting_key text NOT NULL,
    value jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, setting_key)
);

CREATE TABLE event_quotas (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    category text NOT NULL CHECK (btrim(category) <> ''),
    capacity integer NOT NULL CHECK (capacity >= 0),
    accepted_count integer NOT NULL DEFAULT 0,
    UNIQUE (event_id, category),
    CONSTRAINT event_quotas_capacity_check CHECK (accepted_count BETWEEN 0 AND capacity)
);

CREATE TABLE sponsors (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    name text NOT NULL,
    category text NOT NULL,
    website_url text,
    logo_file_id bigint,
    cash_amount numeric(14,2) CHECK (cash_amount >= 0),
    in_kind_description text,
    FOREIGN KEY (event_id, logo_file_id) REFERENCES files(event_id, id)
);

CREATE TABLE faqs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    question text NOT NULL,
    answer text NOT NULL,
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    is_visible boolean NOT NULL DEFAULT true
);

-- Yıllara göre etkinlik ve arşiv listelerini getirir.
CREATE INDEX events_year_status_idx ON events (event_year DESC, status);

-- Bir etkinlikten kopyalanan etkinlikleri bulur.
CREATE INDEX events_copied_from_idx ON events (copied_from_event_id);

-- Kullanıcının etkinlik rollerini etkinlikler arasında bulur.
CREATE INDEX event_memberships_user_idx ON event_memberships (user_id, event_id);

-- Dosya sahibine göre aramayı ve yabancı anahtar kontrolünü destekler.
CREATE INDEX files_owner_idx ON files (owner_user_id);

-- Etkinliğin yayınlanabilir dosyalarını süzer.
CREATE INDEX files_visibility_idx ON files (event_id, visibility, scan_status);

-- Sürümü oluşturan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX event_theme_versions_creator_idx ON event_theme_versions (created_by);

-- Tema görselinin dosya bağlantısını bulur.
CREATE INDEX event_theme_versions_logo_idx ON event_theme_versions (event_id, logo_file_id);

-- Tema görselinin dosya bağlantısını bulur.
CREATE INDEX event_theme_versions_cover_idx ON event_theme_versions (event_id, cover_file_id);

-- Tema görselinin dosya bağlantısını bulur.
CREATE INDEX event_theme_versions_background_idx ON event_theme_versions (event_id, background_file_id);

-- Etkinliğin sponsorlarını kategorilerine göre getirir.
CREATE INDEX sponsors_event_idx ON sponsors (event_id, category);

-- Sponsor logosunun dosya bağlantısını bulur.
CREATE INDEX sponsors_logo_idx ON sponsors (event_id, logo_file_id);

-- Etkinliğin görünür SSS maddelerini sıralar.
CREATE INDEX faqs_event_idx ON faqs (event_id, is_visible, sort_order);

CREATE TRIGGER event_theme_versions_append_only BEFORE UPDATE OR DELETE ON event_theme_versions
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER event_theme_versions_no_truncate BEFORE TRUNCATE ON event_theme_versions
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

COMMIT;
