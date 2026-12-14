package feature_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func arsivIcinZamanaGit(t *testing.T, c *laraveltest.Client, browsers map[*laraveltest.Client]string) {
	t.Helper()
	zamanaGitVeGirisYap(t, c, "2027-03-20T12:00:00+03:00", browsers)
}

func TestSertifikaKapaliYoklamaOlmadanUretilmez(t *testing.T) {
	e := butceOrtamiHazirla(t, "sertifika-yoklama-yok")
	user := kullanici(t, e.c, "sertifika-yoklama-yok-katilimci", true, false)
	etkinlikRolVer(e.c, e.evID, user.Email, models.EventParticipant)
	path := sertifikaYolu(e.evID)
	e.org.Get(path).AssertOK().AssertProp("page.kinds.0.eligible_count", 0).
		AssertProp("page.kinds.0.no_attendance.0", user.Name)
	e.org.Post(path+"/uret", url.Values{"kind": {models.CertificateParticipant}}).AssertRedirect(path)
	e.c.AssertDatabaseCount("certificates", 0)
	e.c.AssertDatabaseMissing("notifications", db.Values{"kind": models.NotificationCertificate})
}

func TestSertifikaButunYoklamalarMazeretliyseUretilmez(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "sertifika-mazeret")
	_, err := db.Exec(e.c.Context(), `UPDATE attendance_records SET status = ?, changed_by = ?, change_reason = 'Onaylı mazeret'
  WHERE event_id = ? AND participant_user_id = ?`, models.AttendanceExcused, e.org.ID, e.evID, e.iyi.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.orgBrowser.Get(sertifikaYolu(e.evID)).AssertOK().AssertProp("page.kinds.0.eligible_count", 0).
		AssertProp("page.kinds.0.no_attendance.0", e.iyi.Name)
	e.katilimBelgesiUret(t)
	e.c.AssertDatabaseCount("certificates", 0)
}

func TestDuyuruKuyruktaykenKaldirilanRolErisimiKapatir(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "duyuru-rol-kaldir")
	queue := queuetest.New(e.c, queuetest.Only(services.SendNotificationMail{}))
	path := etkinlikYolu(e.evID) + "/duyurular"
	e.orgBrowser.Post(path, duyuruFormu("Özel duyuru", "Görevli katılımcıya", []string{models.EventParticipant}, true, "")).AssertRedirect(path)
	e.iyiBrowser.Get("/bildirimler").AssertOK().AssertProp("page.notifications.0.title", "Özel duyuru")
	id, err := db.SelectOne[int64](e.c.Context(), "SELECT id FROM notifications WHERE user_id = ?", e.iyi.ID)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		e.iyiBrowser.Post(fmt.Sprintf("/bildirimler/%d/okundu", id), url.Values{}).AssertRedirect("/bildirimler")
	}
	for _, user := range []models.User{e.iyi, e.zayif} {
		e.c.Delete(fmt.Sprintf("%s/uyeler/%d", etkinlikYolu(e.evID), uyelikID(t, e.c, e.evID, user.ID, models.EventParticipant))).AssertRedirect(etkinlikYolu(e.evID))
	}
	queue.AssertPushedTimes[services.SendNotificationMail](2)
	for _, job := range queue.Pushed[services.SendNotificationMail]() {
		e.c.Attempt(job.Job).AssertSucceeded()
	}
	e.epostalar.AssertSentTimes[services.NotificationMail](0)
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"recipient_user_id": e.iyi.ID, "status": "skipped"})
	e.iyiBrowser.Get("/bildirimler").AssertOK().AssertPropMissing("page.notifications.0").AssertProp("page.unread", 0)
	e.iyiBrowser.Post(fmt.Sprintf("/bildirimler/%d/okundu", id), url.Values{}).AssertNotFound()
}

func TestHatirlatmaAtamasiKaldirilanEgitmeneGitmez(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "egitim-atama-kaldir")
	instructor := kullanici(t, e.c, "egitim-atama-kaldir-hoca", true, false)
	etkinlikRolVer(e.c, e.evID, instructor.Email, models.EventInstructor)
	training := egitimOlustur(t, e.orgBrowser, e.evID, "Hatırlatma Dersi", "2027-03-08T19:00:00+03:00", "2027-03-08T20:00:00+03:00", "Salon")
	assignment, err := db.SelectOne[int64](e.c.Context(), `INSERT INTO training_instructors (event_id,training_id,user_id,role)
  VALUES (?,?,?,'instructor') RETURNING id`, e.evID, training, instructor.ID)
	if err != nil {
		t.Fatal(err)
	}
	id, err := db.SelectOne[int64](e.c.Context(), `INSERT INTO mail_deliveries (event_id,kind,training_id,schedule_version,recipient_user_id,created_at)
  SELECT event_id,'hatirlatma_egitim',id,schedule_version,?,? FROM trainings WHERE id = ? RETURNING id`, instructor.ID, date.Now(e.c.Context()), training)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(e.c.Context(), "DELETE FROM training_instructors WHERE id = ?", assignment); err != nil {
		t.Fatal(err)
	}
	e.c.Attempt(services.SendNotificationMail{DeliveryID: id}).AssertSucceeded()
	e.epostalar.AssertSentTimes[services.NotificationMail](0)
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": id, "status": "skipped"})
}

func TestMaliYetkiAyniEtkinliktekiOrganizatorleriAyirir(t *testing.T) {
	e := butceOrtamiHazirla(t, "mali-yetki-ayri")
	line := e.kalemEkle(t, "gider", "mekan", "Kira", "100")
	entry := e.kayitEkle(t, line, 0, "50", "Kira ödemesi")
	uploadPath := fmt.Sprintf("%s/kayitlar/%d/belgeler", e.butce, entry)
	receiptFile := webtest.File{Field: "receipt", Name: "makbuz.pdf", Content: ornekPDF()}
	e.org.Upload(uploadPath, nil, receiptFile).AssertRedirect(e.butce)
	receipt := e.kimlik(t, "SELECT id FROM finance_entry_receipts WHERE event_id = ?", e.evID)
	outsider := kullanici(t, e.c, "mali-ikinci-organizator", true, false)
	etkinlikRolVer(e.c, e.evID, outsider.Email, models.EventOrganizer)
	other := kampEtkinligiHazirla(t, e.c, "mali-baska-etkinlik")
	etkinlikRolVer(e.c, other, outsider.Email, models.EventOrganizer)
	browser := e.c.NewBrowser()
	girisYap(browser, outsider.Email, eskiParola)
	browser.Get(etkinlikYolu(other) + "/butce").AssertOK()
	paths := []string{e.butce, fmt.Sprintf("%s/belgeler/%d", e.butce, receipt), e.butce + "/disa-aktar?bicim=csv"}
	for _, path := range paths {
		browser.Get(path).AssertNotFound()
		e.org.Get(path).AssertOK()
	}
	validEntry := url.Values{"budget_line_id": {fmt.Sprint(line)}, "amount": {"1"}, "occurred_on": {"2027-03-10"}, "description": {"Mali yazma"}}
	browser.Post(e.butce+"/kayitlar", validEntry).AssertNotFound()
	browser.Upload(uploadPath, nil, receiptFile).AssertNotFound()
	browser.Post(e.base+"/sponsorlar", url.Values{"name": {"Mali sponsor"}, "level": {"bronz"}, "support_type": {"nakdi"}}).AssertNotFound()
	browser.Get(e.base+"/istatistik").AssertOK().AssertProp("stats.can_see_finance", false).AssertProp("stats.budget", nil)
	setting := url.Values{"key": {"mali_yetkili_kullanicilar"}, "value": {fmt.Sprintf("[%d]", outsider.ID)}}
	browser.Post(e.base+"/ayarlar", setting).AssertNotFound()
	e.c.Post(e.base+"/ayarlar", setting).AssertRedirect(e.base)
	browser.Post(e.butce+"/kayitlar", validEntry).AssertRedirect(e.butce)
	browser.Get(paths[1]).AssertOK()
	e.org.Get(e.butce).AssertNotFound()
}

func TestArsivMetniMaskelenirVeKaldirmaAnlikGoruntuyuDegistirmez(t *testing.T) {
	e := butceOrtamiHazirla(t, "arsiv-kaldirma")
	const phone = "+90 (532) 123 45 67"
	const privateReason = "benzersiz-arsiv-kaldirma-gerekcesi"
	medyaBaglantiPaylas(e.org, e.slug, "Bilgi için "+phone, "public", nil)
	id := e.kimlik(t, "SELECT id FROM media_posts WHERE event_id = ?", e.evID)
	e.org.Post(medyaKararYolu(e.evID, id), url.Values{"decision": {"onayla"}})
	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	readSnapshot := func() string {
		raw, err := db.SelectOne[string](e.c.Context(), "SELECT snapshot::text FROM event_archives WHERE event_id = ?", e.evID)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	before := readSnapshot()
	if strings.Contains(before, phone) {
		t.Fatal("Telefon arşivde saklandı")
	}
	path := "/arsiv/" + e.slug
	guest := e.c.NewBrowser()
	guest.Get(path).AssertOK().AssertProp("archive.snapshot.media.0.caption", "[Gizlendi]").AssertDontSee(phone)
	removal := url.Values{"kind": {"media"}, "item_id": {fmt.Sprint(id)}, "reason_code": {"kisisel_veri"}, "reason": {privateReason}}
	participant := kullanici(t, e.c, "arsiv-kaldirma-yetkisiz", true, false)
	browser := e.c.NewBrowser()
	girisYap(browser, participant.Email, eskiParola)
	browser.Post(e.base+"/arsivden-kaldirmalar", removal).AssertNotFound()
	e.org.From(path).Post(e.base+"/arsivden-kaldirmalar", removal).AssertRedirect(path)
	guest.Get(path).AssertOK().AssertPropMissing("archive.snapshot.media.0")
	if after := readSnapshot(); after != before {
		t.Fatal("Arşiv satırı değişti")
	}
	e.c.AssertDatabaseHas("archive_removals", db.Values{"event_id": e.evID, "item_id": id, "reason": privateReason})
	veritabaniEtkinlikHatasi(t, e.c, "23514", "UPDATE archive_removals SET reason = 'başka' WHERE event_id = ?", e.evID)
	veritabaniEtkinlikHatasi(t, e.c, "23514", "DELETE FROM archive_removals WHERE event_id = ?", e.evID)
	assertAuditReason(t, e.c, e.evID, "arsiv_ogesi_kaldirildi", "kisisel_veri", privateReason)
}

func TestArsivSonuclariBeklerVeOncekiDurumuKaydeder(t *testing.T) {
	e := butceOrtamiHazirla(t, "arsiv-sonuc-zamani")
	e.c.PostJSON(e.base+"/durum", map[string]string{"status": "archived"}).AssertUnprocessable().AssertInvalid("status")
	e.c.AssertDatabaseCount("event_archives", 0)
	arsivIcinZamanaGit(t, e.c, nil)
	etkinlikDurum(e.c, e.evID, "archived")
	e.c.AssertDatabaseHas("event_archives", db.Values{"event_id": e.evID})
	previous, err := db.SelectOne[string](e.c.Context(), `SELECT before_state->>'event_status' FROM audit_logs
  WHERE event_id = ? AND action = 'etkinlik_durumu_degisti' AND after_state->>'event_status' = 'archived'`, e.evID)
	if err != nil || previous != "published" {
		t.Fatalf("Önceki durum %q, hata %v", previous, err)
	}
}

func TestArsivlenenEtkinlikKatilimBelgesiUretebilir(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "arsiv-katilim")
	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.orgBrowser: e.org.Email, e.iyiBrowser: e.iyi.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	e.katilimBelgesiUret(t)
	id, _ := e.belge(t, e.iyi.ID)
	e.iyiBrowser.Get(fmt.Sprintf("/sertifikalarim/%d/pdf", id)).AssertOK()
}

func TestArsivlenenEtkinlikOdulBelgesiUretebilir(t *testing.T) {
	e := jamTeslimOrtamHazirla(t, "arsiv-odul")
	now := date.Now(e.c.Context())
	game := jamJuriTestOyunuOlustur(t, e, e.team1ID, "arsiv-kazanan", "Arşiv kazananı", "", true, now.Add(-time.Minute))
	criterion := jamJuriKriterYayinla(t, e, tekJamKriteri)[0]
	judge, browser := jamRolTarayicisi(t, e, "arsiv-odul-juri", models.EventJudge)
	jamJuriAtama(t, e, []int64{judge.ID}, game.ID)
	score := jamDegerlendirmeYolu(e, game.ID)
	jamPuanGonder(browser, score, true, services.JuryScoreInput{CriterionID: criterion, Score: "12", Feedback: "Onaylandı"}).AssertRedirect(score)
	jamAyarKaydet(e, "odul_kategorileri", `[{"key":"genel","title":"Genel","kaynak":"genel","adet":1}]`)
	results := etkinlikYolu(e.evID) + "/sonuclar"
	e.orgBrowser.Post(results, nil).AssertRedirect(results)
	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.orgBrowser: e.org.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	path := sertifikaYolu(e.evID)
	e.orgBrowser.Post(path+"/uret", url.Values{"kind": {models.CertificateAward}}).AssertRedirect(path)
	e.c.AssertDatabaseHas("certificates", db.Values{"event_id": e.evID, "kind": models.CertificateAward, "recipient_user_id": e.u1.ID})
}

func TestEskiArsivAnlikGoruntusuTekKezDoldurulur(t *testing.T) {
	c := tests.New(t)
	actor := etkinlikAdmin(t, c)
	id := kampEtkinligiHazirla(t, c, "arsiv-eski-kayit")
	if _, err := db.Exec(c.Context(), "UPDATE events SET status = 'archived' WHERE id = ?", id); err != nil {
		t.Fatal(err)
	}
	c.NewBrowser().Get("/arsiv/arsiv-eski-kayit").AssertNotFound()
	for _, expected := range []int{1, 0} {
		got, err := services.From(c.Context()).Arsiv.Backfill(c.Context(), actor.ID)
		if err != nil || got != expected {
			t.Fatalf("Doldurulan %d, beklenen %d, hata %v", got, expected, err)
		}
	}
	c.AssertDatabaseHas("event_archives", db.Values{"event_id": id, "archived_by": actor.ID})
	c.NewBrowser().Get("/arsiv/arsiv-eski-kayit").AssertOK()
}

func TestEgitmenGideriManuelKalemleCiftSayilamaz(t *testing.T) {
	e := butceOrtamiHazirla(t, "butce-cift-egitmen")
	manual := e.kalemEkle(t, "gider", "mekan", "Manuel gider", "100")
	e.kayitEkle(t, manual, 0, "50", "Kira ödemesi")
	teacher := e.kalemEkle(t, "gider", "egitmen", "Eğitmen gideri", "100")
	e.org.From(e.butce).Put(fmt.Sprintf("%s/kalemler/%d", e.butce, manual), url.Values{
		"category": {"egitmen"}, "title": {"Manuel gider"}, "planned_amount": {"100"},
	}).AssertRedirectBackWithErrors("category")
	e.org.From(e.butce).Post(e.butce+"/kayitlar", url.Values{"budget_line_id": {fmt.Sprint(teacher)}, "amount": {"1"},
		"occurred_on": {"2027-03-10"}, "description": {"Manuel hakediş"},
	}).AssertRedirectBackWithErrors("budget_line_id")
	veritabaniEtkinlikHatasi(t, e.c, "23514", "UPDATE budget_lines SET category = 'egitmen' WHERE id = ?", manual)
	veritabaniEtkinlikHatasi(t, e.c, "23514", `INSERT INTO finance_entries
  (event_id,budget_line_id,kind,currency,amount,occurred_on,description,recorded_by,recorded_at)
  VALUES (?,?,'gider','TRY',1,'2027-03-10','Manuel hakediş',?,?)`, e.evID, teacher, e.orgUser.ID, date.Now(e.c.Context()))
}

func TestMakbuzPDFiDogrulanirVePNGYenidenKodlanir(t *testing.T) {
	e := butceOrtamiHazirla(t, "makbuz-dogrulama")
	line := e.kalemEkle(t, "gider", "mekan", "Kira", "100")
	entry := e.kayitEkle(t, line, 0, "50", "Makbuzlu gider")
	upload := fmt.Sprintf("%s/kayitlar/%d/belgeler", e.butce, entry)
	for _, bad := range []string{"%PDF-1.4\n<< /JavaScript (x) >>\n%%EOF", "%PDF-1.4\n<< /J#53 (x) >>\n%%EOF", "%PDF-1.4\nsonu-bozuk"} {
		e.org.From(e.butce).Upload(upload, nil, webtest.File{Field: "receipt", Name: "makbuz.pdf", Content: []byte(bad)}).AssertRedirectBackWithErrors("receipt")
	}
	e.org.From(e.butce).Upload(upload, nil, webtest.File{Field: "receipt", Name: "buyuk.png", Content: medyaPNGBomba(t)}).AssertRedirectBackWithErrors("receipt")
	e.c.AssertDatabaseCount("finance_entry_receipts", 0)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	const marker = "benzersiz-ek-png-verisi"
	e.org.Upload(upload, nil, webtest.File{Field: "receipt", Name: "makbuz.png", Content: append(buf.Bytes(), []byte(marker)...)}).AssertRedirect(e.butce)
	receipt := e.kimlik(t, "SELECT id FROM finance_entry_receipts WHERE event_id = ?", e.evID)
	res := e.org.Get(fmt.Sprintf("%s/belgeler/%d", e.butce, receipt)).AssertOK().AssertHeader("Content-Type", "image/jpeg")
	if strings.Contains(res.Body, marker) {
		t.Fatal("PNG sonuna eklenen veri saklandı")
	}
}

func TestTeslimatIsciTekrarindaBirKezGonderilirVeSuresiDoluncaDenenir(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "posta-lease")
	queue := queuetest.New(e.c, queuetest.Only(services.SendNotificationMail{}))
	path := etkinlikYolu(e.evID) + "/duyurular"
	e.orgBrowser.Post(path, duyuruFormu("Tek posta", "İşçi denemesi", []string{models.EventParticipant}, true, "")).AssertRedirect(path)
	jobs := queue.Pushed[services.SendNotificationMail]()
	if len(jobs) != 2 {
		t.Fatalf("Beklenen 2 iş, gelen %d", len(jobs))
	}
	first, second := jobs[0].Job, jobs[1].Job
	svc := services.From(e.c.Context())
	overlap := false
	previousSender := svc.Bildirim.MailSender
	t.Cleanup(func() { svc.Bildirim.MailSender = previousSender })
	svc.Bildirim.MailSender = func(ctx context.Context, address string, message mail.Mailable) error {
		if !overlap {
			overlap = true
			e.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": first.DeliveryID, "status": "sending"})
			if err := svc.Bildirim.ProcessNotificationMail(ctx, first.DeliveryID); err != nil {
				return err
			}
		}
		return mail.To(mail.Addr(address)).Send(ctx, message)
	}
	for range 2 {
		e.c.Attempt(first).AssertSucceeded()
	}
	e.epostalar.AssertSentTimes[services.NotificationMail](1)
	if _, err := db.Exec(e.c.Context(), "UPDATE mail_deliveries SET status = 'sending', lease_until = ? WHERE id = ?",
		date.Now(e.c.Context()).Add(-time.Minute), second.DeliveryID); err != nil {
		t.Fatal(err)
	}
	e.c.Attempt(second).AssertSucceeded()
	e.epostalar.AssertSentTimes[services.NotificationMail](1)
	got, err := services.From(e.c.Context()).Kabul.RetryDueMailDeliveries(e.c.Context())
	if err != nil || got != 1 {
		t.Fatalf("Tek teslimat tekrar denenmeli: %d, %v", got, err)
	}
	queue.AssertPushedTimes[services.SendNotificationMail](3)
	for range 2 {
		e.c.Attempt(second).AssertSucceeded()
	}
	e.epostalar.AssertSentTimes[services.NotificationMail](2)
	e.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": second.DeliveryID, "status": "sent", "lease_until": nil, "attempts": 1})
}

func assertAuditReason(t *testing.T, c *laraveltest.Client, eventID int64, action, code, raw string) {
	t.Helper()
	after, err := db.SelectOne[string](c.Context(), "SELECT after_state::text FROM audit_logs WHERE event_id = ? AND action = ?", eventID, action)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(after, raw) || !strings.Contains(after, code) {
		t.Fatalf("Geçersiz denetim içeriği: %s", after)
	}
}

func TestIptalVeModerasyonGerekceleriDenetimKaydinaKopyalanmaz(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "denetim-gerekce")
	const reason = "benzersiz-kisisel-gerekce"
	e.katilimBelgesiUret(t)
	certID, _ := e.belge(t, e.iyi.ID)
	path := sertifikaYolu(e.evID)
	e.orgBrowser.Post(fmt.Sprintf("%s/%d/iptal", path, certID), url.Values{"reason": {reason}}).AssertRedirect(path)
	assertAuditReason(t, e.c, e.evID, "sertifika_iptal_edildi", "belge_iptali", reason)
	medyaBaglantiPaylas(e.iyiBrowser, e.slug, "Denetim paylaşımı", "public", nil)
	postID := medyaSayisi(t, e.c, "SELECT id::int FROM media_posts WHERE event_id = ?", e.evID)
	e.orgBrowser.Post(medyaKararYolu(e.evID, int64(postID)), url.Values{"decision": {"reddet"}, "reason": {reason}}).
		AssertRedirect(etkinlikYolu(e.evID) + "/medya")
	e.c.AssertDatabaseHas("media_posts", db.Values{"id": postID, "status_reason": reason})
	assertAuditReason(t, e.c, e.evID, "medya_moderasyonu", "rejected", reason)
}

func TestPdfUretilemeyenSertifikaKaydedilmez(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, sertifikaOrtam)
	}{
		{"desteklenmeyen-ad", func(t *testing.T, e sertifikaOrtam) {
			if _, err := db.Exec(e.c.Context(), "UPDATE event_memberships SET public_name = 'Örnek 🦖' WHERE event_id = ? AND user_id = ?", e.evID, e.iyi.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"govde-tasmasi", func(t *testing.T, e sertifikaOrtam) {
			path := sertifikaYolu(e.evID)
			e.orgBrowser.Post(path+"/sablonlar", url.Values{"kind": {models.CertificateParticipant}, "title": {"Katılım"},
				"body": {"{{ad_soyad}}, {{etkinlik}}\n" + strings.Repeat("Bu satır belgede yer almalıdır.\n", 25)}, "signer_name": {"Örnek"}, "signer_title": {"Koordinatör"},
			}).AssertRedirect(path)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := sertifikaOrtamiHazirla(t, "pdf-"+tc.name)
			tc.change(t, e)
			e.katilimBelgesiUret(t)
			e.c.AssertDatabaseCount("certificates", 0)
			e.c.AssertDatabaseMissing("notifications", db.Values{"kind": models.NotificationCertificate})
			e.c.AssertDatabaseHas("certificate_batches", db.Values{"event_id": e.evID, "status": "completed", "issued_count": 0, "skipped_count": 1})
		})
	}
}

func TestBegeniEklemeVeKaldirmaIdempotenttir(t *testing.T) {
	e := sertifikaOrtamiHazirla(t, "begeni-tekil")
	wall := duvarYolu(e.slug)
	medyaBaglantiPaylas(e.iyiBrowser, e.slug, "Beğenilecek gönderi", "public", nil).AssertRedirect(wall)
	id := medyaSayisi(t, e.c, "SELECT id::int FROM media_posts WHERE event_id = ?", e.evID)
	e.orgBrowser.Post(medyaKararYolu(e.evID, int64(id)), url.Values{"decision": {"onayla"}}).AssertRedirect(etkinlikYolu(e.evID) + "/medya")
	path := fmt.Sprintf("%s/%d/begeni", wall, id)
	for range 2 {
		e.iyiBrowser.From(wall).Post(path, url.Values{}).AssertRedirect(wall)
	}
	e.c.AssertDatabaseCount("media_likes", 1)
	for range 2 {
		e.iyiBrowser.From(wall).Delete(path).AssertRedirect(wall)
	}
	e.c.AssertDatabaseCount("media_likes", 0)
}
