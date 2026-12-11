package oyunalani

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/services"
)

const SandboxRouteName = "game.sandbox.file"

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
// Yayınlanmamış sürümler için 10 dakikalık imzalı URL üretilir.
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
		link, err = urls.TemporarySignedRoute(r, SandboxRouteName, 10*time.Minute, "bundle", bundleKey, "path", "index.html")
	}
	if err != nil {
		return ""
	}
	return link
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

	if !info.IsPublic && !r.HasValidSignature() {
		return web.Abort(http.StatusForbidden)
	}

	data, err := storage.From(r).Get(r, services.HTML5BundleStorageKey(bundle, relPath))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	csp := "sandbox allow-scripts allow-pointer-lock; default-src 'self' 'unsafe-inline' 'unsafe-eval' data: blob:; connect-src 'self'; frame-ancestors " + frameAncestorsDirective(r)
	cacheControl := "no-store"
	if info.IsPublic {
		cacheControl = "public, max-age=300"
	}

	return (&web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {contentType}},
		Body:   data,
	}).
		WithHeader("Content-Security-Policy", csp).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cross-Origin-Resource-Policy", "same-origin").
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("Cache-Control", cacheControl)
}
