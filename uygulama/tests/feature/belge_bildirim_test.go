package feature_test

import (
	"fmt"
	"go.laravel.com/config"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/commands"
	"app/models"
	"app/services"
	"app/tests"
)

type sertifikaOrtam struct {
	c          *laraveltest.Client
	epostalar  *mailtest.Fake
	evID       int64
	slug       string
	org        models.User
	orgBrowser *laraveltest.Client
	iyi        models.User
	iyiBrowser *laraveltest.Client
	zayif      models.User
	zayifB     *laraveltest.Client
}

func sertifikaYolu(evID int64) string { return etkinlikYolu(evID) + "/sertifikalar" }

// sertifikaOrtamiHazirla iki kapalı yoklama oturumu olan bir kamp kurar: "iyi" katılımcı
// iki oturuma da katılır (%100), "zayıf" katılımcı yalnız birine (%50; varsayılan %70 devam eşiğinin altında).
func sertifikaOrtamiHazirla(t *testing.T, slug string) sertifikaOrtam {
	t.Helper()
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, slug)

	org := kullanici(t, c, slug+"-org", true, false)
	iyi := kullanici(t, c, slug+"-iyi", true, false)
	zayif := kullanici(t, c, slug+"-zayif", true, false)
	etkinlikRolVer(c, evID, org.Email, models.EventOrganizer)
	etkinlikRolVer(c, evID, iyi.Email, models.EventParticipant)
	etkinlikRolVer(c, evID, zayif.Email, models.EventParticipant)

	orgBrowser, iyiBrowser, zayifB := c.NewBrowser(), c.NewBrowser(), c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:05:00+03:00", map[*laraveltest.Client]string{
		orgBrowser: org.Email, iyiBrowser: iyi.Email, zayifB: zayif.Email,
	})

	trID := egitimOlustur(t, orgBrowser, evID, "Belge Dersi", "2027-03-08T10:00:00+03:00", "2027-03-08T14:00:00+03:00", "Salon B")
	s1 := yoklamaOturumuAc(t, orgBrowser, slug, trID, "2027-03-08T10:00:00+03:00", "2027-03-08T11:00:00+03:00", "")
	s2 := yoklamaOturumuAc(t, orgBrowser, slug, trID, "2027-03-08T11:00:00+03:00", "2027-03-08T12:00:00+03:00", "")
	kayit := func(sid int64, user models.User) {
		u := fmt.Sprintf("/etkinlikler/%s/kamp/%d/yoklama/%d", slug, trID, sid)
		orgBrowser.Post(u+"/kayit", url.Values{
			"participant_user_id": {strconv.FormatInt(user.ID, 10)},
			"status":              {models.AttendancePresent},
		}).AssertRedirect(u)
	}
	kayit(s1, iyi)
	kayit(s2, iyi)
	kayit(s1, zayif)
	for _, sid := range []int64{s1, s2} {
		u := fmt.Sprintf("/etkinlikler/%s/kamp/%d/yoklama/%d", slug, trID, sid)
		orgBrowser.Post(u+"/kapat", url.Values{}).AssertRedirect(u)
	}
	return sertifikaOrtam{c: c, epostalar: epostalar, evID: evID, slug: slug, org: org, orgBrowser: orgBrowser,
		iyi: iyi, iyiBrowser: iyiBrowser, zayif: zayif, zayifB: zayifB}
}

func (env sertifikaOrtam) katilimBelgesiUret(t *testing.T) {
	t.Helper()
	env.orgBrowser.Post(sertifikaYolu(env.evID)+"/uret", url.Values{"kind": {models.CertificateParticipant}}).
		AssertRedirect(sertifikaYolu(env.evID))
}

func (env sertifikaOrtam) belge(t *testing.T, userID int64) (int64, string) {
	t.Helper()
	row, err := db.SelectOne[struct {
		ID            int64
		CertificateNo string
	}](env.c.Context(), `SELECT id, certificate_no FROM certificates WHERE event_id = ? AND recipient_user_id = ? AND kind = 'katilim'`,
		env.evID, userID)
	if err != nil {
		t.Fatal(err)
	}
	return row.ID, row.CertificateNo
}

func TestKabul22IptalEdilenSertifikaGecersizdir(t *testing.T) {
	// NEDEN: Kabul 22 — iptal edilen belge herkese açık doğrulamada "iptal" görünür, sahibi artık indiremez; iptal gerekçe ister, geçmişe eklenir ve DB trigger'ı iptali geri almayı, içeriği değiştirmeyi veya belgeyi silmeyi reddeder.
	env := sertifikaOrtamiHazirla(t, "belge-kabul22")
	env.katilimBelgesiUret(t)
	certID, no := env.belge(t, env.iyi.ID)
	dogrulama := "/sertifika-dogrula/" + no

	guest := env.c.NewBrowser()
	guest.Get(dogrulama).AssertOK().AssertInertia("Sertifika/Dogrula").
		AssertProp("verification.status", "gecerli").
		AssertProp("verification.number", no).
		AssertProp("verification.recipient_name", "Ö**** K********").
		AssertHeader("Cache-Control", "no-store").
		AssertHeaderContains("X-Robots-Tag", "noindex")
	env.iyiBrowser.Get(fmt.Sprintf("/sertifikalarim/%d/pdf", certID)).AssertOK()

	iptalYolu := fmt.Sprintf("%s/%d/iptal", sertifikaYolu(env.evID), certID)
	env.orgBrowser.From(sertifikaYolu(env.evID)).Post(iptalYolu, url.Values{"reason": {"   "}}).AssertRedirectBackWithErrors("reason")
	env.c.AssertDatabaseHas("certificates", db.Values{"id": certID, "revoked_at": nil})
	env.iyiBrowser.Post(iptalYolu, url.Values{"reason": {"Katılımcı kendi belgesini iptal edemez"}}).AssertNotFound()

	env.orgBrowser.Post(iptalYolu, url.Values{"reason": {"Yoklama kaydında sahtecilik tespit edildi"}}).
		AssertRedirect(sertifikaYolu(env.evID))
	env.c.AssertDatabaseHas("certificates", db.Values{"id": certID, "revoke_reason": "Yoklama kaydında sahtecilik tespit edildi"})
	env.c.AssertDatabaseHas("certificate_events", db.Values{"certificate_id": certID, "action": "duzenlendi"})
	env.c.AssertDatabaseHas("certificate_events", db.Values{"certificate_id": certID, "action": "iptal_edildi",
		"reason": "Yoklama kaydında sahtecilik tespit edildi"})
	env.c.AssertDatabaseHas("audit_logs", db.Values{"action": "sertifika_iptal_edildi", "resource_type": "certificate", "resource_id": certID, "actor_user_id": env.org.ID})

	guest.Get(dogrulama).AssertOK().
		AssertProp("verification.status", "iptal").
		AssertPropMissing("verification.revoke_reason")
	env.iyiBrowser.Get(fmt.Sprintf("/sertifikalarim/%d/pdf", certID)).AssertNotFound()
	env.iyiBrowser.Get("/sertifikalarim").AssertOK().AssertProp("certificates.0.number", no)
	env.orgBrowser.From(sertifikaYolu(env.evID)).Post(iptalYolu, url.Values{"reason": {"İkinci iptal"}}).AssertRedirectBackWithErrors("reason")

	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE certificates SET revoked_at = NULL, revoked_by = NULL, revoke_reason = NULL WHERE id = ?`, certID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE certificates SET recipient_name = 'Başka Biri' WHERE id = ?`, certID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM certificates WHERE id = ?`, certID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM certificate_events WHERE certificate_id = ?`, certID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE certificate_events SET reason = NULL WHERE certificate_id = ?`, certID)
}

func TestSertifikaBaskasininBelgesiIndirilemez(t *testing.T) {
	// NEDEN: Belge PDF'i yalnız sahibine verilir; aynı etkinliğin başka katılımcısı, organizatörü veya oturumsuz ziyaretçi kimliği tahmin etse bile belgeyi indiremez.
	env := sertifikaOrtamiHazirla(t, "belge-sahip")
	env.katilimBelgesiUret(t)
	certID, no := env.belge(t, env.iyi.ID)
	pdfYolu := fmt.Sprintf("/sertifikalarim/%d/pdf", certID)

	res := env.iyiBrowser.Get(pdfYolu).AssertOK().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeaderContains("Content-Disposition", "attachment").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderContains("Cache-Control", "no-store")
	if !strings.HasPrefix(res.Body, "%PDF-") {
		t.Fatalf("PDF imzası beklenirdi, gelen: %q", res.Body[:min(16, len(res.Body))])
	}
	if !strings.Contains(res.Header.Get("Content-Disposition"), no) {
		t.Fatalf("dosya adı belge numarasını içermeli: %s", res.Header.Get("Content-Disposition"))
	}

	env.zayifB.Get(pdfYolu).AssertNotFound()
	env.orgBrowser.Get(pdfYolu).AssertNotFound()
	env.c.Get(pdfYolu).AssertNotFound()
	env.c.NewBrowser().Get(pdfYolu).AssertRedirect("/giris")
	env.zayifB.Get("/sertifikalarim").AssertOK().AssertPropMissing("certificates.0")

	// Katılımcı yönetim ekranına ve üretim uç noktasına erişemez.
	env.iyiBrowser.Get(sertifikaYolu(env.evID)).AssertNotFound()
	env.iyiBrowser.Post(sertifikaYolu(env.evID)+"/uret", url.Values{"kind": {models.CertificateParticipant}}).AssertNotFound()

	// Başka etkinliğin organizatörü bu etkinliğin belgesini göremez ve iptal edemez.
	digerEv := kampEtkinligiHazirla(t, env.c, "belge-sahip-diger")
	digerOrg := kullanici(t, env.c, "belge-sahip-diger-org", true, false)
	etkinlikRolVer(env.c, digerEv, digerOrg.Email, models.EventOrganizer)
	digerB := env.c.NewBrowser()
	girisYap(digerB, digerOrg.Email, eskiParola)
	digerB.Get(sertifikaYolu(env.evID)).AssertNotFound()
	digerB.Post(fmt.Sprintf("%s/%d/iptal", sertifikaYolu(env.evID), certID), url.Values{"reason": {"yetkisiz"}}).AssertNotFound()
	digerB.Post(fmt.Sprintf("%s/%d/iptal", sertifikaYolu(digerEv), certID), url.Values{"reason": {"yetkisiz"}}).AssertNotFound()
	digerB.Get(pdfYolu).AssertNotFound()
	env.c.AssertDatabaseHas("certificates", db.Values{"id": certID, "revoked_at": nil})

	// Sistem yöneticisi denetim için iptal edebilir ama belge üretemez (üretim organizatörün işidir).
	env.c.Post(sertifikaYolu(env.evID)+"/uret", url.Values{"kind": {models.CertificateParticipant}}).AssertNotFound()
	env.c.Post(fmt.Sprintf("%s/%d/iptal", sertifikaYolu(env.evID), certID), url.Values{"reason": {"Yönetici incelemesi"}}).
		AssertRedirect(sertifikaYolu(env.evID))
}

func TestSertifikaKosulSaglamayanaBelgeUretilmez(t *testing.T) {
	// NEDEN: Belge yalnız mevcut verilerden hesaplanan koşulu sağlayanlara düzenlenir: devam eşiğinin altında kalan katılımcıya ve teslim zorunluyken takımı teslim etmeyene belge çıkmaz; DB trigger'ı rolü olmayan kullanıcıya belge yazılmasını da reddeder.
	env := sertifikaOrtamiHazirla(t, "belge-kosul")

	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"sertifika_kosullari"}, "value": {`{"devam_esigi_yuzde":80,"teslim_zorunlu":true}`},
	}).AssertRedirect(etkinlikYolu(env.evID))
	env.katilimBelgesiUret(t)
	env.c.AssertDatabaseHas("certificate_batches", db.Values{"event_id": env.evID, "status": models.CertificateBatchCompleted, "issued_count": 0})
	env.c.AssertDatabaseCount("certificates", 0)

	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"sertifika_kosullari"}, "value": {`{"devam_esigi_yuzde":80,"teslim_zorunlu":false}`},
	}).AssertRedirect(etkinlikYolu(env.evID))
	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"sertifika_kosullari"}, "value": {`{"devam_esigi_yuzde":150}`},
	}).AssertRedirectBackWithErrors("value")
	env.katilimBelgesiUret(t)
	env.c.AssertDatabaseCount("certificates", 1)
	env.c.AssertDatabaseHas("certificates", db.Values{"recipient_user_id": env.iyi.ID, "kind": "katilim", "attendance_rate": 100})
	env.c.AssertDatabaseMissing("certificates", db.Values{"recipient_user_id": env.zayif.ID})
	env.c.AssertDatabaseHas("notifications", db.Values{"user_id": env.iyi.ID, "kind": models.NotificationCertificate})
	env.c.AssertDatabaseMissing("notifications", db.Values{"user_id": env.zayif.ID, "kind": models.NotificationCertificate})
	env.zayifB.Get("/sertifikalarim").AssertOK().AssertPropMissing("certificates.0")

	// Tekrar üretim aynı kişiye ikinci belge düzenlemez.
	env.katilimBelgesiUret(t)
	env.c.AssertDatabaseCount("certificates", 1)

	batchID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM certificate_batches WHERE event_id = ? ORDER BY id DESC LIMIT 1`, env.evID)
	if err != nil {
		t.Fatal(err)
	}
	veritabaniEtkinlikHatasi(t, env.c, "23514", `INSERT INTO certificates (event_id, batch_id, kind, recipient_user_id, certificate_no,
		recipient_name, event_name, event_year, title, body, signer_name, signer_title, issued_by, issued_at)
		VALUES (?, ?, 'egitmen', ?, 'BGJ-AAAA-BBBB-CCCC-DDDD-EEEE', 'X', 'Y', 2027, 'T', 'B', 'S', 'U', ?, now())`,
		env.evID, batchID, env.zayif.ID, env.org.ID)
}

func TestOdulVeJuriSertifikasiYalnizHakEdeneUretilir(t *testing.T) {
	// NEDEN: Ödül belgesi yalnız hesaplanmış ödülü kazanan takımın etkin üyelerine ve yalnız sonuçlar açıklandıktan sonra düzenlenir (önce düzenlenirse sonucu sızdırır); jüri belgesi yalnız atandığı tüm değerlendirmeleri onaylamış jüriye çıkar, taslakta bırakan jüriye çıkmaz.
	env := jamTeslimOrtamHazirla(t, "belge-odul")
	now := date.Now(env.c.Context())
	kazanan := jamJuriTestOyunuOlustur(t, env, env.team1ID, "kazanan", "Kazanan Oyun", "", true, now.Add(-2*time.Minute))
	ikinci := jamJuriTestOyunuOlustur(t, env, env.team2ID, "ikinci", "İkinci Oyun", "", true, now.Add(-time.Minute))
	taslakli := jamJuriTestOyunuOlustur(t, env, 0, "taslakli", "Taslaklı Oyun", "", true, now)
	kriter := jamJuriKriterYayinla(t, env, tekJamKriteri)[0]
	onaylayan, onaylayanB := jamRolTarayicisi(t, env, "onaylayan", models.EventJudge)
	taslakci, taslakciB := jamRolTarayicisi(t, env, "taslakci", models.EventJudge)
	kismi, kismiB := jamRolTarayicisi(t, env, "kismi", models.EventJudge)
	jamJuriAtama(t, env, []int64{onaylayan.ID}, kazanan.ID, ikinci.ID)
	jamJuriAtama(t, env, []int64{taslakci.ID}, taslakli.ID)
	jamJuriAtama(t, env, []int64{kismi.ID}, kazanan.ID, taslakli.ID)
	kazananYolu := jamDegerlendirmeYolu(env, kazanan.ID)
	jamPuanGonder(kismiB, kazananYolu, true, services.JuryScoreInput{CriterionID: kriter, Score: "12", Feedback: "Yalnız bunu onayladım"}).
		AssertRedirect(kazananYolu)
	for game, score := range map[int64]string{kazanan.ID: "12", ikinci.ID: "4"} {
		path := jamDegerlendirmeYolu(env, game)
		jamPuanGonder(onaylayanB, path, true, services.JuryScoreInput{CriterionID: kriter, Score: score, Feedback: "Değerlendirildi"}).AssertRedirect(path)
	}
	taslakYolu := jamDegerlendirmeYolu(env, taslakli.ID)
	jamPuanGonder(taslakciB, taslakYolu, false, services.JuryScoreInput{CriterionID: kriter, Score: "8", Feedback: "Taslak"}).AssertRedirect(taslakYolu)

	jamAyarKaydet(env, "odul_kategorileri", `[{"key":"genel","title":"Genel","kaynak":"genel","adet":1}]`)
	sonuclar := etkinlikYolu(env.evID) + "/sonuclar"
	env.orgBrowser.Post(sonuclar, nil).AssertRedirect(sonuclar)
	env.c.AssertDatabaseHas("awards", db.Values{"event_id": env.evID, "award_key": "genel", "game_id": kazanan.ID, "placement": 1})
	env.c.AssertDatabaseCount("awards", 1)

	uret := func(kind string) {
		env.orgBrowser.Post(sertifikaYolu(env.evID)+"/uret", url.Values{"kind": {kind}}).AssertRedirect(sertifikaYolu(env.evID))
	}

	// Sonuçlar açıklanmadan ödül belgesi düzenlenmez.
	uret(models.CertificateAward)
	env.c.AssertDatabaseHas("certificate_batches", db.Values{"event_id": env.evID, "kind": models.CertificateAward,
		"status": models.CertificateBatchCompleted, "issued_count": 0})
	env.c.AssertDatabaseMissing("certificates", db.Values{"kind": models.CertificateAward})

	uret(models.CertificateJudge)
	env.c.AssertDatabaseHas("certificates", db.Values{"event_id": env.evID, "kind": models.CertificateJudge, "recipient_user_id": onaylayan.ID})
	env.c.AssertDatabaseMissing("certificates", db.Values{"kind": models.CertificateJudge, "recipient_user_id": taslakci.ID})
	env.c.AssertDatabaseMissing("certificates", db.Values{"kind": models.CertificateJudge, "recipient_user_id": kismi.ID})
	env.c.AssertDatabaseCount("certificates", 1)

	// "juri_tum_degerlendirmeler": false ile en az bir onaylı değerlendirme yeter; hiç onayı olmayan jüri yine belge almaz.
	jamAyarKaydet(env, "sertifika_kosullari", `{"juri_tum_degerlendirmeler":false}`)
	uret(models.CertificateJudge)
	env.c.AssertDatabaseHas("certificates", db.Values{"kind": models.CertificateJudge, "recipient_user_id": kismi.ID})
	env.c.AssertDatabaseMissing("certificates", db.Values{"kind": models.CertificateJudge, "recipient_user_id": taslakci.ID})
	env.c.AssertDatabaseCount("certificates", 2)

	zamanaGitVeGirisYap(t, env.c, "2027-03-16T12:00:00+03:00", map[*laraveltest.Client]string{
		env.orgBrowser: env.org.Email, env.u1Browser: env.u1.Email, env.u2Browser: env.u2.Email,
	})
	// Yayın saati geldi ama kesin hesap yapılmadı: kazanan değişebilir, belge düzenlenmez.
	uret(models.CertificateAward)
	env.c.AssertDatabaseCount("certificates", 2)
	sonuclariKesinlestir(t, env.c)
	uret(models.CertificateAward)
	env.c.AssertDatabaseHas("certificates", db.Values{"event_id": env.evID, "kind": models.CertificateAward, "award_key": "genel",
		"recipient_user_id": env.u1.ID, "achievement": "Genel · 1. sıra — Kazanan Oyun"})
	env.c.AssertDatabaseMissing("certificates", db.Values{"kind": models.CertificateAward, "recipient_user_id": env.u2.ID})
	env.c.AssertDatabaseCount("certificates", 3)
	env.u1Browser.Get("/sertifikalarim").AssertOK().AssertProp("certificates.0.kind", models.CertificateAward)
	env.u2Browser.Get("/sertifikalarim").AssertOK().AssertPropMissing("certificates.0")

	// Tekrar üretim aynı ödül için ikinci belge düzenlemez.
	uret(models.CertificateAward)
	env.c.AssertDatabaseCount("certificates", 3)
}

func TestSertifikaTahminEdilenNumaraBulunamaz(t *testing.T) {
	// NEDEN: Doğrulama sayfası herkese açıktır; biçimi doğru ama düzenlenmemiş, bozuk veya enjeksiyon içeren numaralar 404 döner ve hiçbir belge bilgisi sızdırmaz.
	env := sertifikaOrtamiHazirla(t, "belge-tahmin")
	env.katilimBelgesiUret(t)
	_, no := env.belge(t, env.iyi.ID)
	guest := env.c.NewBrowser()

	for _, tahmin := range []string{
		"BGJ-0000-0000-0000-0000-0000",
		"BGJ-ZZZZ-ZZZZ-ZZZZ-ZZZZ-ZZZZ",
		no[:len(no)-1] + map[bool]string{true: "1", false: "0"}[no[len(no)-1] == '0'],
		"BGJ-1",
		"' OR 1=1 --",
		strings.Repeat("A", 200),
		url.PathEscape(no + "%"),
	} {
		guest.Get("/sertifika-dogrula/" + url.PathEscape(tahmin)).AssertNotFound()
	}
	if len(no) != len("BGJ-XXXX-XXXX-XXXX-XXXX-XXXX") {
		t.Fatalf("beklenmeyen numara biçimi: %s", no)
	}

	// Küçük harf ve karıştırılan karakterler normalize edilir; form sorgusu doğrulama yoluna yönlenir.
	guest.Get("/sertifika-dogrula/"+strings.ToLower(no)).AssertOK().AssertProp("verification.number", no)
	guest.Get("/sertifika-dogrula?no=" + url.QueryEscape(no)).AssertRedirect("/sertifika-dogrula/" + no)
	guest.Get("/sertifika-dogrula").AssertOK().AssertInertia("Sertifika/Dogrula")
}

func duyuruFormu(title, body string, roles []string, email bool, publishAt string) url.Values {
	v := url.Values{"title": {title}, "body": {body}, "roles[]": roles, "publish_at": {publishAt}}
	if email {
		v.Set("send_email", "1")
	}
	return v
}

func TestEpostaSablonuYerTutucuEnjeksiyonuKacislanir(t *testing.T) {
	// NEDEN: Organizatör şablonu yalnız izin listesindeki yer tutucuları kullanabilir; kullanıcı adı veya duyuru metni gibi değerler tek geçişte yerleştirilir, HTML'de kaçışlanır ve içlerindeki "{{...}}" yeniden genişletilmez.
	env := sertifikaOrtamiHazirla(t, "belge-sablon")
	path := etkinlikYolu(env.evID) + "/eposta-sablonlari"
	kaydet := func(subject, body string) *webtest.Response {
		return env.orgBrowser.From(path).Post(path, url.Values{"kind": {models.MailKindAnnouncement}, "subject": {subject}, "body": {body}})
	}

	kaydet("{{etkinlik}}", "Gizli: {{parola}} {{baglanti}}").AssertRedirectBackWithErrors("body")
	kaydet("{{etkinlik}}", "Go şablonu: {{.Sifre}} {{baglanti}}").AssertRedirectBackWithErrors("body")
	kaydet("{{etkinlik}}", "Yarım {{ baglanti").AssertRedirectBackWithErrors("body")
	kaydet("{{etkinlik}}", "Bağlantısız metin {{ad_soyad}}").AssertRedirectBackWithErrors("body")
	kaydet("Konu\nBcc: saldirgan@ornek.com", "{{baglanti}}").AssertRedirectBackWithErrors("subject")
	kaydet("{{printf \"%s\" .}}", "{{baglanti}}").AssertRedirectBackWithErrors("subject")
	env.iyiBrowser.Post(path, url.Values{"kind": {models.MailKindAnnouncement}, "subject": {"x"}, "body": {"{{baglanti}}"}}).AssertNotFound()
	env.c.AssertDatabaseCount("mail_templates", 0)

	kaydet("{{etkinlik}} | {{ad_soyad}} | {{baslik}}", "<b>Sayın</b> {{ad_soyad}},\n{{icerik}}\n{{baglanti}}").AssertRedirect(path)
	env.c.AssertDatabaseHas("mail_templates", db.Values{"event_id": env.evID, "kind": models.MailKindAnnouncement, "version_no": 1})
	env.c.AssertDatabaseHas("audit_logs", db.Values{"action": "eposta_sablonu_kaydedildi", "event_id": env.evID})

	if _, err := db.Exec(env.c.Context(), `UPDATE users SET name = ? WHERE id = ?`, "<script>alert(1)</script> {{baglanti}}", env.iyi.ID); err != nil {
		t.Fatal(err)
	}
	env.orgBrowser.Post(etkinlikYolu(env.evID)+"/duyurular",
		duyuruFormu("Program", `<img src=x onerror=alert(1)> {{ad_soyad}} {{parola}}`, []string{models.EventParticipant}, true, "")).
		AssertRedirect(etkinlikYolu(env.evID) + "/duyurular")

	var bulundu bool
	for _, sent := range env.epostalar.Sent[services.NotificationMail]() {
		if !sent.HasTo(env.iyi.Email) {
			continue
		}
		bulundu = true
		if strings.Contains(sent.HTML, "<script") || strings.Contains(sent.HTML, "<img") || strings.Contains(sent.HTML, "<b>") {
			t.Fatalf("HTML gövdesinde kaçışlanmamış etiket var: %s", sent.HTML)
		}
		for _, want := range []string{"&lt;script&gt;alert(1)&lt;/script&gt; {{baglanti}}", "&lt;img src=x onerror=alert(1)&gt; {{ad_soyad}} {{parola}}", "&lt;b&gt;Sayın&lt;/b&gt;"} {
			if !strings.Contains(sent.HTML, want) {
				t.Fatalf("HTML gövdesinde %q bekleniyordu: %s", want, sent.HTML)
			}
		}
		if strings.Count(sent.Text, strings.TrimRight(config.From(env.c.Context()).App.URL, "/")+"/bildirimler") != 1 {
			t.Fatalf("değer içindeki yer tutucu yeniden genişletilmemeli: %s", sent.Text)
		}
		if sent.Subject != "Örnek Game Jam belge-sablon | <script>alert(1)</script> {{baglanti}} | Program" {
			t.Fatalf("beklenmeyen konu: %q", sent.Subject)
		}
	}
	if !bulundu {
		t.Fatal("katılımcıya duyuru e-postası gönderilmeliydi")
	}

	// Varsayılana dönüş yeni sürüm olarak kaydedilir ve varsayılan konu kullanılır.
	env.orgBrowser.Post(path, url.Values{"kind": {models.MailKindAnnouncement}, "reset": {"1"}}).AssertRedirect(path)
	env.c.AssertDatabaseHas("mail_templates", db.Values{"event_id": env.evID, "version_no": 2, "subject": nil, "body": nil})
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE mail_templates SET body = 'x' WHERE event_id = ?`, env.evID)
}

func TestDuyuruYalnizHedefRolVeEtkinligeGider(t *testing.T) {
	// NEDEN: Duyuru yalnız seçilen rollerde etkin üyeliği olan kullanıcılara ve yalnız kendi etkinliğine dağıtılır; jüri, rolü geri alınan katılımcı ve başka etkinliğin üyesi bildirim veya e-posta almaz, başka etkinliğin organizatörü duyuru yapamaz.
	env := sertifikaOrtamiHazirla(t, "belge-duyuru")
	juri := kullanici(t, env.c, "belge-duyuru-juri", true, false)
	etkinlikRolVer(env.c, env.evID, juri.Email, models.EventJudge)
	juriB := env.c.NewBrowser()
	girisYap(juriB, juri.Email, eskiParola)
	env.c.Delete(fmt.Sprintf("%s/uyeler/%d", etkinlikYolu(env.evID), uyelikID(t, env.c, env.evID, env.zayif.ID, models.EventParticipant))).
		AssertRedirect(etkinlikYolu(env.evID))

	digerEv := kampEtkinligiHazirla(t, env.c, "belge-duyuru-diger")
	digerKat := kullanici(t, env.c, "belge-duyuru-diger-kat", true, false)
	digerOrg := kullanici(t, env.c, "belge-duyuru-diger-org", true, false)
	etkinlikRolVer(env.c, digerEv, digerKat.Email, models.EventParticipant)
	etkinlikRolVer(env.c, digerEv, digerOrg.Email, models.EventOrganizer)
	digerB := env.c.NewBrowser()
	girisYap(digerB, digerOrg.Email, eskiParola)

	path := etkinlikYolu(env.evID) + "/duyurular"
	digerB.Post(path, duyuruFormu("Sızma", "x", []string{models.EventParticipant}, true, "")).AssertNotFound()
	env.iyiBrowser.Post(path, duyuruFormu("Sızma", "x", []string{models.EventParticipant}, true, "")).AssertNotFound()
	env.orgBrowser.From(path).Post(path, duyuruFormu("Rol", "x", []string{"system_admin"}, false, "")).AssertRedirectBackWithErrors("roles")
	env.orgBrowser.From(path).Post(path, duyuruFormu("Rol", "x", nil, false, "")).AssertRedirectBackWithErrors("roles")
	env.c.AssertDatabaseCount("announcements", 0)

	env.orgBrowser.Post(path, duyuruFormu("Kamp başlıyor", "Salon B'de buluşuyoruz.", []string{models.EventParticipant}, true, "")).
		AssertRedirect(path)
	env.c.AssertDatabaseHas("notifications", db.Values{"user_id": env.iyi.ID, "event_id": env.evID, "kind": models.NotificationAnnouncement})
	for _, u := range []models.User{juri, env.zayif, digerKat, digerOrg, env.org} {
		env.c.AssertDatabaseMissing("notifications", db.Values{"user_id": u.ID, "kind": models.NotificationAnnouncement})
		env.c.AssertDatabaseMissing("mail_deliveries", db.Values{"recipient_user_id": u.ID, "kind": models.MailKindAnnouncement})
	}
	env.epostalar.AssertSentTimes[services.NotificationMail](1)
	env.c.AssertDatabaseHas("announcements", db.Values{"event_id": env.evID, "recipient_count": 1})

	// Planlı duyuru zamanı gelmeden dağıtılmaz; zamanında bir kez dağıtılır.
	env.orgBrowser.Post(path, duyuruFormu("Jüri toplantısı", "Yarın 10:00", []string{models.EventJudge}, false, "2027-03-09T09:00:00+03:00")).
		AssertRedirect(path)
	if err := commands.PublishDueAnnouncements(env.c.Context()); err != nil {
		t.Fatal(err)
	}
	env.c.AssertDatabaseMissing("notifications", db.Values{"user_id": juri.ID})
	juriB.Get("/bildirimler").AssertOK().AssertPropMissing("page.notifications.0")
	zamanaGitVeGirisYap(t, env.c, "2027-03-09T10:05:00+03:00", map[*laraveltest.Client]string{
		env.orgBrowser: env.org.Email, env.iyiBrowser: env.iyi.Email, juriB: juri.Email,
	})
	for range 2 {
		if err := commands.PublishDueAnnouncements(env.c.Context()); err != nil {
			t.Fatal(err)
		}
	}
	env.c.AssertDatabaseCount("notifications", 2)
	env.c.AssertDatabaseHas("notifications", db.Values{"user_id": juri.ID, "title": "Jüri toplantısı"})
	env.c.AssertDatabaseMissing("notifications", db.Values{"user_id": env.iyi.ID, "title": "Jüri toplantısı"})
	env.epostalar.AssertSentTimes[services.NotificationMail](1)

	// Başkasının bildirimi okundu yapılamaz; sahibi yapabilir.
	notifID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM notifications WHERE user_id = ?`, env.iyi.ID)
	if err != nil {
		t.Fatal(err)
	}
	okundu := fmt.Sprintf("/bildirimler/%d/okundu", notifID)
	juriB.Post(okundu, url.Values{}).AssertNotFound()
	env.c.AssertDatabaseHas("notifications", db.Values{"id": notifID, "read_at": nil})
	env.iyiBrowser.Get("/bildirimler").AssertOK().AssertProp("page.unread", 1)
	env.iyiBrowser.Post(okundu, url.Values{}).AssertRedirect("/bildirimler")
	env.iyiBrowser.Get("/bildirimler").AssertOK().AssertProp("page.unread", 0)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE notifications SET read_at = NULL WHERE id = ?`, notifID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE notifications SET user_id = ? WHERE id = ?`, juri.ID, notifID)
}

func TestHatirlatmalarTekrarlanmaz(t *testing.T) {
	// NEDEN: Zamanlayıcı her beş dakikada çalışır; aynı eğitim ve program sürümü için hatırlatma kişi başına bir kez üretilmeli, tekillik DB kısıtıyla da korunmalı ve hedef dışı roller (jüri) hatırlatma almamalı.
	env := sertifikaOrtamiHazirla(t, "belge-hatirlatma")
	egitmen := kullanici(t, env.c, "belge-hatirlatma-egitmen", true, false)
	juri := kullanici(t, env.c, "belge-hatirlatma-juri", true, false)
	etkinlikRolVer(env.c, env.evID, egitmen.Email, models.EventInstructor)
	etkinlikRolVer(env.c, env.evID, juri.Email, models.EventJudge)

	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"hatirlatma_saatleri"}, "value": {`{"egitim":12,"teslim":0,"kabul":0}`},
	}).AssertRedirect(etkinlikYolu(env.evID))
	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"hatirlatma_saatleri"}, "value": {`{"egitim":500}`},
	}).AssertRedirectBackWithErrors("value")

	yakin := egitimOlustur(t, env.orgBrowser, env.evID, "Akşam Dersi", "2027-03-08T20:00:00+03:00", "2027-03-08T22:00:00+03:00", "Salon C")
	egitimOlustur(t, env.orgBrowser, env.evID, "Uzak Ders", "2027-03-10T20:00:00+03:00", "2027-03-10T22:00:00+03:00", "Salon C")
	egitmenAta(t, env.orgBrowser, env.evID, yakin, egitmen.ID, models.EventInstructor)

	for range 3 {
		if err := commands.QueueReminders(env.c.Context()); err != nil {
			t.Fatal(err)
		}
	}
	// İki katılımcı ve atanan eğitmen; jüri ve uzak eğitim hariç.
	env.c.AssertDatabaseCount("mail_deliveries", 3)
	env.epostalar.AssertSentTimes[services.NotificationMail](3)
	for _, u := range []models.User{env.iyi, env.zayif, egitmen} {
		env.c.AssertDatabaseHas("mail_deliveries", db.Values{"recipient_user_id": u.ID, "kind": models.MailKindTrainingReminder,
			"training_id": yakin, "status": models.MailStatusSent})
		env.c.AssertDatabaseHas("notifications", db.Values{"user_id": u.ID, "kind": models.NotificationReminder,
			"dedupe_key": fmt.Sprintf("hatirlatma_egitim:%d:1", yakin)})
	}
	env.c.AssertDatabaseMissing("notifications", db.Values{"user_id": juri.ID})
	env.c.AssertDatabaseCount("notifications", 3)

	veritabaniEtkinlikHatasi(t, env.c, "23505", `INSERT INTO mail_deliveries (event_id, kind, training_id, schedule_version, recipient_user_id, created_at)
		VALUES (?, 'hatirlatma_egitim', ?, 1, ?, now())`, env.evID, yakin, env.iyi.ID)
	veritabaniEtkinlikHatasi(t, env.c, "23505", `INSERT INTO notifications (user_id, event_id, kind, title, body, dedupe_key, created_at)
		VALUES (?, ?, 'hatirlatma', 'x', 'y', ?, now())`, env.iyi.ID, env.evID, fmt.Sprintf("hatirlatma_egitim:%d:1", yakin))
}

func TestGecersizlesenHatirlatmaAtlanirVeKuyruktaKalmaz(t *testing.T) {
	// NEDEN: Hatırlatma kuyruğa alındıktan sonra konusu geçersizleşebilir (eğitim iptal edildi, alıcı pasifleşti, takımda değil); bu ileti gönderilmemeli ama sonsuza dek 'queued' da kalmamalı, gerekçeli 'skipped' son durumuna geçmeli ve yeniden denenmemeli.
	env := sertifikaOrtamiHazirla(t, "belge-atlanan")
	env.c.From(etkinlikYolu(env.evID)).Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
		"key": {"hatirlatma_saatleri"}, "value": {`{"egitim":12,"teslim":0,"kabul":0}`},
	}).AssertRedirect(etkinlikYolu(env.evID))
	iptal := egitimOlustur(t, env.orgBrowser, env.evID, "İptal Edilecek Ders", "2027-03-08T19:00:00+03:00", "2027-03-08T20:00:00+03:00", "Salon C")
	kalan := egitimOlustur(t, env.orgBrowser, env.evID, "Akşam Dersi", "2027-03-08T20:00:00+03:00", "2027-03-08T22:00:00+03:00", "Salon C")

	kuyruk := queuetest.New(env.c, queuetest.Only(services.SendNotificationMail{}))
	if err := commands.QueueReminders(env.c.Context()); err != nil {
		t.Fatal(err)
	}
	// Kamp etkinliğinde takım yok; teslim hatırlatması doğrudan yazılır ve alıcının bekleyen teslimi olmadığı için geçersizdir.
	teslim, err := db.SelectOne[int64](env.c.Context(), `INSERT INTO mail_deliveries (event_id, kind, recipient_user_id, created_at)
		VALUES (?, 'hatirlatma_teslim', ?, now()) RETURNING id`, env.evID, env.iyi.ID)
	if err != nil {
		t.Fatal(err)
	}
	env.c.AssertDatabaseCount("mail_deliveries", 5)
	kuyruk.AssertPushedTimes[services.SendNotificationMail](4)

	base := etkinlikYolu(env.evID) + "/egitimler"
	env.orgBrowser.Post(fmt.Sprintf("%s/%d/iptal", base, iptal), url.Values{}).AssertRedirect(base)
	if _, err := db.Exec(env.c.Context(), `UPDATE users SET is_active = false WHERE id = ?`, env.zayif.ID); err != nil {
		t.Fatal(err)
	}
	onceki := len(env.epostalar.Sent[services.NotificationMail]())
	for _, job := range kuyruk.Pushed[services.SendNotificationMail]() {
		env.c.Attempt(job.Job).AssertSucceeded()
	}
	env.c.Attempt(services.SendNotificationMail{DeliveryID: teslim}).AssertSucceeded()

	if got := len(env.epostalar.Sent[services.NotificationMail]()) - onceki; got != 1 {
		t.Fatalf("yalnız geçerli tek hatırlatma gönderilmeliydi, gönderilen: %d", got)
	}
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"training_id": kalan, "recipient_user_id": env.iyi.ID,
		"kind": models.MailKindTrainingReminder, "status": models.MailStatusSent})
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"training_id": kalan, "recipient_user_id": env.zayif.ID,
		"status": models.MailStatusSkipped, "last_error": "Alıcı hesabı etkin değil veya etkinlik yayında değil."})
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"training_id": iptal, "recipient_user_id": env.iyi.ID,
		"kind": models.MailKindTrainingReminder, "status": models.MailStatusSkipped, "next_attempt_at": nil})
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": teslim, "status": models.MailStatusSkipped,
		"last_error": "Takım oyununu teslim etti veya alıcı artık takımda değil."})
	env.c.AssertDatabaseMissing("mail_deliveries", db.Values{"status": models.MailStatusQueued})

	// Son durum kalıcıdır: aynı iş tekrar çalışsa, zamanlayıcı yeniden dense ya da hatırlatmalar tekrar kuyruğa alınsa ileti gitmez.
	env.c.Attempt(services.SendNotificationMail{DeliveryID: teslim}).AssertSucceeded()
	if _, err := services.From(env.c.Context()).Kabul.RetryDueMailDeliveries(env.c.Context()); err != nil {
		t.Fatal(err)
	}
	if err := commands.QueueReminders(env.c.Context()); err != nil {
		t.Fatal(err)
	}
	// Beş hatırlatmaya ek olarak iptal bildirimi iki katılımcıya gitmiştir; yeni hatırlatma satırı oluşmaz.
	env.c.AssertDatabaseCount("mail_deliveries", 7)
	env.c.AssertDatabaseHas("mail_deliveries", db.Values{"id": teslim, "status": models.MailStatusSkipped})
	if got := len(env.epostalar.Sent[services.NotificationMail]()) - onceki; got != 1 {
		t.Fatalf("atlanan hatırlatma sonradan gönderilmemeli, gönderilen: %d", got)
	}
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE mail_deliveries SET last_error = NULL WHERE id = ?`, teslim)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE mail_deliveries SET status = 'iptal' WHERE id = ?`, teslim)
}

func TestOzelSablonMevcutEpostayaUygulanir(t *testing.T) {
	// NEDEN: Organizatörün özel şablonu mevcut e-posta türlerinde (devamsızlık uyarısı) gerçekten kullanılmalı; başka etkinliğin şablonu bu etkinliğin iletisini etkilememeli.
	env := sertifikaOrtamiHazirla(t, "belge-ozel")
	path := etkinlikYolu(env.evID) + "/eposta-sablonlari"
	env.orgBrowser.From(path).Post(path, url.Values{
		"kind":    {models.MailKindAttendanceWarning},
		"subject": {"Devam durumunuz: %{{devam_orani}}"},
		"body":    {"Sayın {{ad_soyad}}, eşik %{{devam_esigi}}.\n{{baglanti}}"},
	}).AssertRedirect(path)

	if err := commands.SendAttendanceWarnings(env.c.Context()); err != nil {
		t.Fatal(err)
	}
	env.epostalar.AssertSentTimes[services.AttendanceWarningMail](1)
	sent := env.epostalar.Sent[services.AttendanceWarningMail]()[0]
	if !sent.HasTo(env.zayif.Email) || sent.Subject != "Devam durumunuz: %50.00" {
		t.Fatalf("özel konu bekleniyordu: %q", sent.Subject)
	}
	if !strings.Contains(sent.Text, "Sayın Örnek Kullanıcı, eşik %70.") || !strings.Contains(sent.Text, "/etkinlikler/belge-ozel/kamp/devam") {
		t.Fatalf("özel gövde bekleniyordu: %s", sent.Text)
	}
}
