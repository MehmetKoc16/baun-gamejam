package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestDenemeSayfasiInertiaProplariniDondurur(t *testing.T) {
	// NEDEN: Inertia doğru React bileşenini ve veritabanından gelen sayısal prop'u çözümlemeli.
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := db.Table("deneme_basvurular").Insert(client.Context(), db.Values{
		"user_id": user.ID, "etkinlik_kodu": "bahar",
	}); err != nil {
		t.Fatal(err)
	}
	client.Get("/deneme/sayfa").AssertOK().AssertInertia("deneme/Sayfa").
		AssertProp("baslik", "Game Jam Başvuruları").AssertProp("basvuruSayisi", 1)
}
