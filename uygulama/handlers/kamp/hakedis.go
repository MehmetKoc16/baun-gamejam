package kamp

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func MyPayouts(r *web.Request) *web.Response {
	report, err := services.From(r).Hakedis.Mine(r, r.PathValue("slug"))
	if err != nil {
		var query *db.QueryError
		if errors.As(err, &query) && !db.IsNotFound(err) {
			return web.Abort(http.StatusInternalServerError)
		}
		return respondError(err)
	}
	return inertia.Render("Kamp/Hakedisim", inertia.Props{"report": report}).WithHeader("Cache-Control", "no-store")
}
