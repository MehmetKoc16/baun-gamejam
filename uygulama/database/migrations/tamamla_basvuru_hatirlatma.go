package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000023_add_application_reminder",
		Run:  addApplicationReminder,
	})
}

func addApplicationReminder(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		ALTER TABLE mail_deliveries
			DROP CONSTRAINT mail_deliveries_kind_check,
			DROP CONSTRAINT mail_deliveries_target_check,
			ALTER COLUMN recipient_user_id DROP NOT NULL,
			ADD COLUMN recipient_student_id bigint REFERENCES students(id),
			ADD CONSTRAINT mail_deliveries_kind_check CHECK (kind IN ('invitation', 'reminder', 'program_degisikligi',
				'devamsizlik_uyarisi', 'juri_hatirlatma', 'duyuru', 'hatirlatma_egitim', 'hatirlatma_teslim', 'hatirlatma_basvuru')),
			ADD CONSTRAINT mail_deliveries_recipient_check CHECK (
				(kind = 'hatirlatma_basvuru' AND recipient_student_id IS NOT NULL AND recipient_user_id IS NULL)
				OR (kind <> 'hatirlatma_basvuru' AND recipient_student_id IS NULL AND recipient_user_id IS NOT NULL)
			),
			ADD CONSTRAINT mail_deliveries_target_check CHECK (
				(kind IN ('invitation', 'reminder') AND invitation_id IS NOT NULL AND training_id IS NULL AND announcement_id IS NULL)
				OR (kind IN ('program_degisikligi', 'hatirlatma_egitim') AND invitation_id IS NULL AND training_id IS NOT NULL
					AND schedule_version IS NOT NULL AND announcement_id IS NULL)
				OR (kind IN ('devamsizlik_uyarisi', 'juri_hatirlatma', 'hatirlatma_teslim', 'hatirlatma_basvuru') AND invitation_id IS NULL
					AND training_id IS NULL AND schedule_version IS NULL AND announcement_id IS NULL)
				OR (kind = 'duyuru' AND announcement_id IS NOT NULL AND invitation_id IS NULL AND training_id IS NULL
					AND schedule_version IS NULL)
			);
		CREATE UNIQUE INDEX mail_deliveries_application_reminder_unique
			ON mail_deliveries (event_id, recipient_student_id) WHERE kind = 'hatirlatma_basvuru';
		CREATE INDEX mail_deliveries_recipient_student_idx
			ON mail_deliveries (recipient_student_id) WHERE recipient_student_id IS NOT NULL;
		CREATE INDEX applicant_access_tokens_used_idx
			ON applicant_access_tokens (event_id, university_email) WHERE used_at IS NOT NULL;

		ALTER TABLE mail_templates
			DROP CONSTRAINT mail_templates_kind_check,
			ADD CONSTRAINT mail_templates_kind_check CHECK (kind IN ('program_degisikligi', 'devamsizlik_uyarisi',
				'juri_hatirlatma', 'duyuru', 'hatirlatma_egitim', 'hatirlatma_teslim', 'hatirlatma_basvuru'));

		ALTER TABLE event_settings ADD CONSTRAINT event_settings_application_reminder_hours_check CHECK (
			setting_key <> 'hatirlatma_saatleri' OR value -> 'basvuru' IS NULL OR (
				jsonb_typeof(value -> 'basvuru') = 'number'
				AND value ->> 'basvuru' ~ '^[0-9]+$'
				AND value -> 'basvuru' <= '168'::jsonb
			)
		);
	`)
	return err
}
