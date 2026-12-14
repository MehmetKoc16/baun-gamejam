package feature_test

import (
	"testing"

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
