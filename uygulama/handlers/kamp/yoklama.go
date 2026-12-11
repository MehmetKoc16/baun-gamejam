package kamp

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type attendanceSessionForm struct {
	OpensAt   string `json:"opens_at"`
	ClosesAt  string `json:"closes_at"`
	LateAfter string `json:"late_after"`
}

type manualAttendanceForm struct {
	ParticipantUserID int64  `json:"participant_user_id"`
	Status            string `json:"status"`
	Reason            string `json:"reason"`
}

func attendanceSessionPath(slug string, trainingID, sessionID int64) string {
	return trainingPath(slug, trainingID) + "/yoklama/" + strconv.FormatInt(sessionID, 10)
}

func StoreAttendanceSession(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[attendanceSessionForm]()
	if err != nil {
		return respondError(err)
	}
	opensAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.OpensAt))
	if err != nil {
		return web.Invalid("opens_at", "Açılış zamanını RFC3339 biçiminde girin (ör. 2027-03-08T10:00:00+03:00).")
	}
	closesAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.ClosesAt))
	if err != nil {
		return web.Invalid("closes_at", "Kapanış zamanını RFC3339 biçiminde girin (ör. 2027-03-08T12:00:00+03:00).")
	}
	var lateAfter *time.Time
	if rawLate := strings.TrimSpace(form.LateAfter); rawLate != "" {
		parsedLate, err := time.Parse(time.RFC3339, rawLate)
		if err != nil {
			return web.Invalid("late_after", "Geç kalma eşiğini RFC3339 biçiminde girin.")
		}
		lateAfter = &parsedLate
	}

	sessionID, err := services.From(r).Yoklama.CreateSession(r, slug, trainingID, services.AttendanceSessionInput{
		OpensAt:   opensAt,
		ClosesAt:  closesAt,
		LateAfter: lateAfter,
	}, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yoklama oturumu açıldı.")
	return web.Redirect(attendanceSessionPath(slug, trainingID, sessionID))
}

func ShowAttendanceSession(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Yoklama.SessionDetail(r, slug, trainingID, sessionID)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/YoklamaOturumu", inertia.Props{
		"detail": view,
	}).WithHeader("Cache-Control", "no-store")
}

func IssueAttendanceQR(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	tok, err := services.From(r).Yoklama.IssueQRToken(r, slug, trainingID, sessionID)
	if err != nil {
		return respondError(err)
	}
	return web.JSON(tok).WithHeader("Cache-Control", "no-store")
}

func CloseAttendanceSession(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Yoklama.CloseSession(r, slug, trainingID, sessionID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yoklama oturumu kapatıldı.")
	return web.Redirect(attendanceSessionPath(slug, trainingID, sessionID))
}

func CancelAttendanceSession(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Yoklama.CancelSession(r, slug, trainingID, sessionID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yoklama oturumu iptal edildi.")
	return web.Redirect(attendanceSessionPath(slug, trainingID, sessionID))
}

func RecordManualAttendance(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	trainingID, err := r.PathInt("training")
	if err != nil || trainingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[manualAttendanceForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Yoklama.RecordManual(r, slug, trainingID, sessionID, services.ManualAttendanceInput{
		ParticipantUserID: form.ParticipantUserID,
		Status:            strings.TrimSpace(form.Status),
		Reason:            form.Reason,
	}, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Yoklama kaydı güncellendi.")
	return web.Redirect(attendanceSessionPath(slug, trainingID, sessionID))
}

func AttendanceScanPage(r *web.Request) *web.Response {
	token := r.PathValue("token")
	preview, err := services.From(r).Yoklama.PreviewQRToken(r, token)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/Yoklama", inertia.Props{
		"preview": preview,
	}).WithHeader("Cache-Control", "no-store")
}

func AttendanceScanSubmit(r *web.Request) *web.Response {
	token := r.PathValue("token")
	res, err := services.From(r).Yoklama.CheckInByQR(r, token, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	msg := "Yoklamanız alındı."
	if res.Status == models.AttendanceLate {
		msg = "Yoklamanız geç katılım olarak alındı."
	}
	inertia.Flash(r, "notice", msg)
	return web.Redirect("/etkinlikler/" + res.EventSlug + "/kamp/devam")
}

func MyAttendance(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	view, err := services.From(r).Yoklama.MyAttendance(r, slug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/Devam", inertia.Props{
		"attendance": view,
	}).WithHeader("Cache-Control", "no-store")
}
