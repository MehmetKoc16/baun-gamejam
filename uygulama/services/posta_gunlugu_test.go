package services

import (
	"strings"
	"testing"

	"go.laravel.com/mail"
)

// NEDEN: Ücretsiz gösterim ortamında başvuru bağlantısı yalnız sunucu günlüğünden alınabiliyor;
// alıcı, konu ve bağlantıyı içeren metin eksiksiz yazılmalı.
func TestDemoPostaAliciKonuVeMetniYazar(t *testing.T) {
	var b strings.Builder
	DemoPostaYaz(&b, &mail.Email{
		To:      []mail.Address{{Email: "aday@ornek.edu.tr"}},
		Subject: "Başvuru bağlantınız",
		Text:    "Bağlantı: https://ornek.test/etkinlikler/x/basvuru/dogrula?token=abc\n",
	})
	cikti := b.String()
	for _, beklenen := range []string{"aday@ornek.edu.tr", "Başvuru bağlantınız", "basvuru/dogrula?token=abc", "[/demo posta]"} {
		if !strings.Contains(cikti, beklenen) {
			t.Fatalf("çıktıda %q yok:\n%s", beklenen, cikti)
		}
	}
}

// NEDEN: Gösterim günlüğüne yalnız başvuru bağlantısı düşmeli; parola sıfırlama/aktivasyon
// (IdentityMail) ve davet gibi e-postaların bağlantıları günlükte görünmemeli.
func TestDemoGunlugeYalnizBasvuruErisimEpostasiYazilir(t *testing.T) {
	durumlar := []struct {
		ad       string
		email    *mail.Email
		beklenen bool
	}{
		{"başvuru (değer)", &mail.Email{Mailable: ApplicantAccessMail{}}, true},
		{"başvuru (kuyruktan, yalnız ad)", &mail.Email{MailableName: "services.ApplicantAccessMail"}, true},
		{"başvuru (işaretçi adı)", &mail.Email{MailableName: "*services.ApplicantAccessMail"}, true},
		{"kimlik (parola/aktivasyon)", &mail.Email{MailableName: "services.IdentityMail"}, false},
		{"davet", &mail.Email{MailableName: "services.InvitationMail"}, false},
		{"başvuru onayı", &mail.Email{MailableName: "services.ApplicantConfirmationMail"}, false},
		{"adsız", &mail.Email{}, false},
	}
	for _, d := range durumlar {
		if got := DemoGunlugeYazilir(d.email); got != d.beklenen {
			t.Errorf("%s: %v bekleniyordu, %v geldi", d.ad, d.beklenen, got)
		}
	}
}
