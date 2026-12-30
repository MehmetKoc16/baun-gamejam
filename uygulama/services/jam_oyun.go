package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

type GameCreditItem struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Role       string `json:"role"`
}

type GameAssetView struct {
	ID               int64  `json:"id"`
	AssetType        string `json:"asset_type"`
	Position         int    `json:"position"`
	OriginalFilename string `json:"original_filename"`
	MimeType         string `json:"mime_type"`
	SizeBytes        int64  `json:"size_bytes"`
	URL              string `json:"url"`
}

type GameVersionView struct {
	ID               int64            `json:"id"`
	VersionNo        int              `json:"version_no"`
	SubmittedBy      *int64           `json:"submitted_by"`
	SubmittedByName  string           `json:"submitted_by_name"`
	SubmittedAt      *time.Time       `json:"submitted_at"`
	IsJurySubmission bool             `json:"is_jury_submission"`
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	Genre            string           `json:"genre"`
	Engine           string           `json:"engine"`
	Technologies     []string         `json:"technologies"`
	RepositoryURL    string           `json:"repository_url"`
	DownloadURL      string           `json:"download_url"`
	VideoURL         string           `json:"video_url"`
	PlayInstructions string           `json:"play_instructions"`
	Credits          []GameCreditItem `json:"credits"`
	HTML5BundleKey   string           `json:"-"`
	HasHTML5         bool             `json:"has_html5"`
	HTML5PlayURL     string           `json:"html5_play_url"`
	Assets           []GameAssetView  `json:"assets"`
}

type GameDraftInput struct {
	Title            string
	Description      string
	Genre            string
	Engine           string
	Technologies     []string
	RepositoryURL    string
	DownloadURL      string
	VideoURL         string
	PlayInstructions string
	Credits          []GameCreditItem
}

type TeamGameView struct {
	Event                       EventSummary      `json:"event"`
	TimeZone                    string            `json:"time_zone"`
	TeamID                      int64             `json:"team_id"`
	TeamName                    string            `json:"team_name"`
	TeamRepositoryURL           string            `json:"team_repository_url"`
	Members                     []TeamMemberView  `json:"members"`
	GameID                      *int64            `json:"game_id"`
	GameSlug                    string            `json:"game_slug"`
	GameStatus                  string            `json:"game_status"`
	PublishedAt                 *time.Time        `json:"published_at"`
	PublicURL                   string            `json:"public_url"`
	JamStartsAt                 time.Time         `json:"jam_starts_at"`
	EffectiveSubmissionDeadline time.Time         `json:"effective_submission_deadline"`
	ServerNow                   time.Time         `json:"server_now"`
	CanSubmit                   bool              `json:"can_submit"`
	CanSelectJury               bool              `json:"can_select_jury"`
	IsParticipant               bool              `json:"is_participant"`
	IsOrganizer                 bool              `json:"is_organizer"`
	Draft                       *GameVersionView  `json:"draft"`
	Versions                    []GameVersionView `json:"versions"`
}

type PublicGameView struct {
	Event       EventSummary    `json:"event"`
	TimeZone    string          `json:"time_zone"`
	TeamName    string          `json:"team_name"`
	GameID      int64           `json:"game_id"`
	GameSlug    string          `json:"game_slug"`
	PublishedAt time.Time       `json:"published_at"`
	Version     GameVersionView `json:"version"`
}

type HTML5BundleInfo struct {
	VersionID        int64
	EventID          int64
	GameID           int64
	GameStatus       string
	EventStatus      string
	IsJurySubmission bool
	IsPublic         bool
}

func slugifyGameTitle(title string) string {
	replacer := strings.NewReplacer(
		"Ç", "c", "ç", "c",
		"Ğ", "g", "ğ", "g",
		"İ", "i", "I", "i", "ı", "i",
		"Ö", "o", "ö", "o",
		"Ş", "s", "ş", "s",
		"Ü", "u", "ü", "u",
	)
	s := strings.ToLower(replacer.Replace(strings.TrimSpace(title)))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && (unicode.IsSpace(r) || r == '-' || r == '_') {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 64 {
		out = strings.TrimRight(out[:64], "-")
	}
	if out == "" {
		out = "oyun"
	}
	return out
}

func uniqueGameSlug(tx context.Context, eventID int64, title string) (string, error) {
	base := slugifyGameTitle(title)
	candidate := base
	for i := 2; i < 500; i++ {
		exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM games WHERE event_id = ? AND slug = ?)`, eventID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return "", fmt.Errorf("benzersiz oyun slug üretilemedi")
}

func loadGameVersionsWithAssets(ctx context.Context, eventID, gameID int64, assetURLPrefix string) ([]GameVersionView, error) {
	vRows, err := db.Select[struct {
		ID               int64
		VersionNo        int
		SubmittedBy      *int64
		SubmittedByName  string
		SubmittedAt      *time.Time
		IsJurySubmission bool
		Title            string
		Description      string
		Genre            string
		Engine           string
		TechnologiesJSON string
		RepositoryURL    string
		DownloadURL      string
		VideoURL         string
		PlayInstructions string
		CreditsJSON      string
		HTML5BundleKey   string
	}](ctx, `SELECT gv.id, gv.version_no, gv.submitted_by, coalesce(u.name, '') AS submitted_by_name,
		gv.submitted_at, gv.is_jury_submission, gv.title,
		coalesce(gv.description, '') AS description,
		coalesce(gv.genre, '') AS genre,
		coalesce(gv.engine, '') AS engine,
		coalesce(array_to_json(gv.technologies)::text, '[]') AS technologies_json,
		coalesce(gv.repository_url, '') AS repository_url,
		coalesce(gv.download_url, '') AS download_url,
		coalesce(gv.video_url, '') AS video_url,
		coalesce(gv.play_instructions, '') AS play_instructions,
		coalesce(gv.credits::text, '[]') AS credits_json,
		coalesce(gv.html5_bundle_key, '') AS html5_bundle_key
		FROM game_versions gv
		LEFT JOIN users u ON u.id = gv.submitted_by
		WHERE gv.event_id = ? AND gv.game_id = ?
		ORDER BY gv.version_no DESC`, eventID, gameID)
	if err != nil {
		return nil, err
	}

	aRows, err := db.Select[struct {
		ID               int64
		GameVersionID    int64
		AssetType        string
		Position         int
		OriginalFilename string
		MimeType         string
		SizeBytes        int64
	}](ctx, `SELECT a.id, a.game_version_id, a.asset_type, a.position,
		coalesce(a.original_filename, '') AS original_filename,
		f.mime_type, f.size_bytes
		FROM game_version_assets a
		JOIN files f ON f.event_id = a.event_id AND f.id = a.file_id
		JOIN game_versions gv ON gv.event_id = a.event_id AND gv.id = a.game_version_id
		WHERE a.event_id = ? AND gv.game_id = ?
		ORDER BY a.asset_type ASC, a.position ASC, a.id ASC`, eventID, gameID)
	if err != nil {
		return nil, err
	}

	assetsByVer := make(map[int64][]GameAssetView)
	for _, a := range aRows {
		assetsByVer[a.GameVersionID] = append(assetsByVer[a.GameVersionID], GameAssetView{
			ID:               a.ID,
			AssetType:        a.AssetType,
			Position:         a.Position,
			OriginalFilename: a.OriginalFilename,
			MimeType:         a.MimeType,
			SizeBytes:        a.SizeBytes,
			URL:              fmt.Sprintf("%s/%d", assetURLPrefix, a.ID),
		})
	}

	out := make([]GameVersionView, 0, len(vRows))
	for _, v := range vRows {
		var techs []string
		_ = json.Unmarshal([]byte(v.TechnologiesJSON), &techs)
		if techs == nil {
			techs = []string{}
		}
		var credits []GameCreditItem
		_ = json.Unmarshal([]byte(v.CreditsJSON), &credits)
		if credits == nil {
			credits = []GameCreditItem{}
		}
		assets := assetsByVer[v.ID]
		if assets == nil {
			assets = []GameAssetView{}
		}
		out = append(out, GameVersionView{
			ID:               v.ID,
			VersionNo:        v.VersionNo,
			SubmittedBy:      v.SubmittedBy,
			SubmittedByName:  v.SubmittedByName,
			SubmittedAt:      v.SubmittedAt,
			IsJurySubmission: v.IsJurySubmission,
			Title:            v.Title,
			Description:      v.Description,
			Genre:            v.Genre,
			Engine:           v.Engine,
			Technologies:     techs,
			RepositoryURL:    v.RepositoryURL,
			DownloadURL:      v.DownloadURL,
			VideoURL:         v.VideoURL,
			PlayInstructions: v.PlayInstructions,
			Credits:          credits,
			HTML5BundleKey:   v.HTML5BundleKey,
			HasHTML5:         v.HTML5BundleKey != "",
			Assets:           assets,
		})
	}
	return out, nil
}

func (Jam) TeamGameWorkspace(ctx context.Context, slug string, requestedTeamID int64) (TeamGameView, error) {
	access, err := resolveTeamAccess(ctx, slug, requestedTeamID)
	if err != nil {
		return TeamGameView{}, err
	}

	teamRow, err := db.SelectOne[struct {
		ID            int64
		Name          string
		RepositoryURL string
	}](ctx, `SELECT id, name, coalesce(repository_url, '') AS repository_url
		FROM teams WHERE event_id = ? AND id = ? AND archived_at IS NULL`, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamGameView{}, err
	}

	members, err := db.Select[TeamMemberView](ctx, `SELECT tm.id, tm.team_id, t.name AS team_name,
		tm.user_id, coalesce(em.public_name, u.name) AS public_name, tm.category,
		coalesce(tm.game_role, '') AS game_role, tm.joined_at, tm.left_at,
		coalesce(tm.departure_reason, '') AS departure_reason, actor.name AS changed_by_name
		FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
		JOIN users u ON u.id = tm.user_id
		JOIN users actor ON actor.id = tm.changed_by
		LEFT JOIN event_memberships em
			ON em.event_id = tm.event_id AND em.user_id = tm.user_id AND em.role = 'participant' AND em.revoked_at IS NULL
		WHERE tm.event_id = ? AND tm.team_id = ? AND tm.left_at IS NULL
		ORDER BY tm.category ASC, tm.id ASC`, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamGameView{}, err
	}
	if members == nil {
		members = []TeamMemberView{}
	}

	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, access.Event.ID)
	if err != nil {
		return TeamGameView{}, err
	}
	now := date.Now(ctx)

	view := TeamGameView{
		Event: EventSummary{
			ID:        access.Event.ID,
			Slug:      access.Event.Slug,
			Name:      access.Event.Name,
			EventYear: access.Event.EventYear,
			Status:    access.Event.Status,
		},
		TimeZone:                    eventTimeZone(ctx, access.Event.ID),
		TeamID:                      teamRow.ID,
		TeamName:                    teamRow.Name,
		TeamRepositoryURL:           teamRow.RepositoryURL,
		Members:                     members,
		JamStartsAt:                 access.Event.JamStartsAt,
		EffectiveSubmissionDeadline: deadline,
		ServerNow:                   now,
		CanSubmit:                   access.IsParticipant && access.Event.Status == models.EventPublished && !now.Before(access.Event.JamStartsAt) && now.Before(deadline),
		CanSelectJury:               access.IsParticipant && access.Event.Status == models.EventPublished && now.Before(deadline),
		IsParticipant:               access.IsParticipant,
		IsOrganizer:                 access.IsOrganizer,
		Versions:                    []GameVersionView{},
	}

	gameRow, err := db.SelectOne[struct {
		ID          int64
		Slug        string
		Status      string
		PublishedAt *time.Time
	}](ctx, `SELECT id, slug, status, published_at FROM games
		WHERE event_id = ? AND team_id = ?`, access.Event.ID, access.TeamID)
	if errors.Is(err, sql.ErrNoRows) {
		return view, nil
	}
	if err != nil {
		return TeamGameView{}, err
	}

	gid := gameRow.ID
	view.GameID = &gid
	view.GameSlug = gameRow.Slug
	view.GameStatus = gameRow.Status
	view.PublishedAt = gameRow.PublishedAt
	if gameRow.Status == models.GameStatusPublished {
		view.PublicURL = fmt.Sprintf("/etkinlikler/%s/oyunlar/%s", access.Event.Slug, gameRow.Slug)
	}

	assetPrefix := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun/dosyalar", access.Event.Slug, access.TeamID)
	allVersions, err := loadGameVersionsWithAssets(ctx, access.Event.ID, gameRow.ID, assetPrefix)
	if err != nil {
		return TeamGameView{}, err
	}
	for i := range allVersions {
		if allVersions[i].SubmittedAt == nil {
			v := allVersions[i]
			view.Draft = &v
		} else {
			view.Versions = append(view.Versions, allVersions[i])
		}
	}
	return view, nil
}

func cleanTechnologies(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool)
	for _, item := range raw {
		s := strings.TrimSpace(item)
		if s == "" {
			continue
		}
		if len([]rune(s)) > 60 || strings.ContainsRune(s, 0) {
			return nil, eventInput("technologies", "Her teknoloji adı en fazla 60 karakter olabilir.")
		}
		lower := strings.ToLower(s)
		if seen[lower] {
			continue
		}
		seen[lower] = true
		out = append(out, s)
		if len(out) > 20 {
			return nil, eventInput("technologies", "En fazla 20 teknoloji eklenebilir.")
		}
	}
	return out, nil
}

func validateCreditsForTeam(tx context.Context, eventID, teamID int64, raw []GameCreditItem) ([]GameCreditItem, error) {
	if len(raw) == 0 {
		return []GameCreditItem{}, nil
	}
	activeMembers, err := db.Select[struct {
		UserID     int64
		PublicName string
	}](tx, `SELECT tm.user_id, coalesce(em.public_name, u.name) AS public_name
		FROM team_members tm
		JOIN users u ON u.id = tm.user_id
		LEFT JOIN event_memberships em
			ON em.event_id = tm.event_id AND em.user_id = tm.user_id AND em.role = 'participant' AND em.revoked_at IS NULL
		WHERE tm.event_id = ? AND tm.team_id = ? AND tm.left_at IS NULL`, eventID, teamID)
	if err != nil {
		return nil, err
	}
	nameByID := make(map[int64]string, len(activeMembers))
	for _, m := range activeMembers {
		nameByID[m.UserID] = m.PublicName
	}

	seen := make(map[int64]bool, len(raw))
	clean := make([]GameCreditItem, 0, len(raw))
	for _, c := range raw {
		pubName, ok := nameByID[c.UserID]
		if !ok {
			return nil, eventInput("credits", "Oyun ekibinde yalnızca takımın aktif üyeleri yer alabilir.")
		}
		if seen[c.UserID] {
			return nil, eventInput("credits", "Aynı takım üyesi görev listesinde iki kez yer alamaz.")
		}
		seen[c.UserID] = true
		role := strings.TrimSpace(c.Role)
		if len([]rune(role)) > 120 || strings.ContainsRune(role, 0) {
			return nil, eventInput("credits", "Üye görevi en fazla 120 karakter olabilir.")
		}
		clean = append(clean, GameCreditItem{
			UserID:     c.UserID,
			PublicName: pubName,
			Role:       role,
		})
	}
	return clean, nil
}

func (Jam) SaveGameDraft(ctx context.Context, slug string, teamID int64, input GameDraftInput, info IstekBilgisi) (int64, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	genre := strings.TrimSpace(input.Genre)
	engine := strings.TrimSpace(input.Engine)
	playInstructions := strings.TrimSpace(input.PlayInstructions)

	if title == "" || len([]rune(title)) > 150 || strings.ContainsRune(title, 0) {
		return 0, eventInput("title", "Oyun başlığı 1 ile 150 karakter arasında olmalıdır.")
	}
	if len([]rune(description)) > 8000 || strings.ContainsRune(description, 0) {
		return 0, eventInput("description", "Oyun açıklaması en fazla 8000 karakter olabilir.")
	}
	if len([]rune(genre)) > 80 || strings.ContainsRune(genre, 0) {
		return 0, eventInput("genre", "Oyun türü en fazla 80 karakter olabilir.")
	}
	if len([]rune(engine)) > 80 || strings.ContainsRune(engine, 0) {
		return 0, eventInput("engine", "Oyun motoru en fazla 80 karakter olabilir.")
	}
	if len([]rune(playInstructions)) > 4000 || strings.ContainsRune(playInstructions, 0) {
		return 0, eventInput("play_instructions", "Oynanış talimatları en fazla 4000 karakter olabilir.")
	}

	repoURL, err := validateGitHubRepoURL("repository_url", input.RepositoryURL)
	if err != nil {
		return 0, err
	}
	downloadURL, err := validateSafeHTTPURL("download_url", input.DownloadURL)
	if err != nil {
		return 0, err
	}
	videoURL, err := validateSafeHTTPURL("video_url", input.VideoURL)
	if err != nil {
		return 0, err
	}
	techs, err := cleanTechnologies(input.Technologies)
	if err != nil {
		return 0, err
	}
	techsJSON, err := json.Marshal(techs)
	if err != nil {
		return 0, err
	}

	var versionID int64
	err = runWithDeadlockRetry(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Oyun taslağını yalnızca takımın aktif üyeleri düzenleyebilir."}
		}
		// Kilit sırası (KARARLAR.md): etkinlik -> oyun -> sürüm.
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		if access.Event.Status != models.EventPublished {
			return eventInput("status", "Oyun taslağı yalnızca yayındaki etkinlikte düzenlenebilir.")
		}
		deadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, access.Event.ID)
		if err != nil {
			return err
		}
		if !date.Now(tx).Before(deadline) {
			return &web.Error{Status: http.StatusForbidden, Message: "Teslim son tarihi geçtiği için taslak düzenlenemez."}
		}

		credits, err := validateCreditsForTeam(tx, access.Event.ID, access.TeamID, input.Credits)
		if err != nil {
			return err
		}
		creditsJSON, err := json.Marshal(credits)
		if err != nil {
			return err
		}

		gameID, err := db.SelectOne[int64](tx, `SELECT id FROM games WHERE event_id = ? AND team_id = ? FOR UPDATE`,
			access.Event.ID, access.TeamID)
		if errors.Is(err, sql.ErrNoRows) {
			gameSlug, err := uniqueGameSlug(tx, access.Event.ID, title)
			if err != nil {
				return err
			}
			gameID, err = db.SelectOne[int64](tx, `INSERT INTO games (event_id, team_id, slug, status)
				VALUES (?, ?, ?, 'draft') RETURNING id`, access.Event.ID, access.TeamID, gameSlug)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		draftID, err := db.SelectOne[int64](tx, `SELECT id FROM game_versions
			WHERE event_id = ? AND game_id = ? AND submitted_at IS NULL
			ORDER BY version_no DESC LIMIT 1 FOR UPDATE`, access.Event.ID, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			nextNo, err := db.SelectOne[int](tx, `SELECT COALESCE(MAX(version_no), 0) + 1
				FROM game_versions WHERE event_id = ? AND game_id = ?`, access.Event.ID, gameID)
			if err != nil {
				return err
			}
			draftID, err = db.SelectOne[int64](tx, `INSERT INTO game_versions
				(event_id, game_id, version_no, title, description, genre, engine, technologies,
				 repository_url, download_url, video_url, play_instructions, credits)
				VALUES (?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''),
					COALESCE((SELECT array_agg(v) FROM jsonb_array_elements_text(CAST(? AS jsonb)) AS t(v)), '{}'),
					NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), CAST(? AS jsonb))
				RETURNING id`,
				access.Event.ID, gameID, nextNo, title, description, genre, engine, string(techsJSON),
				repoURL, downloadURL, videoURL, playInstructions, string(creditsJSON))
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if _, err := db.Exec(tx, `UPDATE game_versions
				SET title = ?, description = NULLIF(?, ''), genre = NULLIF(?, ''), engine = NULLIF(?, ''),
					technologies = COALESCE((SELECT array_agg(v) FROM jsonb_array_elements_text(CAST(? AS jsonb)) AS t(v)), '{}'),
					repository_url = NULLIF(?, ''), download_url = NULLIF(?, ''), video_url = NULLIF(?, ''),
					play_instructions = NULLIF(?, ''), credits = CAST(? AS jsonb)
				WHERE event_id = ? AND id = ? AND submitted_at IS NULL`,
				title, description, genre, engine, string(techsJSON),
				repoURL, downloadURL, videoURL, playInstructions, string(creditsJSON),
				access.Event.ID, draftID); err != nil {
				return err
			}
		}

		versionID = draftID
		return auditScoped(tx, info, &access.User.ID, &draftID, &access.Event.ID, "oyun_taslagi_kaydedildi", "game_version",
			nil, &AuditState{GameID: &gameID, GameVersionID: &draftID})
	})
	return versionID, err
}

func (Jam) UploadGameAsset(ctx context.Context, slug string, teamID int64, assetType string, upload *web.Upload, info IstekBilgisi) (int64, error) {
	if upload == nil {
		return 0, eventInput("file", "Yüklenecek dosyayı seçin.")
	}
	assetType = strings.TrimSpace(assetType)
	switch assetType {
	case models.GameAssetCover, models.GameAssetScreenshot, models.GameAssetSource, models.GameAssetBuild, models.GameAssetHTML5:
	default:
		return 0, eventInput("asset_type", "Geçersiz dosya türü.")
	}

	// Önce erişim ve son tarih ön kontrolü (dosyayı boşa diske yazmamak için).
	access, err := resolveTeamAccess(ctx, slug, teamID)
	if err != nil {
		return 0, err
	}
	if !access.IsParticipant {
		return 0, &web.Error{Status: http.StatusForbidden, Message: "Dosyaları yalnızca takımın aktif üyeleri yükleyebilir."}
	}
	if access.Event.Status != models.EventPublished {
		return 0, eventInput("status", "Dosya yalnızca yayındaki etkinlikte yüklenebilir.")
	}
	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, access.Event.ID)
	if err != nil {
		return 0, err
	}
	if !date.Now(ctx).Before(deadline) {
		return 0, &web.Error{Status: http.StatusForbidden, Message: "Teslim son tarihi geçtiği için dosya yüklenemez."}
	}

	maxSize := int64(models.MaxGameArchiveBytes)
	if assetType == models.GameAssetCover || assetType == models.GameAssetScreenshot {
		maxSize = models.MaxGameImageBytes
	}
	if upload.Size <= 0 || upload.Size > maxSize {
		if maxSize == models.MaxGameImageBytes {
			return 0, eventInput("file", "Görsel dosyası en fazla 2 MB olabilir.")
		}
		return 0, eventInput("file", "Arşiv dosyası en fazla 15 MB olabilir.")
	}

	birak, err := agirDosyaBaslat(ctx, "file")
	if err != nil {
		return 0, err
	}
	defer birak()
	f, err := upload.Open()
	if err != nil {
		return 0, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err != nil {
		return 0, err
	}
	if len(data) == 0 || int64(len(data)) > maxSize {
		return 0, eventInput("file", "Dosya boyutu izin verilen sınırı aşıyor.")
	}

	var mimeType, ext string
	switch assetType {
	case models.GameAssetCover, models.GameAssetScreenshot:
		if err := rejectEICAR(data, "file"); err != nil {
			return 0, err
		}
		switch {
		case len(data) >= len(pngMagicHeader) && bytes.Equal(data[:len(pngMagicHeader)], pngMagicHeader):
			mimeType = "image/png"
			ext = ".png"
		case len(data) >= len(jpegMagicHeader) && bytes.Equal(data[:len(jpegMagicHeader)], jpegMagicHeader):
			mimeType = "image/jpeg"
			ext = ".jpg"
		default:
			return 0, eventInput("file", "Kapak ve ekran görüntüleri geçerli PNG veya JPEG olmalıdır.")
		}
	case models.GameAssetSource, models.GameAssetBuild, models.GameAssetHTML5:
		if strings.ToLower(filepath.Ext(upload.Name)) != ".zip" || len(data) < 4 || !bytes.Equal(data[:4], zipMagicHeader) {
			return 0, eventInput("file", "Kaynak kod, derleme ve HTML5 paketi geçerli bir .zip dosyası olmalıdır.")
		}
		policy := zipPolicySource
		if assetType == models.GameAssetBuild {
			policy = zipPolicyBuild
		} else if assetType == models.GameAssetHTML5 {
			policy = zipPolicyHTML5
		}
		if err := inspectZIP(data, policy, "file"); err != nil {
			return 0, err
		}
		mimeType = "application/zip"
		ext = ".zip"
	}

	var bundleKey string
	var bundleFiles []string
	var expandedBytes int64
	if assetType == models.GameAssetHTML5 {
		bundleKey, bundleFiles, expandedBytes, err = extractHTML5Zip(ctx, data)
		if err != nil {
			return 0, err
		}
	}

	sum := sha256.Sum256(data)
	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return 0, err
	}
	storageKey := fmt.Sprintf("games/%d/%d/%s%s", access.Event.ID, access.TeamID, hex.EncodeToString(rnd[:]), ext)
	if err := storage.From(ctx).Put(ctx, storageKey, data); err != nil {
		for _, k := range bundleFiles {
			_ = storage.From(ctx).Delete(ctx, k)
		}
		return 0, err
	}
	// Sıra, veritabanı kilitleri beklenmeden bırakılır.
	size := int64(len(data))
	data = nil
	birak()

	origName := sanitizeDownloadFilename(upload.Name, assetType+ext)
	var assetID int64

	err = runWithDeadlockRetry(ctx, func(tx context.Context) error {
		recheck, err := resolveTeamAccess(tx, slug, access.TeamID)
		if err != nil {
			return err
		}
		if !recheck.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Dosyaları yalnızca takımın aktif üyeleri yükleyebilir."}
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, recheck.Event.ID); err != nil {
			return err
		}
		gameID, err := db.SelectOne[int64](tx, `SELECT id FROM games WHERE event_id = ? AND team_id = ? FOR UPDATE`,
			recheck.Event.ID, recheck.TeamID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("file", "Dosya yüklemeden önce oyun taslağını kaydedin.")
		}
		if err != nil {
			return err
		}
		draft, err := db.SelectOne[struct {
			ID             int64
			HTML5BundleKey string
		}](tx, `SELECT id, COALESCE(html5_bundle_key, '') AS html5_bundle_key FROM game_versions
			WHERE event_id = ? AND game_id = ? AND submitted_at IS NULL
			ORDER BY version_no DESC LIMIT 1 FOR UPDATE`, recheck.Event.ID, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("file", "Aktif taslak sürüm bulunamadı; önce oyun bilgilerini kaydedin.")
		}
		if err != nil {
			return err
		}

		draftID := draft.ID
		ownerID := recheck.User.ID
		tid := recheck.TeamID
		fileID, err := insertFile(tx, fileRow{
			EventID:       recheck.Event.ID,
			OwnerUserID:   &ownerID,
			TeamID:        &tid,
			QuotaScope:    quotaScopeTeam,
			StorageKey:    storageKey,
			Visibility:    "private",
			MimeType:      mimeType,
			SizeBytes:     size,
			ExpandedBytes: expandedBytes,
			SHA256:        sum[:],
		}, "file")
		if err != nil {
			return err
		}

		var oldFileIDs []int64
		position := 1
		if assetType == models.GameAssetScreenshot {
			cnt, err := db.SelectOne[int](tx, `SELECT COUNT(*)::int FROM game_version_assets
				WHERE event_id = ? AND game_version_id = ? AND asset_type = 'screenshot'`, recheck.Event.ID, draftID)
			if err != nil {
				return err
			}
			if cnt >= 10 {
				return eventInput("file", "Bir sürümde en fazla 10 ekran görüntüsü olabilir.")
			}
			nextPos, err := db.SelectOne[int](tx, `SELECT COALESCE(MAX(position), 0) + 1 FROM game_version_assets
				WHERE event_id = ? AND game_version_id = ? AND asset_type = 'screenshot'`, recheck.Event.ID, draftID)
			if err != nil {
				return err
			}
			position = nextPos
		} else {
			// Tekil türlerde (cover, source, build, html5) önceki taslak kaydı değiştirilir.
			oldFileIDs, err = db.Select[int64](tx, `WITH removed AS (
				DELETE FROM game_version_assets WHERE event_id = ? AND game_version_id = ? AND asset_type = ? RETURNING file_id
			) SELECT DISTINCT file_id FROM removed ORDER BY file_id`, recheck.Event.ID, draftID, assetType)
			if err != nil {
				return err
			}
		}

		aid, err := db.SelectOne[int64](tx, `INSERT INTO game_version_assets
			(event_id, game_version_id, file_id, asset_type, position, original_filename)
			VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
			recheck.Event.ID, draftID, fileID, assetType, position, origName)
		if err != nil {
			return err
		}

		if assetType == models.GameAssetHTML5 {
			if _, err := db.Exec(tx, `UPDATE game_versions SET html5_bundle_key = ?
				WHERE event_id = ? AND id = ? AND submitted_at IS NULL`, bundleKey, recheck.Event.ID, draftID); err != nil {
				return err
			}
		}

		var oldBundleKey string
		if assetType == models.GameAssetHTML5 {
			oldBundleKey = draft.HTML5BundleKey
		}
		cleanDraftGameFiles(tx, recheck.Event.ID, oldFileIDs, oldBundleKey)
		assetID = aid
		return auditScoped(tx, info, &recheck.User.ID, &aid, &recheck.Event.ID, "oyun_dosyasi_yuklendi", "game_version_asset",
			nil, &AuditState{GameID: &gameID, GameVersionID: &draftID, FileID: &fileID})
	})
	if err != nil {
		_ = storage.From(ctx).Delete(ctx, storageKey)
		for _, k := range bundleFiles {
			_ = storage.From(ctx).Delete(ctx, k)
		}
		return 0, err
	}
	return assetID, nil
}

func (Jam) DeleteGameAsset(ctx context.Context, slug string, teamID, assetID int64, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Dosyaları yalnızca takımın aktif üyeleri silebilir."}
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		row, err := db.SelectOne[struct {
			GameID         int64
			GameVersionID  int64
			AssetType      string
			SubmittedAt    *time.Time
			HTML5BundleKey string
		}](tx, `SELECT g.id AS game_id, a.game_version_id, a.asset_type, gv.submitted_at,
			COALESCE(gv.html5_bundle_key, '') AS html5_bundle_key
			FROM game_version_assets a
			JOIN game_versions gv ON gv.event_id = a.event_id AND gv.id = a.game_version_id
			JOIN games g ON g.event_id = gv.event_id AND g.id = gv.game_id
			WHERE a.event_id = ? AND a.id = ? AND g.team_id = ? FOR UPDATE OF gv`, access.Event.ID, assetID, access.TeamID)
		if err != nil {
			return err
		}
		if row.SubmittedAt != nil {
			return &web.Error{Status: http.StatusForbidden, Message: "Teslim edilmiş sürümün dosyası silinemez."}
		}
		fileID, err := db.SelectOne[int64](tx, `DELETE FROM game_version_assets WHERE event_id = ? AND id = ? RETURNING file_id`,
			access.Event.ID, assetID)
		if err != nil {
			return err
		}
		var bundleKey string
		if row.AssetType == models.GameAssetHTML5 {
			bundleKey = row.HTML5BundleKey
			if _, err := db.Exec(tx, `UPDATE game_versions SET html5_bundle_key = NULL
				WHERE event_id = ? AND id = ? AND submitted_at IS NULL`, access.Event.ID, row.GameVersionID); err != nil {
				return err
			}
		}
		cleanDraftGameFiles(tx, access.Event.ID, []int64{fileID}, bundleKey)
		return auditScoped(tx, info, &access.User.ID, &assetID, &access.Event.ID, "oyun_dosyasi_silindi", "game_version_asset",
			nil, &AuditState{GameID: &row.GameID, GameVersionID: &row.GameVersionID})
	})
}

func deleteUnreferencedGameFile(tx context.Context, eventID, fileID int64) (string, error) {
	return db.TransactionValue(tx, func(tx context.Context) (string, error) {
		// FOR UPDATE, yeni yabancı anahtar başvurularını denetim bitene kadar bekletir.
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM files WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, fileID); err != nil {
			return "", err
		}
		return db.SelectOne[string](tx, `DELETE FROM files f WHERE f.event_id = ? AND f.id = ?
			AND NOT EXISTS (SELECT 1 FROM application_private_details r WHERE r.event_id = f.event_id AND r.transcript_file_id = f.id)
			AND NOT EXISTS (SELECT 1 FROM training_materials r WHERE r.event_id = f.event_id AND r.file_id = f.id)
			AND NOT EXISTS (SELECT 1 FROM teams r WHERE r.event_id = f.event_id AND r.logo_file_id = f.id)
			AND NOT EXISTS (SELECT 1 FROM game_version_assets r WHERE r.event_id = f.event_id AND r.file_id = f.id)
			AND NOT EXISTS (SELECT 1 FROM media_posts r WHERE r.event_id = f.event_id AND f.id IN (r.image_file_id, r.thumb_file_id))
			AND NOT EXISTS (SELECT 1 FROM event_visual_themes r WHERE r.event_id = f.event_id AND f.id IN (r.logo_file_id, r.cover_file_id, r.background_file_id))
			AND NOT EXISTS (SELECT 1 FROM sponsors r WHERE r.event_id = f.event_id AND r.logo_file_id = f.id)
			AND NOT EXISTS (SELECT 1 FROM finance_entry_receipts r WHERE r.event_id = f.event_id AND r.file_id = f.id)
			RETURNING f.storage_key`, eventID, fileID)
	})
}

func cleanDraftGameFiles(tx context.Context, eventID int64, fileIDs []int64, bundleKey string) {
	type removedFile struct {
		id  int64
		key string
	}
	var removed []removedFile
	for _, id := range fileIDs {
		key, err := deleteUnreferencedGameFile(tx, eventID, id)
		switch {
		case err == nil:
			removed = append(removed, removedFile{id: id, key: key})
		case !errors.Is(err, sql.ErrNoRows):
			slog.WarnContext(tx, "Taslak oyun dosyası temizlenemedi", "file_id", id, "error", err)
		}
	}
	if len(removed) == 0 {
		return
	}
	if bundleKey != "" {
		// Açılmış paketi başka bir sürüm (ör. teslim edilmiş olan) kullanıyorsa dokunma.
		used, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM game_versions WHERE html5_bundle_key = ?)`, bundleKey)
		if err != nil || used {
			bundleKey = ""
		}
	}
	err := db.AfterCommit(tx, func(ctx context.Context) error {
		ctx = context.WithoutCancel(ctx)
		disk := storage.From(ctx)
		for _, file := range removed {
			if err := disk.Delete(ctx, file.key); err != nil {
				slog.WarnContext(ctx, "Taslak oyun dosyası depolamadan silinemedi", "file_id", file.id, "error", err)
			}
		}
		if bundleKey != "" && len(removed) == len(fileIDs) {
			raw, err := hex.DecodeString(bundleKey)
			if err != nil || len(raw) != 24 {
				slog.WarnContext(ctx, "Taslak HTML5 paket anahtarı geçersiz", "event_id", eventID)
				return nil
			}
			if err := disk.DeleteDirectory(ctx, strings.TrimSuffix(HTML5BundleStorageKey(bundleKey, ""), "/")); err != nil {
				slog.WarnContext(ctx, "Taslak HTML5 paketi depolamadan silinemedi", "event_id", eventID, "error", err)
			}
		}
		return nil
	})
	if err != nil {
		slog.WarnContext(tx, "Taslak oyun dosyalarının depolama temizliği kaydedilemedi", "event_id", eventID, "error", err)
	}
}

// GameSubmission teslimin sonucudur. JuryVersionNo, teslimden sonra jürinin göreceği sürümdür;
// VersionNo'dan küçükse takım yeni sürümü ayrıca seçmelidir.
type GameSubmission struct {
	VersionID     int64
	VersionNo     int
	JuryVersionNo int
}

// SubmitGameVersion taslağı teslim eder. Oynanabilir içerik (oyun dosyası ya da indirme bağlantısı)
// şarttır. Jüri sürümü henüz yoksa bu teslim jüri sürümü olur: seçmeyi unutan takımın oyunu
// değerlendirme dışında kalmasın. Var olan seçim değişmez; onu yalnız takım ya da organizatör değiştirir.
func (Jam) SubmitGameVersion(ctx context.Context, slug string, teamID int64, info IstekBilgisi) (GameSubmission, error) {
	var submitted GameSubmission
	err := runWithDeadlockRetry(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Oyun teslimini yalnızca takımın aktif üyeleri yapabilir."}
		}
		// Kilit sırası (KARARLAR.md): etkinlik -> oyun -> sürüm.
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		if access.Event.Status != models.EventPublished {
			return &web.Error{Status: http.StatusForbidden, Message: "Oyun teslimi yalnızca yayındaki etkinlikte yapılabilir."}
		}
		deadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, access.Event.ID)
		if err != nil {
			return err
		}
		now := date.Now(tx)
		if now.Before(access.Event.JamStartsAt) || !now.Before(deadline) {
			return &web.Error{Status: http.StatusForbidden, Message: "Oyun teslim penceresi kapalı; son tarihten sonra teslim yapılamaz."}
		}

		gameID, err := db.SelectOne[int64](tx, `SELECT id FROM games WHERE event_id = ? AND team_id = ? FOR UPDATE`,
			access.Event.ID, access.TeamID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("title", "Teslim etmeden önce oyun taslağını kaydedin.")
		}
		if err != nil {
			return err
		}
		draft, err := db.SelectOne[struct {
			ID        int64
			VersionNo int
			Playable  bool
		}](tx, `SELECT v.id, v.version_no, (v.download_url IS NOT NULL OR EXISTS (SELECT 1 FROM game_version_assets a
				WHERE a.event_id = v.event_id AND a.game_version_id = v.id AND a.asset_type IN ('build', 'html5'))) AS playable
			FROM game_versions v
			WHERE v.event_id = ? AND v.game_id = ? AND v.submitted_at IS NULL
			ORDER BY v.version_no DESC LIMIT 1 FOR UPDATE`, access.Event.ID, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("title", "Teslim edilecek bir taslak sürüm bulunamadı.")
		}
		if err != nil {
			return err
		}

		if !draft.Playable {
			return eventInput("game_file", "Teslim için oyun derlemesi veya HTML5 paketi yükleyin ya da indirme bağlantısı ekleyip taslağı kaydedin.")
		}

		juryNo, err := db.SelectOne[int](tx, `SELECT version_no FROM game_versions
			WHERE event_id = ? AND game_id = ? AND is_jury_submission`, access.Event.ID, gameID)
		firstChoice := errors.Is(err, sql.ErrNoRows)
		if err != nil && !firstChoice {
			return err
		}
		if firstChoice {
			juryNo = draft.VersionNo
		}
		if _, err := db.Exec(tx, `UPDATE game_versions SET submitted_by = ?, submitted_at = ?, is_jury_submission = ?
			WHERE event_id = ? AND id = ?`, access.User.ID, now, firstChoice, access.Event.ID, draft.ID); err != nil {
			return err
		}

		submitted = GameSubmission{VersionID: draft.ID, VersionNo: draft.VersionNo, JuryVersionNo: juryNo}
		vno := draft.VersionNo
		if firstChoice {
			if err := auditScoped(tx, info, &access.User.ID, &draft.ID, &access.Event.ID, "juri_surumu_secildi", "game_version",
				nil, &AuditState{GameID: &gameID, GameVersionID: &draft.ID, VersionNo: &vno}); err != nil {
				return err
			}
		}
		return auditScoped(tx, info, &access.User.ID, &draft.ID, &access.Event.ID, "oyun_teslim_edildi", "game_version",
			nil, &AuditState{GameID: &gameID, GameVersionID: &draft.ID, VersionNo: &vno})
	})
	return submitted, err
}

func selectJuryVersionTx(tx context.Context, eventID, gameID, versionID int64) (int, error) {
	if _, err := db.SelectOne[int64](tx, `SELECT id FROM game_versions
		WHERE event_id = ? AND game_id = ? ORDER BY id ASC FOR UPDATE`, eventID, gameID); err != nil {
		return 0, err
	}
	target, err := db.SelectOne[struct {
		VersionNo        int
		SubmittedAt      *time.Time
		IsJurySubmission bool
	}](tx, `SELECT version_no, submitted_at, is_jury_submission FROM game_versions
		WHERE event_id = ? AND game_id = ? AND id = ?`, eventID, gameID, versionID)
	if err != nil {
		return 0, err
	}
	if target.SubmittedAt == nil {
		return 0, eventInput("version", "Yalnızca teslim edilmiş bir sürüm jüri sürümü olarak seçilebilir.")
	}
	if target.IsJurySubmission {
		return target.VersionNo, nil
	}
	locked, err := db.SelectOne[bool](tx, `SELECT
		EXISTS (SELECT 1 FROM evaluations WHERE event_id = ? AND game_id = ?)
		OR EXISTS (SELECT 1 FROM awards a JOIN events e ON e.id = a.event_id
			WHERE a.event_id = ? AND a.game_id = ? AND e.results_publish_at <= ?)`,
		eventID, gameID, eventID, gameID, date.Now(tx))
	if err != nil {
		return 0, err
	}
	if locked {
		return 0, eventInput("version", "Değerlendirilen veya ödülü açıklanan oyunun jüri sürümü değiştirilemez.")
	}

	if _, err := db.Exec(tx, `UPDATE game_versions SET is_jury_submission = false
		WHERE event_id = ? AND game_id = ? AND is_jury_submission`, eventID, gameID); err != nil {
		return 0, err
	}
	if _, err := db.Exec(tx, `UPDATE game_versions SET is_jury_submission = true
		WHERE event_id = ? AND game_id = ? AND id = ?`, eventID, gameID, versionID); err != nil {
		return 0, err
	}
	return target.VersionNo, nil
}

func (Jam) SelectJuryVersionByTeam(ctx context.Context, slug string, teamID, versionID int64, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		access, err := resolveTeamAccess(tx, slug, teamID)
		if err != nil {
			return err
		}
		if !access.IsParticipant {
			return &web.Error{Status: http.StatusForbidden, Message: "Jüri sürümünü yalnızca takımın aktif üyeleri seçebilir."}
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, access.Event.ID); err != nil {
			return err
		}
		if access.Event.Status != models.EventPublished {
			return &web.Error{Status: http.StatusForbidden, Message: "Jüri sürümü yalnızca yayındaki etkinlikte seçilebilir."}
		}
		deadline, err := (Jam{}).EffectiveSubmissionDeadline(tx, access.Event.ID)
		if err != nil {
			return err
		}
		if !date.Now(tx).Before(deadline) {
			return &web.Error{Status: http.StatusForbidden, Message: "Teslim son tarihi geçtiği için jüri sürümü artık değiştirilemez."}
		}

		gameID, err := db.SelectOne[int64](tx, `SELECT id FROM games WHERE event_id = ? AND team_id = ? FOR UPDATE`,
			access.Event.ID, access.TeamID)
		if err != nil {
			return err
		}
		vno, err := selectJuryVersionTx(tx, access.Event.ID, gameID, versionID)
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &versionID, &access.Event.ID, "juri_surumu_secildi", "game_version",
			nil, &AuditState{GameID: &gameID, GameVersionID: &versionID, VersionNo: &vno})
	})
}

func (Jam) SelectJuryVersionByOrganizer(ctx context.Context, eventID, gameID, versionID int64, reason string, info IstekBilgisi) error {
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
		return eventInput("reason", "Organizatör jüri sürümü seçimi için gerekçe zorunludur (en fazla 500 karakter).")
	}
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status != models.EventPublished {
			return eventInput("status", "Jüri sürümü yalnızca yayındaki etkinlikte değiştirilebilir.")
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM games WHERE event_id = ? AND id = ? FOR UPDATE`,
			eventID, gameID); err != nil {
			return err
		}
		vno, err := selectJuryVersionTx(tx, eventID, gameID, versionID)
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &versionID, &eventID, "juri_surumu_organizator_secti", "game_version",
			nil, &AuditState{GameID: &gameID, GameVersionID: &versionID, VersionNo: &vno, Reason: reason})
	})
}

func (Jam) PublishGame(ctx context.Context, eventID, gameID int64, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		actor := models.CurrentUser(tx)
		if actor == nil || !actor.IsActive {
			return sql.ErrNoRows
		}
		// Yetki matrisi: "Oyun yayınla" -> Sistem yöneticisi (T) veya etkinliğin organizatörü (E, Z).
		if !actor.IsSystemAdmin {
			isOrg, err := models.IsEventOrganizer(tx, actor, eventID)
			if err != nil {
				return err
			}
			if !isOrg {
				return sql.ErrNoRows
			}
		}

		event, err := db.SelectOne[models.Event](tx, "SELECT "+eventColumns+" FROM events WHERE id = ? FOR SHARE", eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte oyun yayınlanamaz.")
		}
		if event.Status != models.EventPublished {
			return eventInput("status", "Yalnızca yayındaki etkinlikte oyun yayınlanabilir.")
		}

		game, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM games WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, gameID)
		if err != nil {
			return err
		}
		juryVerID, err := db.SelectOne[int64](tx, `SELECT id FROM game_versions
			WHERE event_id = ? AND game_id = ? AND is_jury_submission`, eventID, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("game", "Oyun yayınlanmadan önce jüri sürümü seçilmiş olmalıdır.")
		}
		if err != nil {
			return err
		}

		if _, err := db.Exec(tx, `UPDATE games SET status = 'published', published_at = COALESCE(published_at, ?)
			WHERE event_id = ? AND id = ?`, date.Now(tx), eventID, gameID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &gameID, &eventID, "oyun_yayinlandi", "game",
			&AuditState{GameID: &gameID, GameStatus: game.Status},
			&AuditState{GameID: &gameID, GameStatus: models.GameStatusPublished, GameVersionID: &juryVerID})
	})
}

func (Jam) PublicGamePage(ctx context.Context, eventSlug, gameSlug string) (PublicGameView, error) {
	row, err := db.SelectOne[struct {
		EventID     int64
		EventSlug   string
		EventName   string
		EventYear   int
		EventStatus string
		TeamName    string
		GameID      int64
		GameSlug    string
		PublishedAt time.Time
		JuryVerID   int64
	}](ctx, `SELECT e.id AS event_id, e.slug AS event_slug, e.name AS event_name, e.event_year, e.status AS event_status,
		t.name AS team_name, g.id AS game_id, g.slug AS game_slug, g.published_at, gv.id AS jury_ver_id
		FROM games g
		JOIN events e ON e.id = g.event_id
		JOIN teams t ON t.event_id = g.event_id AND t.id = g.team_id
		JOIN game_versions gv ON gv.event_id = g.event_id AND gv.game_id = g.id AND gv.is_jury_submission
		WHERE e.slug = ? AND g.slug = ?
		  AND e.status IN ('published', 'archived') AND e.visibility = 'public'
		  AND g.status = 'published'`, eventSlug, gameSlug)
	if err != nil {
		return PublicGameView{}, err
	}

	assetPrefix := fmt.Sprintf("/etkinlikler/%s/oyunlar/%s/dosyalar", row.EventSlug, row.GameSlug)
	versions, err := loadGameVersionsWithAssets(ctx, row.EventID, row.GameID, assetPrefix)
	if err != nil {
		return PublicGameView{}, err
	}
	var juryVersion *GameVersionView
	for i := range versions {
		if versions[i].ID == row.JuryVerID {
			v := versions[i]
			juryVersion = &v
			break
		}
	}
	if juryVersion == nil {
		return PublicGameView{}, sql.ErrNoRows
	}

	return PublicGameView{
		Event: EventSummary{
			ID:        row.EventID,
			Slug:      row.EventSlug,
			Name:      row.EventName,
			EventYear: row.EventYear,
			Status:    row.EventStatus,
		},
		TimeZone:    eventTimeZone(ctx, row.EventID),
		TeamName:    row.TeamName,
		GameID:      row.GameID,
		GameSlug:    row.GameSlug,
		PublishedAt: row.PublishedAt,
		Version:     *juryVersion,
	}, nil
}

func (Jam) TeamGameAssetFile(ctx context.Context, slug string, teamID, assetID int64) (storageKey, mimeType, filename, assetType string, err error) {
	access, err := resolveTeamAccess(ctx, slug, teamID)
	if err != nil {
		return "", "", "", "", err
	}
	row, err := db.SelectOne[struct {
		StorageKey       string
		MimeType         string
		OriginalFilename string
		AssetType        string
	}](ctx, `SELECT f.storage_key, f.mime_type, coalesce(a.original_filename, '') AS original_filename, a.asset_type
		FROM game_version_assets a
		JOIN files f ON f.event_id = a.event_id AND f.id = a.file_id
		JOIN game_versions gv ON gv.event_id = a.event_id AND gv.id = a.game_version_id
		JOIN games g ON g.event_id = gv.event_id AND g.id = gv.game_id
		WHERE a.event_id = ? AND a.id = ? AND g.team_id = ?`, access.Event.ID, assetID, access.TeamID)
	if err != nil {
		return "", "", "", "", err
	}
	return row.StorageKey, row.MimeType, row.OriginalFilename, row.AssetType, nil
}

func (Jam) PublicGameAssetFile(ctx context.Context, eventSlug, gameSlug string, assetID int64) (storageKey, mimeType, filename, assetType string, err error) {
	row, err := db.SelectOne[struct {
		StorageKey       string
		MimeType         string
		OriginalFilename string
		AssetType        string
	}](ctx, `SELECT f.storage_key, f.mime_type, coalesce(a.original_filename, '') AS original_filename, a.asset_type
		FROM game_version_assets a
		JOIN files f ON f.event_id = a.event_id AND f.id = a.file_id
		JOIN game_versions gv ON gv.event_id = a.event_id AND gv.id = a.game_version_id AND gv.is_jury_submission
		JOIN games g ON g.event_id = gv.event_id AND g.id = gv.game_id AND g.status = 'published'
		JOIN events e ON e.id = g.event_id AND e.status IN ('published', 'archived') AND e.visibility = 'public'
		WHERE e.slug = ? AND g.slug = ? AND a.id = ?`, eventSlug, gameSlug, assetID)
	if err != nil {
		return "", "", "", "", err
	}
	return row.StorageKey, row.MimeType, row.OriginalFilename, row.AssetType, nil
}

func (Jam) ResolveHTML5Bundle(ctx context.Context, bundleKey string) (HTML5BundleInfo, error) {
	row, err := db.SelectOne[struct {
		VersionID        int64
		EventID          int64
		GameID           int64
		GameStatus       string
		EventStatus      string
		EventVisibility  string
		IsJurySubmission bool
	}](ctx, `SELECT gv.id AS version_id, gv.event_id, gv.game_id,
		g.status AS game_status, e.status AS event_status, e.visibility AS event_visibility,
		gv.is_jury_submission
		FROM game_versions gv
		JOIN games g ON g.event_id = gv.event_id AND g.id = gv.game_id
		JOIN events e ON e.id = g.event_id
		WHERE gv.html5_bundle_key = ?`, bundleKey)
	if err != nil {
		return HTML5BundleInfo{}, err
	}
	isPublic := row.GameStatus == models.GameStatusPublished &&
		row.IsJurySubmission &&
		row.EventVisibility == models.EventPublic &&
		(row.EventStatus == models.EventPublished || row.EventStatus == models.EventArchived)
	return HTML5BundleInfo{
		VersionID:        row.VersionID,
		EventID:          row.EventID,
		GameID:           row.GameID,
		GameStatus:       row.GameStatus,
		EventStatus:      row.EventStatus,
		IsJurySubmission: row.IsJurySubmission,
		IsPublic:         isPublic,
	}, nil
}
