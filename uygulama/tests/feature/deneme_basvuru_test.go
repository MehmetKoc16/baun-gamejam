package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestSonTarihtenOnceBasvuruKaydedilir(t *testing.T) {
	// NEDEN: İstanbul'daki son tarihten hemen önce başvuru veritabanına yazılmalı.
	client := tests.New(t).TravelTo(time.Date(2027, time.March, 1, 20, 58, 59, 0, time.UTC))
	user := client.Create(factories.User)
	client.ActingAs(&user).PostJSON("/deneme/basvuru", map[string]string{"etkinlik_kodu": "bahar"}).AssertCreated()
	client.AssertDatabaseHas("deneme_basvurular", db.Values{
		"user_id": user.ID, "etkinlik_kodu": "bahar", "iptal_at": nil, "created_at": client.Now(),
	})
}

func TestSonTarihtenSonraBasvuruReddedilir(t *testing.T) {
	// NEDEN: Saat son tarihi bir saniye geçtiğinde bile yeni satır oluşmamalı.
	client := tests.New(t).TravelTo(time.Date(2027, time.March, 1, 20, 59, 1, 0, time.UTC))
	user := client.Create(factories.User)
	client.ActingAs(&user).PostJSON("/deneme/basvuru", map[string]string{"etkinlik_kodu": "bahar"}).AssertForbidden()
	client.AssertDatabaseEmpty("deneme_basvurular")
}
