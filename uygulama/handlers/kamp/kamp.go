package kamp

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/services"
)

type materialForm struct {
	Title       string      `json:"title"`
	Kind        string      `json:"kind"`
	Visibility  string      `json:"visibility"`
	ExternalURL string      `json:"external_url"`
	File        *web.Upload `json:"file"`
}

type textBodyForm struct {
	Body string `json:"body"`
}

type feedbackForm struct {
	Rating      int    `json:"rating"`
	CommentBody string `json:"comment_body"`
}

func respondError(err error) *web.Response {
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if errors.Is(err, services.ErrCampForbidden) {
		return web.Fail(err)
	}
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func trainingPath(slug string, trainingID int64) string {
	return "/etkinlikler/" + slug + "/kamp/" + strconv.FormatInt(trainingID, 10)
}

func Schedule(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	onlyMine := r.URL.Query().Get("filtre") == "benim"
	view, err := services.From(r).Kamp.Schedule(r, slug, onlyMine)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/Takvim", inertia.Props{
		"schedule": view,
	}).WithHeader("Cache-Control", "no-store")
}

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	detail, err := services.From(r).Kamp.TrainingDetail(r, slug, trainingID)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/Egitim", inertia.Props{
		"detail": detail,
	}).WithHeader("Cache-Control", "no-store")
}

func StoreMaterial(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[materialForm]()
	if err != nil {
		return respondError(err)
	}
	_, err = services.From(r).Kamp.AddMaterial(r, slug, trainingID, services.MaterialInput{
		Title:       form.Title,
		Kind:        form.Kind,
		Visibility:  form.Visibility,
		ExternalURL: form.ExternalURL,
		File:        form.File,
	}, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Materyal eklendi.")
	return web.Redirect(trainingPath(slug, trainingID))
}

func DestroyMaterial(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	materialID, err := r.PathInt("material")
	if err != nil || materialID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Kamp.DeleteMaterial(r, slug, trainingID, materialID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Materyal silindi.")
	return web.Redirect(trainingPath(slug, trainingID))
}

func DownloadMaterial(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	materialID, err := r.PathInt("material")
	if err != nil || materialID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, filename, err := services.From(r).Kamp.ResolveMaterialForDownload(r, slug, trainingID, materialID, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	return web.DiskDownload(storage.From(r), key, filename).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}

func StoreQuestion(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[textBodyForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Kamp.AskQuestion(r, slug, trainingID, form.Body, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Sorunuz eklendi.")
	return web.Redirect(trainingPath(slug, trainingID))
}

func DestroyQuestion(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	questionID, err := r.PathInt("question")
	if err != nil || questionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Kamp.DeleteQuestion(r, slug, trainingID, questionID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Soru silindi.")
	return web.Redirect(trainingPath(slug, trainingID))
}

func StoreAnswer(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	questionID, err := r.PathInt("question")
	if err != nil || questionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[textBodyForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Kamp.AnswerQuestion(r, slug, trainingID, questionID, form.Body, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Cevabınız kaydedildi.")
	return web.Redirect(trainingPath(slug, trainingID))
}

func StoreFeedback(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[feedbackForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Kamp.SubmitFeedback(r, slug, trainingID, form.Rating, form.CommentBody, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Değerlendirmeniz kaydedildi.")
	return web.Redirect(trainingPath(slug, trainingID))
}
