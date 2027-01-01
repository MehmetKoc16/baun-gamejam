package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func (Kimlik) Login(r *web.Request, email, password string) error {
	info := Istekten(r)
	email = NormalizeEmail(email)
	source := sha256.Sum256([]byte(info.IP))
	principal := sha256.Sum256([]byte(email))
	var rejected error
	err := db.Transaction(r, func(tx context.Context) error {
		// Aynı IP'nin eşzamanlı denemeleri sayma ve kaydetme adımlarını atlayamaz.
		if _, err := db.Exec(tx, `SELECT pg_advisory_xact_lock(78143, hashtext(?))`, info.IP); err != nil {
			return err
		}
		now := date.Now(tx)
		counts, err := db.SelectOne[struct{ Total, Pair int }](tx, `SELECT count(*) AS total,
			count(*) FILTER (WHERE principal_digest = ?) AS pair FROM login_attempts
			WHERE source_digest = ? AND NOT succeeded AND attempted_at > ?`,
			principal[:], source[:], now.Add(-time.Minute))
		if err != nil {
			return err
		}
		if counts.Total >= 20 || counts.Pair >= 5 {
			rejected = ErrThrottled
			return audit(tx, info, nil, nil, GirisSinirlandi, "user", nil, nil)
		}
		user, err := model.Query[models.User]().Where("email", "=", email).LockForUpdate().First(tx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var passwordHash string
		var target *int64
		if err == nil {
			target = &user.ID
			if user.IsActive {
				passwordHash = user.Password
			}
		}
		ok := hash.From(tx).CheckLogin(password, passwordHash)
		if err := db.Table("login_attempts").Insert(tx, db.Values{
			"principal_digest": principal[:], "source_digest": source[:], "succeeded": ok, "attempted_at": now,
		}); err != nil {
			return err
		}
		if !ok {
			rejected = ErrCredentials
			return audit(tx, info, nil, target, GirisBasarisiz, "user", nil, nil)
		}
		if err := audit(tx, info, target, target, GirisBasarili, "user", nil, nil); err != nil {
			return err
		}
		return startSession(r.WithContext(tx), &user, info)
	})
	if err != nil {
		return err
	}
	return rejected
}

func (Kimlik) Logout(r *web.Request) error {
	id := models.CurrentUser(r).ID
	info := Istekten(r)
	return db.Transaction(r, func(tx context.Context) error {
		if _, err := activeSessionUser(tx, id, r.Session().ID()); err != nil {
			return err
		}
		if _, err := sessionRows(tx, id).Where("id", "=", r.Session().ID()).Delete(tx); err != nil {
			return err
		}
		reference := sessionReference(r.Session().ID())
		if err := audit(tx, info, &id, &id, CikisYapildi, "session", &AuditState{SessionReference: &reference}, nil); err != nil {
			return err
		}
		return auth.Logout(r.WithContext(tx))
	})
}

func (Kimlik) ChangePassword(r *web.Request, current, password string) error {
	id := models.CurrentUser(r).ID
	info := Istekten(r)
	return db.Transaction(r, func(tx context.Context) error {
		user, err := activeSessionUser(tx, id, r.Session().ID())
		if err != nil {
			return err
		}
		// Ortak hesapta parola denenemez: doğru tahmin öteki örnek hesapların parolasını da ele verirdi.
		if sampleAccount(user.Email) {
			return ErrSampleAccount
		}
		if !hash.Check(current, user.Password) {
			return ErrCurrentPassword
		}
		n, err := revokeSessions(tx, id, "")
		if err != nil {
			return err
		}
		if err := revokeTokens(tx, id); err != nil {
			return err
		}
		n = max(n-1, 0)
		if err := audit(tx, info, &id, &id, ParolaDegistirildi, "user", nil, &AuditState{RevokedSessions: &n}); err != nil {
			return err
		}
		hashed, err := hash.Make(tx, password)
		if err != nil {
			return err
		}
		if err := model.Update(tx, user, db.Values{"password": hashed, "remember_token": nil}); err != nil {
			return err
		}
		return startSession(r.WithContext(tx), user, info)
	})
}

func sessionRows(ctx context.Context, userID int64) *db.Query {
	return db.Table(config.From(ctx).Session.Table).Where("user_id", "=", userID)
}

func activeSessionRows(ctx context.Context, userID int64) *db.Query {
	return sessionRows(ctx, userID).Where("last_activity", ">=", date.Now(ctx).Add(-config.From(ctx).Session.Lifetime))
}

func activeSessionUser(ctx context.Context, userID int64, current string) (*models.User, error) {
	user, err := lockedUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, auth.ErrUnauthenticated
	}
	exists, err := activeSessionRows(ctx, userID).Where("id", "=", current).Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, auth.ErrUnauthenticated
	}
	return user, nil
}

func revokeSessions(ctx context.Context, userID int64, except string) (int64, error) {
	q := sessionRows(ctx, userID)
	if except != "" {
		q = q.Where("id", "<>", except)
	}
	return q.Delete(ctx)
}

type SessionRow struct {
	ID           string    `json:"-"`
	Reference    string    `json:"reference"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current"`
}

func (Kimlik) Sessions(ctx context.Context, userID int64, current string) ([]SessionRow, error) {
	rows, err := activeSessionRows(ctx, userID).Select("id", "ip_address", "user_agent", "last_activity").
		OrderByRaw("id = ? DESC", current).OrderByDesc("last_activity").OrderBy("id").Limit(50).Get[SessionRow](ctx)
	for i := range rows {
		rows[i].Reference = sessionReference(rows[i].ID)
		rows[i].Current = rows[i].ID == current
		if !rows[i].Current {
			rows[i].IPAddress = maskVisitorIP(rows[i].IPAddress)
		}
	}
	return rows, err
}

func (Kimlik) CloseSessions(r *web.Request, reference string) (bool, error) {
	id := models.CurrentUser(r).ID
	current := r.Session().ID()
	info := Istekten(r)
	closeCurrent := reference == sessionReference(current)
	err := db.Transaction(r, func(tx context.Context) error {
		user, err := activeSessionUser(tx, id, current)
		if err != nil {
			return err
		}
		if !closeCurrent && sampleAccount(user.Email) {
			return ErrSampleAccount
		}

		var n int64
		if reference == "" {
			n, err = revokeSessions(tx, id, current)
		} else {
			n, err = activeSessionRows(tx, id).
				WhereRaw("encode(sha256(convert_to(id, 'UTF8')), 'hex') = ?", reference).Delete(tx)
			if err == nil && n == 0 {
				return sql.ErrNoRows
			}
		}
		if err != nil {
			return err
		}
		state := &AuditState{RevokedSessions: &n}
		if reference != "" {
			state.SessionReference = &reference
		}
		if err := audit(tx, info, &id, &id, OturumKapatildi, "session", nil, state); err != nil {
			return err
		}
		if closeCurrent {
			return auth.Logout(r.WithContext(tx))
		}
		return nil
	})
	return closeCurrent, err
}

func startSession(r *web.Request, user *models.User, info IstekBilgisi) error {
	if err := auth.Login(r, user, false); err != nil {
		return err
	}
	return db.Table(config.From(r).Session.Table).Insert(r, db.Values{
		"id": r.Session().ID(), "user_id": user.ID, "payload": "",
		"last_activity": date.Now(r), "ip_address": info.IP, "user_agent": info.UserAgent,
	})
}

func sessionReference(id string) string {
	digest := sha256.Sum256([]byte(id))
	return hex.EncodeToString(digest[:])
}
