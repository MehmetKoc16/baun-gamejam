package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/web"

	"app/models"
)

const (
	ApplicantSessionKey = "applicant_session"
	ApplicantTokenTTL   = 30 * time.Minute
	ApplicantSessionTTL = 2 * time.Hour
)

var (
	ErrApplicationEmailDisabled = errors.New("Bu etkinlik için başvuru e-posta doğrulaması yapılandırılmamış.")
)

type ApplicantSession struct {
	EventID         int64  `json:"event_id"`
	StudentID       int64  `json:"student_id"`
	UniversityEmail string `json:"university_email"`
	ExpiresAt       int64  `json:"expires_at"`
}

type ApplicantAccessMail struct {
	EventName string
	Link      string
}

func (m ApplicantAccessMail) Build() laravelmail.Message {
	return laravelmail.Message{
		Subject: m.EventName + " — Başvuru doğrulama bağlantısı",
		Text:    m.EventName + " başvuru formuna erişmek için aşağıdaki tek kullanımlık bağlantıyı 30 dakika içinde açın.\n\n" + m.Link,
	}
}

type ApplicantConfirmationMail struct {
	EventName  string
	Updated    bool
	StatusLink string
}

func (m ApplicantConfirmationMail) Build() laravelmail.Message {
	subject := m.EventName + " — Başvurunuz alındı"
	body := m.EventName + " için başvurunuz kaydedildi."
	if m.Updated {
		subject = m.EventName + " — Başvurunuz güncellendi"
		body = m.EventName + " için başvurunuz güncellendi."
	}
	return laravelmail.Message{
		Subject: subject,
		Text:    body + "\n\nBaşvuru durumunuzu takip etmek için:\n" + m.StatusLink,
	}
}

func (Basvuru) AllowedEmailDomains(ctx context.Context, eventID int64) ([]string, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings WHERE event_id = ? AND setting_key = 'izinli_eposta_alanlari'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var domains []string
	if err := json.Unmarshal([]byte(raw), &domains); err != nil {
		return nil, err
	}
	clean := make([]string, 0, len(domains))
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSpace(d))
		if d != "" {
			clean = append(clean, d)
		}
	}
	return clean, nil
}

// DemoOrtami, veritabanı her açılışta örnek veriyle baştan kurulan (DEMO_SIFIRLA) gösterim
// ortamını bildirir. Gerçek kayıt tutan bir kurulumda bu değer hiçbir zaman açık olmaz.
func DemoOrtami() bool {
	return os.Getenv("DEMO_SIFIRLA") == "true"
}

// RequestAccess tek kullanımlık başvuru bağlantısını e-postayla gönderir. Dönen yol yalnız e-postanın
// dışarı çıkmadığı demo ortamında doludur; bir hesaba ait adreste (hesabın kendisi değilse) boş kalır.
func (b Basvuru) RequestAccess(ctx context.Context, slug, rawEmail string) (string, error) {
	event, err := b.findPublicEvent(ctx, slug)
	if err != nil {
		return "", err
	}
	domains, err := b.AllowedEmailDomains(ctx, event.ID)
	if err != nil {
		return "", err
	}
	if len(domains) == 0 {
		return "", ErrApplicationEmailDisabled
	}

	email := NormalizeEmail(rawEmail)
	_, domain, ok := strings.Cut(email, "@")
	if !ok || !slices.Contains(domains, domain) {
		// Alan adı izinli değilse sessizce dön; yanıt her durumda aynı kalır.
		return "", nil
	}

	var path string
	err = db.Transaction(ctx, func(tx context.Context) error {
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return err
		}
		token := base64.RawURLEncoding.EncodeToString(raw[:])
		digest := sha256.Sum256([]byte(token))
		now := date.Now(tx)
		if _, err := db.Exec(tx, `INSERT INTO applicant_access_tokens (event_id, university_email, token_digest, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?)`, event.ID, email, digest[:], now, now.Add(ApplicantTokenTTL)); err != nil {
			return err
		}

		base := strings.TrimRight(config.From(tx).App.URL, "/")
		path = "/etkinlikler/" + event.Slug + "/basvuru/dogrula#" + token
		msg := ApplicantAccessMail{EventName: event.Name, Link: base + path}
		queueCtx := db.From(tx).AsCommitted().Context(tx)
		return laravelmail.To(laravelmail.Addr(email)).OnConnection(IdentityQueue).Queue(queueCtx, msg)
	})
	if err != nil || !DemoOrtami() {
		return "", err
	}
	owned, err := emailBelongsToOtherAccount(ctx, email)
	if err != nil || owned {
		return "", err
	}
	return path, nil
}

func emailBelongsToOtherAccount(ctx context.Context, email string) (bool, error) {
	var viewer int64
	if user := models.CurrentUser(ctx); user != nil {
		viewer = user.ID
	}
	return db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = ? AND id <> ?)
		OR EXISTS (SELECT 1 FROM students WHERE university_email = ? AND user_id IS NOT NULL AND user_id <> ?)`,
		email, viewer, email, viewer)
}

// AccountApplicant oturum açmış kullanıcının hesabına bağlı başvuruyu bulur; yalnız okuma içindir.
func (Basvuru) AccountApplicant(ctx context.Context, eventID int64) (ApplicantSession, bool, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return ApplicantSession{}, false, nil
	}
	rows, err := db.Select[ApplicantSession](ctx, `SELECT a.event_id, s.id AS student_id, s.university_email, 0::bigint AS expires_at
		FROM students s JOIN applications a ON a.student_id = s.id
		WHERE s.user_id = ? AND a.event_id = ?`, user.ID, eventID)
	if err != nil || len(rows) == 0 {
		return ApplicantSession{}, false, err
	}
	return rows[0], true, nil
}

func (b Basvuru) ConsumeAccess(r *web.Request, slug, token string) (ApplicantSession, error) {
	event, err := b.findPublicEvent(r, slug)
	if err != nil {
		return ApplicantSession{}, err
	}
	digest := sha256.Sum256([]byte(token))
	var sess ApplicantSession
	err = db.Transaction(r, func(tx context.Context) error {
		now := date.Now(tx)
		email, err := db.SelectOne[string](tx, `UPDATE applicant_access_tokens SET used_at = ?
			WHERE event_id = ? AND token_digest = ? AND used_at IS NULL AND expires_at > ?
			RETURNING university_email`, now, event.ID, digest[:], now)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrToken
		}
		if err != nil {
			return err
		}
		studentID, err := db.SelectOne[int64](tx, `INSERT INTO students (university_email, email_verified_at)
			VALUES (?, ?) ON CONFLICT (university_email)
			DO UPDATE SET email_verified_at = COALESCE(students.email_verified_at, EXCLUDED.email_verified_at)
			RETURNING id`, email, now)
		if err != nil {
			return err
		}
		sess = ApplicantSession{
			EventID:         event.ID,
			StudentID:       studentID,
			UniversityEmail: email,
			ExpiresAt:       now.Add(ApplicantSessionTTL).Unix(),
		}
		return nil
	})
	if err != nil {
		return ApplicantSession{}, err
	}
	r.Session().Regenerate()
	r.Session().Put(ApplicantSessionKey, sess)
	return sess, nil
}

func CurrentApplicantSession(r *web.Request) (*ApplicantSession, bool) {
	sess, ok := r.Session().Value[ApplicantSession](ApplicantSessionKey)
	if !ok || sess.EventID <= 0 || sess.StudentID <= 0 || sess.UniversityEmail == "" {
		return nil, false
	}
	if date.Now(r).Unix() >= sess.ExpiresAt {
		r.Session().Forget(ApplicantSessionKey)
		return nil, false
	}
	return &sess, true
}
