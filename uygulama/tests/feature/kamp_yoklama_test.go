package feature_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/commands"
	"app/models"
	"app/services"
	"app/tests"
)

func yoklamaOturumuAc(t *testing.T, browser *laraveltest.Client, slug string, trainingID int64, acilis, kapanis, gecKalma string) int64 {
	t.Helper()
	vals := url.Values{
		"opens_at":  {acilis},
		"closes_at": {kapanis},
	}
	if gecKalma != "" {
		vals.Set("late_after", gecKalma)
	}
	path := fmt.Sprintf("/etkinlikler/%s/kamp/%d/yoklama", slug, trainingID)
	browser.Post(path, vals).AssertRedirectContains("/etkinlikler/")
	id, err := db.SelectOne[int64](browser.Context(), `SELECT id FROM attendance_sessions WHERE training_id = ? ORDER BY id DESC LIMIT 1`, trainingID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func qrTokenUret(t *testing.T, browser *laraveltest.Client, slug string, trainingID, sessionID int64) services.AttendanceQRTokenView {
	t.Helper()
	path := fmt.Sprintf("/etkinlikler/%s/kamp/%d/yoklama/%d/qr", slug, trainingID, sessionID)
	res := browser.PostJSON(path, nil).AssertOK()
	var tok services.AttendanceQRTokenView
	if err := json.Unmarshal([]byte(res.Body), &tok); err != nil {
		t.Fatalf("QR JSON çözülemedi: %v (%s)", err, res.Body)
	}
	if tok.Token == "" {
		t.Fatal("boş QR token döndü")
	}
	return tok
}

func TestKabul08SuresiDolmusKapaliVeIptalQRReddedilir(t *testing.T) {
	// NEDEN: Kabul 08 — süresi dolmuş QR token'ı, kapanmış oturum ve iptal edilmiş oturum reddedilmeli; geçerli token kabul edilmeli ve late_after sonrası 'late' işaretlenmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-kabul08")

	// QR geçerlilik süresi 30 sn olarak ayarlanır.
	c.Post(etkinlikYolu(evID)+"/ayarlar", url.Values{"key": {"qr_gecerlilik_saniye"}, "value": {"30"}}).AssertRedirect(etkinlikYolu(evID))

	org := kullanici(t, c, "k08-org", true, false)
	kat1 := kullanici(t, c, "k08-kat1", true, false)
	kat2 := kullanici(t, c, "k08-kat2", true, false)
	kat3 := kullanici(t, c, "k08-kat3", true, false)

	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, kat1.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, kat2.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, kat3.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	kat1Browser := c.NewBrowser()
	kat2Browser := c.NewBrowser()
	kat3Browser := c.NewBrowser()

	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		kat1Browser: kat1.Email,
		kat2Browser: kat2.Email,
		kat3Browser: kat3.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "QR Yoklama Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 1")
	sess1 := yoklamaOturumuAc(t, orgBrowser, "yoklama-kabul08", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "2027-03-08T10:15:00+03:00")

	// Geçerli token üretilir ve kat1 tarafından zamanında kullanılır -> present.
	tok1 := qrTokenUret(t, orgBrowser, "yoklama-kabul08", trID, sess1)
	kat1Browser.Get("/yoklama/"+tok1.Token).AssertOK().AssertInertia("Kamp/Yoklama").AssertProp("preview.can_check_in", true)
	kat1Browser.Post("/yoklama/"+tok1.Token, url.Values{}).AssertRedirect("/etkinlikler/yoklama-kabul08/kamp/devam")
	c.AssertDatabaseHas("attendance_records", db.Values{
		"attendance_session_id": sess1,
		"participant_user_id":   kat1.ID,
		"source":                models.AttendanceSourceQR,
		"status":                models.AttendancePresent,
	})

	// Sahte saat qr_gecerlilik_saniye (30 sn) ileri sarılır -> tok1 reddedilir (Kabul 08).
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:31+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		kat2Browser: kat2.Email,
		kat3Browser: kat3.Email,
	})
	kat2Browser.From("/yoklama/"+tok1.Token).Post("/yoklama/"+tok1.Token, url.Values{}).AssertRedirectBackWithErrors("token")
	c.AssertDatabaseMissing("attendance_records", db.Values{"attendance_session_id": sess1, "participant_user_id": kat2.ID})

	// late_after (10:15) sonrası yeni token ile katılım -> late.
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:20:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		kat2Browser: kat2.Email,
		kat3Browser: kat3.Email,
	})
	tokLate := qrTokenUret(t, orgBrowser, "yoklama-kabul08", trID, sess1)
	kat2Browser.Post("/yoklama/"+tokLate.Token, url.Values{}).AssertRedirect("/etkinlikler/yoklama-kabul08/kamp/devam")
	c.AssertDatabaseHas("attendance_records", db.Values{
		"attendance_session_id": sess1,
		"participant_user_id":   kat2.ID,
		"source":                models.AttendanceSourceQR,
		"status":                models.AttendanceLate,
	})

	// Oturum kapatıldığında aktif token reddedilir.
	orgBrowser.Post(fmt.Sprintf("/etkinlikler/yoklama-kabul08/kamp/%d/yoklama/%d/kapat", trID, sess1), url.Values{}).AssertRedirectContains("/etkinlikler/")
	kat3Browser.From("/yoklama/"+tokLate.Token).Post("/yoklama/"+tokLate.Token, url.Values{}).AssertRedirectBackWithErrors("token")
	c.AssertDatabaseMissing("attendance_records", db.Values{"attendance_session_id": sess1, "participant_user_id": kat3.ID})

	// İptal edilmiş oturumun token'ı reddedilir.
	sess2 := yoklamaOturumuAc(t, orgBrowser, "yoklama-kabul08", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "")
	tokCancel := qrTokenUret(t, orgBrowser, "yoklama-kabul08", trID, sess2)
	orgBrowser.Post(fmt.Sprintf("/etkinlikler/yoklama-kabul08/kamp/%d/yoklama/%d/iptal", trID, sess2), url.Values{}).AssertRedirectContains("/etkinlikler/")
	kat3Browser.From("/yoklama/"+tokCancel.Token).Post("/yoklama/"+tokCancel.Token, url.Values{}).AssertRedirectBackWithErrors("token")
	c.AssertDatabaseMissing("attendance_records", db.Values{"attendance_session_id": sess2, "participant_user_id": kat3.ID})
}

func TestKabul09MukerrerYoklamaReddedilir(t *testing.T) {
	// NEDEN: Kabul 09 — aynı katılımcı aynı oturuma ikinci kez (QR+QR veya manuel+QR) kaydedilemez; DB UNIQUE (23505) doğrudan da engeller.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-kabul09")

	org := kullanici(t, c, "k09-org", true, false)
	kat1 := kullanici(t, c, "k09-kat1", true, false)
	kat2 := kullanici(t, c, "k09-kat2", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, kat1.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, kat2.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	kat1Browser := c.NewBrowser()
	kat2Browser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		kat1Browser: kat1.Email,
		kat2Browser: kat2.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Mükerrer Engel Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon 2")
	sessID := yoklamaOturumuAc(t, orgBrowser, "yoklama-kabul09", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "")
	tok := qrTokenUret(t, orgBrowser, "yoklama-kabul09", trID, sessID)

	// kat1 ilk QR kaydını yapar, ikinci QR denemesi reddedilir.
	kat1Browser.Post("/yoklama/"+tok.Token, url.Values{}).AssertRedirect("/etkinlikler/yoklama-kabul09/kamp/devam")
	kat1Browser.From("/yoklama/"+tok.Token).Post("/yoklama/"+tok.Token, url.Values{}).AssertRedirectBackWithErrors("token")

	// kat2 için önce manuel kayıt açılır, ardından QR denemesi reddedilir.
	sessionURL := fmt.Sprintf("/etkinlikler/yoklama-kabul09/kamp/%d/yoklama/%d", trID, sessID)
	orgBrowser.Post(sessionURL+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(kat2.ID, 10)},
		"status":              {models.AttendancePresent},
	}).AssertRedirect(sessionURL)
	kat2Browser.From("/yoklama/"+tok.Token).Post("/yoklama/"+tok.Token, url.Values{}).AssertRedirectBackWithErrors("token")

	c.AssertDatabaseCount("attendance_records", 2)

	// DB UNIQUE (23505) ihlali iç transaction (savepoint) içinde doğrudan doğrulanır.
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `INSERT INTO attendance_records
			(event_id, attendance_session_id, participant_user_id, participant_role, qr_token_id, source, status, changed_by)
			VALUES (?, ?, ?, 'participant', NULL, 'manual', 'present', ?)`, evID, sessID, kat1.ID, org.ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23505")
}

func TestYoklamaYetkiMatrisiVeIzolasyon(t *testing.T) {
	// NEDEN: Başka etkinliğin katılımcısı ve katılımcı olmayanlar (başvuran, eğitmen) QR kullanamaz; atanmamış eğitmen oturum açamaz/QR göremez (404); katılımcı başkasının devamını göremez.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evA := kampEtkinligiHazirla(t, c, "yoklama-yetki-a")
	evB := kampEtkinligiHazirla(t, c, "yoklama-yetki-b")

	orgA := kullanici(t, c, "yt-org-a", true, false)
	egitmenAtanmis := kullanici(t, c, "yt-egitmen-1", true, false)
	egitmenBosta := kullanici(t, c, "yt-egitmen-2", true, false)
	katA1 := kullanici(t, c, "yt-kat-a1", true, false)
	katA2 := kullanici(t, c, "yt-kat-a2", true, false)
	basvuranA := kullanici(t, c, "yt-basvuran-a", true, false)
	katB := kullanici(t, c, "yt-kat-b", true, false)

	etkinlikRolVer(c, evA, orgA.Email, models.EventOrganizer)
	etkinlikRolVer(c, evA, egitmenAtanmis.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, egitmenBosta.Email, models.EventInstructor)
	etkinlikRolVer(c, evA, katA1.Email, models.EventParticipant)
	etkinlikRolVer(c, evA, katA2.Email, models.EventParticipant)
	etkinlikRolVer(c, evA, basvuranA.Email, "applicant")
	etkinlikRolVer(c, evB, katB.Email, models.EventParticipant)

	orgABrowser := c.NewBrowser()
	atanmisBrowser := c.NewBrowser()
	bostaBrowser := c.NewBrowser()
	katA1Browser := c.NewBrowser()
	katA2Browser := c.NewBrowser()
	basvuranBrowser := c.NewBrowser()
	katBBrowser := c.NewBrowser()

	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgABrowser:     orgA.Email,
		atanmisBrowser:  egitmenAtanmis.Email,
		bostaBrowser:    egitmenBosta.Email,
		katA1Browser:    katA1.Email,
		katA2Browser:    katA2.Email,
		basvuranBrowser: basvuranA.Email,
		katBBrowser:     katB.Email,
	})

	trID := egitimOlustur(t, orgABrowser, evA, "Yetki Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon Y")
	egitmenAta(t, orgABrowser, evA, trID, egitmenAtanmis.ID, models.EventInstructor)

	// Atanmamış eğitmen oturum açamaz (404).
	bostaBrowser.Post(fmt.Sprintf("/etkinlikler/yoklama-yetki-a/kamp/%d/yoklama", trID), url.Values{
		"opens_at":  {"2027-03-08T10:00:00+03:00"},
		"closes_at": {"2027-03-08T11:30:00+03:00"},
	}).AssertNotFound()

	// Atanmış eğitmen oturum açar ve QR üretir.
	sessID := yoklamaOturumuAc(t, atanmisBrowser, "yoklama-yetki-a", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "")
	sessionURL := fmt.Sprintf("/etkinlikler/yoklama-yetki-a/kamp/%d/yoklama/%d", trID, sessID)
	tok := qrTokenUret(t, atanmisBrowser, "yoklama-yetki-a", trID, sessID)

	// Atanmamış eğitmen oturum ekranını göremez ve QR üretemez (404).
	bostaBrowser.Get(sessionURL).AssertNotFound()
	bostaBrowser.PostJSON(sessionURL+"/qr", nil).AssertNotFound()
	bostaBrowser.Post(sessionURL+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(katA1.ID, 10)},
		"status":              {models.AttendancePresent},
	}).AssertNotFound()

	// Başka etkinliğin katılımcısı, başvuran ve eğitmen QR ile kaydedilemez (403).
	katBBrowser.Post("/yoklama/"+tok.Token, url.Values{}).AssertForbidden()
	basvuranBrowser.Post("/yoklama/"+tok.Token, url.Values{}).AssertForbidden()
	atanmisBrowser.Post("/yoklama/"+tok.Token, url.Values{}).AssertForbidden()
	c.AssertDatabaseCount("attendance_records", 0)

	// Yalnız katA1 QR ile kaydedilir; katA2 kaydedilmez ve oturum kapatılır.
	katA1Browser.Post("/yoklama/"+tok.Token, url.Values{}).AssertRedirect("/etkinlikler/yoklama-yetki-a/kamp/devam")
	atanmisBrowser.Post(sessionURL+"/kapat", url.Values{}).AssertRedirect(sessionURL)

	// Katılımcı organizatör devam raporunu göremez (404).
	katA1Browser.Get(etkinlikYolu(evA) + "/devam").AssertNotFound()

	// Katılımcı /kamp/devam sayfasında yalnız kendi durumunu görür; JSON çözümlenerek başka kullanıcı verisi olmadığı doğrulanır.
	katA2Res := katA2Browser.Get("/etkinlikler/yoklama-yetki-a/kamp/devam").AssertOK()
	var payload struct {
		Props struct {
			Attendance services.ParticipantAttendanceView
		}
	}
	payload.Props.Attendance = katA2Res.Prop[services.ParticipantAttendanceView]("attendance")
	if payload.Props.Attendance.Metrics.PresentCount != 0 || payload.Props.Attendance.Metrics.UnexcusedCount != 1 {
		t.Fatalf("katA2 kendi mazeretsiz durumunu görmeliydi, gelen: %+v", payload.Props.Attendance.Metrics)
	}
	if len(payload.Props.Attendance.Sessions) != 1 || payload.Props.Attendance.Sessions[0].Status != models.AttendanceUnexcused {
		t.Fatalf("katA2 oturum listesinde yalnız kendi kaydını görmeliydi, gelen: %+v", payload.Props.Attendance.Sessions)
	}
	// Yanıtta diğer katılımcının e-postası yer almamalı (test kullanıcılarının adları aynı olduğundan e-posta denetlenir).
	if strings.Contains(katA2Res.Body, katA1.Email) {
		t.Fatalf("katA2 devam yanıtında katA1 bilgisi sızdı")
	}
}

func TestYoklamaManuelDuzeltmeVeDegisiklikGecmisi(t *testing.T) {
	// NEDEN: Manuel yoklama düzeltmesi gerekçesiz reddedilmeli (uygulama + DB trigger); gerekçeli değişiklik attendance_changes tablosuna düşmeli ve attendance_changes UPDATE/DELETE edilememeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-manuel")

	org := kullanici(t, c, "man-org", true, false)
	kat := kullanici(t, c, "man-kat", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, kat.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Manuel Yoklama Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon M")
	sessID := yoklamaOturumuAc(t, orgBrowser, "yoklama-manuel", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "")
	sessionURL := fmt.Sprintf("/etkinlikler/yoklama-manuel/kamp/%d/yoklama/%d", trID, sessID)

	// İlk manuel kayıt eklenir.
	orgBrowser.Post(sessionURL+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(kat.ID, 10)},
		"status":              {models.AttendanceUnexcused},
	}).AssertRedirect(sessionURL)

	recID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM attendance_records WHERE attendance_session_id = ? AND participant_user_id = ?`, sessID, kat.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Gerekçesiz değişiklik uygulamada reddedilir.
	orgBrowser.From(sessionURL).Post(sessionURL+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(kat.ID, 10)},
		"status":              {models.AttendanceExcused},
		"reason":              {"   "},
	}).AssertRedirectBackWithErrors("reason")
	c.AssertDatabaseCount("attendance_changes", 0)

	// Gerekçesiz doğrudan DB UPDATE trigger tarafından (23514) reddedilir.
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE attendance_records SET status = 'excused_absence', change_reason = '' WHERE id = ?`, recID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// Gerekçeli değişiklik kabul edilir ve attendance_changes'e yazılır.
	orgBrowser.Post(sessionURL+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(kat.ID, 10)},
		"status":              {models.AttendanceExcused},
		"reason":              {"Sağlık raporu sunuldu"},
	}).AssertRedirect(sessionURL)

	c.AssertDatabaseHas("attendance_records", db.Values{"id": recID, "status": models.AttendanceExcused})
	c.AssertDatabaseHas("attendance_changes", db.Values{
		"attendance_record_id": recID,
		"changed_by":           org.ID,
		"old_status":           models.AttendanceUnexcused,
		"new_status":           models.AttendanceExcused,
		"reason":               "Sağlık raporu sunuldu",
	})

	// Değişiklik geçmişi oturum sayfasında görünür.
	orgBrowser.Get(sessionURL).AssertOK().AssertInertia("Kamp/YoklamaOturumu").
		AssertProp("detail.changes.0.reason", "Sağlık raporu sunuldu").
		AssertProp("detail.changes.0.old_status", models.AttendanceUnexcused).
		AssertProp("detail.changes.0.new_status", models.AttendanceExcused)

	// attendance_changes UPDATE ve DELETE edilemez (append-only trigger).
	changeID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM attendance_changes WHERE attendance_record_id = ?`, recID)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE attendance_changes SET reason = 'Değiştirildi' WHERE id = ?`, changeID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `DELETE FROM attendance_changes WHERE id = ?`, changeID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")
}

func TestYoklamaDevamOraniVeOrganizatorRaporu(t *testing.T) {
	// NEDEN: 3 kapanmış oturumda present+late+excused için mazeretli paydadan düşülerek %100 hesaplanmalı; eşiği karşılamayan katılımcı organizatör filtresinde çıkmalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-oran")

	org := kullanici(t, c, "or-org", true, false)
	katBasarili := kullanici(t, c, "or-kat-basarili", true, false)
	katEksik := kullanici(t, c, "or-kat-eksik", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, katBasarili.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, katEksik.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	katBasariliBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:         org.Email,
		katBasariliBrowser: katBasarili.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Oran Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T16:00:00+03:00", "Salon O")
	s1 := yoklamaOturumuAc(t, orgBrowser, "yoklama-oran", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:00:00+03:00", "")
	s2 := yoklamaOturumuAc(t, orgBrowser, "yoklama-oran", trID, "2027-03-08T11:00:00+03:00", "2027-03-08T12:00:00+03:00", "")
	s3 := yoklamaOturumuAc(t, orgBrowser, "yoklama-oran", trID, "2027-03-08T12:00:00+03:00", "2027-03-08T13:00:00+03:00", "")

	kaydet := func(sessID, userID int64, status string) {
		u := fmt.Sprintf("/etkinlikler/yoklama-oran/kamp/%d/yoklama/%d", trID, sessID)
		orgBrowser.Post(u+"/kayit", url.Values{
			"participant_user_id": {strconv.FormatInt(userID, 10)},
			"status":              {status},
		}).AssertRedirect(u)
	}
	kapat := func(sessID int64) {
		u := fmt.Sprintf("/etkinlikler/yoklama-oran/kamp/%d/yoklama/%d", trID, sessID)
		orgBrowser.Post(u+"/kapat", url.Values{}).AssertRedirect(u)
	}

	// katBasarili: present, late, excused_absence -> (1+1)/(3-1) = %100.
	kaydet(s1, katBasarili.ID, models.AttendancePresent)
	kaydet(s2, katBasarili.ID, models.AttendanceLate)
	kaydet(s3, katBasarili.ID, models.AttendanceExcused)

	// katEksik: s1 present, s2 unexcused_absence, s3 kayıtsız (mazeretsiz sayılır) -> 1/3 = %33.33.
	kaydet(s1, katEksik.ID, models.AttendancePresent)
	kaydet(s2, katEksik.ID, models.AttendanceUnexcused)

	kapat(s1)
	kapat(s2)
	kapat(s3)

	// katBasarili kendi devam sayfasında %100 görür.
	katBasariliBrowser.Get("/etkinlikler/yoklama-oran/kamp/devam").AssertOK().AssertInertia("Kamp/Devam").
		AssertProp("attendance.metrics.rate", 100).
		AssertProp("attendance.metrics.counted_sessions", 2).
		AssertProp("attendance.metrics.excused_count", 1).
		AssertProp("attendance.metrics.meets_requirement", true)

	// Organizatör raporunda filtre=esik_alti yalnız katEksik'i döndürür.
	orgBrowser.Get(etkinlikYolu(evID)+"/devam?filtre=esik_alti").AssertOK().AssertInertia("Etkinlik/Devam").
		AssertProp("report.below_threshold_count", 1).
		AssertProp("report.participants.0.user_id", katEksik.ID).
		AssertProp("report.participants.0.metrics.rate", 33.33).
		AssertPropMissing("report.participants.1")
}

func TestYoklamaDevamsizlikUyariEpostasiBirKezGider(t *testing.T) {
	// NEDEN: Günlük uyarı görevi uyarı eşiğinin altına düşen katılımcıya bir kez e-posta göndermeli; ikinci çalıştırmada çift gönderim olmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-uyari")

	org := kullanici(t, c, "uy-org", true, false)
	katIyi := kullanici(t, c, "uy-kat-iyi", true, false)
	katRiskli := kullanici(t, c, "uy-kat-riskli", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, katIyi.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, katRiskli.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Uyarı Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T14:00:00+03:00", "Salon U")
	s1 := yoklamaOturumuAc(t, orgBrowser, "yoklama-uyari", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:00:00+03:00", "")
	s2 := yoklamaOturumuAc(t, orgBrowser, "yoklama-uyari", trID, "2027-03-08T11:00:00+03:00", "2027-03-08T12:00:00+03:00", "")

	// katIyi iki oturuma da katıldı (%100 >= %80); katRiskli birine katıldı (%50 < %80 uyarı eşiği).
	for _, sid := range []int64{s1, s2} {
		u := fmt.Sprintf("/etkinlikler/yoklama-uyari/kamp/%d/yoklama/%d", trID, sid)
		orgBrowser.Post(u+"/kayit", url.Values{
			"participant_user_id": {strconv.FormatInt(katIyi.ID, 10)},
			"status":              {models.AttendancePresent},
		}).AssertRedirect(u)
	}
	u1 := fmt.Sprintf("/etkinlikler/yoklama-uyari/kamp/%d/yoklama/%d", trID, s1)
	orgBrowser.Post(u1+"/kayit", url.Values{
		"participant_user_id": {strconv.FormatInt(katRiskli.ID, 10)},
		"status":              {models.AttendancePresent},
	}).AssertRedirect(u1)

	for _, sid := range []int64{s1, s2} {
		u := fmt.Sprintf("/etkinlikler/yoklama-uyari/kamp/%d/yoklama/%d", trID, sid)
		orgBrowser.Post(u+"/kapat", url.Values{}).AssertRedirect(u)
	}

	// İlk çalıştırmada yalnız katRiskli'ye 1 e-posta gider.
	if err := commands.SendAttendanceWarnings(c.Context()); err != nil {
		t.Fatal(err)
	}
	epostalar.AssertSentTimes[services.AttendanceWarningMail](1)
	c.AssertDatabaseHas("mail_deliveries", db.Values{
		"event_id":          evID,
		"recipient_user_id": katRiskli.ID,
		"kind":              models.MailKindAttendanceWarning,
		"status":            models.MailStatusSent,
	})
	c.AssertDatabaseMissing("mail_deliveries", db.Values{
		"event_id":          evID,
		"recipient_user_id": katIyi.ID,
		"kind":              models.MailKindAttendanceWarning,
	})

	// İkinci çalıştırmada tekrar gitmez (tekillik korunur).
	if err := commands.SendAttendanceWarnings(c.Context()); err != nil {
		t.Fatal(err)
	}
	epostalar.AssertSentTimes[services.AttendanceWarningMail](1)
	c.AssertDatabaseCount("mail_deliveries", 1)
}

func TestYoklamaHamQRTokeniVeritabanindaVeDenetimdeYok(t *testing.T) {
	// NEDEN: Güvenlik kuralı — ham QR token'ı veritabanına (yalnız 32 baytlık SHA-256 özeti) ve denetim kayıtlarına asla yazılmamalı.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "yoklama-guvenlik")

	org := kullanici(t, c, "gv-org", true, false)
	kat := kullanici(t, c, "gv-kat", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, kat.Email, models.EventParticipant)

	orgBrowser := c.NewBrowser()
	katBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email,
		katBrowser: kat.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Güvenlik Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T12:00:00+03:00", "Salon G")
	sessID := yoklamaOturumuAc(t, orgBrowser, "yoklama-guvenlik", trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:30:00+03:00", "")
	tok := qrTokenUret(t, orgBrowser, "yoklama-guvenlik", trID, sessID)
	katBrowser.Post("/yoklama/"+tok.Token, url.Values{}).AssertRedirect("/etkinlikler/yoklama-guvenlik/kamp/devam")

	// Oturum sayfası açılırken de token üretildiği için oturumda birden çok token olabilir: hepsi 32 bayt olmalı,
	// kullanılan token'ın SHA-256 özeti tam bir satırda bulunmalı, ham token hiçbir satırda olmamalı.
	storedDigests, err := db.Select[[]byte](c.Context(), `SELECT token_digest FROM attendance_qr_tokens WHERE attendance_session_id = ?`, sessID)
	if err != nil || len(storedDigests) == 0 {
		t.Fatalf("QR token satırı yok: %v", err)
	}
	wantDigest := sha256.Sum256([]byte(tok.Token))
	matches := 0
	for _, d := range storedDigests {
		if len(d) != 32 {
			t.Fatalf("token_digest 32 bayt değil (len=%d)", len(d))
		}
		if bytes.Equal(d, wantDigest[:]) {
			matches++
		}
		if bytes.Equal(d, []byte(tok.Token)) {
			t.Fatalf("ham QR token'ı veritabanında")
		}
	}
	if matches != 1 {
		t.Fatalf("kullanılan token'ın özeti bulunamadı (eşleşme=%d)", matches)
	}

	auditText, err := db.SelectOne[string](c.Context(), `SELECT coalesce(string_agg(coalesce(before_state::text, '') || ' ' || coalesce(after_state::text, ''), ' '), '')
		FROM audit_logs WHERE event_id = ?`, evID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditText, tok.Token) {
		t.Fatal("ham QR token'ı denetim kaydına sızdı")
	}
}
