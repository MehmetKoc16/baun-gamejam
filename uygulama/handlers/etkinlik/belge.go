package etkinlik

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func CertificatesIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Sertifika.Overview(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/Sertifikalar", inertia.Props{"page": page})
}

type certificateTemplateForm struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	SignerName  string `json:"signer_name"`
	SignerTitle string `json:"signer_title"`
}

func CertificateTemplateStore(r *web.Request) *web.Response {
	form, err := r.Bind[certificateTemplateForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Sertifika.SaveTemplate(r, eventID(r), services.CertificateTemplateInput(form), services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "sertifikalar", "Sertifika şablonunun yeni sürümü kaydedildi.")
}

func CertificateIssueStore(r *web.Request) *web.Response {
	form, err := r.Bind[struct {
		Kind string `json:"kind"`
	}]()
	if err != nil {
		return jamRespondError(err)
	}
	if _, err := services.From(r).Sertifika.QueueIssue(r, eventID(r), form.Kind, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "sertifikalar", "Sertifika üretimi kuyruğa alındı.")
}

func CertificateRevoke(r *web.Request) *web.Response {
	id, err := r.PathInt("certificate")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[struct {
		Reason string `json:"reason"`
	}]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Sertifika.Revoke(r, eventID(r), id, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "sertifikalar", "Sertifika iptal edildi.")
}

func AnnouncementsIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Bildirim.Announcements(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/Duyurular", inertia.Props{"page": page})
}

type announcementForm struct {
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Roles     []string `json:"roles"`
	SendEmail bool     `json:"send_email"`
	PublishAt string   `json:"publish_at"`
}

func AnnouncementStore(r *web.Request) *web.Response {
	form, err := r.Bind[announcementForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if _, err := services.From(r).Bildirim.CreateAnnouncement(r, eventID(r), services.AnnouncementInput(form), services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "duyurular", "Duyuru kaydedildi.")
}

func MailTemplatesIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Bildirim.MailTemplates(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/EpostaSablonlari", inertia.Props{"page": page})
}

type mailTemplateForm struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Reset   bool   `json:"reset"`
}

func MailTemplateStore(r *web.Request) *web.Response {
	form, err := r.Bind[mailTemplateForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Bildirim.SaveMailTemplate(r, eventID(r), form.Kind, form.Subject, form.Body, form.Reset, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	message := "E-posta şablonunun yeni sürümü kaydedildi."
	if form.Reset {
		message = "E-posta şablonu varsayılana döndürüldü."
	}
	return jamSaved(r, "eposta-sablonlari", message)
}
