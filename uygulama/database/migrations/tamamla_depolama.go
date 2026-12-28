package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000025_add_storage_quota",
		Run:  addStorageQuota,
	})
}

func addStorageQuota(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		ALTER TABLE files
			ADD COLUMN quota_scope text NOT NULL DEFAULT 'etkinlik'
				CONSTRAINT files_quota_scope_check CHECK (quota_scope IN ('etkinlik', 'takim', 'kisi')),
			ADD COLUMN team_id bigint,
			ADD COLUMN expanded_bytes bigint NOT NULL DEFAULT 0
				CONSTRAINT files_expanded_bytes_check CHECK (expanded_bytes >= 0),
			ADD CONSTRAINT files_team_fk FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
			ADD CONSTRAINT files_team_scope_check CHECK ((quota_scope = 'takim') = (team_id IS NOT NULL));

		UPDATE files SET quota_scope = 'kisi' WHERE owner_student_id IS NOT NULL;
		UPDATE files f SET quota_scope = 'kisi'
		FROM media_posts p
		WHERE p.event_id = f.event_id AND f.id IN (p.image_file_id, p.thumb_file_id);
		UPDATE files f SET quota_scope = 'takim', team_id = g.team_id
		FROM game_version_assets a
		JOIN game_versions gv ON gv.event_id = a.event_id AND gv.id = a.game_version_id
		JOIN games g ON g.event_id = gv.event_id AND g.id = gv.game_id
		WHERE a.event_id = f.event_id AND a.file_id = f.id;
		UPDATE files f SET quota_scope = 'takim', team_id = t.id
		FROM teams t
		WHERE t.event_id = f.event_id AND t.logo_file_id = f.id;

		CREATE OR REPLACE FUNCTION guard_file_identity() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF ROW(NEW.id, NEW.event_id, NEW.storage_key, NEW.mime_type, NEW.size_bytes, NEW.sha256,
				NEW.quota_scope, NEW.team_id, NEW.expanded_bytes)
				IS DISTINCT FROM ROW(OLD.id, OLD.event_id, OLD.storage_key, OLD.mime_type, OLD.size_bytes, OLD.sha256,
				OLD.quota_scope, OLD.team_id, OLD.expanded_bytes) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Dosya içeriğinin kimliği değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;

		CREATE INDEX files_event_team_idx ON files (event_id, team_id) WHERE team_id IS NOT NULL;
		CREATE INDEX files_event_person_user_idx ON files (event_id, owner_user_id) WHERE quota_scope = 'kisi';
		CREATE INDEX files_event_person_student_idx ON files (event_id, owner_student_id) WHERE quota_scope = 'kisi';

		CREATE FUNCTION guard_file_quota() RETURNS trigger LANGUAGE plpgsql VOLATILE AS $$
		DECLARE
			quota_cfg jsonb;
			event_limit_mb bigint := 500;
			team_limit_mb bigint := 100;
			person_limit_mb bigint := 50;
			mib CONSTANT bigint := 1048576;
			incoming_bytes bigint := NEW.size_bytes + NEW.expanded_bytes;
			used_bytes bigint;
			-- Dosya değiştirilirken yeni kayıt eskisi silinmeden eklenir; eskisi toplama katılmaz.
			replaced_id bigint := nullif(current_setting('app.replaced_file_id', true), '')::bigint;
		BEGIN
			PERFORM 1 FROM events WHERE id = NEW.event_id FOR KEY SHARE;
			PERFORM pg_advisory_xact_lock(hashtextextended('dosya_kotasi', NEW.event_id));

			SELECT value INTO quota_cfg FROM event_settings
			WHERE event_id = NEW.event_id AND setting_key = 'depolama_kotasi_mb';

			IF quota_cfg IS NOT NULL AND jsonb_typeof(quota_cfg) = 'object' THEN
				IF jsonb_typeof(quota_cfg -> 'etkinlik') = 'number' THEN
					event_limit_mb := (quota_cfg ->> 'etkinlik')::bigint;
				END IF;
				IF jsonb_typeof(quota_cfg -> 'takim') = 'number' THEN
					team_limit_mb := (quota_cfg ->> 'takim')::bigint;
				END IF;
				IF jsonb_typeof(quota_cfg -> 'kisi') = 'number' THEN
					person_limit_mb := (quota_cfg ->> 'kisi')::bigint;
				END IF;
			END IF;

			SELECT COALESCE(SUM(size_bytes + expanded_bytes), 0)::bigint INTO used_bytes
			FROM files WHERE event_id = NEW.event_id AND id IS DISTINCT FROM replaced_id;
			IF used_bytes + incoming_bytes > event_limit_mb * mib THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'files_event_quota',
					MESSAGE = 'Etkinliğin depolama alanı doldu';
			END IF;

			IF NEW.quota_scope = 'takim' THEN
				SELECT COALESCE(SUM(size_bytes + expanded_bytes), 0)::bigint INTO used_bytes
				FROM files WHERE event_id = NEW.event_id AND quota_scope = 'takim' AND team_id = NEW.team_id
					AND id IS DISTINCT FROM replaced_id;
				IF used_bytes + incoming_bytes > team_limit_mb * mib THEN
					RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'files_team_quota',
						MESSAGE = 'Takımın depolama alanı doldu';
				END IF;
			ELSIF NEW.quota_scope = 'kisi' THEN
				IF NEW.owner_user_id IS NOT NULL THEN
					SELECT COALESCE(SUM(size_bytes + expanded_bytes), 0)::bigint INTO used_bytes
					FROM files WHERE event_id = NEW.event_id AND quota_scope = 'kisi' AND owner_user_id = NEW.owner_user_id
						AND id IS DISTINCT FROM replaced_id;
					IF used_bytes + incoming_bytes > person_limit_mb * mib THEN
						RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'files_person_quota',
							MESSAGE = 'Kişisel depolama alanı doldu';
					END IF;
				END IF;
				IF NEW.owner_student_id IS NOT NULL THEN
					SELECT COALESCE(SUM(size_bytes + expanded_bytes), 0)::bigint INTO used_bytes
					FROM files WHERE event_id = NEW.event_id AND quota_scope = 'kisi' AND owner_student_id = NEW.owner_student_id
						AND id IS DISTINCT FROM replaced_id;
					IF used_bytes + incoming_bytes > person_limit_mb * mib THEN
						RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'files_person_quota',
							MESSAGE = 'Kişisel depolama alanı doldu';
					END IF;
				END IF;
			END IF;

			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER files_quota_guard BEFORE INSERT ON files
			FOR EACH ROW EXECUTE FUNCTION guard_file_quota();

		ALTER TABLE event_settings ADD CONSTRAINT event_settings_storage_quota_check CHECK (
			-- Eksik anahtar NULL üretir; CHECK NULL sonucu geçerli saydığı için IS TRUE gerekir.
			(setting_key <> 'depolama_kotasi_mb' OR (
				jsonb_typeof(value) = 'object'
				AND jsonb_typeof(value -> 'etkinlik') = 'number'
				AND value ->> 'etkinlik' ~ '^[0-9]+$'
				AND value -> 'etkinlik' >= '1'::jsonb AND value -> 'etkinlik' <= '10240'::jsonb
				AND jsonb_typeof(value -> 'takim') = 'number'
				AND value ->> 'takim' ~ '^[0-9]+$'
				AND value -> 'takim' >= '1'::jsonb AND value -> 'takim' <= '10240'::jsonb
				AND jsonb_typeof(value -> 'kisi') = 'number'
				AND value ->> 'kisi' ~ '^[0-9]+$'
				AND value -> 'kisi' >= '1'::jsonb AND value -> 'kisi' <= '10240'::jsonb
			)) IS TRUE
		);
	`)
	return err
}
