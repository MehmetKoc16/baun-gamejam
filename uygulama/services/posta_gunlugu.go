package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

// PrivateMailLog, "log" posta sürücüsünün yerel posta kutusudur.
type PrivateMailLog struct{}

func (PrivateMailLog) Send(ctx context.Context, email *mail.Email) error {
	dir := config.From(ctx).App.StoragePath("app", "private", "kimlik-postalari")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.New("özel posta dizini oluşturulamadı")
	}
	message, err := email.MIME(ctx)
	if err != nil {
		return errors.New("kimlik e-postası hazırlanamadı")
	}
	file, err := os.CreateTemp(dir, "iletisim-*.eml")
	if err != nil {
		return errors.New("özel posta dosyası açılamadı")
	}
	_, writeErr := file.Write(message)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(file.Name())
		return errors.New("özel posta dosyası yazılamadı")
	}
	// Ücretsiz gösterim ortamında (Render, kabuk erişimi yok) dosyaya ulaşılamaz; açıkça
	// istenirse YALNIZ başvuru erişim e-postasının metni sunucu günlüğüne de yazılır ki başvuru
	// bağlantısı günlüğü görebilen hesap sahibince açılabilsin. Parola sıfırlama, aktivasyon,
	// davet ve bildirim e-postaları günlüğe düşmez. Varsayılan kapalı.
	if os.Getenv("POSTA_GUNLUGE_YAZ") == "true" && DemoGunlugeYazilir(email) {
		DemoPostaYaz(os.Stderr, email)
	}
	return nil
}

// DemoGunlugeYazilir, e-postanın başvuru erişim e-postası olup olmadığını türünden anlar
// (konu metnine bakılmaz). Kuyruktan gelen e-postada Mailable boş olur; tür adı korunur.
func DemoGunlugeYazilir(email *mail.Email) bool {
	switch email.Mailable.(type) {
	case ApplicantAccessMail, *ApplicantAccessMail:
		return true
	}
	return strings.TrimPrefix(email.MailableName, "*") == "services.ApplicantAccessMail"
}

// DemoPostaYaz, e-postanın alıcı, konu ve düz metin gövdesini tek blok halinde yazar.
func DemoPostaYaz(w io.Writer, email *mail.Email) {
	alicilar := make([]string, 0, len(email.To))
	for _, a := range email.To {
		alicilar = append(alicilar, a.Email)
	}
	fmt.Fprintf(w, "----- [demo posta] kime: %s | konu: %s -----\n%s\n----- [/demo posta] -----\n",
		strings.Join(alicilar, ", "), email.Subject, strings.TrimSpace(email.Text))
}
