package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/services"
	"app/tests"
)

func TestSonAktifYoneticiPasiflestirilemez(t *testing.T) {
	// NEDEN: Tek yönetici kendini pasifleştirince sistem yöneticisiz kalıyor, ilk yönetici komutu da
	// "zaten var" diyerek yenisini kurmuyordu; kurtarma yalnız veritabanına elle müdahaleyle olurdu.
	c := tests.New(t)
	admin := kullanici(t, c, "tek-yonetici", true, true)
	kullanici(t, c, "pasif-yonetici", false, true)
	girisYap(c, admin.Email, eskiParola)
	yol := fmt.Sprintf("/yonetim/kullanicilar/%d/pasiflestir", admin.ID)

	c.PostJSON(yol, nil).AssertUnprocessable()
	c.AssertDatabaseHas("users", db.Values{"id": admin.ID, "is_active": true})
	c.Get("/yonetim/kullanicilar").AssertOK()

	kullanici(t, c, "ikinci-yonetici", true, true)
	c.Post(yol, nil).AssertRedirect("/giris")
	c.AssertDatabaseHas("users", db.Values{"id": admin.ID, "is_active": false})
}

func TestPasifHesapYenidenEtkinlesirVeEskiParolasiylaGirer(t *testing.T) {
	// NEDEN: Pasifleştirme geri alınamıyordu ve aynı e-postayla yeni hesap da açılamıyordu.
	c := tests.New(t)
	admin := kullanici(t, c, "yonetici", true, true)
	u := kullanici(t, c, "geri-gelen", true, false)
	if _, err := db.Exec(c.Context(), `UPDATE users SET activated_at = now() WHERE id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	girisYap(c, admin.Email, eskiParola)
	yol := fmt.Sprintf("/yonetim/kullanicilar/%d", u.ID)

	c.PostJSON(yol+"/etkinlestir", nil).AssertUnprocessable()
	c.Post(yol+"/pasiflestir", nil).AssertRedirect("/yonetim/kullanicilar")
	c.NewBrowser().PostJSON("/giris", girisFormu(u.Email, eskiParola)).AssertUnprocessable()
	c.Post(yol+"/etkinlestir", nil).AssertRedirect("/yonetim/kullanicilar")
	girisYap(c.NewBrowser(), u.Email, eskiParola)
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.HesapEtkinlestirildi, "actor_user_id": admin.ID, "resource_id": u.ID})
	c.Post("/yonetim/kullanicilar/999999/etkinlestir", nil).AssertNotFound()
}

func TestSuresiDolanAktivasyonYenilenirVeEskiBaglantiOlur(t *testing.T) {
	// NEDEN: 48 saatlik bağlantıyı kaçıran kullanıcıya yenisi gönderilemiyordu. Yenileme eskisini
	// geçersiz kılmalı; hesap yönetici tıklayınca değil, kullanıcı parolasını belirleyince açılmalı.

	c := tests.New(t)
	epostalar := mailtest.New(c)
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	u := davetEt(t, c, "gec-kalan@ornek.edu.tr")
	ilk := kuyrukBaglantisi(t, epostalar, u.Email, services.Activation)

	c.Post(fmt.Sprintf("/yonetim/kullanicilar/%d/etkinlestir", u.ID), nil).AssertRedirect("/yonetim/kullanicilar")
	c.AssertDatabaseHas("users", db.Values{"id": u.ID, "is_active": false})
	misafir := c.NewBrowser()
	misafir.PostJSON("/aktivasyon", baglantiFormu(ilk, "yeni-guclu-parola")).AssertUnprocessable()
	if n, err := db.SelectOne[int](c.Context(), `SELECT count(*) FROM auth_tokens WHERE user_id = ? AND used_at IS NULL
		AND revoked_at IS NULL AND expires_at > ?`, u.ID, time.Now()); err != nil || n != 1 {
		t.Fatalf("tek geçerli bağlantı bekleniyordu: %d %v", n, err)
	}
}

func TestHesapYenidenEtkinlestirmeYalnizYoneticiyeAcik(t *testing.T) {
	// NEDEN: Pasifleştirilen kişi ya da sıradan kullanıcı hesabı geri açamamalı.
	c := tests.New(t)
	u := kullanici(t, c, "siradan", true, false)
	hedef := kullanici(t, c, "pasif", false, false)
	yol := fmt.Sprintf("/yonetim/kullanicilar/%d/etkinlestir", hedef.ID)
	c.Post(yol, nil).AssertRedirect("/giris")
	girisYap(c, u.Email, eskiParola)
	c.Post(yol, nil).AssertForbidden()
	c.AssertDatabaseHas("users", db.Values{"id": hedef.ID, "is_active": false})
}
