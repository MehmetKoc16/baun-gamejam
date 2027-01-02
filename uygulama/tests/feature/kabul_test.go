package feature_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/models"
	"app/services"
	"app/tests"
)

func davetEpostasindanAktivasyonTokeni(t *testing.T, epostalar *mailtest.Fake, email string) string {
	t.Helper()
	email = strings.ToLower(email)
	var token string
	for _, sent := range epostalar.Sent[services.InvitationMail]() {
		if sent.HasTo(email) && sent.Mailable.NeedsActivation {
			_, after, ok := strings.Cut(sent.Mailable.ActivationLink, "/aktivasyon#")
			if ok && len(after) == 43 {
				token = after
			}
		}
	}
	if token == "" {
		t.Fatalf("davet e-postasında aktivasyon bağlantısı bulunamadı: %s", email)
	}
	return token
}

func kabulKararVer(t *testing.T, orgBrowser *laraveltest.Client, eventID, appID int64, outcome, reason string, waitlistPos int) {
	t.Helper()
	vals := url.Values{
		"outcome": {outcome},
		"reason":  {reason},
	}
	if outcome == models.DecisionWaitlisted {
		vals.Set("waitlist_position", strconv.Itoa(waitlistPos))
	}
	detailURL := fmt.Sprintf("%s/basvurular/%d", etkinlikYolu(eventID), appID)
	orgBrowser.Post(detailURL+"/karar", vals).AssertRedirect(detailURL)
}

func kabulSQLStateKontrol(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("beklenen PostgreSQL SQLSTATE %s, ancak hata dönmedi", want)
	}
	var stateErr interface{ SQLState() string }
	if errors.As(err, &stateErr) {
		if stateErr.SQLState() != want {
			t.Fatalf("beklenen SQLSTATE %s, gelen %s (%v)", want, stateErr.SQLState(), err)
		}
		return
	}
	if want == "23514" && db.FailureOf(err) == db.CheckViolation {
		return
	}
	t.Fatalf("beklenen SQLSTATE %s, gelen hata tipi eşleşmedi: %v", want, err)
}

func TestKabulDavetGonderimiVeYetkiMatrisi(t *testing.T) {
	// NEDEN: Davet yalnız seçilen adaylara gönderilmeli, çift davet oluşmamalı, organizatör olmayan (sistem yöneticisi dahil) 404 almalıdır.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-yetki")
	evB := basvuruEtkinligiHazirla(t, c, "kabul-diger")

	org := kullanici(t, c, "kabul-org", true, false)
	orgB := kullanici(t, c, "kabul-org-b", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	etkinlikRolVer(c, evB, orgB.Email, "organizer")

	basvuruPenceresineGit(t, c)
	appAsil := ozelBasvuruGonder(t, c, epostalar, "kabul-yetki", "asil1@"+ornekEpostaAlani, "Asil Aday", "20272001", "programci", 3, facID, deptID, "")
	appYedek := ozelBasvuruGonder(t, c, epostalar, "kabul-yetki", "yedek1@"+ornekEpostaAlani, "Yedek Aday", "20272002", "programci", 2, facID, deptID, "")
	appRet := ozelBasvuruGonder(t, c, epostalar, "kabul-yetki", "ret1@"+ornekEpostaAlani, "Reddedilen Aday", "20272003", "programci", 1, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	orgBBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{
		orgBrowser:  org.Email,
		orgBBrowser: orgB.Email,
	})

	kabulKararVer(t, orgBrowser, evID, appAsil, models.DecisionSelected, "Yüksek puan", 0)
	kabulKararVer(t, orgBrowser, evID, appYedek, models.DecisionWaitlisted, "Yedek liste", 1)
	kabulKararVer(t, orgBrowser, evID, appRet, models.DecisionRejected, "Kontenjan dışı", 0)

	kabulURL := etkinlikYolu(evID) + "/kabul"

	// Sistem yöneticisi (etkinlikte organizer değil) ve başka etkinliğin organizatörü 404 alır.
	c.Get(kabulURL).AssertNotFound()
	c.Post(kabulURL+"/davet-gonder", url.Values{}).AssertNotFound()
	c.Post(kabulURL+"/suresi-dolanlari-isle", url.Values{}).AssertNotFound()
	c.Post(kabulURL+"/yedek-davet", url.Values{}).AssertNotFound()
	orgBBrowser.Get(kabulURL).AssertNotFound()
	orgBBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertNotFound()

	// Etkinliğin organizatörü davetleri gönderir.
	orgBrowser.Get(kabulURL).AssertOK().AssertInertia("Etkinlik/Kabul").
		AssertProp("overview.uninvited_selected", 1)
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)

	c.AssertDatabaseCount("invitations", 1)
	c.AssertDatabaseHas("invitations", db.Values{"event_id": evID, "application_id": appAsil, "status": models.InvitationPending})
	c.AssertDatabaseMissing("invitations", db.Values{"application_id": appYedek})
	c.AssertDatabaseMissing("invitations", db.Values{"application_id": appRet})
	c.AssertDatabaseHas("users", db.Values{"email": "asil1@" + ornekEpostaAlani, "is_active": false})
	c.AssertDatabaseCount("mail_deliveries", 1)
	c.AssertDatabaseHas("mail_deliveries", db.Values{"event_id": evID, "status": models.MailStatusSent, "attempts": 1})
	epostalar.AssertSentTimes[services.InvitationMail](1)

	// İkinci kez basınca çift davet ve çift mail_deliveries oluşmaz.
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 1)
	c.AssertDatabaseCount("mail_deliveries", 1)
	epostalar.AssertSentTimes[services.InvitationMail](1)

	// Denetim kaydında kişisel veri (öğrenci no, telefon, e-posta) bulunmamalı.
	auditText, err := db.SelectOne[string](c.Context(), `SELECT coalesce(string_agg(coalesce(after_state::text, ''), ' '), '')
		FROM audit_logs WHERE event_id = ? AND action = 'davet_olusturuldu'`, evID)
	if err != nil {
		t.Fatal(err)
	}
	for _, gizli := range []string{"20272001", "05550000001", "asil1@" + ornekEpostaAlani} {
		if strings.Contains(auditText, gizli) {
			t.Fatalf("kişisel veri denetim kaydına sızdı: %s", gizli)
		}
	}
}

func TestKabul05AktivasyonTekKullanimlikSureliVeOzetli(t *testing.T) {
	// NEDEN: Kabul 05 — aktivasyon bağlantısı tek kullanımlık ve süreli olmalı; DB'de ham token değil yalnız SHA-256 özeti saklanmalıdır.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-05")
	org := kullanici(t, c, "kabul05-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	basvuruPenceresineGit(t, c)
	app1 := ozelBasvuruGonder(t, c, epostalar, "kabul-05", "aktif1@"+ornekEpostaAlani, "Aktivasyon Bir", "20272101", "programci", 3, facID, deptID, "")
	app2 := ozelBasvuruGonder(t, c, epostalar, "kabul-05", "aktif2@"+ornekEpostaAlani, "Aktivasyon İki", "20272102", "programci", 3, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	kabulKararVer(t, orgBrowser, evID, app1, models.DecisionSelected, "Asil 1", 0)
	kabulKararVer(t, orgBrowser, evID, app2, models.DecisionSelected, "Asil 2", 0)
	orgBrowser.Post(etkinlikYolu(evID)+"/kabul/davet-gonder", url.Values{}).AssertRedirect(etkinlikYolu(evID) + "/kabul")

	token1 := davetEpostasindanAktivasyonTokeni(t, epostalar, "aktif1@"+ornekEpostaAlani)
	token2 := davetEpostasindanAktivasyonTokeni(t, epostalar, "aktif2@"+ornekEpostaAlani)

	// DB'de ham token yoktur, yalnız SHA-256 özeti vardır.
	user1ID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM users WHERE email = ?`, "aktif1@"+ornekEpostaAlani)
	if err != nil {
		t.Fatal(err)
	}
	digest1 := sha256.Sum256([]byte(token1))
	savedDigest, err := db.SelectOne[[]byte](c.Context(), `SELECT token_digest FROM auth_tokens
		WHERE user_id = ? AND purpose = 'activation' AND revoked_at IS NULL`, user1ID)
	if err != nil || !bytes.Equal(savedDigest, digest1[:]) {
		t.Fatalf("aktivasyon token SHA-256 özeti eşleşmedi: %v", err)
	}
	leaked, err := db.SelectOne[bool](c.Context(), `SELECT EXISTS (SELECT 1 FROM auth_tokens WHERE row_to_json(auth_tokens)::text LIKE ?)
		OR EXISTS (SELECT 1 FROM mail_deliveries WHERE row_to_json(mail_deliveries)::text LIKE ?)
		OR EXISTS (SELECT 1 FROM audit_logs WHERE row_to_json(audit_logs)::text LIKE ?)`,
		"%"+token1+"%", "%"+token1+"%", "%"+token1+"%")
	if err != nil || leaked {
		t.Fatalf("ham token veritabanına yazıldı: leaked=%v err=%v", leaked, err)
	}

	// İlk kullanım başarılı, ikinci kullanım reddedilir.
	aday1 := c.NewBrowser()
	aday1.PostJSON("/aktivasyon", baglantiFormu(token1, yeniParola)).AssertNoContent()
	aday1.PostJSON("/aktivasyon", baglantiFormu(token1, eskiParola)).AssertUnprocessable().AssertInvalid("token")
	c.AssertDatabaseHas("users", db.Values{"id": user1ID, "is_active": true})

	// 72 saat sonra ikinci adayın süresi dolan aktivasyon token'ı reddedilir.
	c.Travel(72 * time.Hour)
	aday2 := c.NewBrowser()
	aday2.PostJSON("/aktivasyon", baglantiFormu(token2, yeniParola)).AssertUnprocessable().AssertInvalid("token")
	c.AssertDatabaseHas("users", db.Values{"email": "aktif2@" + ornekEpostaAlani, "is_active": false})
}

func TestKabul04EpostaHatasindaKayitKorunurVeYenidenGonderilir(t *testing.T) {
	// NEDEN: Kabul 04 — e-posta gönderimi başarısız olsa bile davet ve hesap korunur, hata temizlenerek kaydedilir ve yeniden denemede gönderilir.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-04")
	org := kullanici(t, c, "kabul04-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	basvuruPenceresineGit(t, c)
	const adayEmail = "posta04@" + ornekEpostaAlani
	appID := ozelBasvuruGonder(t, c, epostalar, "kabul-04", adayEmail, "Posta Adayı", "20272201", "programci", 3, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	kabulKararVer(t, orgBrowser, evID, appID, models.DecisionSelected, "Asil", 0)

	// İlk gönderimde içinde e-posta adresi ve gizli token geçen bir SMTP hatası üret.
	services.From(c.Context()).Kabul.MailSender = func(_ context.Context, _ string, _ mail.Mailable) error {
		return fmt.Errorf("SMTP 550 hata alici=%s link=https://ornek.test/aktivasyon#GizliToken123456789012345678901234", adayEmail)
	}
	t.Cleanup(func() {
		services.From(c.Context()).Kabul.MailSender = nil
	})

	kabulURL := etkinlikYolu(evID) + "/kabul"
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)

	// Davet ve kullanıcı hesabı korunur; mail_deliveries failed ve attempts=1 olur.
	c.AssertDatabaseHas("invitations", db.Values{"event_id": evID, "application_id": appID, "status": models.InvitationPending})
	c.AssertDatabaseHas("users", db.Values{"email": adayEmail, "is_active": false})

	deliv, err := db.SelectOne[struct {
		ID            int64
		Status        string
		Attempts      int
		LastError     *string
		NextAttemptAt *time.Time
	}](c.Context(), `SELECT id, status, attempts, last_error, next_attempt_at FROM mail_deliveries WHERE event_id = ?`, evID)
	if err != nil {
		t.Fatal(err)
	}
	if deliv.Status != models.MailStatusFailed || deliv.Attempts != 1 || deliv.NextAttemptAt == nil || deliv.LastError == nil {
		t.Fatalf("beklenen failed/attempts=1/next_attempt_at/last_error, gelen: %+v", deliv)
	}
	if strings.Contains(*deliv.LastError, adayEmail) || strings.Contains(*deliv.LastError, "GizliToken") {
		t.Fatalf("last_error temizlenmemiş: %s", *deliv.LastError)
	}

	// Mail sürücüsü düzelir; 2 dakika ileri sarıp zamanlanmış yeniden denemeyi çalıştır.
	services.From(c.Context()).Kabul.MailSender = nil
	c.Travel(2 * time.Minute)
	retried, err := services.From(c.Context()).Kabul.RetryDueMailDeliveries(c.Context())
	if err != nil || retried != 1 {
		t.Fatalf("yeniden deneme beklenen 1, gelen=%d err=%v", retried, err)
	}
	c.AssertDatabaseHas("mail_deliveries", db.Values{"id": deliv.ID, "status": models.MailStatusSent, "attempts": 2})
	epostalar.AssertSentTimes[services.InvitationMail](1)

	// Organizatör "Yeniden gönder" dediğinde eski aktivasyon token'ı iptal edilir, yeni token üretilir.
	ilkToken := davetEpostasindanAktivasyonTokeni(t, epostalar, adayEmail)
	orgBrowser.Post(fmt.Sprintf("%s/postalar/%d/yeniden-gonder", kabulURL, deliv.ID), url.Values{}).AssertRedirect(kabulURL)
	epostalar.AssertSentTimes[services.InvitationMail](2)
	yeniToken := davetEpostasindanAktivasyonTokeni(t, epostalar, adayEmail)
	if ilkToken == yeniToken {
		t.Fatal("yeniden gönderimde yeni aktivasyon token'ı üretilmedi")
	}
	// Eski token artık geçersiz, yeni token geçerli.
	aday := c.NewBrowser()
	aday.PostJSON("/aktivasyon", baglantiFormu(ilkToken, yeniParola)).AssertUnprocessable().AssertInvalid("token")
	aday.PostJSON("/aktivasyon", baglantiFormu(yeniToken, yeniParola)).AssertNoContent()
}

func TestKabulKatilimOnayiReddiSahiplikVeSureKontrolu(t *testing.T) {
	// NEDEN: Davete yalnız sahibi süresi içinde yanıt verebilir; onay kotayı ve participant rolünü yazar, ret sayaca dokunmaz.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-yanit")
	org := kullanici(t, c, "kabul-yanit-org", true, false)
	yabanci := kullanici(t, c, "kabul-yabanci", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	basvuruPenceresineGit(t, c)
	app1 := ozelBasvuruGonder(t, c, epostalar, "kabul-yanit", "onay1@"+ornekEpostaAlani, "Onay Adayı", "20272301", "programci", 3, facID, deptID, "")
	app2 := ozelBasvuruGonder(t, c, epostalar, "kabul-yanit", "ret2@"+ornekEpostaAlani, "Ret Adayı", "20272302", "programci", 3, facID, deptID, "")
	app3 := ozelBasvuruGonder(t, c, epostalar, "kabul-yanit", "gec3@"+ornekEpostaAlani, "Geç Aday", "20272303", "programci", 3, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	kabulKararVer(t, orgBrowser, evID, app1, models.DecisionSelected, "Asil 1", 0)
	kabulKararVer(t, orgBrowser, evID, app2, models.DecisionSelected, "Asil 2", 0)
	kabulKararVer(t, orgBrowser, evID, app3, models.DecisionSelected, "Asil 3", 0)
	orgBrowser.Post(etkinlikYolu(evID)+"/kabul/davet-gonder", url.Values{}).AssertRedirect(etkinlikYolu(evID) + "/kabul")

	tok1 := davetEpostasindanAktivasyonTokeni(t, epostalar, "onay1@"+ornekEpostaAlani)
	tok2 := davetEpostasindanAktivasyonTokeni(t, epostalar, "ret2@"+ornekEpostaAlani)
	tok3 := davetEpostasindanAktivasyonTokeni(t, epostalar, "gec3@"+ornekEpostaAlani)

	b1 := c.NewBrowser()
	b1.PostJSON("/aktivasyon", baglantiFormu(tok1, yeniParola)).AssertNoContent()
	girisYap(b1, "onay1@"+ornekEpostaAlani, yeniParola)

	b2 := c.NewBrowser()
	b2.PostJSON("/aktivasyon", baglantiFormu(tok2, yeniParola)).AssertNoContent()
	girisYap(b2, "ret2@"+ornekEpostaAlani, yeniParola)

	b3 := c.NewBrowser()
	b3.PostJSON("/aktivasyon", baglantiFormu(tok3, yeniParola)).AssertNoContent()

	// Daveti olmayan başka kullanıcı 404 alır.
	bYabanci := c.NewBrowser()
	girisYap(bYabanci, yabanci.Email, eskiParola)
	bYabanci.Get("/etkinlikler/kabul-yanit/davet").AssertNotFound()
	bYabanci.Post("/etkinlikler/kabul-yanit/davet/onayla", url.Values{}).AssertNotFound()
	bYabanci.Post("/etkinlikler/kabul-yanit/davet/reddet", url.Values{}).AssertNotFound()

	// 1. aday kendi davetini görür ve onaylar -> confirmed, accepted_count=1, participant üyeliği.
	b1.Get("/etkinlikler/kabul-yanit/davet").AssertOK().AssertInertia("Etkinlik/Davet").
		AssertProp("invitation.status", models.InvitationPending).
		AssertProp("invitation.can_respond", true)
	b1.Post("/etkinlikler/kabul-yanit/davet/onayla", url.Values{}).AssertRedirect("/etkinlikler/kabul-yanit/davet")

	c.AssertDatabaseHas("invitations", db.Values{"application_id": app1, "status": models.InvitationConfirmed})
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": evID, "category": "programci", "accepted_count": 1})
	user1ID, _ := db.SelectOne[int64](c.Context(), `SELECT id FROM users WHERE email = ?`, "onay1@"+ornekEpostaAlani)
	c.AssertDatabaseHas("event_memberships", db.Values{"event_id": evID, "user_id": user1ID, "role": models.EventParticipant, "revoked_at": nil})

	// 2. aday reddeder -> declined, accepted_count değişmez.
	b2.Post("/etkinlikler/kabul-yanit/davet/reddet", url.Values{}).AssertRedirect("/etkinlikler/kabul-yanit/davet")
	c.AssertDatabaseHas("invitations", db.Values{"application_id": app2, "status": models.InvitationDeclined})
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": evID, "category": "programci", "accepted_count": 1})

	// 3. aday için 73 saat ileri sar (onay süresi 72 saat) -> onay reddedilir, davet pending kalır.
	c.Travel(73 * time.Hour)
	b3.Post("/cikis", url.Values{})
	girisYap(b3, "gec3@"+ornekEpostaAlani, yeniParola)
	b3.From("/etkinlikler/kabul-yanit/davet").Post("/etkinlikler/kabul-yanit/davet/onayla", url.Values{}).
		AssertRedirectBackWithErrors("invitation")
	c.AssertDatabaseHas("invitations", db.Values{"application_id": app3, "status": models.InvitationPending})
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": evID, "category": "programci", "accepted_count": 1})

	// Yanıtlanmış davetin kuyruktaki hatırlatması gönderilmez, 'queued' kalmaz; gerekçeyle son duruma geçer.
	onceki := len(epostalar.Sent[services.InvitationMail]())
	for _, app := range []int64{app1, app2} {
		id, err := db.SelectOne[int64](c.Context(), `INSERT INTO mail_deliveries (event_id, invitation_id, kind, recipient_user_id, created_at)
			SELECT i.event_id, i.id, 'reminder', i.user_id, now() FROM invitations i WHERE i.application_id = ? RETURNING id`, app)
		if err != nil {
			t.Fatal(err)
		}
		c.Attempt(services.SendInvitationMail{DeliveryID: id}).AssertSucceeded()
		c.AssertDatabaseHas("mail_deliveries", db.Values{"id": id, "status": models.MailStatusSkipped,
			"last_error": "Davet artık yanıt beklemiyor.", "attempts": 0})
	}
	if got := len(epostalar.Sent[services.InvitationMail]()); got != onceki {
		t.Fatalf("yanıtlanmış davete hatırlatma gönderilmemeli: %d -> %d", onceki, got)
	}
}

func TestKabulTriggerKontenjanDolumuVeTerminalDurumKorumasi(t *testing.T) {
	// NEDEN: Trigger kapasite doluyken confirmed geçişini 23514 ile reddetmeli, terminal durumdan dönüşü yasaklamalı ve withdrawn'da koltuğu bırakmalıdır.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-trigger")
	// Programcı kapasitesini 1'e indir.
	c.Post(etkinlikYolu(evID)+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"1"}}).AssertRedirect(etkinlikYolu(evID))
	org := kullanici(t, c, "kabul-trig-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	basvuruPenceresineGit(t, c)
	app1 := ozelBasvuruGonder(t, c, epostalar, "kabul-trigger", "trig1@"+ornekEpostaAlani, "Trig Bir", "20272401", "programci", 3, facID, deptID, "")
	app2 := ozelBasvuruGonder(t, c, epostalar, "kabul-trigger", "trig2@"+ornekEpostaAlani, "Trig İki", "20272402", "programci", 3, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	// Testte iki bekleyen davet hazırlamak için önce kapasiteyi 2 yapıp ikisini de seç ve davet gönder, sonra kapasiteyi 1'e düşür.
	c.Post(etkinlikYolu(evID)+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"2"}}).AssertRedirect(etkinlikYolu(evID))
	kabulKararVer(t, orgBrowser, evID, app1, models.DecisionSelected, "Asil 1", 0)
	kabulKararVer(t, orgBrowser, evID, app2, models.DecisionSelected, "Asil 2", 0)
	orgBrowser.Post(etkinlikYolu(evID)+"/kabul/davet-gonder", url.Values{}).AssertRedirect(etkinlikYolu(evID) + "/kabul")
	c.Post(etkinlikYolu(evID)+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"1"}}).AssertRedirect(etkinlikYolu(evID))

	tok1 := davetEpostasindanAktivasyonTokeni(t, epostalar, "trig1@"+ornekEpostaAlani)
	tok2 := davetEpostasindanAktivasyonTokeni(t, epostalar, "trig2@"+ornekEpostaAlani)

	b1 := c.NewBrowser()
	b1.PostJSON("/aktivasyon", baglantiFormu(tok1, yeniParola)).AssertNoContent()
	girisYap(b1, "trig1@"+ornekEpostaAlani, yeniParola)
	b1.Post("/etkinlikler/kabul-trigger/davet/onayla", url.Values{}).AssertRedirect("/etkinlikler/kabul-trigger/davet")
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": evID, "category": "programci", "accepted_count": 1})

	// 2. aday kapasite doluyken onaylamaya çalışır -> reddedilir (409 JSON veya hata), davet pending kalır.
	b2 := c.NewBrowser()
	b2.PostJSON("/aktivasyon", baglantiFormu(tok2, yeniParola)).AssertNoContent()
	girisYap(b2, "trig2@"+ornekEpostaAlani, yeniParola)
	b2.From("/etkinlikler/kabul-trigger/davet").Post("/etkinlikler/kabul-trigger/davet/onayla", url.Values{}).
		AssertRedirectBackWithErrors("invitation")
	b2.PostJSON("/etkinlikler/kabul-trigger/davet/onayla", map[string]string{}).AssertStatus(409)
	c.AssertDatabaseHas("invitations", db.Values{"application_id": app2, "status": models.InvitationPending})

	inv1ID, _ := db.SelectOne[int64](c.Context(), `SELECT id FROM invitations WHERE application_id = ?`, app1)
	inv2ID, _ := db.SelectOne[int64](c.Context(), `SELECT id FROM invitations WHERE application_id = ?`, app2)
	now := time.Date(2027, 3, 8, 11, 0, 0, 0, time.UTC)

	// Doğrudan SQL ile kapasite doluyken confirmed'a geçiş 23514 verir (iç transaction/savepoint).
	err := db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE invitations SET status = 'confirmed', responded_at = ? WHERE id = ?`, now, inv2ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// confirmed -> pending dönüş yasak (23514).
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE invitations SET status = 'pending', responded_at = NULL WHERE id = ?`, inv1ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")

	// confirmed -> withdrawn koltuğu bırakır (accepted_count 1 -> 0).
	if _, err := db.Exec(c.Context(), `UPDATE invitations SET status = 'withdrawn', responded_at = ? WHERE id = ?`, now, inv1ID); err != nil {
		t.Fatalf("withdrawn geçişi başarısız: %v", err)
	}
	c.AssertDatabaseHas("event_quotas", db.Values{"event_id": evID, "category": "programci", "accepted_count": 0})

	// Terminal durumdan (withdrawn -> confirmed) dönüş yasak (23514).
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, `UPDATE invitations SET status = 'confirmed', responded_at = ? WHERE id = ?`, now, inv1ID)
		return err
	})
	kabulSQLStateKontrol(t, err, "23514")
}

func TestKabulSuresiDolanlarVeYedekDaveti(t *testing.T) {
	// NEDEN: Süresi dolan bekleyen davetler expired yapılmalı; yedek daveti yalnız boş yer kadar ve waitlist_position sırasıyla gitmelidir.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-yedek")
	c.Post(etkinlikYolu(evID)+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"2"}}).AssertRedirect(etkinlikYolu(evID))
	org := kullanici(t, c, "kabul-yedek-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")

	basvuruPenceresineGit(t, c)
	appAsil1 := ozelBasvuruGonder(t, c, epostalar, "kabul-yedek", "yasil1@"+ornekEpostaAlani, "Asil Bir", "20272501", "programci", 3, facID, deptID, "")
	appAsil2 := ozelBasvuruGonder(t, c, epostalar, "kabul-yedek", "yasil2@"+ornekEpostaAlani, "Asil İki", "20272502", "programci", 3, facID, deptID, "")
	appYedek1 := ozelBasvuruGonder(t, c, epostalar, "kabul-yedek", "yyedek1@"+ornekEpostaAlani, "Yedek Bir", "20272503", "programci", 2, facID, deptID, "")
	appYedek2 := ozelBasvuruGonder(t, c, epostalar, "kabul-yedek", "yyedek2@"+ornekEpostaAlani, "Yedek İki", "20272504", "programci", 2, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})

	kabulKararVer(t, orgBrowser, evID, appAsil1, models.DecisionSelected, "Asil 1", 0)
	kabulKararVer(t, orgBrowser, evID, appAsil2, models.DecisionSelected, "Asil 2", 0)
	// Yedek sırasını bilerek ters uygulama sırasıyla veriyoruz ki waitlist_position sırası doğrulansın.
	kabulKararVer(t, orgBrowser, evID, appYedek2, models.DecisionWaitlisted, "Yedek 1", 1)
	kabulKararVer(t, orgBrowser, evID, appYedek1, models.DecisionWaitlisted, "Yedek 2", 2)

	kabulURL := etkinlikYolu(evID) + "/kabul"
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)

	// 1. asil onaylar, 2. asil yanıt vermez.
	tok1 := davetEpostasindanAktivasyonTokeni(t, epostalar, "yasil1@"+ornekEpostaAlani)
	b1 := c.NewBrowser()
	b1.PostJSON("/aktivasyon", baglantiFormu(tok1, yeniParola)).AssertNoContent()
	girisYap(b1, "yasil1@"+ornekEpostaAlani, yeniParola)
	b1.Post("/etkinlikler/kabul-yedek/davet/onayla", url.Values{}).AssertRedirect("/etkinlikler/kabul-yedek/davet")

	// Henüz boş yer yok (accepted=1, pending=1, capacity=2) -> yedek davet gönderilmez.
	orgBrowser.Post(kabulURL+"/yedek-davet", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 2)

	// 73 saat ileri sar -> 2. asilin süresi dolar.
	zamanaGitVeGirisYap(t, c, "2027-03-11T11:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	orgBrowser.Post(kabulURL+"/suresi-dolanlari-isle", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseHas("invitations", db.Values{"application_id": appAsil2, "status": models.InvitationExpired})

	// Aynı karar ikinci davet üretmez; toplu gönderim süresini geçiren asile geri dönmez.
	orgBrowser.Get(kabulURL).AssertOK().AssertProp("overview.uninvited_selected", 0)
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 2)

	// Şimdi 1 boş yer var -> yedek davet et -> yalnız waitlist_position=1 olan appYedek2 davet edilir!
	orgBrowser.Post(kabulURL+"/yedek-davet", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 3)
	c.AssertDatabaseHas("invitations", db.Values{"application_id": appYedek2, "status": models.InvitationPending})
	c.AssertDatabaseMissing("invitations", db.Values{"application_id": appYedek1})
	c.AssertDatabaseHas("selection_decisions", db.Values{
		"application_id": appYedek2,
		"outcome":        models.DecisionSelected,
		"reason":         "yedekten davet: sıra 1",
	})

	// Etkinlikten çıkarılan katılımcı ancak yeni bir asil kararıyla yeniden davet edilir.
	user1ID, err := db.SelectOne[int64](c.Context(), `SELECT id FROM users WHERE email = ?`, "yasil1@"+ornekEpostaAlani)
	if err != nil {
		t.Fatal(err)
	}
	c.Delete(fmt.Sprintf("%s/uyeler/%d", etkinlikYolu(evID), uyelikID(t, c, evID, user1ID, models.EventParticipant)))
	c.AssertDatabaseHas("invitations", db.Values{"application_id": appAsil1, "status": models.InvitationWithdrawn})
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 3)
}

func TestKabulYeniAsilKarariYenidenDavetEder(t *testing.T) {
	// NEDEN: Daveti reddeden aday kendiliğinden geri dönmemeli ama organizatör bilerek yeni karar verirse davet edilebilmeli.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "kabul-yeni-karar")
	org := kullanici(t, c, "kabul-yeni-karar-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)
	email := "yenikarar@" + ornekEpostaAlani
	app := ozelBasvuruGonder(t, c, epostalar, "kabul-yeni-karar", email, "Yeni Karar", "20272601", "programci", 3, facID, deptID, "")

	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	kabulURL := etkinlikYolu(evID) + "/kabul"
	kabulKararVer(t, orgBrowser, evID, app, models.DecisionSelected, "İlk karar", 0)
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)

	aday := c.NewBrowser()
	aday.PostJSON("/aktivasyon", baglantiFormu(davetEpostasindanAktivasyonTokeni(t, epostalar, email), yeniParola)).AssertNoContent()
	girisYap(aday, email, yeniParola)
	aday.Post("/etkinlikler/kabul-yeni-karar/davet/reddet", url.Values{}).AssertRedirect("/etkinlikler/kabul-yeni-karar/davet")
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 1)

	c.Travel(time.Minute)
	kabulKararVer(t, orgBrowser, evID, app, models.DecisionSelected, "Aday fikrini değiştirdi", 0)
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)
	c.AssertDatabaseCount("invitations", 2)
	c.AssertDatabaseHas("invitations", db.Values{"application_id": app, "status": models.InvitationPending})
}
