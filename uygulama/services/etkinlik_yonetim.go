package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type EventMembership struct {
	UserID     *int64     `json:"user_id,omitempty"`
	ID         int64      `json:"id"`
	PublicName string     `json:"public_name"`
	Role       string     `json:"role"`
	GrantedAt  time.Time  `json:"granted_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

type EventSetting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type EventQuota struct {
	Category      string `json:"category"`
	Capacity      int32  `json:"capacity"`
	AcceptedCount int32  `json:"accepted_count"`
}

func (Etkinlik) Panel(ctx context.Context, id int64) (models.Event, []EventMembership, []EventSetting, []EventQuota, error) {
	event, err := (Etkinlik{}).Find(ctx, id)
	if err != nil {
		return event, nil, nil, nil, err
	}
	admin := models.CurrentUser(ctx).IsSystemAdmin
	members, err := db.Select[EventMembership](ctx, `SELECT id, public_name, role, granted_at, revoked_at,
  CASE WHEN ? AND role = 'organizer' AND revoked_at IS NULL THEN user_id END AS user_id
  FROM event_memberships WHERE event_id = ? ORDER BY revoked_at NULLS FIRST, id`, admin, id)
	if err != nil {
		return event, nil, nil, nil, err
	}
	settings, err := db.Select[EventSetting](ctx, `SELECT setting_key AS key, value::text AS value
		FROM event_settings WHERE event_id = ? ORDER BY setting_key`, id)
	if err != nil {
		return event, nil, nil, nil, err
	}
	quotas, err := db.Select[EventQuota](ctx, `SELECT category, capacity, accepted_count
		FROM event_quotas WHERE event_id = ? ORDER BY category`, id)
	return event, members, settings, quotas, err
}

func grantEventRole(ctx context.Context, eventID, userID int64, name, role string) error {
	id, err := db.SelectOne[int64](ctx, `INSERT INTO event_memberships (event_id, user_id, public_name, role, granted_at)
		VALUES (?, ?, ?, ?, ?) RETURNING id`, eventID, userID, name, role, date.Now(ctx))
	if db.IsUniqueViolation(err) {
		return eventInput("role", "Bu kullanıcının etkinlikte zaten aynı aktif rolü var.")
	}
	if err != nil {
		return err
	}
	return eventAudit(ctx, eventID, id, "etkinlik_rolu_verildi", "event_membership", nil, &AuditState{Role: role})
}

func (Etkinlik) Grant(ctx context.Context, eventID int64, email, role string) error {
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		if !slices.Contains([]string{models.EventOrganizer, "instructor", "assistant_instructor", "judge", "participant", "applicant", "visitor"}, role) {
			return eventInput("role", "Geçerli bir etkinlik rolü seçin.")
		}
		user, err := db.SelectOne[struct {
			ID   int64
			Name string
		}](tx, "SELECT id, name FROM users WHERE email = ? AND is_active FOR SHARE", strings.ToLower(strings.TrimSpace(email)))
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("email", "Bu e-posta adresiyle aktif bir hesap bulunamadı.")
		}
		if err != nil {
			return err
		}
		return grantEventRole(tx, eventID, user.ID, user.Name, role)
	})
}

func (Etkinlik) Revoke(ctx context.Context, eventID, membershipID int64) error {
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		member, err := db.SelectOne[struct {
			UserID   int64
			Role     string
			IsActive bool
		}](tx, `SELECT m.user_id, m.role, u.is_active FROM event_memberships m JOIN users u ON u.id = m.user_id
			WHERE m.id = ? AND m.event_id = ? AND m.revoked_at IS NULL`, membershipID, eventID)
		if err != nil {
			return err
		}
		if err := guardSampleAccount(tx, member.UserID); errors.Is(err, ErrSampleAccount) {
			return eventInput("role", err.Error())
		} else if err != nil {
			return err
		}
		if member.Role == models.EventOrganizer && member.IsActive {
			other, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
				WHERE m.event_id = ? AND m.id <> ? AND m.role = ? AND m.revoked_at IS NULL AND u.is_active)`,
				eventID, membershipID, models.EventOrganizer)
			if err != nil {
				return err
			}
			if !other {
				return eventInput("role", "Son aktif organizatörün rolü geri alınamaz.")
			}
		}
		if _, err := db.Exec(tx, "UPDATE event_memberships SET revoked_at = ? WHERE id = ?", date.Now(tx), membershipID); err != nil {
			return err
		}
		if member.Role == models.EventParticipant {
			now := date.Now(tx)
			if _, err := db.Exec(tx, `UPDATE invitations SET status = 'withdrawn', responded_at = ?
				WHERE event_id = ? AND user_id = ? AND status = 'confirmed'`, now, eventID, member.UserID); err != nil {
				return err
			}
			actorID := models.CurrentUser(tx).ID
			if _, err := db.Exec(tx, `UPDATE team_members SET left_at = ?, changed_by = ?, departure_reason = ?
				WHERE event_id = ? AND user_id = ? AND left_at IS NULL`,
				now, actorID, "Katılımcılık rolü geri alındı", eventID, member.UserID); err != nil {
				return err
			}
		}
		return eventAudit(tx, eventID, membershipID, "etkinlik_rolu_geri_alindi", "event_membership", &AuditState{Role: member.Role}, nil)
	})
}

const selectionResultsSetting = "basvuru_sonuc_tarihi"

func validateEventSetting(key, value string) error {
	switch key {
	case financeUsersSetting:
		var ids []int64
		if json.Unmarshal([]byte(value), &ids) != nil || ids == nil {
			return eventInput("value", "Mali yetkililer bir kullanıcı kimliği listesi olmalıdır.")
		}
		seen := make(map[int64]bool, len(ids))
		for _, id := range ids {
			if id <= 0 || seen[id] {
				return eventInput("value", "Kullanıcı kimlikleri pozitif ve tekrarsız olmalıdır.")
			}
			seen[id] = true
		}
		return nil
	case juryRubricSetting, "esitlik_kurallari", "odul_kategorileri", "halk_oyu_penceresi":
		return validateJamJurySetting(key, value)
	case "saat_dilimi":
		var zone string
		if json.Unmarshal([]byte(value), &zone) == nil && zone != "" && zone != "Local" {
			if _, err := time.LoadLocation(zone); err == nil {
				return nil
			}
		}
		return eventInput("value", "Geçerli bir IANA saat dilimi girin. Örnek: \"Europe/Istanbul\".")
	case "takim_boyutu":
		var bounds map[string]*int
		if json.Unmarshal([]byte(value), &bounds) == nil && len(bounds) == 2 &&
			bounds["min"] != nil && bounds["max"] != nil && *bounds["min"] > 0 && *bounds["max"] >= *bounds["min"] {
			return nil
		}
		return eventInput("value", "Takım boyutu pozitif tam sayı olan min ve max değerlerini içermeli. Max, min değerinden küçük olamaz.")
	case "oncelikli_siniflar":
		var classes []*int
		if json.Unmarshal([]byte(value), &classes) == nil && classes != nil {
			seen := make(map[int]bool)
			for _, class := range classes {
				if class == nil || *class < 1 || seen[*class] {
					return eventInput("value", "Öncelikli sınıflar tekrarsız pozitif tam sayılardan oluşmalı.")
				}
				seen[*class] = true
			}
			return nil
		}
		return eventInput("value", "Öncelikli sınıfları bir JSON dizisi olarak girin. Örnek: [3, 4].")
	case "devam_esigi_yuzde":
		var percent *int
		if json.Unmarshal([]byte(value), &percent) == nil && percent != nil && *percent >= 0 && *percent <= 100 {
			return nil
		}
		return eventInput("value", "Devam eşiği 0 ile 100 arasında bir tam sayı olmalı.")
	case "qr_gecerlilik_saniye":
		var seconds *int
		if json.Unmarshal([]byte(value), &seconds) == nil && seconds != nil && *seconds >= 10 && *seconds <= 300 {
			return nil
		}
		return eventInput("value", "QR geçerlilik süresi 10 ile 300 saniye arasında bir tam sayı olmalı.")
	case "devamsizlik_uyari_yuzde":
		var warn *int
		if json.Unmarshal([]byte(value), &warn) == nil && warn != nil && *warn >= 0 && *warn <= 100 {
			return nil
		}
		return eventInput("value", "Devamsızlık uyarı eşiği 0 ile 100 arasında bir tam sayı olmalı.")
	case "izinli_eposta_alanlari":
		var domains []string
		if json.Unmarshal([]byte(value), &domains) == nil && domains != nil {
			seen := make(map[string]bool)
			for _, domain := range domains {
				clean := strings.ToLower(strings.TrimSpace(domain))
				if clean == "" || len(clean) > 253 || strings.ContainsAny(clean, " \t\r\n@/") || !strings.Contains(clean, ".") || strings.HasPrefix(clean, ".") || strings.HasSuffix(clean, ".") || seen[clean] {
					return eventInput("value", "İzinli e-posta alanları tekrarsız ve geçerli alan adları olmalı. Örnek: [\"ogr.ornek.edu.tr\"].")
				}
				seen[clean] = true
			}
			return nil
		}
		return eventInput("value", "İzinli e-posta alanlarını bir JSON dizisi olarak girin. Örnek: [\"ogr.ornek.edu.tr\"].")
	case "aktif_kriter_surumu":
		var ver *int
		if json.Unmarshal([]byte(value), &ver) == nil && ver != nil && *ver > 0 {
			return nil
		}
		return eventInput("value", "Aktif kriter sürümü pozitif bir tam sayı olmalı.")
	case "sertifika_kosullari":
		return validateCertificateRules(value)
	case "hatirlatma_saatleri":
		return validateReminderHours(value)
	case "medya_on_onay":
		var enabled *bool
		if json.Unmarshal([]byte(value), &enabled) == nil && enabled != nil {
			return nil
		}
		return eventInput("value", "Medya ön onay ayarı true veya false olmalı.")
	case "medya_gunluk_sinir":
		var limit *int
		if json.Unmarshal([]byte(value), &limit) == nil && limit != nil && *limit >= 1 && *limit <= 200 {
			return nil
		}
		return eventInput("value", "Kişi başı günlük paylaşım sınırı 1 ile 200 arasında bir tam sayı olmalı.")
	case "notlar_paylasimli":
		var shared *bool
		if json.Unmarshal([]byte(value), &shared) == nil && shared != nil {
			return nil
		}
		return eventInput("value", "Not paylaşım ayarı true veya false olmalı.")
	case "oncelik_sirasi":
		var order []string
		if json.Unmarshal([]byte(value), &order) == nil && len(order) > 0 {
			allowed := []string{"onceki_ret", "oncelikli_sinif", "puan"}
			seen := make(map[string]bool, len(order))
			for _, item := range order {
				if !slices.Contains(allowed, item) || seen[item] {
					return eventInput("value", "Öncelik sırası tekrarsız olarak \"onceki_ret\", \"oncelikli_sinif\", \"puan\" değerlerinden oluşmalı.")
				}
				seen[item] = true
			}
			return nil
		}
		return eventInput("value", "Öncelik sırasını JSON dizisi olarak girin. Örnek: [\"onceki_ret\",\"oncelikli_sinif\",\"puan\"].")
	case "yedek_sayisi":
		var count *int
		if json.Unmarshal([]byte(value), &count) == nil && count != nil && *count >= 0 && *count <= 1000 {
			return nil
		}
		return eventInput("value", "Yedek sayısı 0 ile 1000 arasında bir tam sayı olmalı.")
	case "onay_suresi_saat":
		var hours *int
		if json.Unmarshal([]byte(value), &hours) == nil && hours != nil && *hours >= 1 && *hours <= 720 {
			return nil
		}
		return eventInput("value", "Onay süresi 1 ile 720 saat arasında bir tam sayı olmalı.")
	case "yaratici_girdi_turleri":
		var types map[string]*int
		if json.Unmarshal([]byte(value), &types) == nil && len(types) > 0 && len(types) <= 20 {
			for k, count := range types {
				clean := strings.TrimSpace(k)
				if clean == "" || clean != k || len([]rune(clean)) > 40 || strings.ContainsRune(clean, 0) || count == nil || *count < 1 || *count > 5 {
					return eventInput("value", "Yaratıcı girdi türleri 1 ile 5 arasında tam sayı adetler içermeli. Örnek: {\"kavram\":2,\"renk\":2,\"cumle\":1}.")
				}
			}
			return nil
		}
		return eventInput("value", "Yaratıcı girdi türlerini JSON nesnesi olarak girin. Örnek: {\"kavram\":2,\"renk\":2,\"cumle\":1}.")
	case "yaratici_girdi_son_tarihi":
		var raw string
		if json.Unmarshal([]byte(value), &raw) == nil && strings.TrimSpace(raw) != "" {
			if _, err := time.Parse(time.RFC3339, strings.TrimSpace(raw)); err == nil {
				return nil
			}
		}
		return eventInput("value", "Yaratıcı girdi son tarihini RFC3339 biçiminde JSON dizesi olarak girin. Örnek: \"2027-03-14T18:00:00+03:00\".")
	case selectionResultsSetting:
		var raw string
		if json.Unmarshal([]byte(value), &raw) == nil {
			if _, err := time.Parse(time.RFC3339, raw); err == nil {
				return nil
			}
		}
		return eventInput("value", "Seçim sonucu tarihini RFC3339 biçiminde JSON dizesi olarak girin. Örnek: \"2027-02-20T18:00:00+03:00\".")
	case "takim_kurallari":
		var raw struct {
			TeamCount            *int            `json:"takim_sayisi"`
			CategoryDistribution map[string]*int `json:"kategori_dagilimi"`
		}
		if json.Unmarshal([]byte(value), &raw) == nil && raw.TeamCount != nil && *raw.TeamCount >= 1 && *raw.TeamCount <= 500 && len(raw.CategoryDistribution) > 0 {
			for cat, count := range raw.CategoryDistribution {
				clean := strings.TrimSpace(cat)
				if clean == "" || clean != cat || strings.ContainsRune(clean, 0) || count == nil || *count < 1 || *count > 50 {
					return eventInput("value", "Kategori dağılımı boş olmayan kategori adları ve pozitif tam sayılar içermeli.")
				}
			}
			return nil
		}
		return eventInput("value", "Takım kurallarını geçerli JSON nesnesi olarak girin. Örnek: {\"takim_sayisi\":8,\"kategori_dagilimi\":{\"programci\":2,\"tasarimci\":1}}.")
	case "depolama_kotasi_mb":
		var raw map[string]*int
		if json.Unmarshal([]byte(value), &raw) == nil && len(raw) == 3 &&
			raw["etkinlik"] != nil && raw["takim"] != nil && raw["kisi"] != nil &&
			*raw["etkinlik"] >= 1 && *raw["etkinlik"] <= 10240 &&
			*raw["takim"] >= 1 && *raw["takim"] <= 10240 &&
			*raw["kisi"] >= 1 && *raw["kisi"] <= 10240 {
			return nil
		}
		return eventInput("value", "Depolama kotası etkinlik, takım ve kişi için 1 ile 10240 MB arasında tam sayılar içermeli.")
	case "kisisel_veri_saklama_gun":
		var days *int
		if json.Unmarshal([]byte(value), &days) == nil && days != nil && *days >= 1 && *days <= 3650 {
			return nil
		}
		return eventInput("value", "Kişisel veri saklama süresi 1 ile 3650 gün arasında bir tam sayı olmalı.")
	default:
		return eventInput("key", "Bilinmeyen etkinlik ayarı.")
	}
}

func (Etkinlik) SaveSetting(ctx context.Context, eventID int64, key, value string) error {
	return writeEvent(ctx, eventID, func(tx context.Context, event models.Event) error {
		if err := validateEventSetting(key, value); err != nil {
			return err
		}
		switch key {
		case juryRubricSetting, "esitlik_kurallari", "odul_kategorileri", "halk_oyu_penceresi":
			if _, err := requireEventOrganizer(tx, eventID); err != nil {
				return err
			}
			if err := verifyJamJuryOpen(tx, event); err != nil {
				return err
			}
		}
		if key == financeUsersSetting {
			user := models.CurrentUser(tx)
			if user == nil || !user.IsActive || !user.IsSystemAdmin {
				return auth.DenyAsNotFound()
			}
			valid, err := db.SelectOne[bool](tx, `SELECT NOT EXISTS (
    SELECT 1 FROM jsonb_array_elements_text(CAST(? AS jsonb)) AS ids(user_id)
    WHERE NOT EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id AND u.is_active
       WHERE m.event_id = ? AND m.user_id = ids.user_id::bigint AND m.role = 'organizer' AND m.revoked_at IS NULL)
   )`, value, eventID)
			if err != nil {
				return err
			}
			if !valid {
				return eventInput("value", "Mali yetki yalnız etkinliğin aktif organizatörlerine verilebilir.")
			}
		}
		if key == juryRubricSetting {
			var version int
			_ = json.Unmarshal([]byte(value), &version)
			if err := activateJuryVersion(tx, eventID, version); err != nil {
				return err
			}
			return eventAudit(tx, eventID, eventID, "juri_kriter_surumu_secildi", "judging_criteria", nil, nil)
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
			VALUES (?, ?, CAST(? AS jsonb), ?) ON CONFLICT (event_id, setting_key)
			DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at RETURNING id`, eventID, key, value, date.Now(tx))
		if err != nil {
			return err
		}
		return eventAudit(tx, eventID, id, "etkinlik_ayari_kaydedildi", "event_setting", nil, &AuditState{SettingKey: key})
	})
}

func (Etkinlik) SaveQuota(ctx context.Context, eventID int64, category string, capacity int32) error {
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		category = strings.TrimSpace(category)
		if category == "" || strings.ContainsRune(category, 0) {
			return eventInput("category", "Geçerli bir kategori adı girin.")
		}
		if capacity < 0 {
			return eventInput("capacity", "Kapasite negatif olamaz.")
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO event_quotas (event_id, category, capacity)
			VALUES (?, ?, ?) ON CONFLICT (event_id, category) DO UPDATE SET capacity = EXCLUDED.capacity
			WHERE event_quotas.accepted_count <= EXCLUDED.capacity RETURNING id`, eventID, category, capacity)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("capacity", "Kapasite kabul edilen kişi sayısının altına indirilemez.")
		}
		if err != nil {
			return err
		}
		return eventAudit(tx, eventID, id, "etkinlik_kontenjani_kaydedildi", "event_quota", nil, &AuditState{Capacity: &capacity})
	})
}
