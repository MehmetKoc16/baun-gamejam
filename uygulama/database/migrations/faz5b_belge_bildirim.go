package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createBelgeBildirimTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		-- Sertifika şablonları sürümlüdür: düzenleme yeni sürüm ekler, düzenlenmiş
		-- belgeler kendi anlık görüntüsünü taşıdığı için eski sürümler değişmez.
		CREATE TABLE certificate_templates (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			kind text NOT NULL
				CONSTRAINT certificate_templates_kind_check CHECK (kind IN ('katilim', 'egitmen', 'yardimci_egitmen', 'juri', 'odul')),
			version_no integer NOT NULL
				CONSTRAINT certificate_templates_version_check CHECK (version_no > 0),
			title text NOT NULL
				CONSTRAINT certificate_templates_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 120),
			body text NOT NULL
				CONSTRAINT certificate_templates_body_check CHECK (btrim(body) <> '' AND char_length(body) <= 1200),
			signer_name text NOT NULL
				CONSTRAINT certificate_templates_signer_check CHECK (btrim(signer_name) <> '' AND char_length(signer_name) <= 120),
			signer_title text NOT NULL DEFAULT ''
				CONSTRAINT certificate_templates_signer_title_check CHECK (char_length(signer_title) <= 120),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, kind, version_no),
			UNIQUE (event_id, id)
		);
		CREATE TRIGGER certificate_templates_append_only BEFORE UPDATE OR DELETE ON certificate_templates
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER certificate_templates_no_truncate BEFORE TRUNCATE ON certificate_templates
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE certificate_batches (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			kind text NOT NULL
				CONSTRAINT certificate_batches_kind_check CHECK (kind IN ('katilim', 'egitmen', 'yardimci_egitmen', 'juri', 'odul')),
			requested_by bigint NOT NULL REFERENCES users(id),
			requested_at timestamptz NOT NULL,
			status text NOT NULL DEFAULT 'queued'
				CONSTRAINT certificate_batches_status_check CHECK (status IN ('queued', 'completed', 'failed')),
			issued_count integer NOT NULL DEFAULT 0
				CONSTRAINT certificate_batches_issued_check CHECK (issued_count >= 0),
			skipped_count integer NOT NULL DEFAULT 0
				CONSTRAINT certificate_batches_skipped_check CHECK (skipped_count >= 0),
			finished_at timestamptz,
			last_error text
				CONSTRAINT certificate_batches_error_len CHECK (last_error IS NULL OR char_length(last_error) <= 200),
			UNIQUE (event_id, id),
			CONSTRAINT certificate_batches_finished_check CHECK ((status = 'queued') = (finished_at IS NULL))
		);
		-- Aynı etkinlik ve belge türü için aynı anda tek bekleyen üretim işi olur.
		CREATE UNIQUE INDEX certificate_batches_queued_unique ON certificate_batches (event_id, kind) WHERE status = 'queued';

		CREATE TABLE certificates (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			batch_id bigint NOT NULL,
			template_id bigint,
			template_version integer NOT NULL
				CONSTRAINT certificates_template_version_check CHECK (template_version >= 0),
			kind text NOT NULL
				CONSTRAINT certificates_kind_check CHECK (kind IN ('katilim', 'egitmen', 'yardimci_egitmen', 'juri', 'odul')),
			award_key text NOT NULL DEFAULT '',
			recipient_user_id bigint NOT NULL REFERENCES users(id),
			certificate_no text NOT NULL UNIQUE
				CONSTRAINT certificates_no_format CHECK (certificate_no ~ '^BGJ(-[0-9A-HJKMNP-TV-Z]{4}){5}$'),
			recipient_name text NOT NULL
				CONSTRAINT certificates_recipient_name_check CHECK (btrim(recipient_name) <> '' AND char_length(recipient_name) <= 150),
			event_name text NOT NULL,
			event_year integer NOT NULL,
			title text NOT NULL,
			body text NOT NULL,
			achievement text NOT NULL DEFAULT ''
				CONSTRAINT certificates_achievement_len CHECK (char_length(achievement) <= 300),
			signer_name text NOT NULL,
			signer_title text NOT NULL,
			attendance_rate numeric(5,2)
				CONSTRAINT certificates_attendance_check CHECK (attendance_rate BETWEEN 0 AND 100),
			issued_by bigint NOT NULL REFERENCES users(id),
			issued_at timestamptz NOT NULL,
			revoked_at timestamptz,
			revoked_by bigint REFERENCES users(id),
			revoke_reason text,
			UNIQUE (event_id, id),
			-- Kişi başına tür (ödülde ödül anahtarı) başına tek belge; iptal edilen belge
			-- yeniden üretimde sessizce geri gelmez.
			CONSTRAINT certificates_recipient_unique UNIQUE (event_id, kind, recipient_user_id, award_key),
			FOREIGN KEY (event_id, batch_id) REFERENCES certificate_batches(event_id, id),
			FOREIGN KEY (event_id, template_id) REFERENCES certificate_templates(event_id, id),
			CONSTRAINT certificates_award_key_check CHECK ((kind = 'odul') = (award_key <> '')),
			CONSTRAINT certificates_template_check CHECK ((template_id IS NULL) = (template_version = 0)),
			CONSTRAINT certificates_revoked_check CHECK ((revoked_at IS NULL) = (revoked_by IS NULL)
				AND (revoked_at IS NULL) = (revoke_reason IS NULL)
				AND (revoke_reason IS NULL OR (btrim(revoke_reason) <> '' AND char_length(revoke_reason) <= 500)))
		);
		CREATE INDEX certificates_recipient_idx ON certificates (recipient_user_id, issued_at DESC);
		CREATE INDEX certificates_event_idx ON certificates (event_id, kind, id);

		-- Belge yalnız yayındaki etkinlikte ve türüne uyan aktif rol sahibine düzenlenir;
		-- düzenlendikten sonra içeriği değişmez, silinmez, yalnız bir kez gerekçeyle iptal edilir.
		CREATE FUNCTION guard_certificate() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			event_status text;
			required_role text;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				SELECT status INTO event_status FROM events WHERE id = NEW.event_id FOR SHARE;
				IF event_status IS DISTINCT FROM 'published' THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Sertifika yalnız yayındaki etkinlikte düzenlenebilir';
				END IF;
				required_role := CASE NEW.kind WHEN 'egitmen' THEN 'instructor' WHEN 'yardimci_egitmen' THEN 'assistant_instructor'
					WHEN 'juri' THEN 'judge' ELSE 'participant' END;
				IF NOT EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
					WHERE m.event_id = NEW.event_id AND m.user_id = NEW.recipient_user_id AND m.role = required_role
						AND m.revoked_at IS NULL AND u.is_active) THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Sertifika alıcısı türe uygun aktif rol sahibi olmalı';
				END IF;
				IF NEW.revoked_at IS NOT NULL THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yeni sertifika iptal edilmiş başlayamaz';
				END IF;
				RETURN NEW;
			END IF;
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Sertifika silinemez; gerekçeyle iptal edilir';
			END IF;
			IF OLD.revoked_at IS NOT NULL THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'İptal edilmiş sertifika değiştirilemez';
			END IF;
			IF NEW.revoked_at IS NULL
				OR (to_jsonb(NEW) - ARRAY['revoked_at', 'revoked_by', 'revoke_reason'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['revoked_at', 'revoked_by', 'revoke_reason']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Sertifika içeriği değiştirilemez; yalnız iptal edilebilir';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER certificates_guard BEFORE INSERT OR UPDATE OR DELETE ON certificates
			FOR EACH ROW EXECUTE FUNCTION guard_certificate();
		CREATE TRIGGER certificates_no_truncate BEFORE TRUNCATE ON certificates
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		-- Belge geçmişi uygulamaya bırakılmaz: düzenleme ve iptali trigger yazar.
		CREATE TABLE certificate_events (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			certificate_id bigint NOT NULL,
			action text NOT NULL
				CONSTRAINT certificate_events_action_check CHECK (action IN ('duzenlendi', 'iptal_edildi')),
			actor_user_id bigint NOT NULL REFERENCES users(id),
			reason text,
			occurred_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, certificate_id) REFERENCES certificates(event_id, id)
		);
		CREATE INDEX certificate_events_certificate_idx ON certificate_events (event_id, certificate_id, id);
		CREATE TRIGGER certificate_events_append_only BEFORE UPDATE OR DELETE ON certificate_events
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER certificate_events_no_truncate BEFORE TRUNCATE ON certificate_events
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE FUNCTION log_certificate_event() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'INSERT' THEN
				INSERT INTO certificate_events (event_id, certificate_id, action, actor_user_id, reason, occurred_at)
				VALUES (NEW.event_id, NEW.id, 'duzenlendi', NEW.issued_by, NULL, NEW.issued_at);
			ELSE
				INSERT INTO certificate_events (event_id, certificate_id, action, actor_user_id, reason, occurred_at)
				VALUES (NEW.event_id, NEW.id, 'iptal_edildi', NEW.revoked_by, NEW.revoke_reason, NEW.revoked_at);
			END IF;
			RETURN NULL;
		END;
		$$;
		CREATE TRIGGER certificates_history AFTER INSERT OR UPDATE ON certificates
			FOR EACH ROW EXECUTE FUNCTION log_certificate_event();

		CREATE TABLE announcements (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			author_user_id bigint NOT NULL REFERENCES users(id),
			title text NOT NULL
				CONSTRAINT announcements_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 150),
			body text NOT NULL
				CONSTRAINT announcements_body_check CHECK (btrim(body) <> '' AND char_length(body) <= 5000),
			target_roles text[] NOT NULL
				CONSTRAINT announcements_roles_check CHECK (cardinality(target_roles) BETWEEN 1 AND 5
					AND target_roles <@ ARRAY['organizer', 'instructor', 'assistant_instructor', 'judge', 'participant']::text[]),
			send_email boolean NOT NULL DEFAULT false,
			publish_at timestamptz NOT NULL,
			published_at timestamptz,
			recipient_count integer
				CONSTRAINT announcements_recipient_count_check CHECK (recipient_count >= 0),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, id),
			CONSTRAINT announcements_published_check CHECK ((published_at IS NULL) = (recipient_count IS NULL))
		);
		CREATE INDEX announcements_due_idx ON announcements (publish_at, id) WHERE published_at IS NULL;
		CREATE INDEX announcements_event_idx ON announcements (event_id, id DESC);

		-- Duyuru yalnız yayındaki etkinlikte oluşturulur; içeriği değişmez, silinmez ve
		-- yalnız bir kez yayınlandı olarak işaretlenir.
		CREATE FUNCTION guard_announcement() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			event_status text;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				SELECT status INTO event_status FROM events WHERE id = NEW.event_id FOR SHARE;
				IF event_status IS DISTINCT FROM 'published' OR NEW.published_at IS NOT NULL THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Duyuru yalnız yayındaki etkinlikte, yayınlanmamış olarak oluşturulur';
				END IF;
				RETURN NEW;
			END IF;
			IF TG_OP = 'DELETE' OR OLD.published_at IS NOT NULL OR NEW.published_at IS NULL
				OR (to_jsonb(NEW) - ARRAY['published_at', 'recipient_count'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['published_at', 'recipient_count']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Duyuru değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER announcements_guard BEFORE INSERT OR UPDATE OR DELETE ON announcements
			FOR EACH ROW EXECUTE FUNCTION guard_announcement();
		CREATE TRIGGER announcements_no_truncate BEFORE TRUNCATE ON announcements
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE notifications (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id bigint NOT NULL REFERENCES users(id),
			event_id bigint REFERENCES events(id),
			kind text NOT NULL
				CONSTRAINT notifications_kind_check CHECK (kind IN ('duyuru', 'sertifika', 'hatirlatma')),
			title text NOT NULL
				CONSTRAINT notifications_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 200),
			body text NOT NULL DEFAULT ''
				CONSTRAINT notifications_body_len CHECK (char_length(body) <= 5000),
			-- Yalnız site içi göreli yol; "//alan" veya şema içeren adres açık yönlendirmeye dönüşmez.
			link text
				CONSTRAINT notifications_link_check CHECK (link IS NULL OR (link ~ '^/[A-Za-z0-9]' AND char_length(link) <= 300)),
			dedupe_key text NOT NULL
				CONSTRAINT notifications_dedupe_check CHECK (btrim(dedupe_key) <> '' AND char_length(dedupe_key) <= 120),
			announcement_id bigint,
			created_at timestamptz NOT NULL,
			read_at timestamptz,
			CONSTRAINT notifications_dedupe_unique UNIQUE (user_id, dedupe_key),
			FOREIGN KEY (event_id, announcement_id) REFERENCES announcements(event_id, id),
			CONSTRAINT notifications_announcement_check CHECK (announcement_id IS NULL OR kind = 'duyuru')
		);
		CREATE INDEX notifications_user_idx ON notifications (user_id, id DESC);
		CREATE INDEX notifications_unread_idx ON notifications (user_id) WHERE read_at IS NULL;
		CREATE INDEX notifications_announcement_idx ON notifications (event_id, announcement_id) WHERE announcement_id IS NOT NULL;

		-- Bildirimin yalnız okunma zamanı bir kez yazılabilir.
		CREATE FUNCTION guard_notification() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' OR OLD.read_at IS NOT NULL OR NEW.read_at IS NULL
				OR (to_jsonb(NEW) - 'read_at') IS DISTINCT FROM (to_jsonb(OLD) - 'read_at') THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Bildirim değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER notifications_guard BEFORE UPDATE OR DELETE ON notifications
			FOR EACH ROW EXECUTE FUNCTION guard_notification();

		-- Şablonlar sürümlüdür; konu ve gövdesi NULL olan sürüm varsayılana dönüşü belirtir.
		CREATE TABLE mail_templates (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			kind text NOT NULL
				CONSTRAINT mail_templates_kind_check CHECK (kind IN ('program_degisikligi', 'devamsizlik_uyarisi',
					'juri_hatirlatma', 'duyuru', 'hatirlatma_egitim', 'hatirlatma_teslim')),
			version_no integer NOT NULL
				CONSTRAINT mail_templates_version_check CHECK (version_no > 0),
			subject text
				CONSTRAINT mail_templates_subject_check CHECK (subject IS NULL
					OR (btrim(subject) <> '' AND char_length(subject) <= 200 AND subject !~ '[\r\n]')),
			body text
				CONSTRAINT mail_templates_body_check CHECK (body IS NULL OR (btrim(body) <> '' AND char_length(body) <= 5000)),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, kind, version_no),
			CONSTRAINT mail_templates_default_check CHECK ((subject IS NULL) = (body IS NULL))
		);
		CREATE TRIGGER mail_templates_append_only BEFORE UPDATE OR DELETE ON mail_templates
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER mail_templates_no_truncate BEFORE TRUNCATE ON mail_templates
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_kind_check,
			DROP CONSTRAINT mail_deliveries_target_check;
		ALTER TABLE mail_deliveries
			ADD COLUMN announcement_id bigint,
			ADD CONSTRAINT mail_deliveries_announcement_fk FOREIGN KEY (event_id, announcement_id) REFERENCES announcements(event_id, id),
			ADD CONSTRAINT mail_deliveries_kind_check CHECK (kind IN ('invitation', 'reminder', 'program_degisikligi',
				'devamsizlik_uyarisi', 'juri_hatirlatma', 'duyuru', 'hatirlatma_egitim', 'hatirlatma_teslim')),
			ADD CONSTRAINT mail_deliveries_target_check CHECK (
				(kind IN ('invitation', 'reminder') AND invitation_id IS NOT NULL AND training_id IS NULL AND announcement_id IS NULL)
				OR (kind IN ('program_degisikligi', 'hatirlatma_egitim') AND invitation_id IS NULL AND training_id IS NOT NULL
					AND schedule_version IS NOT NULL AND announcement_id IS NULL)
				OR (kind IN ('devamsizlik_uyarisi', 'juri_hatirlatma', 'hatirlatma_teslim') AND invitation_id IS NULL
					AND training_id IS NULL AND schedule_version IS NULL AND announcement_id IS NULL)
				OR (kind = 'duyuru' AND announcement_id IS NOT NULL AND invitation_id IS NULL AND training_id IS NULL
					AND schedule_version IS NULL)
			);
		-- Hatırlatmalar hedef başına tek kez kuyruğa girer (jüri hatırlatmasındaki gibi);
		-- kabul hatırlatmasını mevcut (invitation_id, kind) tekilliği korur.
		CREATE UNIQUE INDEX mail_deliveries_announcement_unique ON mail_deliveries (announcement_id, recipient_user_id)
			WHERE kind = 'duyuru';
		CREATE UNIQUE INDEX mail_deliveries_training_reminder_unique ON mail_deliveries (training_id, schedule_version, recipient_user_id)
			WHERE kind = 'hatirlatma_egitim';
		CREATE UNIQUE INDEX mail_deliveries_submission_reminder_unique ON mail_deliveries (event_id, recipient_user_id)
			WHERE kind = 'hatirlatma_teslim';
	`)
	return err
}
