package etkinlik

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const management = "/yonetim/etkinlikler"

type RequireOrganizer struct{}

func (RequireOrganizer) Handle(r *web.Request, next web.Next) *web.Response {
	id, err := r.PathInt("event")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ManageEvent(id)); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

func eventID(r *web.Request) int64 {
	id, _ := r.PathInt("event")
	return id
}

func respondError(err error) *web.Response {
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func eventPage(page string, props inertia.Props) *web.Response {
	return inertia.Render(page, props).WithHeader("Cache-Control", "no-store")
}

func saved(r *web.Request, id int64, message string) *web.Response {
	inertia.Flash(r, "notice", message)
	path := management + "/" + strconv.FormatInt(id, 10)
	// Ayarlar sayfasından gönderilen form kullanıcıyı özete atmasın, aynı yerde bıraksın.
	if ref, err := url.Parse(r.Header.Get("Referer")); err == nil && ref.Path == path+"/ayarlar" {
		path = ref.Path
	}
	return web.Redirect(path)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageEvents); err != nil {
		return respondError(err)
	}
	events, err := services.From(r).Etkinlik.Managed(r)
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Yonetim", inertia.Props{"events": events})
}

func Create(_ *web.Request) *web.Response {
	return eventPage("Etkinlik/Form", inertia.Props{"mode": "create"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[eventForm]()
	if err != nil {
		return respondError(err)
	}
	event, err := form.event()
	if err != nil {
		return respondError(err)
	}
	id, err := services.From(r).Etkinlik.Create(r, event)
	if err != nil {
		return respondError(err)
	}
	return saved(r, id, "Taslak etkinlik oluşturuldu.")
}

func Edit(r *web.Request) *web.Response { return eventPanel(r, "ozet") }

func EditSettings(r *web.Request) *web.Response { return eventPanel(r, "ayarlar") }

func eventPanel(r *web.Request, section string) *web.Response {
	event, members, settings, quotas, err := services.From(r).Etkinlik.Panel(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	canSeeFinance, err := services.From(r).Butce.CanAccess(r, event.ID)
	if err != nil {
		return respondError(err)
	}
	canOrganize, err := models.IsEventOrganizer(r, models.CurrentUser(r), event.ID)
	if err != nil {
		return respondError(err)
	}
	var pending *services.PendingWork
	if section == "ozet" && canOrganize && event.Status == models.EventPublished {
		if pending, err = services.From(r).Etkinlik.PendingWork(r, event); err != nil {
			return respondError(err)
		}
	}
	return eventPage("Etkinlik/Panel", inertia.Props{"event": event, "members": members, "settings": settings, "quotas": quotas,
		"can_manage_finance": models.CurrentUser(r).IsSystemAdmin, "can_see_finance": canSeeFinance,
		"can_organize": canOrganize, "section": section, "pending": pending})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[eventForm]()
	if err != nil {
		return respondError(err)
	}
	event, err := form.event()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.Update(r, id, event); err != nil {
		return respondError(err)
	}
	return saved(r, id, "Etkinlik kaydedildi.")
}

func StoreStatus(r *web.Request) *web.Response {
	form, err := r.Validate[statusForm]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if form.Status == models.EventArchived {
		if err := services.From(r).Etkinlik.GuardArchive(r, id); err != nil {
			return respondError(err)
		}
	}
	if err := services.From(r).Etkinlik.Transition(r, id, form.Status); err != nil {
		return respondError(err)
	}
	return saved(r, id, "Etkinlik durumu değişti.")
}

func CreateCopy(r *web.Request) *web.Response {
	event, err := services.From(r).Etkinlik.Find(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Form", inertia.Props{"mode": "copy", "source": services.EventSummary{
		ID: event.ID, Slug: event.Slug, Name: event.Name, EventYear: event.EventYear, Status: event.Status,
	}})
}

func StoreCopy(r *web.Request) *web.Response {
	form, err := r.Validate[copyForm]()
	if err != nil {
		return respondError(err)
	}
	if err := form.EventIdentity.validate(); err != nil {
		return respondError(err)
	}
	dates, err := form.DatesForm.parse()
	if err != nil {
		return respondError(err)
	}
	id, err := services.From(r).Etkinlik.Copy(r, eventID(r), form.Slug, form.EventYear, dates)
	if err != nil {
		return respondError(err)
	}
	return saved(r, id, "Etkinlik yeni bir taslak olarak kopyalandı.")
}

func StoreMembership(r *web.Request) *web.Response {
	form, err := r.Validate[membershipForm]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.Grant(r, id, form.Email, form.Role); err != nil {
		return respondError(err)
	}
	return saved(r, id, "Etkinlik rolü verildi.")
}

func DestroyMembership(r *web.Request) *web.Response {
	member, err := r.PathInt("membership")
	if err != nil || member <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.Revoke(r, id, member); err != nil {
		return respondError(err)
	}
	allowed, err := auth.Can(r, models.ManageEvent(id))
	if err != nil {
		return respondError(err)
	}
	if !allowed {
		inertia.Flash(r, "notice", "Etkinlik rolü geri alındı.")
		canManage, err := auth.Can(r, models.ManageEvents)
		if err != nil {
			return respondError(err)
		}
		if !canManage {
			return web.Redirect("/panelim")
		}
		return web.Redirect(management)
	}
	return saved(r, id, "Etkinlik rolü geri alındı.")
}

func StoreSetting(r *web.Request) *web.Response {
	form, err := r.Validate[settingForm]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.SaveSetting(r, id, form.Key, form.Value); err != nil {
		return respondError(err)
	}
	return saved(r, id, "Etkinlik ayarı kaydedildi.")
}

func StoreQuota(r *web.Request) *web.Response {
	form, err := r.Validate[quotaForm]()
	if err != nil {
		return respondError(err)
	}
	if form.Capacity == nil {
		return web.Invalid("capacity", "Kapasiteyi girin.")
	}
	id := eventID(r)
	if err := services.From(r).Etkinlik.SaveQuota(r, id, form.Category, *form.Capacity); err != nil {
		return respondError(err)
	}
	return saved(r, id, "Kontenjan kaydedildi.")
}

func PublicIndex(r *web.Request) *web.Response {
	events, err := services.From(r).Etkinlik.PublicList(r)
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Liste", inertia.Props{"events": events})
}

func PublicShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	event, err := services.From(r).Etkinlik.Public(r, slug)
	if db.IsNotFound(err) {
		// Arşivlenen etkinliğin eski adresi çalışmaya devam eder.
		if _, archiveErr := services.From(r).Arsiv.Show(r, slug); archiveErr == nil {
			return web.Redirect("/arsiv/" + slug)
		}
	}
	if err != nil {
		return respondError(err)
	}
	return renderEventDetail(r, event, nil)
}

func renderEventDetail(r *web.Request, event services.PublicEvent, preview inertia.Props) *web.Response {
	links, err := services.From(r).Jam.PublicJamLinks(r, event.Slug)
	if err != nil {
		return respondError(err)
	}
	props := inertia.Props{"event": event, "jam_links": links}
	if preview != nil {
		props["preview"] = preview
	}
	return eventPage("Etkinlik/Detay", props)
}

func Preview(r *web.Request) *web.Response {
	id := eventID(r)
	event, published, err := services.From(r).Etkinlik.Preview(r, id)
	if err != nil {
		return respondError(err)
	}
	return renderEventDetail(r, event, inertia.Props{
		"base": management + "/" + strconv.FormatInt(id, 10), "published": published,
	})
}
