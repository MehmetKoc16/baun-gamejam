package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000024_create_logistics",
		Run:  createLogistics,
	})
}

func createLogistics(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE event_meals (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			served_at timestamptz NOT NULL,
			kind text NOT NULL CHECK (kind IN ('kahvalti', 'ogle', 'aksam', 'ara_ogun', 'ikram')),
			headcount integer NOT NULL CHECK (headcount BETWEEN 1 AND 10000),
			note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
			responsible_user_id bigint REFERENCES users(id),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL DEFAULT clock_timestamp()
		);
		CREATE INDEX event_meals_schedule_idx ON event_meals (event_id, served_at, id);
		CREATE INDEX event_meals_responsible_idx ON event_meals (responsible_user_id) WHERE responsible_user_id IS NOT NULL;
		CREATE INDEX event_meals_creator_idx ON event_meals (created_by);

		CREATE TABLE event_workspaces (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			name text NOT NULL CHECK (btrim(name) <> '' AND char_length(name) <= 100),
			location text NOT NULL DEFAULT '' CHECK (char_length(location) <= 200),
			capacity integer NOT NULL CHECK (capacity BETWEEN 1 AND 1000),
			CONSTRAINT event_workspaces_name_unique UNIQUE (event_id, name),
			UNIQUE (event_id, id)
		);

		CREATE TABLE workspace_allocations (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			workspace_id bigint NOT NULL,
			team_id bigint NOT NULL,
			starts_at timestamptz NOT NULL,
			ends_at timestamptz NOT NULL CHECK (ends_at > starts_at),
			CONSTRAINT workspace_allocations_workspace_fk
				FOREIGN KEY (event_id, workspace_id) REFERENCES event_workspaces (event_id, id),
			CONSTRAINT workspace_allocations_team_fk
				FOREIGN KEY (event_id, team_id) REFERENCES teams (event_id, id)
		);
		CREATE INDEX workspace_allocations_workspace_idx ON workspace_allocations (event_id, workspace_id, starts_at, id);
		CREATE INDEX workspace_allocations_team_idx ON workspace_allocations (event_id, team_id, starts_at, id);

		CREATE FUNCTION guard_meal_responsible() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.responsible_user_id IS NOT NULL AND NOT EXISTS (
				SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
				WHERE m.event_id = NEW.event_id AND m.user_id = NEW.responsible_user_id
					AND m.role = 'organizer' AND m.revoked_at IS NULL AND u.is_active
			) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'event_meals_responsible_active',
					MESSAGE = 'Sorumlu, etkinliğin aktif organizatörü olmalı.';
			END IF;
			RETURN NEW;
		END;
		$$;

		CREATE FUNCTION guard_workspace_allocation() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			previous_id bigint;
			room_capacity integer;
		BEGIN
			-- Yeni satır sürümü, REPEATABLE READ altında eski anlık görüntüyle tahsis yazılmasını da önler.
			UPDATE events SET name = name WHERE id = NEW.event_id;
			IF TG_OP = 'UPDATE' THEN
				previous_id := OLD.id;
			END IF;

			SELECT capacity INTO room_capacity FROM event_workspaces
				WHERE event_id = NEW.event_id AND id = NEW.workspace_id;
			IF (SELECT count(*) FROM team_members
				WHERE event_id = NEW.event_id AND team_id = NEW.team_id AND left_at IS NULL) > room_capacity THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'workspace_allocations_capacity',
					MESSAGE = 'Takımın aktif üye sayısı alanın kapasitesini aşıyor.';
			END IF;
			IF EXISTS (
				SELECT 1 FROM workspace_allocations a
				WHERE a.event_id = NEW.event_id AND a.workspace_id = NEW.workspace_id
					AND a.id IS DISTINCT FROM previous_id
					AND a.starts_at < NEW.ends_at AND NEW.starts_at < a.ends_at
			) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'workspace_allocations_workspace_overlap',
					MESSAGE = 'Bu saatlerde alanın başka bir tahsisi var.';
			END IF;
			IF EXISTS (
				SELECT 1 FROM workspace_allocations a
				WHERE a.event_id = NEW.event_id AND a.team_id = NEW.team_id
					AND a.id IS DISTINCT FROM previous_id
					AND a.starts_at < NEW.ends_at AND NEW.starts_at < a.ends_at
			) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'workspace_allocations_team_overlap',
					MESSAGE = 'Bu saatlerde takımın başka bir tahsisi var.';
			END IF;
			RETURN NEW;
		END;
		$$;

		CREATE FUNCTION guard_workspace_capacity() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			UPDATE events SET name = name WHERE id = NEW.event_id;
			IF EXISTS (
				SELECT 1 FROM workspace_allocations a
				WHERE a.event_id = NEW.event_id AND a.workspace_id = NEW.id
					AND (SELECT count(*) FROM team_members m
						WHERE m.event_id = a.event_id AND m.team_id = a.team_id AND m.left_at IS NULL) > NEW.capacity
			) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'event_workspaces_allocated_capacity',
					MESSAGE = 'Kapasite, tahsisli bir takımın aktif üye sayısının altına düşürülemez.';
			END IF;
			RETURN NEW;
		END;
		$$;

		CREATE TRIGGER event_meals_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON event_meals
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();
		CREATE TRIGGER event_meals_responsible_guard BEFORE INSERT OR UPDATE OF responsible_user_id ON event_meals
			FOR EACH ROW EXECUTE FUNCTION guard_meal_responsible();
		CREATE TRIGGER event_workspaces_a_capacity_guard BEFORE UPDATE OF capacity ON event_workspaces
			FOR EACH ROW WHEN (NEW.capacity < OLD.capacity) EXECUTE FUNCTION guard_workspace_capacity();
		CREATE TRIGGER event_workspaces_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON event_workspaces
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();
		CREATE TRIGGER workspace_allocations_a_schedule_guard BEFORE INSERT OR UPDATE ON workspace_allocations
			FOR EACH ROW EXECUTE FUNCTION guard_workspace_allocation();
		CREATE TRIGGER workspace_allocations_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON workspace_allocations
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();
	`)
	return err
}
