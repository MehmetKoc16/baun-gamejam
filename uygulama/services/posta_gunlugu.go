package services

import (
	"context"
	"errors"
	"os"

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
	return nil
}
