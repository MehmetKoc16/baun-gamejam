package feature_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/services"
	"app/tests"
)

type hakedisKurulumu struct {
	c, orgTarayici                    *laraveltest.Client
	org, egitmen, yardimci            models.User
	eventID, trainingID               int64
	slug, base, hakedisler, tarifeler string
}

const (
	hakedisEgitimBaslangici = "2027-03-08T10:00:00+03:00"
	hakedisEgitimBitisi     = "2027-03-08T12:00:00+03:00"
	hakedisSonrasi          = "2027-03-08T13:00:00+03:00"
)

func hakedisHazirla(t *testing.T) hakedisKurulumu {
	t.Helper()
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	slug := "kamp-hakedis"
	eventID := kampEtkinligiHazirla(t, c, slug)
	org := kullanici(t, c, "hakedis-org", true, false)
	egitmen := kullanici(t, c, "hakedis-egitmen", true, false)
	yardimci := kullanici(t, c, "hakedis-yardimci", true, false)
	etkinlikRolVer(c, eventID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, eventID, egitmen.Email, models.EventInstructor)
	etkinlikRolVer(c, eventID, yardimci.Email, models.EventAssistantInstructor)
	browser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T09:00:00+03:00", map[*laraveltest.Client]string{browser: org.Email})
	trainingID := egitimOlustur(t, browser, eventID, "Hakediş Eğitimi", hakedisEgitimBaslangici, hakedisEgitimBitisi, "Salon A")
	egitmenAta(t, browser, eventID, trainingID, egitmen.ID, models.EventInstructor)
	egitmenAta(t, browser, eventID, trainingID, yardimci.ID, models.EventAssistantInstructor)
	base := etkinlikYolu(eventID)
	return hakedisKurulumu{
		c: c, orgTarayici: browser, org: org, egitmen: egitmen, yardimci: yardimci,
		eventID: eventID, trainingID: trainingID, slug: slug, base: base,
		hakedisler: base + "/hakedisler", tarifeler: base + "/tarifeler",
	}
}

func (f hakedisKurulumu) egitimSonrasi(t *testing.T) {
	t.Helper()
	zamanaGitVeGirisYap(t, f.c, hakedisSonrasi, map[*laraveltest.Client]string{f.orgTarayici: f.org.Email})
}

func (f hakedisKurulumu) olusturmaYolu(trainingID int64) string {
	return fmt.Sprintf("%s/egitimler/%d/hakedisler", f.base, trainingID)
}

func (f hakedisKurulumu) hakedisYolu(payoutID int64) string {
	return fmt.Sprintf("%s/%d", f.hakedisler, payoutID)
}

func hakedisTarifeFormu(userID, trainingID int64, role, amount, currency, from, until string) url.Values {
	return url.Values{
		"user_id": {strconv.FormatInt(userID, 10)}, "training_id": {strconv.FormatInt(trainingID, 10)}, "role": {role},
		"hourly_amount": {amount}, "currency": {currency}, "valid_from": {from}, "valid_until": {until},
	}
}

func (f hakedisKurulumu) tarifeEkle(t *testing.T, userID, trainingID int64, role, amount, currency, from, until string) int64 {
	t.Helper()
	f.orgTarayici.Post(f.tarifeler, hakedisTarifeFormu(userID, trainingID, role, amount, currency, from, until)).AssertRedirect(f.tarifeler)
	id, err := db.SelectOne[int64](f.c.Context(), `SELECT id FROM rate_cards
		WHERE event_id = ? AND user_id = ? AND role = ? AND training_id IS NOT DISTINCT FROM NULLIF(?::bigint, 0)
		  AND valid_from = ?::timestamptz`, f.eventID, userID, role, trainingID, from)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f hakedisKurulumu) kayitID(t *testing.T, trainingID, userID int64) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](f.c.Context(), `SELECT p.id FROM payouts p JOIN training_instructors ti ON ti.id = p.training_instructor_id
		WHERE ti.training_id = ? AND p.user_id = ? AND p.event_id = ?`, trainingID, userID, f.eventID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f hakedisKurulumu) onayla(id int64) {
	f.orgTarayici.Post(f.hakedisYolu(id)+"/onayla", nil).AssertRedirect(f.hakedisler)
}

func (f hakedisKurulumu) durum(t *testing.T, payoutID int64, status string, unpaidAdjustments bool) {
	t.Helper()
	f.c.AssertDatabaseHas("payout_statuses", db.Values{
		"payout_id": payoutID, "event_id": f.eventID, "status": status, "has_unpaid_adjustments": unpaidAdjustments,
	})
}

func hakedisDBHatasi(t *testing.T, c *laraveltest.Client, code, query string, args ...any) {
	t.Helper()
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, query, args...)
		return err
	})
	kabulSQLStateKontrol(t, err, code)
}

func TestKabul16TarifeDegisseDeOnayliHakedisKorunur(t *testing.T) {
	// NEDEN: Kabul 16 — yeni tarife onayda kopyalanan ücret, süre ve tutarı değiştirememeli.
	f := hakedisHazirla(t)
	ilk := f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "123,45", "", "2027-03-01T00:00:00+03:00", "")
	f.egitimSonrasi(t)
	f.orgTarayici.Post(f.olusturmaYolu(f.trainingID), nil).AssertRedirect(f.hakedisler)
	id := f.kayitID(t, f.trainingID, f.egitmen.ID)
	path := f.hakedisYolu(id)
	f.durum(t, id, "pending", false)
	f.orgTarayici.From(f.hakedisler).Put(path+"/sure", url.Values{"actual_minutes": {"0"}}).AssertRedirectBackWithErrors("actual_minutes")
	f.orgTarayici.Put(path+"/sure", url.Values{"actual_minutes": {"57"}}).AssertRedirect(f.hakedisler)
	f.onayla(id)

	type snapshot struct {
		RateCardID      int64
		HourlyAmount    string
		Currency        string
		ApprovedMinutes int64
		Amount          string
		ApprovedAt      time.Time
		ApprovedBy      int64
	}
	oku := func() snapshot {
		t.Helper()
		item, err := db.SelectOne[snapshot](f.c.Context(), `SELECT rate_card_id, hourly_amount, currency, approved_minutes, amount,
			approved_at, approved_by FROM payouts WHERE id = ?`, id)
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	once := oku()
	if once.RateCardID != ilk || once.HourlyAmount != "123.45" || once.Currency != "TRY" ||
		once.ApprovedMinutes != 57 || once.Amount != "117.28" || once.ApprovedBy != f.org.ID || !once.ApprovedAt.Equal(f.c.Now()) {
		t.Fatalf("onay kopyası beklenenden farklı: %+v", once)
	}
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "850", "EUR", "2027-03-08T09:00:00+03:00", "")
	f.c.AssertDatabaseCount("rate_cards", 2)
	if sonra := oku(); sonra != once {
		t.Fatalf("tarife değişikliği onay kopyasını değiştirdi: %+v / %+v", once, sonra)
	}
	f.orgTarayici.From(f.hakedisler).Put(path+"/sure", url.Values{"actual_minutes": {"60"}}).AssertRedirectBackWithErrors("actual_minutes")
	f.orgTarayici.From(f.hakedisler).Post(path+"/onayla", nil).AssertRedirectBackWithErrors("payout")
	hakedisDBHatasi(t, f.c, "23514", `UPDATE payouts SET actual_minutes = 99 WHERE id = ?`, id)
	hakedisDBHatasi(t, f.c, "23514", `DELETE FROM payouts WHERE id = ?`, id)
}

func TestKabul17HakedisDuzeltmesiGerekceliVeEklemeli(t *testing.T) {
	// NEDEN: Kabul 17 — geriye dönük süre farkı özgün saatlik ücreti kullanmalı ve onaylayanı kaybetmemeli.
	f := hakedisHazirla(t)
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "125.55", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.egitimSonrasi(t)
	f.orgTarayici.Post(f.olusturmaYolu(f.trainingID), nil).AssertRedirect(f.hakedisler)
	id := f.kayitID(t, f.trainingID, f.egitmen.ID)
	path := f.hakedisYolu(id) + "/duzeltmeler"
	f.orgTarayici.From(f.hakedisler).Post(path, url.Values{"minutes_delta": {"-15"}, "reason": {"Süre farkı"}}).
		AssertRedirectBackWithErrors("payout")
	f.onayla(id)
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "300", "TRY", "2027-03-08T09:00:00+03:00", "")
	f.orgTarayici.From(f.hakedisler).Post(path, url.Values{"minutes_delta": {"-15"}, "reason": {"  "}}).
		AssertRedirectBackWithErrors("reason")
	f.orgTarayici.From(f.hakedisler).Post(path, url.Values{"minutes_delta": {"0"}, "reason": {"Süre farkı"}}).
		AssertRedirectBackWithErrors("minutes_delta")
	f.c.AssertDatabaseCount("payout_adjustments", 0)
	f.orgTarayici.Post(path, url.Values{"minutes_delta": {"-15"}, "reason": {"  Erken bitiş  "}}).AssertRedirect(f.hakedisler)

	got, err := db.SelectOne[struct {
		ID, ApprovedBy, MinutesDelta      int64
		ApprovedAt                        time.Time
		HourlyAmount, AmountDelta, Reason string
	}](f.c.Context(), `SELECT id, approved_by, approved_at, hourly_amount, amount_delta, minutes_delta, reason
		FROM payout_adjustments WHERE payout_id = ?`, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.ApprovedBy != f.org.ID || !got.ApprovedAt.Equal(f.c.Now()) || got.HourlyAmount != "125.55" ||
		got.AmountDelta != "-31.39" || got.MinutesDelta != -15 || got.Reason != "Erken bitiş" {
		t.Fatalf("düzeltme beklenenden farklı: %+v", got)
	}
	f.durum(t, id, "approved", true)
	f.c.AssertDatabaseHas("payouts", db.Values{"id": id, "approved_minutes": 120})
	f.c.AssertDatabaseHas("audit_logs", db.Values{
		"event_id": f.eventID, "actor_user_id": f.org.ID, "resource_id": got.ID, "resource_type": "payout_adjustment",
		"action": "hakedis_duzeltildi", "before_state": nil, "after_state": nil,
	})
	hakedisDBHatasi(t, f.c, "23514", `UPDATE payout_adjustments SET reason = 'Başka gerekçe' WHERE id = ?`, got.ID)
	hakedisDBHatasi(t, f.c, "23514", `DELETE FROM payout_adjustments WHERE id = ?`, got.ID)
	hakedisDBHatasi(t, f.c, "23503", `INSERT INTO payout_adjustments
		(event_id, payout_id, minutes_delta, hourly_amount, currency, reason, approved_by)
		VALUES (?, ?, 15, 300, 'TRY', 'Yanlış tarife', ?)`, f.eventID, id, f.org.ID)
}

func TestKabul18HakedisVeTarifeEtkinlikVeKisiyleSinirli(t *testing.T) {
	// NEDEN: Kabul 18 — iki eğitmen aynı eğitimi paylaşsa bile liste, detay, CSV ve yazma uçları ücret sızdırmamalı.
	f := hakedisHazirla(t)
	baskaEtkinlik := kampEtkinligiHazirla(t, f.c, "baska-hakedis")
	baskaOrg := kullanici(t, f.c, "baska-hakedis-org", true, false)
	etkinlikRolVer(f.c, baskaEtkinlik, baskaOrg.Email, models.EventOrganizer)
	rateID := f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "210", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.tarifeEkle(t, f.yardimci.ID, 0, models.EventAssistantInstructor, "100", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.egitimSonrasi(t)
	f.orgTarayici.Post(f.olusturmaYolu(f.trainingID), nil).AssertRedirect(f.hakedisler)
	aID := f.kayitID(t, f.trainingID, f.egitmen.ID)
	bID := f.kayitID(t, f.trainingID, f.yardimci.ID)
	f.onayla(aID)
	f.onayla(bID)
	f.orgTarayici.Post(f.hakedisYolu(aID)+"/duzeltmeler", url.Values{
		"minutes_delta": {"15"}, "reason": {"Ek anlatım"},
	}).AssertRedirect(f.hakedisler)
	a, b, other := f.c.NewBrowser(), f.c.NewBrowser(), f.c.NewBrowser()
	girisYap(a, f.egitmen.Email, eskiParola)
	girisYap(b, f.yardimci.Email, eskiParola)
	girisYap(other, baskaOrg.Email, eskiParola)
	ratePath := fmt.Sprintf("%s/%d", f.tarifeler, rateID)
	aPath := f.hakedisYolu(aID)
	mine := "/etkinlikler/" + f.slug + "/kamp/hakedisim"
	f.orgTarayici.Get(aPath).AssertOK()
	f.orgTarayici.Get(ratePath).AssertOK()
	f.orgTarayici.Get(f.tarifeler).AssertInertia("Etkinlik/Tarifeler").AssertProp("page.rates.0.email", f.egitmen.Email)
	for _, browser := range []*laraveltest.Client{a, b, other, f.c} {
		for _, path := range []string{f.hakedisler, aPath, f.hakedisler + "/disa-aktar", f.tarifeler, ratePath} {
			browser.Get(path).AssertNotFound()
		}
		browser.Post(f.tarifeler, nil).AssertNotFound()
		browser.Post(f.olusturmaYolu(f.trainingID), nil).AssertNotFound()
		browser.Put(aPath+"/sure", nil).AssertNotFound()
		browser.Post(aPath+"/onayla", nil).AssertNotFound()
		browser.Post(aPath+"/duzeltmeler", nil).AssertNotFound()
		browser.Post(aPath+"/odemeler", nil).AssertNotFound()
	}
	other.Get(fmt.Sprintf("%s/hakedisler/%d", etkinlikYolu(baskaEtkinlik), aID)).AssertNotFound()
	other.Get(fmt.Sprintf("%s/tarifeler/%d", etkinlikYolu(baskaEtkinlik), rateID)).AssertNotFound()
	other.Post(fmt.Sprintf("%s/hakedisler/%d/onayla", etkinlikYolu(baskaEtkinlik), aID), nil).AssertNotFound()
	f.c.Get(mine).AssertNotFound()
	other.Get(mine).AssertNotFound()
	b.Get(fmt.Sprintf("%s/%d", mine, aID)).AssertNotFound()
	f.c.NewBrowser().Get(mine).AssertRedirect("/giris")
	for _, tc := range []struct {
		browser *laraveltest.Client
		user    models.User
		id      int64
		amount  string
	}{
		{a, f.egitmen, aID, "472.50"},
		{b, f.yardimci, bID, "200.00"},
	} {
		res := tc.browser.Get(fmt.Sprintf("%s?user_id=%d&payout_id=%d", mine, f.egitmen.ID, aID)).
			AssertOK().AssertInertia("Kamp/Hakedisim").AssertHeader("Cache-Control", "no-store")
		report := res.Prop[services.PayoutReport]("report")
		if len(report.Rows.V) != 1 || report.Rows.V[0].ID != tc.id || report.Rows.V[0].UserID != tc.user.ID ||
			report.Rows.V[0].Email != tc.user.Email || len(report.People.V) != 1 || report.People.V[0].UserID != tc.user.ID ||
			report.People.V[0].Email != tc.user.Email || len(report.Totals.V) != 1 || report.Totals.V[0].Amount != tc.amount {
			t.Fatalf("kişisel hakediş görünümünün kapsamı yanlış: %+v", report)
		}
		payload := res.Prop[map[string]any]("report")
		for _, key := range []string{"rates", "trainings"} {
			if _, exists := payload[key]; exists {
				t.Fatalf("kişisel görünümde yönetim alanı var: %s", key)
			}
		}
		if tc.id == bID && len(report.Rows.V[0].Adjustments) != 0 {
			t.Fatal("yardımcı eğitmenin görünümünde başka kişinin düzeltmesi var")
		}
	}
}

func TestHakedisTarifeSecimiEgitimOnceligiVeGecerlilik(t *testing.T) {
	// NEDEN: Eğitim kapsamı, role ve tarihe uygun en yeni tarife üzerinden iki görevlinin ücreti bağımsız hesaplanmalı.
	f := hakedisHazirla(t)
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "500", "TRY", "2027-03-08T09:00:00+03:00", "")
	f.tarifeEkle(t, f.egitmen.ID, f.trainingID, models.EventInstructor, "100", "TRY", "2027-03-01T00:00:00+03:00", "")
	spec := f.tarifeEkle(t, f.egitmen.ID, f.trainingID, models.EventInstructor, "135.50", "TRY", "2027-03-07T00:00:00+03:00", "")
	f.tarifeEkle(t, f.egitmen.ID, f.trainingID, models.EventInstructor, "700", "TRY", hakedisEgitimBitisi, "")
	f.tarifeEkle(t, f.yardimci.ID, 0, models.EventAssistantInstructor, "80", "TRY", "2027-03-01T00:00:00+03:00", hakedisEgitimBaslangici)
	f.egitimSonrasi(t)
	f.orgTarayici.Post(f.olusturmaYolu(f.trainingID), nil).AssertRedirect(f.hakedisler)
	a, b := f.kayitID(t, f.trainingID, f.egitmen.ID), f.kayitID(t, f.trainingID, f.yardimci.ID)
	f.orgTarayici.From(f.hakedisler).Post(f.hakedisYolu(b)+"/onayla", nil).AssertRedirectBackWithErrors("rate_card_id")
	f.durum(t, b, "pending", false)
	rateB := f.tarifeEkle(t, f.yardimci.ID, 0, models.EventAssistantInstructor, "50.25", "TRY", hakedisEgitimBaslangici, "")
	f.onayla(a)
	f.onayla(b)
	for _, tc := range []struct {
		id, rate int64
		amount   string
	}{
		{a, spec, "271.00"},
		{b, rateB, "100.50"},
	} {
		got, err := db.SelectOne[struct {
			RateCardID int64
			Amount     string
		}](f.c.Context(), `SELECT rate_card_id, amount FROM payouts WHERE id = ?`, tc.id)
		if err != nil || got.RateCardID != tc.rate || got.Amount != tc.amount {
			t.Fatalf("seçilen tarife veya tutar yanlış: %+v, %v", got, err)
		}
	}
}

func TestHakedisIlkOdemeVeDuzeltmeOdemesiAyri(t *testing.T) {
	// NEDEN: İlk ödeme durumu ile düzeltme borcu ayrı izlenmeli ve aynı hareket iki kez kaydedilmemeli.
	f := hakedisHazirla(t)
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "300", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.egitimSonrasi(t)
	f.orgTarayici.Post(f.olusturmaYolu(f.trainingID), nil).AssertRedirect(f.hakedisler)
	id := f.kayitID(t, f.trainingID, f.egitmen.ID)
	path := f.hakedisYolu(id)
	payment := url.Values{"paid_at": {hakedisSonrasi}, "description": {"İlk havale"}}
	f.orgTarayici.From(f.hakedisler).Post(path+"/odemeler", payment).AssertRedirectBackWithErrors("payout")
	f.onayla(id)
	f.durum(t, id, "approved", false)
	f.orgTarayici.From(f.hakedisler).Post(path+"/odemeler", url.Values{"paid_at": {hakedisSonrasi}}).
		AssertRedirectBackWithErrors("description")
	f.orgTarayici.Post(path+"/odemeler", payment).AssertRedirect(f.hakedisler)
	f.durum(t, id, "paid", false)
	f.orgTarayici.From(f.hakedisler).Post(path+"/odemeler", payment).AssertRedirectBackWithErrors("paid_at")
	f.orgTarayici.Post(path+"/duzeltmeler", url.Values{"minutes_delta": {"12"}, "reason": {"Ek süre"}}).AssertRedirect(f.hakedisler)
	f.durum(t, id, "paid", true)
	adjustmentID, err := db.SelectOne[int64](f.c.Context(), `SELECT id FROM payout_adjustments WHERE payout_id = ?`, id)
	if err != nil {
		t.Fatal(err)
	}
	adjustmentPayment := url.Values{
		"paid_at": {"2027-03-08T14:00:00+03:00"}, "description": {"Fark havalesi"},
		"adjustment_id": {strconv.FormatInt(adjustmentID, 10)},
	}
	otherID := f.kayitID(t, f.trainingID, f.yardimci.ID)
	f.tarifeEkle(t, f.yardimci.ID, 0, models.EventAssistantInstructor, "75", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.onayla(otherID)
	f.orgTarayici.Post(f.hakedisYolu(otherID)+"/odemeler", adjustmentPayment).AssertNotFound()
	f.orgTarayici.Post(path+"/odemeler", adjustmentPayment).AssertRedirect(f.hakedisler)
	f.durum(t, id, "paid", false)
	f.orgTarayici.From(f.hakedisler).Post(path+"/odemeler", adjustmentPayment).AssertRedirectBackWithErrors("paid_at")
	f.c.AssertDatabaseCount("payout_payments", 2)
	f.c.AssertDatabaseHas("payout_payments", db.Values{
		"payout_id": id, "adjustment_id": adjustmentID, "paid_at": "2027-03-08T14:00:00+03:00", "description": "Fark havalesi", "recorded_by": f.org.ID,
	})
	f.orgTarayici.Get(f.hakedisler).AssertInertia("Etkinlik/Hakedisler").
		AssertProp("report.totals.0.amount", "810.00").
		AssertProp("report.totals.0.paid", "660.00").
		AssertProp("report.totals.0.unpaid", "150.00")
	for _, adjustment := range []any{nil, adjustmentID} {
		hakedisDBHatasi(t, f.c, "23505", `INSERT INTO payout_payments
			(event_id, payout_id, adjustment_id, hourly_amount, currency, recorded_by, paid_at, description)
			VALUES (?, ?, ?, 300, 'TRY', ?, ?, 'Tekrar')`, f.eventID, id, adjustment, f.org.ID, f.c.Now())
	}
	hakedisDBHatasi(t, f.c, "23514", `UPDATE payout_payments SET description = 'Başka açıklama' WHERE payout_id = ?`, id)
	hakedisDBHatasi(t, f.c, "23514", `DELETE FROM payout_payments WHERE payout_id = ?`, id)
}

func TestHakedisRaporuParaBirimleriNetSureVeGuvenliCSV(t *testing.T) {
	// NEDEN: Toplamlar düzeltmeleri bir kez saymalı, para birimleri karışmamalı ve adlar CSV formülüne dönüşmemeli.
	f := hakedisHazirla(t)
	if _, err := db.Exec(f.c.Context(), `UPDATE users SET name = ? WHERE id = ?`, "=1+1", f.egitmen.ID); err != nil {
		t.Fatal(err)
	}
	egitim2 := egitimOlustur(t, f.orgTarayici, f.eventID, "İkinci Eğitim", "2027-03-08T12:00:00+03:00", "2027-03-08T13:00:00+03:00", "Salon B")
	egitmenAta(t, f.orgTarayici, f.eventID, egitim2, f.egitmen.ID, models.EventInstructor)
	f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "120.25", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.tarifeEkle(t, f.yardimci.ID, 0, models.EventAssistantInstructor, "90.10", "TRY", "2027-03-01T00:00:00+03:00", "")
	f.tarifeEkle(t, f.egitmen.ID, egitim2, models.EventInstructor, "30.75", "USD", "2027-03-01T00:00:00+03:00", "")
	f.egitimSonrasi(t)
	for _, id := range []int64{f.trainingID, egitim2} {
		f.orgTarayici.Post(f.olusturmaYolu(id), nil).AssertRedirect(f.hakedisler)
	}
	a, b, a2 := f.kayitID(t, f.trainingID, f.egitmen.ID), f.kayitID(t, f.trainingID, f.yardimci.ID), f.kayitID(t, egitim2, f.egitmen.ID)
	f.orgTarayici.Put(f.hakedisYolu(a2)+"/sure", url.Values{"actual_minutes": {"60"}}).AssertRedirect(f.hakedisler)
	for _, id := range []int64{a, b, a2} {
		f.onayla(id)
	}
	f.orgTarayici.Post(f.hakedisYolu(a)+"/odemeler", url.Values{"paid_at": {hakedisSonrasi}, "description": {"Havale"}}).AssertRedirect(f.hakedisler)
	f.orgTarayici.Post(f.hakedisYolu(a)+"/duzeltmeler", url.Values{"minutes_delta": {"30"}, "reason": {"Ek ders"}}).AssertRedirect(f.hakedisler)
	f.orgTarayici.Post(f.hakedisYolu(b)+"/duzeltmeler", url.Values{"minutes_delta": {"-60"}, "reason": {"Erken ayrıldı"}}).AssertRedirect(f.hakedisler)

	res := f.orgTarayici.Get(f.hakedisler).AssertOK().AssertInertia("Etkinlik/Hakedisler").AssertHeader("Cache-Control", "no-store")
	report := res.Prop[services.PayoutReport]("report")
	try := services.PayoutTotals{Currency: "TRY", Minutes: 210, Amount: "390.73", Paid: "240.50", Unpaid: "150.23"}
	usd := services.PayoutTotals{Currency: "USD", Minutes: 60, Amount: "30.75", Paid: "0.00", Unpaid: "30.75"}
	if len(report.Totals.V) != 2 || report.Totals.V[0] != try || report.Totals.V[1] != usd {
		t.Fatalf("etkinlik toplamları yanlış: %+v", report.Totals.V)
	}
	gotPeople := make(map[string]services.PayoutPersonTotals)
	for _, row := range report.People.V {
		gotPeople[row.Email+row.Currency] = row
	}
	egitmenTRY := gotPeople[f.egitmen.Email+"TRY"]
	egitmenUSD := gotPeople[f.egitmen.Email+"USD"]
	yardimciTRY := gotPeople[f.yardimci.Email+"TRY"]
	if len(gotPeople) != 3 || egitmenTRY.TotalMinutes != 210 || egitmenTRY.Minutes != 150 ||
		egitmenTRY.Amount != "300.63" || egitmenTRY.Paid != "240.50" || egitmenTRY.Unpaid != "60.13" ||
		egitmenUSD.TotalMinutes != 210 || egitmenUSD.PayoutTotals != usd ||
		yardimciTRY.TotalMinutes != 60 || yardimciTRY.Amount != "90.10" || yardimciTRY.Unpaid != "90.10" {
		t.Fatalf("kişi toplamları yanlış: %+v", gotPeople)
	}
	csvRes := f.orgTarayici.Get(f.hakedisler+"/disa-aktar").
		AssertOK().AssertHeader("Content-Type", "text/csv; charset=utf-8").AssertHeader("Cache-Control", "no-store")
	if !strings.HasPrefix(csvRes.Body, "\xEF\xBB\xBF") {
		t.Fatal("CSV BOM eksik")
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvRes.Body, "\xEF\xBB\xBF")))
	reader.Comma = ';'
	csvRows, err := reader.ReadAll()
	if err != nil || len(csvRows) != 6 || csvRows[1][1] != "'=1+1" || csvRows[1][2] != f.egitmen.Email ||
		csvRows[4][0] != "Etkinlik" || csvRows[4][3] != "TRY" || csvRows[4][5] != "390.73" {
		t.Fatalf("CSV satırları yanlış: %+v, %v", csvRows, err)
	}
	f.c.AssertDatabaseHas("audit_logs", db.Values{
		"event_id": f.eventID, "actor_user_id": f.org.ID, "action": "hakedis_raporu_disa_aktarildi",
		"resource_id": f.eventID, "resource_type": "event", "before_state": nil, "after_state": nil,
	})
}

func TestHakedisTamamlanmaYoklamaOnerisiVeTekrarOlusturma(t *testing.T) {
	// NEDEN: Tamamlanmamış veya iptal edilmiş eğitimden ödeme taslağı oluşmamalı, yoklama çakışmaları ve yeniden deneme süreyi değiştirmemeli.
	f := hakedisHazirla(t)
	path := f.olusturmaYolu(f.trainingID)
	f.orgTarayici.From(f.hakedisler).Post(path, nil).AssertRedirectBackWithErrors("training")
	f.c.AssertDatabaseCount("payouts", 0)
	for _, sess := range []struct{ opens, closes, status string }{
		{"2027-03-08T10:00:00+03:00", "2027-03-08T10:35:00+03:00", "closed"},
		{"2027-03-08T10:30:00+03:00", "2027-03-08T10:55:00+03:00", "scheduled"},
		{"2027-03-08T11:00:00+03:00", "2027-03-08T11:30:00+03:00", "cancelled"},
	} {
		if _, err := db.Exec(f.c.Context(), `INSERT INTO attendance_sessions (event_id, training_id, opens_at, closes_at, status)
			VALUES (?, ?, ?, ?, ?)`, f.eventID, f.trainingID, sess.opens, sess.closes, sess.status); err != nil {
			t.Fatal(err)
		}
	}
	diger := egitimOlustur(t, f.orgTarayici, f.eventID, "Erken Tamamlanan Eğitim", "2027-03-08T13:00:00+03:00", "2027-03-08T15:00:00+03:00", "Salon B")
	egitmenAta(t, f.orgTarayici, f.eventID, diger, f.egitmen.ID, models.EventInstructor)
	if _, err := db.Exec(f.c.Context(), `UPDATE trainings SET status = 'completed' WHERE id = ?`, diger); err != nil {
		t.Fatal(err)
	}
	f.orgTarayici.Post(f.olusturmaYolu(diger), nil).AssertRedirect(f.hakedisler)
	f.c.AssertDatabaseHas("payouts", db.Values{"id": f.kayitID(t, diger, f.egitmen.ID), "actual_minutes": 120})
	f.egitimSonrasi(t)
	f.orgTarayici.Post(path, nil).AssertRedirect(f.hakedisler)
	a, b := f.kayitID(t, f.trainingID, f.egitmen.ID), f.kayitID(t, f.trainingID, f.yardimci.ID)
	for _, id := range []int64{a, b} {
		f.c.AssertDatabaseHas("payouts", db.Values{"id": id, "actual_minutes": 55})
	}
	f.orgTarayici.Put(f.hakedisYolu(a)+"/sure", url.Values{"actual_minutes": {"61"}}).AssertRedirect(f.hakedisler)
	f.orgTarayici.Post(path, nil).AssertRedirect(f.hakedisler)
	f.c.AssertDatabaseCount("payouts", 3)
	f.c.AssertDatabaseHas("payouts", db.Values{"id": a, "actual_minutes": 61})
	f.c.AssertDatabaseHas("payouts", db.Values{"id": b, "actual_minutes": 55})
	assignmentID, err := db.SelectOne[int64](f.c.Context(), `SELECT training_instructor_id FROM payouts WHERE id = ?`, a)
	if err != nil {
		t.Fatal(err)
	}
	egitimler := f.base + "/egitimler"
	f.orgTarayici.From(egitimler).Delete(fmt.Sprintf("%s/%d/egitmenler/%d", egitimler, f.trainingID, assignmentID)).
		AssertRedirectBackWithErrors("assignment")
	iptal := egitimOlustur(t, f.orgTarayici, f.eventID, "İptal Eğitim", hakedisEgitimBaslangici, hakedisEgitimBitisi, "Salon C")
	if _, err := db.Exec(f.c.Context(), `UPDATE trainings SET status = 'cancelled' WHERE id = ?`, iptal); err != nil {
		t.Fatal(err)
	}
	f.orgTarayici.From(f.hakedisler).Post(f.olusturmaYolu(iptal), nil).AssertRedirectBackWithErrors("training")
}

func TestHakedisTarifeDogrulamasiVeAktifUyelik(t *testing.T) {
	// NEDEN: Tarife geçerli bir eğitim ve etkinliğin aktif eğitmen üyeliğiyle eşleşmeli, tutar iki ondalık sınırını aşmamalı.
	f := hakedisHazirla(t)
	other := kampEtkinligiHazirla(t, f.c, "tarife-kapsam")
	tarife := hakedisTarifeFormu(f.egitmen.ID, 0, models.EventInstructor, "0", "", "2027-03-01T00:00:00+03:00", "")
	for _, tc := range []struct{ field, value, errorField string }{
		{"user_id", strconv.FormatInt(f.org.ID, 10), "user_id"},
		{"role", models.EventAssistantInstructor, "user_id"},
		{"role", models.EventOrganizer, "role"},
		{"hourly_amount", "-1", "hourly_amount"},
		{"hourly_amount", "1.555", "hourly_amount"},
		{"hourly_amount", "10000000000", "hourly_amount"},
		{"currency", "TR", "currency"},
		{"valid_from", "2027-03-01", "valid_from"},
		{"valid_until", "2027-03-01T00:00:00+03:00", "valid_until"},
	} {
		original := tarife.Get(tc.field)
		tarife.Set(tc.field, tc.value)
		f.orgTarayici.From(f.tarifeler).Post(f.tarifeler, tarife).AssertRedirectBackWithErrors(tc.errorField)
		tarife.Set(tc.field, original)
	}
	otherTraining, err := db.SelectOne[int64](f.c.Context(), `INSERT INTO trainings (event_id, title, starts_at, ends_at, planned_minutes)
		VALUES (?, 'Başka Etkinlik', ?, ?, 120) RETURNING id`, other, hakedisEgitimBaslangici, hakedisEgitimBitisi)
	if err != nil {
		t.Fatal(err)
	}
	tarife.Set("training_id", strconv.FormatInt(otherTraining, 10))
	f.orgTarayici.Post(f.tarifeler, tarife).AssertNotFound()
	tarife.Set("training_id", "0")
	id := f.tarifeEkle(t, f.egitmen.ID, 0, models.EventInstructor, "0", "", tarife.Get("valid_from"), "")
	f.c.AssertDatabaseHas("rate_cards", db.Values{"id": id, "currency": "TRY", "hourly_amount": "0.00"})
	f.orgTarayici.From(f.tarifeler).Post(f.tarifeler, tarife).AssertRedirectBackWithErrors("valid_from")
	if _, err := db.Exec(f.c.Context(), `UPDATE event_memberships SET revoked_at = ? WHERE event_id = ? AND user_id = ? AND role = ?`,
		f.c.Now(), f.eventID, f.egitmen.ID, models.EventInstructor); err != nil {
		t.Fatal(err)
	}
	tarife.Set("valid_from", "2027-03-02T00:00:00+03:00")
	f.orgTarayici.From(f.tarifeler).Post(f.tarifeler, tarife).AssertRedirectBackWithErrors("user_id")
}
