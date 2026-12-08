BEGIN;

-- Bu işlevi kullanan tablolarda mevcut satırlar ve toplu boşaltma korunur.
CREATE FUNCTION reject_history_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = TG_TABLE_NAME || ': geçmiş kaydı değiştirilemez';
END;
$$;

CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL UNIQUE CHECK (email <> '' AND email = lower(btrim(email))),
    display_name text NOT NULL CHECK (btrim(display_name) <> ''),
    password_hash text,
    must_change_password boolean NOT NULL DEFAULT false,
    is_system_admin boolean NOT NULL DEFAULT false,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE auth_tokens (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id),
    token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32),
    purpose text NOT NULL CHECK (purpose IN ('activation', 'password_reset', 'temporary_password')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    revoked_at timestamptz,
    CHECK (expires_at > created_at),
    CHECK (used_at IS NULL OR (used_at >= created_at AND used_at < expires_at)),
    CHECK (used_at IS NULL OR revoked_at IS NULL)
);

-- Tüketilen veya iptal edilen kimlik bilgisinin yeniden açılmasını engeller.
CREATE FUNCTION guard_auth_token() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.used_at IS NULL AND NEW.revoked_at IS NULL THEN
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE'
       AND OLD.used_at IS NULL AND OLD.revoked_at IS NULL
       AND NEW.id = OLD.id AND NEW.user_id = OLD.user_id
       AND NEW.token_digest = OLD.token_digest AND NEW.purpose = OLD.purpose
       AND NEW.created_at = OLD.created_at AND NEW.expires_at = OLD.expires_at THEN
        IF NEW.used_at IS NOT NULL THEN
            NEW.used_at := clock_timestamp();
            IF NEW.used_at >= OLD.expires_at THEN
                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Kimlik bilgisinin süresi dolmuş';
            END IF;
        ELSIF NEW.revoked_at IS NOT NULL THEN
            NEW.revoked_at := clock_timestamp();
        END IF;
        RETURN NEW;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Kimlik bilgisi değiştirilemez';
END;
$$;
CREATE TRIGGER auth_tokens_guard BEFORE INSERT OR UPDATE OR DELETE ON auth_tokens
FOR EACH ROW EXECUTE FUNCTION guard_auth_token();
CREATE TRIGGER auth_tokens_no_truncate BEFORE TRUNCATE ON auth_tokens
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TABLE sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id),
    session_digest bytea NOT NULL UNIQUE CHECK (octet_length(session_digest) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    last_seen_at timestamptz,
    revoked_at timestamptz
);

CREATE TABLE login_attempts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    principal_digest bytea NOT NULL CHECK (octet_length(principal_digest) = 32),
    source_digest bytea NOT NULL CHECK (octet_length(source_digest) = 32),
    succeeded boolean NOT NULL,
    attempted_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id bigint REFERENCES users(id),
    event_id bigint,
    action text NOT NULL,
    resource_type text NOT NULL,
    resource_id bigint,
    request_id uuid,
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER audit_logs_append_only BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER audit_logs_no_truncate BEFORE TRUNCATE ON audit_logs
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

-- Kullanıcıya ait kimlik bilgilerini bulur ve yabancı anahtar taramasını önler.
CREATE INDEX auth_tokens_user_idx ON auth_tokens (user_id, purpose);
-- Bir hesabın açık oturumlarını bulur.
CREATE INDEX sessions_user_idx ON sessions (user_id, revoked_at);
-- Hesap bazlı başarısız girişleri zaman aralığında sayar.
CREATE INDEX login_attempts_principal_idx ON login_attempts (principal_digest, attempted_at DESC) WHERE NOT succeeded;
-- Kaynak bazlı başarısız girişleri zaman aralığında sayar.
CREATE INDEX login_attempts_source_idx ON login_attempts (source_digest, attempted_at DESC) WHERE NOT succeeded;
-- İşlemi yapan kişiye göre denetim geçmişini getirir.
CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_user_id, occurred_at DESC);
-- Etkinlik bazında denetim zaman çizelgesini getirir.
CREATE INDEX audit_logs_event_idx ON audit_logs (event_id, occurred_at DESC);

COMMIT;
