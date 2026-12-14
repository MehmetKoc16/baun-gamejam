package bootstrap

import "go.laravel.com/web"

// GuvenlikBasliklari, web yanıtlarına rotanın kendisi koymadıysa varsayılan
// Referrer-Policy ekler (ASVS V14.4.6). Daha sıkı değer koyan rotalar (ör. aktivasyon,
// parola sıfırlama, oyun alanı) korunur.
type GuvenlikBasliklari struct{}

func (GuvenlikBasliklari) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res != nil && res.Header.Get("Referrer-Policy") == "" {
		res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	}
	return res
}
