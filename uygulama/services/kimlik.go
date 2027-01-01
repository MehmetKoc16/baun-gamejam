package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Kimlik struct{}

const (
	IdentityQueue        = "kimlik"
	Activation           = "activation"
	PasswordReset        = "password_reset"
	GirisBasarili        = "giris_basarili"
	GirisBasarisiz       = "giris_basarisiz"
	GirisSinirlandi      = "giris_sinirlandi"
	GirisOrnekHesap      = "giris_ornek_hesap"
	KullaniciOlusturuldu = "kullanici_olusturuldu"
	HesapEtkinlestirildi = "hesap_etkinlestirildi"
	HesapPasiflestirildi = "hesap_pasiflestirildi"
	AktivasyonYenilendi  = "aktivasyon_yenilendi"
	ParolaDegistirildi   = "parola_degistirildi"
	ParolaSifirlandi     = "parola_sifirlandi"
	OturumKapatildi      = "oturum_kapatildi"
	CikisYapildi         = "cikis_yapildi"
)

var (
	ErrCredentials     = errors.New("E-posta veya parola hatalı.")
	ErrToken           = errors.New("Bağlantı geçersiz veya süresi dolmuş.")
	ErrCurrentPassword = errors.New("Mevcut parola hatalı.")
	ErrDuplicateEmail  = errors.New("Bu e-posta zaten kayıtlı.")
	ErrAdminExists     = errors.New("İlk sistem yöneticisi zaten oluşturulmuş.")
	ErrLastAdmin       = errors.New("Son aktif sistem yöneticisi pasifleştirilemez. Önce başka bir yönetici hesabı etkinleştirin.")
	ErrAlreadyActive   = errors.New("Bu hesap zaten aktif.")
	ErrInvalidEmail    = errors.New("Geçerli bir e-posta adresi girin.")
	ErrThrottled       = &web.Error{Status: http.StatusTooManyRequests, Message: "Çok fazla giriş denemesi. Bir dakika sonra yeniden deneyin."}
)

func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func lockedUser(ctx context.Context, id int64) (*models.User, error) {
	user, err := model.Query[models.User]().Where("id", "=", id).LockForUpdate().First(ctx)
	return auth.Found(&user, err)
}

func (Kimlik) CreateUser(ctx context.Context, info IstekBilgisi, actor int64, name, email string) error {
	return createAccount(ctx, info, &actor, strings.TrimSpace(name), NormalizeEmail(email))
}

func (Kimlik) BootstrapAdmin(ctx context.Context, email string) error {
	email = NormalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return ErrInvalidEmail
	}
	return createAccount(ctx, IstekBilgisi{}, nil, "Sistem Yöneticisi", email)
}

func createAccount(ctx context.Context, info IstekBilgisi, actor *int64, name, email string) error {
	admin := actor == nil
	return db.Transaction(ctx, func(tx context.Context) error {
		if admin {
			if _, err := db.Exec(tx, `SELECT pg_advisory_xact_lock(78142, 0)`); err != nil {
				return err
			}
			exists, err := db.Table("users").Where("is_system_admin", "=", true).Exists(tx)
			if err != nil {
				return err
			}
			if exists {
				return ErrAdminExists
			}
		}
		now := date.Now(tx)
		id, err := db.SelectOne[int64](tx, `INSERT INTO users
			(name, email, password, is_system_admin, is_active, created_at, updated_at)
			VALUES (?, ?, '', ?, false, ?, ?) RETURNING id`, name, email, admin, now, now)
		if db.IsUniqueViolation(err) {
			return ErrDuplicateEmail
		}
		if err != nil {
			return err
		}
		if err := audit(tx, info, actor, &id, KullaniciOlusturuldu, "user", nil,
			&AuditState{Active: new(false), SystemAdmin: &admin}); err != nil {
			return err
		}
		return issueLink(tx, id, email, Activation, 48*time.Hour, admin)
	})
}

type IdentityMail struct {
	Purpose string
	Link    string
}

func (m IdentityMail) Build() laravelmail.Message {
	if m.Purpose == Activation {
		return laravelmail.Message{Subject: "Game Jam hesabını etkinleştir",
			Text: "Parolanızı belirleyip hesabınızı etkinleştirmek için bu bağlantıyı açın. Bağlantı 48 saat geçerlidir.\n\n" + m.Link}
	}
	return laravelmail.Message{Subject: "Game Jam parolanı sıfırla",
		Text: "Parolanızı sıfırlamak için bu bağlantıyı açın. Bağlantı 60 dakika geçerlidir.\n\n" + m.Link}
}

func issueLink(ctx context.Context, id int64, email, purpose string, ttl time.Duration, bootstrap bool) error {
	var raw [32]byte
	rand.Read(raw[:])
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	digest := sha256.Sum256([]byte(token))
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `INSERT INTO auth_tokens (user_id, token_digest, purpose, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?)`, id, digest[:], purpose, now, now.Add(ttl))
	if err != nil {
		return err
	}

	path := "/parola-sifirla"
	if purpose == Activation {
		path = "/aktivasyon"
	}
	// Parça kimliği tarayıcının HTTP isteklerinde ve yönlendiren başlığında yer almaz.
	base := strings.TrimRight(config.From(ctx).App.URL, "/")
	message := IdentityMail{Purpose: purpose, Link: base + path + "#" + token}
	recipient := laravelmail.Addr(email)
	if bootstrap {
		return laravelmail.Use("log").To(recipient).Send(ctx, message)
	}
	// Bu bağlantı yalnız aynı PostgreSQL işlemine iş satırı ekler. AsCommitted
	// posta kuyruğunun commit kancasını bu bağlamda hemen çalıştırır.
	queueCtx := db.From(ctx).AsCommitted().Context(ctx)
	return laravelmail.To(recipient).OnConnection(IdentityQueue).Queue(queueCtx, message)
}

func (Kimlik) RequestReset(ctx context.Context, email string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		user, err := model.Query[models.User]().Where("email", "=", NormalizeEmail(email)).
			Where("is_active", "=", true).LockForUpdate().First(tx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		pending, err := db.Table("auth_tokens").Where("user_id", "=", user.ID).Where("purpose", "=", PasswordReset).
			WhereNull("used_at").WhereNull("revoked_at").Where("expires_at", ">", date.Now(tx)).Exists(tx)
		if err != nil || pending {
			return err
		}
		return issueLink(tx, user.ID, user.Email, PasswordReset, time.Hour, false)
	})
}

func (Kimlik) ConsumeLink(ctx context.Context, info IstekBilgisi, purpose, token, password string) error {
	digest := sha256.Sum256([]byte(token))
	return db.Transaction(ctx, func(tx context.Context) error {
		id, err := db.SelectOne[int64](tx, `SELECT user_id FROM auth_tokens WHERE token_digest = ? AND purpose = ?`, digest[:], purpose)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrToken
		}
		if err != nil {
			return err
		}
		user, err := lockedUser(tx, id)
		if err != nil {
			return err
		}
		activation := purpose == Activation
		if user == nil || (activation && (user.IsActive || user.ActivatedAt != nil)) || (!activation && !user.IsActive) {
			return ErrToken
		}
		now := date.Now(tx)
		_, err = db.SelectOne[int64](tx, `UPDATE auth_tokens SET used_at = ?
			WHERE token_digest = ? AND purpose = ? AND used_at IS NULL AND revoked_at IS NULL AND expires_at > ?
			RETURNING id`, now, digest[:], purpose, now)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrToken
		}
		if err != nil {
			return err
		}
		hashed, err := hash.Make(tx, password)
		if err != nil {
			return err
		}
		fields := db.Values{"password": hashed, "remember_token": nil}
		if activation {
			fields["is_active"] = true
			fields["activated_at"] = now
			fields["email_verified_at"] = now
		}
		if err := model.Update(tx, user, fields); err != nil {
			return err
		}
		if activation {
			return audit(tx, info, &id, &id, HesapEtkinlestirildi, "user",
				&AuditState{Active: new(false)}, &AuditState{Active: new(true)})
		}
		if err := revokeTokens(tx, id); err != nil {
			return err
		}
		n, err := revokeSessions(tx, id, "")
		if err != nil {
			return err
		}
		return audit(tx, info, &id, &id, ParolaSifirlandi, "user", nil, &AuditState{RevokedSessions: &n})
	})
}

func revokeTokens(ctx context.Context, userID int64) error {
	_, err := db.Table("auth_tokens").Where("user_id", "=", userID).WhereNull("used_at").WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": date.Now(ctx)})
	return err
}

func (Kimlik) Deactivate(ctx context.Context, info IstekBilgisi, actor, id int64) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		// İki yönetici aynı anda birbirini kapatırsa ikisi de "başka yönetici var" görmesin:
		// yönetici sayısını değiştiren işlemler tek kilitte sıralanır (createAccount ile aynı kilit).
		if _, err := db.Exec(tx, `SELECT pg_advisory_xact_lock(78142, 0)`); err != nil {
			return err
		}
		user, err := lockedUser(tx, id)
		if err != nil {
			return err
		}
		if user == nil {
			return sql.ErrNoRows
		}
		if sampleAccount(user.Email) {
			return ErrSampleAccount
		}
		wasActive := user.IsActive
		if wasActive && user.IsSystemAdmin {
			another, err := db.Table("users").Where("is_system_admin", "=", true).Where("is_active", "=", true).
				Where("id", "<>", id).Exists(tx)
			if err != nil {
				return err
			}
			if !another {
				return ErrLastAdmin
			}
		}
		if err := model.Update(tx, user, db.Values{"is_active": false, "remember_token": nil}); err != nil {
			return err
		}
		if err := revokeTokens(tx, id); err != nil {
			return err
		}
		n, err := revokeSessions(tx, id, "")
		if err != nil {
			return err
		}
		return audit(tx, info, &actor, &id, HesapPasiflestirildi, "user",
			&AuditState{Active: &wasActive}, &AuditState{Active: new(false), RevokedSessions: &n})
	})
}

// Reactivate pasif hesabı yeniden açar. Daha önce etkinleşmiş hesap eski parolasıyla açılır
// (oturumları pasifleştirmede kapatılmıştır); hiç etkinleşmemiş hesaba yeni aktivasyon bağlantısı
// gider ve eskileri geçersiz olur. Bağlantı gönderildiyse linkSent true döner.
func (Kimlik) Reactivate(ctx context.Context, info IstekBilgisi, actor, id int64) (linkSent bool, err error) {
	err = db.Transaction(ctx, func(tx context.Context) error {
		user, err := lockedUser(tx, id)
		if err != nil {
			return err
		}
		if user == nil {
			return sql.ErrNoRows
		}
		if user.IsActive {
			return ErrAlreadyActive
		}
		if user.ActivatedAt == nil {
			if err := revokeActivationTokens(tx, id); err != nil {
				return err
			}
			if err := issueLink(tx, id, user.Email, Activation, 48*time.Hour, false); err != nil {
				return err
			}
			linkSent = true
			return audit(tx, info, &actor, &id, AktivasyonYenilendi, "user", nil, &AuditState{Active: new(false)})
		}
		if err := model.Update(tx, user, db.Values{"is_active": true}); err != nil {
			return err
		}
		return audit(tx, info, &actor, &id, HesapEtkinlestirildi, "user",
			&AuditState{Active: new(false)}, &AuditState{Active: new(true)})
	})
	return linkSent, err
}

type AccountRow struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
	Pending  bool   `json:"pending"`
	// Activated, hesabın daha önce en az bir kez etkinleştiğini belirtir.
	Activated bool `json:"activated"`
}

func (Kimlik) Accounts(ctx context.Context, after int64) ([]AccountRow, error) {
	return db.Table("users").Select("id", "name", "email", "is_active").
		SelectRaw("EXISTS (SELECT 1 FROM auth_tokens WHERE user_id = users.id AND purpose = 'activation' AND used_at IS NULL AND revoked_at IS NULL AND expires_at > ?) AS pending, activated_at IS NOT NULL AS activated", date.Now(ctx)).
		Where("id", ">", after).OrderBy("id").Limit(AuditPageSize + 1).Get[AccountRow](ctx)
}
