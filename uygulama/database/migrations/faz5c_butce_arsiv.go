package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createButceArsivTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		-- Arşivlenmiş etkinliğin kayıtları salt okunurdur: uygulama denetimini atlayan bir
		-- yazım da veritabanında reddedilir. Kaydın etkinliği sonradan değiştirilemez.
		CREATE FUNCTION guard_event_not_archived() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			target_event bigint;
			event_status text;
		BEGIN
			IF TG_OP = 'DELETE' THEN
				target_event := OLD.event_id;
			ELSE
				target_event := NEW.event_id;
			END IF;
			IF TG_OP = 'UPDATE' AND NEW.event_id IS DISTINCT FROM OLD.event_id THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Kaydın etkinliği değiştirilemez';
			END IF;
			SELECT status INTO event_status FROM events WHERE id = target_event FOR SHARE;
			IF event_status = 'archived' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Arşivlenmiş etkinliğin kayıtları değiştirilemez';
			END IF;
			IF TG_OP = 'DELETE' THEN
				RETURN OLD;
			END IF;
			RETURN NEW;
		END;
		$$;

		-- Alıcı ve makbuz dosyalarının gizli olduğu bileşik yabancı anahtarla zorlanır.
		ALTER TABLE files ADD CONSTRAINT files_event_id_visibility_key UNIQUE (event_id, id, visibility);

		-- Görsel tema sürümlüdür: her kayıt yeni sürüm ekler, eski sürüm değişmez. Arşiv
		-- kendi sürümüne bağlandığı için sonraki temalar geçmiş etkinliği etkilemez.
		CREATE TABLE event_visual_themes (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			version_no integer NOT NULL
				CONSTRAINT event_visual_themes_version_check CHECK (version_no > 0),
			primary_color text NOT NULL
				CONSTRAINT event_visual_themes_primary_check CHECK (primary_color ~ '^#[0-9a-f]{6}$'),
			accent_color text NOT NULL
				CONSTRAINT event_visual_themes_accent_check CHECK (accent_color ~ '^#[0-9a-f]{6}$'),
			background_color text NOT NULL
				CONSTRAINT event_visual_themes_background_check CHECK (background_color ~ '^#[0-9a-f]{6}$'),
			text_color text NOT NULL
				CONSTRAINT event_visual_themes_text_check CHECK (text_color ~ '^#[0-9a-f]{6}$'),
			font_family text NOT NULL
				CONSTRAINT event_visual_themes_font_check CHECK (font_family IN ('sans', 'serif', 'mono')),
			layout text NOT NULL
				CONSTRAINT event_visual_themes_layout_check CHECK (layout IN ('klasik', 'vitrin', 'kompakt')),
			logo_file_id bigint,
			cover_file_id bigint,
			background_file_id bigint,
			image_visibility text NOT NULL DEFAULT 'public'
				CONSTRAINT event_visual_themes_image_visibility_check CHECK (image_visibility = 'public'),
			copied_from_theme_id bigint REFERENCES event_visual_themes(id),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, version_no),
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, logo_file_id, image_visibility) REFERENCES files(event_id, id, visibility),
			FOREIGN KEY (event_id, cover_file_id, image_visibility) REFERENCES files(event_id, id, visibility),
			FOREIGN KEY (event_id, background_file_id, image_visibility) REFERENCES files(event_id, id, visibility)
		);
		CREATE TRIGGER event_visual_themes_append_only BEFORE UPDATE OR DELETE ON event_visual_themes
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER event_visual_themes_no_truncate BEFORE TRUNCATE ON event_visual_themes
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER event_visual_themes_archived_guard BEFORE INSERT ON event_visual_themes
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		-- Arşiv anlık görüntüsü yalnız arşivleme anında, arşivlenmiş etkinlik için bir kez yazılır.
		-- İçerik izin listeli Go yapısından üretilir; kişisel veri anahtarları ayrıca CHECK ile reddedilir.
		CREATE TABLE event_archives (
			event_id bigint PRIMARY KEY REFERENCES events(id),
			visual_theme_id bigint,
			snapshot jsonb NOT NULL
				CONSTRAINT event_archives_snapshot_object CHECK (jsonb_typeof(snapshot) = 'object'),
			archived_by bigint NOT NULL REFERENCES users(id),
			archived_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, visual_theme_id) REFERENCES event_visual_themes(event_id, id),
			CONSTRAINT event_archives_personal_data_check CHECK (NOT (
				jsonb_path_exists(snapshot, '$.**.email') OR jsonb_path_exists(snapshot, '$.**.university_email')
				OR jsonb_path_exists(snapshot, '$.**.phone') OR jsonb_path_exists(snapshot, '$.**.student_number')
				OR jsonb_path_exists(snapshot, '$.**.contact_email') OR jsonb_path_exists(snapshot, '$.**.contact_phone')
				OR jsonb_path_exists(snapshot, '$.**.contact_name') OR jsonb_path_exists(snapshot, '$.**.grade_average')
				OR jsonb_path_exists(snapshot, '$.**.transcript_file_id')))
		);
		CREATE FUNCTION guard_event_archive() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP <> 'INSERT' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Arşiv anlık görüntüsü değiştirilemez';
			END IF;
			IF (SELECT status FROM events WHERE id = NEW.event_id FOR SHARE) IS DISTINCT FROM 'archived' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Arşiv anlık görüntüsü yalnız arşivlenen etkinlik için yazılır';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER event_archives_guard BEFORE INSERT OR UPDATE OR DELETE ON event_archives
			FOR EACH ROW EXECUTE FUNCTION guard_event_archive();
		CREATE TRIGGER event_archives_no_truncate BEFORE TRUNCATE ON event_archives
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE sponsors (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			name text NOT NULL
				CONSTRAINT sponsors_name_check CHECK (btrim(name) <> '' AND char_length(name) <= 150),
			level text NOT NULL
				CONSTRAINT sponsors_level_check CHECK (level IN ('ana', 'altin', 'gumus', 'bronz', 'destekci')),
			category text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_category_check CHECK (char_length(category) <= 80),
			support_type text NOT NULL
				CONSTRAINT sponsors_support_type_check CHECK (support_type IN ('nakdi', 'ayni', 'karma')),
			in_kind_description text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_in_kind_check CHECK (char_length(in_kind_description) <= 500),
			website_url text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_website_check CHECK (website_url = '' OR (website_url ~ '^https://[^\s]+$' AND char_length(website_url) <= 500)),
			contact_name text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_contact_name_check CHECK (char_length(contact_name) <= 150),
			contact_email text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_contact_email_check CHECK (char_length(contact_email) <= 254),
			contact_phone text NOT NULL DEFAULT ''
				CONSTRAINT sponsors_contact_phone_check CHECK (char_length(contact_phone) <= 40),
			logo_file_id bigint,
			logo_visibility text NOT NULL DEFAULT 'public'
				CONSTRAINT sponsors_logo_visibility_check CHECK (logo_visibility = 'public'),
			is_public boolean NOT NULL DEFAULT false,
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			updated_at timestamptz NOT NULL,
			UNIQUE (event_id, name),
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, logo_file_id, logo_visibility) REFERENCES files(event_id, id, visibility)
		);
		CREATE TRIGGER sponsors_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON sponsors
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		-- Bütçe kalemi planlanan tutarı taşır; gerçekleşen tutar yalnız gelir/gider kayıtlarından hesaplanır.
		CREATE TABLE budget_lines (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			kind text NOT NULL
				CONSTRAINT budget_lines_kind_check CHECK (kind IN ('gelir', 'gider')),
			category text NOT NULL
				CONSTRAINT budget_lines_category_check CHECK (category IN ('sponsorluk', 'kurum_destegi', 'bagis', 'mekan',
					'yemek', 'ekipman', 'ulasim', 'odul', 'tanitim', 'egitmen', 'konaklama', 'diger')),
			title text NOT NULL
				CONSTRAINT budget_lines_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 150),
			planned_amount numeric(14,2) NOT NULL
				CONSTRAINT budget_lines_planned_check CHECK (planned_amount >= 0 AND planned_amount <> 'NaN'::numeric),
			currency text NOT NULL DEFAULT 'TRY'
				CONSTRAINT budget_lines_currency_check CHECK (currency ~ '^[A-Z]{3}$'),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			updated_at timestamptz NOT NULL,
			UNIQUE (event_id, kind, title),
			UNIQUE (event_id, id),
			UNIQUE (event_id, id, kind, currency)
		);
		CREATE FUNCTION guard_budget_line() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Bütçe kalemi silinemez';
			END IF;
			IF ROW(NEW.id, NEW.kind, NEW.currency, NEW.created_by, NEW.created_at)
				IS DISTINCT FROM ROW(OLD.id, OLD.kind, OLD.currency, OLD.created_by, OLD.created_at) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Bütçe kaleminin türü ve para birimi değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER budget_lines_guard BEFORE UPDATE OR DELETE ON budget_lines
			FOR EACH ROW EXECUTE FUNCTION guard_budget_line();
		CREATE TRIGGER budget_lines_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON budget_lines
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		-- Gelir/gider kaydı değiştirilemez ve silinemez; yanlışlık gerekçeli düzeltme kaydıyla giderilir.
		CREATE TABLE finance_entries (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			budget_line_id bigint NOT NULL,
			kind text NOT NULL
				CONSTRAINT finance_entries_kind_check CHECK (kind IN ('gelir', 'gider')),
			currency text NOT NULL,
			sponsor_id bigint,
			amount numeric(14,2) NOT NULL
				CONSTRAINT finance_entries_amount_check CHECK (amount > 0 AND amount <> 'NaN'::numeric),
			occurred_on date NOT NULL,
			description text NOT NULL
				CONSTRAINT finance_entries_description_check CHECK (btrim(description) <> '' AND char_length(description) <= 500),
			recorded_by bigint NOT NULL REFERENCES users(id),
			recorded_at timestamptz NOT NULL,
			UNIQUE (event_id, id),
			UNIQUE (event_id, id, currency),
			FOREIGN KEY (event_id, budget_line_id, kind, currency) REFERENCES budget_lines(event_id, id, kind, currency),
			FOREIGN KEY (event_id, sponsor_id) REFERENCES sponsors(event_id, id),
			CONSTRAINT finance_entries_sponsor_kind_check CHECK (sponsor_id IS NULL OR kind = 'gelir')
		);
		CREATE INDEX finance_entries_line_idx ON finance_entries (event_id, budget_line_id, kind, currency);
		CREATE INDEX finance_entries_sponsor_idx ON finance_entries (event_id, sponsor_id) WHERE sponsor_id IS NOT NULL;
		CREATE TRIGGER finance_entries_append_only BEFORE UPDATE OR DELETE ON finance_entries
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entries_no_truncate BEFORE TRUNCATE ON finance_entries
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entries_archived_guard BEFORE INSERT ON finance_entries
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE TABLE finance_entry_corrections (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			entry_id bigint NOT NULL,
			currency text NOT NULL,
			amount_delta numeric(14,2) NOT NULL
				CONSTRAINT finance_entry_corrections_delta_check CHECK (amount_delta <> 0 AND amount_delta <> 'NaN'::numeric),
			reason text NOT NULL
				CONSTRAINT finance_entry_corrections_reason_check CHECK (btrim(reason) <> '' AND char_length(reason) <= 500),
			recorded_by bigint NOT NULL REFERENCES users(id),
			recorded_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, entry_id, currency) REFERENCES finance_entries(event_id, id, currency)
		);
		CREATE INDEX finance_entry_corrections_entry_idx ON finance_entry_corrections (event_id, entry_id, currency);
		-- Kaydın satırı kilitlenir: eş zamanlı iki düzeltme net tutarı birlikte sıfırın altına indiremez.
		CREATE FUNCTION guard_finance_correction() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			net numeric;
		BEGIN
			SELECT e.amount INTO net FROM finance_entries e WHERE e.event_id = NEW.event_id AND e.id = NEW.entry_id FOR UPDATE;
			net := net + COALESCE((SELECT sum(amount_delta) FROM finance_entry_corrections
				WHERE event_id = NEW.event_id AND entry_id = NEW.entry_id), 0) + NEW.amount_delta;
			IF net < 0 THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Düzeltme sonrası net tutar negatif olamaz';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER finance_entry_corrections_net_guard BEFORE INSERT ON finance_entry_corrections
			FOR EACH ROW EXECUTE FUNCTION guard_finance_correction();
		CREATE TRIGGER finance_entry_corrections_append_only BEFORE UPDATE OR DELETE ON finance_entry_corrections
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entry_corrections_no_truncate BEFORE TRUNCATE ON finance_entry_corrections
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entry_corrections_archived_guard BEFORE INSERT ON finance_entry_corrections
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE TABLE finance_entry_receipts (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			entry_id bigint NOT NULL,
			file_id bigint NOT NULL,
			file_visibility text NOT NULL DEFAULT 'private'
				CONSTRAINT finance_entry_receipts_private_check CHECK (file_visibility = 'private'),
			original_filename text NOT NULL
				CONSTRAINT finance_entry_receipts_filename_check CHECK (btrim(original_filename) <> '' AND char_length(original_filename) <= 160),
			uploaded_by bigint NOT NULL REFERENCES users(id),
			uploaded_at timestamptz NOT NULL,
			UNIQUE (file_id),
			FOREIGN KEY (event_id, entry_id) REFERENCES finance_entries(event_id, id),
			FOREIGN KEY (event_id, file_id, file_visibility) REFERENCES files(event_id, id, visibility)
		);
		CREATE INDEX finance_entry_receipts_entry_idx ON finance_entry_receipts (event_id, entry_id);
		CREATE TRIGGER finance_entry_receipts_append_only BEFORE UPDATE OR DELETE ON finance_entry_receipts
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entry_receipts_no_truncate BEFORE TRUNCATE ON finance_entry_receipts
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER finance_entry_receipts_archived_guard BEFORE INSERT ON finance_entry_receipts
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE VIEW finance_entry_totals AS
		SELECT e.id AS entry_id, e.event_id,
			e.amount + COALESCE((SELECT sum(c.amount_delta) FROM finance_entry_corrections c
				WHERE c.event_id = e.event_id AND c.entry_id = e.id), 0) AS net_amount,
			(SELECT count(*) FROM finance_entry_corrections c WHERE c.event_id = e.event_id AND c.entry_id = e.id) AS correction_count
		FROM finance_entries e;

		-- Envanter: stok yalnız hareket kaydıyla değişir. Mevcut miktarın negatif olamaması
		-- CHECK ile, hareketlerin sırası satır kilidiyle sağlanır.
		CREATE TABLE inventory_items (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			name text NOT NULL
				CONSTRAINT inventory_items_name_check CHECK (btrim(name) <> '' AND char_length(name) <= 150),
			category text NOT NULL DEFAULT ''
				CONSTRAINT inventory_items_category_check CHECK (char_length(category) <= 80),
			unit text NOT NULL DEFAULT 'adet'
				CONSTRAINT inventory_items_unit_check CHECK (btrim(unit) <> '' AND char_length(unit) <= 20),
			total_quantity integer NOT NULL DEFAULT 0
				CONSTRAINT inventory_items_total_check CHECK (total_quantity >= 0),
			available_quantity integer NOT NULL DEFAULT 0,
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, name),
			UNIQUE (event_id, id),
			CONSTRAINT inventory_items_stock_check CHECK (available_quantity >= 0 AND available_quantity <= total_quantity)
		);
		CREATE FUNCTION guard_inventory_item() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Envanter kalemi silinemez';
			END IF;
			IF TG_OP = 'INSERT' THEN
				IF NEW.total_quantity <> 0 OR NEW.available_quantity <> 0 THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Stok yalnız hareket kaydıyla eklenir';
				END IF;
				RETURN NEW;
			END IF;
			IF ROW(NEW.id, NEW.created_by, NEW.created_at) IS DISTINCT FROM ROW(OLD.id, OLD.created_by, OLD.created_at) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Envanter kaleminin kimliği değiştirilemez';
			END IF;
			-- Miktar değişikliği yalnız hareket tetikleyicisinden (iç içe tetikleyici) gelebilir.
			IF ROW(NEW.total_quantity, NEW.available_quantity) IS DISTINCT FROM ROW(OLD.total_quantity, OLD.available_quantity)
				AND pg_trigger_depth() < 2 THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Stok yalnız hareket kaydıyla değişir';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER inventory_items_guard BEFORE INSERT OR UPDATE OR DELETE ON inventory_items
			FOR EACH ROW EXECUTE FUNCTION guard_inventory_item();
		CREATE TRIGGER inventory_items_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON inventory_items
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE TABLE inventory_assignments (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			item_id bigint NOT NULL,
			quantity integer NOT NULL
				CONSTRAINT inventory_assignments_quantity_check CHECK (quantity > 0),
			assignee_user_id bigint REFERENCES users(id),
			assignee_team_id bigint,
			note text NOT NULL DEFAULT ''
				CONSTRAINT inventory_assignments_note_check CHECK (char_length(note) <= 300),
			assigned_by bigint NOT NULL REFERENCES users(id),
			assigned_at timestamptz NOT NULL,
			returned_at timestamptz,
			returned_by bigint REFERENCES users(id),
			return_note text
				CONSTRAINT inventory_assignments_return_note_check CHECK (return_note IS NULL OR char_length(return_note) <= 300),
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, item_id) REFERENCES inventory_items(event_id, id),
			FOREIGN KEY (event_id, assignee_team_id) REFERENCES teams(event_id, id),
			CONSTRAINT inventory_assignments_assignee_check CHECK (num_nonnulls(assignee_user_id, assignee_team_id) = 1),
			CONSTRAINT inventory_assignments_return_check CHECK ((returned_at IS NULL) = (returned_by IS NULL)
				AND (returned_at IS NULL OR returned_at >= assigned_at))
		);
		CREATE INDEX inventory_assignments_open_idx ON inventory_assignments (event_id, item_id) WHERE returned_at IS NULL;
		CREATE INDEX inventory_assignments_user_idx ON inventory_assignments (assignee_user_id) WHERE assignee_user_id IS NOT NULL;
		CREATE INDEX inventory_assignments_team_idx ON inventory_assignments (event_id, assignee_team_id) WHERE assignee_team_id IS NOT NULL;
		CREATE FUNCTION guard_inventory_assignment() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Zimmet kaydı silinemez; iade edilir';
			END IF;
			IF TG_OP = 'INSERT' THEN
				IF NEW.returned_at IS NOT NULL THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yeni zimmet iade edilmiş başlayamaz';
				END IF;
				IF NEW.assignee_user_id IS NOT NULL AND NOT EXISTS (
					SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
					WHERE m.event_id = NEW.event_id AND m.user_id = NEW.assignee_user_id AND m.revoked_at IS NULL
						AND m.role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant') AND u.is_active) THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Zimmet yalnız etkinliğin aktif üyesine verilir';
				END IF;
				IF NEW.assignee_team_id IS NOT NULL AND NOT EXISTS (
					SELECT 1 FROM teams WHERE event_id = NEW.event_id AND id = NEW.assignee_team_id AND archived_at IS NULL) THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Zimmet yalnız etkinliğin aktif takımına verilir';
				END IF;
				RETURN NEW;
			END IF;
			IF OLD.returned_at IS NOT NULL OR NEW.returned_at IS NULL
				OR (to_jsonb(NEW) - ARRAY['returned_at', 'returned_by', 'return_note'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['returned_at', 'returned_by', 'return_note']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Zimmet yalnız bir kez iade edilebilir; içeriği değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER inventory_assignments_guard BEFORE INSERT OR UPDATE OR DELETE ON inventory_assignments
			FOR EACH ROW EXECUTE FUNCTION guard_inventory_assignment();
		CREATE TRIGGER inventory_assignments_no_truncate BEFORE TRUNCATE ON inventory_assignments
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER inventory_assignments_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON inventory_assignments
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE TABLE inventory_movements (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			item_id bigint NOT NULL,
			kind text NOT NULL
				CONSTRAINT inventory_movements_kind_check CHECK (kind IN ('stok_giris', 'stok_cikis', 'zimmet', 'iade')),
			quantity integer NOT NULL
				CONSTRAINT inventory_movements_quantity_check CHECK (quantity > 0),
			assignment_id bigint,
			reason text NOT NULL DEFAULT ''
				CONSTRAINT inventory_movements_reason_check CHECK (char_length(reason) <= 300),
			actor_user_id bigint NOT NULL REFERENCES users(id),
			occurred_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, item_id) REFERENCES inventory_items(event_id, id),
			FOREIGN KEY (event_id, assignment_id) REFERENCES inventory_assignments(event_id, id),
			CONSTRAINT inventory_movements_assignment_check CHECK ((kind IN ('zimmet', 'iade')) = (assignment_id IS NOT NULL)),
			CONSTRAINT inventory_movements_exit_reason_check CHECK (kind <> 'stok_cikis' OR btrim(reason) <> '')
		);
		CREATE INDEX inventory_movements_item_idx ON inventory_movements (event_id, item_id, id);
		CREATE INDEX inventory_movements_assignment_idx ON inventory_movements (event_id, assignment_id) WHERE assignment_id IS NOT NULL;
		CREATE FUNCTION guard_inventory_movement() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			-- Zimmet ve iade hareketleri yalnız zimmet kaydının tetikleyicisinden yazılır.
			IF NEW.kind IN ('zimmet', 'iade') AND pg_trigger_depth() < 2 THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Zimmet hareketi yalnız zimmet kaydıyla oluşur';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER inventory_movements_guard BEFORE INSERT ON inventory_movements
			FOR EACH ROW EXECUTE FUNCTION guard_inventory_movement();
		CREATE TRIGGER inventory_movements_append_only BEFORE UPDATE OR DELETE ON inventory_movements
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER inventory_movements_no_truncate BEFORE TRUNCATE ON inventory_movements
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER inventory_movements_archived_guard BEFORE INSERT ON inventory_movements
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		-- Stok güncellemesi tek UPDATE ile yapılır: eş zamanlı hareketler aynı satırda sıraya girer
		-- ve sıradaki işlem güncel miktarı görür; miktar sıfırın altına inerse CHECK işlemi geri alır.
		CREATE FUNCTION apply_inventory_movement() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			UPDATE inventory_items SET
				total_quantity = total_quantity + CASE NEW.kind WHEN 'stok_giris' THEN NEW.quantity
					WHEN 'stok_cikis' THEN -NEW.quantity ELSE 0 END,
				available_quantity = available_quantity + CASE WHEN NEW.kind IN ('stok_giris', 'iade') THEN NEW.quantity
					ELSE -NEW.quantity END
			WHERE event_id = NEW.event_id AND id = NEW.item_id;
			RETURN NULL;
		END;
		$$;
		CREATE TRIGGER inventory_movements_apply AFTER INSERT ON inventory_movements
			FOR EACH ROW EXECUTE FUNCTION apply_inventory_movement();

		CREATE FUNCTION log_inventory_assignment() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'INSERT' THEN
				INSERT INTO inventory_movements (event_id, item_id, kind, quantity, assignment_id, reason, actor_user_id, occurred_at)
				VALUES (NEW.event_id, NEW.item_id, 'zimmet', NEW.quantity, NEW.id, NEW.note, NEW.assigned_by, NEW.assigned_at);
			ELSE
				INSERT INTO inventory_movements (event_id, item_id, kind, quantity, assignment_id, reason, actor_user_id, occurred_at)
				VALUES (NEW.event_id, NEW.item_id, 'iade', NEW.quantity, NEW.id, COALESCE(NEW.return_note, ''), NEW.returned_by, NEW.returned_at);
			END IF;
			RETURN NULL;
		END;
		$$;
		CREATE TRIGGER inventory_assignments_history AFTER INSERT OR UPDATE ON inventory_assignments
			FOR EACH ROW EXECUTE FUNCTION log_inventory_assignment();

		-- Organizatör görev panosu: atanan kişi etkinliğin aktif organizatörü olmalı; görev silinmez,
		-- iptal edilir. Her değişiklik tetikleyiciyle eklemeli geçmişe yazılır.
		CREATE TABLE organizer_tasks (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			title text NOT NULL
				CONSTRAINT organizer_tasks_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 150),
			description text NOT NULL DEFAULT ''
				CONSTRAINT organizer_tasks_description_check CHECK (char_length(description) <= 2000),
			assignee_user_id bigint REFERENCES users(id),
			due_at timestamptz,
			status text NOT NULL DEFAULT 'acik'
				CONSTRAINT organizer_tasks_status_check CHECK (status IN ('acik', 'devam', 'tamamlandi', 'iptal')),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			updated_by bigint NOT NULL REFERENCES users(id),
			updated_at timestamptz NOT NULL,
			completed_at timestamptz,
			UNIQUE (event_id, id),
			CONSTRAINT organizer_tasks_completed_check CHECK ((status = 'tamamlandi') = (completed_at IS NOT NULL))
		);
		CREATE INDEX organizer_tasks_board_idx ON organizer_tasks (event_id, status, due_at);
		CREATE INDEX organizer_tasks_assignee_idx ON organizer_tasks (assignee_user_id) WHERE assignee_user_id IS NOT NULL;
		CREATE FUNCTION guard_organizer_task() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Organizatör görevi silinemez; iptal edilir';
			END IF;
			IF TG_OP = 'UPDATE' AND ROW(NEW.id, NEW.created_by, NEW.created_at)
				IS DISTINCT FROM ROW(OLD.id, OLD.created_by, OLD.created_at) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Görevin kimliği değiştirilemez';
			END IF;
			IF NEW.assignee_user_id IS NOT NULL AND (TG_OP = 'INSERT' OR NEW.assignee_user_id IS DISTINCT FROM OLD.assignee_user_id)
				AND NOT EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
					WHERE m.event_id = NEW.event_id AND m.user_id = NEW.assignee_user_id AND m.role = 'organizer'
						AND m.revoked_at IS NULL AND u.is_active) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Görev yalnız etkinliğin aktif organizatörüne atanır';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER organizer_tasks_guard BEFORE INSERT OR UPDATE OR DELETE ON organizer_tasks
			FOR EACH ROW EXECUTE FUNCTION guard_organizer_task();
		CREATE TRIGGER organizer_tasks_no_truncate BEFORE TRUNCATE ON organizer_tasks
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER organizer_tasks_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON organizer_tasks
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();

		CREATE TABLE organizer_task_events (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			task_id bigint NOT NULL,
			action text NOT NULL
				CONSTRAINT organizer_task_events_action_check CHECK (action IN ('olusturuldu', 'guncellendi')),
			from_status text,
			to_status text NOT NULL,
			assignee_user_id bigint REFERENCES users(id),
			due_at timestamptz,
			actor_user_id bigint NOT NULL REFERENCES users(id),
			occurred_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, task_id) REFERENCES organizer_tasks(event_id, id)
		);
		CREATE INDEX organizer_task_events_task_idx ON organizer_task_events (event_id, task_id, id);
		CREATE TRIGGER organizer_task_events_append_only BEFORE UPDATE OR DELETE ON organizer_task_events
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER organizer_task_events_no_truncate BEFORE TRUNCATE ON organizer_task_events
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE FUNCTION log_organizer_task() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			INSERT INTO organizer_task_events (event_id, task_id, action, from_status, to_status, assignee_user_id, due_at,
				actor_user_id, occurred_at)
			VALUES (NEW.event_id, NEW.id, CASE TG_OP WHEN 'INSERT' THEN 'olusturuldu' ELSE 'guncellendi' END,
				CASE TG_OP WHEN 'INSERT' THEN NULL ELSE OLD.status END, NEW.status, NEW.assignee_user_id, NEW.due_at,
				NEW.updated_by, NEW.updated_at);
			RETURN NULL;
		END;
		$$;
		CREATE TRIGGER organizer_tasks_history AFTER INSERT OR UPDATE ON organizer_tasks
			FOR EACH ROW EXECUTE FUNCTION log_organizer_task();

		-- Önceki fazların etkinlik kapsamlı tablolarına da arşiv koruması eklenir.
		DO $guard$
		DECLARE
			target text;
		BEGIN
			FOREACH target IN ARRAY ARRAY['event_memberships', 'event_settings', 'teams', 'team_members',
				'creative_inputs', 'jam_themes', 'jam_extensions', 'team_tasks', 'devlogs', 'support_requests', 'games',
				'game_versions', 'game_version_assets', 'judge_assignments', 'evaluations', 'awards', 'public_votes',
				'trainings', 'training_instructors', 'training_materials', 'applications', 'application_scores',
				'application_notes', 'selection_decisions', 'rate_cards', 'payouts', 'payout_adjustments',
				'payout_payments', 'certificate_templates']
			LOOP
				EXECUTE format('CREATE TRIGGER %I BEFORE INSERT OR UPDATE OR DELETE ON %I
					FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived()', target || '_archived_guard', target);
			END LOOP;
		END;
		$guard$;
	`)
	return err
}
