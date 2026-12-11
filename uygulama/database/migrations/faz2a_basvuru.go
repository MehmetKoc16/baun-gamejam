package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBasvuruTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE OR REPLACE FUNCTION reject_history_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Geçmiş kayıt değiştirilemez';
		END;
		$$;

		CREATE TABLE faculties (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			name text NOT NULL UNIQUE CONSTRAINT faculties_name_nonempty CHECK (btrim(name) <> ''),
			is_active boolean NOT NULL DEFAULT true
		);

		CREATE TABLE departments (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			faculty_id bigint NOT NULL REFERENCES faculties(id),
			name text NOT NULL CONSTRAINT departments_name_nonempty CHECK (btrim(name) <> ''),
			is_active boolean NOT NULL DEFAULT true,
			UNIQUE (faculty_id, name),
			UNIQUE (faculty_id, id)
		);

		CREATE TABLE students (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id bigint UNIQUE REFERENCES users(id),
			student_number text UNIQUE CONSTRAINT students_number_format CHECK (student_number IS NULL OR (student_number = btrim(student_number) AND student_number <> '')),
			university_email text NOT NULL UNIQUE CONSTRAINT students_email_format CHECK (university_email = lower(btrim(university_email)) AND university_email <> ''),
			email_verified_at timestamptz
		);

		CREATE TABLE files (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			owner_user_id bigint REFERENCES users(id),
			owner_student_id bigint REFERENCES students(id),
			storage_key text NOT NULL UNIQUE CONSTRAINT files_storage_key_nonempty CHECK (btrim(storage_key) <> ''),
			visibility text NOT NULL CONSTRAINT files_visibility_check CHECK (visibility IN ('private', 'public')),
			mime_type text NOT NULL CONSTRAINT files_mime_nonempty CHECK (btrim(mime_type) <> ''),
			size_bytes bigint NOT NULL CONSTRAINT files_size_positive CHECK (size_bytes > 0),
			sha256 bytea NOT NULL CONSTRAINT files_sha256_len CHECK (octet_length(sha256) = 32),
			created_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (event_id, id),
			UNIQUE (event_id, id, visibility, mime_type, size_bytes)
		);
		CREATE INDEX files_owner_user_idx ON files (owner_user_id) WHERE owner_user_id IS NOT NULL;
		CREATE INDEX files_owner_student_idx ON files (owner_student_id) WHERE owner_student_id IS NOT NULL;
		CREATE INDEX files_visibility_idx ON files (event_id, visibility);

		CREATE FUNCTION guard_file_identity() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF ROW(NEW.id, NEW.event_id, NEW.storage_key, NEW.mime_type, NEW.size_bytes, NEW.sha256)
				IS DISTINCT FROM ROW(OLD.id, OLD.event_id, OLD.storage_key, OLD.mime_type, OLD.size_bytes, OLD.sha256) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Dosya içeriğinin kimliği değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER files_identity_guard BEFORE UPDATE ON files
			FOR EACH ROW EXECUTE FUNCTION guard_file_identity();

		CREATE TABLE application_form_versions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			version_no integer NOT NULL CONSTRAINT application_form_versions_no_check CHECK (version_no > 0),
			created_at timestamptz NOT NULL DEFAULT now(),
			UNIQUE (event_id, version_no),
			UNIQUE (event_id, id)
		);
		CREATE TRIGGER application_form_versions_append_only BEFORE UPDATE OR DELETE ON application_form_versions
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER application_form_versions_no_truncate BEFORE TRUNCATE ON application_form_versions
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE application_form_fields (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			form_version_id bigint NOT NULL REFERENCES application_form_versions(id),
			field_key text NOT NULL CONSTRAINT application_form_fields_key_nonempty CHECK (btrim(field_key) <> ''),
			label text NOT NULL CONSTRAINT application_form_fields_label_nonempty CHECK (btrim(label) <> ''),
			field_type text NOT NULL CONSTRAINT application_form_fields_type_check CHECK (field_type IN ('text', 'number', 'boolean', 'choice', 'multi_choice', 'url')),
			is_required boolean NOT NULL DEFAULT false,
			sort_order integer NOT NULL CONSTRAINT application_form_fields_order_check CHECK (sort_order >= 0),
			options jsonb NOT NULL DEFAULT '{}' CONSTRAINT application_form_fields_options_obj CHECK (jsonb_typeof(options) = 'object'),
			UNIQUE (form_version_id, field_key),
			UNIQUE (form_version_id, id)
		);
		CREATE TRIGGER application_form_fields_append_only BEFORE UPDATE OR DELETE ON application_form_fields
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER application_form_fields_no_truncate BEFORE TRUNCATE ON application_form_fields
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE applications (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			student_id bigint NOT NULL REFERENCES students(id),
			form_version_id bigint NOT NULL,
			category text NOT NULL,
			status text NOT NULL DEFAULT 'draft' CONSTRAINT applications_status_check CHECK (status IN ('draft', 'submitted', 'withdrawn')),
			created_at timestamptz NOT NULL DEFAULT now(),
			updated_at timestamptz NOT NULL DEFAULT now(),
			submitted_at timestamptz,
			CONSTRAINT applications_event_student_key UNIQUE (event_id, student_id),
			UNIQUE (event_id, id),
			UNIQUE (id, form_version_id),
			UNIQUE (event_id, id, category),
			FOREIGN KEY (event_id, form_version_id) REFERENCES application_form_versions(event_id, id),
			FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
			CONSTRAINT applications_submitted_at_check CHECK (status <> 'submitted' OR submitted_at IS NOT NULL)
		);
		CREATE INDEX applications_student_idx ON applications (student_id, event_id);
		CREATE INDEX applications_event_status_idx ON applications (event_id, status, category);
		CREATE INDEX applications_form_version_idx ON applications (event_id, form_version_id);
		CREATE INDEX applications_quota_idx ON applications (event_id, category);

		CREATE TABLE application_private_details (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			application_id bigint NOT NULL UNIQUE,
			full_name text NOT NULL CONSTRAINT application_private_details_name_nonempty CHECK (btrim(full_name) <> ''),
			phone text NOT NULL CONSTRAINT application_private_details_phone_nonempty CHECK (btrim(phone) <> ''),
			university_email text NOT NULL CONSTRAINT application_private_details_email_format CHECK (university_email = lower(btrim(university_email)) AND university_email <> ''),
			student_number text NOT NULL CONSTRAINT application_private_details_number_nonempty CHECK (btrim(student_number) <> ''),
			faculty_id bigint NOT NULL REFERENCES faculties(id),
			department_id bigint NOT NULL,
			faculty_name text NOT NULL,
			department_name text NOT NULL,
			class_year smallint NOT NULL CONSTRAINT application_private_details_class_year_check CHECK (class_year BETWEEN 1 AND 6),
			grade_average numeric(3,2) NOT NULL CONSTRAINT application_private_details_gpa_check CHECK (grade_average BETWEEN 0 AND 4),
			transcript_file_id bigint NOT NULL,
			transcript_visibility text NOT NULL DEFAULT 'private' CONSTRAINT application_private_details_visibility_check CHECK (transcript_visibility = 'private'),
			transcript_mime text NOT NULL DEFAULT 'application/pdf' CONSTRAINT application_private_details_mime_check CHECK (transcript_mime = 'application/pdf'),
			transcript_size_bytes bigint NOT NULL CONSTRAINT application_private_details_size_check CHECK (transcript_size_bytes BETWEEN 1 AND 10485760),
			FOREIGN KEY (event_id, application_id) REFERENCES applications(event_id, id),
			FOREIGN KEY (faculty_id, department_id) REFERENCES departments(faculty_id, id),
			FOREIGN KEY (event_id, transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes)
				REFERENCES files(event_id, id, visibility, mime_type, size_bytes)
		);
		CREATE INDEX application_private_details_department_idx ON application_private_details (faculty_id, department_id);
		CREATE INDEX application_private_details_transcript_idx ON application_private_details
			(event_id, transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes);

		CREATE TABLE application_answers (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			application_id bigint NOT NULL,
			form_version_id bigint NOT NULL,
			field_id bigint NOT NULL,
			value jsonb NOT NULL CONSTRAINT application_answers_value_nonnull CHECK (jsonb_typeof(value) <> 'null'),
			UNIQUE (application_id, field_id),
			FOREIGN KEY (application_id, form_version_id) REFERENCES applications(id, form_version_id),
			FOREIGN KEY (form_version_id, field_id) REFERENCES application_form_fields(form_version_id, id)
		);
		CREATE INDEX application_answers_application_idx ON application_answers (application_id, form_version_id);
		CREATE INDEX application_answers_field_idx ON application_answers (form_version_id, field_id);

		CREATE TABLE applicant_access_tokens (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			university_email text NOT NULL CONSTRAINT applicant_access_tokens_email_format CHECK (university_email = lower(btrim(university_email)) AND university_email <> ''),
			token_digest bytea NOT NULL UNIQUE CONSTRAINT applicant_access_tokens_digest_len CHECK (octet_length(token_digest) = 32),
			created_at timestamptz NOT NULL,
			expires_at timestamptz NOT NULL CONSTRAINT applicant_access_tokens_expires_check CHECK (expires_at > created_at),
			used_at timestamptz CONSTRAINT applicant_access_tokens_used_check CHECK (used_at >= created_at AND used_at < expires_at)
		);
		CREATE INDEX applicant_access_tokens_pending_idx ON applicant_access_tokens (event_id, university_email, expires_at)
			WHERE used_at IS NULL;

		CREATE FUNCTION guard_applicant_token_change() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'UPDATE' AND OLD.used_at IS NULL
				AND NEW.id = OLD.id AND NEW.event_id = OLD.event_id
				AND NEW.university_email = OLD.university_email AND NEW.token_digest = OLD.token_digest
				AND NEW.created_at = OLD.created_at AND NEW.expires_at = OLD.expires_at
				AND NEW.used_at IS NOT NULL THEN
				RETURN NEW;
			END IF;
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Başvuru doğrulama bağlantısı değiştirilemez';
		END;
		$$;
		CREATE TRIGGER applicant_access_tokens_immutable BEFORE UPDATE OR DELETE ON applicant_access_tokens
			FOR EACH ROW EXECUTE FUNCTION guard_applicant_token_change();
		CREATE TRIGGER applicant_access_tokens_no_truncate BEFORE TRUNCATE ON applicant_access_tokens
			FOR EACH STATEMENT EXECUTE FUNCTION guard_applicant_token_change();
	`)
	return err
}
