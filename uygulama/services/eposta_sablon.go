package services

import (
	"context"
	"database/sql"
	"errors"
	"html"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/models"
)

// Yer tutucular yalnız {{ad}} biçimindedir; ad küçük harf ve alt çizgiden oluşur.
// Şablon tek geçişte doldurulur: değerlerin içindeki "{{...}}" yeniden yorumlanmaz,
// Go şablon sözdizimi ({{.Alan}}, {{printf ...}}) hiç çalıştırılmaz.
var placeholderPattern = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*\}\}`)

type mailTemplateSpec struct {
	Label          string
	Placeholders   []string
	DefaultSubject string
	DefaultBody    string
}

var mailTemplateKinds = []string{models.MailKindAnnouncement, models.MailKindTrainingReminder,
	models.MailKindSubmissionReminder, models.MailKindApplicationReminder, models.MailKindScheduleChange,
	models.MailKindAttendanceWarning, models.MailKindJuryReminder}

var mailTemplateSpecs = map[string]mailTemplateSpec{
	models.MailKindAnnouncement: {
		Label:          "Etkinlik duyurusu",
		Placeholders:   []string{"etkinlik", "ad_soyad", "baslik", "icerik", "baglanti"},
		DefaultSubject: "{{etkinlik}} — {{baslik}}",
		DefaultBody:    "Merhaba {{ad_soyad}},\n\n{{etkinlik}} etkinliğinde yeni bir duyuru yayınlandı.\n\n{{baslik}}\n\n{{icerik}}\n\nTüm bildirimleriniz: {{baglanti}}",
	},
	models.MailKindTrainingReminder: {
		Label:          "Yaklaşan eğitim hatırlatması",
		Placeholders:   []string{"etkinlik", "ad_soyad", "egitim", "baslangic", "konum", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Yaklaşan eğitim: {{egitim}}",
		DefaultBody:    "Merhaba {{ad_soyad}},\n\n{{egitim}} eğitimi {{baslangic}} tarihinde {{konum}} konumunda başlayacak.\n\nEğitim takvimi: {{baglanti}}",
	},
	models.MailKindSubmissionReminder: {
		Label:          "Oyun teslim son tarihi hatırlatması",
		Placeholders:   []string{"etkinlik", "ad_soyad", "son_tarih", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Oyun teslim süresi yaklaşıyor",
		DefaultBody:    "Merhaba {{ad_soyad}},\n\nTakımınız henüz bir sürüm teslim etmedi. Son teslim tarihi: {{son_tarih}}.\n\nTakım çalışma alanı: {{baglanti}}",
	},
	models.MailKindApplicationReminder: {
		Label:          "Başvuru tamamlama hatırlatması",
		Placeholders:   []string{"etkinlik", "son_tarih", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Başvuru süresi yaklaşıyor",
		DefaultBody:    "{{etkinlik}} başvurunuzu henüz tamamlamadınız. Son başvuru tarihi: {{son_tarih}}.\n\nBaşvurunuzu tamamlamak için: {{baglanti}}",
	},
	models.MailKindScheduleChange: {
		Label:          "Eğitim programı değişikliği",
		Placeholders:   []string{"etkinlik", "ad_soyad", "egitim", "baslangic", "bitis", "konum", "durum", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Eğitim programı değişikliği",
		DefaultBody:    "{{egitim}} eğitiminin programı güncellendi.\n\nDurum: {{durum}}\nBaşlangıç: {{baslangic}}\nBitiş: {{bitis}}\nKonum: {{konum}}\n\nGüncel takvim: {{baglanti}}",
	},
	models.MailKindAttendanceWarning: {
		Label:          "Devamsızlık uyarısı",
		Placeholders:   []string{"etkinlik", "ad_soyad", "devam_orani", "devam_esigi", "uyari_esigi", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Devamsızlık Uyarısı",
		DefaultBody:    "{{etkinlik}} etkinliğindeki güncel devam oranınız %{{devam_orani}} olarak hesaplanmıştır.\n\nDevam koşulu: %{{devam_esigi}}\nUyarı eşiği: %{{uyari_esigi}}\n\nDevam durumunuzu incelemek için:\n{{baglanti}}",
	},
	models.MailKindJuryReminder: {
		Label:          "Jüri değerlendirme hatırlatması",
		Placeholders:   []string{"etkinlik", "ad_soyad", "baglanti"},
		DefaultSubject: "{{etkinlik}} — Jüri değerlendirme hatırlatması",
		DefaultBody:    "{{etkinlik}} etkinliğinde onay bekleyen değerlendirmeleriniz var. Atandığınız oyunlara giriş yaptıktan sonra ulaşabilirsiniz.\n\n{{baglanti}}",
	},
}

// cleanTemplateText satır sonlarını tekleştirir ve sekme/satır sonu dışındaki denetim
// karakterlerini reddeder.
func cleanTemplateText(field, raw string, maxRunes int, singleLine bool, label string) (string, error) {
	text := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	if text == "" {
		return "", eventInput(field, label+" boş olamaz.")
	}
	if len([]rune(text)) > maxRunes {
		return "", eventInput(field, label+" çok uzun.")
	}
	for _, r := range text {
		if (singleLine && (r == '\n' || r == '\r')) || (unicode.IsControl(r) && r != '\n' && r != '\t') {
			return "", eventInput(field, label+" denetim karakteri veya satır sonu içeremez.")
		}
	}
	return text, nil
}

// validatePlaceholders şablondaki her yer tutucunun izin listesinde olduğunu ve
// başka "{{" / "}}" kalıntısı bulunmadığını doğrular.
func validatePlaceholders(field, text string, allowed []string, required ...string) error {
	used := map[string]bool{}
	for _, match := range placeholderPattern.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(allowed, match[1]) {
			return eventInput(field, "Bilinmeyen yer tutucu: {{"+match[1]+"}}. İzin verilenler: "+placeholderList(allowed)+".")
		}
		used[match[1]] = true
	}
	rest := placeholderPattern.ReplaceAllString(text, "")
	if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
		return eventInput(field, "Yer tutucular yalnız {{ad}} biçiminde ve izin verilen adlarla kullanılabilir: "+placeholderList(allowed)+".")
	}
	for _, name := range required {
		if !used[name] {
			return eventInput(field, "Şablon {{"+name+"}} yer tutucusunu içermeli.")
		}
	}
	return nil
}

func placeholderList(names []string) string {
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = "{{" + name + "}}"
	}
	return strings.Join(parts, ", ")
}

// renderPlaceholders şablonu tek geçişte doldurur; escape hem şablonun düz metnine
// hem değerlere uygulanır, böylece HTML gövdesine hiçbir ham etiket geçmez.
func renderPlaceholders(text string, vars map[string]string, escape func(string) string) string {
	var b strings.Builder
	last := 0
	for _, m := range placeholderPattern.FindAllStringSubmatchIndex(text, -1) {
		b.WriteString(escape(text[last:m[0]]))
		b.WriteString(escape(vars[text[m[2]:m[3]]]))
		last = m[1]
	}
	b.WriteString(escape(text[last:]))
	return b.String()
}

func plainText(s string) string { return s }

func singleLineValue(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsControl(r) || r == ' ' || r == ' ' }), " ")
}

// RenderedMail, şablondan üretilmiş konu, düz metin ve kaçışlanmış HTML gövdesidir.
type RenderedMail struct {
	Subject string
	Text    string
	HTML    string
}

func (m RenderedMail) message() mail.Message {
	return mail.Message{Subject: m.Subject, Text: m.Text, HTML: m.HTML}
}

func renderMail(subject, body string, vars map[string]string) RenderedMail {
	safe := make(map[string]string, len(vars))
	subjectVars := make(map[string]string, len(vars))
	for k, v := range vars {
		safe[k] = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				return -1
			}
			return r
		}, v)
		subjectVars[k] = singleLineValue(v)
	}
	escapedHTML := renderPlaceholders(body, safe, html.EscapeString)
	return RenderedMail{
		Subject: singleLineValue(renderPlaceholders(subject, subjectVars, plainText)),
		Text:    renderPlaceholders(body, safe, plainText),
		HTML: `<div style="font-family:Arial,sans-serif;font-size:14px;line-height:1.5">` +
			strings.ReplaceAll(escapedHTML, "\n", "<br>") + `</div>`,
	}
}

type storedMailTemplate struct {
	VersionNo int
	Subject   *string
	Body      *string
	CreatedAt time.Time
}

func latestMailTemplate(ctx context.Context, eventID int64, kind string) (*storedMailTemplate, error) {
	row, err := db.SelectOne[storedMailTemplate](ctx, `SELECT version_no, subject, body, created_at FROM mail_templates
		WHERE event_id = ? AND kind = ? ORDER BY version_no DESC LIMIT 1`, eventID, kind)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// customEventMail etkinliğin etkin özel şablonunu doldurur; özel şablon yoksa veya
// varsayılana dönülmüşse nil döner ve çağıran varsayılan iletiyi kullanır.
func customEventMail(ctx context.Context, eventID int64, kind string, vars map[string]string) (*RenderedMail, error) {
	tpl, err := latestMailTemplate(ctx, eventID, kind)
	if err != nil || tpl == nil || tpl.Subject == nil || tpl.Body == nil {
		return nil, err
	}
	rendered := renderMail(*tpl.Subject, *tpl.Body, vars)
	return &rendered, nil
}

// eventMail özel şablonu, yoksa türün varsayılan şablonunu aynı güvenli motorla doldurur.
func eventMail(ctx context.Context, eventID int64, kind string, vars map[string]string) (RenderedMail, error) {
	custom, err := customEventMail(ctx, eventID, kind, vars)
	if err != nil || custom != nil {
		if custom == nil {
			return RenderedMail{}, err
		}
		return *custom, nil
	}
	spec := mailTemplateSpecs[kind]
	return renderMail(spec.DefaultSubject, spec.DefaultBody, vars), nil
}

type MailTemplateView struct {
	Kind           string     `json:"kind"`
	Label          string     `json:"label"`
	Placeholders   []string   `json:"placeholders"`
	DefaultSubject string     `json:"default_subject"`
	DefaultBody    string     `json:"default_body"`
	Custom         bool       `json:"custom"`
	Version        int        `json:"version"`
	Subject        string     `json:"subject"`
	Body           string     `json:"body"`
	UpdatedAt      *time.Time `json:"updated_at"`
	PreviewSubject string     `json:"preview_subject"`
	PreviewText    string     `json:"preview_text"`
}

type MailTemplatesView struct {
	Event     EventSummary       `json:"event"`
	Templates []MailTemplateView `json:"templates"`
}

var mailPreviewValues = map[string]string{
	"etkinlik": "Örnek Game Jam", "ad_soyad": "Örnek Katılımcı", "baglanti": "https://ornek.edu.tr/bildirimler",
	"baslik": "Açılış saati değişti", "icerik": "Açılış 10.00'da yapılacak.", "egitim": "Unity'ye Giriş",
	"baslangic": "08.03.2027 10:00", "bitis": "08.03.2027 12:00", "konum": "Salon A", "durum": "planlandı",
	"son_tarih": "16.03.2027 12:00", "devam_orani": "65.00", "devam_esigi": "70", "uyari_esigi": "80",
}

func (Bildirim) MailTemplates(ctx context.Context, eventID int64) (MailTemplatesView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return MailTemplatesView{}, err
	}
	ev, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return MailTemplatesView{}, err
	}
	view := MailTemplatesView{Event: eventSummaryOf(ev), Templates: []MailTemplateView{}}
	for _, kind := range mailTemplateKinds {
		spec := mailTemplateSpecs[kind]
		item := MailTemplateView{Kind: kind, Label: spec.Label, Placeholders: spec.Placeholders,
			DefaultSubject: spec.DefaultSubject, DefaultBody: spec.DefaultBody, Subject: spec.DefaultSubject, Body: spec.DefaultBody}
		tpl, err := latestMailTemplate(ctx, eventID, kind)
		if err != nil {
			return view, err
		}
		if tpl != nil {
			item.Version, item.UpdatedAt = tpl.VersionNo, &tpl.CreatedAt
			if tpl.Subject != nil && tpl.Body != nil {
				item.Custom, item.Subject, item.Body = true, *tpl.Subject, *tpl.Body
			}
		}
		values := mailPreviewValues
		if kind == models.MailKindApplicationReminder {
			values = maps.Clone(mailPreviewValues)
			values["baglanti"] = "https://ornek.edu.tr/etkinlikler/ornek-game-jam/basvuru"
		}
		preview := renderMail(item.Subject, item.Body, values)
		item.PreviewSubject, item.PreviewText = preview.Subject, preview.Text
		view.Templates = append(view.Templates, item)
	}
	return view, nil
}

// SaveMailTemplate yeni şablon sürümü ekler; reset varsayılana dönüş sürümü yazar.
func (Bildirim) SaveMailTemplate(ctx context.Context, eventID int64, kind, subject, body string, reset bool, info IstekBilgisi) error {
	spec, ok := mailTemplateSpecs[kind]
	if !ok {
		return eventInput("kind", "Bu e-posta türü için şablon tanımlanamaz.")
	}
	var subjectArg, bodyArg *string
	if !reset {
		cleanSubject, err := cleanTemplateText("subject", subject, 200, true, "Konu")
		if err != nil {
			return err
		}
		if err := validatePlaceholders("subject", cleanSubject, spec.Placeholders); err != nil {
			return err
		}
		cleanBody, err := cleanTemplateText("body", body, 5000, false, "Gövde")
		if err != nil {
			return err
		}
		required := []string{"baglanti"}
		if kind == models.MailKindApplicationReminder {
			required = spec.Placeholders
		}
		if err := validatePlaceholders("body", cleanBody, spec.Placeholders, required...); err != nil {
			return err
		}
		subjectArg, bodyArg = &cleanSubject, &cleanBody
	}
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		version, err := db.SelectOne[int](tx, `SELECT coalesce(max(version_no), 0) + 1 FROM mail_templates
			WHERE event_id = ? AND kind = ?`, eventID, kind)
		if err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO mail_templates (event_id, kind, version_no, subject, body, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`, eventID, kind, version, subjectArg, bodyArg, user.ID, date.Now(tx))
		if err != nil {
			return err
		}
		action := "eposta_sablonu_kaydedildi"
		if reset {
			action = "eposta_sablonu_varsayilana_dondu"
		}
		return auditScoped(tx, info, &user.ID, &id, &eventID, action, "mail_template", nil,
			&AuditState{MailKind: kind, TemplateVersion: &version})
	})
}
