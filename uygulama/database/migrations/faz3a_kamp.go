package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createKampTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE trainings (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			title text NOT NULL CONSTRAINT trainings_title_nonempty CHECK (btrim(title) <> ''),
			description text,
			location text,
			starts_at timestamptz NOT NULL,
			ends_at timestamptz NOT NULL CONSTRAINT trainings_time_order_check CHECK (ends_at > starts_at),
			planned_minutes integer NOT NULL CONSTRAINT trainings_planned_minutes_check CHECK (planned_minutes > 0),
			status text NOT NULL DEFAULT 'scheduled'
				CONSTRAINT trainings_status_check CHECK (status IN ('scheduled', 'completed', 'cancelled')),
			schedule_version integer NOT NULL DEFAULT 1
				CONSTRAINT trainings_schedule_version_check CHECK (schedule_version > 0),
			UNIQUE (event_id, id)
		);
		CREATE INDEX trainings_schedule_idx ON trainings (event_id, status, starts_at);

		CREATE TABLE training_instructors (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			training_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			role text NOT NULL CONSTRAINT training_instructors_role_check CHECK (role IN ('instructor', 'assistant_instructor')),
			CONSTRAINT training_instructors_training_user_key UNIQUE (training_id, user_id),
			UNIQUE (event_id, id, user_id, role),
			FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
		);
		CREATE INDEX training_instructors_member_idx ON training_instructors (event_id, user_id, role);
		CREATE INDEX training_instructors_training_idx ON training_instructors (event_id, training_id);

		CREATE TABLE training_materials (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			training_id bigint NOT NULL,
			file_id bigint,
			external_url text,
			title text NOT NULL CONSTRAINT training_materials_title_nonempty CHECK (btrim(title) <> ''),
			kind text NOT NULL
				CONSTRAINT training_materials_kind_check CHECK (kind IN ('note', 'slides', 'pdf', 'source', 'video', 'link')),
			visibility text NOT NULL DEFAULT 'participants'
				CONSTRAINT training_materials_visibility_check CHECK (visibility IN ('participants', 'staff')),
			original_filename text,
			uploaded_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL DEFAULT now(),
			FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
			FOREIGN KEY (event_id, file_id) REFERENCES files(event_id, id),
			CONSTRAINT training_materials_target_check CHECK (num_nonnulls(file_id, external_url) = 1),
			CONSTRAINT training_materials_kind_target_check CHECK (
				(kind IN ('note', 'slides', 'pdf', 'source') AND file_id IS NOT NULL AND external_url IS NULL)
				OR (kind IN ('video', 'link') AND external_url IS NOT NULL AND file_id IS NULL)
			)
		);
		CREATE INDEX training_materials_training_idx ON training_materials (event_id, training_id);
		CREATE INDEX training_materials_file_idx ON training_materials (event_id, file_id) WHERE file_id IS NOT NULL;

		CREATE TABLE training_questions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			training_id bigint NOT NULL,
			author_user_id bigint NOT NULL REFERENCES users(id),
			body text NOT NULL CONSTRAINT training_questions_body_nonempty CHECK (btrim(body) <> ''),
			created_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
		);
		CREATE INDEX training_questions_training_idx ON training_questions (event_id, training_id, created_at);
		CREATE INDEX training_questions_author_idx ON training_questions (author_user_id);

		CREATE TABLE training_answers (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			question_id bigint NOT NULL,
			author_user_id bigint NOT NULL REFERENCES users(id),
			body text NOT NULL CONSTRAINT training_answers_body_nonempty CHECK (btrim(body) <> ''),
			created_at timestamptz NOT NULL DEFAULT now(),
			FOREIGN KEY (event_id, question_id) REFERENCES training_questions(event_id, id)
		);
		CREATE INDEX training_answers_question_idx ON training_answers (event_id, question_id, created_at);
		CREATE INDEX training_answers_author_idx ON training_answers (author_user_id);

		CREATE TABLE training_feedback (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			training_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			rating smallint NOT NULL CONSTRAINT training_feedback_rating_check CHECK (rating BETWEEN 1 AND 5),
			comment_body text,
			created_at timestamptz NOT NULL DEFAULT now(),
			CONSTRAINT training_feedback_training_user_key UNIQUE (training_id, user_id),
			FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id)
		);
		CREATE INDEX training_feedback_training_idx ON training_feedback (event_id, training_id);
		CREATE INDEX training_feedback_user_idx ON training_feedback (event_id, user_id);

		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_kind_check;
		ALTER TABLE mail_deliveries
			ADD COLUMN training_id bigint,
			ADD COLUMN schedule_version integer
				CONSTRAINT mail_deliveries_schedule_version_check CHECK (schedule_version IS NULL OR schedule_version > 0),
			ADD CONSTRAINT mail_deliveries_kind_check CHECK (kind IN ('invitation', 'reminder', 'program_degisikligi')),
			ADD CONSTRAINT mail_deliveries_training_fk FOREIGN KEY (event_id, training_id) REFERENCES trainings(event_id, id),
			ADD CONSTRAINT mail_deliveries_target_check CHECK (
				(kind IN ('invitation', 'reminder') AND invitation_id IS NOT NULL AND training_id IS NULL)
				OR (kind = 'program_degisikligi' AND invitation_id IS NULL AND training_id IS NOT NULL AND schedule_version IS NOT NULL)
			);
		CREATE UNIQUE INDEX mail_deliveries_schedule_change_unique
			ON mail_deliveries (training_id, schedule_version, recipient_user_id, kind)
			WHERE training_id IS NOT NULL;
		CREATE INDEX mail_deliveries_training_idx
			ON mail_deliveries (event_id, training_id)
			WHERE training_id IS NOT NULL;
	`)
	return err
}
