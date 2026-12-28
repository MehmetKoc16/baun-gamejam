package etkinlik

import (
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func VisualThemeIndex(r *web.Request) *web.Response {
	page, err := services.From(r).GorselTema.Page(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Gorunum", inertia.Props{"page": page})
}

type visualThemeForm struct {
	PrimaryColor    string      `json:"primary_color"`
	AccentColor     string      `json:"accent_color"`
	BackgroundColor string      `json:"background_color"`
	TextColor       string      `json:"text_color"`
	FontFamily      string      `json:"font_family"`
	Layout          string      `json:"layout"`
	Remove          []string    `json:"remove"`
	Logo            *web.Upload `json:"logo"`
	Cover           *web.Upload `json:"cover"`
	Background      *web.Upload `json:"background"`
}

func VisualThemeStore(r *web.Request) *web.Response {
	form, err := r.Bind[visualThemeForm]()
	if err != nil {
		return respondError(err)
	}
	version, err := services.From(r).GorselTema.Save(r, eventID(r), services.VisualThemeInput{
		PrimaryColor: form.PrimaryColor, AccentColor: form.AccentColor, BackgroundColor: form.BackgroundColor,
		TextColor: form.TextColor, FontFamily: form.FontFamily, Layout: form.Layout, Remove: form.Remove,
		Logo: form.Logo, Cover: form.Cover, Background: form.Background,
	}, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Görsel temanın "+strconv.Itoa(version)+". sürümü kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(eventID(r), 10) + "/gorunum")
}

func VisualThemeImage(r *web.Request) *web.Response {
	themeID, ok := pathID(r, "theme")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, err := services.From(r).GorselTema.ManagedImage(r, eventID(r), themeID, r.PathValue("kind"))
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, false)
}

func PublicThemeImage(r *web.Request) *web.Response {
	key, err := services.From(r).GorselTema.PublicImage(r, r.PathValue("slug"), r.PathValue("kind"))
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, true)
}

func PublicSponsorImage(r *web.Request) *web.Response {
	id, ok := pathID(r, "sponsor")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, err := services.From(r).GorselTema.PublicSponsorImage(r, r.PathValue("slug"), id)
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, true)
}

func PreviewSponsorImage(r *web.Request) *web.Response {
	id, ok := pathID(r, "sponsor")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, err := services.From(r).GorselTema.PreviewSponsorImage(r, eventID(r), id)
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, false)
}

func parseStatsFilter(r *web.Request) services.StatsFilter {
	q := r.URL.Query()
	f := services.StatsFilter{Category: q.Get("kategori")}
	if len([]rune(f.Category)) > 100 {
		f.Category = ""
	}
	if id, err := strconv.ParseInt(q.Get("fakulte"), 10, 64); err == nil && id > 0 {
		f.FacultyID = id
	}
	return f
}

func StatsIndex(r *web.Request) *web.Response {
	stats, err := services.From(r).Istatistik.Event(r, eventID(r), parseStatsFilter(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Istatistik", inertia.Props{"stats": stats})
}

func StatsExport(r *web.Request) *web.Response {
	out, err := services.From(r).Istatistik.ExportEvent(r, eventID(r), parseStatsFilter(r), r.URL.Query().Get("bicim"), services.Istekten(r))
	if err != nil {
		return payoutError(err)
	}
	return exportResponse(out)
}

func yearRange(r *web.Request) (int, int) {
	from, _ := strconv.Atoi(r.URL.Query().Get("baslangic"))
	to, _ := strconv.Atoi(r.URL.Query().Get("bitis"))
	return from, to
}

func YearlyStatsIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageEvents); err != nil {
		return respondError(err)
	}
	from, to := yearRange(r)
	stats, err := services.From(r).Istatistik.Yearly(r, from, to)
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Yonetim/Istatistik", inertia.Props{"stats": stats})
}

func YearlyStatsExport(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageEvents); err != nil {
		return respondError(err)
	}
	from, to := yearRange(r)
	out, err := services.From(r).Istatistik.ExportYearly(r, from, to, r.URL.Query().Get("bicim"), services.Istekten(r))
	if err != nil {
		return payoutError(err)
	}
	return exportResponse(out)
}

func ArchiveIndex(r *web.Request) *web.Response {
	year, _ := strconv.Atoi(r.URL.Query().Get("yil"))
	list, err := services.From(r).Arsiv.List(r, r.URL.Query().Get("q"), year)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Arsiv/Liste", inertia.Props{"archive": list})
}

func ArchiveShow(r *web.Request) *web.Response {
	page, err := services.From(r).Arsiv.Show(r, r.PathValue("slug"))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Arsiv/Sayfa", inertia.Props{"archive": page})
}

func ArchiveRemovalStore(r *web.Request) *web.Response {
	form, err := r.Bind[struct {
		Kind       string `json:"kind"`
		ItemID     int64  `json:"item_id"`
		ReasonCode string `json:"reason_code"`
		Reason     string `json:"reason"`
	}]()
	if err != nil {
		return respondError(err)
	}
	if err := services.From(r).Arsiv.Remove(r, eventID(r), form.Kind, form.ItemID, form.ReasonCode, form.Reason, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	return web.Back()
}

func ArchiveThemeImage(r *web.Request) *web.Response {
	key, cacheable, err := services.From(r).Arsiv.ThemeImage(r, r.PathValue("slug"), r.PathValue("kind"))
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, cacheable)
}

func ArchiveSponsorLogo(r *web.Request) *web.Response {
	id, ok := pathID(r, "sponsor")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, cacheable, err := services.From(r).Arsiv.SponsorLogo(r, r.PathValue("slug"), id)
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, cacheable)
}
