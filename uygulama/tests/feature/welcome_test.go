package feature_test

import (
	"testing"

	"app/tests"
)

func TestAnaSayfaAciliyor(t *testing.T) {
	// NEDEN: Ziyaretçi giriş yapmadan Game Jam ana sayfasına erişebilmeli.
	client := tests.New(t)
	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestMisafireKullaniciBilgisiNullGider(t *testing.T) {
	// NEDEN: Boş nesne ({}) istemcide "girişli" sayılıyor ve misafire Çıkış/Oturumlar menüsü gösteriliyordu.
	client := tests.New(t)
	client.Get("/giris").AssertOK().AssertProp("user", nil)
}
