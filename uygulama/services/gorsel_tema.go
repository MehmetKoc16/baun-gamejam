package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

type GorselTema struct{}

type VisualThemeView struct {
	ID              int64     `json:"id"`
	VersionNo       int       `json:"version_no"`
	PrimaryColor    string    `json:"primary_color"`
	AccentColor     string    `json:"accent_color"`
	BackgroundColor string    `json:"background_color"`
	TextColor       string    `json:"text_color"`
	FontFamily      string    `json:"font_family"`
	Layout          string    `json:"layout"`
	HasLogo         bool      `json:"has_logo"`
	HasCover        bool      `json:"has_cover"`
	HasBackground   bool      `json:"has_background"`
	CreatedAt       time.Time `json:"created_at"`
}

type VisualThemeInput struct {
	PrimaryColor    string
	AccentColor     string
	BackgroundColor string
	TextColor       string
	FontFamily      string
	Layout          string
	Logo            *web.Upload
	Cover           *web.Upload
	Background      *web.Upload
	Remove          []string
}

type VisualThemePage struct {
	Event         EventSummary      `json:"event"`
	Versions      []VisualThemeView `json:"versions"`
	ArchivedTheme *int              `json:"archived_theme_version"`
	Fonts         []string          `json:"fonts"`
	Layouts       []string          `json:"layouts"`
}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

const visualThemeColumns = `SELECT id, version_no, primary_color, accent_color, background_color, text_color,
	font_family, layout, logo_file_id IS NOT NULL AS has_logo, cover_file_id IS NOT NULL AS has_cover,
	background_file_id IS NOT NULL AS has_background, created_at FROM event_visual_themes`

func themeImageColumn(kind string) (string, bool) {
	switch kind {
	case "logo":
		return "logo_file_id", true
	case "kapak":
		return "cover_file_id", true
	case "arka_plan":
		return "background_file_id", true
	}
	return "", false
}

func activeVisualTheme(ctx context.Context, eventID int64) (*VisualThemeView, error) {
	theme, err := db.SelectOne[VisualThemeView](ctx, visualThemeColumns+` WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, eventID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &theme, nil
}

func (GorselTema) Page(ctx context.Context, eventID int64) (VisualThemePage, error) {
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return VisualThemePage{}, err
	}
	versions, err := db.Select[VisualThemeView](ctx, visualThemeColumns+` WHERE event_id = ? ORDER BY version_no DESC`, eventID)
	if err != nil {
		return VisualThemePage{}, err
	}
	archived, err := db.SelectOne[*int](ctx, `SELECT t.version_no FROM event_archives a
		JOIN event_visual_themes t ON t.event_id = a.event_id AND t.id = a.visual_theme_id WHERE a.event_id = ?`, eventID)
	if err != nil && !db.IsNotFound(err) {
		return VisualThemePage{}, err
	}
	return VisualThemePage{
		Event:         EventSummary{ID: event.ID, Slug: event.Slug, Name: event.Name, EventYear: event.EventYear, Status: event.Status},
		Versions:      append([]VisualThemeView{}, versions...),
		ArchivedTheme: archived,
		Fonts:         models.ThemeFonts,
		Layouts:       models.ThemeLayouts,
	}, nil
}

// relativeLuminance WCAG 2.1 bağıl parlaklığını hesaplar.
func relativeLuminance(hex string) float64 {
	channel := func(s string) float64 {
		v, _ := strconv.ParseUint(s, 16, 8)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(hex[1:3]) + 0.7152*channel(hex[3:5]) + 0.0722*channel(hex[5:7])
}

func contrastRatio(a, b string) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func validateVisualTheme(in *VisualThemeInput) error {
	colors := []struct {
		field string
		value *string
	}{{"primary_color", &in.PrimaryColor}, {"accent_color", &in.AccentColor},
		{"background_color", &in.BackgroundColor}, {"text_color", &in.TextColor}}
	for _, c := range colors {
		*c.value = strings.ToLower(strings.TrimSpace(*c.value))
		if !hexColor.MatchString(*c.value) {
			return eventInput(c.field, "Renkleri #rrggbb biçiminde girin.")
		}
	}
	// Erişilebilirlik: metin/zemin WCAG AA (4.5:1), vurgu renkleri zemin üzerinde 3:1 olmalıdır.
	if contrastRatio(in.TextColor, in.BackgroundColor) < 4.5 {
		return eventInput("text_color", "Metin rengi ile zemin arasındaki karşıtlık en az 4.5:1 olmalıdır.")
	}
	if contrastRatio(in.PrimaryColor, in.BackgroundColor) < 3 {
		return eventInput("primary_color", "Ana renk zemin üzerinde en az 3:1 karşıtlık sağlamalıdır.")
	}
	if !slices.Contains(models.ThemeFonts, in.FontFamily) {
		return eventInput("font_family", "Geçerli bir yazı tipi seçin.")
	}
	if !slices.Contains(models.ThemeLayouts, in.Layout) {
		return eventInput("layout", "Geçerli bir ana sayfa düzeni seçin.")
	}
	for _, kind := range in.Remove {
		if !slices.Contains(models.ThemeImageSet, kind) {
			return eventInput("remove", "Kaldırılacak görsel türü geçersiz.")
		}
	}
	return nil
}

type storedBrandImage struct {
	Key  string
	Size int64
	Sum  [32]byte
}

// storeBrandImage logo/kapak gibi kamuya açık görselleri medya hattıyla yeniden kodlar:
// EXIF ve gömülü içerik taşınmaz, yalnız JPEG/PNG piksel verisi kabul edilir.
func storeBrandImage(ctx context.Context, eventID int64, folder string, upload *web.Upload) (storedBrandImage, error) {
	if upload.Size <= 0 || upload.Size > models.MaxBrandImageBytes {
		return storedBrandImage{}, eventInput("file", "Görsel dosyası en fazla 8 MB olabilir.")
	}
	birak, err := agirDosyaBaslat(ctx, "file")
	if err != nil {
		return storedBrandImage{}, err
	}
	defer birak()
	f, err := upload.Open()
	if err != nil {
		return storedBrandImage{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, models.MaxBrandImageBytes+1))
	if err != nil {
		return storedBrandImage{}, err
	}
	if len(data) == 0 || len(data) > models.MaxBrandImageBytes {
		return storedBrandImage{}, eventInput("file", "Görsel dosyası en fazla 8 MB olabilir.")
	}
	if err := rejectEICAR(data, "file"); err != nil {
		return storedBrandImage{}, err
	}
	processed, err := gorseliIsle(data)
	if err != nil {
		return storedBrandImage{}, err
	}
	var rnd [24]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return storedBrandImage{}, err
	}
	out := storedBrandImage{
		Key:  fmt.Sprintf("%s/%d/%s.jpg", folder, eventID, hex.EncodeToString(rnd[:])),
		Size: int64(len(processed.Tam)),
		Sum:  sha256.Sum256(processed.Tam),
	}
	if err := storage.From(ctx).Put(ctx, out.Key, processed.Tam); err != nil {
		return storedBrandImage{}, err
	}
	return out, nil
}

func insertPublicImageFile(tx context.Context, eventID, ownerID int64, img storedBrandImage, field string) (int64, error) {
	return insertFile(tx, fileRow{
		EventID:     eventID,
		OwnerUserID: &ownerID,
		QuotaScope:  quotaScopeEvent,
		StorageKey:  img.Key,
		Visibility:  "public",
		MimeType:    "image/jpeg",
		SizeBytes:   img.Size,
		SHA256:      img.Sum[:],
	}, field)
}

func (GorselTema) Save(ctx context.Context, eventID int64, in VisualThemeInput, info IstekBilgisi) (int, error) {
	if _, err := (Etkinlik{}).Find(ctx, eventID); err != nil {
		return 0, err
	}
	if err := validateVisualTheme(&in); err != nil {
		return 0, err
	}
	uploads := map[string]*web.Upload{"logo": in.Logo, "kapak": in.Cover, "arka_plan": in.Background}
	stored := map[string]storedBrandImage{}
	cleanup := func() {
		for _, img := range stored {
			_ = storage.From(ctx).Delete(ctx, img.Key)
		}
	}
	for kind, upload := range uploads {
		if upload == nil {
			continue
		}
		img, err := storeBrandImage(ctx, eventID, "tema", upload)
		if err != nil {
			cleanup()
			var invalid *EventInputError
			if errors.As(err, &invalid) {
				return 0, eventInput(kind, invalid.Message)
			}
			return 0, err
		}
		stored[kind] = img
	}
	var version int
	err := writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		actor := models.CurrentUser(tx)
		files := map[string]*int64{}
		previous, err := db.SelectOne[struct {
			VersionNo        int
			LogoFileID       *int64
			CoverFileID      *int64
			BackgroundFileID *int64
		}](tx, `SELECT version_no, logo_file_id, cover_file_id, background_file_id FROM event_visual_themes
			WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, eventID)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		version = previous.VersionNo + 1
		files["logo"], files["kapak"], files["arka_plan"] = previous.LogoFileID, previous.CoverFileID, previous.BackgroundFileID
		for _, kind := range in.Remove {
			files[kind] = nil
		}
		for kind, img := range stored {
			id, err := insertPublicImageFile(tx, eventID, actor.ID, img, kind)
			if err != nil {
				return err
			}
			files[kind] = &id
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO event_visual_themes
			(event_id, version_no, primary_color, accent_color, background_color, text_color, font_family, layout,
			 logo_file_id, cover_file_id, background_file_id, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			eventID, version, in.PrimaryColor, in.AccentColor, in.BackgroundColor, in.TextColor, in.FontFamily, in.Layout,
			files["logo"], files["kapak"], files["arka_plan"], actor.ID, date.Now(tx))
		if err != nil {
			return err
		}
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "gorsel_tema_kaydedildi", "event_visual_theme", nil,
			&AuditState{VersionNo: &version})
	})
	if err != nil {
		cleanup()
		return 0, err
	}
	return version, nil
}

// copyVisualTheme kopyalanan etkinliğe kaynağın son tema sürümünün renk, yazı tipi ve düzenini
// yeni etkinliğin ilk sürümü olarak yazar. Görseller kaynağın dosyası olduğu için taşınmaz.
func copyVisualTheme(tx context.Context, sourceID, targetID, actorID int64) error {
	_, err := db.Exec(tx, `INSERT INTO event_visual_themes
		(event_id, version_no, primary_color, accent_color, background_color, text_color, font_family, layout,
		 copied_from_theme_id, created_by, created_at)
		SELECT ?, 1, primary_color, accent_color, background_color, text_color, font_family, layout, id, ?, ?
		FROM event_visual_themes WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`,
		targetID, actorID, date.Now(tx), sourceID)
	return err
}

func themeImageKey(ctx context.Context, eventID, themeID int64, kind string) (string, error) {
	column, ok := themeImageColumn(kind)
	if !ok {
		return "", sql.ErrNoRows
	}
	return db.SelectOne[string](ctx, `SELECT f.storage_key FROM event_visual_themes t
		JOIN files f ON f.event_id = t.event_id AND f.id = t.`+column+` AND f.visibility = 'public'
		WHERE t.event_id = ? AND t.id = ?`, eventID, themeID)
}

// ManagedImage yönetim ön izlemesi içindir; etkinliği yönetemeyen kullanıcı 404 alır.
func (GorselTema) ManagedImage(ctx context.Context, eventID, themeID int64, kind string) (string, error) {
	if _, err := (Etkinlik{}).Find(ctx, eventID); err != nil {
		return "", err
	}
	return themeImageKey(ctx, eventID, themeID, kind)
}

// PublicImage yalnız yayındaki ve herkese açık etkinliğin güncel tema görselini verir.
func (GorselTema) PublicImage(ctx context.Context, slug, kind string) (string, error) {
	row, err := publicEvents().Where("slug", "=", slug).Select("id").First[struct{ ID int64 }](ctx)
	if err != nil {
		return "", err
	}
	theme, err := activeVisualTheme(ctx, row.ID)
	if err != nil {
		return "", err
	}
	if theme == nil {
		return "", sql.ErrNoRows
	}
	return themeImageKey(ctx, row.ID, theme.ID, kind)
}

const visibleSponsorLogoSQL = `SELECT f.storage_key FROM sponsors s
	JOIN events e ON e.id = s.event_id
	JOIN files f ON f.event_id = s.event_id AND f.id = s.logo_file_id AND f.visibility = 'public'
	WHERE s.id = ? AND s.is_public AND `

func (GorselTema) PublicSponsorImage(ctx context.Context, slug string, sponsorID int64) (string, error) {
	return db.SelectOne[string](ctx, visibleSponsorLogoSQL+`e.slug = ? AND e.visibility = ? AND e.status IN (?, ?)`,
		sponsorID, slug, models.EventPublic, models.EventPublished, models.EventArchived)
}

func (GorselTema) PreviewSponsorImage(ctx context.Context, eventID, sponsorID int64) (string, error) {
	if _, err := (Etkinlik{}).Find(ctx, eventID); err != nil {
		return "", err
	}
	return db.SelectOne[string](ctx, visibleSponsorLogoSQL+`e.id = ?`, sponsorID, eventID)
}
