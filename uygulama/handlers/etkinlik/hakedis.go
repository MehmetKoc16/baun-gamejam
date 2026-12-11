package etkinlik

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type RequirePayoutOrganizer struct{}

func (RequirePayoutOrganizer) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.EventOrganizerOnly(eventID(r))); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

func payoutError(err error) *web.Response {
	var query *db.QueryError
	if errors.As(err, &query) && !db.IsNotFound(err) {
		// PostgreSQL ayrıntılarında başarısız satırın ücret alanları bulunabilir.
		return web.Abort(http.StatusInternalServerError)
	}
	return trainingRespondError(err)
}

func payoutSaved(r *web.Request, page, message string) *web.Response {
	inertia.Flash(r, "notice", message)
	return web.Redirect(management + "/" + strconv.FormatInt(eventID(r), 10) + "/" + page)
}

type rateCardForm struct {
	UserID       int64  `json:"user_id"`
	TrainingID   int64  `json:"training_id"`
	Role         string `json:"role"`
	HourlyAmount string `json:"hourly_amount"`
	Currency     string `json:"currency"`
	ValidFrom    string `json:"valid_from"`
	ValidUntil   string `json:"valid_until"`
}

func RatesIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Hakedis.Rates(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Tarifeler", inertia.Props{"page": page})
}

func RateShow(r *web.Request) *web.Response {
	id, err := r.PathInt("rate")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	rate, err := services.From(r).Hakedis.Rate(r, eventID(r), id)
	if err != nil {
		return payoutError(err)
	}
	return web.JSON(rate).WithHeader("Cache-Control", "no-store")
}

func StoreRate(r *web.Request) *web.Response {
	form, err := r.Bind[rateCardForm]()
	if err != nil {
		return payoutError(err)
	}
	from, err := time.Parse(time.RFC3339, strings.TrimSpace(form.ValidFrom))
	if err != nil {
		return web.Invalid("valid_from", "Başlangıcı saat dilimiyle girin (ör. 2027-03-08T10:00:00+03:00).")
	}
	var until *time.Time
	if raw := strings.TrimSpace(form.ValidUntil); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return web.Invalid("valid_until", "Bitişi saat dilimiyle girin (ör. 2027-03-08T10:00:00+03:00).")
		}
		until = &parsed
	}
	if err := services.From(r).Hakedis.CreateRate(r, eventID(r), services.RateCardInput{
		UserID: form.UserID, TrainingID: form.TrainingID, Role: form.Role, HourlyAmount: form.HourlyAmount,
		Currency: form.Currency, ValidFrom: from, ValidUntil: until,
	}, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "tarifeler", "Tarife eklendi.")
}

func PayoutsIndex(r *web.Request) *web.Response {
	report, err := services.From(r).Hakedis.Report(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Hakedisler", inertia.Props{"report": report})
}

func PayoutShow(r *web.Request) *web.Response {
	id, err := r.PathInt("payout")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	payout, err := services.From(r).Hakedis.Detail(r, eventID(r), id)
	if err != nil {
		return payoutError(err)
	}
	return web.JSON(payout).WithHeader("Cache-Control", "no-store")
}

func StorePayouts(r *web.Request) *web.Response {
	id, err := r.PathInt("training")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Hakedis.CreatePayouts(r, eventID(r), id, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "hakedisler", "Eğitimin hakedişleri hazırlandı.")
}

type payoutMinutesForm struct {
	ActualMinutes int64 `json:"actual_minutes"`
}

func UpdatePayoutMinutes(r *web.Request) *web.Response {
	id, err := r.PathInt("payout")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[payoutMinutesForm]()
	if err != nil {
		return payoutError(err)
	}
	if err := services.From(r).Hakedis.UpdateMinutes(r, eventID(r), id, form.ActualMinutes, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "hakedisler", "Gerçekleşen süre kaydedildi.")
}

func ApprovePayout(r *web.Request) *web.Response {
	id, err := r.PathInt("payout")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Hakedis.Approve(r, eventID(r), id, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "hakedisler", "Hakediş onaylandı.")
}

type payoutAdjustmentForm struct {
	MinutesDelta int64  `json:"minutes_delta"`
	Reason       string `json:"reason"`
}

func StorePayoutAdjustment(r *web.Request) *web.Response {
	id, err := r.PathInt("payout")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[payoutAdjustmentForm]()
	if err != nil {
		return payoutError(err)
	}
	if err := services.From(r).Hakedis.AddAdjustment(r, eventID(r), id, form.MinutesDelta, form.Reason, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "hakedisler", "Süre düzeltmesi kaydedildi.")
}

type payoutPaymentForm struct {
	AdjustmentID int64  `json:"adjustment_id"`
	PaidAt       string `json:"paid_at"`
	Description  string `json:"description"`
}

func StorePayoutPayment(r *web.Request) *web.Response {
	id, err := r.PathInt("payout")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[payoutPaymentForm]()
	if err != nil {
		return payoutError(err)
	}
	paidAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.PaidAt))
	if err != nil {
		return web.Invalid("paid_at", "Ödeme tarihini saat dilimiyle girin (ör. 2027-03-08T10:00:00+03:00).")
	}
	if err := services.From(r).Hakedis.RecordPayment(r, eventID(r), id, form.AdjustmentID, paidAt, form.Description, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "hakedisler", "Ödeme kaydedildi.")
}

func PayoutsExport(r *web.Request) *web.Response {
	filename, content, err := services.From(r).Hakedis.ExportCSV(r, eventID(r), services.Istekten(r))
	if err != nil {
		return payoutError(err)
	}
	return web.Attachment(filename, strings.NewReader(content)).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}
