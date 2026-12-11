package etkinlik

import (
	"regexp"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/services"
)

var slugFormat = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type EventIdentity struct {
	Slug      string `json:"slug"`
	EventYear int    `json:"event_year"`
}

func (f *EventIdentity) validate() error {
	f.Slug = strings.TrimSpace(f.Slug)
	if len(f.Slug) > 100 || !slugFormat.MatchString(f.Slug) {
		return &services.EventInputError{Field: "slug", Message: "Adres adı en fazla 100 karakter olmalı ve küçük Latin harfleri, rakam veya tire içermeli."}
	}
	if f.EventYear < 1900 || f.EventYear > 9999 {
		return &services.EventInputError{Field: "event_year", Message: "Yıl 1900 ile 9999 arasında olmalı."}
	}
	return nil
}

type DatesForm struct {
	ApplicationOpensAt  string `json:"application_opens_at"`
	ApplicationClosesAt string `json:"application_closes_at"`
	TrainingStartsAt    string `json:"training_starts_at"`
	TrainingEndsAt      string `json:"training_ends_at"`
	JamStartsAt         string `json:"jam_starts_at"`
	SubmissionClosesAt  string `json:"submission_closes_at"`
	ResultsPublishAt    string `json:"results_publish_at"`
}

func (f DatesForm) parse() (models.EventDates, error) {
	var dates models.EventDates
	for _, field := range []struct {
		key  string
		raw  string
		dest *time.Time
	}{
		{"application_opens_at", f.ApplicationOpensAt, &dates.ApplicationOpensAt},
		{"application_closes_at", f.ApplicationClosesAt, &dates.ApplicationClosesAt},
		{"training_starts_at", f.TrainingStartsAt, &dates.TrainingStartsAt},
		{"training_ends_at", f.TrainingEndsAt, &dates.TrainingEndsAt},
		{"jam_starts_at", f.JamStartsAt, &dates.JamStartsAt},
		{"submission_closes_at", f.SubmissionClosesAt, &dates.SubmissionClosesAt},
		{"results_publish_at", f.ResultsPublishAt, &dates.ResultsPublishAt},
	} {
		parsed, err := time.Parse(time.RFC3339, field.raw)
		if err != nil || parsed.UTC().Year() < 1 || parsed.UTC().Year() > 9999 {
			return dates, &services.EventInputError{Field: field.key, Message: "Tarihi saat dilimiyle birlikte girin. Örnek: 2027-03-01T09:00:00+03:00."}
		}
		*field.dest = parsed.UTC().Truncate(time.Microsecond)
	}
	return dates, nil
}

type eventForm struct {
	EventIdentity
	DatesForm
	Name           string `json:"name"`
	Description    string `json:"description"`
	Location       string `json:"location"`
	ContactDetails string `json:"contact_details"`
	RulesText      string `json:"rules"`
	Visibility     string `json:"visibility"`
}

func (f *eventForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Etkinlik adını girin."), rule.Max(150).Message("Etkinlik adı en fazla 150 karakter olabilir.")),
		rule.Field(&f.Description, rule.Max(10000).Message("Açıklama en fazla 10000 karakter olabilir.")),
		rule.Field(&f.Location, rule.Max(250).Message("Konum en fazla 250 karakter olabilir.")),
		rule.Field(&f.ContactDetails, rule.Max(1000).Message("İletişim bilgisi en fazla 1000 karakter olabilir.")),
		rule.Field(&f.RulesText, rule.Max(10000).Message("Kurallar en fazla 10000 karakter olabilir.")),
		rule.Field(&f.Visibility, rule.Required.Message("Görünürlük seçin."),
			rule.In(models.EventPublic, models.EventPrivate).Message("Görünürlük seçin.")),
	)
}

func (f eventForm) event() (models.Event, error) {
	if err := f.EventIdentity.validate(); err != nil {
		return models.Event{}, err
	}
	name := strings.TrimSpace(f.Name)
	if name == "" {
		return models.Event{}, &services.EventInputError{Field: "name", Message: "Etkinlik adını girin."}
	}
	dates, err := f.DatesForm.parse()
	return models.Event{Slug: f.Slug, Name: name, EventYear: f.EventYear, Description: strings.TrimSpace(f.Description),
		Location: strings.TrimSpace(f.Location), ContactDetails: strings.TrimSpace(f.ContactDetails),
		Rules: strings.TrimSpace(f.RulesText), Visibility: f.Visibility, EventDates: dates}, err
}

type copyForm struct {
	EventIdentity
	DatesForm
}

type statusForm struct {
	Status string `json:"status"`
}

type membershipForm struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (f *membershipForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required.Message("E-posta adresi girin."),
			rule.Email.Message("Geçerli bir e-posta adresi girin."), rule.Max(254).Message("E-posta en fazla 254 karakter olabilir.")),
	)
}

type settingForm struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (f *settingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Value, rule.Required.Message("Ayar değerini girin."), rule.Max(4096).Message("Ayar değeri en fazla 4096 karakter olabilir.")),
	)
}

type quotaForm struct {
	Category string `json:"category"`
	Capacity *int32 `json:"capacity"`
}
