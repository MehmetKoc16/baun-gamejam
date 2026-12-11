package etkinlik

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

type trainingForm struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Location       string `json:"location"`
	StartsAt       string `json:"starts_at"`
	EndsAt         string `json:"ends_at"`
	PlannedMinutes int    `json:"planned_minutes"`
	Status         string `json:"status"`
}

type instructorAssignForm struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}

func trainingRespondError(err error) *web.Response {
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return respondError(err)
}

func trainingsRedirect(id int64) string {
	return management + "/" + strconv.FormatInt(id, 10) + "/egitimler"
}

func TrainingsIndex(r *web.Request) *web.Response {
	overview, err := services.From(r).Kamp.ManagementOverview(r, eventID(r))
	if err != nil {
		return trainingRespondError(err)
	}
	return eventPage("Etkinlik/Egitimler", inertia.Props{
		"overview": overview,
	})
}

func StoreTraining(r *web.Request) *web.Response {
	form, err := r.Bind[trainingForm]()
	if err != nil {
		return trainingRespondError(err)
	}
	startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.StartsAt))
	if err != nil {
		return web.Invalid("starts_at", "Başlangıç zamanını RFC3339 biçiminde girin (ör. 2027-03-08T10:00:00+03:00).")
	}
	endsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.EndsAt))
	if err != nil {
		return web.Invalid("ends_at", "Bitiş zamanını RFC3339 biçiminde girin (ör. 2027-03-08T12:00:00+03:00).")
	}
	id := eventID(r)
	_, err = services.From(r).Kamp.CreateTraining(r, id, services.TrainingInput{
		Title:          form.Title,
		Description:    form.Description,
		Location:       form.Location,
		StartsAt:       startsAt,
		EndsAt:         endsAt,
		PlannedMinutes: form.PlannedMinutes,
	}, services.Istekten(r))
	if err != nil {
		return trainingRespondError(err)
	}
	inertia.Flash(r, "notice", "Eğitim oluşturuldu.")
	return web.Redirect(trainingsRedirect(id))
}

func UpdateTraining(r *web.Request) *web.Response {
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[trainingForm]()
	if err != nil {
		return trainingRespondError(err)
	}
	startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.StartsAt))
	if err != nil {
		return web.Invalid("starts_at", "Başlangıç zamanını RFC3339 biçiminde girin.")
	}
	endsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.EndsAt))
	if err != nil {
		return web.Invalid("ends_at", "Bitiş zamanını RFC3339 biçiminde girin.")
	}
	id := eventID(r)
	notified, err := services.From(r).Kamp.UpdateTraining(r, id, trainingID, services.TrainingInput{
		Title:          form.Title,
		Description:    form.Description,
		Location:       form.Location,
		StartsAt:       startsAt,
		EndsAt:         endsAt,
		PlannedMinutes: form.PlannedMinutes,
		Status:         strings.TrimSpace(form.Status),
	}, services.Istekten(r))
	if err != nil {
		return trainingRespondError(err)
	}
	if notified > 0 {
		inertia.Flash(r, "notice", "Eğitim güncellendi ve program değişikliği bildirimi "+strconv.Itoa(notified)+" kişi için kuyruğa alındı.")
	} else {
		inertia.Flash(r, "notice", "Eğitim güncellendi.")
	}
	return web.Redirect(trainingsRedirect(id))
}

func CancelTraining(r *web.Request) *web.Response {
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	id := eventID(r)
	notified, err := services.From(r).Kamp.CancelTraining(r, id, trainingID, services.Istekten(r))
	if err != nil {
		return trainingRespondError(err)
	}
	if notified > 0 {
		inertia.Flash(r, "notice", "Eğitim iptal edildi ve bildirim "+strconv.Itoa(notified)+" kişi için kuyruğa alındı.")
	} else {
		inertia.Flash(r, "notice", "Eğitim iptal edildi.")
	}
	return web.Redirect(trainingsRedirect(id))
}

func AssignInstructor(r *web.Request) *web.Response {
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[instructorAssignForm]()
	if err != nil {
		return trainingRespondError(err)
	}
	id := eventID(r)
	if _, err := services.From(r).Kamp.AssignInstructor(r, id, trainingID, form.UserID, strings.TrimSpace(form.Role), services.Istekten(r)); err != nil {
		return trainingRespondError(err)
	}
	inertia.Flash(r, "notice", "Eğitmen ataması kaydedildi.")
	return web.Redirect(trainingsRedirect(id))
}

func RemoveInstructor(r *web.Request) *web.Response {
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	assignmentID, err := r.PathInt("assignment")
	if err != nil || assignmentID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	id := eventID(r)
	if err := services.From(r).Kamp.RemoveInstructor(r, id, trainingID, assignmentID, services.Istekten(r)); err != nil {
		return trainingRespondError(err)
	}
	inertia.Flash(r, "notice", "Eğitmen ataması kaldırıldı.")
	return web.Redirect(trainingsRedirect(id))
}
