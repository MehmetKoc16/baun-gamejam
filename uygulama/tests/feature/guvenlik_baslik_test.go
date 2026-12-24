package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/config"

	"app/tests"
)

func TestGuvenlikVarsayilanReferrerPolicyTumSayfalarda(t *testing.T) {
	// NEDEN: Genel sayfalarda Referrer-Policy olmazsa tarayıcı tam adresi (ör. etkinlik ve
	// oyun yolları) dış sitelere gönderebilir (ASVS V14.4.6). Daha sıkı değer koyan rotalar
	// (parola sıfırlama gibi) kendi değerini korur.
	client := tests.New(t)

	client.Get("/").AssertOK().AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin")
	client.Get("/giris").AssertOK().AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin")
}

func TestGuvenlikCSPNonceHerIstekteDegisirVeSayfaBetiklerindeVar(t *testing.T) {
	// NEDEN: Kullanıcı metninden sızan bir <script> çalışmamalı. Politika 'unsafe-inline' içermemeli,
	// nonce tahmin edilememeli ve sayfanın kendi betikleri nonce taşımalı (yoksa sayfa boş açılır).
	client := tests.New(t)
	nonceAl := regexp.MustCompile(`script-src 'nonce-([^']+)' 'strict-dynamic'`)
	onceki := ""
	for _, path := range []string{"/", "/giris", "/etkinlikler"} {
		res := client.Get(path).AssertOK()
		csp := res.Header.Get("Content-Security-Policy")
		m := nonceAl.FindStringSubmatch(csp)
		if m == nil {
			t.Fatalf("%s: betik politikası beklenmedik: %q", path, csp)
		}
		if m[1] == onceki {
			t.Fatalf("%s: nonce önceki istekle aynı", path)
		}
		onceki = m[1]
		for _, parca := range []string{"object-src 'none'", "base-uri 'none'", "form-action 'self'", "frame-ancestors 'self'"} {
			if !strings.Contains(csp, parca) {
				t.Errorf("%s: politikada %q yok", path, parca)
			}
		}
	}
	res := client.Get("/")
	nonce := nonceAl.FindStringSubmatch(res.Header.Get("Content-Security-Policy"))[1]
	res.AssertSeeHTML(`<script type="importmap" nonce="` + nonce + `">`).
		AssertSeeHTML(`<script type="module" nonce="` + nonce + `"`)
}

func TestGuvenlikHSTSYalnizHTTPSAdresteGonderilir(t *testing.T) {
	// NEDEN: Canlıda HSTS başlığı yoktu (Render eklemiyor). Yerel http çalışmasında gönderilirse
	// tarayıcı localhost'u https'e zorlar; bu yüzden APP_URL'e bağlıdır.
	client := tests.New(t)
	cfg := config.From(client.Context())
	eski := cfg.App.URL
	t.Cleanup(func() { cfg.App.URL = eski })

	cfg.App.URL = "http://localhost"
	if h := client.Get("/giris").AssertOK().Header.Get("Strict-Transport-Security"); h != "" {
		t.Fatalf("http adreste HSTS gönderildi: %q", h)
	}
	cfg.App.URL = "https://localhost"
	client.Get("/giris").AssertOK().AssertHeader("Strict-Transport-Security", "max-age=31536000")
}
