package basvuru

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

const accessRequestedNotice = "E-posta adresiniz bu etkinlik için uygunsa doğrulama bağlantısı gönderilecektir."

type emailRequestForm struct {
	Email string `json:"email"`
}

func (f *emailRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Üniversite e-posta adresinizi girin."),
			rule.Email.Message("Geçerli bir e-posta adresi girin."),
			rule.Max(254).Message("E-posta en fazla 254 karakter olabilir."),
		),
	)
}

type tokenVerifyForm struct {
	Token string `json:"token"`
}

func (f *tokenVerifyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token,
			rule.Required.Message(services.ErrToken.Error()),
			rule.Regex("^[A-Za-z0-9_-]{43}$").Message(services.ErrToken.Error()),
		),
	)
}

type applicationForm struct {
	FullName      string         `json:"full_name"`
	StudentNumber string         `json:"student_number"`
	Phone         string         `json:"phone"`
	FacultyID     int64          `json:"faculty_id"`
	DepartmentID  int64          `json:"department_id"`
	ClassYear     int            `json:"class_year"`
	GradeAverage  string         `json:"grade_average"`
	Category      string         `json:"category"`
	Answers       map[string]any `json:"answers"`
	AnswersJSON   string         `json:"answers_json"`
	Transcript    *web.Upload    `json:"transcript"`
}

func (f applicationForm) toInput() services.ApplicationInput {
	answers := f.Answers
	if answers == nil {
		answers = make(map[string]any)
	}
	if strings.TrimSpace(f.AnswersJSON) != "" {
		var parsed map[string]any
		if json.Unmarshal([]byte(f.AnswersJSON), &parsed) == nil {
			for k, v := range parsed {
				if _, exists := answers[k]; !exists {
					answers[k] = v
				}
			}
		}
	}
	return services.ApplicationInput{
		FullName:      f.FullName,
		StudentNumber: f.StudentNumber,
		Phone:         f.Phone,
		FacultyID:     f.FacultyID,
		DepartmentID:  f.DepartmentID,
		ClassYear:     f.ClassYear,
		GradeAverage:  f.GradeAverage,
		Category:      f.Category,
		Answers:       answers,
		Transcript:    f.Transcript,
	}
}

func respondError(err error) *web.Response {
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	var appInvalid *services.ApplicationValidationError
	if errors.As(err, &appInvalid) {
		return web.InvalidErrors(appInvalid.Fields)
	}
	if errors.Is(err, services.ErrApplicationWindowClosed) {
		return web.Fail(err)
	}
	if db.IsNotFound(err) || errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func requireSessionForEvent(r *web.Request, slug string) (services.PublicEventForApplication, services.ApplicantSession, *web.Response) {
	event, err := services.From(r).Basvuru.PublicEvent(r, slug)
	if err != nil {
		return event, services.ApplicantSession{}, respondError(err)
	}
	sess, ok := services.CurrentApplicantSession(r)
	if !ok {
		if r.Method == http.MethodGet && !r.ExpectsJSON() {
			return event, services.ApplicantSession{}, web.Redirect("/etkinlikler/" + slug + "/basvuru")
		}
		return event, services.ApplicantSession{}, web.Abort(http.StatusForbidden)
	}
	if sess.EventID != event.ID {
		return event, services.ApplicantSession{}, web.Abort(http.StatusForbidden)
	}
	return event, *sess, nil
}

func AccessPage(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	event, err := services.From(r).Basvuru.PublicEvent(r, slug)
	if err != nil {
		return respondError(err)
	}
	if sess, ok := services.CurrentApplicantSession(r); ok && sess.EventID == event.ID {
		return web.Redirect("/etkinlikler/" + slug + "/basvurum")
	}
	domains, err := services.From(r).Basvuru.AllowedEmailDomains(r, event.ID)
	if err != nil {
		return respondError(err)
	}
	_, ownApplication, err := services.From(r).Basvuru.AccountApplicant(r, event.ID)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Basvuru/Giris", inertia.Props{
		"event":        event,
		"emailEnabled": len(domains) > 0,
		"emailDomains": domains,
		"windowOpen":   event.WindowOpen(r),
		"hasOwn":       ownApplication,
		"demo":         services.DemoOrtami(),
	}).WithHeader("Cache-Control", "no-store")
}

func RequestAccess(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	form, err := r.Validate[emailRequestForm]()
	if err != nil {
		return respondError(err)
	}
	demoLink, err := services.From(r).Basvuru.RequestAccess(r, slug, form.Email)
	if errors.Is(err, services.ErrApplicationEmailDisabled) {
		return web.Invalid("email", err.Error())
	}
	if db.IsNotFound(err) || errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		slog.ErrorContext(r, "Başvuru doğrulama isteği işlenemedi")
	}
	if demoLink != "" {
		inertia.Flash(r, "demo_link", demoLink)
	} else {
		inertia.Flash(r, "notice", accessRequestedNotice)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/etkinlikler/" + slug + "/basvuru")
}

func VerifyPage(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	event, err := services.From(r).Basvuru.PublicEvent(r, slug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Basvuru/Dogrula", inertia.Props{"event": event}).
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("Cache-Control", "no-store")
}

func Verify(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	form, err := r.Validate[tokenVerifyForm]()
	if err != nil {
		return respondError(err)
	}
	_, err = services.From(r).Basvuru.ConsumeAccess(r, slug, form.Token)
	if errors.Is(err, services.ErrToken) {
		return web.Invalid("token", services.ErrToken.Error())
	}
	if err != nil {
		return respondError(err)
	}
	inertia.ClearHistory(r)
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/etkinlikler/" + slug + "/basvurum")
}

func Logout(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	r.Session().Forget(services.ApplicantSessionKey)
	inertia.ClearHistory(r)
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return web.Redirect("/etkinlikler/" + slug + "/basvuru")
}

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	event, sess, denied := requireSessionForEvent(r, slug)
	if denied != nil {
		own, ok, err := services.From(r).Basvuru.AccountApplicant(r, event.ID)
		if err != nil {
			return respondError(err)
		}
		if !ok {
			return denied
		}
		sess = own
	}
	workspace, err := services.From(r).Basvuru.Workspace(r, slug, sess)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Basvuru/Basvurum", inertia.Props{
		"workspace": workspace,
		"readOnly":  denied != nil,
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	_, sess, denied := requireSessionForEvent(r, slug)
	if denied != nil {
		return denied
	}
	form, err := r.Bind[applicationForm]()
	if err != nil {
		return respondError(err)
	}
	_, err = services.From(r).Basvuru.Create(r, services.Istekten(r), slug, sess, form.toInput())
	if errors.Is(err, services.ErrApplicationExists) {
		if r.ExpectsJSON() {
			return web.Abort(http.StatusConflict)
		}
		inertia.Flash(r, "notice", "Bu etkinlik için zaten bir başvurunuz var; mevcut başvurunuzu güncelleyebilirsiniz.")
		return web.Redirect("/etkinlikler/" + slug + "/basvurum")
	}
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Başvurunuz alındı. Onay e-postası gönderilmek üzere sıraya alındı.")
	return web.Redirect("/etkinlikler/" + slug + "/basvurum")
}

func Update(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	_, sess, denied := requireSessionForEvent(r, slug)
	if denied != nil {
		return denied
	}
	form, err := r.Bind[applicationForm]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Basvuru.Update(r, services.Istekten(r), slug, sess, form.toInput()); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Başvurunuz güncellendi. Onay e-postası gönderilmek üzere sıraya alındı.")
	return web.Redirect("/etkinlikler/" + slug + "/basvurum")
}

func Withdraw(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	_, sess, denied := requireSessionForEvent(r, slug)
	if denied != nil {
		return denied
	}
	if err := services.From(r).Basvuru.Withdraw(r, services.Istekten(r), slug, sess); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Başvurunuz geri çekildi.")
	return web.Redirect("/etkinlikler/" + slug + "/basvurum")
}

func DownloadTranscript(r *web.Request) *web.Response {
	appID, err := strconv.ParseInt(r.PathValue("application"), 10, 64)
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, err := services.From(r).Basvuru.ResolveTranscriptForDownload(r, 0, appID)
	if err != nil {
		return respondError(err)
	}
	return web.DiskDownload(storage.From(r), key, "transkript.pdf").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}
