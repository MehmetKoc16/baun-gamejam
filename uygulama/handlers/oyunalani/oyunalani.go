package oyunalani

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/services"
)

const (
	SandboxRouteName       = "game.sandbox.file"
	SignedSandboxRouteName = "game.sandbox.signed"

	playTokenLifetime = 10 * time.Minute
)

func isValidBundleKey(s string) bool {
	if len(s) != 48 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// BuildPlayURL bir HTML5 sürümünün index.html başlangıç adresini üretir.
// Yayınlanmamış sürümlerde erişim belirteci sorgu dizesine değil YOLA konur; böylece oyunun
// göreli alt kaynakları (app.js, görseller) aynı belirteci kendiliğinden miras alır.
func BuildPlayURL(r *web.Request, bundleKey string, isPublic bool) string {
	if bundleKey == "" {
		return ""
	}
	var (
		link string
		err  error
	)
	if isPublic {
		link, err = urls.Route(r, SandboxRouteName, "bundle", bundleKey, "path", "index.html")
	} else {
		token := playToken(config.From(r).App.Key, bundleKey, date.Now(r).Add(playTokenLifetime))
		link, err = urls.Route(r, SignedSandboxRouteName, "bundle", bundleKey, "token", token, "path", "index.html")
	}
	if err != nil {
		return ""
	}
	return link
}

// playToken "<bitiş-unix>-<hex HMAC-SHA256(APP_KEY, paket|bitiş)>" biçiminde, pakete bağlı belirteç üretir.
func playToken(key, bundleKey string, expires time.Time) string {
	exp := strconv.FormatInt(expires.Unix(), 10)
	return exp + "-" + hex.EncodeToString(playTokenMAC(key, bundleKey, exp))
}

func playTokenMAC(key, bundleKey, exp string) []byte {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("oyun-alani|" + bundleKey + "|" + exp))
	return mac.Sum(nil)
}

// validPlayToken belirtecin bu pakete ait, değiştirilmemiş ve süresi dolmamış olduğunu doğrular.
// Anahtar döndürme sırasında eski APP_PREVIOUS_KEYS anahtarlarıyla üretilenler de kabul edilir.
func validPlayToken(r *web.Request, bundleKey, token string) bool {
	exp, sig, ok := strings.Cut(token, "-")
	if !ok {
		return false
	}
	at, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || strconv.FormatInt(at, 10) != exp {
		return false
	}
	given, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	app := config.From(r).App
	if app.Key == "" {
		return false
	}
	// Her anahtar denenir; süre, hangisinin eşleştiğini sızdırmaz.
	valid := hmac.Equal(given, playTokenMAC(app.Key, bundleKey, exp))
	for _, key := range app.PreviousKeys {
		if hmac.Equal(given, playTokenMAC(key, bundleKey, exp)) {
			valid = true
		}
	}
	return valid && date.Now(r).Unix() <= at
}

func frameAncestorsDirective(r *web.Request) string {
	sandboxHost := strings.TrimSpace(services.From(r).GameSandboxHost)
	if sandboxHost == "" {
		return "'self'"
	}
	appURL := strings.TrimSpace(config.From(r).App.URL)
	if parsed, err := url.Parse(appURL); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		return "'self' " + parsed.Scheme + "://" + parsed.Host
	}
	return "'self'"
}

// Serve izole HTML5 oyun dosyalarını oturum/CSRF middleware'i olmadan (Set-Cookie göndermeden)
// ve allow-same-origin içermeyen CSP sandbox başlığıyla sunar (Kabul 23).
// Cross-Origin-Resource-Policy: same-origin KONMAZ: sandbox belgenin kökeni opak "null" olduğundan
// tarayıcı app.js gibi alt kaynakları NotSameOrigin diye engeller. İzolasyonu CSP sandbox,
// çerezsiz rota ve frame-ancestors sağlar.
func Serve(r *web.Request) *web.Response {
	bundle := r.PathValue("bundle")
	if !isValidBundleKey(bundle) {
		return web.Abort(http.StatusNotFound)
	}
	relPath, ok := services.CleanHTML5Path(r.PathValue("path"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	contentType, ok := services.HTML5ContentType(relPath)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	info, err := services.From(r).Jam.ResolveHTML5Bundle(r, bundle)
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if token := r.PathValue("token"); token != "" {
		if !validPlayToken(r, bundle, token) {
			return web.Abort(http.StatusForbidden)
		}
	} else if !info.IsPublic {
		return web.Abort(http.StatusForbidden)
	}

	csp := "sandbox allow-scripts allow-pointer-lock; default-src 'self' 'unsafe-inline' 'unsafe-eval' data: blob:; connect-src 'self'; frame-ancestors " + frameAncestorsDirective(r)
	cacheControl := "no-store"
	if info.IsPublic {
		cacheControl = "public, max-age=300"
	}

	// Dosya belleğe alınmadan akıtılır: storage.Get 8 MB'tan büyük .wasm/.data dosyasında hata verir ve
	// her ziyaretçi için ayrı kopya tutar. DiskFile kendi CSP'sini koyduğundan başlıklar sonradan yazılır.
	return web.DiskFile(storage.From(r), services.HTML5BundleStorageKey(bundle, relPath)).
		Then(func(_ *web.Request, res *web.Response) error {
			res.Header.Set("Content-Type", contentType)
			res.Header.Del("Content-Disposition")
			res.Header.Set("Content-Security-Policy", csp)
			res.Header.Set("X-Content-Type-Options", "nosniff")
			res.Header.Set("Referrer-Policy", "no-referrer")
			res.Header.Set("Cache-Control", cacheControl)
			return nil
		})
}
