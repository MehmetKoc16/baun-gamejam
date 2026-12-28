package kimlik

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type profileForm struct {
	Name               string `json:"name"`
	Phone              string `json:"phone"`
	GitHubURL          string `json:"github_url"`
	Bio                string `json:"bio"`
	ArchiveNameConsent bool   `json:"archive_name_consent"`
}

func (f *profileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Adınızı girin."), rule.Max(300)),
		rule.Field(&f.Phone, rule.Max(32)),
		rule.Field(&f.GitHubURL, rule.Max(255)),
		rule.Field(&f.Bio, rule.Max(1500)),
	)
}

func Profile(r *web.Request) *web.Response {
	profile, err := (services.Profil{}).Show(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Kimlik/Profil", inertia.Props{"profile": profile}).WithHeader("Cache-Control", "no-store")
}

func UpdateProfile(r *web.Request) *web.Response {
	f, err := r.Validate[profileForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = (services.Profil{}).Update(r, services.ProfilGirdisi{
		Name: f.Name, Phone: f.Phone, GitHubURL: f.GitHubURL, Bio: f.Bio, ArchiveNameConsent: f.ArchiveNameConsent,
	}, services.Istekten(r))
	var inputErr *services.EventInputError
	if errors.As(err, &inputErr) {
		return web.Invalid(inputErr.Field, inputErr.Message)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "notice", "Profiliniz güncellendi.")
	return done(r, "/profil")
}
