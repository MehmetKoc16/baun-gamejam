package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
)

func TestSaglikRotasiIkiYuzDoner(t *testing.T) {
	// NEDEN: Yük dengeleyici ve izleme araçları uygulamanın ayakta olduğunu /up ucundan doğrulamalı.
	c := tests.New(t)
	c.Get("/up").AssertOK()
}

func TestGuvenilirVekilBoskenXForwardedForYokSayilir(t *testing.T) {
	// NEDEN: TRUSTED_PROXIES boşken istemcinin gönderdiği X-Forwarded-For başlığı r.IP()'yi değiştirmemeli.
	c := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": ""}))
	c.WithIP("198.51.100.10").
		WithHeader("X-Forwarded-For", "203.0.113.99").
		PostJSON("/giris", girisFormu("yok@ornek.edu.tr", eskiParola)).
		AssertUnprocessable()

	ip, err := db.SelectOne[string](c.Context(),
		"SELECT host(ip_address) FROM audit_logs WHERE action = ? ORDER BY id DESC LIMIT 1",
		services.GirisBasarisiz)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "198.51.100.10" {
		t.Fatalf("beklenen IP 198.51.100.10, kaydedilen %q", ip)
	}
}

func TestGuvenilirVekilTanimliykenXForwardedForKullanilir(t *testing.T) {
	// NEDEN: Güvenilir ters vekil arkasında hız sınırı ve denetim kaydı istemcinin gerçek IP'sini kullanmalı.
	c := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.0.0.0/8"}))
	c.WithIP("10.0.0.5").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		PostJSON("/giris", girisFormu("yok@ornek.edu.tr", eskiParola)).
		AssertUnprocessable()

	ip, err := db.SelectOne[string](c.Context(),
		"SELECT host(ip_address) FROM audit_logs WHERE action = ? ORDER BY id DESC LIMIT 1",
		services.GirisBasarisiz)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.42" {
		t.Fatalf("beklenen istemci IP'si 203.0.113.42, kaydedilen %q", ip)
	}

	c.WithIP("198.51.100.20").
		WithHeader("X-Forwarded-For", "203.0.113.88").
		PostJSON("/giris", girisFormu("yok2@ornek.edu.tr", eskiParola)).
		AssertUnprocessable()

	ip, err = db.SelectOne[string](c.Context(),
		"SELECT host(ip_address) FROM audit_logs WHERE action = ? ORDER BY id DESC LIMIT 1",
		services.GirisBasarisiz)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "198.51.100.20" {
		t.Fatalf("güvenilmeyen kaynakta beklenen IP 198.51.100.20, kaydedilen %q", ip)
	}
}
