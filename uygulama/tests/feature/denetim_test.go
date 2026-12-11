package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/services"
	"app/tests"
)

func TestDenetimEklemeDisindaDegistirilemezVeSirlariIcermez(t *testing.T) {
	// NEDEN: Denetim verisi önce/sonra görüntüsü tutarken parola, token ve e-posta gövdesi içermemeli.
	c := tests.New(t)
	epostalar := mailtest.New(c)
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	u := davetEt(t, c, "denetlenen@ornek.edu.tr")
	token := kuyrukBaglantisi(t, epostalar, u.Email, services.Activation)
	c.NewBrowser().PostJSON("/aktivasyon", baglantiFormu(token, yeniParola)).AssertNoContent()

	entry, err := db.SelectOne[struct {
		ID                      int64
		BeforeState, AfterState string
	}](c.Context(), `SELECT id, before_state::text AS before_state, after_state::text AS after_state
		FROM audit_logs WHERE resource_id = ? AND action = ?`, u.ID, services.HesapEtkinlestirildi)
	if err != nil || !strings.Contains(entry.BeforeState, "false") || !strings.Contains(entry.AfterState, "true") {
		t.Fatalf("durum değişikliği kaydedilmedi: %v", err)
	}
	snapshots, err := db.Select[string](c.Context(), `SELECT coalesce(before_state::text, '') || coalesce(after_state::text, '') FROM audit_logs`)
	if err != nil {
		t.Fatal(err)
	}
	for _, snapshot := range snapshots {
		for _, forbidden := range []string{"password", "token", eskiParola, yeniParola, token, u.Email, "Bağlantı"} {
			if strings.Contains(snapshot, forbidden) {
				t.Fatal("denetim görüntüsüne yasaklı veri yazıldı")
			}
		}
	}
	for _, query := range []string{
		"UPDATE audit_logs SET action = 'degistirildi' WHERE id = ?",
		"DELETE FROM audit_logs WHERE id = ?",
		"TRUNCATE audit_logs",
	} {
		err := db.Transaction(c.Context(), func(tx context.Context) error {
			if strings.HasPrefix(query, "TRUNCATE") {
				_, err := db.Exec(tx, query)
				return err
			}
			_, err := db.Exec(tx, query, entry.ID)
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "23514") {
			t.Fatalf("denetim kaydı koruması beklenen hatayı döndürmedi: %v", err)
		}
	}
	c.AssertDatabaseHas("audit_logs", db.Values{"id": entry.ID, "action": services.HesapEtkinlestirildi})
}

func TestDenetimYazilamazsaKullaniciOlusturmaGeriAlinir(t *testing.T) {
	// NEDEN: Denetimsiz hesap oluşmamalı ve geri alınan davetin postası kuyruğa girmemeli.
	c := tests.New(t)
	epostalar := mailtest.New(c)
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	if _, err := db.Exec(c.Context(), `ALTER TABLE audit_logs ADD CONSTRAINT test_denetim_olusturma
		CHECK (action <> 'kullanici_olusturuldu') NOT VALID`); err != nil {
		t.Fatal(err)
	}
	c.Post("/yonetim/kullanicilar", url.Values{"name": {"Örnek Davetli"}, "email": {"geri-alinan@ornek.edu.tr"}}).
		AssertStatus(500)
	c.AssertDatabaseMissing("users", db.Values{"email": "geri-alinan@ornek.edu.tr"})
	c.AssertDatabaseEmpty("auth_tokens")
	epostalar.AssertNothingSent()
}

func TestDenetimSayfalamaKullaniciVeEylemFiltresi(t *testing.T) {
	// NEDEN: Sayfalama sonraki sayfada filtreleri korumalı ve aynı denetim olayını tekrar göstermemeli.
	c := tests.New(t)
	admin := kullanici(t, c, "yonetici", true, true)
	u := kullanici(t, c, "katilimci", true, false)
	girisYap(c, admin.Email, eskiParola)
	var ids []int64
	for range services.AuditPageSize + 1 {
		id, err := db.SelectOne[int64](c.Context(), `INSERT INTO audit_logs
			(resource_id, action, resource_type, user_agent, occurred_at)
			VALUES (?, ?, 'user', '', '2026-12-11T00:00:00Z') RETURNING id`, u.ID, services.GirisBasarisiz)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	path := fmt.Sprintf("/yonetim/denetim?kullanici=%d&eylem=%s", u.ID, services.GirisBasarisiz)
	c.Get(path).AssertOK().AssertInertia("Yonetim/Denetim").
		AssertProp("entries.0.id", ids[len(ids)-1]).AssertProp("next", ids[1])
	c.Get(fmt.Sprintf("%s&once=%d", path, ids[1])).AssertOK().AssertInertia("Yonetim/Denetim").
		AssertProp("entries.0.id", ids[0]).AssertPropMissing("entries.1").AssertProp("next", 0)
}
