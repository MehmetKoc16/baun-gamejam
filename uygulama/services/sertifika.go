package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/models"
)

type Sertifika struct{}

var certificateKindOrder = []string{models.CertificateParticipant, models.CertificateInstructor,
	models.CertificateAssistantInstructor, models.CertificateJudge, models.CertificateAward}

var certificateKindLabels = map[string]string{
	models.CertificateParticipant:         "Katılım belgesi",
	models.CertificateInstructor:          "Eğitmen belgesi",
	models.CertificateAssistantInstructor: "Yardımcı eğitmen belgesi",
	models.CertificateJudge:               "Jüri belgesi",
	models.CertificateAward:               "Ödül belgesi",
}

var certificatePlaceholders = []string{"ad_soyad", "etkinlik", "yil", "basari", "devam_orani", "tarih"}

type certificateTemplateText struct {
	Title       string
	Body        string
	SignerName  string
	SignerTitle string
}

var certificateDefaults = map[string]certificateTemplateText{
	models.CertificateParticipant: {Title: "Katılım Sertifikası",
		Body: "{{ad_soyad}}, {{yil}} yılında düzenlenen {{etkinlik}} etkinliğinin eğitim kampı ve Game Jam aşamalarına katılarak bu belgeyi almaya hak kazanmıştır."},
	models.CertificateInstructor: {Title: "Eğitmen Teşekkür Belgesi",
		Body: "{{ad_soyad}}, {{etkinlik}} ({{yil}}) eğitim kampında eğitmen olarak görev almıştır. Katkıları için teşekkür ederiz."},
	models.CertificateAssistantInstructor: {Title: "Yardımcı Eğitmen Teşekkür Belgesi",
		Body: "{{ad_soyad}}, {{etkinlik}} ({{yil}}) eğitim kampında yardımcı eğitmen olarak görev almıştır. Katkıları için teşekkür ederiz."},
	models.CertificateJudge: {Title: "Jüri Teşekkür Belgesi",
		Body: "{{ad_soyad}}, {{etkinlik}} ({{yil}}) Game Jam yarışmasında jüri üyesi olarak oyunları değerlendirmiştir. Katkıları için teşekkür ederiz."},
	models.CertificateAward: {Title: "Başarı Sertifikası",
		Body: "{{ad_soyad}}, {{etkinlik}} ({{yil}}) Game Jam yarışmasında aşağıdaki ödülü kazanan takımda yer almıştır."},
}

const (
	defaultCertificateSigner      = "Etkinlik Düzenleme Kurulu"
	defaultCertificateSignerTitle = "BAÜN Game Jam"
	certificateAlphabet           = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
)

var certificateNumberPattern = regexp.MustCompile(`^BGJ(-[0-9A-HJKMNP-TV-Z]{4}){5}$`)

// newCertificateNumber 100 bit kriptografik rastgelelik taşıyan, sıralı olmayan
// ve tahmin edilemeyen belge numarası üretir (Crockford base32, 5×4 karakter).
func newCertificateNumber() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("BGJ")
	for i, v := range raw {
		if i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(certificateAlphabet[v%32])
	}
	return b.String(), nil
}

// normalizeCertificateNumber kullanıcının yazdığı numarayı büyük harfe çevirir ve
// Crockford'un karıştırılabilir harflerini (O→0, I/L→1) düzeltir; biçim dışı girdi reddedilir.
func normalizeCertificateNumber(raw string) (string, bool) {
	clean := strings.ToUpper(strings.TrimSpace(raw))
	if len(clean) > 40 {
		return "", false
	}
	if rest, ok := strings.CutPrefix(clean, "BGJ-"); ok {
		clean = "BGJ-" + strings.NewReplacer("O", "0", "I", "1", "L", "1").Replace(rest)
	}
	return clean, certificateNumberPattern.MatchString(clean)
}

// maskName ad ve soyadın yalnız ilk harfini gösterir; doğrulama sayfası kişisel
// veriyi açığa çıkarmadan belgedeki adla karşılaştırma yapılabilmesini sağlar.
func maskName(name string) string {
	parts := strings.Fields(name)
	for i, part := range parts {
		runes := []rune(part)
		parts[i] = string(runes[0]) + strings.Repeat("*", len(runes)-1)
	}
	return strings.Join(parts, " ")
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// --- Koşullar (dinamik ayar: sertifika_kosullari) ---

type certificateRules struct {
	AttendancePercent *int  `json:"devam_esigi_yuzde"`
	RequireSubmission bool  `json:"teslim_zorunlu"`
	JuryAllApproved   *bool `json:"juri_tum_degerlendirmeler"`
}

type CertificateRulesView struct {
	AttendancePercent int  `json:"devam_esigi_yuzde"`
	RequireSubmission bool `json:"teslim_zorunlu"`
	JuryAllApproved   bool `json:"juri_tum_degerlendirmeler"`
}

func validateCertificateRules(value string) error {
	message := eventInput("value", "Sertifika koşulları yalnız \"devam_esigi_yuzde\" (0-100), \"teslim_zorunlu\" (true/false) ve \"juri_tum_degerlendirmeler\" (true/false) içerebilir. Örnek: {\"devam_esigi_yuzde\":70,\"teslim_zorunlu\":true}.")
	var raw map[string]json.RawMessage
	if json.Unmarshal([]byte(value), &raw) != nil || raw == nil {
		return message
	}
	for key, v := range raw {
		switch key {
		case "devam_esigi_yuzde":
			var p *int
			if json.Unmarshal(v, &p) != nil || p == nil || *p < 0 || *p > 100 {
				return message
			}
		case "teslim_zorunlu", "juri_tum_degerlendirmeler":
			var b *bool
			if json.Unmarshal(v, &b) != nil || b == nil {
				return message
			}
		default:
			return message
		}
	}
	return nil
}

func loadCertificateRules(ctx context.Context, eventID int64) (CertificateRulesView, error) {
	attendance, err := loadAttendanceEventConfig(ctx, eventID)
	if err != nil {
		return CertificateRulesView{}, err
	}
	view := CertificateRulesView{AttendancePercent: attendance.ThresholdPercent, JuryAllApproved: true}
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings WHERE event_id = ? AND setting_key = 'sertifika_kosullari'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return view, nil
	}
	if err != nil {
		return view, err
	}
	var rules certificateRules
	_ = json.Unmarshal([]byte(raw), &rules)
	if rules.AttendancePercent != nil {
		view.AttendancePercent = *rules.AttendancePercent
	}
	if rules.JuryAllApproved != nil {
		view.JuryAllApproved = *rules.JuryAllApproved
	}
	view.RequireSubmission = rules.RequireSubmission
	return view, nil
}

// --- Uygunluk: mevcut yoklama, takım teslimi, eğitim ve jüri verisinden hesaplanır ---

type certificateCandidate struct {
	Excluded       bool
	UserID         int64
	Name           string
	AwardKey       string
	Achievement    string
	AttendanceRate *float64
}

func eligibleRecipients(ctx context.Context, ev models.Event, kind string, rules CertificateRulesView) ([]certificateCandidate, error) {
	switch kind {
	case models.CertificateParticipant:
		return eligibleParticipants(ctx, ev.ID, rules)
	case models.CertificateInstructor, models.CertificateAssistantInstructor:
		rows, err := db.Select[struct {
			UserID int64
			Name   string
			Titles string
		}](ctx, `SELECT ti.user_id, max(m.public_name) AS name, string_agg(t.title, ', ' ORDER BY t.starts_at, t.id) AS titles
			FROM training_instructors ti
			JOIN trainings t ON t.event_id = ti.event_id AND t.id = ti.training_id AND t.status = 'completed'
			JOIN event_memberships m ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role AND m.revoked_at IS NULL
			JOIN users u ON u.id = ti.user_id AND u.is_active
			WHERE ti.event_id = ? AND ti.role = ? GROUP BY ti.user_id ORDER BY ti.user_id`, ev.ID, models.CertificateKinds[kind])
		if err != nil {
			return nil, err
		}
		out := make([]certificateCandidate, 0, len(rows))
		for _, r := range rows {
			out = append(out, certificateCandidate{UserID: r.UserID, Name: r.Name, Achievement: truncateRunes("Eğitimler: "+r.Titles, 300)})
		}
		return out, nil
	case models.CertificateJudge:
		rows, err := db.Select[certificateCandidate](ctx, `SELECT cell.judge_user_id AS user_id, max(m.public_name) AS name
			FROM (`+juryCellsSQL+`) cell
			JOIN event_memberships m ON m.event_id = ? AND m.user_id = cell.judge_user_id AND m.role = 'judge' AND m.revoked_at IS NULL
			GROUP BY cell.judge_user_id
			HAVING count(*) FILTER (WHERE cell.status = 'approved') > 0
				AND (NOT ? OR bool_and(cell.status = 'approved'))
			ORDER BY cell.judge_user_id`, ev.ID, ev.ID, rules.JuryAllApproved)
		return append([]certificateCandidate{}, rows...), err
	case models.CertificateAward:
		// Ödül belgesi sonuçlar kamuya açıklanmadan üretilmez; aksi hâlde belge sonucu sızdırır.
		if date.Now(ctx).Before(ev.ResultsPublishAt) {
			return []certificateCandidate{}, nil
		}
		rows, err := db.Select[struct {
			UserID    int64
			Name      string
			AwardKey  string
			Title     string
			Placement int
			GameTitle string
		}](ctx, `SELECT tm.user_id, m.public_name AS name, a.award_key, a.title, a.placement,
			coalesce((SELECT gv.title FROM game_versions gv WHERE gv.event_id = g.event_id AND gv.game_id = g.id
				AND gv.is_jury_submission), g.slug) AS game_title
			FROM awards a JOIN games g ON g.event_id = a.event_id AND g.id = a.game_id
			JOIN team_members tm ON tm.event_id = g.event_id AND tm.team_id = g.team_id AND tm.left_at IS NULL
			JOIN event_memberships m ON m.event_id = tm.event_id AND m.user_id = tm.user_id AND m.role = 'participant' AND m.revoked_at IS NULL
			JOIN users u ON u.id = tm.user_id AND u.is_active
			WHERE a.event_id = ? AND EXISTS (SELECT 1 FROM jam_result_snapshots s
				JOIN events e ON e.id = s.event_id WHERE s.event_id = a.event_id AND `+finalJamResultsSQL+`)
			ORDER BY a.award_key, a.placement, tm.user_id`, ev.ID)
		if err != nil {
			return nil, err
		}
		out := make([]certificateCandidate, 0, len(rows))
		for _, r := range rows {
			out = append(out, certificateCandidate{UserID: r.UserID, Name: r.Name, AwardKey: r.AwardKey,
				Achievement: truncateRunes(fmt.Sprintf("%s · %d. sıra — %s", r.Title, r.Placement, r.GameTitle), 300)})
		}
		return out, nil
	}
	return nil, eventInput("kind", "Geçersiz belge türü.")
}

func eligibleParticipants(ctx context.Context, eventID int64, rules CertificateRulesView) ([]certificateCandidate, error) {
	submissionFilter := ""
	if rules.RequireSubmission {
		submissionFilter = ` AND EXISTS (SELECT 1 FROM team_members tm WHERE tm.event_id = m.event_id AND tm.user_id = m.user_id
			AND tm.left_at IS NULL AND ` + teamSubmittedSQL + `)`
	}
	people, err := db.Select[struct {
		UserID int64
		Name   string
	}](ctx, `SELECT m.user_id, m.public_name AS name FROM event_memberships m JOIN users u ON u.id = m.user_id AND u.is_active
		WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL`+submissionFilter+` ORDER BY m.user_id`, eventID)
	if err != nil || len(people) == 0 {
		return []certificateCandidate{}, err
	}
	closedIDs, err := db.Select[int64](ctx, `SELECT id FROM attendance_sessions WHERE event_id = ? AND status = 'closed' ORDER BY id`, eventID)
	if err != nil {
		return nil, err
	}
	records, err := db.Select[struct {
		ParticipantUserID int64
		SessionID         int64
		Status            string
	}](ctx, `SELECT ar.participant_user_id, ar.attendance_session_id AS session_id, ar.status
		FROM attendance_records ar JOIN attendance_sessions s ON s.id = ar.attendance_session_id AND s.event_id = ar.event_id
		WHERE ar.event_id = ? AND s.status = 'closed'`, eventID)
	if err != nil {
		return nil, err
	}
	byUser := map[int64]map[int64]string{}
	for _, r := range records {
		if byUser[r.ParticipantUserID] == nil {
			byUser[r.ParticipantUserID] = map[int64]string{}
		}
		byUser[r.ParticipantUserID][r.SessionID] = r.Status
	}
	out := []certificateCandidate{}
	for _, p := range people {
		metrics := computeAttendanceMetrics(closedIDs, byUser[p.UserID], rules.AttendancePercent, rules.AttendancePercent)
		if rules.AttendancePercent > 0 && metrics.CountedSessions <= 0 {
			out = append(out, certificateCandidate{UserID: p.UserID, Name: p.Name, Excluded: true})
			continue
		}
		if !metrics.MeetsRequirement {
			continue
		}
		rate := metrics.Rate
		out = append(out, certificateCandidate{UserID: p.UserID, Name: p.Name, AttendanceRate: &rate})
	}
	return out, nil
}

// --- Şablonlar ---

type CertificateTemplateInput struct {
	Kind        string
	Title       string
	Body        string
	SignerName  string
	SignerTitle string
}

type CertificateTemplateView struct {
	Version     int        `json:"version"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	SignerName  string     `json:"signer_name"`
	SignerTitle string     `json:"signer_title"`
	CreatedAt   *time.Time `json:"created_at"`
}

type storedCertificateTemplate struct {
	ID int64
	CertificateTemplateView
}

func currentCertificateTemplate(ctx context.Context, eventID int64, kind string) (storedCertificateTemplate, error) {
	row, err := db.SelectOne[storedCertificateTemplate](ctx, `SELECT id, version_no AS version, title, body, signer_name,
		signer_title, created_at FROM certificate_templates WHERE event_id = ? AND kind = ? ORDER BY version_no DESC LIMIT 1`, eventID, kind)
	if errors.Is(err, sql.ErrNoRows) {
		d := certificateDefaults[kind]
		return storedCertificateTemplate{CertificateTemplateView: CertificateTemplateView{Title: d.Title, Body: d.Body,
			SignerName: defaultCertificateSigner, SignerTitle: defaultCertificateSignerTitle}}, nil
	}
	return row, err
}

func (Sertifika) SaveTemplate(ctx context.Context, eventID int64, in CertificateTemplateInput, info IstekBilgisi) error {
	if _, ok := models.CertificateKinds[in.Kind]; !ok {
		return eventInput("kind", "Geçersiz belge türü.")
	}
	title, err := cleanTemplateText("title", in.Title, 120, true, "Başlık")
	if err != nil {
		return err
	}
	body, err := cleanTemplateText("body", in.Body, 1200, false, "Belge metni")
	if err != nil {
		return err
	}
	if err := validatePlaceholders("body", body, certificatePlaceholders, "ad_soyad"); err != nil {
		return err
	}
	signer, err := cleanTemplateText("signer_name", in.SignerName, 120, true, "İmzalayan")
	if err != nil {
		return err
	}
	signerTitle := ""
	if strings.TrimSpace(in.SignerTitle) != "" {
		if signerTitle, err = cleanTemplateText("signer_title", in.SignerTitle, 120, true, "İmzalayan unvanı"); err != nil {
			return err
		}
	}
	for field, text := range map[string]string{"title": title, "signer_name": signer, "signer_title": signerTitle} {
		if err := validatePlaceholders(field, text, nil); err != nil {
			return err
		}
	}
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		version, err := db.SelectOne[int](tx, `SELECT coalesce(max(version_no), 0) + 1 FROM certificate_templates
			WHERE event_id = ? AND kind = ?`, eventID, in.Kind)
		if err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO certificate_templates
			(event_id, kind, version_no, title, body, signer_name, signer_title, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`, eventID, in.Kind, version, title, body, signer, signerTitle, user.ID, date.Now(tx))
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &user.ID, &id, &eventID, "sertifika_sablonu_kaydedildi", "certificate_template", nil,
			&AuditState{CertificateKind: in.Kind, TemplateVersion: &version})
	})
}

// --- Toplu üretim (kuyruk işi) ---

type IssueCertificates struct{ BatchID int64 }

func (IssueCertificates) JobName() string { return "sertifika.uret" }

func (IssueCertificates) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 5 * time.Minute}
}

func (j IssueCertificates) Handle(ctx context.Context) error {
	return From(ctx).Sertifika.ProcessBatch(ctx, j.BatchID)
}

// QueueIssue üretim isteğini kaydedip kuyruğa alır; büyük etkinliklerde PDF ve
// uygunluk hesabı isteği bekletmez. Aynı tür için tek bekleyen iş DB'de tekildir.
func canIssueCertificates(status, kind string) bool {
	return status == models.EventPublished || status == models.EventArchived && (kind == models.CertificateParticipant || kind == models.CertificateAward)
}

func (Sertifika) QueueIssue(ctx context.Context, eventID int64, kind string, info IstekBilgisi) (int64, error) {
	if _, ok := models.CertificateKinds[kind]; !ok {
		return 0, eventInput("kind", "Geçersiz belge türü.")
	}
	var batchID int64
	err := db.Transaction(ctx, func(tx context.Context) error {
		ev, err := lockEvent(tx, eventID)
		if err != nil {
			return err
		}
		user, err := requireEventOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if !canIssueCertificates(ev.Status, kind) {
			return eventInput("status", "Bu etkinlik durumunda seçilen belge türü üretilemez.")
		}
		batchID, err = db.SelectOne[int64](tx, `INSERT INTO certificate_batches (event_id, kind, requested_by, requested_at)
			VALUES (?, ?, ?, ?) RETURNING id`, eventID, kind, user.ID, date.Now(tx))
		if db.IsUniqueViolation(err) {
			return eventInput("kind", "Bu belge türü için bekleyen bir üretim zaten var.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &user.ID, &batchID, &eventID, "sertifika_uretimi_istendi", "certificate_batch", nil,
			&AuditState{CertificateKind: kind})
	})
	if err != nil {
		return 0, err
	}
	if _, err := queue.Dispatch(ctx, IssueCertificates{BatchID: batchID}); err != nil {
		_, updateErr := db.Exec(ctx, `UPDATE certificate_batches SET status = 'failed', finished_at = ?, last_error = ?
			WHERE id = ? AND status = 'queued'`, date.Now(ctx), sanitizeMailError(err), batchID)
		return batchID, errors.Join(err, updateErr)
	}
	return batchID, nil
}

func (Sertifika) RetryQueuedBatches(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	cutoff := now.Add(-queuedWorkRetryDelay)
	const due = `status = 'queued' AND COALESCE(last_requeued_at, requested_at) <= ?`
	rows, err := db.Select[struct{ ID, EventID int64 }](ctx, `SELECT id, event_id FROM certificate_batches
		WHERE `+due+` ORDER BY COALESCE(last_requeued_at, requested_at), id LIMIT 100`, cutoff)
	if err != nil {
		return 0, err
	}
	requeued := 0
	var retryErr error
	for _, row := range rows {
		id, err := db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
			if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE SKIP LOCKED`, row.EventID); err != nil {
				return 0, err
			}
			return db.SelectOne[int64](tx, `UPDATE certificate_batches SET last_requeued_at = ?
				WHERE id = (SELECT id FROM certificate_batches WHERE id = ? AND `+due+`
					FOR UPDATE SKIP LOCKED) RETURNING id`, now, row.ID, cutoff)
		})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err == nil {
			_, err = queue.Dispatch(ctx, IssueCertificates{BatchID: id})
		}
		if err != nil {
			retryErr = errors.Join(retryErr, fmt.Errorf("belge üretimi %d yeniden kuyruğa alınamadı: %w", row.ID, err))
			continue
		}
		requeued++
	}
	return requeued, retryErr
}

func (Sertifika) ProcessBatch(ctx context.Context, batchID int64) error {
	err := db.Transaction(ctx, func(tx context.Context) error {
		ev, err := db.SelectOne[models.Event](tx, "SELECT "+eventColumns+` FROM events
			WHERE id = (SELECT event_id FROM certificate_batches WHERE id = ? AND status = 'queued') FOR SHARE`, batchID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		batch, err := db.SelectOne[struct {
			EventID     int64
			Kind        string
			RequestedBy int64
		}](tx, `SELECT event_id, kind, requested_by FROM certificate_batches WHERE id = ? AND status = 'queued'
			FOR UPDATE SKIP LOCKED`, batchID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// İş kuyrukta beklerken organizatörün yetkisi geri alınmış olabilir.
		stillOrganizer, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
			WHERE m.event_id = ? AND m.user_id = ? AND m.role = 'organizer' AND m.revoked_at IS NULL AND u.is_active)`,
			batch.EventID, batch.RequestedBy)
		if err != nil {
			return err
		}
		if !canIssueCertificates(ev.Status, batch.Kind) || !stillOrganizer {
			_, err := db.Exec(tx, `UPDATE certificate_batches SET status = 'failed', finished_at = ?, last_error = ? WHERE id = ?`,
				date.Now(tx), "Etkinlik durumu belge üretimine uygun değil veya isteyen organizatörün yetkisi kalmadı.", batchID)
			return err
		}
		rules, err := loadCertificateRules(tx, ev.ID)
		if err != nil {
			return err
		}
		candidates, err := eligibleRecipients(tx, ev, batch.Kind, rules)
		if err != nil {
			return err
		}
		tpl, err := currentCertificateTemplate(tx, ev.ID, batch.Kind)
		if err != nil {
			return err
		}
		var templateID *int64
		if tpl.ID > 0 {
			templateID = &tpl.ID
		}
		now := date.Now(tx)
		issued, skipped := 0, 0
		var pdfError *string
		location := eventLocation(tx, ev.ID)
		verifyBase := strings.TrimRight(config.From(tx).App.URL, "/") + "/sertifika-dogrula/"
		for _, c := range candidates {
			if c.Excluded {
				skipped++
				continue
			}
			number, err := newCertificateNumber()
			if err != nil {
				return err
			}
			rate := ""
			if c.AttendanceRate != nil {
				rate = strconv.FormatFloat(*c.AttendanceRate, 'f', 2, 64)
			}
			body := renderPlaceholders(tpl.Body, map[string]string{"ad_soyad": c.Name, "etkinlik": ev.Name,
				"yil": strconv.Itoa(ev.EventYear), "basari": c.Achievement, "devam_orani": rate,
				"tarih": now.In(location).Format("02.01.2006")}, plainText)
			if _, err := RenderCertificatePDF(CertificateDocument{Number: number, KindLabel: certificateKindLabels[batch.Kind],
				Title: tpl.Title, RecipientName: c.Name, Body: body, Achievement: c.Achievement, EventName: ev.Name, EventYear: ev.EventYear,
				SignerName: tpl.SignerName, SignerTitle: tpl.SignerTitle, IssuedAt: now, VerifyURL: verifyBase + number}); err != nil {
				skipped++
				message := "Bazı belgeler PDF olarak üretilemedi."
				pdfError = &message
				continue
			}
			id, err := db.SelectOne[int64](tx, `INSERT INTO certificates (event_id, batch_id, template_id, template_version, kind,
				award_key, recipient_user_id, certificate_no, recipient_name, event_name, event_year, title, body, achievement,
				signer_name, signer_title, attendance_rate, issued_by, issued_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT ON CONSTRAINT certificates_recipient_unique DO NOTHING RETURNING id`,
				ev.ID, batchID, templateID, tpl.Version, batch.Kind, c.AwardKey, c.UserID, number, c.Name, ev.Name, ev.EventYear,
				tpl.Title, body, c.Achievement, tpl.SignerName, tpl.SignerTitle, c.AttendanceRate, batch.RequestedBy, now)
			if errors.Is(err, sql.ErrNoRows) {
				skipped++
				continue
			}
			if err != nil {
				return err
			}
			if _, err := db.Exec(tx, `INSERT INTO notifications (user_id, event_id, kind, title, body, link, dedupe_key, created_at)
				VALUES (?, ?, 'sertifika', ?, ?, '/sertifikalarim', ?, ?) ON CONFLICT (user_id, dedupe_key) DO NOTHING`,
				c.UserID, ev.ID, "Yeni belgeniz hazır: "+tpl.Title, ev.Name+" için belgenizi indirebilirsiniz.",
				"sertifika:"+strconv.FormatInt(id, 10), now); err != nil {
				return err
			}
			issued++
		}
		if _, err := db.Exec(tx, `UPDATE certificate_batches SET status = 'completed', issued_count = ?, skipped_count = ?,
			finished_at = ?, last_error = ? WHERE id = ?`, issued, skipped, now, pdfError, batchID); err != nil {
			return err
		}
		return auditScoped(tx, IstekBilgisi{}, &batch.RequestedBy, &batchID, &ev.ID, "sertifikalar_duzenlendi", "certificate_batch",
			nil, &AuditState{CertificateKind: batch.Kind, RecipientCount: &issued, BatchID: &batchID})
	})
	if err != nil {
		_, updateErr := db.Exec(ctx, `UPDATE certificate_batches SET status = 'failed', finished_at = ?, last_error = ?
			WHERE id = ? AND status = 'queued'`, date.Now(ctx), sanitizeMailError(err), batchID)
		return updateErr
	}
	return nil
}

// --- Yönetim görünümü ve iptal ---

type CertificateKindView struct {
	CanIssue      bool                    `json:"can_issue"`
	NoAttendance  []string                `json:"no_attendance"`
	Kind          string                  `json:"kind"`
	Label         string                  `json:"label"`
	Template      CertificateTemplateView `json:"template"`
	EligibleCount int                     `json:"eligible_count"`
	IssuedCount   int                     `json:"issued_count"`
	RevokedCount  int                     `json:"revoked_count"`
	Pending       bool                    `json:"pending"`
}

type CertificateListItem struct {
	ID            int64      `json:"id"`
	Number        string     `json:"number"`
	Kind          string     `json:"kind"`
	RecipientName string     `json:"recipient_name"`
	Achievement   string     `json:"achievement"`
	IssuedAt      time.Time  `json:"issued_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
	RevokeReason  *string    `json:"revoke_reason"`
}

type CertificateBatchView struct {
	ID           int64      `json:"id"`
	Kind         string     `json:"kind"`
	Status       string     `json:"status"`
	IssuedCount  int        `json:"issued_count"`
	SkippedCount int        `json:"skipped_count"`
	RequestedAt  time.Time  `json:"requested_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	LastError    *string    `json:"last_error"`
}

type CertificatesView struct {
	Event        EventSummary           `json:"event"`
	TimeZone     string                 `json:"time_zone"`
	CanIssue     bool                   `json:"can_issue"`
	Rules        CertificateRulesView   `json:"rules"`
	Placeholders []string               `json:"placeholders"`
	Kinds        []CertificateKindView  `json:"kinds"`
	Certificates []CertificateListItem  `json:"certificates"`
	Batches      []CertificateBatchView `json:"batches"`
}

func (Sertifika) Overview(ctx context.Context, eventID int64) (CertificatesView, error) {
	ev, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return CertificatesView{}, err
	}
	canIssue, err := models.IsEventOrganizer(ctx, models.CurrentUser(ctx), eventID)
	if err != nil {
		return CertificatesView{}, err
	}
	rules, err := loadCertificateRules(ctx, eventID)
	if err != nil {
		return CertificatesView{}, err
	}
	view := CertificatesView{Event: eventSummaryOf(ev), TimeZone: eventTimeZone(ctx, eventID), CanIssue: canIssue,
		Rules: rules, Placeholders: certificatePlaceholders}
	counts, err := db.Select[struct {
		Kind    string
		Issued  int
		Revoked int
		Users   []int64
	}](ctx, `SELECT kind, count(*)::int AS issued, count(*) FILTER (WHERE revoked_at IS NOT NULL)::int AS revoked,
		array_agg(recipient_user_id) AS users FROM certificates WHERE event_id = ? GROUP BY kind`, eventID)
	if err != nil {
		return view, err
	}
	pending, err := db.Select[string](ctx, `SELECT kind FROM certificate_batches WHERE event_id = ? AND status = 'queued'`, eventID)
	if err != nil {
		return view, err
	}
	for _, kind := range certificateKindOrder {
		tpl, err := currentCertificateTemplate(ctx, eventID, kind)
		if err != nil {
			return view, err
		}
		item := CertificateKindView{Kind: kind, Label: certificateKindLabels[kind], Template: tpl.CertificateTemplateView,
			Pending: slices.Contains(pending, kind), CanIssue: canIssue && canIssueCertificates(ev.Status, kind), NoAttendance: []string{}}
		var issuedUsers []int64
		for _, c := range counts {
			if c.Kind == kind {
				item.IssuedCount, item.RevokedCount, issuedUsers = c.Issued, c.Revoked, c.Users
			}
		}
		candidates, err := eligibleRecipients(ctx, ev, kind, rules)
		if err != nil {
			return view, err
		}
		for _, c := range candidates {
			if c.Excluded {
				item.NoAttendance = append(item.NoAttendance, c.Name)
				continue
			}
			if kind == models.CertificateAward || !slices.Contains(issuedUsers, c.UserID) {
				item.EligibleCount++
			}
		}
		view.Kinds = append(view.Kinds, item)
	}
	if view.Certificates, err = db.Select[CertificateListItem](ctx, `SELECT id, certificate_no AS number, kind, recipient_name,
		achievement, issued_at, revoked_at, revoke_reason FROM certificates WHERE event_id = ? ORDER BY id DESC LIMIT 500`, eventID); err != nil {
		return view, err
	}
	view.Certificates = append([]CertificateListItem{}, view.Certificates...)
	view.Batches, err = db.Select[CertificateBatchView](ctx, `SELECT id, kind, status, issued_count, skipped_count, requested_at,
		finished_at, last_error FROM certificate_batches WHERE event_id = ? ORDER BY id DESC LIMIT 20`, eventID)
	view.Batches = append([]CertificateBatchView{}, view.Batches...)
	return view, err
}

// Revoke belgeyi gerekçeyle iptal eder. Sistem yöneticisi ve etkinlik organizatörü
// yetkilidir; arşivlenmiş etkinlikte de iptal mümkündür. Geçmiş satırını trigger yazar.
func (Sertifika) Revoke(ctx context.Context, eventID, certificateID int64, reason string, info IstekBilgisi) error {
	note, err := cleanTemplateText("reason", reason, 500, false, "İptal gerekçesi")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR SHARE`, eventID); err != nil {
			return err
		}
		if err := auth.Authorize(tx, models.ManageEvent(eventID)); err != nil {
			return err
		}
		cert, err := db.SelectOne[struct {
			Kind      string
			RevokedAt *time.Time
		}](tx, `SELECT kind, revoked_at FROM certificates WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, certificateID)
		if err != nil {
			return err
		}
		if cert.RevokedAt != nil {
			return eventInput("reason", "Bu belge zaten iptal edilmiş.")
		}
		actor := models.CurrentUser(tx).ID
		if _, err := db.Exec(tx, `UPDATE certificates SET revoked_at = ?, revoked_by = ?, revoke_reason = ?
			WHERE event_id = ? AND id = ?`, date.Now(tx), actor, note, eventID, certificateID); err != nil {
			return err
		}
		return auditScoped(tx, info, &actor, &certificateID, &eventID, "sertifika_iptal_edildi", "certificate",
			&AuditState{CertificateKind: cert.Kind, CertificateStatus: "gecerli"},
			&AuditState{CertificateKind: cert.Kind, CertificateStatus: "iptal", ReasonCode: "belge_iptali"})
	})
}

// --- Herkese açık doğrulama ve sahibin indirmesi ---

type CertificateVerification struct {
	Number        string     `json:"number"`
	Status        string     `json:"status"`
	KindLabel     string     `json:"kind_label"`
	Title         string     `json:"title"`
	EventName     string     `json:"event_name"`
	EventYear     int        `json:"event_year"`
	RecipientName string     `json:"recipient_name"`
	IssuedAt      time.Time  `json:"issued_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
}

// Verify yalnız doğrulama için gereken asgari bilgiyi döner: iptal gerekçesi, devam
// oranı ve alıcının tam adı gösterilmez. Biçim dışı veya bulunmayan numara aynı yanıtı alır.
func (Sertifika) Verify(ctx context.Context, raw string) (CertificateVerification, error) {
	number, ok := normalizeCertificateNumber(raw)
	if !ok {
		return CertificateVerification{}, sql.ErrNoRows
	}
	row, err := db.SelectOne[struct {
		Number        string
		Kind          string
		Title         string
		EventName     string
		EventYear     int
		RecipientName string
		IssuedAt      time.Time
		RevokedAt     *time.Time
	}](ctx, `SELECT certificate_no AS number, kind, title, event_name, event_year, recipient_name, issued_at, revoked_at
		FROM certificates WHERE certificate_no = ?`, number)
	if err != nil {
		return CertificateVerification{}, err
	}
	status := "gecerli"
	if row.RevokedAt != nil {
		status = "iptal"
	}
	return CertificateVerification{Number: row.Number, Status: status, KindLabel: certificateKindLabels[row.Kind],
		Title: row.Title, EventName: row.EventName, EventYear: row.EventYear, RecipientName: maskName(row.RecipientName),
		IssuedAt: row.IssuedAt, RevokedAt: row.RevokedAt}, nil
}

type MyCertificateView struct {
	ID          int64      `json:"id"`
	Number      string     `json:"number"`
	Kind        string     `json:"kind"`
	KindLabel   string     `json:"kind_label"`
	Title       string     `json:"title"`
	EventName   string     `json:"event_name"`
	EventYear   int        `json:"event_year"`
	Achievement string     `json:"achievement"`
	IssuedAt    time.Time  `json:"issued_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

func (Sertifika) Mine(ctx context.Context) ([]MyCertificateView, error) {
	user, err := currentActiveUser(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select[MyCertificateView](ctx, `SELECT id, certificate_no AS number, kind, title, event_name, event_year,
		achievement, issued_at, revoked_at FROM certificates WHERE recipient_user_id = ? ORDER BY issued_at DESC, id DESC`, user.ID)
	for i := range rows {
		rows[i].KindLabel = certificateKindLabels[rows[i].Kind]
	}
	return append([]MyCertificateView{}, rows...), err
}

// OwnPDF belgeyi yalnız sahibine üretir; başkasının veya iptal edilmiş belgenin
// kimliği bilinse bile bulunamadı döner.
func (Sertifika) OwnPDF(ctx context.Context, certificateID int64) (string, []byte, error) {
	user, err := currentActiveUser(ctx)
	if err != nil {
		return "", nil, err
	}
	row, err := db.SelectOne[struct {
		Number        string
		Kind          string
		Title         string
		Body          string
		Achievement   string
		RecipientName string
		EventName     string
		EventYear     int
		SignerName    string
		SignerTitle   string
		IssuedAt      time.Time
	}](ctx, `SELECT certificate_no AS number, kind, title, body, achievement, recipient_name, event_name, event_year,
		signer_name, signer_title, issued_at FROM certificates
		WHERE id = ? AND recipient_user_id = ? AND revoked_at IS NULL`, certificateID, user.ID)
	if err != nil {
		return "", nil, err
	}
	verify := strings.TrimRight(config.From(ctx).App.URL, "/") + "/sertifika-dogrula/" + row.Number
	pdf, err := RenderCertificatePDF(CertificateDocument{Number: row.Number, KindLabel: certificateKindLabels[row.Kind],
		Title: row.Title, RecipientName: row.RecipientName, Body: row.Body, Achievement: row.Achievement,
		EventName: row.EventName, EventYear: row.EventYear, SignerName: row.SignerName, SignerTitle: row.SignerTitle,
		IssuedAt: row.IssuedAt, VerifyURL: verify})
	return "sertifika-" + row.Number + ".pdf", pdf, err
}
