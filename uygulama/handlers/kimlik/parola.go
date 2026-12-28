package kimlik

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/validation"
)

// commonPasswordRoots harf dışı karakterler atılınca geriye kalan, sık kullanılan parola kökleridir.
// Sızmış parola listesinin yerini tutmaz; dış servise parola özeti göndermeden en kolay tahminleri eler.
var commonPasswordRoots = map[string]bool{
	"": true, "password": true, "passw": true, "parola": true, "sifre": true, "sifrem": true, "parolam": true,
	"qwerty": true, "qwertyuiop": true, "qwertyuiopasdfghjkl": true, "asdfghjkl": true, "zxcvbnm": true, "qazwsx": true, "qwe": true,
	"abc": true, "abcdefghij": true, "admin": true, "administrator": true, "yonetici": true, "letmein": true, "welcome": true,
	"iloveyou": true, "seniseviyorum": true, "galatasaray": true, "fenerbahce": true, "besiktas": true,
	"trabzonspor": true, "istanbul": true, "ankara": true, "balikesir": true, "universite": true,
	"gamejam": true, "oyunkampi": true, "changeme": true, "default": true, "deneme": true, "test": true,
}

var turkishToASCII = strings.NewReplacer("ç", "c", "ğ", "g", "ı", "i", "i̇", "i", "ö", "o", "ş", "s", "ü", "u")

type uncommonPassword struct{}

func (uncommonPassword) Validate(_ context.Context, field validation.Field) error {
	if password := field.String(); password != "" && isCommonPassword(password) {
		return field.Fail("Bu parola çok kolay tahmin edilir; daha özgün bir parola seçin.")
	}
	return nil
}

func isCommonPassword(password string) bool {
	normalized := turkishToASCII.Replace(strings.ToLower(password))
	letters := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, normalized)
	return commonPasswordRoots[letters] || strings.Trim(normalized, string([]rune(normalized)[:1])) == ""
}
