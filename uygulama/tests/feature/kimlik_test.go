package feature_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/session"

	"app/models"
	"app/services"
	"app/tests"
)

const (
	eskiParola      = "Ornek-Ilk-Parola!"
	yeniParola      = "Ornek-Yeni-Parola!"
	gecersizGiris   = "E-posta veya parola hatalı."
	sifirlamaYaniti = "Adres etkin bir hesaba aitse sıfırlama bağlantısı gönderilecektir."
)

func TestAktivasyonTekKullanimlikVeVeritabanindaOzetli(t *testing.T) {
	// NEDEN: Davet yalnız bir kez kullanılmalı ve veritabanı kopyası bağlantıyı ifşa etmemeli.
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	const adres = "DAVETLI@ornek.edu.tr"
	davetli := davetEt(t, c, adres)
	token := kuyrukBaglantisi(t, epostalar, davetli.Email, services.Activation)
	if davetli.IsActive || davetli.ActivatedAt != nil || davetli.Email != strings.ToLower(adres) || davetli.Password != "" {
		t.Fatal("hesap etkinleştirme öncesi beklenen durumda değil")
	}

	digest := sha256.Sum256([]byte(token))
	saved, err := db.SelectOne[[]byte](c.Context(), "SELECT token_digest FROM auth_tokens WHERE user_id = ?", davetli.ID)
	if err != nil || !bytes.Equal(saved, digest[:]) {
		t.Fatalf("SHA-256 özeti doğrulanamadı: %v", err)
	}
	plain, err := db.SelectOne[bool](c.Context(), "SELECT EXISTS (SELECT 1 FROM auth_tokens WHERE row_to_json(auth_tokens)::text LIKE ?)", "%"+token+"%")
	if err != nil || plain {
		t.Fatalf("token özeti dışında veri saklandı: %v", err)
	}

	davetliTarayici := c.NewBrowser()
	davetliTarayici.Get("/aktivasyon").AssertOK().AssertInertia("Kimlik/Baglanti").
		AssertProp("purpose", services.Activation).AssertHeader("Referrer-Policy", "no-referrer")
	davetliTarayici.From("/aktivasyon").Post("/aktivasyon", url.Values{"token": {token}, "password": {"kisa"}}).
		AssertRedirectBackWithErrors("password").AssertSessionMissingInput("token").AssertSessionMissingInput("password")
	for _, yaygin := range []string{"1234567890", "Parola2026!", "Şifre-123456", "Galatasaray1905", "aaaaaaaaaaaa"} {
		davetliTarayici.From("/aktivasyon").Post("/aktivasyon", url.Values{"token": {token}, "password": {yaygin}}).
			AssertRedirectBackWithErrors("password")
	}
	davetliTarayici.PostJSON("/aktivasyon", baglantiFormu(token, yeniParola)).AssertNoContent()
	davetliTarayici.PostJSON("/aktivasyon", baglantiFormu(token, eskiParola)).AssertUnprocessable().AssertInvalid("token")
	err = db.Transaction(c.Context(), func(tx context.Context) error {
		_, err := db.Exec(tx, "UPDATE auth_tokens SET used_at = NULL WHERE user_id = ?", davetli.ID)
		return err
	})
	if err == nil {
		t.Fatal("tüketilen aktivasyon kaydı yeniden açılabildi")
	}
	girisYap(davetliTarayici, adres, yeniParola)
	c.AssertDatabaseHas("users", db.Values{"id": davetli.ID, "is_active": true})
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.KullaniciOlusturuldu, "actor_user_id": admin.ID, "resource_id": davetli.ID})
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.HesapEtkinlestirildi, "resource_id": davetli.ID})

	c.From("/yonetim/kullanicilar").Post("/yonetim/kullanicilar", url.Values{
		"name": {"Örnek İkinci"}, "email": {"davetli@ornek.edu.tr"},
	}).AssertRedirectBackWithErrors("email")
}

func TestAktivasyonTam48SaatSonraGecersiz(t *testing.T) {
	// NEDEN: Aktivasyonun 48 saatlik süresi sınır anında bitmeli.
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	user := davetEt(t, c, "suresi-dolan@ornek.edu.tr")
	token := kuyrukBaglantisi(t, epostalar, user.Email, services.Activation)

	c.Travel(48 * time.Hour)
	c.NewBrowser().PostJSON("/aktivasyon", baglantiFormu(token, yeniParola)).AssertUnprocessable().AssertInvalid("token")
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "is_active": false})
	c.AssertDatabaseHas("auth_tokens", db.Values{"user_id": user.ID, "used_at": nil})
}

func TestPasifHesapYanlisParolaVeOlmayanEpostaAyniYanitiAlir(t *testing.T) {
	// NEDEN: Giriş yanıtı geçerli kullanıcı adlarını ve pasif hesapları açığa çıkarmamalı.
	c := tests.New(t)
	pasif := kullanici(t, c, "pasif", false, false)
	aktif := kullanici(t, c, "aktif", true, false)

	for _, form := range []map[string]string{
		girisFormu(pasif.Email, eskiParola), girisFormu(aktif.Email, "Yanlis-Ornek!"),
		girisFormu("kayitsiz@ornek.edu.tr", eskiParola),
	} {
		c.PostJSON("/giris", form).AssertUnprocessable().AssertJSONPath("errors.email.0", gecersizGiris)
		c.Get("/oturumlar").AssertRedirect("/giris")
	}
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.GirisBasarisiz, "resource_id": pasif.ID})
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.GirisBasarisiz, "resource_id": nil})
}

func TestGirisSiniriEpostaVeIPyiSayiyor(t *testing.T) {
	// NEDEN: Tek hesap denemeleri, dağıtılmış hesap denemeleri ve IP ayrımı birlikte doğrulanmalı.
	c := tests.New(t).FreezeSecond().WithIP("203.0.113.16")
	for range 5 {
		c.PostJSON("/giris", girisFormu("hedef@ornek.edu.tr", eskiParola)).AssertUnprocessable()
	}
	c.PostJSON("/giris", girisFormu("HEDEF@ornek.edu.tr", eskiParola)).AssertTooManyRequests().AssertHeader("Retry-After", "60")
	c.WithIP("203.0.113.17").PostJSON("/giris", girisFormu("hedef@ornek.edu.tr", eskiParola)).AssertUnprocessable()
	for i := range 15 {
		c.PostJSON("/giris", girisFormu(fmt.Sprintf("diger-%d@ornek.edu.tr", i), eskiParola)).AssertUnprocessable()
	}
	c.PostJSON("/giris", girisFormu("yirmi-bir@ornek.edu.tr", eskiParola)).AssertTooManyRequests()
	c.Travel(time.Minute)
	c.PostJSON("/giris", girisFormu("hedef@ornek.edu.tr", eskiParola)).AssertUnprocessable()
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.GirisSinirlandi})
}

func TestSifirlamaTekKullanimlikVeTumOturumlariKapatir(t *testing.T) {
	// NEDEN: Sıfırlama hesabı belli etmeden işlemeli ve eski parola ile bütün oturumları iptal etmeli.
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	u := kullanici(t, c, "sifirlanan", true, false)
	pasif := kullanici(t, c, "pasif", false, false)
	diger := c.NewBrowser()
	istek := c.NewBrowser()
	girisYap(c, u.Email, eskiParola)
	girisYap(diger, u.Email, eskiParola)

	for _, adres := range []string{"kayitsiz@ornek.edu.tr", pasif.Email, u.Email, u.Email} {
		istek.Post("/parolami-unuttum", url.Values{"email": {adres}}).
			AssertRedirect("/parolami-unuttum").AssertFlash("notice", sifirlamaYaniti)
	}
	epostalar.AssertQueuedTimes[services.IdentityMail](1)
	token := kuyrukBaglantisi(t, epostalar, u.Email, services.PasswordReset)
	istek.PostJSON("/parola-sifirla", baglantiFormu(token, yeniParola)).AssertNoContent()
	c.Get("/oturumlar").AssertRedirect("/giris")
	diger.Get("/oturumlar").AssertRedirect("/giris")
	if n, err := db.Table("sessions").Where("user_id", "=", u.ID).Count(c.Context()); err != nil || n != 0 {
		t.Fatalf("oturum iptali tamamlanmadı, satır sayısı %d: %v", n, err)
	}
	istek.PostJSON("/parola-sifirla", baglantiFormu(token, eskiParola)).AssertUnprocessable().AssertInvalid("token")
	istek.PostJSON("/giris", girisFormu(u.Email, eskiParola)).AssertUnprocessable()
	girisYap(istek, u.Email, yeniParola)
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.ParolaSifirlandi, "resource_id": u.ID})
}

func TestSifirlamaTam60DakikaSonraGecersiz(t *testing.T) {
	// NEDEN: Süresi dolmuş sıfırlama geçerli parolayı değiştirmemeli.
	c := tests.New(t).FreezeSecond()
	epostalar := mailtest.New(c)
	u := kullanici(t, c, "sure", true, false)
	c.PostJSON("/parolami-unuttum", map[string]string{"email": u.Email}).AssertNoContent()
	token := kuyrukBaglantisi(t, epostalar, u.Email, services.PasswordReset)
	c.Travel(time.Hour)
	c.PostJSON("/parola-sifirla", baglantiFormu(token, yeniParola)).AssertUnprocessable().AssertInvalid("token")
	girisYap(c, u.Email, eskiParola)
}

func TestParolaDegisimiMevcutParolayiVeDigerOturumlariDenetler(t *testing.T) {
	// NEDEN: Mevcut parola kanıtlanmalı ve değişiklik yalnız çağıran tarayıcıyı açık bırakmalı.
	c := tests.New(t)
	u := kullanici(t, c, "degistiren", true, false)
	diger := c.NewBrowser()
	girisYap(c, u.Email, eskiParola)
	girisYap(diger, u.Email, eskiParola)

	c.PostJSON("/parola-degistir", map[string]string{"current_password": "Yanlis-Ornek!", "password": yeniParola}).
		AssertUnprocessable().AssertInvalid("current_password")
	diger.Get("/oturumlar").AssertOK()
	c.PostJSON("/parola-degistir", map[string]string{"current_password": eskiParola, "password": yeniParola}).AssertNoContent()
	diger.Get("/oturumlar").AssertRedirect("/giris")
	c.Get("/oturumlar").AssertOK().AssertInertia("Kimlik/Oturumlar").AssertProp("sessions.0.current", true)
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.ParolaDegistirildi, "resource_id": u.ID})
}

func TestBaskasininOturumuKapatilamaz(t *testing.T) {
	// NEDEN: Geçerli bir hedef kimliği başka hesaba aitse 404 dönmeli ve oturum korunmalı.
	c := tests.New(t)
	sahip := kullanici(t, c, "sahip", true, false)
	baskasi := kullanici(t, c, "baskasi", true, false)
	diger := c.NewBrowser().WithIP("203.0.113.18").WithHeader("User-Agent", "Örnek Tarayıcı")
	girisYap(c, sahip.Email, eskiParola)
	girisYap(diger, baskasi.Email, eskiParola)

	ref := oturumReferansi(t, c, baskasi.ID)
	if len(ref) != 64 {
		t.Fatal("oturum referansı geçersiz")
	}
	diger.Get("/oturumlar").AssertInertia("Kimlik/Oturumlar").AssertProp("sessions.0.reference", ref).
		AssertProp("sessions.0.ip_address", "203.0.113.18").AssertProp("sessions.0.user_agent", "Örnek Tarayıcı")
	c.DeleteJSON("/oturumlar/"+ref, nil).AssertNotFound()
	diger.Get("/oturumlar").AssertOK()
}

func TestTekOturumDigerleriVeCikisBirbirindenBagimsiz(t *testing.T) {
	// NEDEN: Tek cihaz iptali ve toplu iptal çağıran cihazı, çıkış ise yalnız çağıran cihazı kapatmalı.
	c := tests.New(t).WithIP("203.0.113.10")
	u := kullanici(t, c, "cihazlar", true, false)
	telefon := c.NewBrowser().WithIP("203.0.113.11")
	tablet := c.NewBrowser().WithIP("203.0.113.12")
	girisYap(c, u.Email, eskiParola)
	girisYap(telefon, u.Email, eskiParola)
	girisYap(tablet, u.Email, eskiParola)

	ref, err := db.SelectOne[string](c.Context(), `SELECT encode(sha256(convert_to(id, 'UTF8')), 'hex') FROM sessions
		WHERE user_id = ? AND ip_address = ?`, u.ID, "203.0.113.11")
	if err != nil {
		t.Fatal(err)
	}
	c.DeleteJSON("/oturumlar/"+ref, nil).AssertNoContent()
	loggedRef, err := db.SelectOne[string](c.Context(), "SELECT after_state->>'session_reference' FROM audit_logs WHERE action = ? AND resource_id = ?", services.OturumKapatildi, u.ID)
	if err != nil || loggedRef != ref {
		t.Fatalf("kapatılan oturumun güvenli referansı kaydedilmedi: %v", err)
	}
	telefon.Get("/oturumlar").AssertRedirect("/giris")
	tablet.Get("/oturumlar").AssertOK()
	c.PostJSON("/oturumlar/digerlerini-kapat", nil).AssertNoContent()
	tablet.Get("/oturumlar").AssertRedirect("/giris")
	c.Get("/oturumlar").AssertOK()
	girisYap(telefon, u.Email, eskiParola)
	c.PostJSON("/cikis", nil).AssertNoContent()
	c.Get("/oturumlar").AssertRedirect("/giris")
	telefon.Get("/oturumlar").AssertOK()
	telefon.DeleteJSON("/oturumlar/"+oturumReferansi(t, c, u.ID), nil).AssertNoContent()
	telefon.Get("/oturumlar").AssertRedirect("/giris")
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.OturumKapatildi, "resource_id": u.ID})
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.CikisYapildi, "resource_id": u.ID})
}

func TestGecikenOturumKaydiIptalEdilenOturumuGeriGetirmez(t *testing.T) {
	// NEDEN: Kullanıcı çıkış yaptıktan sonra geciken bir istek aynı oturumu yeniden kaydedememeli.
	c := tests.New(t)
	u := kullanici(t, c, "geciken", true, false)
	girisYap(c, u.Email, eskiParola)
	id, err := db.SelectOne[string](c.Context(), "SELECT id FROM sessions WHERE user_id = ?", u.ID)
	if err != nil {
		t.Fatal(err)
	}
	c.PostJSON("/cikis", nil).AssertNoContent()
	if err := (services.SessionStore{}).Write(c.Context(), id, []byte("geciken-yanit"), session.Write{UserID: u.AuthIdentifier()}); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseMissing("sessions", db.Values{"id": id})
}

func TestPasiflestirmeOturumlariHemenKapatir(t *testing.T) {
	// NEDEN: Sistem yöneticisi pasifleştirdiğinde etkin oturum ve yeni giriş aynı anda kapanmalı.
	c := tests.New(t)
	admin := kullanici(t, c, "yonetici", true, true)
	u := kullanici(t, c, "katilimci", true, false)
	katilimci := c.NewBrowser()
	girisYap(c, admin.Email, eskiParola)
	girisYap(katilimci, u.Email, eskiParola)
	c.Post(fmt.Sprintf("/yonetim/kullanicilar/%d/pasiflestir", u.ID), nil).AssertRedirect("/yonetim/kullanicilar")
	katilimci.Get("/oturumlar").AssertRedirect("/giris")
	katilimci.PostJSON("/giris", girisFormu(u.Email, eskiParola)).AssertUnprocessable()
	c.AssertDatabaseMissing("sessions", db.Values{"user_id": u.ID})
	c.AssertDatabaseHas("audit_logs", db.Values{"action": services.HesapPasiflestirildi, "actor_user_id": admin.ID, "resource_id": u.ID})
}

func TestYonetimSayfalariVeYazmaYollariRolGerektirir(t *testing.T) {
	// NEDEN: Arayüzde gizlemek yeterli değildir, yönetim rotaları sunucuda yetki denetlemeli.
	c := tests.New(t)
	u := kullanici(t, c, "katilimci", true, false)
	for _, path := range []string{"/yonetim/kullanicilar", "/yonetim/denetim"} {
		c.Get(path).AssertRedirect("/giris")
	}
	girisYap(c, u.Email, eskiParola)
	for _, path := range []string{"/yonetim/kullanicilar", "/yonetim/denetim"} {
		c.Get(path).AssertForbidden()
	}
	c.Post("/yonetim/kullanicilar", nil).AssertForbidden()
	c.Post(fmt.Sprintf("/yonetim/kullanicilar/%d/pasiflestir", u.ID), nil).AssertForbidden()
}

func TestIlkYoneticiKomutuBaglantiyiStandartCiktiyaYazmaz(t *testing.T) {
	// NEDEN: İlk yönetici yalnız bir kez açılır ve etkinleştirme bağlantısı konsola sızmaz.
	c := tests.New(t)
	epostalar := mailtest.New(c)
	const addr = "ilk-yonetici@ornek.edu.tr"
	cmd := c.CommandArgs([]string{"kullanici:yonetici", addr}).AssertSuccessful().
		AssertOutputMissing("/aktivasyon").AssertOutputMissing(addr)
	epostalar.AssertSent(func(m services.IdentityMail, e *mail.Email) bool {
		cmd.AssertOutputMissing(m.Link)
		return m.Purpose == services.Activation && e.HasTo(addr)
	})
	c.AssertDatabaseHas("users", db.Values{"email": addr, "is_system_admin": true, "is_active": false})
	c.CommandArgs([]string{"kullanici:yonetici", "ikinci-yonetici@ornek.edu.tr"}).AssertFailed()
	c.AssertDatabaseMissing("users", db.Values{"email": "ikinci-yonetici@ornek.edu.tr"})
}

func TestKuyrugaYazilamazsaDavetGeriAlinir(t *testing.T) {
	// NEDEN: Posta işi veritabanına eklenemezse kullanıcı, token ve denetim satırı kalmamalı.
	c := tests.New(t, laraveltest.Queue(services.IdentityQueue))
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	if _, err := db.Exec(c.Context(), "ALTER TABLE jobs ADD CONSTRAINT test_posta_kuyrugu CHECK (false) NOT VALID"); err != nil {
		t.Fatal(err)
	}
	c.Post("/yonetim/kullanicilar", url.Values{"name": {"Örnek Davetli"}, "email": {"kuyruk-hatasi@ornek.edu.tr"}}).
		AssertStatus(500)
	c.AssertDatabaseMissing("users", db.Values{"email": "kuyruk-hatasi@ornek.edu.tr"})
	c.AssertDatabaseEmpty("auth_tokens")
	c.AssertDatabaseMissing("audit_logs", db.Values{"action": services.KullaniciOlusturuldu})
}

func TestAktivasyonPostasiVeritabaniKuyrugundanAliciyaGider(t *testing.T) {
	// NEDEN: Gerçek kuyruk işi bağlantıyı açık saklamadan doğru alıcıya ulaştırmalı.
	posta := &geciciPostaHatasi{}
	c := tests.New(t, laraveltest.Queue(services.IdentityQueue),
		laraveltest.Env(map[string]string{"MAIL_MAILER": "gecici-hata"}),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.Mailers = map[string]mail.Transport{"gecici-hata": posta}
		}),
	).FreezeSecond()
	admin := kullanici(t, c, "yonetici", true, true)
	girisYap(c, admin.Email, eskiParola)
	u := davetEt(t, c, "kuyruk@ornek.edu.tr")
	ctx := c.Context()
	type jobRow struct{ Queue, Payload string }
	job, err := db.SelectOne[jobRow](ctx, "SELECT queue, payload FROM jobs")
	if err != nil {
		t.Fatal(err)
	}
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}
	for i, outcome := range []queue.Outcome{queue.Retrying, queue.Retrying, queue.Succeeded} {
		reserved, err := worker.Reserve(ctx, []string{job.Queue})
		if err != nil || reserved == nil {
			t.Fatalf("posta işi alınamadı: %v", err)
		}
		result, err := worker.Process(ctx, reserved)
		if err != nil || result.Outcome != outcome || reserved.Attempts() != i+1 {
			t.Fatalf("posta işi sonucu %v, beklenen %v: %v", result.Outcome, outcome, err)
		}
		if outcome == queue.Retrying {
			delay := []time.Duration{10 * time.Second, time.Minute}[i]
			c.Travel(delay - time.Second)
			early, err := worker.Reserve(ctx, []string{job.Queue})
			if err != nil || early != nil {
				t.Fatalf("posta işi bekleme süresi dolmadan yeniden alınabildi: %v", err)
			}
			c.Travel(time.Second)
		}
	}
	if posta.sent == nil || !posta.sent.HasTo(u.Email) || posta.attempts != 3 {
		t.Fatal("aktivasyon iletisi üçüncü denemede doğru alıcıya ulaşmadı")
	}
	if strings.Contains(job.Payload, u.Email) || strings.Contains(job.Payload, "/aktivasyon") {
		t.Fatal("açık alıcı veya bağlantı kuyruk verisine yazıldı")
	}
	token := iletidenToken(t, posta.sent.Text, "/aktivasyon#")
	c.NewBrowser().PostJSON("/aktivasyon", baglantiFormu(token, yeniParola)).AssertNoContent()
	c.AssertDatabaseEmpty("jobs")
}

type geciciPostaHatasi struct {
	attempts int
	sent     *mail.Email
}

func (p *geciciPostaHatasi) Send(_ context.Context, email *mail.Email) error {
	p.attempts++
	if p.attempts < 3 {
		return errors.New("geçici test posta hatası")
	}
	p.sent = email
	return nil
}

func kullanici(t *testing.T, c *laraveltest.Client, ad string, active, admin bool) models.User {
	t.Helper()
	hashed, err := hash.Make(c.Context(), eskiParola)
	if err != nil {
		t.Fatal(err)
	}
	u := models.User{Name: "Örnek Kullanıcı", Email: ad + "@ornek.edu.tr", Password: hashed,
		IsActive: active, IsSystemAdmin: admin}
	if err := model.Create(c.Context(), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func davetEt(t *testing.T, c *laraveltest.Client, email string) models.User {
	t.Helper()
	c.Post("/yonetim/kullanicilar", url.Values{"name": {"Örnek Davetli"}, "email": {email}}).
		AssertRedirect("/yonetim/kullanicilar").AssertFlash("notice", "Kullanıcı oluşturuldu. Aktivasyon iletisi sıraya alındı.")
	u, err := model.Query[models.User]().Where("email", "=", strings.ToLower(email)).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func kuyrukBaglantisi(t *testing.T, epostalar *mailtest.Fake, email, purpose string) string {
	t.Helper()
	epostalar.AssertQueued(func(m services.IdentityMail, e mail.QueuedEmail) bool {
		return m.Purpose == purpose && e.HasTo(email) && e.Connection == services.IdentityQueue
	})
	suffix := "/parola-sifirla#"
	if purpose == services.Activation {
		suffix = "/aktivasyon#"
	}
	for _, item := range epostalar.QueuedEmails() {
		if item.HasTo(email) && strings.Contains(item.Text, suffix) {
			return iletidenToken(t, item.Text, suffix)
		}
	}
	t.Fatal("beklenen posta bulunamadı")
	return ""
}

func iletidenToken(t *testing.T, text, suffix string) string {
	t.Helper()
	_, token, ok := strings.Cut(text, suffix)
	token = strings.TrimSpace(token)
	if !ok || len(token) != 43 {
		t.Fatal("iletide geçerli bağlantı biçimi bulunamadı")
	}
	return token
}

func oturumReferansi(t *testing.T, c *laraveltest.Client, userID int64) string {
	t.Helper()
	rows, err := db.Select[string](c.Context(), `SELECT encode(sha256(convert_to(id, 'UTF8')), 'hex')
		FROM sessions WHERE user_id = ?`, userID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("kullanıcı oturumu bulunamadı: %v", err)
	}
	return rows[0]
}

func girisFormu(email, parola string) map[string]string {
	return map[string]string{"email": email, "password": parola}
}

func baglantiFormu(token, parola string) map[string]string {
	return map[string]string{"token": token, "password": parola}
}

func girisYap(c *laraveltest.Client, email, parola string) {
	c.PostJSON("/giris", girisFormu(email, parola)).AssertNoContent()
}
