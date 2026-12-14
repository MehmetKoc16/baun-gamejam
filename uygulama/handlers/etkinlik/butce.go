package etkinlik

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/services"
)

func exportResponse(out services.DisaAktarim) *web.Response {
	return web.Attachment(out.DosyaAdi, bytes.NewReader(out.Icerik)).
		WithHeader("Content-Type", out.ContentType).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}

func pathID(r *web.Request, name string) (int64, bool) {
	id, err := r.PathInt(name)
	return id, err == nil && id > 0
}

func optionalID(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0" {
		return 0, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, &services.EventInputError{Field: "id", Message: "Geçersiz seçim."}
	}
	return id, nil
}

type RequireFinance struct{}

func (RequireFinance) Handle(r *web.Request, next web.Next) *web.Response {
	if err := services.From(r).Butce.Authorize(r, eventID(r)); err != nil {
		return payoutError(err)
	}
	return next(r)
}

func BudgetIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Butce.Page(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Butce", inertia.Props{"page": page})
}

type sponsorForm struct {
	Name              string      `json:"name"`
	Level             string      `json:"level"`
	Category          string      `json:"category"`
	SupportType       string      `json:"support_type"`
	InKindDescription string      `json:"in_kind_description"`
	WebsiteURL        string      `json:"website_url"`
	ContactName       string      `json:"contact_name"`
	ContactEmail      string      `json:"contact_email"`
	ContactPhone      string      `json:"contact_phone"`
	IsPublic          bool        `json:"is_public"`
	RemoveLogo        bool        `json:"remove_logo"`
	Logo              *web.Upload `json:"logo"`
}

func saveSponsor(r *web.Request, sponsorID int64) *web.Response {
	form, err := r.Bind[sponsorForm]()
	if err != nil {
		return payoutError(err)
	}
	if _, err := services.From(r).Butce.SaveSponsor(r, eventID(r), sponsorID, services.SponsorInput{
		Name: form.Name, Level: form.Level, Category: form.Category, SupportType: form.SupportType,
		InKindDescription: form.InKindDescription, WebsiteURL: form.WebsiteURL, ContactName: form.ContactName,
		ContactEmail: form.ContactEmail, ContactPhone: form.ContactPhone, IsPublic: form.IsPublic,
		Logo: form.Logo, RemoveLogo: form.RemoveLogo,
	}, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "butce", "Sponsor kaydedildi.")
}

func SponsorStore(r *web.Request) *web.Response { return saveSponsor(r, 0) }

func SponsorUpdate(r *web.Request) *web.Response {
	id, ok := pathID(r, "sponsor")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return saveSponsor(r, id)
}

type budgetLineForm struct {
	Kind          string `json:"kind"`
	Category      string `json:"category"`
	Title         string `json:"title"`
	PlannedAmount string `json:"planned_amount"`
	Currency      string `json:"currency"`
}

func saveBudgetLine(r *web.Request, lineID int64) *web.Response {
	form, err := r.Bind[budgetLineForm]()
	if err != nil {
		return payoutError(err)
	}
	if _, err := services.From(r).Butce.SaveBudgetLine(r, eventID(r), lineID, services.BudgetLineInput(form), services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "butce", "Bütçe kalemi kaydedildi.")
}

func BudgetLineStore(r *web.Request) *web.Response { return saveBudgetLine(r, 0) }

func BudgetLineUpdate(r *web.Request) *web.Response {
	id, ok := pathID(r, "line")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return saveBudgetLine(r, id)
}

type financeEntryForm struct {
	BudgetLineID string      `json:"budget_line_id"`
	SponsorID    string      `json:"sponsor_id"`
	Amount       string      `json:"amount"`
	OccurredOn   string      `json:"occurred_on"`
	Description  string      `json:"description"`
	Receipt      *web.Upload `json:"receipt"`
}

func FinanceEntryStore(r *web.Request) *web.Response {
	form, err := r.Bind[financeEntryForm]()
	if err != nil {
		return payoutError(err)
	}
	lineID, err := optionalID(form.BudgetLineID)
	if err != nil || lineID == 0 {
		return web.Invalid("budget_line_id", "Bütçe kalemini seçin.")
	}
	sponsorID, err := optionalID(form.SponsorID)
	if err != nil {
		return web.Invalid("sponsor_id", "Geçersiz sponsor seçimi.")
	}
	if _, err := services.From(r).Butce.CreateEntry(r, eventID(r), services.FinanceEntryInput{
		BudgetLineID: lineID, SponsorID: sponsorID, Amount: form.Amount, OccurredOn: form.OccurredOn,
		Description: form.Description, Receipt: form.Receipt,
	}, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "butce", "Gelir/gider kaydı eklendi.")
}

type financeCorrectionForm struct {
	AmountDelta string `json:"amount_delta"`
	Reason      string `json:"reason"`
}

func FinanceCorrectionStore(r *web.Request) *web.Response {
	id, ok := pathID(r, "entry")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[financeCorrectionForm]()
	if err != nil {
		return payoutError(err)
	}
	if err := services.From(r).Butce.AddCorrection(r, eventID(r), id, form.AmountDelta, form.Reason, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "butce", "Düzeltme kaydı eklendi.")
}

func FinanceReceiptStore(r *web.Request) *web.Response {
	id, ok := pathID(r, "entry")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[struct {
		Receipt *web.Upload `json:"receipt"`
	}]()
	if err != nil {
		return payoutError(err)
	}
	if err := services.From(r).Butce.AddReceipt(r, eventID(r), id, form.Receipt, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "butce", "Makbuz eklendi.")
}

func FinanceReceiptShow(r *web.Request) *web.Response {
	id, ok := pathID(r, "receipt")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, filename, mime, err := services.From(r).Butce.Receipt(r, eventID(r), id, services.Istekten(r))
	if err != nil {
		return payoutError(err)
	}
	return web.DiskDownload(storage.From(r), key, filename).
		WithHeader("Content-Type", mime).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox").
		WithHeader("Cache-Control", "no-store")
}

func BudgetExport(r *web.Request) *web.Response {
	out, err := services.From(r).Butce.Export(r, eventID(r), r.URL.Query().Get("bicim"), services.Istekten(r))
	if err != nil {
		return payoutError(err)
	}
	return exportResponse(out)
}

func imageResponse(r *web.Request, key string, cacheable bool) *web.Response {
	data, err := storage.From(r).Get(r, key)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	cache := "private, no-store"
	if cacheable {
		cache = "public, max-age=300"
	}
	return (&web.Response{Status: http.StatusOK, Header: http.Header{"Content-Type": {"image/jpeg"}}, Body: data}).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox").
		WithHeader("Content-Disposition", "inline").
		WithHeader("Cache-Control", cache)
}

func PublicSponsorLogo(r *web.Request) *web.Response {
	id, ok := pathID(r, "sponsor")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	key, cacheable, err := services.From(r).Butce.SponsorLogo(r, r.PathValue("slug"), id)
	if err != nil {
		return respondError(err)
	}
	return imageResponse(r, key, cacheable)
}
