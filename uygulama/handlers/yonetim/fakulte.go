package yonetim

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

type nameForm struct {
	Name string `json:"name"`
}

type activeForm struct {
	IsActive bool `json:"is_active"`
}

func Faculties(r *web.Request) *web.Response {
	rows, err := services.From(r).Fakulte.List(r, false)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Yonetim/Fakulteler", inertia.Props{"faculties": rows}).
		WithHeader("Cache-Control", "no-store")
}

func CreateFaculty(r *web.Request) *web.Response {
	form, err := r.Bind[nameForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = services.From(r).Fakulte.CreateFaculty(r, services.Istekten(r), form.Name)
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Fakülte eklendi.")
	return web.Redirect("/yonetim/fakulteler")
}

func SetFacultyStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("faculty"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[activeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Fakulte.SetFacultyActive(r, services.Istekten(r), id, form.IsActive)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Fakülte durumu güncellendi.")
	return web.Redirect("/yonetim/fakulteler")
}

func CreateDepartment(r *web.Request) *web.Response {
	facultyID, err := strconv.ParseInt(r.PathValue("faculty"), 10, 64)
	if err != nil || facultyID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[nameForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = services.From(r).Fakulte.CreateDepartment(r, services.Istekten(r), facultyID, form.Name)
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Bölüm eklendi.")
	return web.Redirect("/yonetim/fakulteler")
}

func SetDepartmentStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("department"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[activeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Fakulte.SetDepartmentActive(r, services.Istekten(r), id, form.IsActive)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Bölüm durumu güncellendi.")
	return web.Redirect("/yonetim/fakulteler")
}
