package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"

	"app/models"
)

var fieldKeyFormat = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

type FormFieldOptions struct {
	Choices []string `json:"choices,omitempty"`
}

type FormFieldInput struct {
	FieldKey   string   `json:"field_key"`
	Label      string   `json:"label"`
	FieldType  string   `json:"field_type"`
	IsRequired bool     `json:"is_required"`
	SortOrder  int      `json:"sort_order"`
	Choices    []string `json:"choices,omitempty"`
}

type FormField struct {
	ID            int64            `json:"id"`
	FormVersionID int64            `json:"form_version_id"`
	FieldKey      string           `json:"field_key"`
	Label         string           `json:"label"`
	FieldType     string           `json:"field_type"`
	IsRequired    bool             `json:"is_required"`
	SortOrder     int              `json:"sort_order"`
	OptionsRaw    string           `json:"-"`
	Options       FormFieldOptions `json:"options"`
}

type FormVersion struct {
	ID        int64       `json:"id"`
	EventID   int64       `json:"event_id"`
	VersionNo int         `json:"version_no"`
	CreatedAt time.Time   `json:"created_at"`
	Fields    []FormField `json:"fields"`
}

func defaultFormFields() []FormFieldInput {
	return []FormFieldInput{
		{FieldKey: "github", Label: "GitHub profili", FieldType: models.FieldTypeURL, IsRequired: false, SortOrder: 1},
		{FieldKey: "portfolyo", Label: "Portfolyo bağlantısı", FieldType: models.FieldTypeURL, IsRequired: false, SortOrder: 2},
		{FieldKey: "deneyim", Label: "Önceki oyun geliştirme deneyimi", FieldType: models.FieldTypeText, IsRequired: false, SortOrder: 3},
		{FieldKey: "teknolojiler", Label: "Bilinen teknolojiler ve oyun motorları", FieldType: models.FieldTypeText, IsRequired: false, SortOrder: 4},
		{FieldKey: "motivasyon", Label: "Katılım motivasyonu", FieldType: models.FieldTypeText, IsRequired: false, SortOrder: 5},
	}
}

func insertFormVersion(ctx context.Context, eventID int64, versionNo int, fields []FormFieldInput) (int64, error) {
	versionID, err := db.SelectOne[int64](ctx, `INSERT INTO application_form_versions (event_id, version_no, created_at)
		VALUES (?, ?, ?) RETURNING id`, eventID, versionNo, date.Now(ctx))
	if err != nil {
		return 0, err
	}
	for _, f := range fields {
		opts := FormFieldOptions{}
		if f.FieldType == models.FieldTypeChoice || f.FieldType == models.FieldTypeMultiChoice {
			opts.Choices = f.Choices
		}
		rawOpts, err := json.Marshal(opts)
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(ctx, `INSERT INTO application_form_fields
			(form_version_id, field_key, label, field_type, is_required, sort_order, options)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS jsonb))`,
			versionID, f.FieldKey, f.Label, f.FieldType, f.IsRequired, f.SortOrder, string(rawOpts)); err != nil {
			return 0, err
		}
	}
	return versionID, nil
}

func createDefaultFormVersion(ctx context.Context, eventID int64) error {
	_, err := insertFormVersion(ctx, eventID, 1, defaultFormFields())
	return err
}

func copyLatestFormVersion(ctx context.Context, sourceID, targetID int64) error {
	latest, err := latestFormVersion(ctx, sourceID)
	if errors.Is(err, sql.ErrNoRows) {
		return createDefaultFormVersion(ctx, targetID)
	}
	if err != nil {
		return err
	}
	copied := make([]FormFieldInput, 0, len(latest.Fields))
	for _, f := range latest.Fields {
		copied = append(copied, FormFieldInput{
			FieldKey:   f.FieldKey,
			Label:      f.Label,
			FieldType:  f.FieldType,
			IsRequired: f.IsRequired,
			SortOrder:  f.SortOrder,
			Choices:    f.Options.Choices,
		})
	}
	_, err = insertFormVersion(ctx, targetID, 1, copied)
	return err
}

func loadFormFields(ctx context.Context, formVersionID int64) ([]FormField, error) {
	rows, err := db.Select[FormField](ctx, `SELECT id, form_version_id, field_key, label, field_type, is_required, sort_order,
		options::text AS options_raw FROM application_form_fields WHERE form_version_id = ? ORDER BY sort_order, id`, formVersionID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		_ = json.Unmarshal([]byte(rows[i].OptionsRaw), &rows[i].Options)
	}
	return rows, nil
}

func loadFormVersionByID(ctx context.Context, versionID int64) (FormVersion, error) {
	v, err := db.SelectOne[FormVersion](ctx, `SELECT id, event_id, version_no, created_at FROM application_form_versions WHERE id = ?`, versionID)
	if err != nil {
		return v, err
	}
	v.Fields, err = loadFormFields(ctx, v.ID)
	return v, err
}

func latestFormVersion(ctx context.Context, eventID int64) (FormVersion, error) {
	v, err := db.SelectOne[FormVersion](ctx, `SELECT id, event_id, version_no, created_at
		FROM application_form_versions WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, eventID)
	if err != nil {
		return v, err
	}
	v.Fields, err = loadFormFields(ctx, v.ID)
	return v, err
}

func (Basvuru) FormVersions(ctx context.Context, eventID int64) (models.Event, []FormVersion, error) {
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return event, nil, err
	}
	versions, err := db.Select[FormVersion](ctx, `SELECT id, event_id, version_no, created_at
		FROM application_form_versions WHERE event_id = ? ORDER BY version_no DESC`, eventID)
	if err != nil {
		return event, nil, err
	}
	if len(versions) == 0 {
		return event, versions, nil
	}
	ids := make([]int64, len(versions))
	for i, version := range versions {
		ids[i] = version.ID
	}
	fields, err := db.Select[FormField](ctx, `SELECT id, form_version_id, field_key, label, field_type, is_required, sort_order,
		options::text AS options_raw FROM application_form_fields WHERE form_version_id = ANY(?::bigint[])
		ORDER BY form_version_id, sort_order, id`, ids)
	if err != nil {
		return event, nil, err
	}
	byVersion := make(map[int64][]FormField, len(versions))
	for _, field := range fields {
		_ = json.Unmarshal([]byte(field.OptionsRaw), &field.Options)
		byVersion[field.FormVersionID] = append(byVersion[field.FormVersionID], field)
	}
	for i := range versions {
		versions[i].Fields = byVersion[versions[i].ID]
		if versions[i].Fields == nil {
			versions[i].Fields = []FormField{}
		}
	}
	return event, versions, nil
}

func validateFormFields(fields []FormFieldInput) ([]FormFieldInput, error) {
	if len(fields) > 50 {
		return nil, eventInput("fields", "Bir form sürümünde en fazla 50 dinamik alan bulunabilir.")
	}
	validTypes := []string{
		models.FieldTypeText, models.FieldTypeNumber, models.FieldTypeBoolean,
		models.FieldTypeChoice, models.FieldTypeMultiChoice, models.FieldTypeURL,
	}
	seenKeys := make(map[string]bool, len(fields))
	clean := make([]FormFieldInput, 0, len(fields))
	for i, f := range fields {
		key := strings.ToLower(strings.TrimSpace(f.FieldKey))
		if !fieldKeyFormat.MatchString(key) {
			return nil, eventInput(fmt.Sprintf("fields.%d.field_key", i), "Alan anahtarı küçük harf, rakam ve alt çizgiden oluşmalı (1-64 karakter).")
		}
		if seenKeys[key] {
			return nil, eventInput(fmt.Sprintf("fields.%d.field_key", i), "Aynı alan anahtarı bir sürümde tekrarlanamaz.")
		}
		seenKeys[key] = true

		label := strings.TrimSpace(f.Label)
		if label == "" || len([]rune(label)) > 150 {
			return nil, eventInput(fmt.Sprintf("fields.%d.label", i), "Alan etiketi 1 ile 150 karakter arasında olmalı.")
		}
		if !slices.Contains(validTypes, f.FieldType) {
			return nil, eventInput(fmt.Sprintf("fields.%d.field_type", i), "Geçerli bir alan türü seçin.")
		}
		if f.SortOrder < 0 {
			return nil, eventInput(fmt.Sprintf("fields.%d.sort_order", i), "Sıra numarası negatif olamaz.")
		}

		var choices []string
		if f.FieldType == models.FieldTypeChoice || f.FieldType == models.FieldTypeMultiChoice {
			seenChoice := make(map[string]bool)
			for _, rawChoice := range f.Choices {
				c := strings.TrimSpace(rawChoice)
				if c == "" || len([]rune(c)) > 150 || seenChoice[c] {
					continue
				}
				seenChoice[c] = true
				choices = append(choices, c)
			}
			if len(choices) == 0 {
				return nil, eventInput(fmt.Sprintf("fields.%d.choices", i), "Seçimli alanlarda en az bir seçenek bulunmalı.")
			}
		}

		clean = append(clean, FormFieldInput{
			FieldKey:   key,
			Label:      label,
			FieldType:  f.FieldType,
			IsRequired: f.IsRequired,
			SortOrder:  f.SortOrder,
			Choices:    choices,
		})
	}
	return clean, nil
}

func (Basvuru) PublishFormVersion(ctx context.Context, eventID int64, fields []FormFieldInput) (int, error) {
	if err := auth.Authorize(ctx, models.ManageEvent(eventID)); err != nil {
		return 0, err
	}
	clean, err := validateFormFields(fields)
	if err != nil {
		return 0, err
	}
	var versionNo int
	err = writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		nextNo, err := db.SelectOne[int](tx, `SELECT coalesce(max(version_no), 0) + 1 FROM application_form_versions WHERE event_id = ?`, eventID)
		if err != nil {
			return err
		}
		versionID, err := insertFormVersion(tx, eventID, nextNo, clean)
		if err != nil {
			return err
		}
		versionNo = nextNo
		return eventAudit(tx, eventID, versionID, "basvuru_formu_yayinlandi", "application_form_version",
			nil, &AuditState{FormVersion: &nextNo})
	})
	return versionNo, err
}

func validateDynamicAnswers(fields []FormField, raw map[string]any) (map[int64]string, validation.Errors) {
	var errs validation.Errors
	encoded := make(map[int64]string, len(fields))
	for _, f := range fields {
		errKey := "answers." + f.FieldKey
		val, present := raw[f.FieldKey]
		if !present || val == nil {
			if f.IsRequired {
				errs.Add(errKey, f.Label+" alanı zorunludur.")
			}
			continue
		}

		switch f.FieldType {
		case models.FieldTypeText:
			str, ok := asString(val)
			if !ok {
				errs.Add(errKey, f.Label+" metin olmalıdır.")
				continue
			}
			str = strings.TrimSpace(str)
			if str == "" {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			if len([]rune(str)) > 5000 {
				errs.Add(errKey, f.Label+" en fazla 5000 karakter olabilir.")
				continue
			}
			b, _ := json.Marshal(str)
			encoded[f.ID] = string(b)

		case models.FieldTypeURL:
			str, ok := asString(val)
			if !ok {
				errs.Add(errKey, f.Label+" geçerli bir bağlantı olmalıdır.")
				continue
			}
			str = strings.TrimSpace(str)
			if str == "" {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			if len(str) > 500 {
				errs.Add(errKey, f.Label+" en fazla 500 karakter olabilir.")
				continue
			}
			parsed, err := url.Parse(str)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				errs.Add(errKey, f.Label+" http veya https ile başlayan geçerli bir adres olmalıdır.")
				continue
			}
			b, _ := json.Marshal(str)
			encoded[f.ID] = string(b)

		case models.FieldTypeNumber:
			num, empty, ok := asNumber(val)
			if empty {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			if !ok || math.IsNaN(num) || math.IsInf(num, 0) {
				errs.Add(errKey, f.Label+" geçerli bir sayı olmalıdır.")
				continue
			}
			b, _ := json.Marshal(num)
			encoded[f.ID] = string(b)

		case models.FieldTypeBoolean:
			bVal, empty, ok := asBool(val)
			if empty {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			if !ok {
				errs.Add(errKey, f.Label+" evet/hayır değeri olmalıdır.")
				continue
			}
			b, _ := json.Marshal(bVal)
			encoded[f.ID] = string(b)

		case models.FieldTypeChoice:
			str, ok := asString(val)
			if !ok {
				errs.Add(errKey, f.Label+" için geçerli bir seçenek seçin.")
				continue
			}
			str = strings.TrimSpace(str)
			if str == "" {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			if !slices.Contains(f.Options.Choices, str) {
				errs.Add(errKey, f.Label+" için tanımlı seçeneklerden birini seçin.")
				continue
			}
			b, _ := json.Marshal(str)
			encoded[f.ID] = string(b)

		case models.FieldTypeMultiChoice:
			items, ok := asStringSlice(val)
			if !ok {
				errs.Add(errKey, f.Label+" için geçerli seçenekler seçin.")
				continue
			}
			if len(items) == 0 {
				if f.IsRequired {
					errs.Add(errKey, f.Label+" alanı zorunludur.")
				}
				continue
			}
			seen := make(map[string]bool, len(items))
			valid := true
			var cleaned []string
			for _, item := range items {
				item = strings.TrimSpace(item)
				if !slices.Contains(f.Options.Choices, item) {
					valid = false
					break
				}
				if !seen[item] {
					seen[item] = true
					cleaned = append(cleaned, item)
				}
			}
			if !valid {
				errs.Add(errKey, f.Label+" için yalnızca tanımlı seçenekler seçilebilir.")
				continue
			}
			b, _ := json.Marshal(cleaned)
			encoded[f.ID] = string(b)
		}
	}
	return encoded, errs
}

func asString(v any) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	default:
		return "", false
	}
}

func asNumber(v any) (float64, bool, bool) {
	switch n := v.(type) {
	case float64:
		return n, false, true
	case int:
		return float64(n), false, true
	case int64:
		return float64(n), false, true
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return 0, true, false
		}
		parsed, err := strconv.ParseFloat(s, 64)
		return parsed, false, err == nil
	default:
		return 0, false, false
	}
}

func asBool(v any) (bool, bool, bool) {
	switch b := v.(type) {
	case bool:
		return b, false, true
	case string:
		s := strings.ToLower(strings.TrimSpace(b))
		if s == "" {
			return false, true, false
		}
		switch s {
		case "true", "1", "on", "yes", "evet":
			return true, false, true
		case "false", "0", "off", "no", "hayir", "hayır":
			return false, false, true
		}
		return false, false, false
	default:
		return false, false, false
	}
}

func asStringSlice(v any) ([]string, bool) {
	switch s := v.(type) {
	case []string:
		return s, true
	case []any:
		out := make([]string, 0, len(s))
		for _, item := range s {
			str, ok := item.(string)
			if !ok {
				return nil, false
			}
			if strings.TrimSpace(str) != "" {
				out = append(out, str)
			}
		}
		return out, true
	case string:
		if strings.TrimSpace(s) == "" {
			return []string{}, true
		}
		return []string{s}, true
	default:
		return nil, false
	}
}
