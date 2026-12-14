package anasayfa

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

//go:embed icerik.json.tmpl
var contentSource string

var contentTemplate = template.Must(template.New("icerik").Funcs(template.FuncMap{
	"json": func(s string) string {
		encoded, _ := json.Marshal(s)
		return string(encoded)
	},
}).Parse(contentSource))

var contactEmail = regexp.MustCompile(`[a-zA-Z0-9._+'-]+@[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)+`)

type phase struct {
	Start time.Time `json:"baslangic"`
	End   time.Time `json:"bitis"`
}

type eventData struct {
	Name          string    `json:"ad"`
	Closing       time.Time `json:"kapanis"`
	Phases        [4]phase  `json:"asamalar"`
	Quotas        string    `json:"kontenjan"`
	TeamLabel     string    `json:"takim"`
	TrainingDates string    `json:"kamp"`
	ThemeTime     string    `json:"tema"`
	JamDuration   string    `json:"jamSuresi"`
}

type page struct {
	Name, Description, ShortBrand        string
	EventURL, ApplyURL, ResultsURL       string
	ApplyLabel, ResultsLabel, ContactURL string
	ApplyTitle, CloseTime, ThemeTime     string
	OpenTime, ThemeSentence              string
	QuotaText, TeamLabel, TeamText       string
	JamDuration                          string
	Year                                 int
	QuotaLabels                          []string
	PhaseDates                           [4]string
	SignedIn                             bool
	Event                                *eventData
}

func Show(r *web.Request) *web.Response {
	p, err := pageData(r)
	if err != nil {
		return web.Fail(err)
	}
	p.SignedIn = models.CurrentUser(r) != nil
	return web.View("anasayfa", p).WithHeader("Cache-Control", "private, no-store")
}

func Content(r *web.Request) *web.Response {
	p, err := pageData(r)
	if err != nil {
		return web.Fail(err)
	}
	var body bytes.Buffer
	if err := contentTemplate.Execute(&body, p); err != nil {
		return web.Fail(err)
	}
	return web.JSON(json.RawMessage(body.Bytes())).WithHeader("Cache-Control", "no-store")
}

func pageData(r *web.Request) (page, error) {
	p := page{
		Name: "Game Jam", ShortBrand: "Game Jam",
		Description: "Oyun geliştirme kampı ve Game Jam etkinliklerini keşfet.",
		EventURL:    "/etkinlikler", ApplyURL: "/etkinlikler", ResultsURL: "/arsiv",
		ApplyLabel: "Etkinlikleri gör", ResultsLabel: "Arşivi gör",
		ApplyTitle: "Game Jam etkinlikleri",
		OpenTime:   "Henüz duyurulmadı", CloseTime: "Henüz duyurulmadı",
		QuotaText:     "Kontenjanlar henüz duyurulmadı.",
		TeamText:      "Takım kuralları etkinlik takvimiyle birlikte duyurulur.",
		ThemeSentence: "Tema etkinlikte açıklanır.",
		PhaseDates:    [4]string{"Henüz duyurulmadı", "Henüz duyurulmadı", "Henüz duyurulmadı", "Henüz duyurulmadı"},
	}
	event, err := services.From(r).Etkinlik.Featured(r)
	if err != nil || event == nil {
		return p, err
	}
	p.Name, p.Year = event.Name, event.EventYear
	p.ShortBrand = fmt.Sprintf("Game Jam ’%02d", event.EventYear%100)
	if event.Description != "" {
		p.Description = event.Description
	}
	p.EventURL = "/etkinlikler/" + url.PathEscape(event.Slug)
	p.ApplyURL, p.ApplyLabel = p.EventURL, "Etkinlik sayfasını aç"
	if email := contactEmail.FindString(event.ContactDetails); email != "" {
		p.ContactURL = "mailto:" + email
	}
	loc, err := time.LoadLocation(event.TimeZone)
	if err != nil {
		loc = time.UTC
	}

	p.OpenTime = turkishDate(event.ApplicationOpensAt.In(loc), true)
	p.CloseTime = turkishDate(event.ApplicationClosesAt.In(loc), true)
	p.ThemeTime = turkishDate(event.JamStartsAt.In(loc), true)
	p.ThemeSentence = "Gizli tema açıklanır ve oyun geliştirme maratonu başlar. Açılış: " + p.ThemeTime + "."
	p.PhaseDates = [4]string{
		dateRange(event.ApplicationOpensAt.In(loc), event.ApplicationClosesAt.In(loc), false),
		dateRange(event.TrainingStartsAt.In(loc), event.TrainingEndsAt.In(loc), false),
		dateRange(event.JamStartsAt.In(loc), event.SubmissionClosesAt.In(loc), true),
		turkishDate(event.ResultsPublishAt.In(loc), true),
	}
	p.JamDuration = durationLabel(event.SubmissionClosesAt.Sub(event.JamStartsAt))

	switch {
	case event.WindowOpen(r):
		p.ApplyURL, p.ApplyLabel = p.EventURL+"/basvuru", "Başvuru formunu aç"
		p.ApplyTitle = "Başvurular açık"
	case date.Now(r).Before(event.ApplicationOpensAt):
		p.ApplyTitle = "Başvuru açılışı · " + p.OpenTime
	default:
		p.ApplyTitle = "Başvurular kapandı"
	}
	if !date.Now(r).Before(event.ResultsPublishAt) {
		p.ResultsURL, p.ResultsLabel = p.EventURL+"/sonuclar", "Sonuçları gör"
	}

	for _, quota := range event.Quotas {
		p.QuotaLabels = append(p.QuotaLabels, categoryCount(int(quota.Capacity), quota.Category))
	}
	if len(p.QuotaLabels) > 0 {
		p.QuotaText = "Kontenjanlar: " + strings.Join(p.QuotaLabels, ", ") + "."
	}
	if rules := event.TeamRules; rules != nil {
		p.TeamLabel = fmt.Sprintf("%d takım", rules.TeamCount)
		p.TeamText = "Takım planı: " + p.TeamLabel + "."
		distribution := make([]string, 0, len(rules.CategoryDistribution))
		for category, count := range rules.CategoryDistribution {
			distribution = append(distribution, categoryCount(count, category))
		}
		sort.Strings(distribution)
		if len(distribution) > 0 {
			p.TeamText += " Takım başına " + strings.Join(distribution, ", ") + "."
		}
	}
	// Sonuçlar bir yayın anı. Görev etiketi etkinliğin saat diliminde o gün açık kalır.
	results := event.ResultsPublishAt.In(loc)
	y, m, day := results.Date()
	p.Event = &eventData{
		Name: p.Name, Closing: event.ApplicationClosesAt,
		Phases: [4]phase{
			{event.ApplicationOpensAt, event.ApplicationClosesAt},
			{event.TrainingStartsAt, event.TrainingEndsAt},
			{event.JamStartsAt, event.SubmissionClosesAt},
			{event.ResultsPublishAt, time.Date(y, m, day+1, 0, 0, 0, 0, loc)},
		},
		Quotas: strings.Join(p.QuotaLabels, ", "), TeamLabel: p.TeamLabel,
		TrainingDates: p.PhaseDates[1], ThemeTime: p.ThemeTime, JamDuration: p.JamDuration,
	}
	return p, nil
}

func categoryCount(capacity int, category string) string {
	switch category {
	case "programci":
		category = "programcı"
	case "tasarimci":
		category = "tasarımcı"
	}
	return fmt.Sprintf("%d %s", capacity, category)
}

var turkishMonths = [...]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}

func turkishDate(t time.Time, withTime bool) string {
	label := fmt.Sprintf("%d %s %d", t.Day(), turkishMonths[t.Month()-1], t.Year())
	if withTime {
		label += t.Format(" 15:04")
	}
	return label
}

func dateRange(start, end time.Time, withTime bool) string {
	if !withTime && start.Year() == end.Year() && start.Month() == end.Month() {
		if start.Day() == end.Day() {
			return turkishDate(end, false)
		}
		return fmt.Sprintf("%d–%s", start.Day(), turkishDate(end, false))
	}
	return turkishDate(start, withTime) + " – " + turkishDate(end, withTime)
}

func durationLabel(d time.Duration) string {
	hours, minutes := int(d/time.Hour), int(d%time.Hour/time.Minute)
	if hours == 0 {
		return fmt.Sprintf("%d dakika", minutes)
	}
	if minutes == 0 {
		return fmt.Sprintf("%d saat", hours)
	}
	return fmt.Sprintf("%d saat %d dakika", hours, minutes)
}
