package etkinlik

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func mediaURL(r *web.Request) string {
	return management + "/" + strconv.FormatInt(eventID(r), 10) + "/medya"
}

func mediaSaved(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "notice", message)
	return web.Redirect(mediaURL(r))
}

func MediaIndex(r *web.Request) *web.Response {
	view, err := services.From(r).Sosyal.ModerationOverview(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Medya", inertia.Props{"page": view})
}

type mediaModerationForm struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func MediaModerate(r *web.Request) *web.Response {
	postID, err := r.PathInt("post")
	if err != nil || postID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[mediaModerationForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.Moderate(r, eventID(r), postID, form.Decision, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Moderasyon kararı kaydedildi.")
}

type mediaReportForm struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

func MediaReportResolve(r *web.Request) *web.Response {
	reportID, err := r.PathInt("report")
	if err != nil || reportID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[mediaReportForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.ResolveReport(r, eventID(r), reportID, form.Action, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Bildirim sonuçlandırıldı.")
}

type mediaHideForm struct {
	Reason string `json:"reason"`
}

func MediaCommentHide(r *web.Request) *web.Response {
	commentID, err := r.PathInt("comment")
	if err != nil || commentID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[mediaHideForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.HideComment(r, eventID(r), commentID, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Yorum gizlendi.")
}

type mediaAlbumForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Visibility  string `json:"visibility"`
}

func MediaAlbumStore(r *web.Request) *web.Response {
	form, err := r.Bind[mediaAlbumForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Sosyal.CreateAlbum(r, eventID(r), form.Title, form.Description, form.Visibility, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Albüm oluşturuldu.")
}

type mediaAlbumItemForm struct {
	PostID int64 `json:"post_id"`
}

func MediaAlbumItemStore(r *web.Request) *web.Response {
	albumID, err := r.PathInt("album")
	if err != nil || albumID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[mediaAlbumItemForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Sosyal.AddAlbumItem(r, eventID(r), albumID, form.PostID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Paylaşım albüme eklendi.")
}

func MediaAlbumItemDestroy(r *web.Request) *web.Response {
	albumID, err := r.PathInt("album")
	if err != nil || albumID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	postID, err := r.PathInt("post")
	if err != nil || postID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Sosyal.RemoveAlbumItem(r, eventID(r), albumID, postID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return mediaSaved(r, "Paylaşım albümden çıkarıldı.")
}
