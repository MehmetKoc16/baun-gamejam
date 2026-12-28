package etkinlik

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func FAQIndex(r *web.Request) *web.Response {
	event, faqs, err := services.From(r).Etkinlik.FAQs(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Sss", inertia.Props{"event": event, "faqs": faqs})
}

func FAQUpdate(r *web.Request) *web.Response {
	form, err := r.JSON[struct {
		FAQs []services.EventFAQ `json:"faqs"`
	}]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.ReplaceFAQs(r, id, form.FAQs); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Sık sorulan sorular kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/sss")
}
