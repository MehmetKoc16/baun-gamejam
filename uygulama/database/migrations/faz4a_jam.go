package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createJamTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE creative_inputs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			user_id bigint NOT NULL REFERENCES users(id),
			participant_role text NOT NULL DEFAULT 'participant'
				CONSTRAINT creative_inputs_role_check CHECK (participant_role = 'participant'),
			input_type text NOT NULL
				CONSTRAINT creative_inputs_type_nonempty CHECK (btrim(input_type) <> ''),
			position integer NOT NULL
				CONSTRAINT creative_inputs_position_check CHECK (position > 0),
			input_value text NOT NULL
				CONSTRAINT creative_inputs_value_nonempty CHECK (btrim(input_value) <> ''),
			updated_at timestamptz NOT NULL DEFAULT now(),
			CONSTRAINT creative_inputs_unique_key UNIQUE (event_id, user_id, input_type, position)
		);
		CREATE INDEX creative_inputs_event_user_idx ON creative_inputs (event_id, user_id);

		CREATE TABLE team_generation_runs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			created_by bigint NOT NULL REFERENCES users(id),
			status text NOT NULL DEFAULT 'preview'
				CONSTRAINT team_generation_runs_status_check CHECK (status IN ('preview', 'applied', 'discarded', 'failed')),
			seed text,
			rules_snapshot jsonb NOT NULL
				CONSTRAINT team_generation_runs_rules_obj CHECK (jsonb_typeof(rules_snapshot) = 'object'),
			result_snapshot jsonb NOT NULL DEFAULT '{}'
				CONSTRAINT team_generation_runs_result_obj CHECK (jsonb_typeof(result_snapshot) = 'object'),
			reason text,
			created_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (event_id, id)
		);
		CREATE INDEX team_generation_runs_event_idx ON team_generation_runs (event_id, id DESC);

		CREATE TABLE teams (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			generation_run_id bigint,
			slug text NOT NULL
				CONSTRAINT teams_slug_nonempty CHECK (btrim(slug) <> ''),
			name text NOT NULL
				CONSTRAINT teams_name_nonempty CHECK (btrim(name) <> ''),
			profile text,
			logo_file_id bigint,
			repository_url text,
			archived_at timestamptz,
			UNIQUE (event_id, id),
			UNIQUE (event_id, slug),
			FOREIGN KEY (event_id, generation_run_id) REFERENCES team_generation_runs(event_id, id),
			FOREIGN KEY (event_id, logo_file_id) REFERENCES files(event_id, id)
		);
		CREATE INDEX teams_event_active_idx ON teams (event_id, archived_at, id);

		CREATE TABLE team_members (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			team_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			participant_role text NOT NULL DEFAULT 'participant'
				CONSTRAINT team_members_role_check CHECK (participant_role = 'participant'),
			category text NOT NULL,
			game_role text,
			joined_at timestamptz NOT NULL DEFAULT now(),
			left_at timestamptz
				CONSTRAINT team_members_left_at_check CHECK (left_at >= joined_at),
			changed_by bigint NOT NULL REFERENCES users(id),
			departure_reason text,
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
			FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
			CONSTRAINT team_members_departure_reason_check CHECK (left_at IS NULL OR nullif(btrim(departure_reason), '') IS NOT NULL)
		);

		-- Katılımcı başına aynı etkinlikte en fazla tek aktif takım üyeliği.
		CREATE UNIQUE INDEX team_members_active_idx ON team_members (event_id, user_id) WHERE left_at IS NULL;
		CREATE INDEX team_members_team_idx ON team_members (event_id, team_id, left_at);
		CREATE INDEX team_members_user_idx ON team_members (event_id, user_id, participant_role);
		CREATE INDEX team_members_category_idx ON team_members (event_id, category);
		CREATE INDEX team_members_actor_idx ON team_members (changed_by);

		CREATE FUNCTION guard_team_member() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'UPDATE' AND OLD.left_at IS NULL
			   AND ROW(NEW.id, NEW.event_id, NEW.team_id, NEW.user_id, NEW.participant_role, NEW.category, NEW.joined_at)
			       IS NOT DISTINCT FROM
			       ROW(OLD.id, OLD.event_id, OLD.team_id, OLD.user_id, OLD.participant_role, OLD.category, OLD.joined_at) THEN
				RETURN NEW;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Takım üyeliği geçmişi değiştirilemez';
		END;
		$$;
		CREATE TRIGGER team_members_guard BEFORE UPDATE OR DELETE ON team_members
			FOR EACH ROW EXECUTE FUNCTION guard_team_member();
		CREATE TRIGGER team_members_no_truncate BEFORE TRUNCATE ON team_members
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE jam_themes (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL UNIQUE REFERENCES events(id),
			title text NOT NULL
				CONSTRAINT jam_themes_title_nonempty CHECK (btrim(title) <> ''),
			description text NOT NULL
				CONSTRAINT jam_themes_description_nonempty CHECK (btrim(description) <> ''),
			reveal_at timestamptz NOT NULL
		);

		CREATE TABLE jam_extensions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			extended_until timestamptz NOT NULL,
			reason text NOT NULL
				CONSTRAINT jam_extensions_reason_nonempty CHECK (btrim(reason) <> ''),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL DEFAULT now()
		);
		CREATE INDEX jam_extensions_event_idx ON jam_extensions (event_id, extended_until DESC, id DESC);
		CREATE TRIGGER jam_extensions_append_only BEFORE UPDATE OR DELETE ON jam_extensions
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER jam_extensions_no_truncate BEFORE TRUNCATE ON jam_extensions
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
	`)
	return err
}
