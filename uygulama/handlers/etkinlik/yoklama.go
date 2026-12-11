package etkinlik

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func AttendanceReport(r *web.Request) *web.Response {
	filter := r.URL.Query().Get("filtre")
	report, err := services.From(r).Yoklama.EventAttendanceReport(r, eventID(r), filter)
	if err != nil {
		return trainingRespondError(err)
	}
	return eventPage("Etkinlik/Devam", inertia.Props{
		"report": report,
	})
}
