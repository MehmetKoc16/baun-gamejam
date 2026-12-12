package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createSosyalTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		-- Sosyal içerik yalnız yayındaki etkinlikte değişebilir; taslak ve arşiv etkinlikte
		-- paylaşım, albüm, beğeni, yorum ve bildirim yazılamaz.
		CREATE FUNCTION guard_social_event_open() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			target_event bigint;
			event_status text;
		BEGIN
			IF TG_OP = 'DELETE' THEN
				target_event := OLD.event_id;
			ELSE
				target_event := NEW.event_id;
			END IF;
			SELECT status INTO event_status FROM events WHERE id = target_event FOR SHARE;
			IF event_status IS DISTINCT FROM 'published' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Sosyal içerik yalnız yayındaki etkinlikte değiştirilebilir';
			END IF;
			IF TG_OP = 'DELETE' THEN
				RETURN OLD;
			END IF;
			RETURN NEW;
		END;
		$$;

		CREATE TABLE media_posts (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			author_user_id bigint NOT NULL REFERENCES users(id),
			team_id bigint,
			kind text NOT NULL
				CONSTRAINT media_posts_kind_check CHECK (kind IN ('image', 'link')),
			caption text NOT NULL DEFAULT ''
				CONSTRAINT media_posts_caption_length CHECK (char_length(caption) <= 1000),
			link_url text
				CONSTRAINT media_posts_link_url_check CHECK (link_url IS NULL
					OR (char_length(link_url) <= 2000 AND link_url ~ '^https://[^\s]+$')),
			image_file_id bigint UNIQUE,
			thumb_file_id bigint UNIQUE,
			width integer,
			height integer,
			visibility text NOT NULL
				CONSTRAINT media_posts_visibility_check CHECK (visibility IN ('public', 'event')),
			status text NOT NULL DEFAULT 'pending'
				CONSTRAINT media_posts_status_check CHECK (status IN ('pending', 'approved', 'rejected', 'removed')),
			status_reason text
				CONSTRAINT media_posts_status_reason_length CHECK (status_reason IS NULL OR char_length(status_reason) <= 500),
			moderated_by bigint REFERENCES users(id),
			moderated_at timestamptz,
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, id),
			FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
			FOREIGN KEY (event_id, image_file_id) REFERENCES files(event_id, id),
			FOREIGN KEY (event_id, thumb_file_id) REFERENCES files(event_id, id),
			CONSTRAINT media_posts_kind_shape CHECK (
				(kind = 'image' AND image_file_id IS NOT NULL AND thumb_file_id IS NOT NULL
					AND image_file_id <> thumb_file_id AND link_url IS NULL AND width > 0 AND height > 0)
				OR (kind = 'link' AND link_url IS NOT NULL AND image_file_id IS NULL AND thumb_file_id IS NULL
					AND width IS NULL AND height IS NULL)),
			CONSTRAINT media_posts_reason_required CHECK (status NOT IN ('rejected', 'removed')
				OR btrim(coalesce(status_reason, '')) <> ''),
			CONSTRAINT media_posts_moderated_check CHECK ((status = 'pending') = (moderated_at IS NULL)),
			CONSTRAINT media_posts_moderator_check CHECK (status NOT IN ('rejected', 'removed') OR moderated_by IS NOT NULL)
		);
		CREATE INDEX media_posts_wall_idx ON media_posts (event_id, status, moderated_at DESC, id DESC);
		CREATE INDEX media_posts_author_idx ON media_posts (event_id, author_user_id, created_at DESC);
		CREATE INDEX media_posts_team_idx ON media_posts (event_id, team_id) WHERE team_id IS NOT NULL;

		-- Paylaşımın içeriği eklendikten sonra değişmez, silinemez; durum yalnız
		-- bekliyor -> onaylandı/reddedildi ve onaylandı -> kaldırıldı yönünde ilerler.
		CREATE FUNCTION guard_media_post() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			event_status text;
		BEGIN
			IF TG_OP = 'INSERT' THEN
				SELECT status INTO event_status FROM events WHERE id = NEW.event_id FOR SHARE;
				IF event_status IS DISTINCT FROM 'published' THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Paylaşım yalnız yayındaki etkinlikte yapılabilir';
				END IF;
				IF NEW.status NOT IN ('pending', 'approved') THEN
					RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yeni paylaşım bekliyor veya onaylı başlamalı';
				END IF;
				RETURN NEW;
			END IF;
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Paylaşım silinemez; moderasyonla kaldırılır';
			END IF;
			IF (to_jsonb(NEW) - ARRAY['status', 'status_reason', 'moderated_by', 'moderated_at'])
				IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['status', 'status_reason', 'moderated_by', 'moderated_at']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Paylaşım içeriği değiştirilemez';
			END IF;
			IF NOT ((OLD.status = 'pending' AND NEW.status IN ('approved', 'rejected'))
				OR (OLD.status = 'approved' AND NEW.status = 'removed')) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Geçersiz moderasyon durumu geçişi';
			END IF;
			SELECT status INTO event_status FROM events WHERE id = NEW.event_id FOR SHARE;
			IF event_status IS DISTINCT FROM 'published' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Moderasyon yalnız yayındaki etkinlikte yapılabilir';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER media_posts_guard BEFORE INSERT OR UPDATE OR DELETE ON media_posts
			FOR EACH ROW EXECUTE FUNCTION guard_media_post();
		CREATE TRIGGER media_posts_no_truncate BEFORE TRUNCATE ON media_posts
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		-- Moderasyon geçmişi uygulamaya bırakılmaz: her durum değişikliğini trigger yazar.
		CREATE TABLE media_moderation_events (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			post_id bigint NOT NULL,
			from_status text,
			to_status text NOT NULL,
			actor_user_id bigint REFERENCES users(id),
			reason text,
			occurred_at timestamptz NOT NULL,
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id)
		);
		CREATE INDEX media_moderation_events_post_idx ON media_moderation_events (event_id, post_id, id);
		CREATE INDEX media_moderation_events_event_idx ON media_moderation_events (event_id, id DESC);
		CREATE TRIGGER media_moderation_events_append_only BEFORE UPDATE OR DELETE ON media_moderation_events
			FOR EACH ROW EXECUTE FUNCTION reject_history_change();
		CREATE TRIGGER media_moderation_events_no_truncate BEFORE TRUNCATE ON media_moderation_events
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE FUNCTION log_media_moderation() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'INSERT' THEN
				INSERT INTO media_moderation_events (event_id, post_id, from_status, to_status, actor_user_id, reason, occurred_at)
				VALUES (NEW.event_id, NEW.id, NULL, NEW.status, coalesce(NEW.moderated_by, NEW.author_user_id),
					NEW.status_reason, coalesce(NEW.moderated_at, NEW.created_at));
			ELSE
				INSERT INTO media_moderation_events (event_id, post_id, from_status, to_status, actor_user_id, reason, occurred_at)
				VALUES (NEW.event_id, NEW.id, OLD.status, NEW.status, NEW.moderated_by, NEW.status_reason, NEW.moderated_at);
			END IF;
			RETURN NULL;
		END;
		$$;
		CREATE TRIGGER media_posts_history AFTER INSERT OR UPDATE ON media_posts
			FOR EACH ROW EXECUTE FUNCTION log_media_moderation();

		CREATE TABLE media_person_tags (
			event_id bigint NOT NULL,
			post_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			PRIMARY KEY (post_id, user_id),
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id)
		);
		CREATE INDEX media_person_tags_user_idx ON media_person_tags (event_id, user_id);

		-- Yalnız etkinlikte aktif (başvuru sahibi dışındaki) rolü olan kişi etiketlenebilir.
		CREATE FUNCTION guard_media_person_tag() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM event_memberships m
				WHERE m.event_id = NEW.event_id AND m.user_id = NEW.user_id AND m.revoked_at IS NULL
					AND m.role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant')) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Etiketlenen kişi etkinlik üyesi olmalı';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER media_person_tags_member_guard BEFORE INSERT OR UPDATE ON media_person_tags
			FOR EACH ROW EXECUTE FUNCTION guard_media_person_tag();
		CREATE TRIGGER media_person_tags_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_person_tags
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();

		CREATE TABLE media_albums (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			title text NOT NULL
				CONSTRAINT media_albums_title_check CHECK (btrim(title) <> '' AND char_length(title) <= 120),
			description text NOT NULL DEFAULT ''
				CONSTRAINT media_albums_description_length CHECK (char_length(description) <= 1000),
			visibility text NOT NULL
				CONSTRAINT media_albums_visibility_check CHECK (visibility IN ('public', 'event')),
			created_by bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			UNIQUE (event_id, id)
		);
		CREATE UNIQUE INDEX media_albums_title_unique ON media_albums (event_id, lower(btrim(title)));
		CREATE TRIGGER media_albums_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_albums
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();

		CREATE TABLE media_album_items (
			event_id bigint NOT NULL,
			album_id bigint NOT NULL,
			post_id bigint NOT NULL,
			added_by bigint NOT NULL REFERENCES users(id),
			added_at timestamptz NOT NULL,
			PRIMARY KEY (album_id, post_id),
			FOREIGN KEY (event_id, album_id) REFERENCES media_albums(event_id, id),
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id)
		);
		CREATE INDEX media_album_items_post_idx ON media_album_items (event_id, post_id);

		-- Albüme yalnız onaylanmış paylaşım eklenebilir.
		CREATE FUNCTION guard_media_album_item() RETURNS trigger LANGUAGE plpgsql AS $$
		DECLARE
			post_status text;
		BEGIN
			SELECT status INTO post_status FROM media_posts
			WHERE event_id = NEW.event_id AND id = NEW.post_id FOR SHARE;
			IF post_status IS DISTINCT FROM 'approved' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Albüme yalnız onaylanmış paylaşım eklenebilir';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER media_album_items_approved_guard BEFORE INSERT OR UPDATE ON media_album_items
			FOR EACH ROW EXECUTE FUNCTION guard_media_album_item();
		CREATE TRIGGER media_album_items_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_album_items
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();

		CREATE TABLE media_likes (
			event_id bigint NOT NULL,
			post_id bigint NOT NULL,
			user_id bigint NOT NULL REFERENCES users(id),
			created_at timestamptz NOT NULL,
			PRIMARY KEY (post_id, user_id),
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id)
		);
		CREATE TRIGGER media_likes_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_likes
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();

		CREATE TABLE media_comments (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			post_id bigint NOT NULL,
			author_user_id bigint NOT NULL REFERENCES users(id),
			body text NOT NULL
				CONSTRAINT media_comments_body_check CHECK (btrim(body) <> '' AND char_length(body) <= 1000),
			created_at timestamptz NOT NULL,
			hidden_at timestamptz,
			hidden_by bigint REFERENCES users(id),
			hidden_reason text,
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id),
			CONSTRAINT media_comments_hidden_check CHECK ((hidden_at IS NULL) = (hidden_by IS NULL)
				AND (hidden_at IS NULL) = (hidden_reason IS NULL)
				AND (hidden_reason IS NULL OR (btrim(hidden_reason) <> '' AND char_length(hidden_reason) <= 500)))
		);
		CREATE INDEX media_comments_post_idx ON media_comments (event_id, post_id, id);

		-- Yorum silinmez ve metni değişmez; yalnız bir kez gerekçeyle gizlenebilir.
		CREATE FUNCTION guard_media_comment() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yorum silinemez; gerekçeyle gizlenir';
			END IF;
			IF OLD.hidden_at IS NOT NULL
				OR (to_jsonb(NEW) - ARRAY['hidden_at', 'hidden_by', 'hidden_reason'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['hidden_at', 'hidden_by', 'hidden_reason']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Yorum değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER media_comments_guard BEFORE UPDATE OR DELETE ON media_comments
			FOR EACH ROW EXECUTE FUNCTION guard_media_comment();
		CREATE TRIGGER media_comments_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_comments
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();
		CREATE TRIGGER media_comments_no_truncate BEFORE TRUNCATE ON media_comments
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

		CREATE TABLE media_reports (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL,
			post_id bigint NOT NULL,
			reporter_user_id bigint NOT NULL REFERENCES users(id),
			reason text NOT NULL
				CONSTRAINT media_reports_reason_check CHECK (btrim(reason) <> '' AND char_length(reason) <= 500),
			created_at timestamptz NOT NULL,
			resolved_at timestamptz,
			resolved_by bigint REFERENCES users(id),
			resolution text
				CONSTRAINT media_reports_resolution_check CHECK (resolution IS NULL OR resolution IN ('kaldirildi', 'reddedildi')),
			UNIQUE (post_id, reporter_user_id),
			FOREIGN KEY (event_id, post_id) REFERENCES media_posts(event_id, id),
			CONSTRAINT media_reports_resolved_check CHECK ((resolved_at IS NULL) = (resolved_by IS NULL)
				AND (resolved_at IS NULL) = (resolution IS NULL))
		);
		CREATE INDEX media_reports_open_idx ON media_reports (event_id, id) WHERE resolved_at IS NULL;

		-- Bildirim silinmez; yalnız bir kez sonuçlandırılır.
		CREATE FUNCTION guard_media_report() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP = 'DELETE' OR OLD.resolved_at IS NOT NULL
				OR (to_jsonb(NEW) - ARRAY['resolved_at', 'resolved_by', 'resolution'])
					IS DISTINCT FROM (to_jsonb(OLD) - ARRAY['resolved_at', 'resolved_by', 'resolution']) THEN
				RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Uygunsuz içerik bildirimi değiştirilemez';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER media_reports_guard BEFORE UPDATE OR DELETE ON media_reports
			FOR EACH ROW EXECUTE FUNCTION guard_media_report();
		CREATE TRIGGER media_reports_event_open BEFORE INSERT OR UPDATE OR DELETE ON media_reports
			FOR EACH ROW EXECUTE FUNCTION guard_social_event_open();
		CREATE TRIGGER media_reports_no_truncate BEFORE TRUNCATE ON media_reports
			FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();
	`)
	return err
}
