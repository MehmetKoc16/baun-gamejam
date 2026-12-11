package feature_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const denemeParolasi = "GameJam-2027-parola"

func TestDogruParolaOturumAcarVeCikisOturumuKapatir(t *testing.T) {
	// NEDEN: Profil yalnızca geçerli oturumla açılmalı ve çıkıştan sonra kapanmalı.
	client := tests.New(t)
	user := denemeKullanicisi(t, client)
	client.GetJSON("/deneme/profil").AssertUnauthorized()
	client.PostJSON("/deneme/giris", map[string]string{"email": user.Email, "password": denemeParolasi}).AssertNoContent()
	client.GetJSON("/deneme/profil").AssertOK().AssertJSON(map[string]int64{"id": user.ID})
	client.PostJSON("/deneme/cikis", nil).AssertNoContent()
	client.GetJSON("/deneme/profil").AssertUnauthorized()
}

func TestYanlisParolaOturumAcmaz(t *testing.T) {
	// NEDEN: Geçersiz kimlik bilgileri korumalı profile erişim vermemeli.
	client := tests.New(t)
	user := denemeKullanicisi(t, client)
	client.PostJSON("/deneme/giris", map[string]string{"email": user.Email, "password": "yanlış parola"}).
		AssertUnprocessable().AssertInvalid("email")
	client.GetJSON("/deneme/profil").AssertUnauthorized()
}

func TestDigerCihazKapanirkenMevcutOturumSuruyor(t *testing.T) {
	// NEDEN: İptal işlemi diğer cihazı etkilemeli ve çağıranın erişimini sürdürmeli.
	client := tests.New(t)
	digerCihaz := client.NewBrowser()
	user := denemeKullanicisi(t, client)
	giris := map[string]string{"email": user.Email, "password": denemeParolasi}
	digerCihaz.PostJSON("/deneme/giris", giris).AssertNoContent()
	client.PostJSON("/deneme/giris", giris).AssertNoContent()
	digerCihaz.GetJSON("/deneme/profil").AssertOK()

	client.PostJSON("/deneme/diger-oturumlari-kapat", map[string]string{"password": "yanlış parola"}).
		AssertUnprocessable().AssertInvalid("password")
	digerCihaz.GetJSON("/deneme/profil").AssertOK()
	client.PostJSON("/deneme/diger-oturumlari-kapat", map[string]string{"password": denemeParolasi}).AssertNoContent()
	digerCihaz.GetJSON("/deneme/profil").AssertUnauthorized()
	client.GetJSON("/deneme/profil").AssertOK().AssertJSON(map[string]int64{"id": user.ID})
}

func TestAltinciGirisDenemesiHizSinirinaTakilir(t *testing.T) {
	// NEDEN: Aynı istemcinin dakikadaki altıncı isteği 429 almalı.
	client := tests.New(t).FreezeSecond()
	user := denemeKullanicisi(t, client)
	giris := map[string]string{"email": user.Email, "password": "yanlış parola"}
	for range 5 {
		client.PostJSON("/deneme/giris", giris).AssertUnprocessable()
	}
	client.PostJSON("/deneme/giris", giris).AssertTooManyRequests()
}

func denemeKullanicisi(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()
	hashed, err := hash.Make(client.Context(), denemeParolasi)
	if err != nil {
		t.Fatal(err)
	}
	return client.Create(factories.User.State(func(_ *factory.Faker, user *models.User) {
		user.Password = hashed
	}))
}
