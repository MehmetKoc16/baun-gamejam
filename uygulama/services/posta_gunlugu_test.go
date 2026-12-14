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
