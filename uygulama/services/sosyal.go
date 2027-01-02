package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Sosyal struct{}

const mediaWallPageSize = 60

// Etkinliğe özel içeriği görebilen ve paylaşım yapabilen roller; başvuru sahibi ve
// ziyaretçi yalnız herkese açık, onaylanmış içeriği görür.
var mediaMemberRoles = []string{models.EventOrganizer, models.EventInstructor, models.EventAssistantInstructor,
	models.EventJudge, models.EventParticipant}

type sosyalErisim struct {
	Event         models.Event
	User          *models.User
	IsMember      bool
	IsOrganizer   bool
	IsManager     bool
	IsParticipant bool
	OwnTeamID     int64
}

// SeesEventOnly etkinliğe özel (visibility = 'event') paylaşımları görebilenleri belirtir.
func (a sosyalErisim) SeesEventOnly() bool { return a.IsMember || a.IsManager }

func (a sosyalErisim) userID() int64 {
	if a.User == nil {
		return 0
	}
	return a.User.ID
}

func resolveSosyalErisim(ctx context.Context, slug string) (sosyalErisim, error) {
	ev, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE slug = ?", slug)
	if err != nil {
		return sosyalErisim{}, err
	}
	access := sosyalErisim{Event: ev}
	if user := models.CurrentUser(ctx); user != nil && user.IsActive {
		access.User = user
		if access.IsOrganizer, err = models.IsEventOrganizer(ctx, user, ev.ID); err != nil {
			return sosyalErisim{}, err
		}
		if access.IsMember, err = models.HasEventRole(ctx, user, ev.ID, mediaMemberRoles...); err != nil {
			return sosyalErisim{}, err
		}
		if access.IsParticipant, err = models.HasEventRole(ctx, user, ev.ID, models.EventParticipant); err != nil {
			return sosyalErisim{}, err
		}
		access.IsManager = access.IsOrganizer || user.IsSystemAdmin
		if access.IsParticipant {
			teamID, err := db.SelectOne[int64](ctx, `SELECT tm.team_id FROM team_members tm
				JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
				WHERE tm.event_id = ? AND tm.user_id = ? AND tm.left_at IS NULL AND t.archived_at IS NULL
				LIMIT 1`, ev.ID, user.ID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return sosyalErisim{}, err
			}
			access.OwnTeamID = teamID
		}
	}
	if ev.Status == models.EventDraft && !access.IsManager {
		return sosyalErisim{}, sql.ErrNoRows
	}
	if !access.SeesEventOnly() && ev.Visibility != models.EventPublic {
		return sosyalErisim{}, sql.ErrNoRows
	}
	return access, nil
}

func requireMediaMember(access sosyalErisim) error {
	if access.User == nil || !access.IsMember {
		return &web.Error{Status: http.StatusForbidden, Message: "Bu işlem yalnız etkinlik üyelerine açıktır."}
	}
	if access.Event.Status != models.EventPublished {
		return &web.Error{Status: http.StatusForbidden, Message: "Sosyal alan yalnız yayındaki etkinlikte kullanılabilir."}
	}
	return nil
}

type MediaTagView struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
}

type MediaPostView struct {
	ID           int64          `json:"id"`
	Kind         string         `json:"kind"`
	Caption      string         `json:"caption"`
	LinkURL      string         `json:"link_url"`
	ImageURL     string         `json:"image_url"`
	ThumbURL     string         `json:"thumb_url"`
	Width        *int           `json:"width"`
	Height       *int           `json:"height"`
	Visibility   string         `json:"visibility"`
	Status       string         `json:"status"`
	StatusReason string         `json:"status_reason"`
	TeamID       *int64         `json:"team_id"`
	TeamName     string         `json:"team_name"`
	AuthorName   string         `json:"author_name"`
	CreatedAt    time.Time      `json:"created_at"`
	ApprovedAt   *time.Time     `json:"approved_at"`
	LikeCount    int            `json:"like_count"`
	CommentCount int            `json:"comment_count"`
	Liked        bool           `json:"liked"`
	Tags         []MediaTagView `json:"tags"`
}

type MediaWallFilter struct {
	Kind     string
	TeamID   int64
	PersonID int64
	AlbumID  int64
	Date     string // YYYY-AA-GG, etkinliğin saat diliminde
}

type MediaFilterOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type MediaWallView struct {
	Event         EventSummary        `json:"event"`
	TimeZone      string              `json:"time_zone"`
	IsPublicEvent bool                `json:"is_public_event"`
	SeesEventOnly bool                `json:"sees_event_only"`
	CanPost       bool                `json:"can_post"`
	CanInteract   bool                `json:"can_interact"`
	CanModerate   bool                `json:"can_moderate"`
	PreModeration bool                `json:"pre_moderation"`
	Teams         []MediaFilterOption `json:"teams"`
	PostableTeams []MediaFilterOption `json:"postable_teams"`
	People        []MediaFilterOption `json:"people"`
	Members       []MediaFilterOption `json:"members"`
	MyPosts       []MediaPostView     `json:"my_posts"`
}

// archiveHiddenSQL arşivlenmiş etkinlikte adının görünmesine izin vermemiş katılımcıyı belirtir;
// arşiv sayfasındaki kuralın paylaşım, etiket ve yorumlardaki karşılığıdır.
func archiveHiddenSQL(eventID, userID string) string {
	return `EXISTS (SELECT 1 FROM events ae JOIN event_memberships am ON am.event_id = ae.id AND am.role = 'participant'
		JOIN users au ON au.id = am.user_id
		WHERE ae.id = ` + eventID + ` AND ae.status = 'archived' AND am.user_id = ` + userID + ` AND NOT au.archive_name_consent)`
}

var mediaPostSelect = `SELECT p.id, p.kind, p.caption, coalesce(p.link_url, '') AS link_url, p.width, p.height,
	p.visibility, p.status, coalesce(p.status_reason, '') AS status_reason, p.team_id, coalesce(t.name, '') AS team_name,
	CASE WHEN ` + archiveHiddenSQL("p.event_id", "p.author_user_id") + ` THEN 'Etkinlik üyesi'
		ELSE coalesce(author.public_name, 'Etkinlik ekibi') END AS author_name, p.created_at,
	CASE WHEN p.status = 'approved' THEN p.moderated_at END AS approved_at,
	(SELECT count(*) FROM media_likes l WHERE l.post_id = p.id)::int AS like_count,
	(SELECT count(*) FROM media_comments c WHERE c.post_id = p.id AND c.hidden_at IS NULL)::int AS comment_count,
	EXISTS (SELECT 1 FROM media_likes l WHERE l.post_id = p.id AND l.user_id = ?) AS liked
	FROM (SELECT mp.* FROM media_posts mp WHERE NOT EXISTS (SELECT 1 FROM archive_removals ar
  WHERE ar.event_id = mp.event_id AND ar.item_kind = 'media' AND ar.item_id = mp.id)) p
 LEFT JOIN teams t ON t.event_id = p.event_id AND t.id = p.team_id
	LEFT JOIN LATERAL (SELECT m.public_name FROM event_memberships m
		WHERE m.event_id = p.event_id AND m.user_id = p.author_user_id
		ORDER BY (m.revoked_at IS NULL) DESC, m.id DESC LIMIT 1) author ON true `

// visibleMediaCondition onaylı paylaşımı izleyicinin kapsamıyla sınırlar; etkinliğe
// özel paylaşımlar yalnız üyelere ve yöneticilere döner.
const visibleMediaCondition = `p.status = 'approved' AND (p.visibility = 'public' OR ?)`

func mediaURLs(slug string, posts []MediaPostView) {
	for i := range posts {
		posts[i].Tags = []MediaTagView{}
		if posts[i].Status == models.MediaStatusApproved {
			posts[i].StatusReason = ""
		}
		if posts[i].Kind == models.MediaKindImage {
			base := fmt.Sprintf("/etkinlikler/%s/medya/%d", slug, posts[i].ID)
			posts[i].ImageURL = base + "/gorsel"
			posts[i].ThumbURL = base + "/kucuk"
		}
	}
}

func attachMediaTags(ctx context.Context, eventID int64, posts []MediaPostView) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]int64, len(posts))
	index := make(map[int64]int, len(posts))
	for i, p := range posts {
		ids[i] = p.ID
		index[p.ID] = i
	}
	rows, err := db.Select[struct {
		PostID     int64
		UserID     int64
		PublicName string
	}](ctx, `SELECT tg.post_id, tg.user_id, CASE WHEN `+archiveHiddenSQL("tg.event_id", "tg.user_id")+` THEN 'Etkinlik üyesi'
			ELSE coalesce(m.public_name, 'Etkinlik üyesi') END AS public_name
		FROM media_person_tags tg
		LEFT JOIN LATERAL (SELECT public_name FROM event_memberships em
			WHERE em.event_id = tg.event_id AND em.user_id = tg.user_id AND em.revoked_at IS NULL
			ORDER BY em.id DESC LIMIT 1) m ON true
		WHERE tg.event_id = ? AND tg.post_id = ANY(?)
		ORDER BY tg.post_id, public_name`, eventID, ids)
	if err != nil {
		return err
	}
	for _, row := range rows {
		i := index[row.PostID]
		posts[i].Tags = append(posts[i].Tags, MediaTagView{UserID: row.UserID, PublicName: row.PublicName})
	}
	return nil
}

func eventSummaryOf(ev models.Event) EventSummary {
	return EventSummary{ID: ev.ID, Slug: ev.Slug, Name: ev.Name, EventYear: ev.EventYear, Status: ev.Status}
}

func mediaSettings(ctx context.Context, eventID int64) (preModeration bool, dailyLimit int, err error) {
	rows, err := db.Select[struct {
		SettingKey string
		Value      string
	}](ctx, `SELECT setting_key, value::text AS value FROM event_settings
		WHERE event_id = ? AND setting_key IN ('medya_on_onay', 'medya_gunluk_sinir')`, eventID)
	if err != nil {
		return false, 0, err
	}
	preModeration, dailyLimit = true, models.DefaultMediaDailyLimit
	for _, row := range rows {
		switch row.SettingKey {
		case "medya_on_onay":
			_ = json.Unmarshal([]byte(row.Value), &preModeration)
		case "medya_gunluk_sinir":
			_ = json.Unmarshal([]byte(row.Value), &dailyLimit)
		}
	}
	return preModeration, dailyLimit, nil
}

func (Sosyal) Wall(ctx context.Context, slug string) (MediaWallView, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return MediaWallView{}, err
	}
	ev := access.Event
	preModeration, _, err := mediaSettings(ctx, ev.ID)
	if err != nil {
		return MediaWallView{}, err
	}
	view := MediaWallView{
		Event:         eventSummaryOf(ev),
		TimeZone:      eventTimeZone(ctx, ev.ID),
		IsPublicEvent: ev.Visibility == models.EventPublic,
		SeesEventOnly: access.SeesEventOnly(),
		CanPost:       requireMediaMember(access) == nil,
		CanInteract:   requireMediaMember(access) == nil,
		CanModerate:   access.IsManager,
		PreModeration: preModeration,
		Teams:         []MediaFilterOption{},
		PostableTeams: []MediaFilterOption{},
		People:        []MediaFilterOption{},
		Members:       []MediaFilterOption{},
		MyPosts:       []MediaPostView{},
	}
	teams, err := db.Select[MediaFilterOption](ctx, `SELECT id, name FROM teams
		WHERE event_id = ? AND archived_at IS NULL ORDER BY name, id`, ev.ID)
	if err != nil {
		return MediaWallView{}, err
	}
	if teams != nil {
		view.Teams = teams
	}
	people, err := db.Select[MediaFilterOption](ctx, `SELECT DISTINCT tg.user_id AS id, coalesce(m.public_name, 'Etkinlik üyesi') AS name
		FROM media_person_tags tg
		JOIN media_posts p ON p.event_id = tg.event_id AND p.id = tg.post_id
		LEFT JOIN LATERAL (SELECT public_name FROM event_memberships em
			WHERE em.event_id = tg.event_id AND em.user_id = tg.user_id AND em.revoked_at IS NULL
			ORDER BY em.id DESC LIMIT 1) m ON true
		WHERE tg.event_id = ? AND NOT `+archiveHiddenSQL("tg.event_id", "tg.user_id")+`
			AND `+visibleMediaCondition+` ORDER BY name, id`, ev.ID, access.SeesEventOnly())
	if err != nil {
		return MediaWallView{}, err
	}
	if people != nil {
		view.People = people
	}
	if !view.CanPost {
		return view, nil
	}
	if access.IsParticipant && !access.IsManager {
		for _, t := range view.Teams {
			if t.ID == access.OwnTeamID {
				view.PostableTeams = append(view.PostableTeams, t)
			}
		}
	} else {
		view.PostableTeams = view.Teams
	}
	members, err := db.Select[MediaFilterOption](ctx, `SELECT DISTINCT ON (user_id) user_id AS id, public_name AS name
		FROM event_memberships WHERE event_id = ? AND revoked_at IS NULL
			AND role IN ('organizer', 'instructor', 'assistant_instructor', 'judge', 'participant')
		ORDER BY user_id, id DESC`, ev.ID)
	if err != nil {
		return MediaWallView{}, err
	}
	if members != nil {
		slices.SortFunc(members, func(a, b MediaFilterOption) int { return strings.Compare(a.Name, b.Name) })
		view.Members = members
	}
	mine, err := db.Select[MediaPostView](ctx, mediaPostSelect+`WHERE p.event_id = ? AND p.author_user_id = ?
		ORDER BY p.id DESC LIMIT 30`, access.userID(), ev.ID, access.userID())
	if err != nil {
		return MediaWallView{}, err
	}
	mediaURLs(ev.Slug, mine)
	if err := attachMediaTags(ctx, ev.ID, mine); err != nil {
		return MediaWallView{}, err
	}
	if mine != nil {
		view.MyPosts = mine
	}
	return view, nil
}

// WallPosts canlı duvarın onaylı paylaşımlarını izleyicinin kapsamına göre döner;
// canlı yenileme isteği de buradan geçtiği için yetki her seferinde yeniden denetlenir.
func (Sosyal) WallPosts(ctx context.Context, slug string, filter MediaWallFilter) ([]MediaPostView, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return nil, err
	}
	query := mediaPostSelect + `WHERE p.event_id = ? AND ` + visibleMediaCondition
	args := []any{access.userID(), access.Event.ID, access.SeesEventOnly()}
	if filter.Kind == models.MediaKindImage || filter.Kind == models.MediaKindLink {
		query += ` AND p.kind = ?`
		args = append(args, filter.Kind)
	}
	if filter.TeamID > 0 {
		query += ` AND p.team_id = ?`
		args = append(args, filter.TeamID)
	}
	if filter.PersonID > 0 {
		query += ` AND EXISTS (SELECT 1 FROM media_person_tags tg WHERE tg.post_id = p.id AND tg.user_id = ?)`
		args = append(args, filter.PersonID)
	}
	if day, err := time.ParseInLocation(time.DateOnly, filter.Date, eventLocation(ctx, access.Event.ID)); err == nil {
		query += ` AND p.moderated_at >= ? AND p.moderated_at < ?`
		args = append(args, day, day.AddDate(0, 0, 1))
	}
	query += ` ORDER BY p.moderated_at DESC, p.id DESC LIMIT ` + fmt.Sprint(mediaWallPageSize)
	posts, err := db.Select[MediaPostView](ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if posts == nil {
		posts = []MediaPostView{}
	}
	mediaURLs(access.Event.Slug, posts)
	return posts, attachMediaTags(ctx, access.Event.ID, posts)
}

// WallVersion yalnız izleyicinin görebildiği onay/kaldırma geçişlerinden türetilir;
// bekleyen veya reddedilen paylaşımların varlığı sızmaz.
func (Sosyal) WallVersion(ctx context.Context, slug string) (string, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return "", err
	}
	row, err := db.SelectOne[struct {
		LastID int64
		Count  int64
	}](ctx, `SELECT coalesce(max(e.id), 0) AS last_id, count(*) AS count
		FROM media_moderation_events e
		JOIN media_posts p ON p.event_id = e.event_id AND p.id = e.post_id
		WHERE e.event_id = ? AND e.to_status IN ('approved', 'removed') AND (p.visibility = 'public' OR ?)`,
		access.Event.ID, access.SeesEventOnly())
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%d|%d|%d|%t", access.Event.ID, row.LastID, row.Count, access.SeesEventOnly()))
	return hex.EncodeToString(sum[:12]), nil
}

// CanSubscribeWall özel duvar kanalına yalnız etkinlik üyelerini ve yöneticilerini kabul eder.
func (Sosyal) CanSubscribeWall(ctx context.Context, eventID int64) (bool, error) {
	user := models.CurrentUser(ctx)
	if user == nil || !user.IsActive {
		return false, nil
	}
	slug, err := db.SelectOne[string](ctx, `SELECT slug FROM events WHERE id = ?`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	access, err := resolveSosyalErisim(ctx, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return access.SeesEventOnly(), nil
}

type MediaPostInput struct {
	Kind          string
	Caption       string
	LinkURL       string
	Visibility    string
	TeamID        int64
	TaggedUserIDs []int64
	Upload        *web.Upload
}

func cleanMediaText(field, raw string, maxRunes int, required bool, label string) (string, error) {
	text := strings.TrimSpace(raw)
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return "", eventInput(field, label+" geçersiz karakter içeriyor.")
	}
	if required && text == "" {
		return "", eventInput(field, label+" boş olamaz.")
	}
	if utf8.RuneCountInString(text) > maxRunes {
		return "", eventInput(field, fmt.Sprintf("%s en fazla %d karakter olabilir.", label, maxRunes))
	}
	return text, nil
}

func validateMediaLink(raw string) (string, error) {
	cleaned, err := validateSafeHTTPURL("link_url", raw)
	if err != nil {
		return "", err
	}
	parsed, _ := url.Parse(cleaned)
	if cleaned == "" || parsed == nil || strings.ToLower(parsed.Scheme) != "https" || parsed.User != nil || strings.ContainsAny(cleaned, " \t") {
		return "", eventInput("link_url", "Fotoğraf veya video bağlantısı https:// ile başlayan geçerli bir adres olmalıdır.")
	}
	return "https" + cleaned[len(parsed.Scheme):], nil
}

type storedMediaImage struct {
	Key, ThumbKey       string
	Size, ThumbSize     int64
	Sum, ThumbSum       [32]byte
	Width, Height       int
	FileID, ThumbFileID int64
}

func storeMediaImage(ctx context.Context, eventID int64, upload *web.Upload) (storedMediaImage, error) {
	if upload == nil {
		return storedMediaImage{}, eventInput("file", "Paylaşılacak görseli seçin.")
	}
	if upload.Size <= 0 || upload.Size > models.MaxMediaImageBytes {
		return storedMediaImage{}, eventInput("file", "Görsel dosyası en fazla 8 MB olabilir.")
	}
	birak, err := agirDosyaBaslat(ctx, "file")
	if err != nil {
		return storedMediaImage{}, err
	}
	defer birak()
	f, err := upload.Open()
	if err != nil {
		return storedMediaImage{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, models.MaxMediaImageBytes+1))
	if err != nil {
		return storedMediaImage{}, err
	}
	if len(data) == 0 || len(data) > models.MaxMediaImageBytes {
		return storedMediaImage{}, eventInput("file", "Görsel dosyası en fazla 8 MB olabilir.")
	}
	if err := rejectEICAR(data, "file"); err != nil {
		return storedMediaImage{}, err
	}
	processed, err := gorseliIsle(data)
	if err != nil {
		return storedMediaImage{}, err
	}
	var rnd [24]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return storedMediaImage{}, err
	}
	name := hex.EncodeToString(rnd[:])
	out := storedMediaImage{
		Key:       fmt.Sprintf("media/%d/%s.jpg", eventID, name),
		ThumbKey:  fmt.Sprintf("media/%d/%s-k.jpg", eventID, name),
		Size:      int64(len(processed.Tam)),
		ThumbSize: int64(len(processed.Kucuk)),
		Sum:       sha256.Sum256(processed.Tam),
		ThumbSum:  sha256.Sum256(processed.Kucuk),
		Width:     processed.Genislik,
		Height:    processed.Yukseklik,
	}
	if err := storage.From(ctx).Put(ctx, out.Key, processed.Tam); err != nil {
		return storedMediaImage{}, err
	}
	if err := storage.From(ctx).Put(ctx, out.ThumbKey, processed.Kucuk); err != nil {
		_ = storage.From(ctx).Delete(ctx, out.Key)
		return storedMediaImage{}, err
	}
	return out, nil
}

func broadcastWall(ctx context.Context, ev models.Event, postVisibility string) error {
	return event.Dispatch(ctx, events.MedyaDuvariGuncellendi{
		EventID: ev.ID,
		Genel:   ev.Visibility == models.EventPublic && postVisibility == models.MediaVisibilityPublic,
		Etkin:   From(ctx).CanliYayin,
	})
}

func (Sosyal) CreatePost(ctx context.Context, slug string, in MediaPostInput, info IstekBilgisi) (int64, string, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return 0, "", err
	}
	if err := requireMediaMember(access); err != nil {
		return 0, "", err
	}
	caption, err := cleanMediaText("caption", in.Caption, 1000, false, "Açıklama")
	if err != nil {
		return 0, "", err
	}
	if in.Visibility != models.MediaVisibilityPublic && in.Visibility != models.MediaVisibilityEvent {
		return 0, "", eventInput("visibility", "Görünürlük herkese açık veya etkinliğe özel olmalıdır.")
	}
	var linkURL string
	switch in.Kind {
	case models.MediaKindImage:
	case models.MediaKindLink:
		if linkURL, err = validateMediaLink(in.LinkURL); err != nil {
			return 0, "", err
		}
	default:
		return 0, "", eventInput("kind", "Paylaşım türü görsel veya bağlantı olmalıdır.")
	}
	tags := slices.Compact(slices.Sorted(slices.Values(in.TaggedUserIDs)))
	if len(tags) > models.MaxMediaPersonTags {
		return 0, "", eventInput("tags", fmt.Sprintf("Bir paylaşımda en fazla %d kişi etiketlenebilir.", models.MaxMediaPersonTags))
	}

	var image storedMediaImage
	if in.Kind == models.MediaKindImage {
		if image, err = storeMediaImage(ctx, access.Event.ID, in.Upload); err != nil {
			return 0, "", err
		}
	}
	var postID int64
	var status string
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := lockSocialEvent(tx, access.Event.ID); err != nil {
			return err
		}
		recheck, err := resolveSosyalErisim(tx, slug)
		if err != nil {
			return err
		}
		if err := requireMediaMember(recheck); err != nil {
			return err
		}
		ev := recheck.Event
		user := recheck.User
		var teamID *int64
		if in.TeamID > 0 {
			if recheck.IsParticipant && !recheck.IsManager && in.TeamID != recheck.OwnTeamID {
				return eventInput("team_id", "Katılımcılar yalnız kendi takımlarını etiketleyebilir.")
			}
			exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM teams
				WHERE event_id = ? AND id = ? AND archived_at IS NULL)`, ev.ID, in.TeamID)
			if err != nil {
				return err
			}
			if !exists {
				return eventInput("team_id", "Seçilen takım bu etkinlikte bulunamadı.")
			}
			teamID = &in.TeamID
		}
		// Kişi başı günlük sınır için aynı kullanıcının paylaşımları sıraya alınır.
		if _, err := db.Exec(tx, `SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`,
			fmt.Sprintf("medya-paylasim:%d:%d", ev.ID, user.ID)); err != nil {
			return err
		}
		preModeration, dailyLimit, err := mediaSettings(tx, ev.ID)
		if err != nil {
			return err
		}
		now := date.Now(tx)
		recent, err := db.SelectOne[int](tx, `SELECT count(*)::int FROM media_posts
			WHERE event_id = ? AND author_user_id = ? AND created_at > ?`, ev.ID, user.ID, now.Add(-24*time.Hour))
		if err != nil {
			return err
		}
		if recent >= dailyLimit {
			return &web.Error{Status: http.StatusTooManyRequests,
				Message: fmt.Sprintf("Son 24 saatte en fazla %d paylaşım yapabilirsiniz.", dailyLimit)}
		}

		status = models.MediaStatusPending
		var moderatedBy *int64
		var moderatedAt *time.Time
		var reason *string
		if recheck.IsOrganizer || !preModeration {
			status = models.MediaStatusApproved
			moderatedAt = &now
			note := "Ön onay kapalı: otomatik yayın"
			if recheck.IsOrganizer {
				moderatedBy = &user.ID
				note = "Organizatör paylaşımı"
			}
			reason = &note
		}

		var fileID, thumbID *int64
		var width, height *int
		if in.Kind == models.MediaKindImage {
			ownerID := user.ID
			id, err := insertFile(tx, fileRow{
				EventID:     ev.ID,
				OwnerUserID: &ownerID,
				QuotaScope:  quotaScopePerson,
				StorageKey:  image.Key,
				Visibility:  "private",
				MimeType:    "image/jpeg",
				SizeBytes:   image.Size,
				SHA256:      image.Sum[:],
			}, "file")
			if err != nil {
				return err
			}
			tid, err := insertFile(tx, fileRow{
				EventID:     ev.ID,
				OwnerUserID: &ownerID,
				QuotaScope:  quotaScopePerson,
				StorageKey:  image.ThumbKey,
				Visibility:  "private",
				MimeType:    "image/jpeg",
				SizeBytes:   image.ThumbSize,
				SHA256:      image.ThumbSum[:],
			}, "file")
			if err != nil {
				return err
			}
			fileID, thumbID, width, height = &id, &tid, &image.Width, &image.Height
		}
		var link *string
		if linkURL != "" {
			link = &linkURL
		}
		postID, err = db.SelectOne[int64](tx, `INSERT INTO media_posts
			(event_id, author_user_id, team_id, kind, caption, link_url, image_file_id, thumb_file_id, width, height,
			 visibility, status, status_reason, moderated_by, moderated_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			ev.ID, user.ID, teamID, in.Kind, caption, link, fileID, thumbID, width, height,
			in.Visibility, status, reason, moderatedBy, moderatedAt, now)
		if err != nil {
			return err
		}
		for _, tagged := range tags {
			ok, err := models.HasEventRole(tx, &models.User{ID: tagged, IsActive: true}, ev.ID, mediaMemberRoles...)
			if err != nil {
				return err
			}
			if !ok {
				return eventInput("tags", "Yalnız etkinlik üyeleri etiketlenebilir.")
			}
			if _, err := db.Exec(tx, `INSERT INTO media_person_tags (event_id, post_id, user_id) VALUES (?, ?, ?)`,
				ev.ID, postID, tagged); err != nil {
				return err
			}
		}
		tagCount := len(tags)
		if err := auditScoped(tx, info, &user.ID, &postID, &ev.ID, "medya_paylasildi", "media_post", nil,
			&AuditState{MediaKind: in.Kind, MediaStatus: status, Visibility: in.Visibility, TeamID: teamID,
				FileID: fileID, TagCount: &tagCount}); err != nil {
			return err
		}
		if status == models.MediaStatusApproved {
			return broadcastWall(tx, ev, in.Visibility)
		}
		return nil
	})
	if err != nil {
		if image.Key != "" {
			_ = storage.From(ctx).Delete(ctx, image.Key)
			_ = storage.From(ctx).Delete(ctx, image.ThumbKey)
		}
		return 0, "", err
	}
	return postID, status, nil
}

func loadVisiblePost(ctx context.Context, access sosyalErisim, postID int64) (MediaPostView, error) {
	post, err := db.SelectOne[struct {
		MediaPostView
		AuthorUserID int64
	}](ctx, `SELECT q.*, p.author_user_id FROM (`+mediaPostSelect+`WHERE p.event_id = ? AND p.id = ?) q
		JOIN media_posts p ON p.id = q.id`, access.userID(), access.Event.ID, postID)
	if err != nil {
		return MediaPostView{}, err
	}
	visible := post.Status == models.MediaStatusApproved &&
		(post.Visibility == models.MediaVisibilityPublic || access.SeesEventOnly())
	if !visible && !access.IsManager && (access.User == nil || post.AuthorUserID != access.User.ID) {
		return MediaPostView{}, sql.ErrNoRows
	}
	return post.MediaPostView, nil
}

type MediaCommentView struct {
	ID           int64      `json:"id"`
	AuthorName   string     `json:"author_name"`
	Body         string     `json:"body"`
	CreatedAt    time.Time  `json:"created_at"`
	HiddenAt     *time.Time `json:"hidden_at"`
	HiddenReason string     `json:"hidden_reason"`
}

type MediaPostDetailView struct {
	Event       EventSummary        `json:"event"`
	TimeZone    string              `json:"time_zone"`
	Post        MediaPostView       `json:"post"`
	Comments    []MediaCommentView  `json:"comments"`
	Albums      []MediaFilterOption `json:"albums"`
	CanInteract bool                `json:"can_interact"`
	CanReport   bool                `json:"can_report"`
	CanModerate bool                `json:"can_moderate"`
	IsTagged    bool                `json:"is_tagged"`
	History     []MediaHistoryView  `json:"history"`
}

type MediaHistoryView struct {
	ID         int64     `json:"id"`
	PostID     int64     `json:"post_id"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ActorName  string    `json:"actor_name"`
	Reason     string    `json:"reason"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (Sosyal) PostDetail(ctx context.Context, slug string, postID int64) (MediaPostDetailView, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return MediaPostDetailView{}, err
	}
	post, err := loadVisiblePost(ctx, access, postID)
	if err != nil {
		return MediaPostDetailView{}, err
	}
	posts := []MediaPostView{post}
	mediaURLs(access.Event.Slug, posts)
	if err := attachMediaTags(ctx, access.Event.ID, posts); err != nil {
		return MediaPostDetailView{}, err
	}
	post = posts[0]
	approved := post.Status == models.MediaStatusApproved
	view := MediaPostDetailView{
		Event:       eventSummaryOf(access.Event),
		TimeZone:    eventTimeZone(ctx, access.Event.ID),
		Post:        post,
		Comments:    []MediaCommentView{},
		Albums:      []MediaFilterOption{},
		CanInteract: approved && requireMediaMember(access) == nil,
		CanReport:   approved && access.User != nil && access.Event.Status == models.EventPublished,
		CanModerate: access.IsManager,
		History:     []MediaHistoryView{},
	}
	for _, tag := range post.Tags {
		if tag.UserID == access.userID() {
			view.IsTagged = true
		}
	}
	comments, err := db.Select[MediaCommentView](ctx, `SELECT c.id, CASE WHEN `+archiveHiddenSQL("c.event_id", "c.author_user_id")+` THEN 'Etkinlik üyesi'
			ELSE coalesce(m.public_name, 'Etkinlik üyesi') END AS author_name,
		CASE WHEN c.hidden_at IS NULL OR ? THEN c.body ELSE '' END AS body, c.created_at, c.hidden_at,
		CASE WHEN ? THEN coalesce(c.hidden_reason, '') ELSE '' END AS hidden_reason
		FROM media_comments c
		LEFT JOIN LATERAL (SELECT public_name FROM event_memberships em
			WHERE em.event_id = c.event_id AND em.user_id = c.author_user_id
			ORDER BY (em.revoked_at IS NULL) DESC, em.id DESC LIMIT 1) m ON true
		WHERE c.event_id = ? AND c.post_id = ? AND (c.hidden_at IS NULL OR ?)
		ORDER BY c.id`, access.IsManager, access.IsManager, access.Event.ID, postID, access.IsManager)
	if err != nil {
		return MediaPostDetailView{}, err
	}
	if comments != nil {
		view.Comments = comments
	}
	albums, err := db.Select[MediaFilterOption](ctx, `SELECT a.id, a.title AS name FROM media_album_items i
		JOIN media_albums a ON a.event_id = i.event_id AND a.id = i.album_id
		WHERE i.event_id = ? AND i.post_id = ? AND (a.visibility = 'public' OR ?) ORDER BY a.title`,
		access.Event.ID, postID, access.SeesEventOnly())
	if err != nil {
		return MediaPostDetailView{}, err
	}
	if albums != nil {
		view.Albums = albums
	}
	if access.IsManager {
		if view.History, err = mediaHistory(ctx, access.Event.ID, postID, 50); err != nil {
			return MediaPostDetailView{}, err
		}
	}
	return view, nil
}

func mediaHistory(ctx context.Context, eventID, postID int64, limit int) ([]MediaHistoryView, error) {
	query := `SELECT e.id, e.post_id, coalesce(e.from_status, '') AS from_status, e.to_status,
		coalesce(u.name, 'Sistem') AS actor_name, coalesce(e.reason, '') AS reason, e.occurred_at
		FROM media_moderation_events e LEFT JOIN users u ON u.id = e.actor_user_id
		WHERE e.event_id = ?`
	args := []any{eventID}
	if postID > 0 {
		query += ` AND e.post_id = ?`
		args = append(args, postID)
	}
	rows, err := db.Select[MediaHistoryView](ctx, query+` ORDER BY e.id DESC LIMIT `+fmt.Sprint(limit), args...)
	if rows == nil {
		rows = []MediaHistoryView{}
	}
	return rows, err
}

func (Sosyal) MediaImage(ctx context.Context, slug string, postID int64, thumb bool) (key string, cacheable bool, err error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return "", false, err
	}
	post, err := loadVisiblePost(ctx, access, postID)
	if err != nil {
		return "", false, err
	}
	if post.Kind != models.MediaKindImage {
		return "", false, sql.ErrNoRows
	}
	column := "image_file_id"
	if thumb {
		column = "thumb_file_id"
	}
	key, err = db.SelectOne[string](ctx, `SELECT f.storage_key FROM media_posts p
		JOIN files f ON f.event_id = p.event_id AND f.id = p.`+column+`
		WHERE p.event_id = ? AND p.id = ?`, access.Event.ID, postID)
	cacheable = post.Status == models.MediaStatusApproved && post.Visibility == models.MediaVisibilityPublic &&
		access.Event.Visibility == models.EventPublic && access.Event.Status != models.EventArchived
	return key, cacheable, err
}

func lockSocialEvent(tx context.Context, eventID int64) error {
	_, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? AND status = 'published' FOR SHARE`, eventID)
	return err
}

func lockSocialPost(tx context.Context, eventID, postID int64) error {
	_, err := db.SelectOne[int64](tx, `SELECT id FROM media_posts WHERE event_id = ? AND id = ? FOR SHARE`, eventID, postID)
	return err
}

func lockInteractablePost(tx context.Context, slug string, postID int64) (sosyalErisim, MediaPostView, error) {
	access, err := resolveSosyalErisim(tx, slug)
	if err != nil {
		return access, MediaPostView{}, err
	}
	if err := lockSocialEvent(tx, access.Event.ID); err != nil {
		return access, MediaPostView{}, err
	}
	if err := lockSocialPost(tx, access.Event.ID, postID); err != nil {
		return access, MediaPostView{}, err
	}
	post, err := loadVisiblePost(tx, access, postID)
	if err != nil {
		return access, MediaPostView{}, err
	}
	if post.Status != models.MediaStatusApproved {
		return access, MediaPostView{}, sql.ErrNoRows
	}
	return access, post, nil
}

func (Sosyal) SetLike(ctx context.Context, slug string, postID int64, liked bool) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		access, _, err := lockInteractablePost(tx, slug, postID)
		if err != nil {
			return err
		}
		if err := requireMediaMember(access); err != nil {
			return err
		}
		if !liked {
			_, err := db.Exec(tx, `DELETE FROM media_likes WHERE post_id = ? AND user_id = ?`, postID, access.User.ID)
			return err
		}
		_, err = db.Exec(tx, `INSERT INTO media_likes (event_id, post_id, user_id, created_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (post_id, user_id) DO NOTHING`, access.Event.ID, postID, access.User.ID, date.Now(tx))
		return err
	})
}

func (Sosyal) AddComment(ctx context.Context, slug string, postID int64, body string, info IstekBilgisi) error {
	text, err := cleanMediaText("body", body, 1000, true, "Yorum")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		access, _, err := lockInteractablePost(tx, slug, postID)
		if err != nil {
			return err
		}
		if err := requireMediaMember(access); err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO media_comments (event_id, post_id, author_user_id, body, created_at)
			VALUES (?, ?, ?, ?, ?) RETURNING id`, access.Event.ID, postID, access.User.ID, text, date.Now(tx))
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &id, &access.Event.ID, "medya_yorumu_eklendi", "media_comment",
			nil, &AuditState{MediaPostID: &postID})
	})
}

func (Sosyal) ReportPost(ctx context.Context, slug string, postID int64, reason string, info IstekBilgisi) error {
	text, err := cleanMediaText("reason", reason, 500, true, "Bildirim gerekçesi")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		access, _, err := lockInteractablePost(tx, slug, postID)
		if err != nil {
			return err
		}
		if access.User == nil || access.Event.Status != models.EventPublished {
			return &web.Error{Status: http.StatusForbidden, Message: "Bildirim için giriş yapmalısınız."}
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO media_reports (event_id, post_id, reporter_user_id, reason, created_at)
			VALUES (?, ?, ?, ?, ?) ON CONFLICT (post_id, reporter_user_id) DO NOTHING RETURNING id`,
			access.Event.ID, postID, access.User.ID, text, date.Now(tx))
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("reason", "Bu paylaşımı daha önce bildirdiniz.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &id, &access.Event.ID, "medya_bildirildi", "media_report",
			nil, &AuditState{MediaPostID: &postID})
	})
}

func (Sosyal) RemoveOwnTag(ctx context.Context, slug string, postID int64, info IstekBilgisi) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		access, err := resolveSosyalErisim(tx, slug)
		if err != nil {
			return err
		}
		if access.User == nil {
			return sql.ErrNoRows
		}
		if err := lockSocialEvent(tx, access.Event.ID); err != nil {
			return err
		}
		if err := lockSocialPost(tx, access.Event.ID, postID); err != nil {
			return err
		}
		res, err := db.Exec(tx, `DELETE FROM media_person_tags WHERE event_id = ? AND post_id = ? AND user_id = ?`,
			access.Event.ID, postID, access.User.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return auditScoped(tx, info, &access.User.ID, &postID, &access.Event.ID, "medya_etiketi_kaldirildi", "media_post", nil, nil)
	})
}

// Moderasyon (organizatör veya sistem yöneticisi).

type MediaReportView struct {
	ID           int64      `json:"id"`
	PostID       int64      `json:"post_id"`
	ReporterName string     `json:"reporter_name"`
	Reason       string     `json:"reason"`
	CreatedAt    time.Time  `json:"created_at"`
	ResolvedAt   *time.Time `json:"resolved_at"`
	Resolution   string     `json:"resolution"`
}

type MediaModerationPost struct {
	MediaPostView
	AuthorAccount string `json:"author_account"`
}

type MediaAlbumView struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Visibility  string    `json:"visibility"`
	ItemCount   int       `json:"item_count"`
	CoverURL    string    `json:"cover_url"`
	CoverPostID *int64    `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	PostIDs     []int64   `json:"post_ids"`
}

type MediaModerationComment struct {
	ID         int64     `json:"id"`
	PostID     int64     `json:"post_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

type MediaModerationView struct {
	Event         EventSummary             `json:"event"`
	TimeZone      string                   `json:"time_zone"`
	PreModeration bool                     `json:"pre_moderation"`
	DailyLimit    int                      `json:"daily_limit"`
	Pending       []MediaModerationPost    `json:"pending"`
	Approved      []MediaModerationPost    `json:"approved"`
	Reports       []MediaReportView        `json:"reports"`
	Comments      []MediaModerationComment `json:"comments"`
	Albums        []MediaAlbumView         `json:"albums"`
	History       []MediaHistoryView       `json:"history"`
}

func (Sosyal) ModerationOverview(ctx context.Context, eventID int64) (MediaModerationView, error) {
	ev, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return MediaModerationView{}, err
	}
	preModeration, dailyLimit, err := mediaSettings(ctx, ev.ID)
	if err != nil {
		return MediaModerationView{}, err
	}
	view := MediaModerationView{Event: eventSummaryOf(ev), TimeZone: eventTimeZone(ctx, ev.ID),
		PreModeration: preModeration, DailyLimit: dailyLimit}
	load := func(status, order string) ([]MediaModerationPost, error) {
		rows, err := db.Select[MediaModerationPost](ctx, `SELECT q.*, u.name AS author_account FROM (`+mediaPostSelect+
			`WHERE p.event_id = ? AND p.status = ?) q JOIN media_posts p ON p.id = q.id JOIN users u ON u.id = p.author_user_id
			ORDER BY `+order+` LIMIT 100`, 0, ev.ID, status)
		if err != nil {
			return nil, err
		}
		plain := make([]MediaPostView, len(rows))
		for i := range rows {
			plain[i] = rows[i].MediaPostView
		}
		mediaURLs(ev.Slug, plain)
		if err := attachMediaTags(ctx, ev.ID, plain); err != nil {
			return nil, err
		}
		for i := range rows {
			rows[i].MediaPostView = plain[i]
		}
		if rows == nil {
			rows = []MediaModerationPost{}
		}
		return rows, nil
	}
	if view.Pending, err = load(models.MediaStatusPending, "q.id ASC"); err != nil {
		return view, err
	}
	if view.Approved, err = load(models.MediaStatusApproved, "q.approved_at DESC, q.id DESC"); err != nil {
		return view, err
	}
	view.Reports, err = db.Select[MediaReportView](ctx, `SELECT r.id, r.post_id, u.name AS reporter_name, r.reason, r.created_at,
		r.resolved_at, coalesce(r.resolution, '') AS resolution
		FROM media_reports r JOIN users u ON u.id = r.reporter_user_id
		WHERE r.event_id = ? ORDER BY (r.resolved_at IS NULL) DESC, r.id DESC LIMIT 100`, ev.ID)
	if err != nil {
		return view, err
	}
	if view.Reports == nil {
		view.Reports = []MediaReportView{}
	}
	if view.Comments, err = db.Select[MediaModerationComment](ctx, `SELECT c.id, c.post_id, u.name AS author_name, c.body, c.created_at
		FROM media_comments c JOIN users u ON u.id = c.author_user_id
		WHERE c.event_id = ? AND c.hidden_at IS NULL ORDER BY c.id DESC LIMIT 100`, ev.ID); err != nil {
		return view, err
	}
	if view.Comments == nil {
		view.Comments = []MediaModerationComment{}
	}
	if view.Albums, err = loadAlbums(ctx, ev, true); err != nil {
		return view, err
	}
	view.History, err = mediaHistory(ctx, ev.ID, 0, 100)
	return view, err
}

func moderationReason(raw string, required bool) (*string, error) {
	text, err := cleanMediaText("reason", raw, 500, required, "Gerekçe")
	if err != nil || text == "" {
		return nil, err
	}
	return &text, nil
}

// Moderate paylaşım durumunu tek transaction içinde ilerletir; geçmiş satırını
// media_posts_history trigger'ı yazar.
func (Sosyal) Moderate(ctx context.Context, eventID, postID int64, decision, reason string, info IstekBilgisi) error {
	target := map[string]string{"onayla": models.MediaStatusApproved, "reddet": models.MediaStatusRejected,
		"kaldir": models.MediaStatusRemoved}[decision]
	if target == "" {
		return eventInput("decision", "Geçersiz moderasyon kararı.")
	}
	note, err := moderationReason(reason, target != models.MediaStatusApproved)
	if err != nil {
		return err
	}
	return writeEvent(ctx, eventID, func(tx context.Context, ev models.Event) error {
		return moderatePostTx(tx, ev, postID, target, note, info)
	})
}

func moderatePostTx(tx context.Context, ev models.Event, postID int64, target string, note *string, info IstekBilgisi) error {
	if ev.Status != models.EventPublished {
		return eventInput("status", "Moderasyon yalnız yayındaki etkinlikte yapılabilir.")
	}
	post, err := db.SelectOne[struct {
		Status     string
		Visibility string
	}](tx, `SELECT status, visibility FROM media_posts WHERE event_id = ? AND id = ? FOR UPDATE`, ev.ID, postID)
	if err != nil {
		return err
	}
	allowed := post.Status == models.MediaStatusPending && target != models.MediaStatusRemoved ||
		post.Status == models.MediaStatusApproved && target == models.MediaStatusRemoved
	if !allowed {
		return eventInput("decision", "Bu paylaşım için bu karar verilemez.")
	}
	actor := models.CurrentUser(tx).ID
	now := date.Now(tx)
	if _, err := db.Exec(tx, `UPDATE media_posts SET status = ?, status_reason = ?, moderated_by = ?, moderated_at = ?
		WHERE event_id = ? AND id = ?`, target, note, actor, now, ev.ID, postID); err != nil {
		return err
	}
	if target == models.MediaStatusRemoved {
		if _, err := db.Exec(tx, `UPDATE media_reports SET resolved_at = ?, resolved_by = ?, resolution = 'kaldirildi'
			WHERE event_id = ? AND post_id = ? AND resolved_at IS NULL`, now, actor, ev.ID, postID); err != nil {
			return err
		}
	}
	if err := auditScoped(tx, info, &actor, &postID, &ev.ID, "medya_moderasyonu", "media_post",
		&AuditState{MediaStatus: post.Status}, &AuditState{MediaStatus: target, ReasonCode: target}); err != nil {
		return err
	}
	if target == models.MediaStatusRejected {
		return nil
	}
	return broadcastWall(tx, ev, post.Visibility)
}

func (Sosyal) ResolveReport(ctx context.Context, eventID, reportID int64, action, reason string, info IstekBilgisi) error {
	if action != "kaldir" && action != "reddet" {
		return eventInput("action", "Geçersiz bildirim kararı.")
	}
	note, err := moderationReason(reason, action == "kaldir")
	if err != nil {
		return err
	}
	return writeEvent(ctx, eventID, func(tx context.Context, ev models.Event) error {
		_, err := db.SelectOne[int64](tx, `SELECT p.id FROM media_posts p JOIN media_reports r ON r.event_id = p.event_id AND r.post_id = p.id
  WHERE r.event_id = ? AND r.id = ? FOR UPDATE OF p`, eventID, reportID)
		if err != nil {
			return err
		}
		report, err := db.SelectOne[struct {
			PostID     int64
			ResolvedAt *time.Time
		}](tx, `SELECT post_id, resolved_at FROM media_reports WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, reportID)
		if err != nil {
			return err
		}
		if report.ResolvedAt != nil {
			return eventInput("action", "Bu bildirim zaten sonuçlandırıldı.")
		}
		if action == "kaldir" {
			return moderatePostTx(tx, ev, report.PostID, models.MediaStatusRemoved, note, info)
		}
		actor := models.CurrentUser(tx).ID
		if _, err := db.Exec(tx, `UPDATE media_reports SET resolved_at = ?, resolved_by = ?, resolution = 'reddedildi', resolution_reason = ?
 WHERE event_id = ? AND id = ?`, date.Now(tx), actor, note, eventID, reportID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor, &reportID, &eventID, "medya_bildirimi_reddedildi", "media_report",
			nil, &AuditState{MediaPostID: &report.PostID, ReasonCode: "bildirim_reddi"})
	})
}

func (Sosyal) HideComment(ctx context.Context, eventID, commentID int64, reason string, info IstekBilgisi) error {
	note, err := moderationReason(reason, true)
	if err != nil {
		return err
	}
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		_, err := db.SelectOne[int64](tx, `SELECT p.id FROM media_posts p JOIN media_comments c ON c.event_id = p.event_id AND c.post_id = p.id
  WHERE c.event_id = ? AND c.id = ? FOR SHARE OF p`, eventID, commentID)
		if err != nil {
			return err
		}
		actor := models.CurrentUser(tx).ID
		postID, err := db.SelectOne[int64](tx, `UPDATE media_comments SET hidden_at = ?, hidden_by = ?, hidden_reason = ?
			WHERE event_id = ? AND id = ? AND hidden_at IS NULL RETURNING post_id`, date.Now(tx), actor, *note, eventID, commentID)
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor, &commentID, &eventID, "medya_yorumu_gizlendi", "media_comment",
			nil, &AuditState{MediaPostID: &postID, ReasonCode: "yorum_gizleme"})
	})
}

// Albümler.

func loadAlbums(ctx context.Context, ev models.Event, seesEventOnly bool) ([]MediaAlbumView, error) {
	albums, err := db.Select[MediaAlbumView](ctx, `SELECT a.id, a.title, a.description, a.visibility, a.created_at,
		(SELECT count(*) FROM media_album_items i JOIN media_posts p ON p.event_id = i.event_id AND p.id = i.post_id
			WHERE i.album_id = a.id AND `+visibleMediaCondition+`)::int AS item_count,
		(SELECT p.id FROM media_album_items i JOIN media_posts p ON p.event_id = i.event_id AND p.id = i.post_id
			WHERE i.album_id = a.id AND p.kind = 'image' AND `+visibleMediaCondition+`
			ORDER BY i.added_at, p.id LIMIT 1) AS cover_post_id
		FROM media_albums a WHERE a.event_id = ? AND (a.visibility = 'public' OR ?)
		ORDER BY a.created_at DESC, a.id DESC`, seesEventOnly, seesEventOnly, ev.ID, seesEventOnly)
	if err != nil {
		return nil, err
	}
	for i := range albums {
		albums[i].PostIDs = []int64{}
		if albums[i].CoverPostID != nil {
			albums[i].CoverURL = fmt.Sprintf("/etkinlikler/%s/medya/%d/kucuk", ev.Slug, *albums[i].CoverPostID)
		}
	}
	if seesEventOnly && len(albums) > 0 {
		items, err := db.Select[struct {
			AlbumID int64
			PostID  int64
		}](ctx, `SELECT album_id, post_id FROM media_album_items WHERE event_id = ? ORDER BY added_at, post_id`, ev.ID)
		if err != nil {
			return nil, err
		}
		index := map[int64]int{}
		for i, a := range albums {
			index[a.ID] = i
		}
		for _, it := range items {
			if i, ok := index[it.AlbumID]; ok {
				albums[i].PostIDs = append(albums[i].PostIDs, it.PostID)
			}
		}
	}
	if albums == nil {
		albums = []MediaAlbumView{}
	}
	return albums, nil
}

type MediaAlbumsView struct {
	Event  EventSummary     `json:"event"`
	Albums []MediaAlbumView `json:"albums"`
}

func (Sosyal) Albums(ctx context.Context, slug string) (MediaAlbumsView, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return MediaAlbumsView{}, err
	}
	albums, err := loadAlbums(ctx, access.Event, access.SeesEventOnly())
	for i := range albums {
		albums[i].PostIDs = []int64{}
	}
	return MediaAlbumsView{Event: eventSummaryOf(access.Event), Albums: albums}, err
}

type MediaAlbumDetailView struct {
	Event EventSummary    `json:"event"`
	Album MediaAlbumView  `json:"album"`
	Posts []MediaPostView `json:"posts"`
}

func (Sosyal) Album(ctx context.Context, slug string, albumID int64) (MediaAlbumDetailView, error) {
	access, err := resolveSosyalErisim(ctx, slug)
	if err != nil {
		return MediaAlbumDetailView{}, err
	}
	albums, err := loadAlbums(ctx, access.Event, access.SeesEventOnly())
	if err != nil {
		return MediaAlbumDetailView{}, err
	}
	i := slices.IndexFunc(albums, func(a MediaAlbumView) bool { return a.ID == albumID })
	if i < 0 {
		return MediaAlbumDetailView{}, sql.ErrNoRows
	}
	album := albums[i]
	album.PostIDs = []int64{}
	posts, err := db.Select[MediaPostView](ctx, mediaPostSelect+`JOIN media_album_items i ON i.event_id = p.event_id AND i.post_id = p.id
		WHERE p.event_id = ? AND i.album_id = ? AND `+visibleMediaCondition+` ORDER BY i.added_at, p.id`,
		access.userID(), access.Event.ID, albumID, access.SeesEventOnly())
	if err != nil {
		return MediaAlbumDetailView{}, err
	}
	if posts == nil {
		posts = []MediaPostView{}
	}
	mediaURLs(access.Event.Slug, posts)
	if err := attachMediaTags(ctx, access.Event.ID, posts); err != nil {
		return MediaAlbumDetailView{}, err
	}
	return MediaAlbumDetailView{Event: eventSummaryOf(access.Event), Album: album, Posts: posts}, nil
}

func (Sosyal) CreateAlbum(ctx context.Context, eventID int64, title, description, visibility string, info IstekBilgisi) (int64, error) {
	cleanTitle, err := cleanMediaText("title", title, 120, true, "Albüm adı")
	if err != nil {
		return 0, err
	}
	cleanDesc, err := cleanMediaText("description", description, 1000, false, "Albüm açıklaması")
	if err != nil {
		return 0, err
	}
	if visibility != models.MediaVisibilityPublic && visibility != models.MediaVisibilityEvent {
		return 0, eventInput("visibility", "Görünürlük herkese açık veya etkinliğe özel olmalıdır.")
	}
	var id int64
	err = writeEvent(ctx, eventID, func(tx context.Context, ev models.Event) error {
		if ev.Status != models.EventPublished {
			return eventInput("status", "Albüm yalnız yayındaki etkinlikte oluşturulabilir.")
		}
		actor := models.CurrentUser(tx).ID
		id, err = db.SelectOne[int64](tx, `INSERT INTO media_albums (event_id, title, description, visibility, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?) RETURNING id`, eventID, cleanTitle, cleanDesc, visibility, actor, date.Now(tx))
		if db.IsUniqueViolation(err) {
			return eventInput("title", "Bu adla bir albüm zaten var.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor, &id, &eventID, "medya_albumu_olusturuldu", "media_album",
			nil, &AuditState{Visibility: visibility})
	})
	return id, err
}

func (Sosyal) AddAlbumItem(ctx context.Context, eventID, albumID, postID int64, info IstekBilgisi) error {
	return writeEvent(ctx, eventID, func(tx context.Context, ev models.Event) error {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM media_albums WHERE event_id = ? AND id = ?`, eventID, albumID); err != nil {
			return err
		}
		status, err := db.SelectOne[string](tx, `SELECT status FROM media_posts WHERE event_id = ? AND id = ? FOR SHARE`, eventID, postID)
		if err != nil {
			return err
		}
		if status != models.MediaStatusApproved {
			return eventInput("post_id", "Albüme yalnız onaylanmış paylaşım eklenebilir.")
		}
		actor := models.CurrentUser(tx).ID
		res, err := db.Exec(tx, `INSERT INTO media_album_items (event_id, album_id, post_id, added_by, added_at)
			VALUES (?, ?, ?, ?, ?) ON CONFLICT (album_id, post_id) DO NOTHING`, eventID, albumID, postID, actor, date.Now(tx))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return eventInput("post_id", "Paylaşım zaten bu albümde.")
		}
		return auditScoped(tx, info, &actor, &albumID, &eventID, "medya_albume_eklendi", "media_album",
			nil, &AuditState{MediaPostID: &postID})
	})
}

func (Sosyal) RemoveAlbumItem(ctx context.Context, eventID, albumID, postID int64, info IstekBilgisi) error {
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		if err := lockSocialPost(tx, eventID, postID); err != nil {
			return err
		}
		res, err := db.Exec(tx, `DELETE FROM media_album_items WHERE event_id = ? AND album_id = ? AND post_id = ?`,
			eventID, albumID, postID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		actor := models.CurrentUser(tx).ID
		return auditScoped(tx, info, &actor, &albumID, &eventID, "medya_albumden_cikarildi", "media_album",
			nil, &AuditState{MediaPostID: &postID})
	})
}
