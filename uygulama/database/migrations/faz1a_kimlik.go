package migrations

import (
	"context"

	"go.laravel.com/db"
)

func dropDenemeTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `DROP TABLE IF EXISTS deneme_basvurular, deneme_kontenjanlar`)
	return err
}

func createKimlikTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		UPDATE users SET email = lower(btrim(email)) WHERE email <> lower(btrim(email));
		ALTER TABLE users ADD CONSTRAINT users_normalized_email CHECK (email <> '' AND email = lower(btrim(email)));
		ALTER TABLE users
			ADD COLUMN is_active boolean NOT NULL DEFAULT false,
			ADD COLUMN is_system_admin boolean NOT NULL DEFAULT false,
			ADD COLUMN activated_at timestamptz;
		UPDATE users SET is_active = true, activated_at = email_verified_at AT TIME ZONE 'UTC'
			WHERE email_verified_at IS NOT NULL AND password <> '';

		CREATE TABLE auth_tokens (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id bigint NOT NULL REFERENCES users(id),
			token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32),
			purpose text NOT NULL CHECK (purpose IN ('activation', 'password_reset')),
			created_at timestamptz NOT NULL,
			expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
			used_at timestamptz CHECK (used_at >= created_at AND used_at < expires_at),
			revoked_at timestamptz,
			CHECK (used_at IS NULL OR revoked_at IS NULL)
		);
		CREATE INDEX auth_tokens_pending_idx ON auth_tokens (user_id, purpose, expires_at)
			WHERE used_at IS NULL AND revoked_at IS NULL;

		CREATE FUNCTION guard_auth_token_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'UPDATE' AND OLD.used_at IS NULL AND OLD.revoked_at IS NULL
				AND NEW.id = OLD.id AND NEW.user_id = OLD.user_id AND NEW.token_digest = OLD.token_digest
				AND NEW.purpose = OLD.purpose AND NEW.created_at = OLD.created_at AND NEW.expires_at = OLD.expires_at
				AND (NEW.used_at IS NOT NULL OR NEW.revoked_at IS NOT NULL) THEN
				RETURN NEW;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Kimlik bilgisi değiştirilemez';
		END;
		$$;
		CREATE TRIGGER auth_tokens_immutable BEFORE UPDATE OR DELETE ON auth_tokens
			FOR EACH ROW EXECUTE FUNCTION guard_auth_token_change();
		CREATE TRIGGER auth_tokens_no_truncate BEFORE TRUNCATE ON auth_tokens
			FOR EACH STATEMENT EXECUTE FUNCTION guard_auth_token_change();

		CREATE TABLE login_attempts (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			principal_digest bytea NOT NULL CHECK (octet_length(principal_digest) = 32),
			source_digest bytea NOT NULL CHECK (octet_length(source_digest) = 32),
			succeeded boolean NOT NULL,
			attempted_at timestamptz NOT NULL
		);
		CREATE INDEX login_attempts_principal_idx ON login_attempts
			(source_digest, principal_digest, attempted_at DESC) WHERE NOT succeeded;
		CREATE INDEX login_attempts_source_idx ON login_attempts
			(source_digest, attempted_at DESC) WHERE NOT succeeded;

		CREATE TABLE audit_logs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			actor_user_id bigint REFERENCES users(id),
			action text NOT NULL,
			resource_type text NOT NULL,
			resource_id bigint,
			before_state jsonb,
			after_state jsonb,
			ip_address inet,
			user_agent text NOT NULL,
			occurred_at timestamptz NOT NULL
		);
		CREATE INDEX audit_logs_actor_idx ON audit_logs (actor_user_id, id DESC);
		CREATE INDEX audit_logs_resource_idx ON audit_logs (resource_id, id DESC);
		CREATE INDEX audit_logs_action_idx ON audit_logs (action, id DESC);
		CREATE FUNCTION reject_audit_log_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Denetim kaydı değiştirilemez';
		END;
		$$;
		CREATE TRIGGER audit_logs_append_only BEFORE UPDATE OR DELETE ON audit_logs
			FOR EACH ROW EXECUTE FUNCTION reject_audit_log_change();
		CREATE TRIGGER audit_logs_no_truncate BEFORE TRUNCATE ON audit_logs
			FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_log_change();
	`)
	return err
}
