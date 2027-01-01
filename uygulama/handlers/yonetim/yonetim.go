package yonetim

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.SystemAdmin); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

type userForm struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *userForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Ad soyad girin."), rule.Max(150).Message("Ad soyad en fazla 150 karakter olabilir.")),
		rule.Field(&f.Email, rule.Required.Message("E-posta adresini girin."), rule.Email.Message("Geçerli bir e-posta adresi girin."),
			rule.Max(254).Message("E-posta en fazla 254 karakter olabilir.")),
	)
}

func Accounts(r *web.Request) *web.Response {
	after, _ := strconv.ParseInt(r.URL.Query().Get("sonra"), 10, 64)
	rows, err := services.From(r).Kimlik.Accounts(r, max(after, 0))
	if err != nil {
		return web.Fail(err)
	}
	var next int64
	if len(rows) > services.AuditPageSize {
		rows = rows[:services.AuditPageSize]
		next = rows[len(rows)-1].ID
	}
	return inertia.Render("Yonetim/Kullanicilar", inertia.Props{"accounts": rows, "next": next}).WithHeader("Cache-Control", "no-store")
}

func CreateAccount(r *web.Request) *web.Response {
	f, err := r.Validate[userForm]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.TrimSpace(f.Name) == "" {
		return web.Invalid("name", "Ad soyad girin.")
	}
	err = services.From(r).Kimlik.CreateUser(r, services.Istekten(r), models.CurrentUser(r).ID, f.Name, f.Email)
	if errors.Is(err, services.ErrDuplicateEmail) {
		return web.Invalid("email", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Kullanıcı oluşturuldu. Aktivasyon iletisi sıraya alındı.")
	return web.Redirect("/yonetim/kullanicilar")
}

func Deactivate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	actor := models.CurrentUser(r).ID
	err = services.From(r).Kimlik.Deactivate(r, services.Istekten(r), actor, id)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, services.ErrLastAdmin) || errors.Is(err, services.ErrSampleAccount) {
		return web.Invalid("user", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if actor == id {
		inertia.ClearHistory(r)
		return web.Redirect("/giris")
	}
	inertia.Flash(r, "notice", "Hesap pasifleştirildi ve oturumları kapatıldı.")
	return web.Redirect("/yonetim/kullanicilar")
}

func Reactivate(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	linkSent, err := services.From(r).Kimlik.Reactivate(r, services.Istekten(r), models.CurrentUser(r).ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, services.ErrAlreadyActive) {
		return web.Invalid("user", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if linkSent {
		inertia.Flash(r, "notice", "Yeni aktivasyon bağlantısı sıraya alındı. Önceki bağlantılar geçersiz oldu.")
	} else {
		inertia.Flash(r, "notice", "Hesap yeniden etkinleştirildi. Kullanıcı eski parolasıyla giriş yapabilir.")
	}
	return web.Redirect("/yonetim/kullanicilar")
}

func Audit(r *web.Request) *web.Response {
	params := r.URL.Query()
	user, _ := strconv.ParseInt(params.Get("kullanici"), 10, 64)
	before, _ := strconv.ParseInt(params.Get("once"), 10, 64)
	action := params.Get("eylem")
	if len(action) > 64 {
		return web.Abort(http.StatusBadRequest)
	}
	rows, err := services.From(r).Kimlik.AuditEntries(r, user, before, action)
	if err != nil {
		return web.Fail(err)
	}
	var next int64
	if len(rows) > services.AuditPageSize {
		rows = rows[:services.AuditPageSize]
		next = rows[len(rows)-1].ID
	}
	return inertia.Render("Yonetim/Denetim", inertia.Props{"entries": rows, "next": next, "userFilter": user, "actionFilter": action}).
		WithHeader("Cache-Control", "no-store")
}
