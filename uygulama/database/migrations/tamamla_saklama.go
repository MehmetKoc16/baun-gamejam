package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000026_add_personal_data_retention",
		Run:  addPersonalDataRetention,
	})
}

func addPersonalDataRetention(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		ALTER TABLE application_private_details
			ALTER COLUMN full_name DROP NOT NULL,
			ALTER COLUMN phone DROP NOT NULL,
			ALTER COLUMN university_email DROP NOT NULL,
			ALTER COLUMN student_number DROP NOT NULL,
			ALTER COLUMN grade_average DROP NOT NULL,
			ALTER COLUMN transcript_file_id DROP NOT NULL,
			ALTER COLUMN transcript_visibility DROP NOT NULL,
			ALTER COLUMN transcript_mime DROP NOT NULL,
			ALTER COLUMN transcript_size_bytes DROP NOT NULL,
			ADD COLUMN purged_at timestamptz,
			ADD CONSTRAINT application_private_details_purged_check CHECK (
				CASE WHEN purged_at IS NULL THEN
					num_nulls(full_name, phone, university_email, student_number, grade_average,
						transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes) = 0
				ELSE
					num_nonnulls(full_name, phone, university_email, student_number, grade_average,
						transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes) = 0
				END
			);

		-- Veritabanından silinen dosyanın diskten de silineceği unutulmasın diye kalıcı kuyruk.
		CREATE TABLE file_deletions (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			storage_key text NOT NULL UNIQUE CONSTRAINT file_deletions_storage_key_nonempty CHECK (btrim(storage_key) <> ''),
			created_at timestamptz NOT NULL,
			attempts integer NOT NULL DEFAULT 0 CONSTRAINT file_deletions_attempts_check CHECK (attempts >= 0),
			last_error text,
			next_attempt_at timestamptz
		);

		ALTER TABLE event_settings ADD CONSTRAINT event_settings_data_retention_check CHECK (
			setting_key <> 'kisisel_veri_saklama_gun' OR (
				jsonb_typeof(value) = 'number'
				AND value #>> '{}' ~ '^[0-9]+$'
				AND value >= '1'::jsonb AND value <= '3650'::jsonb
			)
		);
	`)
	return err
}
