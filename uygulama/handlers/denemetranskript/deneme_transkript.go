package denemetranskript

import (
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type transkriptFormu struct {
	Dosya *web.Upload `json:"dosya"`
}

func (f *transkriptFormu) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Dosya, rule.Required, rule.Mimes("pdf"), rule.Max(10*1024)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[transkriptFormu]()
	if err != nil {
		return web.Fail(err)
	}
	yol, err := form.Dosya.Store(r, storage.Use("local"), "deneme_transkriptler")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"yol": yol}).WithStatus(http.StatusCreated)
}
