package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createEtkinlikTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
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
			copied_from_event_id bigint REFERENCES events(id),
			created_at timestamptz NOT NULL DEFAULT now(),
			CONSTRAINT events_stage_order CHECK (application_opens_at < application_closes_at
				AND application_closes_at <= training_starts_at AND training_starts_at < training_ends_at
				AND training_ends_at <= jam_starts_at AND jam_starts_at < submission_closes_at
				AND submission_closes_at <= results_publish_at),
			CHECK (copied_from_event_id IS DISTINCT FROM id)
		);
		CREATE INDEX events_year_status_idx ON events (event_year DESC, status);
		CREATE INDEX events_copied_from_idx ON events (copied_from_event_id);
		CREATE FUNCTION reject_archived_event_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Arşivlenmiş etkinlik değiştirilemez';
		END;
		$$;
		CREATE TRIGGER events_archived_guard BEFORE UPDATE OR DELETE ON events
			FOR EACH ROW WHEN (OLD.status = 'archived') EXECUTE FUNCTION reject_archived_event_change();

		CREATE TABLE event_memberships (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			user_id bigint NOT NULL REFERENCES users(id),
			role text NOT NULL CHECK (role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant', 'applicant', 'visitor')),
			granted_at timestamptz NOT NULL DEFAULT now(),
			revoked_at timestamptz,
			public_name text NOT NULL,
			CHECK (revoked_at IS NULL OR revoked_at >= granted_at)
		);
		CREATE UNIQUE INDEX event_memberships_active_unique ON event_memberships (event_id, user_id, role)
			WHERE revoked_at IS NULL;
		CREATE INDEX event_memberships_user_idx ON event_memberships (user_id, event_id);
		CREATE INDEX event_memberships_event_idx ON event_memberships (event_id);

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
			capacity integer NOT NULL CONSTRAINT event_quotas_nonnegative_capacity_check CHECK (capacity >= 0),
			accepted_count integer NOT NULL DEFAULT 0,
			UNIQUE (event_id, category),
			CONSTRAINT event_quotas_capacity_check CHECK (accepted_count BETWEEN 0 AND capacity)
		);

		ALTER TABLE audit_logs ADD COLUMN event_id bigint REFERENCES events(id);
		CREATE INDEX audit_logs_event_idx ON audit_logs (event_id, id DESC) WHERE event_id IS NOT NULL;
	`)
	return err
}
