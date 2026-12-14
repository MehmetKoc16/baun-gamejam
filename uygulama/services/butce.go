package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

type Butce struct{}

var (
	moneyAmountPattern = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,2})?$`)
	moneyDeltaPattern  = regexp.MustCompile(`^-?[0-9]{1,12}(\.[0-9]{1,2})?$`)
)

const financeUsersSetting = "mali_yetkili_kullanicilar"

func hasFinanceAccess(ctx context.Context, user *models.User, eventID int64) (bool, error) {
	organizer, err := models.IsEventOrganizer(ctx, user, eventID)
	if err != nil || !organizer {
		return false, err
	}
	return db.SelectOne[bool](ctx, `SELECT COALESCE(
  (SELECT value @> jsonb_build_array(?::bigint) FROM event_settings WHERE event_id = ? AND setting_key = ?),
  (SELECT user_id = ? FROM event_memberships WHERE event_id = ? AND role = 'organizer' ORDER BY id LIMIT 1),
  false)`, user.ID, eventID, financeUsersSetting, user.ID, eventID)
}

func (Butce) CanAccess(ctx context.Context, eventID int64) (bool, error) {
	return hasFinanceAccess(ctx, models.CurrentUser(ctx), eventID)
}

func (Butce) Authorize(ctx context.Context, eventID int64) error {
	_, err := requireFinanceAccess(ctx, eventID)
	return err
}

func requireFinanceAccess(ctx context.Context, eventID int64) (models.User, error) {
	user := models.CurrentUser(ctx)
	allowed, err := hasFinanceAccess(ctx, user, eventID)
	if err != nil {
		return models.User{}, err
	}
	if !allowed {
		return models.User{}, auth.DenyAsNotFound()
	}
	return *user, nil
}
func lockOrganizerWriteEvent(tx context.Context, eventID int64) (models.Event, models.User, error) {
	event, actor, err := lockEventForOrganizer(tx, eventID)
	if err == nil && event.Status == models.EventArchived {
		return event, actor, eventInput("status", "Arşivlenmiş etkinlik değiştirilemez.")
	}
	return event, actor, err
}

func lockFinanceEvent(tx context.Context, eventID int64) (models.Event, models.User, error) {
	event, err := lockEvent(tx, eventID)
	if err != nil {
		return event, models.User{}, err
	}
	actor, err := requireFinanceAccess(tx, eventID)
	if err != nil {
		return event, actor, err
	}
	if event.Status == models.EventArchived {
		return event, actor, eventInput("status", "Arşivlenmiş etkinlik değiştirilemez.")
	}
	return event, actor, nil
}

// normalizeMoney tutarı virgül veya noktayla girilmiş ondalık metinden doğrular; kayan noktaya
// çevrilmez, PostgreSQL numeric olarak saklanır.
func normalizeMoney(raw string, allowNegative bool) (string, bool) {
	s := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	pattern := moneyAmountPattern
	if allowNegative {
		pattern = moneyDeltaPattern
	}
	return s, pattern.MatchString(s)
}

func normalizeCurrency(raw string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if c == "" {
		c = "TRY"
	}
	if !currencyPattern.MatchString(c) {
		return "", eventInput("currency", "Üç harfli para birimi kodu girin.")
	}
	return c, nil
}

func cleanText(field, raw string, maxLen int, required bool, label string) (string, error) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\x00", ""))
	if required && s == "" {
		return "", eventInput(field, label+" boş olamaz.")
	}
	if len([]rune(s)) > maxLen {
		return "", eventInput(field, fmt.Sprintf("%s en fazla %d karakter olabilir.", label, maxLen))
	}
	return s, nil
}

type SponsorInput struct {
	Name              string
	Level             string
	Category          string
	SupportType       string
	InKindDescription string
	WebsiteURL        string
	ContactName       string
	ContactEmail      string
	ContactPhone      string
	IsPublic          bool
	Logo              *web.Upload
	RemoveLogo        bool
}

type SponsorView struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Level             string `json:"level"`
	Category          string `json:"category"`
	SupportType       string `json:"support_type"`
	InKindDescription string `json:"in_kind_description"`
	WebsiteURL        string `json:"website_url"`
	ContactName       string `json:"contact_name"`
	ContactEmail      string `json:"contact_email"`
	ContactPhone      string `json:"contact_phone"`
	HasLogo           bool   `json:"has_logo"`
	IsPublic          bool   `json:"is_public"`
	IncomeTotals      string `json:"income_totals"`
}

type PublicSponsorView struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Level       string `json:"level"`
	Category    string `json:"category"`
	SupportType string `json:"support_type"`
	WebsiteURL  string `json:"website_url"`
	HasLogo     bool   `json:"has_logo"`
}

type BudgetLineInput struct {
	Kind          string
	Category      string
	Title         string
	PlannedAmount string
	Currency      string
}

type BudgetLineSummary struct {
	ID         int64  `json:"id"`
	Kind       string `json:"kind"`
	Category   string `json:"category"`
	Title      string `json:"title"`
	Currency   string `json:"currency"`
	Planned    string `json:"planned"`
	Actual     string `json:"actual"`
	Variance   string `json:"variance"`
	EntryCount int    `json:"entry_count"`
}

type BudgetTotals struct {
	Currency          string `json:"currency"`
	PlannedIncome     string `json:"planned_income"`
	ActualIncome      string `json:"actual_income"`
	PlannedExpense    string `json:"planned_expense"`
	ActualExpense     string `json:"actual_expense"`
	PlannedInstructor string `json:"planned_instructor"`
	InstructorCost    string `json:"instructor_cost"`
	Balance           string `json:"balance"`
}

type BudgetSummary struct {
	Lines  []BudgetLineSummary `json:"lines"`
	Totals []BudgetTotals      `json:"totals"`
}

type FinanceCorrectionView struct {
	ID          int64     `json:"id"`
	AmountDelta string    `json:"amount_delta"`
	Reason      string    `json:"reason"`
	ActorName   string    `json:"actor_name"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type FinanceReceiptView struct {
	ID               int64     `json:"id"`
	OriginalFilename string    `json:"original_filename"`
	UploadedAt       time.Time `json:"uploaded_at"`
}

type FinanceEntryView struct {
	ID           int64                            `json:"id"`
	Kind         string                           `json:"kind"`
	LineID       int64                            `json:"line_id"`
	LineTitle    string                           `json:"line_title"`
	Category     string                           `json:"category"`
	SponsorID    *int64                           `json:"sponsor_id"`
	SponsorName  *string                          `json:"sponsor_name"`
	Amount       string                           `json:"amount"`
	NetAmount    string                           `json:"net_amount"`
	Currency     string                           `json:"currency"`
	OccurredOn   string                           `json:"occurred_on"`
	Description  string                           `json:"description"`
	RecorderName string                           `json:"recorder_name"`
	RecordedAt   time.Time                        `json:"recorded_at"`
	Corrections  db.JSON[[]FinanceCorrectionView] `json:"corrections"`
	Receipts     db.JSON[[]FinanceReceiptView]    `json:"receipts"`
}

type BudgetPage struct {
	Event        EventSummary       `json:"event"`
	Sponsors     []SponsorView      `json:"sponsors"`
	Summary      BudgetSummary      `json:"summary"`
	Entries      []FinanceEntryView `json:"entries"`
	Levels       []string           `json:"levels"`
	SupportTypes []string           `json:"support_types"`
	Categories   []string           `json:"categories"`
	ReadOnly     bool               `json:"read_only"`
}

func validateSponsor(in *SponsorInput) error {
	var err error
	if in.Name, err = cleanText("name", in.Name, 150, true, "Sponsor adı"); err != nil {
		return err
	}
	if !slices.Contains(models.SponsorLevels, in.Level) {
		return eventInput("level", "Geçerli bir sponsorluk düzeyi seçin.")
	}
	if !slices.Contains(models.SponsorSupportTypes, in.SupportType) {
		return eventInput("support_type", "Destek türü nakdi, ayni veya karma olmalıdır.")
	}
	if in.Category, err = cleanText("category", in.Category, 80, false, "Kategori"); err != nil {
		return err
	}
	if in.InKindDescription, err = cleanText("in_kind_description", in.InKindDescription, 500, false, "Ayni destek açıklaması"); err != nil {
		return err
	}
	if in.ContactName, err = cleanText("contact_name", in.ContactName, 150, false, "İletişim kişisi"); err != nil {
		return err
	}
	in.ContactEmail = strings.ToLower(strings.TrimSpace(in.ContactEmail))
	if in.ContactEmail != "" && (len(in.ContactEmail) > 254 || !strings.Contains(in.ContactEmail, "@") || strings.ContainsAny(in.ContactEmail, " \t\r\n<>\"")) {
		return eventInput("contact_email", "Geçerli bir iletişim e-postası girin.")
	}
	if in.ContactPhone, err = cleanText("contact_phone", in.ContactPhone, 40, false, "İletişim telefonu"); err != nil {
		return err
	}
	in.WebsiteURL = strings.TrimSpace(in.WebsiteURL)
	if in.WebsiteURL != "" {
		parsed, perr := url.Parse(in.WebsiteURL)
		if perr != nil || parsed.Scheme != "https" || parsed.Host == "" || len(in.WebsiteURL) > 500 ||
			strings.ContainsAny(in.WebsiteURL, " \t\r\n") {
			return eventInput("website_url", "Web adresi https:// ile başlayan geçerli bir bağlantı olmalıdır.")
		}
	}
	return nil
}

func (Butce) SaveSponsor(ctx context.Context, eventID, sponsorID int64, in SponsorInput, info IstekBilgisi) (int64, error) {
	if _, err := requireFinanceAccess(ctx, eventID); err != nil {
		return 0, err
	}
	if err := validateSponsor(&in); err != nil {
		return 0, err
	}
	var logo storedBrandImage
	if in.Logo != nil {
		img, err := storeBrandImage(ctx, eventID, "sponsor", in.Logo)
		if err != nil {
			var invalid *EventInputError
			if errors.As(err, &invalid) {
				return 0, eventInput("logo", invalid.Message)
			}
			return 0, err
		}
		logo = img
	}
	id, err := db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockFinanceEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		now := date.Now(tx)
		var logoID *int64
		if sponsorID != 0 {
			current, err := db.SelectOne[struct{ LogoFileID *int64 }](tx, `SELECT logo_file_id FROM sponsors
				WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, sponsorID)
			if err != nil {
				return 0, err
			}
			if !in.RemoveLogo {
				logoID = current.LogoFileID
			}
		}
		if logo.Key != "" {
			fid, err := insertPublicImageFile(tx, eventID, actor.ID, logo)
			if err != nil {
				return 0, err
			}
			logoID = &fid
		}
		args := []any{in.Name, in.Level, in.Category, in.SupportType, in.InKindDescription, in.WebsiteURL,
			in.ContactName, in.ContactEmail, in.ContactPhone, logoID, in.IsPublic, now}
		var id int64
		action := "sponsor_eklendi"
		if sponsorID == 0 {
			id, err = db.SelectOne[int64](tx, `INSERT INTO sponsors (name, level, category, support_type, in_kind_description,
				website_url, contact_name, contact_email, contact_phone, logo_file_id, is_public, updated_at,
				event_id, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
				append(args, eventID, actor.ID, now)...)
		} else {
			action = "sponsor_guncellendi"
			id, err = db.SelectOne[int64](tx, `UPDATE sponsors SET name = ?, level = ?, category = ?, support_type = ?,
				in_kind_description = ?, website_url = ?, contact_name = ?, contact_email = ?, contact_phone = ?,
				logo_file_id = ?, is_public = ?, updated_at = ? WHERE event_id = ? AND id = ? RETURNING id`,
				append(args, eventID, sponsorID)...)
		}
		if db.IsUniqueViolation(err) {
			return 0, eventInput("name", "Bu etkinlikte aynı adla bir sponsor zaten var.")
		}
		if err != nil {
			return 0, err
		}
		// Denetimde iletişim bilgisi tutulmaz; yalnız sponsor kimliği ve görünürlük.
		return id, auditScoped(tx, info, &actor.ID, &id, &eventID, action, "sponsor", nil,
			&AuditState{SponsorID: &id, IsPublic: &in.IsPublic})
	})
	if err != nil && logo.Key != "" {
		_ = storage.From(ctx).Delete(ctx, logo.Key)
	}
	return id, err
}

func validateBudgetLine(in *BudgetLineInput, creating bool) error {
	if creating && in.Kind != models.FinanceIncome && in.Kind != models.FinanceExpense {
		return eventInput("kind", "Kalem türü gelir veya gider olmalıdır.")
	}
	if !slices.Contains(models.BudgetCategories, in.Category) {
		return eventInput("category", "Geçerli bir bütçe kategorisi seçin.")
	}
	var err error
	if in.Title, err = cleanText("title", in.Title, 150, true, "Kalem adı"); err != nil {
		return err
	}
	var ok bool
	if in.PlannedAmount, ok = normalizeMoney(in.PlannedAmount, false); !ok {
		return eventInput("planned_amount", "Planlanan tutarı en fazla iki ondalık basamakla, sıfır veya daha büyük girin.")
	}
	if creating && in.Category == "egitmen" && in.Kind != models.FinanceExpense {
		return eventInput("category", "Eğitmen kategorisi yalnız gider kalemlerinde kullanılır.")
	}
	if creating {
		if in.Currency, err = normalizeCurrency(in.Currency); err != nil {
			return err
		}
	}
	return nil
}

func (Butce) SaveBudgetLine(ctx context.Context, eventID, lineID int64, in BudgetLineInput, info IstekBilgisi) (int64, error) {
	if err := validateBudgetLine(&in, lineID == 0); err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockFinanceEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		now := date.Now(tx)
		if lineID == 0 {
			id, err := db.SelectOne[int64](tx, `INSERT INTO budget_lines
				(event_id, kind, category, title, planned_amount, currency, created_by, created_at, updated_at)
				VALUES (?, ?, ?, ?, CAST(? AS numeric), ?, ?, ?, ?) RETURNING id`,
				eventID, in.Kind, in.Category, in.Title, in.PlannedAmount, in.Currency, actor.ID, now, now)
			if db.IsUniqueViolation(err) {
				return 0, eventInput("title", "Aynı türde bu adla bir bütçe kalemi zaten var.")
			}
			if err != nil {
				return 0, err
			}
			return id, auditScoped(tx, info, &actor.ID, &id, &eventID, "butce_kalemi_eklendi", "budget_line", nil,
				&AuditState{BudgetLineID: &id, FinanceKind: in.Kind, Category: in.Category, Amount: in.PlannedAmount, Currency: in.Currency})
		}
		before, err := db.SelectOne[struct {
			Kind     string
			Planned  string
			Currency string
		}](tx, `SELECT kind, planned_amount::text AS planned, currency FROM budget_lines WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, lineID)
		if err != nil {
			return 0, err
		}
		if in.Category == "egitmen" {
			if before.Kind != models.FinanceExpense {
				return 0, eventInput("category", "Eğitmen kategorisi yalnız gider kalemlerinde kullanılır.")
			}
			exists, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM finance_entries WHERE event_id = ? AND budget_line_id = ?)`, eventID, lineID)
			if err != nil {
				return 0, err
			}
			if exists {
				return 0, eventInput("category", "Manuel gider kaydı olan kalem eğitmen kategorisine taşınamaz.")
			}
		}
		_, err = db.Exec(tx, `UPDATE budget_lines SET category = ?, title = ?, planned_amount = CAST(? AS numeric), updated_at = ?
			WHERE event_id = ? AND id = ?`, in.Category, in.Title, in.PlannedAmount, now, eventID, lineID)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("title", "Aynı türde bu adla bir bütçe kalemi zaten var.")
		}
		if err != nil {
			return 0, err
		}
		return lineID, auditScoped(tx, info, &actor.ID, &lineID, &eventID, "butce_kalemi_guncellendi", "budget_line",
			&AuditState{Amount: before.Planned, Currency: before.Currency},
			&AuditState{BudgetLineID: &lineID, Category: in.Category, Amount: in.PlannedAmount, Currency: before.Currency})
	})
}

type FinanceEntryInput struct {
	BudgetLineID int64
	SponsorID    int64
	Amount       string
	OccurredOn   string
	Description  string
	Receipt      *web.Upload
}

type storedReceipt struct {
	Key      string
	Mime     string
	Size     int64
	Sum      [32]byte
	Filename string
}

// storeReceipt makbuzu gizli diskte saklar; uzantı ve dosya imzası birlikte PDF, JPEG veya PNG olmalıdır.
func storeReceipt(ctx context.Context, eventID int64, upload *web.Upload) (storedReceipt, error) {
	if upload.Size <= 0 || upload.Size > models.MaxReceiptBytes {
		return storedReceipt{}, eventInput("receipt", "Makbuz dosyası en fazla 10 MB olabilir.")
	}
	ext := strings.ToLower(filepath.Ext(upload.Name))
	f, err := upload.Open()
	if err != nil {
		return storedReceipt{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, models.MaxReceiptBytes+1))
	if err != nil {
		return storedReceipt{}, err
	}
	if len(data) == 0 || len(data) > models.MaxReceiptBytes {
		return storedReceipt{}, eventInput("receipt", "Makbuz dosyası en fazla 10 MB olabilir.")
	}
	var mime string
	switch {
	case ext == ".pdf":
		if !validReceiptPDF(data) {
			return storedReceipt{}, eventInput("receipt", "PDF yapısı geçersiz veya etkin içerik barındırıyor.")
		}
		mime = "application/pdf"
	case (ext == ".jpg" || ext == ".jpeg") && bytes.HasPrefix(data, jpegMagicHeader):
		mime, ext = "image/jpeg", ".jpg"
	case ext == ".png" && bytes.HasPrefix(data, pngMagicHeader):
		mime = "image/png"
	default:
		return storedReceipt{}, eventInput("receipt", "Makbuz yalnız PDF, JPEG veya PNG olabilir; uzantı ve içerik uyuşmalıdır.")
	}
	if mime != "application/pdf" {
		image, err := gorseliIsle(data)
		if err != nil {
			return storedReceipt{}, eventInput("receipt", "Makbuz görseli bozuk veya çözünürlük sınırını aşıyor.")
		}
		data, mime, ext = image.Tam, "image/jpeg", ".jpg"
		if len(data) > models.MaxReceiptBytes {
			return storedReceipt{}, eventInput("receipt", "İşlenen makbuz dosyası en fazla 10 MB olabilir.")
		}
	}
	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return storedReceipt{}, err
	}
	out := storedReceipt{
		Key:      fmt.Sprintf("makbuzlar/%d/%s%s", eventID, hex.EncodeToString(rnd[:]), ext),
		Mime:     mime,
		Size:     int64(len(data)),
		Sum:      sha256.Sum256(data),
		Filename: sanitizeDownloadFilename(strings.TrimSuffix(upload.Name, filepath.Ext(upload.Name))+ext, "makbuz"+ext),
	}
	if err := storage.From(ctx).Put(ctx, out.Key, data); err != nil {
		return storedReceipt{}, err
	}
	return out, nil
}

var escapedPDFNameByte = regexp.MustCompile(`#[0-9a-fA-F]{2}`)

func validReceiptPDF(data []byte) bool {
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return false
	}
	decoded := escapedPDFNameByte.ReplaceAllFunc(data, func(token []byte) []byte {
		b, _ := hex.DecodeString(string(token[1:]))
		return b
	})
	for _, name := range []string{"/JavaScript", "/JS", "/OpenAction", "/Launch", "/EmbeddedFile"} {
		if bytes.Contains(decoded, []byte(name)) {
			return false
		}
	}
	return true
}

func insertReceipt(tx context.Context, eventID, entryID, actorID int64, r storedReceipt) (int64, error) {
	now := date.Now(tx)
	fileID, err := db.SelectOne[int64](tx, `INSERT INTO files
		(event_id, owner_user_id, storage_key, visibility, mime_type, size_bytes, sha256, created_at)
		VALUES (?, ?, ?, 'private', ?, ?, ?, ?) RETURNING id`, eventID, actorID, r.Key, r.Mime, r.Size, r.Sum[:], now)
	if err != nil {
		return 0, err
	}
	_, err = db.Exec(tx, `INSERT INTO finance_entry_receipts (event_id, entry_id, file_id, original_filename, uploaded_by, uploaded_at)
		VALUES (?, ?, ?, ?, ?, ?)`, eventID, entryID, fileID, r.Filename, actorID, now)
	return fileID, err
}

func (Butce) CreateEntry(ctx context.Context, eventID int64, in FinanceEntryInput, info IstekBilgisi) (int64, error) {
	if _, err := requireFinanceAccess(ctx, eventID); err != nil {
		return 0, err
	}
	amount, ok := normalizeMoney(in.Amount, false)
	if !ok || strings.Trim(strings.ReplaceAll(amount, ".", ""), "0") == "" {
		return 0, eventInput("amount", "Tutarı sıfırdan büyük ve en fazla iki ondalık basamakla girin.")
	}
	occurred, err := time.Parse(time.DateOnly, strings.TrimSpace(in.OccurredOn))
	if err != nil {
		return 0, eventInput("occurred_on", "İşlem tarihini YYYY-AA-GG biçiminde girin.")
	}
	description, err := cleanText("description", in.Description, 500, true, "Açıklama")
	if err != nil {
		return 0, err
	}
	var receipt storedReceipt
	if in.Receipt != nil {
		if receipt, err = storeReceipt(ctx, eventID, in.Receipt); err != nil {
			return 0, err
		}
	}
	id, err := db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		_, actor, err := lockFinanceEvent(tx, eventID)
		if err != nil {
			return 0, err
		}
		line, err := db.SelectOne[struct {
			Kind     string
			Category string
			Currency string
		}](tx, `SELECT kind, category, currency FROM budget_lines WHERE event_id = ? AND id = ? FOR SHARE`, eventID, in.BudgetLineID)
		if db.IsNotFound(err) {
			return 0, eventInput("budget_line_id", "Bu etkinlikte seçilen bütçe kalemi bulunamadı.")
		}
		if err != nil {
			return 0, err
		}
		if line.Category == "egitmen" {
			return 0, eventInput("budget_line_id", "Eğitmen giderleri onaylı hakedişlerden bütçeye otomatik yansır; ayrıca kaydedilmez.")
		}
		var sponsor *int64
		if in.SponsorID != 0 {
			if line.Kind != models.FinanceIncome {
				return 0, eventInput("sponsor_id", "Sponsor yalnız gelir kaydına bağlanabilir.")
			}
			if _, err := db.SelectOne[int64](tx, `SELECT id FROM sponsors WHERE event_id = ? AND id = ? FOR SHARE`, eventID, in.SponsorID); err != nil {
				if db.IsNotFound(err) {
					return 0, eventInput("sponsor_id", "Bu etkinlikte seçilen sponsor bulunamadı.")
				}
				return 0, err
			}
			sponsor = &in.SponsorID
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO finance_entries
			(event_id, budget_line_id, kind, currency, sponsor_id, amount, occurred_on, description, recorded_by, recorded_at)
			VALUES (?, ?, ?, ?, ?, CAST(? AS numeric), ?, ?, ?, ?) RETURNING id`,
			eventID, in.BudgetLineID, line.Kind, line.Currency, sponsor, amount, occurred.Format(time.DateOnly), description,
			actor.ID, date.Now(tx))
		if err != nil {
			return 0, err
		}
		var fileID *int64
		if receipt.Key != "" {
			fid, err := insertReceipt(tx, eventID, id, actor.ID, receipt)
			if err != nil {
				return 0, err
			}
			fileID = &fid
		}
		return id, auditScoped(tx, info, &actor.ID, &id, &eventID, "butce_kaydi_eklendi", "finance_entry", nil,
			&AuditState{FinanceKind: line.Kind, Amount: amount, Currency: line.Currency, BudgetLineID: &in.BudgetLineID,
				SponsorID: sponsor, FileID: fileID})
	})
	if err != nil && receipt.Key != "" {
		_ = storage.From(ctx).Delete(ctx, receipt.Key)
	}
	return id, err
}

// AddCorrection kaydı değiştirmez; gerekçeli fark satırı ekler. Net tutarın negatife düşmemesini
// DB trigger'ı kayıt satırını kilitleyerek denetler.
func (Butce) AddCorrection(ctx context.Context, eventID, entryID int64, rawDelta, reason string, info IstekBilgisi) error {
	delta, ok := normalizeMoney(rawDelta, true)
	if !ok || strings.Trim(strings.ReplaceAll(strings.TrimPrefix(delta, "-"), ".", ""), "0") == "" {
		return eventInput("amount_delta", "Sıfırdan farklı, en fazla iki ondalık basamaklı bir fark girin (azaltmak için eksi).")
	}
	reason, err := cleanText("reason", reason, 500, true, "Düzeltme gerekçesi")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockFinanceEvent(tx, eventID)
		if err != nil {
			return err
		}
		currency, err := db.SelectOne[string](tx, `SELECT currency FROM finance_entries WHERE event_id = ? AND id = ?`, eventID, entryID)
		if err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO finance_entry_corrections
			(event_id, entry_id, currency, amount_delta, reason, recorded_by, recorded_at)
			VALUES (?, ?, ?, CAST(? AS numeric), ?, ?, ?) RETURNING id`, eventID, entryID, currency, delta, reason, actor.ID, date.Now(tx))
		if isSQLState(err, "23514") {
			return eventInput("amount_delta", "Düzeltme sonrası net tutar negatif olamaz.")
		}
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "butce_kaydi_duzeltildi", "finance_entry_correction", nil,
			&AuditState{Amount: delta, Currency: currency, Reason: reason})
	})
}

func (Butce) AddReceipt(ctx context.Context, eventID, entryID int64, upload *web.Upload, info IstekBilgisi) error {
	if _, err := requireFinanceAccess(ctx, eventID); err != nil {
		return err
	}
	if upload == nil {
		return eventInput("receipt", "Makbuz dosyasını seçin.")
	}
	receipt, err := storeReceipt(ctx, eventID, upload)
	if err != nil {
		return err
	}
	err = db.Transaction(ctx, func(tx context.Context) error {
		_, actor, err := lockFinanceEvent(tx, eventID)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM finance_entries WHERE event_id = ? AND id = ?`, eventID, entryID); err != nil {
			return err
		}
		fileID, err := insertReceipt(tx, eventID, entryID, actor.ID, receipt)
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &entryID, &eventID, "makbuz_eklendi", "finance_entry", nil, &AuditState{FileID: &fileID})
	})
	if err != nil {
		_ = storage.From(ctx).Delete(ctx, receipt.Key)
	}
	return err
}

// Receipt makbuzu yalnız etkinliğin organizatörüne verir ve her indirmeyi denetime yazar.
func (Butce) Receipt(ctx context.Context, eventID, receiptID int64, info IstekBilgisi) (key, filename, mime string, err error) {
	actor, err := requireFinanceAccess(ctx, eventID)
	if err != nil {
		return "", "", "", err
	}
	row, err := db.SelectOne[struct {
		FileID           int64
		StorageKey       string
		MimeType         string
		OriginalFilename string
	}](ctx, `SELECT f.id AS file_id, f.storage_key, f.mime_type, r.original_filename FROM finance_entry_receipts r
		JOIN files f ON f.event_id = r.event_id AND f.id = r.file_id AND f.visibility = 'private'
		WHERE r.event_id = ? AND r.id = ?`, eventID, receiptID)
	if err != nil {
		return "", "", "", err
	}
	if err := auditScoped(ctx, info, &actor.ID, &row.FileID, &eventID, "makbuz_indirildi", "file", nil, &AuditState{FileID: &row.FileID}); err != nil {
		return "", "", "", err
	}
	return row.StorageKey, row.OriginalFilename, row.MimeType, nil
}

func loadBudgetSummary(ctx context.Context, eventID int64) (BudgetSummary, error) {
	lines, err := db.Select[BudgetLineSummary](ctx, `SELECT l.id, l.kind, l.category, l.title, l.currency,
		l.planned_amount::text AS planned,
		COALESCE(sum(t.net_amount), 0)::numeric(16,2)::text AS actual,
		(COALESCE(sum(t.net_amount), 0) - l.planned_amount)::numeric(16,2)::text AS variance,
		count(t.entry_id)::int AS entry_count
		FROM budget_lines l
		LEFT JOIN finance_entries e ON e.event_id = l.event_id AND e.budget_line_id = l.id
		LEFT JOIN finance_entry_totals t ON t.entry_id = e.id
		WHERE l.event_id = ? GROUP BY l.id ORDER BY l.kind, l.category, l.title`, eventID)
	if err != nil {
		return BudgetSummary{}, err
	}
	// Eğitmen maliyeti hakediş modülünden okunur: onaylı tutar ile eklemeli düzeltmelerin toplamı.
	totals, err := db.Select[BudgetTotals](ctx, `WITH line AS (
			SELECT l.currency, l.kind, l.category, l.planned_amount,
				COALESCE((SELECT sum(t.net_amount) FROM finance_entries e JOIN finance_entry_totals t ON t.entry_id = e.id
					WHERE e.event_id = l.event_id AND e.budget_line_id = l.id), 0) AS actual
			FROM budget_lines l WHERE l.event_id = ?
		), pay AS (
			SELECT p.currency, sum(p.amount + COALESCE((SELECT sum(a.amount_delta) FROM payout_adjustments a
				WHERE a.event_id = p.event_id AND a.payout_id = p.id), 0)) AS cost
			FROM payouts p WHERE p.event_id = ? AND p.status = 'approved' GROUP BY p.currency
		), cur AS (
			SELECT currency FROM line UNION SELECT currency FROM pay
		), agg AS (
			SELECT c.currency,
				COALESCE((SELECT sum(planned_amount) FROM line WHERE currency = c.currency AND kind = 'gelir'), 0) AS planned_income,
				COALESCE((SELECT sum(actual) FROM line WHERE currency = c.currency AND kind = 'gelir'), 0) AS actual_income,
				COALESCE((SELECT sum(planned_amount) FROM line WHERE currency = c.currency AND kind = 'gider'), 0) AS planned_expense,
				COALESCE((SELECT sum(actual) FROM line WHERE currency = c.currency AND kind = 'gider' AND category <> 'egitmen'), 0) AS actual_expense,
				COALESCE((SELECT sum(planned_amount) FROM line WHERE currency = c.currency AND category = 'egitmen'), 0) AS planned_instructor,
				COALESCE((SELECT cost FROM pay WHERE currency = c.currency), 0) AS instructor_cost
			FROM cur c
		)
		SELECT currency, planned_income::numeric(16,2)::text AS planned_income, actual_income::numeric(16,2)::text AS actual_income,
			planned_expense::numeric(16,2)::text AS planned_expense, actual_expense::numeric(16,2)::text AS actual_expense,
			planned_instructor::numeric(16,2)::text AS planned_instructor, instructor_cost::numeric(16,2)::text AS instructor_cost,
			(actual_income - actual_expense - instructor_cost)::numeric(16,2)::text AS balance
		FROM agg ORDER BY currency`, eventID, eventID)
	return BudgetSummary{Lines: append([]BudgetLineSummary{}, lines...), Totals: append([]BudgetTotals{}, totals...)}, err
}

const financeEntrySelect = `SELECT e.id, e.kind, e.budget_line_id AS line_id, l.title AS line_title, l.category,
	e.sponsor_id, s.name AS sponsor_name, e.amount::text, t.net_amount::numeric(16,2)::text AS net_amount, e.currency,
	e.occurred_on::text AS occurred_on, e.description, u.name AS recorder_name, e.recorded_at,
	COALESCE((SELECT jsonb_agg(jsonb_build_object('id', c.id, 'amount_delta', c.amount_delta::text, 'reason', c.reason,
		'actor_name', cu.name, 'recorded_at', c.recorded_at) ORDER BY c.id)
		FROM finance_entry_corrections c JOIN users cu ON cu.id = c.recorded_by
		WHERE c.event_id = e.event_id AND c.entry_id = e.id), '[]') AS corrections,
	COALESCE((SELECT jsonb_agg(jsonb_build_object('id', r.id, 'original_filename', r.original_filename,
		'uploaded_at', r.uploaded_at) ORDER BY r.id)
		FROM finance_entry_receipts r WHERE r.event_id = e.event_id AND r.entry_id = e.id), '[]') AS receipts
	FROM finance_entries e
	JOIN budget_lines l ON l.event_id = e.event_id AND l.id = e.budget_line_id
	JOIN finance_entry_totals t ON t.entry_id = e.id
	JOIN users u ON u.id = e.recorded_by
	LEFT JOIN sponsors s ON s.event_id = e.event_id AND s.id = e.sponsor_id
	WHERE e.event_id = ?`

func (Butce) Page(ctx context.Context, eventID int64) (BudgetPage, error) {
	if _, err := requireFinanceAccess(ctx, eventID); err != nil {
		return BudgetPage{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return BudgetPage{}, err
	}
	sponsors, err := db.Select[SponsorView](ctx, `SELECT s.id, s.name, s.level, s.category, s.support_type,
		s.in_kind_description, s.website_url, s.contact_name, s.contact_email, s.contact_phone,
		s.logo_file_id IS NOT NULL AS has_logo, s.is_public,
		COALESCE((SELECT string_agg(x.total || ' ' || x.currency, ', ' ORDER BY x.currency) FROM (
			SELECT e.currency, sum(t.net_amount)::numeric(16,2)::text AS total FROM finance_entries e
			JOIN finance_entry_totals t ON t.entry_id = e.id WHERE e.event_id = s.event_id AND e.sponsor_id = s.id
			GROUP BY e.currency) x), '') AS income_totals
		FROM sponsors s WHERE s.event_id = ?
		ORDER BY array_position(ARRAY['ana','altin','gumus','bronz','destekci'], s.level), s.name`, eventID)
	if err != nil {
		return BudgetPage{}, err
	}
	summary, err := loadBudgetSummary(ctx, eventID)
	if err != nil {
		return BudgetPage{}, err
	}
	entries, err := db.Select[FinanceEntryView](ctx, financeEntrySelect+` ORDER BY e.occurred_on DESC, e.id DESC`, eventID)
	if err != nil {
		return BudgetPage{}, err
	}
	return BudgetPage{
		Event: event, Sponsors: append([]SponsorView{}, sponsors...), Summary: summary,
		Entries: append([]FinanceEntryView{}, entries...), Levels: models.SponsorLevels,
		SupportTypes: models.SponsorSupportTypes, Categories: models.BudgetCategories,
		ReadOnly: event.Status == models.EventArchived,
	}, nil
}

// Export bütçe raporunu dışa aktarır. Sponsor iletişim bilgileri ve makbuzlar rapora girmez.
func (Butce) Export(ctx context.Context, eventID int64, bicim string, info IstekBilgisi) (DisaAktarim, error) {
	actor, err := requireFinanceAccess(ctx, eventID)
	if err != nil {
		return DisaAktarim{}, err
	}
	if err := gecerliBicim(bicim); err != nil {
		return DisaAktarim{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return DisaAktarim{}, err
	}
	summary, err := loadBudgetSummary(ctx, eventID)
	if err != nil {
		return DisaAktarim{}, err
	}
	entries, err := db.Select[FinanceEntryView](ctx, financeEntrySelect+` ORDER BY e.occurred_on, e.id`, eventID)
	if err != nil {
		return DisaAktarim{}, err
	}
	now := date.Now(ctx)
	totals := RaporTablosu{Baslik: "Bütçe özeti",
		Basliklar: []string{"Para birimi", "Planlanan gelir", "Gerçekleşen gelir", "Planlanan gider", "Gerçekleşen gider", "Eğitmen hakedişi", "Bakiye"},
		Sayisal:   []bool{false, true, true, true, true, true, true}}
	for _, t := range summary.Totals {
		totals.Satirlar = append(totals.Satirlar, []string{t.Currency, t.PlannedIncome, t.ActualIncome, t.PlannedExpense,
			t.ActualExpense, t.InstructorCost, t.Balance})
	}
	lines := RaporTablosu{Baslik: "Bütçe kalemleri",
		Basliklar: []string{"Tür", "Kategori", "Kalem", "Para birimi", "Planlanan", "Gerçekleşen", "Fark", "Kayıt sayısı"},
		Sayisal:   []bool{false, false, false, false, true, true, true, true}}
	for _, l := range summary.Lines {
		lines.Satirlar = append(lines.Satirlar, []string{l.Kind, l.Category, l.Title, l.Currency, l.Planned, l.Actual,
			l.Variance, strconv.Itoa(l.EntryCount)})
	}
	rows := RaporTablosu{Baslik: "Gelir ve gider kayıtları",
		Basliklar: []string{"Tarih", "Tür", "Kalem", "Sponsor", "Açıklama", "Tutar", "Net tutar", "Para birimi", "Düzeltme sayısı"},
		Sayisal:   []bool{false, false, false, false, false, true, true, false, true}}
	for _, e := range entries {
		sponsor := ""
		if e.SponsorName != nil {
			sponsor = *e.SponsorName
		}
		rows.Satirlar = append(rows.Satirlar, []string{e.OccurredOn, e.Kind, e.LineTitle, sponsor, e.Description,
			e.Amount, e.NetAmount, e.Currency, strconv.Itoa(len(e.Corrections.V))})
	}
	report := Rapor{Baslik: "Bütçe raporu — " + event.Name, Alt: fmt.Sprintf("%d · üretim %s", event.EventYear, now.UTC().Format("2006-01-02 15:04 UTC")),
		Uretim: now, Tablolar: []RaporTablosu{totals, lines, rows}}
	out, err := raporuYaz(report, bicim, "butce-"+event.Slug)
	if err != nil {
		return DisaAktarim{}, err
	}
	count := len(entries)
	return out, auditScoped(ctx, info, &actor.ID, &eventID, &eventID, "butce_disa_aktarildi", "event", nil,
		&AuditState{ExportFormat: bicim, ExportScope: "butce", ExportCount: &count})
}

// PublicSponsors etkinlik sayfasında yalnız kamuya açık işaretli sponsorların kimliksiz alanlarını döner.
func publicSponsors(ctx context.Context, eventID int64) ([]PublicSponsorView, error) {
	rows, err := db.Select[PublicSponsorView](ctx, `SELECT id, name, level, category, support_type, website_url,
		logo_file_id IS NOT NULL AS has_logo FROM sponsors WHERE event_id = ? AND is_public
		ORDER BY array_position(ARRAY['ana','altin','gumus','bronz','destekci'], level), name`, eventID)
	return append([]PublicSponsorView{}, rows...), err
}

// SponsorLogo kamuya açık sponsorun logosunu yayındaki/arşivdeki herkese açık etkinlik için,
// diğer durumlarda yalnız organizatöre verir.
func (Butce) SponsorLogo(ctx context.Context, slug string, sponsorID int64) (string, bool, error) {
	row, err := db.SelectOne[struct {
		EventID    int64
		Status     string
		Visibility string
		IsPublic   bool
		StorageKey string
	}](ctx, `SELECT e.id AS event_id, e.status, e.visibility, s.is_public, f.storage_key FROM sponsors s
		JOIN events e ON e.id = s.event_id
		JOIN files f ON f.event_id = s.event_id AND f.id = s.logo_file_id AND f.visibility = 'public'
		WHERE e.slug = ? AND s.id = ?`, slug, sponsorID)
	if err != nil {
		return "", false, err
	}
	public := row.IsPublic && row.Visibility == models.EventPublic &&
		(row.Status == models.EventPublished || row.Status == models.EventArchived)
	if public {
		return row.StorageKey, true, nil
	}
	ok, err := models.IsEventOrganizer(ctx, models.CurrentUser(ctx), row.EventID)
	if err != nil {
		return "", false, err
	}
	if !ok {
		return "", false, sql.ErrNoRows
	}
	return row.StorageKey, false, nil
}
