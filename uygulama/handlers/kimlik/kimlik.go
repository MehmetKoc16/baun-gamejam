package kimlik

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type emailForm struct {
	Email string `json:"email"`
}

func emailRules(email *string) validation.FieldRules {
	return rule.Field(email, rule.Required.Message("E-posta adresini girin."),
		rule.Email.Message("Geçerli bir e-posta adresi girin."), rule.Max(254).Message("E-posta en fazla 254 karakter olabilir."))
}

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		emailRules(&f.Email),
		rule.Field(&f.Password, rule.Required.Message("Parolanızı girin."), hash.Password.Message("Parola en fazla 72 bayt olabilir.")),
	)
}

type tokenForm struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *tokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required.Message(services.ErrToken.Error()),
			rule.Regex("^[A-Za-z0-9_-]{43}$").Message(services.ErrToken.Error())),
		passwordRules(&f.Password),
	)
}

type changeForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *changeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required.Message("Mevcut parolanızı girin."),
			hash.Password.Message("Parola en fazla 72 bayt olabilir.")),
		passwordRules(&f.Password),
	)
}

func passwordRules(password *string) validation.FieldRules {
	return rule.Field(password, rule.Required.Message("Yeni parolanızı girin."),
		rule.Min(10).Message("Parola en az 10 karakter olmalı."), hash.Password.Message("Parola en fazla 72 bayt olabilir."),
		uncommonPassword{})
}

func LoginPage(_ *web.Request) *web.Response {
	return inertia.Render("Kimlik/Giris", inertia.Props{"samples": services.SampleAccounts()})
}

// LoginSample giriş sayfasındaki örnek hesabı parolasız açar; yalnız demo ortamında vardır.
func LoginSample(r *web.Request) *web.Response {
	err := services.From(r).Kimlik.LoginSample(r, r.PathValue("account"))
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	path, err := services.LandingPath(r)
	if err != nil {
		return web.Fail(err)
	}
	return done(r, path)
}

func Login(r *web.Request) *web.Response {
	f, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Kimlik.Login(r, f.Email, f.Password)
	switch {
	case errors.Is(err, services.ErrCredentials):
		return web.Invalid("email", services.ErrCredentials.Error())
	case errors.Is(err, services.ErrThrottled):
		return web.Fail(err).WithHeader("Retry-After", "60")
	case err != nil:
		return web.Fail(err)
	}
	path, err := services.LandingPath(r)
	if err != nil {
		return web.Fail(err)
	}
	return done(r, path)
}

// Home oturumu açık kullanıcıyı kendi işine götürür (giriş sayfası da buraya yönlendirir).
func Home(r *web.Request) *web.Response {
	path, err := services.LandingPath(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(path)
}

func Logout(r *web.Request) *web.Response {
	if err := services.From(r).Kimlik.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return done(r, "/giris")
}

func ActivationPage(_ *web.Request) *web.Response {
	return linkPage(services.Activation)
}

func ResetPage(_ *web.Request) *web.Response {
	return linkPage(services.PasswordReset)
}

func linkPage(purpose string) *web.Response {
	return inertia.Render("Kimlik/Baglanti", inertia.Props{"purpose": purpose}).WithHeader("Referrer-Policy", "no-referrer").WithHeader("Cache-Control", "no-store")
}

func Activate(r *web.Request) *web.Response {
	return consume(r, services.Activation, "Hesabınız etkinleştirildi. Giriş yapabilirsiniz.")
}

func Reset(r *web.Request) *web.Response {
	return consume(r, services.PasswordReset, "Parolanız sıfırlandı. Yeni parolanızla giriş yapabilirsiniz.")
}

func consume(r *web.Request, purpose, message string) *web.Response {
	f, err := r.Validate[tokenForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Kimlik.ConsumeLink(r, services.Istekten(r), purpose, f.Token, f.Password)
	if errors.Is(err, services.ErrToken) {
		return web.Invalid("token", services.ErrToken.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", message)
	inertia.ClearHistory(r)
	return done(r, "/giris")
}

func RequestResetPage(_ *web.Request) *web.Response {
	return inertia.Render("Kimlik/SifirlamaIstegi")
}

func RequestReset(r *web.Request) *web.Response {
	var f emailForm
	if err := r.ValidateInto(&f, emailRules(&f.Email)); err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Kimlik.RequestReset(r, f.Email); err != nil {
		// Teslimat hatası da hesap varlığına ilişkin bilgi vermemeli.
		slog.ErrorContext(r, "Parola sıfırlama isteği işlenemedi")
	}
	inertia.Flash(r, "notice", "Adres etkin bir hesaba aitse sıfırlama bağlantısı gönderilecektir.")
	return done(r, "/parolami-unuttum")
}

func PasswordPage(_ *web.Request) *web.Response {
	return inertia.Render("Kimlik/Parola")
}

func ChangePassword(r *web.Request) *web.Response {
	f, err := r.Validate[changeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Kimlik.ChangePassword(r, f.CurrentPassword, f.Password)
	if errors.Is(err, services.ErrCurrentPassword) {
		return web.Invalid("current_password", services.ErrCurrentPassword.Error())
	}
	if errors.Is(err, services.ErrSampleAccount) {
		return web.Invalid("current_password", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Parolanız değiştirildi. Diğer oturumlar kapatıldı.")
	return done(r, "/oturumlar")
}

func Sessions(r *web.Request) *web.Response {
	rows, err := services.From(r).Kimlik.Sessions(r, models.CurrentUser(r).ID, r.Session().ID())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Kimlik/Oturumlar", inertia.Props{"sessions": rows, "shared": services.SharedAccount(r)}).WithHeader("Cache-Control", "no-store")
}

func CloseOthers(r *web.Request) *web.Response {
	return closeSessions(r, "")
}

func CloseOne(r *web.Request) *web.Response {
	ref := r.PathValue("session")
	if len(ref) != 64 || strings.Trim(ref, "0123456789abcdef") != "" {
		return web.Abort(http.StatusNotFound)
	}
	return closeSessions(r, ref)
}

func closeSessions(r *web.Request, ref string) *web.Response {
	current, err := services.From(r).Kimlik.CloseSessions(r, ref)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, services.ErrSampleAccount):
		return web.Invalid("session", err.Error())
	case err != nil:
		return web.Fail(err)
	case current:
		inertia.ClearHistory(r)
		return done(r, "/giris")
	default:
		return done(r, "/oturumlar")
	}
}

func done(r *web.Request, path string) *web.Response {
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect(path)
}
