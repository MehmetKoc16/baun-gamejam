package denemebasvuru

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var sonTarih = time.Date(2027, time.March, 1, 23, 59, 0, 0, time.FixedZone("Europe/Istanbul", 3*60*60))

type basvuruFormu struct {
	EtkinlikKodu string `json:"etkinlik_kodu"`
}

func (f *basvuruFormu) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EtkinlikKodu, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[basvuruFormu]()
	if err != nil {
		return web.Fail(err)
	}
	simdi := date.Now(r)
	if simdi.After(sonTarih) {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: "Başvuru süresi doldu."})
	}
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		return db.Table("deneme_basvurular").Insert(ctx, db.Values{
			"user_id": userID, "etkinlik_kodu": form.EtkinlikKodu,
			"created_at": simdi, "updated_at": simdi,
		})
	})
	if db.IsUniqueViolation(err) {
		return web.Fail(&web.Error{Status: http.StatusConflict, Message: "Bu etkinlik için aktif başvuru var."})
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"etkinlik_kodu": form.EtkinlikKodu}).WithStatus(http.StatusCreated)
}
