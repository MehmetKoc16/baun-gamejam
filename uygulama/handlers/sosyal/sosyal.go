package sosyal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
)

func respondError(err error) *web.Response {
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	var webErr *web.Error
	if errors.As(err, &webErr) {
		return web.Fail(err)
	}
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func wallURL(slug string) string { return "/etkinlikler/" + slug + "/duvar" }

func postURL(slug string, postID int64) string {
	return wallURL(slug) + "/" + strconv.FormatInt(postID, 10)
}

func postID(r *web.Request) (int64, bool) {
	id, err := r.PathInt("post")
	return id, err == nil && id > 0
}

func wallFilter(r *web.Request) (services.MediaWallFilter, map[string]string) {
	q := r.URL.Query()
	team, _ := strconv.ParseInt(q.Get("takim"), 10, 64)
	person, _ := strconv.ParseInt(q.Get("kisi"), 10, 64)
	filter := services.MediaWallFilter{Kind: q.Get("tur"), TeamID: max(team, 0), PersonID: max(person, 0)}
	if filter.Kind != models.MediaKindImage && filter.Kind != models.MediaKindLink {
		filter.Kind = ""
	}
	if _, err := time.Parse(time.DateOnly, q.Get("tarih")); err == nil {
		filter.Date = q.Get("tarih")
	}
	raw := map[string]string{"tur": filter.Kind, "takim": "", "kisi": "", "tarih": filter.Date}
	if filter.TeamID > 0 {
		raw["takim"] = strconv.FormatInt(filter.TeamID, 10)
	}
	if filter.PersonID > 0 {
		raw["kisi"] = strconv.FormatInt(filter.PersonID, 10)
	}
	return filter, raw
}

func WallShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	svc := services.From(r)
	view, err := svc.Sosyal.Wall(r, slug)
	if err != nil {
		return respondError(err)
	}
	filter, rawFilter := wallFilter(r)
	posts := inertia.Lazy(func(ctx context.Context) ([]services.MediaPostView, error) {
		return services.From(ctx).Sosyal.WallPosts(ctx, slug, filter)
	})
	// Yayın yalnız "yenile" sinyalidir; gönderiler kısmi yeniden yüklemeyle yetki
	// denetiminden geçerek gelir. Üye özel kanalı, misafir yalnız genel kanalı dinler.
	if svc.CanliYayin {
		channel := events.MedyaDuvariGenelKanali(view.Event.ID)
		if view.SeesEventOnly {
			channel = events.MedyaDuvariUyeKanali(view.Event.ID)
		}
		posts = posts.LiveOn(channel, events.MedyaDuvariGuncellendi{}).Throttle(2 * time.Second)
	}
	return inertia.Render("Sosyal/Duvar", inertia.Props{
		"page":    view,
		"posts":   posts,
		"filters": rawFilter,
		"live":    svc.CanliYayin,
		"screen":  r.URL.Query().Get("ekran") == "1",
	}).WithHeader("Cache-Control", "no-store")
}

// WallVersion istemcinin yoklaması içindir (canlı yayın yokken 15 sn, varken 60 sn yedek): değişiklik yoksa
// 304 döner, böylece duvar yalnız görünür içerik değişince yeniden yüklenir.
func WallVersion(r *web.Request) *web.Response {
	version, err := services.From(r).Sosyal.WallVersion(r, r.PathValue("slug"))
	if err != nil {
		return respondError(err)
	}
	etag := `W/"` + version + `"`
	res := &web.Response{Status: http.StatusOK, Header: http.Header{}}
	for tag := range strings.SplitSeq(r.Header.Get("If-None-Match"), ",") {
		if strings.TrimSpace(tag) == etag {
			res.Status = http.StatusNotModified
		}
	}
	if res.Status == http.StatusOK {
		res = web.JSON(map[string]string{"surum": version})
	}
	return res.WithHeader("ETag", etag).WithHeader("Cache-Control", "private, no-cache").WithHeader("Vary", "Cookie")
}

func PostStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	form, err := r.Bind[postForm]()
	if err != nil {
		return respondError(err)
	}
	in, err := form.input()
	if err != nil {
		return respondError(err)
	}
	_, status, err := services.From(r).Sosyal.CreatePost(r, slug, in, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	message := "Paylaşımınız organizatör onayına gönderildi."
	if status == models.MediaStatusApproved {
		message = "Paylaşımınız duvarda yayınlandı."
	}
	inertia.Flash(r, "notice", message)
	return web.Redirect(wallURL(slug))
}

type postForm struct {
	Kind       string      `json:"kind"`
	Caption    string      `json:"caption"`
	LinkURL    string      `json:"link_url"`
	Visibility string      `json:"visibility"`
	TeamID     string      `json:"team_id"`
	Tags       []string    `json:"tags"`
	File       *web.Upload `json:"file"`
}

func (f postForm) input() (services.MediaPostInput, error) {
	in := services.MediaPostInput{Kind: f.Kind, Caption: f.Caption, LinkURL: f.LinkURL, Visibility: f.Visibility, Upload: f.File}
	if raw := strings.TrimSpace(f.TeamID); raw != "" && raw != "0" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return in, &services.EventInputError{Field: "team_id", Message: "Geçersiz takım seçimi."}
		}
		in.TeamID = id
	}
	if len(f.Tags) > models.MaxMediaPersonTags {
		return in, &services.EventInputError{Field: "tags",
			Message: fmt.Sprintf("Bir paylaşımda en fazla %d kişi etiketlenebilir.", models.MaxMediaPersonTags)}
	}
	for _, raw := range f.Tags {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || id <= 0 {
			return in, &services.EventInputError{Field: "tags", Message: "Geçersiz kişi etiketi."}
		}
		in.TaggedUserIDs = append(in.TaggedUserIDs, id)
	}
	return in, nil
}

func PostShow(r *web.Request) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Sosyal.PostDetail(r, r.PathValue("slug"), id)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Sosyal/Gonderi", inertia.Props{"page": view}).WithHeader("Cache-Control", "no-store")
}

func image(r *web.Request, thumb bool) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, cacheable, err := services.From(r).Sosyal.MediaImage(r, r.PathValue("slug"), id, thumb)
	if err != nil {
		return respondError(err)
	}
	data, err := storage.From(r).Get(r, key)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	cache := "private, no-store"
	if cacheable {
		cache = "public, max-age=60"
	}
	return (&web.Response{Status: http.StatusOK, Header: http.Header{"Content-Type": {"image/jpeg"}}, Body: data}).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox").
		WithHeader("Content-Disposition", "inline").
		WithHeader("Cache-Control", cache)
}

func ImageShow(r *web.Request) *web.Response { return image(r, false) }

func ThumbShow(r *web.Request) *web.Response { return image(r, true) }

func LikeStore(r *web.Request) *web.Response { return setLike(r, true) }

func LikeDestroy(r *web.Request) *web.Response { return setLike(r, false) }

func setLike(r *web.Request, liked bool) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	slug := r.PathValue("slug")
	if err := services.From(r).Sosyal.SetLike(r, slug, id, liked); err != nil {
		return respondError(err)
	}
	return web.Back()
}

type commentForm struct {
	Body string `json:"body"`
}

func CommentStore(r *web.Request) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	slug := r.PathValue("slug")
	form, err := r.Bind[commentForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.AddComment(r, slug, id, form.Body, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yorumunuz eklendi.")
	return web.Redirect(postURL(slug, id))
}

type reportForm struct {
	Reason string `json:"reason"`
}

func ReportStore(r *web.Request) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	slug := r.PathValue("slug")
	form, err := r.Bind[reportForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.ReportPost(r, slug, id, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Bildiriminiz organizatörlere iletildi.")
	return web.Redirect(postURL(slug, id))
}

func TagDestroy(r *web.Request) *web.Response {
	id, ok := postID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	slug := r.PathValue("slug")
	if err := services.From(r).Sosyal.RemoveOwnTag(r, slug, id, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Etiketiniz kaldırıldı.")
	return web.Redirect(wallURL(slug))
}

func AlbumIndex(r *web.Request) *web.Response {
	view, err := services.From(r).Sosyal.Albums(r, r.PathValue("slug"))
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Sosyal/Albumler", inertia.Props{"page": view}).WithHeader("Cache-Control", "no-store")
}

func AlbumShow(r *web.Request) *web.Response {
	id, err := r.PathInt("album")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Sosyal.Album(r, r.PathValue("slug"), id)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Sosyal/Album", inertia.Props{"page": view}).WithHeader("Cache-Control", "no-store")
}
