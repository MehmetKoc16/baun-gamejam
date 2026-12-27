package anasayfa

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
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

type timelinePhase struct {
	Number      string
	Zone        string
	ZoneKey     string
	Title       string
	DateRange   string
	Status      string
	StatusLabel string
	IsCurrent   bool
	ActionURL   string
	ActionLabel string
}

type quotaCard struct {
	CategoryLabel string
	Capacity      int32
	CountText     string
}

type processStep struct {
	Number      string
	Title       string
	Description string
}

type faqItem struct {
	Question string
	Answer   string
}

type pastGameCard struct {
	Title      string
	TeamName   string
	EventName  string
	EventYear  int
	AwardLabel string
	URL        string
	CoverURL   string
}

type sponsorCard struct {
	Name       string
	LevelLabel string
	WebsiteURL string
	LogoURL    string
}

type crewGroup struct {
	RoleLabel string
	Names     []string
}

type page struct {
	Name, Description, ShortBrand        string
	EventURL, ApplyURL, ResultsURL       string
	ApplyLabel, ResultsLabel, ContactURL string
	ContactEmail                         string
	ApplyTitle, CloseTime, ThemeTime     string
	OpenTime, ThemeSentence              string
	QuotaText, TeamLabel, TeamText       string
	TeamSummary, TeamDetail              string
	AttendanceText, PriorityText         string
	JamDuration                          string
	GamesNavURL                          string
	Year                                 int
	QuotaLabels                          []string
	QuotaCards                           []quotaCard
	PhaseDates                           [4]string
	Timeline                             []timelinePhase
	Steps                                []processStep
	FAQs                                 []faqItem
	PastGames                            []pastGameCard
	Sponsors                             []sponsorCard
	CrewGroups                           []crewGroup
	HasFacts                             bool
	HasSupporters                        bool
	SignedIn                             bool
	Nav                                  []services.NavItem
	Event                                *eventData
	AssetVersion                         string
}

// assetVersion, ana sayfanın CSS ve giriş modülünün içerik özetidir; adrese eklenince
// dosya değiştiğinde tarayıcı eski kopyayı önbellekten kullanmaz.
var assetVersion = sync.OnceValue(func() string {
	h := sha256.New()
	for _, name := range []string{"public/anasayfa/styles.css", "public/anasayfa/arayuz.js"} {
		data, err := os.ReadFile(name)
		if err != nil {
			return "1"
		}
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

func Show(r *web.Request) *web.Response {
	p, err := pageData(r)
	if err != nil {
		return web.Fail(err)
	}
	p.SignedIn = models.CurrentUser(r) != nil
	if p.Nav, err = services.Navigation(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	p.AssetVersion = assetVersion()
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
		PriorityText:  "Başvurular her kategorinin kendi kriterleriyle değerlendirilir.",
		TeamText:      "Takım kuralları etkinlik takvimiyle birlikte duyurulur.",
		ThemeSentence: "Tema etkinlikte açıklanır.",
		GamesNavURL:   "/arsiv",
		PhaseDates:    [4]string{"Henüz duyurulmadı", "Henüz duyurulmadı", "Henüz duyurulmadı", "Henüz duyurulmadı"},
	}

	svc := services.From(r).Etkinlik
	event, err := svc.Featured(r)
	if err != nil {
		return p, err
	}

	pastGames, err := svc.HomePastGames(r, 6)
	if err != nil {
		return p, err
	}
	for _, g := range pastGames {
		card := pastGameCard{
			Title:     g.Title,
			TeamName:  g.TeamName,
			EventName: g.EventName,
			EventYear: g.EventYear,
			URL:       "/etkinlikler/" + url.PathEscape(g.EventSlug) + "/oyunlar/" + url.PathEscape(g.GameSlug),
		}
		if g.CoverAssetID != nil {
			card.CoverURL = fmt.Sprintf("/etkinlikler/%s/oyunlar/%s/dosyalar/%d",
				url.PathEscape(g.EventSlug), url.PathEscape(g.GameSlug), *g.CoverAssetID)
		}
		if g.AwardTitle != "" {
			if g.Placement > 0 {
				card.AwardLabel = fmt.Sprintf("%s · %d.", g.AwardTitle, g.Placement)
			} else {
				card.AwardLabel = g.AwardTitle
			}
		}
		p.PastGames = append(p.PastGames, card)
	}
	if len(p.PastGames) > 0 {
		p.GamesNavURL = "#oyunlar"
	}

	confirmHours := 72
	var priorityClasses []int
	var attendanceThreshold *int

	if event != nil {
		now := date.Now(r)
		p.Name, p.Year = event.Name, event.EventYear
		p.ShortBrand = fmt.Sprintf("Game Jam ’%02d", event.EventYear%100)
		if event.Description != "" {
			p.Description = event.Description
		}
		p.EventURL = "/etkinlikler/" + url.PathEscape(event.Slug)
		p.ApplyURL, p.ApplyLabel = p.EventURL, "Etkinlik sayfasını aç"
		if email := contactEmail.FindString(event.ContactDetails); email != "" {
			p.ContactEmail = email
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
		case now.Before(event.ApplicationOpensAt):
			p.ApplyTitle = "Başvuru açılışı · " + p.OpenTime
		default:
			p.ApplyTitle = "Başvurular kapandı"
		}
		if !now.Before(event.ResultsPublishAt) {
			p.ResultsURL, p.ResultsLabel = p.EventURL+"/sonuclar", "Sonuçları gör"
		}

		for _, quota := range event.Quotas {
			countText := categoryCount(int(quota.Capacity), quota.Category)
			p.QuotaLabels = append(p.QuotaLabels, countText)
			p.QuotaCards = append(p.QuotaCards, quotaCard{
				CategoryLabel: categoryTitle(quota.Category),
				Capacity:      quota.Capacity,
				CountText:     countText,
			})
		}
		if len(p.QuotaLabels) > 0 {
			p.QuotaText = "Kontenjanlar: " + strings.Join(p.QuotaLabels, ", ") + "."
		}

		var teamDetails []string
		if rules := event.TeamRules; rules != nil {
			p.TeamLabel = fmt.Sprintf("%d takım", rules.TeamCount)
			p.TeamSummary = p.TeamLabel
			p.TeamText = "Takım planı: " + p.TeamLabel + "."
			distribution := make([]string, 0, len(rules.CategoryDistribution))
			for category, count := range rules.CategoryDistribution {
				distribution = append(distribution, categoryCount(count, category))
			}
			sort.Strings(distribution)
			if len(distribution) > 0 {
				distText := "Takım başına " + strings.Join(distribution, ", ")
				p.TeamText += " " + distText + "."
				teamDetails = append(teamDetails, distText)
			}
		}
		if event.TeamSizeMin != nil && event.TeamSizeMax != nil {
			sizeText := fmt.Sprintf("%d–%d kişi", *event.TeamSizeMin, *event.TeamSizeMax)
			if *event.TeamSizeMin == *event.TeamSizeMax {
				sizeText = fmt.Sprintf("%d kişi", *event.TeamSizeMin)
			}
			if p.TeamSummary == "" {
				p.TeamSummary = sizeText
			} else {
				teamDetails = append(teamDetails, "Takım boyutu: "+sizeText)
			}
		}
		p.TeamDetail = strings.Join(teamDetails, " · ")

		if event.AttendanceThreshold != nil {
			attendanceThreshold = event.AttendanceThreshold
			p.AttendanceText = fmt.Sprintf("%%%d", *event.AttendanceThreshold)
		}
		if event.ConfirmHours > 0 {
			confirmHours = event.ConfirmHours
		}
		priorityClasses = event.PriorityClasses
		if len(priorityClasses) > 0 {
			p.PriorityText = fmt.Sprintf("Değerlendirmede %s öğrencilerine öncelik tanınır.", formatPriorityClasses(priorityClasses))
		}

		for _, sp := range event.Sponsors {
			card := sponsorCard{
				Name:       sp.Name,
				LevelLabel: sponsorLevelLabel(sp.Level),
				WebsiteURL: sp.WebsiteURL,
			}
			if sp.HasLogo {
				card.LogoURL = fmt.Sprintf("/etkinlikler/%s/sponsorlar/%d/logo", url.PathEscape(event.Slug), sp.ID)
			}
			p.Sponsors = append(p.Sponsors, card)
		}

		if len(event.Crew.Organizers) > 0 {
			p.CrewGroups = append(p.CrewGroups, crewGroup{RoleLabel: "Organizatörler", Names: event.Crew.Organizers})
		}
		if len(event.Crew.Instructors) > 0 {
			p.CrewGroups = append(p.CrewGroups, crewGroup{RoleLabel: "Eğitmenler", Names: event.Crew.Instructors})
		}
		if len(event.Crew.Judges) > 0 {
			p.CrewGroups = append(p.CrewGroups, crewGroup{RoleLabel: "Jüri", Names: event.Crew.Judges})
		}
		p.HasSupporters = len(p.Sponsors) > 0 || len(p.CrewGroups) > 0

		// Sonuçlar bir yayın anı. Görev etiketi etkinliğin saat diliminde o gün açık kalır.
		results := event.ResultsPublishAt.In(loc)
		y, m, day := results.Date()
		resultsEnd := time.Date(y, m, day+1, 0, 0, 0, 0, loc)

		p.Event = &eventData{
			Name: p.Name, Closing: event.ApplicationClosesAt,
			Phases: [4]phase{
				{event.ApplicationOpensAt, event.ApplicationClosesAt},
				{event.TrainingStartsAt, event.TrainingEndsAt},
				{event.JamStartsAt, event.SubmissionClosesAt},
				{event.ResultsPublishAt, resultsEnd},
			},
			Quotas: strings.Join(p.QuotaLabels, ", "), TeamLabel: p.TeamLabel,
			TrainingDates: p.PhaseDates[1], ThemeTime: p.ThemeTime, JamDuration: p.JamDuration,
		}

		p.Timeline = buildTimeline(now, p.Event.Phases, p.PhaseDates, p.ApplyURL, p.ApplyLabel, p.EventURL, p.ResultsURL, p.ResultsLabel)
	} else {
		p.Timeline = buildEmptyTimeline(p.PhaseDates, p.ApplyURL, p.ApplyLabel, p.EventURL, p.ResultsURL, p.ResultsLabel)
	}

	p.HasFacts = len(p.QuotaCards) > 0 || p.TeamSummary != "" || p.AttendanceText != "" || p.JamDuration != ""
	p.Steps = buildProcessSteps(confirmHours, priorityClasses, attendanceThreshold, p.JamDuration)
	p.FAQs = buildFAQs(p.TeamText, priorityClasses, attendanceThreshold, confirmHours, p.ContactURL != "")

	return p, nil
}

func buildTimeline(
	now time.Time,
	phases [4]phase,
	dates [4]string,
	applyURL, applyLabel, eventURL, resultsURL, resultsLabel string,
) []timelinePhase {
	defs := [4]struct {
		num, zone, key, title, url, label string
	}{
		{"01", "Liman", "basvuru", "Başvuru", applyURL, applyLabel},
		{"02", "Kamp", "kamp", "Eğitim Kampı", eventURL, "Kamp programı"},
		{"03", "Volkan", "jam", "Game Jam", eventURL, "Jam kuralları"},
		{"04", "Kale", "odul", "Sonuçlar", resultsURL, resultsLabel},
	}
	out := make([]timelinePhase, 0, 4)
	for i, d := range defs {
		status, label, current := "yakinda", "Yakında", false
		if !now.Before(phases[i].End) {
			status, label = "tamamlandi", "Tamamlandı"
		} else if !now.Before(phases[i].Start) {
			status, label, current = "aktif", "Şu an burada", true
		}
		out = append(out, timelinePhase{
			Number:      d.num,
			Zone:        d.zone,
			ZoneKey:     d.key,
			Title:       d.title,
			DateRange:   dates[i],
			Status:      status,
			StatusLabel: label,
			IsCurrent:   current,
			ActionURL:   d.url,
			ActionLabel: d.label,
		})
	}
	return out
}

func buildEmptyTimeline(dates [4]string, applyURL, applyLabel, eventURL, resultsURL, resultsLabel string) []timelinePhase {
	return []timelinePhase{
		{Number: "01", Zone: "Liman", ZoneKey: "basvuru", Title: "Başvuru", DateRange: dates[0], Status: "yakinda", StatusLabel: "Duyurulacak", ActionURL: applyURL, ActionLabel: applyLabel},
		{Number: "02", Zone: "Kamp", ZoneKey: "kamp", Title: "Eğitim Kampı", DateRange: dates[1], Status: "yakinda", StatusLabel: "Duyurulacak", ActionURL: eventURL, ActionLabel: "Etkinlikler"},
		{Number: "03", Zone: "Volkan", ZoneKey: "jam", Title: "Game Jam", DateRange: dates[2], Status: "yakinda", StatusLabel: "Duyurulacak", ActionURL: eventURL, ActionLabel: "Etkinlikler"},
		{Number: "04", Zone: "Kale", ZoneKey: "odul", Title: "Sonuçlar", DateRange: dates[3], Status: "yakinda", StatusLabel: "Duyurulacak", ActionURL: resultsURL, ActionLabel: resultsLabel},
	}
}

func buildProcessSteps(confirmHours int, priorityClasses []int, attendanceThreshold *int, jamDuration string) []processStep {
	evalDesc := "Başvurular kategori bazında belirlenen kriterler ve öncelik kurallarına göre değerlendirilir."
	if len(priorityClasses) > 0 {
		evalDesc = fmt.Sprintf("Başvurular kategori bazında belirlenen kriterlere göre incelenir; %s öğrencilerine öncelik tanınır.", formatPriorityClasses(priorityClasses))
	}

	campDesc := "Uygulamalı atölyelere katıl ve her oturumda QR kod ile yoklamanı kaydet."
	if attendanceThreshold != nil {
		campDesc = fmt.Sprintf("Uygulamalı atölyelere katıl ve oturumlarda QR kod ile yoklama ver; en az %%%d devam şartı aranır.", *attendanceThreshold)
	}

	jamDesc := "Dengeli takımlar oluşturulduktan sonra gizli tema açıklanır; ekipçe sıfırdan oyununu geliştirip platform üzerinden teslim edersin."
	if jamDuration != "" {
		jamDesc = fmt.Sprintf("Dengeli takımlarla gizli tema açıklandıktan sonra %s boyunca oyununu geliştirip platform üzerinden teslim edersin.", jamDuration)
	}

	return []processStep{
		{
			Number:      "01",
			Title:       "Başvur",
			Description: "Üniversite e-posta adresinle doğrulama bağlantısı al, başvuru formunu doldur ve güncel PDF transkriptini yükle.",
		},
		{
			Number:      "02",
			Title:       "Değerlendirme",
			Description: evalDesc,
		},
		{
			Number:      "03",
			Title:       "Kabul ve hesap",
			Description: fmt.Sprintf("Kabul edilenlere davet e-postası gönderilir; hesabını etkinleştirip %d saat içinde katılımını onaylaman gerekir.", confirmHours),
		},
		{
			Number:      "04",
			Title:       "Eğitim kampı",
			Description: campDesc,
		},
		{
			Number:      "05",
			Title:       "Game jam",
			Description: jamDesc,
		},
		{
			Number:      "06",
			Title:       "Sonuçlar ve sertifika",
			Description: "Jüri değerlendirmesiyle sonuçlar açıklanır, yayınlanan oyunlar arşive eklenir ve koşulu sağlayanlara doğrulanabilir sertifika düzenlenir.",
		},
	}
}

func buildFAQs(teamText string, priorityClasses []int, attendanceThreshold *int, confirmHours int, hasContact bool) []faqItem {
	whoAnswer := "Üniversite e-posta adresini doğrulayabilen öğrenciler kendi kategorisinde (programcı, tasarımcı vb.) bireysel olarak başvurabilir. Başvuru sırasında güncel PDF transkript yüklenir."
	if len(priorityClasses) > 0 {
		whoAnswer += fmt.Sprintf(" Değerlendirmede %s öğrencilerine öncelik tanınır.", formatPriorityClasses(priorityClasses))
	}

	teamAnswer := "Hazır bir takımla başvurman gerekmez; başvurular bireysel alınır ve takımlar kamp sürecinde kategori dağılımına göre dengeli biçimde kurulur."
	if teamText != "" && teamText != "Takım kuralları etkinlik takvimiyle birlikte duyurulur." {
		teamAnswer = "Hazır bir takımla başvurman gerekmez; başvurular bireysel alınır. " + teamText
	}

	attendanceAnswer := "Eğitim kampı oturumlarında QR kod ile yoklama alınır. Devam durumu katılımcı panelinden takip edilebilir ve sertifika koşullarında dikkate alınır."
	if attendanceThreshold != nil {
		attendanceAnswer = fmt.Sprintf("Eğitim kampı oturumlarında QR kod ile yoklama alınır; etkinlik için en az %%%d devam şartı aranır. Katılım ve sertifika koşulları bu eşiğe göre değerlendirilir.", *attendanceThreshold)
	}

	contactAnswer := "Etkinlik sayfasındaki duyurular ve organizasyon iletişim kanalları üzerinden ekibe ulaşabilirsin."
	if hasContact {
		contactAnswer = "Soruların için sayfanın altındaki İletişim bağlantısı üzerinden etkinlik ekibine ulaşabilirsin."
	}

	return []faqItem{
		{
			Question: "Kimler başvurabilir?",
			Answer:   whoAnswer,
		},
		{
			Question: "Takımlar nasıl kurulur?",
			Answer:   teamAnswer,
		},
		{
			Question: "Daha önce oyun geliştirme deneyimi gerekli mi?",
			Answer:   "Hayır, şart değil. Eğitim kampı temel oyun döngüsünden görsel/işitsel tasarıma ve paketlemeye kadar tüm aşamaları uygulamalı olarak kapsar.",
		},
		{
			Question: "Kabul sonrası onay süreci nasıl işler?",
			Answer:   fmt.Sprintf("Seçilen adaylara davet e-postası gönderilir. İlk kez katılıyorsan hesabını etkinleştirip %d saat içinde katılımını onaylaman gerekir; süresi dolan kontenjan yedek adaylara aktarılır.", confirmHours),
		},
		{
			Question: "Devam şartı nedir?",
			Answer:   attendanceAnswer,
		},
		{
			Question: "Oyunlar nerede yayınlanır?",
			Answer:   "Teslim edilip jüri sürümü seçilen ve yayınlanan oyunlar etkinlik sayfasında ve kalıcı Arşiv bölümünde herkesin erişimine açık olarak sergilenir.",
		},
		{
			Question: "Sertifika nasıl doğrulanır?",
			Answer:   "Koşulları sağlayan katılımcılara benzersiz belge numaralı PDF sertifika düzenlenir. Belgenin gerçekliği Sertifika doğrula sayfasından numarayla veya QR kodla anında doğrulanabilir.",
		},
		{
			Question: "Etkinlik ekibine nasıl ulaşabilirim?",
			Answer:   contactAnswer,
		},
	}
}

func formatPriorityClasses(classes []int) string {
	parts := make([]string, len(classes))
	for i, c := range classes {
		parts[i] = fmt.Sprintf("%d.", c)
	}
	if len(parts) == 1 {
		return parts[0] + " sınıf"
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " ve " + parts[len(parts)-1] + " sınıf"
}

func sponsorLevelLabel(level string) string {
	switch level {
	case "ana":
		return "Ana Sponsor"
	case "altin":
		return "Altın Sponsor"
	case "gumus":
		return "Gümüş Sponsor"
	case "bronz":
		return "Bronz Sponsor"
	case "destekci":
		return "Destekçi"
	default:
		return level
	}
}

func categoryTitle(category string) string {
	switch category {
	case "programci":
		return "Programcı"
	case "tasarimci":
		return "Tasarımcı"
	case "ses":
		return "Ses Tasarımcısı"
	case "muzik":
		return "Müzik"
	default:
		if category == "" {
			return ""
		}
		runes := []rune(category)
		return strings.ToUpper(string(runes[0])) + string(runes[1:])
	}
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
