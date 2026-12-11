package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createJamJuriTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE judging_criteria (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			rubric_version integer NOT NULL CONSTRAINT judging_criteria_version_check CHECK (rubric_version > 0),
			criterion_key text NOT NULL,
			label text NOT NULL,
			min_score numeric(8,2) NOT NULL DEFAULT 0 CONSTRAINT judging_criteria_min_check CHECK (min_score >= 0 AND min_score <> 'NaN'::numeric),
			max_score numeric(8,2) NOT NULL CONSTRAINT judging_criteria_max_check CHECK (max_score > min_score AND max_score <> 'NaN'::numeric),
			weight numeric(5,2) NOT NULL CONSTRAINT judging_criteria_weight_check CHECK (weight > 0 AND weight <= 100),
			UNIQUE (event_id, rubric_version, criterion_key),
			UNIQUE (event_id, rubric_version, id, min_score, max_score)
		);
		CREATE TRIGGER judging_criteria_append_only BEFORE UPDATE OR DELETE ON judging_criteria
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER judging_criteria_no_truncate BEFORE TRUNCATE ON judging_criteria
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE judge_assignments (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_id bigint NOT NULL,
			judge_user_id bigint NOT NULL REFERENCES users(id),
			rubric_version integer NOT NULL CONSTRAINT judge_assignments_version_check CHECK (rubric_version > 0),
			assigned_at timestamptz NOT NULL,
			revoked_at timestamptz,
			UNIQUE (event_id, game_id, judge_user_id, rubric_version),
			FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id)
		);
		CREATE UNIQUE INDEX judge_assignments_active_idx
			ON judge_assignments (event_id, game_id, judge_user_id) WHERE revoked_at IS NULL;
		CREATE INDEX judge_assignments_judge_idx ON judge_assignments (judge_user_id, event_id);

		CREATE TABLE evaluations (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_id bigint NOT NULL,
			game_version_id bigint NOT NULL,
			requires_jury_submission boolean NOT NULL DEFAULT true
				CONSTRAINT evaluations_jury_submission_check CHECK (requires_jury_submission),
			judge_user_id bigint NOT NULL,
			rubric_version integer NOT NULL,
			criterion_id bigint NOT NULL,
			min_score numeric(8,2) NOT NULL,
			max_score numeric(8,2) NOT NULL,
			score numeric(8,2) NOT NULL CONSTRAINT evaluations_score_check CHECK (score BETWEEN min_score AND max_score),
			feedback text,
			status text NOT NULL DEFAULT 'draft' CONSTRAINT evaluations_status_check CHECK (status IN ('draft', 'approved')),
			created_at timestamptz NOT NULL,
			approved_at timestamptz,
			CONSTRAINT evaluations_judge_game_criterion_key UNIQUE (judge_user_id, game_id, criterion_id),
			FOREIGN KEY (event_id, game_id, judge_user_id, rubric_version)
				REFERENCES judge_assignments(event_id, game_id, judge_user_id, rubric_version),
			FOREIGN KEY (event_id, game_id, game_version_id, requires_jury_submission)
				REFERENCES game_versions(event_id, game_id, id, is_jury_submission),
			FOREIGN KEY (event_id, rubric_version, criterion_id, min_score, max_score)
				REFERENCES judging_criteria(event_id, rubric_version, id, min_score, max_score),
			CONSTRAINT evaluations_approved_at_check CHECK ((status = 'approved') = (approved_at IS NOT NULL))
		);
		CREATE INDEX evaluations_assignment_idx ON evaluations (event_id, game_id, judge_user_id, rubric_version);
		CREATE INDEX evaluations_version_idx ON evaluations (event_id, game_id, game_version_id, requires_jury_submission);
		CREATE INDEX evaluations_criterion_idx ON evaluations (event_id, rubric_version, criterion_id, min_score, max_score);
		CREATE TRIGGER evaluations_approved_guard BEFORE UPDATE OR DELETE ON evaluations
			FOR EACH ROW WHEN (OLD.status = 'approved') EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER evaluations_no_truncate BEFORE TRUNCATE ON evaluations
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE awards (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_id bigint NOT NULL,
			award_key text NOT NULL,
			title text NOT NULL,
			placement integer NOT NULL CONSTRAINT awards_placement_check CHECK (placement > 0),
			result_score numeric(12,4) CONSTRAINT awards_result_score_check CHECK (result_score >= 0),
			awarded_at timestamptz NOT NULL,
			UNIQUE (event_id, award_key, game_id),
			UNIQUE (event_id, award_key, placement),
			FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id)
		);
		CREATE INDEX awards_game_idx ON awards (event_id, game_id);

		CREATE TABLE jam_result_snapshots (
			event_id bigint PRIMARY KEY REFERENCES events(id),
			rubric_version integer NOT NULL CONSTRAINT jam_results_version_check CHECK (rubric_version >= 0),
			ranking jsonb NOT NULL CONSTRAINT jam_results_ranking_check CHECK (jsonb_typeof(ranking) = 'array'),
			calculated_at timestamptz NOT NULL
		);

		CREATE TABLE public_votes (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			game_id bigint NOT NULL,
			voter_user_id bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			CONSTRAINT public_votes_event_voter_key UNIQUE (event_id, voter_user_id),
			FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id)
		);
		CREATE INDEX public_votes_game_idx ON public_votes (event_id, game_id);
		CREATE INDEX public_votes_voter_idx ON public_votes (voter_user_id);
		CREATE TRIGGER public_votes_append_only BEFORE UPDATE OR DELETE ON public_votes
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER public_votes_no_truncate BEFORE TRUNCATE ON public_votes
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_kind_check,
			DROP CONSTRAINT mail_deliveries_target_check;
		ALTER TABLE mail_deliveries
			ADD CONSTRAINT mail_deliveries_kind_check
				CHECK (kind IN ('invitation', 'reminder', 'program_degisikligi', 'devamsizlik_uyarisi', 'juri_hatirlatma')),
			ADD CONSTRAINT mail_deliveries_target_check CHECK (
				(kind IN ('invitation', 'reminder') AND invitation_id IS NOT NULL AND training_id IS NULL)
				OR (kind = 'program_degisikligi' AND invitation_id IS NULL AND training_id IS NOT NULL AND schedule_version IS NOT NULL)
				OR (kind IN ('devamsizlik_uyarisi', 'juri_hatirlatma') AND invitation_id IS NULL AND training_id IS NULL AND schedule_version IS NULL)
			);
		CREATE UNIQUE INDEX mail_deliveries_jury_reminder_unique ON mail_deliveries (event_id, recipient_user_id)
			WHERE kind = 'juri_hatirlatma';
	`)
	return err
}
