package migrations

import (
	"context"
	"go.laravel.com/db"
)

func hardenPhaseFive(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
  ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_status_check;
  ALTER TABLE mail_deliveries ADD COLUMN lease_until timestamptz,
    ADD CONSTRAINT mail_deliveries_status_check CHECK (status IN ('queued','sent','failed','skipped','sending')),
    ADD CONSTRAINT mail_deliveries_lease_check CHECK ((status = 'sending') = (lease_until IS NOT NULL));
  CREATE INDEX mail_deliveries_lease_idx ON mail_deliveries (lease_until) WHERE status = 'sending';

  CREATE TABLE archive_removals (
    event_id bigint NOT NULL REFERENCES event_archives(event_id),
    item_kind text NOT NULL CHECK (item_kind IN ('media', 'sponsor')),
    item_id bigint NOT NULL CHECK (item_id > 0),
    reason_code text NOT NULL CHECK (reason_code IN ('kisisel_veri', 'yayin_izni', 'diger')),
    reason text NOT NULL CHECK (char_length(btrim(reason)) BETWEEN 1 AND 500),
    removed_by bigint NOT NULL REFERENCES users(id),
    removed_at timestamptz NOT NULL,
    PRIMARY KEY (event_id, item_kind, item_id)
  );
  CREATE TRIGGER archive_removals_append_only BEFORE UPDATE OR DELETE ON archive_removals
    FOR EACH ROW EXECUTE FUNCTION reject_history_change();
  CREATE TRIGGER archive_removals_no_truncate BEFORE TRUNCATE ON archive_removals
    FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

  CREATE FUNCTION guard_instructor_budget_line() RETURNS trigger LANGUAGE plpgsql AS $$
  BEGIN
    IF NEW.category = 'egitmen' AND (NEW.kind <> 'gider' OR EXISTS (
      SELECT 1 FROM finance_entries WHERE event_id = NEW.event_id AND budget_line_id = NEW.id
    )) THEN
      RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Manuel gider eğitmen kalemine bağlanamaz';
    END IF;
    RETURN NEW;
  END;
  $$;
  CREATE TRIGGER budget_lines_instructor_guard BEFORE INSERT OR UPDATE OF category ON budget_lines
    FOR EACH ROW EXECUTE FUNCTION guard_instructor_budget_line();

  CREATE FUNCTION guard_instructor_finance_entry() RETURNS trigger LANGUAGE plpgsql AS $$
  BEGIN
    IF (SELECT category FROM budget_lines WHERE event_id = NEW.event_id AND id = NEW.budget_line_id FOR SHARE) = 'egitmen' THEN
      RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Eğitmen kalemine manuel gider girilemez';
    END IF;
    RETURN NEW;
  END;
  $$;
  CREATE TRIGGER finance_entries_instructor_guard BEFORE INSERT ON finance_entries
    FOR EACH ROW EXECUTE FUNCTION guard_instructor_finance_entry();

  CREATE OR REPLACE FUNCTION guard_certificate() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			event_status text;
			required_role text;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				SELECT status INTO event_status FROM events WHERE id = NEW.event_id FOR SHARE;
				IF event_status IS DISTINCT FROM 'published' AND NOT (event_status = 'archived' AND NEW.kind IN ('katilim', 'odul')) THEN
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
  ALTER TABLE media_reports ADD COLUMN resolution_reason text
   CHECK (char_length(resolution_reason) BETWEEN 1 AND 500);
  CREATE OR REPLACE FUNCTION guard_media_report() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' OR OLD.resolved_at IS NOT NULL
				OR (to_jsonb(NEW) - ARRAY['resolved_at', 'resolved_by', 'resolution', 'resolution_reason'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['resolved_at', 'resolved_by', 'resolution', 'resolution_reason']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Uygunsuz içerik bildirimi değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
 `)
	return err
}
