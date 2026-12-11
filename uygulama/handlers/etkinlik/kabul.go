package etkinlik

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func AcceptanceIndex(r *web.Request) *web.Response {
	overview, err := services.From(r).Kabul.Overview(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Kabul", inertia.Props{
		"overview": overview,
	})
}

func SendInvitations(r *web.Request) *web.Response {
	id := eventID(r)
	count, err := services.From(r).Kabul.SendInvitations(r, id, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	if count == 0 {
		inertia.Flash(r, "notice", "Davet gönderilecek yeni asil aday bulunmuyor.")
	} else {
		inertia.Flash(r, "notice", strconv.Itoa(count)+" asil aday için davet oluşturuldu ve e-posta kuyruğa alındı.")
	}
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/kabul")
}

func ExpireInvitations(r *web.Request) *web.Response {
	id := eventID(r)
	count, err := services.From(r).Kabul.ExpireOverdueInvitations(r, id, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	if count == 0 {
		inertia.Flash(r, "notice", "Süresi dolmuş bekleyen davet bulunmuyor.")
	} else {
		inertia.Flash(r, "notice", strconv.Itoa(count)+" davet süresi dolmuş olarak işaretlendi.")
	}
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/kabul")
}

func InviteWaitlisted(r *web.Request) *web.Response {
	id := eventID(r)
	count, err := services.From(r).Kabul.InviteWaitlisted(r, id, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	if count == 0 {
		inertia.Flash(r, "notice", "Boş kontenjan veya davet edilebilecek yedek aday bulunmuyor.")
	} else {
		inertia.Flash(r, "notice", strconv.Itoa(count)+" yedek aday boş kontenjana davet edildi.")
	}
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/kabul")
}

func ResendInvitationMail(r *web.Request) *web.Response {
	deliveryID, err := r.PathInt("delivery")
	if err != nil || deliveryID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	id := eventID(r)
	if err := services.From(r).Kabul.ResendMail(r, id, deliveryID, services.Istekten(r)); err != nil {
		if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Davet e-postası yeniden gönderim kuyruğuna alındı.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/kabul")
}

func InvitationShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	inv, err := services.From(r).Kabul.ParticipantInvitation(r, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	return eventPage("Etkinlik/Davet", inertia.Props{
		"invitation": inv,
	})
}

func InvitationConfirm(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	err := services.From(r).Kabul.ConfirmInvitation(r, slug, services.Istekten(r))
	if err != nil {
		if errors.Is(err, services.ErrQuotaFull) {
			if strings.Contains(r.Header.Get("Accept"), "application/json") && r.Header.Get("X-Inertia") == "" {
				return web.Fail(&web.Error{Status: http.StatusConflict, Message: services.ErrQuotaFull.Error()})
			}
			return web.Invalid("invitation", services.ErrQuotaFull.Error())
		}
		if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Katılımınız onaylandı.")
	return web.Redirect("/etkinlikler/" + slug + "/davet")
}

func InvitationDecline(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	err := services.From(r).Kabul.DeclineInvitation(r, slug, services.Istekten(r))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Katılım daveti reddedildi.")
	return web.Redirect("/etkinlikler/" + slug + "/davet")
}
