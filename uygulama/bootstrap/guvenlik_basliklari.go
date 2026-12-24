package bootstrap

import (
	"crypto/rand"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// GuvenlikBasliklari, web yanıtlarına varsayılan güvenlik başlıklarını ekler. Rotanın kendi
// koyduğu daha sıkı değer (ör. aktivasyonda Referrer-Policy, medyada CSP) korunur.
//
//   - Content-Security-Policy: her istekte değişen nonce; sayfaya sızan bir <script> ya da
//     olay niteliği (onclick) çalışmaz. 'strict-dynamic' yalnız nonce'lu betiklerin yüklediği
//     modüllere izin verir; aynı kökenden sunulan yüklenmiş dosyalar betik olarak kullanılamaz.
//   - Strict-Transport-Security: yalnız APP_URL https iken; yerelde http çalışmayı bozmasın.
//   - Referrer-Policy: tam adres dış sitelere gitmesin (ASVS V14.4.6).
type GuvenlikBasliklari struct {
	// CerceveKaynagi, HTML5 oyunların ayrı alan adındaki kökenidir (yoksa boş).
	CerceveKaynagi string
	// BaglantiKaynaklari, 'self' dışında izin verilen WebSocket/HTTP hedefleridir.
	BaglantiKaynaklari []string
}

func (g GuvenlikBasliklari) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()
	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))
	if res == nil {
		return res
	}
	if res.Header.Get("Referrer-Policy") == "" {
		res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	}
	if res.Header.Get("Content-Security-Policy") == "" {
		res.Header.Set("Content-Security-Policy", g.politika(nonce))
	}
	if strings.HasPrefix(config.From(r).App.URL, "https://") {
		res.Header.Set("Strict-Transport-Security", "max-age=31536000")
	}
	return res
}

func (g GuvenlikBasliklari) politika(nonce string) string {
	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'nonce-" + nonce + "' 'strict-dynamic'",
		// Satır içi stil nitelikleri (tema renkleri, ilerleme çubuğu) kullanılıyor.
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
		"font-src 'self' https://fonts.gstatic.com",
		"img-src 'self' data: blob:",
		strings.TrimSpace("connect-src 'self' " + strings.Join(g.BaglantiKaynaklari, " ")),
		strings.TrimSpace("frame-src 'self' " + g.CerceveKaynagi),
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'self'",
	}, "; ")
}

// yeniGuvenlikBasliklari izin listesini yapılandırmadan kurar.
func yeniGuvenlikBasliklari(cfg *config.Config, oyunAlani, reverbHost, reverbScheme, reverbPort string) GuvenlikBasliklari {
	var g GuvenlikBasliklari
	if oyunAlani != "" {
		scheme := "https"
		if u, err := url.Parse(cfg.App.URL); err == nil && u.Scheme != "" {
			scheme = u.Scheme
		}
		g.CerceveKaynagi = scheme + "://" + oyunAlani
	}
	if reverbHost != "" {
		ws := "wss"
		if reverbScheme == "http" {
			ws = "ws"
		}
		hedef := ws + "://" + reverbHost
		if reverbPort != "" {
			hedef += ":" + reverbPort
		}
		g.BaglantiKaynaklari = append(g.BaglantiKaynaklari, hedef)
	}
	if cfg.App.Env == "local" {
		// Vite geliştirme sunucusu (sıcak yenileme) ayrı portta çalışır.
		g.BaglantiKaynaklari = append(g.BaglantiKaynaklari, "http://localhost:*", "ws://localhost:*")
	}
	return g
}
