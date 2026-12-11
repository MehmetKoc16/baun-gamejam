package jam

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/services"
)

type creativeInputsForm struct {
	InputsJSON string                       `json:"inputs_json"`
	Items      []services.CreativeInputItem `json:"items"`
}

type teamProfileForm struct {
	Name          string      `json:"name"`
	Profile       string      `json:"profile"`
	RepositoryURL string      `json:"repository_url"`
	Logo          *web.Upload `json:"logo"`
}

type leaveEventForm struct {
	Reason string `json:"reason"`
}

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

func InputsShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	view, err := services.From(r).Jam.MyCreativeInputs(r, slug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Jam/Girdilerim", inertia.Props{
		"page": view,
	}).WithHeader("Cache-Control", "no-store")
}

func InputsStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	form, err := r.Bind[creativeInputsForm]()
	if err != nil {
		return respondError(err)
	}
	items := form.Items
	if raw := strings.TrimSpace(form.InputsJSON); raw != "" {
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			return web.Invalid("inputs", "Yaratıcı girdiler okunamadı.")
		}
	}
	if err := services.From(r).Jam.SaveCreativeInputs(r, slug, items, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yaratıcı girdileriniz kaydedildi.")
	return web.Redirect("/etkinlikler/" + slug + "/girdilerim")
}

func TeamShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	view, err := services.From(r).Jam.TeamWorkspace(r, slug, 0)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Jam/Takim", inertia.Props{
		"workspace": view,
	}).WithHeader("Cache-Control", "no-store")
}

func TeamShowByID(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Jam.TeamWorkspace(r, slug, teamID)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Jam/Takim", inertia.Props{
		"workspace": view,
	}).WithHeader("Cache-Control", "no-store")
}

func TeamUpdate(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[teamProfileForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Jam.UpdateTeamProfile(r, slug, teamID, form.Name, form.Profile, form.RepositoryURL, form.Logo, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Takım profili güncellendi.")
	return web.Redirect("/etkinlikler/" + slug + "/takim/" + strconv.FormatInt(teamID, 10))
}

func TeamLogo(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, mimeType, err := services.From(r).Jam.TeamLogoFile(r, slug, teamID)
	if err != nil {
		return respondError(err)
	}
	data, err := storage.From(r).Get(r, key)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return (&web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {mimeType}},
		Body:   data,
	}).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "private, no-store")
}

func LeaveEvent(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	form, err := r.Bind[leaveEventForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Jam.LeaveEvent(r, slug, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Etkinlikten ayrıldınız.")
	return web.Redirect("/oturumlar")
}
