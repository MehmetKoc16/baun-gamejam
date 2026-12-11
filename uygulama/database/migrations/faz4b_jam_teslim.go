package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createJamTeslimTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE team_tasks (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			team_id bigint NOT NULL,
			assignee_user_id bigint REFERENCES users(id),
			title text NOT NULL
				CONSTRAINT team_tasks_title_nonempty CHECK (btrim(title) <> ''),
			body text,
			status text NOT NULL DEFAULT 'open'
				CONSTRAINT team_tasks_status_check CHECK (status IN ('open', 'in_progress', 'done')),
			due_at timestamptz,
			created_at timestamptz NOT NULL DEFAULT now(),
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
		);
		CREATE INDEX team_tasks_team_idx ON team_tasks (event_id, team_id, status, id);

		CREATE TABLE devlogs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			team_id bigint NOT NULL,
			author_user_id bigint NOT NULL REFERENCES users(id),
			body text NOT NULL
				CONSTRAINT devlogs_body_nonempty CHECK (btrim(body) <> ''),
			created_at timestamptz NOT NULL DEFAULT now(),
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
		);
		CREATE INDEX devlogs_team_idx ON devlogs (event_id, team_id, created_at DESC, id DESC);

		CREATE TABLE support_requests (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			team_id bigint NOT NULL,
			opened_by bigint NOT NULL REFERENCES users(id),
			assigned_to bigint REFERENCES users(id),
			title text NOT NULL
				CONSTRAINT support_requests_title_nonempty CHECK (btrim(title) <> ''),
			body text NOT NULL
				CONSTRAINT support_requests_body_nonempty CHECK (btrim(body) <> ''),
			status text NOT NULL DEFAULT 'open'
				CONSTRAINT support_requests_status_check CHECK (status IN ('open', 'assigned', 'resolved', 'closed')),
			created_at timestamptz NOT NULL DEFAULT now(),
			resolved_at timestamptz,
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
		);
		CREATE INDEX support_requests_event_idx ON support_requests (event_id, status, id DESC);
		CREATE INDEX support_requests_team_idx ON support_requests (event_id, team_id, id DESC);

		CREATE TABLE games (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			team_id bigint NOT NULL UNIQUE,
			slug text NOT NULL
				CONSTRAINT games_slug_nonempty CHECK (btrim(slug) <> ''),
			status text NOT NULL DEFAULT 'draft'
				CONSTRAINT games_status_check CHECK (status IN ('draft', 'published', 'archived')),
			published_at timestamptz,
			UNIQUE (event_id, id),
			UNIQUE (event_id, slug),
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
			CONSTRAINT games_published_at_check CHECK (status <> 'published' OR published_at IS NOT NULL)
		);
		CREATE INDEX games_event_status_idx ON games (event_id, status, id);

		CREATE TABLE game_versions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_id bigint NOT NULL,
			version_no integer NOT NULL
				CONSTRAINT game_versions_version_no_check CHECK (version_no > 0),
			submitted_by bigint REFERENCES users(id),
			submitted_at timestamptz,
			is_jury_submission boolean NOT NULL DEFAULT false,
			title text NOT NULL
				CONSTRAINT game_versions_title_nonempty CHECK (btrim(title) <> ''),
			description text,
			genre text,
			engine text,
			technologies text[] NOT NULL DEFAULT '{}',
			repository_url text,
			download_url text,
			video_url text,
			play_instructions text,
			credits jsonb NOT NULL DEFAULT '[]'
				CONSTRAINT game_versions_credits_array CHECK (jsonb_typeof(credits) = 'array'),
			html5_bundle_key text UNIQUE,
			UNIQUE (game_id, version_no),
			UNIQUE (event_id, id),
			UNIQUE (event_id, game_id, id, is_jury_submission),
			FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id),
			CONSTRAINT game_versions_submit_pair_check CHECK ((submitted_at IS NULL) = (submitted_by IS NULL)),
			CONSTRAINT game_versions_jury_submitted_check CHECK (NOT is_jury_submission OR submitted_at IS NOT NULL)
		);

		-- Oyun başına en fazla bir jüri sürümü olabilir.
		CREATE UNIQUE INDEX game_versions_jury_idx ON game_versions (game_id) WHERE is_jury_submission;
		CREATE INDEX game_versions_game_idx ON game_versions (event_id, game_id, version_no DESC);

		-- Teslim, etkinliğin uzatmalar dahil efektif son tarihiyle aynı satır kilidi altında karşılaştırılır.
		-- Uygulama TravelTo saati için NEW.submitted_at verir; yoksa clock_timestamp() kullanılır.
		CREATE FUNCTION guard_game_version() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			event_row events%ROWTYPE;
			effective_deadline timestamptz;
			checked_at timestamptz;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				IF NEW.submitted_at IS NULL THEN
					RETURN NEW;
				END IF;
			ELSIF TG_OP = 'UPDATE' THEN
				IF OLD.submitted_at IS NULL
				   AND ROW(NEW.id, NEW.event_id, NEW.game_id, NEW.version_no)
				       IS NOT DISTINCT FROM ROW(OLD.id, OLD.event_id, OLD.game_id, OLD.version_no) THEN
					IF NEW.submitted_at IS NOT NULL THEN
						SELECT * INTO event_row FROM events WHERE id = NEW.event_id FOR SHARE;
						SELECT GREATEST(
							event_row.submission_closes_at,
							COALESCE(
								(SELECT MAX(ext.extended_until) FROM jam_extensions ext WHERE ext.event_id = event_row.id),
								event_row.submission_closes_at
							)
						) INTO effective_deadline;
						checked_at := COALESCE(NEW.submitted_at, clock_timestamp());
						IF event_row.status <> 'published'
						   OR checked_at < event_row.jam_starts_at
						   OR checked_at >= effective_deadline THEN
							RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Oyun teslim penceresi kapalı';
						END IF;
						NEW.submitted_at := checked_at;
					END IF;
					RETURN NEW;
				ELSIF OLD.submitted_at IS NOT NULL
				   AND (to_jsonb(NEW) - 'is_jury_submission') = (to_jsonb(OLD) - 'is_jury_submission') THEN
					IF NEW.is_jury_submission IS DISTINCT FROM OLD.is_jury_submission THEN
						SELECT * INTO event_row FROM events WHERE id = NEW.event_id FOR SHARE;
						IF event_row.status <> 'published' THEN
							RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Jüri sürümü yalnız yayındaki etkinlikte seçilebilir';
						END IF;
					END IF;
					RETURN NEW;
				END IF;
			ELSIF OLD.submitted_at IS NULL THEN
				RETURN OLD;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Teslim edilen sürümün içeriği değiştirilemez';
		END;
		$$;
		CREATE TRIGGER game_versions_guard BEFORE INSERT OR UPDATE OR DELETE ON game_versions
			FOR EACH ROW EXECUTE FUNCTION guard_game_version();
		CREATE TRIGGER game_versions_no_truncate BEFORE TRUNCATE ON game_versions
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE game_version_assets (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_version_id bigint NOT NULL,
			file_id bigint NOT NULL,
			asset_type text NOT NULL
				CONSTRAINT game_version_assets_type_check CHECK (asset_type IN ('cover', 'screenshot', 'video', 'source', 'build', 'html5')),
			position integer NOT NULL DEFAULT 1
				CONSTRAINT game_version_assets_position_check CHECK (position > 0),
			original_filename text,
			UNIQUE (game_version_id, asset_type, position),
			FOREIGN KEY (event_id, game_version_id) REFERENCES game_versions(event_id, id),
			FOREIGN KEY (event_id, file_id) REFERENCES files(event_id, id)
		);
		CREATE INDEX game_version_assets_version_idx ON game_version_assets (event_id, game_version_id, asset_type, position);

		CREATE FUNCTION guard_game_version_asset() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			asset_row game_version_assets%ROWTYPE;
			version_submitted_at timestamptz;
		BEGIN
			IF TG_OP = 'UPDATE' AND ROW(NEW.event_id, NEW.game_version_id)
				IS DISTINCT FROM ROW(OLD.event_id, OLD.game_version_id) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Dosya bağlantısı başka bir sürüme taşınamaz';
			END IF;
			IF TG_OP = 'DELETE' THEN
				asset_row := OLD;
			ELSE
				asset_row := NEW;
			END IF;
			SELECT submitted_at INTO version_submitted_at FROM game_versions
			WHERE id = asset_row.game_version_id AND event_id = asset_row.event_id FOR SHARE;
			IF version_submitted_at IS NOT NULL THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Teslim edilen sürümün dosya bağlantısı değiştirilemez';
			END IF;
			RETURN asset_row;
		END;
		$$;
		CREATE TRIGGER game_version_assets_guard BEFORE INSERT OR UPDATE OR DELETE ON game_version_assets
			FOR EACH ROW EXECUTE FUNCTION guard_game_version_asset();
		CREATE TRIGGER game_version_assets_no_truncate BEFORE TRUNCATE ON game_version_assets
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
	`)
	return err
}
