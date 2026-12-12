package bildirim

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func respondError(err error) *web.Response {
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func Index(r *web.Request) *web.Response {
	page, err := services.From(r).Bildirim.Mine(r)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Bildirim/Liste", inertia.Props{"page": page}).WithHeader("Cache-Control", "no-store")
}

func Read(r *web.Request) *web.Response {
	id, err := r.PathInt("notification")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Bildirim.MarkRead(r, id); err != nil {
		return respondError(err)
	}
	return web.Redirect("/bildirimler")
}

func ReadAll(r *web.Request) *web.Response {
	if err := services.From(r).Bildirim.MarkAllRead(r); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Tüm bildirimler okundu olarak işaretlendi.")
	return web.Redirect("/bildirimler")
}
