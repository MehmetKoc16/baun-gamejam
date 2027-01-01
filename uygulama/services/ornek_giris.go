package services

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

// OrnekHesap giriş sayfasında parolasız açılabilen örnek hesaptır. E-posta ekrana gönderilmez.
type OrnekHesap struct {
	Key   string `json:"key"`
	Role  string `json:"role"`
	Note  string `json:"note"`
	Email string `json:"-"`
}

// Parolasız giriş yalnız bu listeye açıktır; istekten e-posta alınmaz.
var ornekHesaplar = []OrnekHesap{
	{"yonetici", "Yönetici", "Kullanıcılar, denetim kaydı", "yonetici@ornek.edu.tr"},
	{"organizator", "Organizatör", "Başvurular, takımlar, bütçe", "org.mali@ornek.edu.tr"},
	{"egitmen", "Eğitmen", "Eğitimler, yoklama", "egitmen@ornek.edu.tr"},
	{"yardimci-egitmen", "Yardımcı eğitmen", "Atandığı eğitimler", "yardimci.egitmen@ornek.edu.tr"},
	{"juri", "Jüri", "Oyun puanlama", "juri1@ornek.edu.tr"},
	{"katilimci", "Katılımcı", "Takım ve oyun sayfası", "katilimci01@ornek.edu.tr"},
	{"basvuru-sahibi", "Başvuru sahibi", "Kendi başvurusu", "basvuran1@ornek.edu.tr"},
	{"ziyaretci", "Ziyaretçi", "Duvar ve halk oyu", "ziyaretci@ornek.edu.tr"},
}

var ErrSampleAccount = errors.New("Demo sürümünde giriş sayfasındaki örnek hesaplar herkesin kullanımına açıktır; bu işlem onlara uygulanamaz.")

// SampleAccounts demo ortamı dışında boştur.
func SampleAccounts() []OrnekHesap {
	if !DemoOrtami() {
		return nil
	}
	return ornekHesaplar
}

func sampleAccount(email string) bool {
	for _, a := range SampleAccounts() {
		if a.Email == email {
			return true
		}
	}
	return false
}

// SharedAccount, oturumdaki kişinin ortak kullanılan örnek hesapla girip girmediğini bildirir.
func SharedAccount(ctx context.Context) bool {
	user := models.CurrentUser(ctx)
	return user != nil && sampleAccount(user.Email)
}

// guardSampleAccount ortak hesabın bir ziyaretçi tarafından ötekilere kapatılmasını önler.
func guardSampleAccount(ctx context.Context, userID int64) error {
	if !DemoOrtami() {
		return nil
	}
	email, err := db.SelectOne[string](ctx, `SELECT email FROM users WHERE id = ?`, userID)
	if err != nil {
		return err
	}
	if sampleAccount(email) {
		return ErrSampleAccount
	}
	return nil
}

// LoginSample parolasız giriş yapar. Demo kapalıysa ya da anahtar listede yoksa sql.ErrNoRows döner.
func (Kimlik) LoginSample(r *web.Request, key string) error {
	var email string
	for _, a := range SampleAccounts() {
		if a.Key == key {
			email = a.Email
		}
	}
	if email == "" {
		return sql.ErrNoRows
	}
	info := Istekten(r)
	return db.Transaction(r, func(tx context.Context) error {
		id, err := db.SelectOne[int64](tx, `SELECT id FROM users WHERE email = ? AND is_active FOR UPDATE`, email)
		if err != nil {
			return err
		}
		user, err := lockedUser(tx, id)
		if err != nil {
			return err
		}
		if err := audit(tx, info, &id, &id, GirisOrnekHesap, "user", nil, nil); err != nil {
			return err
		}
		return startSession(r.WithContext(tx), user, info)
	})
}

// maskVisitorIP ortak hesaplarda ziyaretçilerin adresini birbirinden gizler: ilk iki bölüm kalır.
func maskVisitorIP(address *string) *string {
	if address == nil || !DemoOrtami() {
		return address
	}
	masked := "gizli"
	if ip, err := netip.ParseAddr(*address); err == nil {
		if ip = ip.Unmap(); ip.Is4() {
			parts := strings.Split(ip.String(), ".")
			masked = parts[0] + "." + parts[1] + ".*.*"
		} else {
			parts := strings.Split(ip.StringExpanded(), ":")
			masked = parts[0] + ":" + parts[1] + ":*"
		}
	}
	return &masked
}
