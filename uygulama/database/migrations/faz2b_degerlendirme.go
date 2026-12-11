package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createDegerlendirmeTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE evaluation_criteria (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			rubric_version integer NOT NULL CONSTRAINT evaluation_criteria_version_check CHECK (rubric_version > 0),
			criterion_key text NOT NULL CONSTRAINT evaluation_criteria_key_nonempty CHECK (btrim(criterion_key) <> ''),
			label text NOT NULL CONSTRAINT evaluation_criteria_label_nonempty CHECK (btrim(label) <> ''),
			max_score numeric(8,2) NOT NULL CONSTRAINT evaluation_criteria_max_score_check CHECK (max_score > 0 AND max_score <> 'NaN'::numeric),
			weight numeric(5,2) NOT NULL CONSTRAINT evaluation_criteria_weight_check CHECK (weight > 0 AND weight <= 100 AND weight <> 'NaN'::numeric),
			UNIQUE (event_id, rubric_version, criterion_key),
			UNIQUE (event_id, id, max_score)
		);
		CREATE INDEX evaluation_criteria_event_version_idx ON evaluation_criteria (event_id, rubric_version, id);
		CREATE TRIGGER evaluation_criteria_append_only BEFORE UPDATE OR DELETE ON evaluation_criteria
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER evaluation_criteria_no_truncate BEFORE TRUNCATE ON evaluation_criteria
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE application_scores (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			application_id bigint NOT NULL,
			organizer_user_id bigint NOT NULL REFERENCES users(id),
			criterion_id bigint NOT NULL,
			max_score numeric(8,2) NOT NULL,
			score numeric(8,2) NOT NULL CONSTRAINT application_scores_range_check CHECK (score BETWEEN 0 AND max_score AND score <> 'NaN'::numeric),
			updated_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (application_id, organizer_user_id, criterion_id),
			FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
			FOREIGN KEY (event_id, criterion_id, max_score) REFERENCES evaluation_criteria(event_id, id, max_score)
		);
		CREATE INDEX application_scores_organizer_idx ON application_scores (event_id, organizer_user_id);
		CREATE INDEX application_scores_criterion_idx ON application_scores (event_id, criterion_id, max_score);
		CREATE INDEX application_scores_application_idx ON application_scores (event_id, application_id);

		CREATE TABLE application_notes (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			application_id bigint NOT NULL,
			organizer_user_id bigint NOT NULL REFERENCES users(id),
			body text NOT NULL CONSTRAINT application_notes_body_nonempty CHECK (btrim(body) <> ''),
			created_at timestamptz NOT NULL DEFAULT now(),
			FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id)
		);
		CREATE INDEX application_notes_application_idx ON application_notes (event_id, application_id, created_at);
		CREATE INDEX application_notes_organizer_idx ON application_notes (event_id, organizer_user_id);

		CREATE TABLE selection_decisions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			application_id bigint NOT NULL,
			organizer_user_id bigint NOT NULL REFERENCES users(id),
			outcome text NOT NULL CONSTRAINT selection_decisions_outcome_check CHECK (outcome IN ('selected', 'waitlisted', 'rejected')),
			reason text NOT NULL CONSTRAINT selection_decisions_reason_nonempty CHECK (btrim(reason) <> ''),
			waitlist_position integer CONSTRAINT selection_decisions_waitlist_pos_check CHECK (waitlist_position > 0),
			decided_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (event_id, application_id, id, outcome),
			FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
			CONSTRAINT selection_decisions_waitlist_consistency CHECK ((outcome = 'waitlisted') = (waitlist_position IS NOT NULL))
		);
		CREATE INDEX selection_decisions_latest_idx ON selection_decisions (application_id, decided_at DESC, id DESC);
		CREATE INDEX selection_decisions_event_idx ON selection_decisions (event_id, application_id, decided_at DESC, id DESC);
		CREATE INDEX selection_decisions_organizer_idx ON selection_decisions (event_id, organizer_user_id);
		CREATE TRIGGER selection_decisions_append_only BEFORE UPDATE OR DELETE ON selection_decisions
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER selection_decisions_no_truncate BEFORE TRUNCATE ON selection_decisions
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE github_profiles (
			application_id bigint PRIMARY KEY,
			event_id bigint NOT NULL,
			username text NOT NULL CONSTRAINT github_profiles_username_nonempty CHECK (btrim(username) <> ''),
			public_repos integer NOT NULL DEFAULT 0 CONSTRAINT github_profiles_repos_check CHECK (public_repos >= 0),
			followers integer NOT NULL DEFAULT 0 CONSTRAINT github_profiles_followers_check CHECK (followers >= 0),
			fetched_at timestamptz NOT NULL DEFAULT now(),
			status text NOT NULL CONSTRAINT github_profiles_status_check CHECK (status IN ('ok', 'unavailable', 'not_found')),
			FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id)
		);
		CREATE INDEX github_profiles_event_idx ON github_profiles (event_id, application_id);
	`)
	return err
}
