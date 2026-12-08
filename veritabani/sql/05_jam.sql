BEGIN;

CREATE TABLE creative_inputs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    user_id bigint NOT NULL,
    participant_role text NOT NULL DEFAULT 'participant' CHECK (participant_role = 'participant'),
    input_type text NOT NULL,
    position integer NOT NULL CHECK (position > 0),
    input_value text NOT NULL CHECK (btrim(input_value) <> ''),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, user_id, input_type, position),
    FOREIGN KEY (event_id, user_id, participant_role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE team_generation_runs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    created_by bigint NOT NULL REFERENCES users(id),
    status text NOT NULL DEFAULT 'preview' CHECK (status IN ('preview', 'applied', 'discarded', 'failed')),
    seed text,
    rules_snapshot jsonb NOT NULL CHECK (jsonb_typeof(rules_snapshot) = 'object'),
    result_snapshot jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(result_snapshot) = 'object'),
    reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, id)
);

CREATE TABLE teams (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    generation_run_id bigint,
    slug text NOT NULL,
    name text NOT NULL,
    profile text,
    logo_file_id bigint,
    repository_url text,
    archived_at timestamptz,
    UNIQUE (event_id, id),
    UNIQUE (event_id, slug),
    FOREIGN KEY (event_id, generation_run_id) REFERENCES team_generation_runs(event_id, id),
    FOREIGN KEY (event_id, logo_file_id) REFERENCES files(event_id, id)
);

CREATE TABLE team_members (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    team_id bigint NOT NULL,
    user_id bigint NOT NULL,
    participant_role text NOT NULL DEFAULT 'participant' CHECK (participant_role = 'participant'),
    category text NOT NULL,
    game_role text,
    joined_at timestamptz NOT NULL DEFAULT now(),
    left_at timestamptz CHECK (left_at >= joined_at),
    changed_by bigint NOT NULL REFERENCES users(id),
    departure_reason text,
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
    FOREIGN KEY (event_id, user_id, participant_role) REFERENCES event_memberships(event_id, user_id, role),
    FOREIGN KEY (event_id, category) REFERENCES event_quotas(event_id, category),
    CHECK (left_at IS NULL OR nullif(btrim(departure_reason), '') IS NOT NULL)
);

CREATE FUNCTION guard_team_member() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.left_at IS NULL
       AND ROW(NEW.id, NEW.event_id, NEW.team_id, NEW.user_id, NEW.participant_role, NEW.category, NEW.joined_at)
           IS NOT DISTINCT FROM
           ROW(OLD.id, OLD.event_id, OLD.team_id, OLD.user_id, OLD.participant_role, OLD.category, OLD.joined_at) THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Takım üyeliği geçmişi değiştirilemez';
END;
$$;
CREATE TRIGGER team_members_guard BEFORE UPDATE OR DELETE ON team_members
FOR EACH ROW EXECUTE FUNCTION guard_team_member();

CREATE TABLE jam_themes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL UNIQUE REFERENCES events(id),
    title text NOT NULL,
    description text NOT NULL,
    reveal_at timestamptz NOT NULL
);

CREATE TABLE team_tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    team_id bigint NOT NULL,
    assignee_user_id bigint REFERENCES users(id),
    title text NOT NULL,
    body text,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'done')),
    due_at timestamptz,
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
);

CREATE TABLE devlogs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    team_id bigint NOT NULL,
    author_user_id bigint NOT NULL REFERENCES users(id),
    body text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
);

CREATE TABLE support_requests (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    team_id bigint NOT NULL,
    opened_by bigint NOT NULL REFERENCES users(id),
    assigned_to bigint REFERENCES users(id),
    title text NOT NULL,
    body text NOT NULL,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'assigned', 'resolved', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz,
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id)
);

CREATE TABLE games (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    team_id bigint NOT NULL UNIQUE,
    slug text NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    published_at timestamptz,
    UNIQUE (event_id, id),
    UNIQUE (event_id, slug),
    FOREIGN KEY (event_id, team_id) REFERENCES teams(event_id, id),
    CHECK (status <> 'published' OR published_at IS NOT NULL)
);

CREATE TABLE game_versions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    game_id bigint NOT NULL,
    version_no integer NOT NULL CHECK (version_no > 0),
    submitted_by bigint REFERENCES users(id),
    submitted_at timestamptz,
    is_jury_submission boolean NOT NULL DEFAULT false,
    title text NOT NULL,
    description text,
    genre text,
    engine text,
    technologies text[] NOT NULL DEFAULT '{}',
    repository_url text,
    download_url text,
    video_url text,
    play_instructions text,
    credits jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(credits) = 'array'),
    UNIQUE (game_id, version_no),
    UNIQUE (event_id, id),
    UNIQUE (event_id, game_id, id, is_jury_submission),
    FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id),
    CHECK ((submitted_at IS NULL) = (submitted_by IS NULL)),
    CHECK (NOT is_jury_submission OR submitted_at IS NOT NULL)
);

-- Teslim, etkinliğin güncel son tarihiyle aynı satır kilidi altında karşılaştırılır.
CREATE FUNCTION guard_game_version() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    event_row events%ROWTYPE;
    checked_at timestamptz;
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.submitted_at IS NULL THEN
            RETURN NEW;
        END IF;
    ELSIF TG_OP = 'UPDATE' THEN
        IF OLD.submitted_at IS NULL
           AND ROW(NEW.id, NEW.event_id, NEW.game_id, NEW.version_no)
               IS NOT DISTINCT FROM ROW(OLD.id, OLD.event_id, OLD.game_id, OLD.version_no) THEN
            IF NEW.submitted_at IS NOT NULL THEN
                SELECT * INTO event_row FROM events WHERE id = NEW.event_id FOR SHARE;
                checked_at := clock_timestamp();
                IF event_row.status <> 'published' OR checked_at < event_row.jam_starts_at
                   OR checked_at >= event_row.submission_closes_at THEN
                    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Oyun teslim penceresi kapalı';
                END IF;
                NEW.submitted_at := checked_at;
            END IF;
            RETURN NEW;
        ELSIF OLD.submitted_at IS NOT NULL
           AND (to_jsonb(NEW) - 'is_jury_submission') = (to_jsonb(OLD) - 'is_jury_submission') THEN
            IF NEW.is_jury_submission IS DISTINCT FROM OLD.is_jury_submission THEN
                SELECT * INTO event_row FROM events WHERE id = NEW.event_id FOR SHARE;
                IF event_row.status <> 'published' THEN
                    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Jüri sürümü yalnız yayındaki etkinlikte seçilebilir';
                END IF;
            END IF;
            RETURN NEW;
        END IF;
    ELSIF OLD.submitted_at IS NULL THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Teslim edilen sürümün içeriği değiştirilemez';
END;
$$;
CREATE TRIGGER game_versions_guard BEFORE INSERT OR UPDATE OR DELETE ON game_versions
FOR EACH ROW EXECUTE FUNCTION guard_game_version();
CREATE TRIGGER game_versions_no_truncate BEFORE TRUNCATE ON game_versions
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TABLE game_version_assets (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    game_version_id bigint NOT NULL,
    file_id bigint NOT NULL,
    asset_type text NOT NULL CHECK (asset_type IN ('cover', 'screenshot', 'video', 'source', 'build', 'html5')),
    position integer NOT NULL DEFAULT 1 CHECK (position > 0),
    UNIQUE (game_version_id, asset_type, position),
    FOREIGN KEY (event_id, game_version_id) REFERENCES game_versions(event_id, id),
    FOREIGN KEY (event_id, file_id) REFERENCES files(event_id, id)
);

CREATE FUNCTION guard_game_version_asset() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    asset_row game_version_assets%ROWTYPE;
    version_submitted_at timestamptz;
BEGIN
    IF TG_OP = 'UPDATE' AND ROW(NEW.event_id, NEW.game_version_id)
        IS DISTINCT FROM ROW(OLD.event_id, OLD.game_version_id) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Dosya bağlantısı başka bir sürüme taşınamaz';
    END IF;
    IF TG_OP = 'DELETE' THEN
        asset_row := OLD;
    ELSE
        asset_row := NEW;
    END IF;
    SELECT submitted_at INTO version_submitted_at FROM game_versions
    WHERE id = asset_row.game_version_id AND event_id = asset_row.event_id FOR SHARE;
    IF version_submitted_at IS NOT NULL THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'Teslim edilen sürümün dosya bağlantısı değiştirilemez';
    END IF;
    RETURN asset_row;
END;
$$;
CREATE TRIGGER game_version_assets_guard BEFORE INSERT OR UPDATE OR DELETE ON game_version_assets
FOR EACH ROW EXECUTE FUNCTION guard_game_version_asset();
CREATE TRIGGER game_version_assets_no_truncate BEFORE TRUNCATE ON game_version_assets
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

CREATE TABLE judging_criteria (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL REFERENCES events(id),
    rubric_version integer NOT NULL CHECK (rubric_version > 0),
    criterion_key text NOT NULL,
    label text NOT NULL,
    min_score numeric(8,2) NOT NULL DEFAULT 0 CHECK (min_score >= 0),
    max_score numeric(8,2) NOT NULL CHECK (max_score > min_score AND max_score <> 'NaN'::numeric),
    weight numeric(5,2) NOT NULL CHECK (weight > 0 AND weight <= 100),
    UNIQUE (event_id, rubric_version, criterion_key),
    UNIQUE (event_id, rubric_version, id, min_score, max_score)
);

CREATE TABLE judge_assignments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    game_id bigint NOT NULL,
    judge_user_id bigint NOT NULL,
    judge_role text NOT NULL DEFAULT 'judge' CHECK (judge_role = 'judge'),
    rubric_version integer NOT NULL CHECK (rubric_version > 0),
    assigned_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    UNIQUE (event_id, game_id, judge_user_id),
    UNIQUE (event_id, game_id, judge_user_id, rubric_version),
    FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id),
    FOREIGN KEY (event_id, judge_user_id, judge_role) REFERENCES event_memberships(event_id, user_id, role)
);

CREATE TABLE evaluations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    game_id bigint NOT NULL,
    game_version_id bigint NOT NULL,
    requires_jury_submission boolean NOT NULL DEFAULT true CHECK (requires_jury_submission),
    judge_user_id bigint NOT NULL,
    rubric_version integer NOT NULL,
    criterion_id bigint NOT NULL,
    min_score numeric(8,2) NOT NULL,
    max_score numeric(8,2) NOT NULL,
    score numeric(8,2) NOT NULL CHECK (score BETWEEN min_score AND max_score),
    feedback text,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved')),
    approved_at timestamptz,
    CONSTRAINT evaluations_judge_game_criterion_key UNIQUE (judge_user_id, game_id, criterion_id),
    FOREIGN KEY (event_id, game_id, judge_user_id, rubric_version)
        REFERENCES judge_assignments(event_id, game_id, judge_user_id, rubric_version),
    FOREIGN KEY (event_id, game_id, game_version_id, requires_jury_submission)
        REFERENCES game_versions(event_id, game_id, id, is_jury_submission),
    FOREIGN KEY (event_id, rubric_version, criterion_id, min_score, max_score)
        REFERENCES judging_criteria(event_id, rubric_version, id, min_score, max_score),
    CHECK ((status = 'approved') = (approved_at IS NOT NULL))
);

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
    placement integer NOT NULL CHECK (placement > 0),
    result_score numeric(12,4) CHECK (result_score >= 0),
    awarded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, award_key, game_id),
    FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id)
);

CREATE TABLE public_votes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL,
    game_id bigint NOT NULL,
    voter_user_id bigint NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT public_votes_event_voter_key UNIQUE (event_id, voter_user_id),
    FOREIGN KEY (event_id, game_id) REFERENCES games(event_id, id)
);

-- Kamusal tema sorgusu veritabanı saatine göre erken açıklamayı engeller.
CREATE VIEW revealed_jam_themes AS
SELECT t.event_id, t.title, t.description, t.reveal_at
FROM jam_themes t JOIN events e ON e.id = t.event_id
WHERE e.status IN ('published', 'archived') AND e.visibility = 'public'
  AND t.reveal_at <= statement_timestamp();

-- Takım üretim geçmişini duruma göre getirir.
CREATE INDEX team_generation_runs_event_idx ON team_generation_runs (event_id, status, created_at DESC);

-- Katılımcı rolüne bağlı yaratıcı girdileri bulur.
CREATE INDEX creative_inputs_member_idx ON creative_inputs (event_id, user_id, participant_role);

-- Üretimi başlatan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX team_generation_runs_creator_idx ON team_generation_runs (created_by);

-- Bir üretimdeki takımları bulur.
CREATE INDEX teams_run_idx ON teams (event_id, generation_run_id);

-- Takım logosunun dosya bağlantısını bulur.
CREATE INDEX teams_logo_idx ON teams (event_id, logo_file_id);

-- Bir etkinlikte kişiye tek aktif takım üyeliği verir.
CREATE UNIQUE INDEX team_members_active_idx ON team_members (event_id, user_id) WHERE left_at IS NULL;

-- Aktif ve ayrılmış takım üyelerini getirir.
CREATE INDEX team_members_team_idx ON team_members (event_id, team_id, left_at);

-- Katılımcının takım geçmişini bulur.
CREATE INDEX team_members_user_idx ON team_members (event_id, user_id, participant_role);

-- Kategori bazında takım dağılımını getirir.
CREATE INDEX team_members_category_idx ON team_members (event_id, category);

-- Üyeliği değiştiren hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX team_members_actor_idx ON team_members (changed_by);

-- Takım görevlerini duruma göre süzer.
CREATE INDEX team_tasks_team_idx ON team_tasks (event_id, team_id, status);

-- Bir kişiye atanmış görevleri bulur.
CREATE INDEX team_tasks_assignee_idx ON team_tasks (assignee_user_id);

-- Takımın geliştirme günlüğünü zaman sırasına koyar.
CREATE INDEX devlogs_team_idx ON devlogs (event_id, team_id, created_at DESC);

-- Günlük yazarının yabancı anahtar kontrolünü destekler.
CREATE INDEX devlogs_author_idx ON devlogs (author_user_id);

-- Etkinliğin açık destek kuyruğunu getirir.
CREATE INDEX support_requests_status_idx ON support_requests (event_id, status, created_at);

-- Takımın destek taleplerini getirir.
CREATE INDEX support_requests_team_idx ON support_requests (event_id, team_id);

-- Destek kaydını açan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX support_requests_opener_idx ON support_requests (opened_by);

-- Eğitmene atanan talepleri getirir.
CREATE INDEX support_requests_assignee_idx ON support_requests (assigned_to);

-- Yayınlanmış ve taslak oyunları etkinlik bazında süzer.
CREATE INDEX games_status_idx ON games (event_id, status);

-- Oyun başına jüriye sunulan tek sürümü zorunlu kılar.
CREATE UNIQUE INDEX game_versions_jury_idx ON game_versions (game_id) WHERE is_jury_submission;

-- Teslimi yapan hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX game_versions_submitter_idx ON game_versions (submitted_by);

-- Oyun sürümünde kullanılan dosya bağlantısını bulur.
CREATE INDEX game_version_assets_file_idx ON game_version_assets (event_id, file_id);

-- Oyun sürümüne bağlı dosyaları bulur.
CREATE INDEX game_version_assets_version_idx ON game_version_assets (event_id, game_version_id);

-- Jürinin etkinlikteki oyun atamalarını getirir.
CREATE INDEX judge_assignments_judge_idx ON judge_assignments (event_id, judge_user_id, judge_role);

-- Taslak ve onaylı jüri ilerlemesini getirir.
CREATE INDEX evaluations_status_idx ON evaluations (event_id, status, judge_user_id);

-- Atamaya bağlı değerlendirmeleri bulur.
CREATE INDEX evaluations_assignment_idx ON evaluations (event_id, game_id, judge_user_id, rubric_version);

-- Teslim sürümüne bağlı değerlendirmeleri bulur.
CREATE INDEX evaluations_version_idx ON evaluations (event_id, game_id, game_version_id, requires_jury_submission);

-- Kriterin değerlendirme satırlarını bulur.
CREATE INDEX evaluations_criterion_idx ON evaluations (event_id, rubric_version, criterion_id, min_score, max_score);

-- Oyunun etkinlikteki ödüllerini bulur.
CREATE INDEX awards_game_idx ON awards (event_id, game_id);

-- Oyun bazında oy sayımını destekler.
CREATE INDEX public_votes_game_idx ON public_votes (event_id, game_id);

-- Oy veren hesabın yabancı anahtar kontrolünü destekler.
CREATE INDEX public_votes_voter_idx ON public_votes (voter_user_id);

CREATE TRIGGER public_votes_append_only BEFORE UPDATE OR DELETE ON public_votes
FOR EACH ROW EXECUTE FUNCTION reject_history_change();
CREATE TRIGGER public_votes_no_truncate BEFORE TRUNCATE ON public_votes
FOR EACH STATEMENT EXECUTE FUNCTION reject_history_change();

COMMIT;
