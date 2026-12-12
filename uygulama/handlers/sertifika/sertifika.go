package sertifika

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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

// privatePage doğrulama yanıtının önbelleğe, arama motoruna ve yönlendiren başlığına
// düşmemesini sağlar.
func privatePage(res *web.Response) *web.Response {
	return res.WithHeader("Cache-Control", "no-store").WithHeader("X-Robots-Tag", "noindex, nofollow").
		WithHeader("Referrer-Policy", "no-referrer")
}

func VerifyForm(r *web.Request) *web.Response {
	if number := strings.TrimSpace(r.URL.Query().Get("no")); number != "" && len(number) <= 40 {
		return web.Redirect("/sertifika-dogrula/" + url.PathEscape(number))
	}
	return privatePage(inertia.Render("Sertifika/Dogrula", inertia.Props{"verification": nil}))
}

func VerifyShow(r *web.Request) *web.Response {
	verification, err := services.From(r).Sertifika.Verify(r, r.PathValue("number"))
	if err != nil {
		return privatePage(respondError(err))
	}
	return privatePage(inertia.Render("Sertifika/Dogrula", inertia.Props{"verification": verification}))
}

func Index(r *web.Request) *web.Response {
	certificates, err := services.From(r).Sertifika.Mine(r)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Sertifika/Listem", inertia.Props{"certificates": certificates}).WithHeader("Cache-Control", "no-store")
}

func Download(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("certificate"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	name, pdf, err := services.From(r).Sertifika.OwnPDF(r, id)
	if err != nil {
		return respondError(err)
	}
	return (&web.Response{Status: http.StatusOK, Header: http.Header{}, Body: pdf}).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", `attachment; filename="`+name+`"`).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "private, no-store")
}
