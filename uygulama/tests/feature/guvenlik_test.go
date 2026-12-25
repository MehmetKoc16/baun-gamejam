package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

func hamCerezDegeri(setCookies []string, ad string) string {
	prefix := ad + "="
	for i := len(setCookies) - 1; i >= 0; i-- {
		first, _, _ := strings.Cut(setCookies[i], ";")
		if strings.HasPrefix(first, prefix) {
			return strings.TrimPrefix(first, prefix)
		}
	}
	return ""
}

func TestGuvenlikYonetimGetRotalariMisafirVeKatilimciyaKapali(t *testing.T) {
	// NEDEN: routes/web.go'daki /yonetim altındaki tüm GET rotaları sunucu tarafında kimlik ve yetki
	// denetlemeli; misafiri giriş sayfasına yönlendirmeli, sıradan katılımcıya 403 veya 404 dönmelidir.
	c := tests.New(t)
	etkinlikAdmin(t, c)
	evID := etkinlikOlustur(t, c, "guv-rota-tarama", "public")
	katilimci := kullanici(t, c, "guv-rota-katilimci", true, false)
	etkinlikRolVer(c, evID, katilimci.Email, models.EventParticipant)

	katilimciTarayici := c.NewBrowser()
	girisYap(katilimciTarayici, katilimci.Email, eskiParola)
	misafir := c.NewBrowser()
	base := etkinlikYolu(evID)

	// Kapsanan /yonetim GET rotaları (routes/web.go, toplam 43 rota):
	rotalar := []struct {
		ad             string
		yol            string
		katilimciDurum int
	}{
		{"etkinlikler-liste", "/yonetim/etkinlikler", http.StatusForbidden},
		{"etkinlik-yeni", "/yonetim/etkinlikler/yeni", http.StatusForbidden},
		{"etkinlik-panel", base, http.StatusNotFound},
		{"etkinlik-kopyala", base + "/kopyala", http.StatusNotFound},
		{"etkinlik-form", base + "/form", http.StatusNotFound},
		{"etkinlik-kriterler", base + "/kriterler", http.StatusNotFound},
		{"etkinlik-secim", base + "/secim", http.StatusNotFound},
		{"etkinlik-kabul", base + "/kabul", http.StatusNotFound},
		{"etkinlik-egitimler", base + "/egitimler", http.StatusNotFound},
		{"etkinlik-devam", base + "/devam", http.StatusNotFound},
		{"etkinlik-sonuclar", base + "/sonuclar", http.StatusNotFound},
		{"etkinlik-medya", base + "/medya", http.StatusNotFound},
		{"etkinlik-sertifikalar", base + "/sertifikalar", http.StatusNotFound},
		{"etkinlik-gorunum", base + "/gorunum", http.StatusNotFound},
		{"etkinlik-gorunum-gorsel", base + "/gorunum/1/logo", http.StatusNotFound},
		{"etkinlik-istatistik", base + "/istatistik", http.StatusNotFound},
		{"etkinlik-istatistik-disa-aktar", base + "/istatistik/disa-aktar?bicim=csv", http.StatusNotFound},
		{"etkinlik-duyurular", base + "/duyurular", http.StatusNotFound},
		{"etkinlik-eposta-sablonlari", base + "/eposta-sablonlari", http.StatusNotFound},
		{"etkinlik-juri-kriterleri", base + "/juri-kriterleri", http.StatusNotFound},
		{"etkinlik-juri-atamalari", base + "/juri-atamalari", http.StatusNotFound},
		{"etkinlik-takimlar", base + "/takimlar", http.StatusNotFound},
		{"etkinlik-tema", base + "/tema", http.StatusNotFound},
		{"etkinlik-izleme", base + "/izleme", http.StatusNotFound},
		{"etkinlik-tarifeler", base + "/tarifeler", http.StatusNotFound},
		{"etkinlik-tarife-detay", base + "/tarifeler/1", http.StatusNotFound},
		{"etkinlik-hakedisler", base + "/hakedisler", http.StatusNotFound},
		{"etkinlik-hakedisler-disa-aktar", base + "/hakedisler/disa-aktar", http.StatusNotFound},
		{"etkinlik-hakedis-detay", base + "/hakedisler/1", http.StatusNotFound},
		{"etkinlik-butce", base + "/butce", http.StatusNotFound},
		{"etkinlik-butce-disa-aktar", base + "/butce/disa-aktar?bicim=csv", http.StatusNotFound},
		{"etkinlik-butce-belge", base + "/butce/belgeler/1", http.StatusNotFound},
		{"etkinlik-envanter", base + "/envanter", http.StatusNotFound},
		{"etkinlik-gorevler", base + "/gorevler", http.StatusNotFound},
		{"etkinlik-basvurular", base + "/basvurular", http.StatusNotFound},
		{"etkinlik-basvurular-disa-aktar", base + "/basvurular/disa-aktar", http.StatusNotFound},
		{"etkinlik-basvuru-detay", base + "/basvurular/1", http.StatusNotFound},
		{"etkinlik-basvuru-transkript", base + "/basvurular/1/transkript", http.StatusNotFound},
		{"yillik-istatistik", "/yonetim/istatistik", http.StatusForbidden},
		{"yillik-istatistik-disa-aktar", "/yonetim/istatistik/disa-aktar?bicim=csv", http.StatusForbidden},
		{"kullanicilar", "/yonetim/kullanicilar", http.StatusForbidden},
		{"denetim", "/yonetim/denetim", http.StatusForbidden},
		{"fakulteler", "/yonetim/fakulteler", http.StatusForbidden},
	}

	for _, tc := range rotalar {
		t.Run(tc.ad, func(t *testing.T) {
			misafir.Get(tc.yol).AssertRedirect("/giris")
			res := katilimciTarayici.Get(tc.yol)
			if res.Status != tc.katilimciDurum {
				t.Fatalf("katılımcı %s için beklenen durum %d, gelen %d", tc.yol, tc.katilimciDurum, res.Status)
			}
		})
	}
}

func TestGuvenlikCSRFCrossSiteVeJetonsuzIstegiReddeder(t *testing.T) {
	// NEDEN: Test istemcisi varsayılan olarak Sec-Fetch-Site: same-origin ekler; bu başlık olmadan
	// veya cross-site olarak gelen jetonsuz oturumlu POST istekleri ValidateCSRFToken tarafından
	// 403 (X-Csrf-Error: token-mismatch) ile reddedilmeli, geçerli jetonla kabul edilmelidir.
	c := tests.New(t)
	u := kullanici(t, c, "guv-csrf", true, false)
	girisYap(c, u.Email, eskiParola)

	// 1. Cross-site POST jetonsuz reddedilir.
	c.WithHeader("Sec-Fetch-Site", "cross-site").
		Post("/oturumlar/digerlerini-kapat", url.Values{}).
		AssertForbidden().
		AssertHeader("X-Csrf-Error", "token-mismatch")

	// 2. Sec-Fetch-Site başlığı olmayan ham istek jetonsuz reddedilir.
	hamIstek := httptest.NewRequest(http.MethodPost, "/oturumlar/digerlerini-kapat", strings.NewReader(""))
	hamIstek.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	hamIstek.Header["Sec-Fetch-Site"] = []string{}
	c.Do(hamIstek).AssertForbidden().AssertHeader("X-Csrf-Error", "token-mismatch")

	// 3. Oturumun XSRF-TOKEN çerezindeki geçerli jeton X-CSRF-TOKEN ile gönderilince kabul edilir.
	sayfa := c.Get("/oturumlar").AssertOK()
	xsrf := sayfa.Cookie("XSRF-TOKEN")
	if xsrf == nil || xsrf.Value == "" {
		t.Fatal("XSRF-TOKEN çerezi yanıtta bulunamadı")
	}
	c.WithHeader("Sec-Fetch-Site", "").
		WithHeader("X-CSRF-TOKEN", xsrf.Value).
		Post("/oturumlar/digerlerini-kapat", url.Values{}).
		AssertRedirect("/oturumlar")
}

func TestGuvenlikBasliklariVeOturumCereziAyarlari(t *testing.T) {
	// NEDEN: HTML yanıtları MIME sniffing ve clickjacking başlıkları taşımalı, duyarlı sayfalar
	// Referrer-Policy: no-referrer vermeli; oturum çerezi HttpOnly + SameSite=Lax olmalı ve
	// üretim HTTPS yapılandırmasında Secure bayrağı etkinleşmelidir.
	c := tests.New(t)
	ana := c.Get("/").AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Frame-Options", "SAMEORIGIN")
	c.Get("/aktivasyon").AssertOK().
		AssertHeader("Referrer-Policy", "no-referrer").
		AssertHeader("Cache-Control", "no-store")
	c.Get("/sertifika-dogrula").AssertOK().
		AssertHeader("Referrer-Policy", "no-referrer").
		AssertHeader("Cache-Control", "no-store")

	sessCfg := config.From(c.Context()).Session
	if !sessCfg.HTTPOnly || !sessCfg.Encrypt || sessCfg.SameSite != http.SameSiteLaxMode {
		t.Fatalf("oturum yapılandırması beklenenden farklı: HTTPOnly=%v Encrypt=%v SameSite=%v",
			sessCfg.HTTPOnly, sessCfg.Encrypt, sessCfg.SameSite)
	}
	cerez := ana.Cookie(sessCfg.Cookie)
	if cerez == nil {
		t.Fatalf("oturum çerezi (%s) yanıtta bulunamadı", sessCfg.Cookie)
	}
	if !cerez.HttpOnly || cerez.SameSite != http.SameSiteLaxMode {
		t.Fatalf("oturum çerezi öznitelikleri eksik: HttpOnly=%v SameSite=%v", cerez.HttpOnly, cerez.SameSite)
	}

	prod := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":               "production",
		"APP_DEBUG":             "false",
		"APP_URL":               "https://example.com",
		"SESSION_SECURE_COOKIE": "true",
	}))
	prodCfg := config.From(prod.Context()).Session
	if prodCfg.Secure != config.SecureAlways {
		t.Fatalf("üretim ayarında SecureAlways bekleniyordu, gelen: %v", prodCfg.Secure)
	}
	prodYanit := prod.Get("https://example.com/").AssertOK()
	prodCerez := prodYanit.Cookie(prodCfg.Cookie)
	if prodCerez == nil || !prodCerez.Secure || !prodCerez.HttpOnly || prodCerez.SameSite != http.SameSiteLaxMode {
		t.Fatalf("üretim oturum çerezi Secure/HttpOnly/SameSite sağlamıyor: %+v", prodCerez)
	}
}

func TestGuvenlikOturumSabitlemeVeCikisSonrasiEskiCerezReddi(t *testing.T) {
	// NEDEN: Giriş anında oturum kimliği yenilenmeli (session fixation engeli) ve çıkıştan sonra
	// ele geçirilmiş eski oturum çereziyle yönetim sayfaları açılmamalıdır.
	c := tests.New(t)
	admin := kullanici(t, c, "guv-oturum-admin", true, true)
	cookieName := config.From(c.Context()).Session.Cookie

	misafirYanit := c.Get("/giris").AssertOK()
	misafirCerez := misafirYanit.Cookie(cookieName)
	if misafirCerez == nil || misafirCerez.Value == "" {
		t.Fatal("giriş öncesi oturum çerezi alınamadı")
	}

	girisYap(c, admin.Email, eskiParola)
	yonetimYanit := c.Get("/yonetim/kullanicilar").AssertOK()
	girisliCerez := yonetimYanit.Cookie(cookieName)
	if girisliCerez == nil || girisliCerez.Value == "" {
		t.Fatal("giriş sonrası oturum çerezi alınamadı")
	}
	if girisliCerez.Value == misafirCerez.Value {
		t.Fatal("giriş sırasında oturum kimliği yenilenmedi (session fixation riski)")
	}

	hamEskiCerez := hamCerezDegeri(yonetimYanit.Header.Values("Set-Cookie"), cookieName)
	if hamEskiCerez == "" {
		t.Fatal("çıkış öncesi ham oturum çerezi çıkarılamadı")
	}

	c.PostJSON("/cikis", nil).AssertNoContent()
	c.AssertDatabaseMissing("sessions", db.Values{"user_id": admin.ID})

	eskiTarayici := c.NewBrowser()
	istek := httptest.NewRequest(http.MethodGet, "/yonetim/kullanicilar", nil)
	istek.AddCookie(&http.Cookie{Name: cookieName, Value: hamEskiCerez})
	eskiTarayici.Do(istek).AssertRedirect("/giris")
}

func TestGuvenlikHataYanitlariIcBilgiSizdirmaz(t *testing.T) {
	// NEDEN: Üretim hata modunda (APP_DEBUG=false) 404 ve doğrulama (422) yanıtları yığın izi,
	// SQL durum kodu veya sunucu dosya yolu sızdırmamalıdır.
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	yasakli := []string{"goroutine", "SQLSTATE", `C:\`, "/home/", "runtime/panic", ".go:"}

	yanitlar := []struct {
		ad    string
		yanit *webtest.Response
	}{
		{"html-404", c.Get("/olmayan-guvenlik-yolu").AssertNotFound()},
		{"json-404", c.GetJSON("/olmayan-guvenlik-yolu").AssertNotFound()},
		{"etkinlik-404", c.Get("/etkinlikler/olmayan-etkinlik-guv").AssertNotFound()},
		{"dogrulama-422", c.PostJSON("/giris", map[string]string{"email": "gecersiz", "password": ""}).AssertUnprocessable()},
	}

	for _, item := range yanitlar {
		for _, parca := range yasakli {
			if strings.Contains(item.yanit.Body, parca) {
				t.Fatalf("%s hata yanıtı yasaklı iç bilgi içeriyor: %q", item.ad, parca)
			}
		}
	}
}

func TestGuvenlikTopluAtamaFazladanAlanlariYokSayar(t *testing.T) {
	// NEDEN: Formlara is_system_admin, role, status, user_id gibi fazladan alanlar enjekte
	// edildiğinde sunucu tipli bağlama bunları yok saymalı, yetki veya durum yükseltmemelidir.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	admin := etkinlikAdmin(t, c)
	facultyID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "guv-toplu-atama")

	// 1. Kullanıcı oluşturma formunda is_system_admin/is_active/role enjeksiyonu etkisizdir.
	const yeniEposta = "toplu-atama-kullanici@ornek.edu.tr"
	c.Post("/yonetim/kullanicilar", url.Values{
		"name":            {"Normal Aday"},
		"email":           {yeniEposta},
		"is_system_admin": {"true"},
		"is_active":       {"true"},
		"role":            {"admin"},
	}).AssertRedirect("/yonetim/kullanicilar")
	c.AssertDatabaseHas("users", db.Values{
		"email":           yeniEposta,
		"is_system_admin": false,
		"is_active":       false,
	})

	// 2. Başvuru formunda status/role/is_system_admin/user_id enjeksiyonu etkisizdir.
	basvuruPenceresineGit(t, c)
	ogrenci := c.NewBrowser()
	adayEposta := "toplu-atama-aday@" + ornekEpostaAlani
	basvuranOturumuAc(t, ogrenci, epostalar, "guv-toplu-atama", adayEposta)
	form := basvuruFormuDegerleri(facultyID, deptID, "2027885501", "programci")
	form.Set("status", "selected")
	form.Set("is_system_admin", "true")
	form.Set("role", models.EventOrganizer)
	form.Set("user_id", fmt.Sprint(admin.ID))
	ogrenci.Upload("/etkinlikler/guv-toplu-atama/basvurum", form, webtest.File{
		Field:   "transcript",
		Name:    "transkript.pdf",
		Content: ornekPDF(),
	}).AssertRedirect("/etkinlikler/guv-toplu-atama/basvurum")

	c.AssertDatabaseHas("applications", db.Values{"event_id": evID, "status": "submitted"})
	c.AssertDatabaseEmpty("selection_decisions")
	c.AssertDatabaseMissing("users", db.Values{"email": adayEposta})
}

func TestGuvenlikHizSiniriDigerUclarda429Doner(t *testing.T) {
	// NEDEN: Giriş ve halk oyu dışındaki hız sınırlı uçlar (/etkinlikler/{slug}/basvuru 5/dk,
	// /parolami-unuttum 10/dk, /sertifika-dogrula 30/dk) eşiği aşınca 429 ve Retry-After dönmelidir.
	c := tests.New(t).FreezeSecond()
	mailtest.New(c)
	etkinlikAdmin(t, c)
	basvuruEtkinligiHazirla(t, c, "guv-hiz-siniri")
	basvuruPenceresineGit(t, c)

	basvuruIstemci := c.NewBrowser().WithIP("203.0.113.51")
	for range 5 {
		basvuruIstemci.Post("/etkinlikler/guv-hiz-siniri/basvuru", url.Values{"email": {"hiz@" + ornekEpostaAlani}}).
			AssertRedirect("/etkinlikler/guv-hiz-siniri/basvuru")
	}
	basvuruIstemci.PostJSON("/etkinlikler/guv-hiz-siniri/basvuru", map[string]string{"email": "hiz@" + ornekEpostaAlani}).
		AssertTooManyRequests().AssertHeaderPresent("Retry-After")

	sifirlamaIstemci := c.NewBrowser().WithIP("203.0.113.52")
	for range 10 {
		sifirlamaIstemci.PostJSON("/parolami-unuttum", map[string]string{"email": "yok@ornek.edu.tr"}).AssertNoContent()
	}
	sifirlamaIstemci.PostJSON("/parolami-unuttum", map[string]string{"email": "yok@ornek.edu.tr"}).
		AssertTooManyRequests().AssertHeaderPresent("Retry-After")

	sertifikaIstemci := c.NewBrowser().WithIP("203.0.113.53")
	for range 30 {
		sertifikaIstemci.Get("/sertifika-dogrula").AssertOK()
	}
	sertifikaIstemci.Get("/sertifika-dogrula").AssertTooManyRequests().AssertHeaderPresent("Retry-After")
}

func TestGuvenlikKamusalSayfalardaKisiselVeriSizmaz(t *testing.T) {
	// NEDEN: Kamuya açık sayfalar (etkinlik, oyun, sonuçlar, arşiv, sertifika doğrulama)
	// katılımcıların ve organizatörlerin e-posta adreslerini ve öğrenci numaralarını sızdırmamalıdır.
	env := jamTeslimOrtamHazirla(t, "guv-kamu")
	const ozelOgrenciNo = "202788441199"
	if _, err := db.Exec(env.c.Context(), `UPDATE students SET student_number = ? WHERE user_id = ?`, ozelOgrenciNo, env.u1.ID); err != nil {
		t.Fatal(err)
	}

	now := date.Now(env.c.Context())
	oyun := jamJuriTestOyunuOlustur(t, env, env.team1ID, "kamusal-oyun", "Kamusal Güvenlik Oyunu", "", true, now)
	kriterID := jamJuriKriterYayinla(t, env, tekJamKriteri)[0]
	juri, juriTarayici := jamRolTarayicisi(t, env, "juri", "judge")
	jamJuriAtama(t, env, []int64{juri.ID}, oyun.ID)
	jamPuanGonder(juriTarayici, jamDegerlendirmeYolu(env, oyun.ID), true,
		services.JuryScoreInput{CriterionID: kriterID, Score: "9", Feedback: "Başarılı oyun"}).
		AssertRedirect(jamDegerlendirmeYolu(env, oyun.ID))

	sonucYolu := etkinlikYolu(env.evID) + "/sonuclar"
	env.orgBrowser.Post(sonucYolu, nil).AssertRedirect(sonucYolu)

	jamAyarKaydet(env, "sertifika_kosullari", `{"devam_esigi_yuzde":0,"teslim_zorunlu":false}`)
	env.orgBrowser.Post(sertifikaYolu(env.evID)+"/uret", url.Values{"kind": {models.CertificateParticipant}}).
		AssertRedirect(sertifikaYolu(env.evID))
	belgeNo, err := db.SelectOne[string](env.c.Context(),
		`SELECT certificate_no FROM certificates WHERE event_id = ? AND recipient_user_id = ? AND kind = 'katilim'`,
		env.evID, env.u1.ID)
	if err != nil {
		t.Fatal(err)
	}

	arsivIcinZamanaGit(t, env.c, map[*laraveltest.Client]string{env.orgBrowser: env.org.Email})
	sonuclariKesinlestir(t, env.c)

	gizliDizeler := []string{env.org.Email, env.u1.Email, env.u2.Email, juri.Email, ozelOgrenciNo}
	ziyaretci := env.c.NewBrowser()

	yayindakiSayfalar := []string{
		"/etkinlikler/" + env.slug,
		"/etkinlikler/" + env.slug + "/oyunlar/" + oyun.Slug,
		"/etkinlikler/" + env.slug + "/sonuclar",
		"/sertifika-dogrula/" + belgeNo,
	}
	for _, yol := range yayindakiSayfalar {
		yanit := ziyaretci.Get(yol).AssertOK()
		for _, gizli := range gizliDizeler {
			if strings.Contains(yanit.Body, gizli) {
				t.Fatalf("kamusal sayfa (%s) kişisel veri sızdırıyor: %q", yol, gizli)
			}
		}
	}

	etkinlikDurum(env.c, env.evID, "archived")
	for _, yol := range []string{"/arsiv", "/arsiv/" + env.slug} {
		yanit := ziyaretci.Get(yol).AssertOK()
		for _, gizli := range gizliDizeler {
			if strings.Contains(yanit.Body, gizli) {
				t.Fatalf("arşiv sayfası (%s) kişisel veri sızdırıyor: %q", yol, gizli)
			}
		}
	}
}
