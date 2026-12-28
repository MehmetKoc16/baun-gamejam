package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/services"
)

type saklamaOrtam struct {
	butceOrtam
	epostalar       *mailtest.Fake
	aday            *laraveltest.Client
	facID, deptID   int64
	basvuru         int64
	arsivZamani     time.Time
	ilkDosyaAnahtar string
}

// saklamaOrtamiHazirla tek başvurulu bir etkinliği arşivler; guncelle doğruysa aday arşivden önce yeni transkript yükler.
func saklamaOrtamiHazirla(t *testing.T, slug string, gun int, guncelle bool) saklamaOrtam {
	t.Helper()
	e := saklamaOrtam{butceOrtam: butceOrtamiHazirla(t, slug)}
	e.epostalar = mailtest.New(e.c)
	e.facID, e.deptID = fakulteVeBolumOlustur(t, e.c)
	e.c.Post(e.base+"/ayarlar", url.Values{"key": {"izinli_eposta_alanlari"}, "value": {`["` + ornekEpostaAlani + `"]`}}).AssertRedirect(e.base)
	if gun > 0 {
		e.c.Post(e.base+"/ayarlar", url.Values{"key": {"kisisel_veri_saklama_gun"}, "value": {fmt.Sprint(gun)}}).AssertRedirect(e.base)
	}
	e.c.Post(e.base+"/kontenjanlar", url.Values{"category": {"programci"}, "capacity": {"16"}}).AssertRedirect(e.base)
	zamanaGitVeGirisYap(t, e.c, "2027-03-02T10:00:00+03:00", map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	e.aday = e.c.NewBrowser()
	basvuranOturumuAc(t, e.aday, e.epostalar, slug, "saklama-aday@"+ornekEpostaAlani)
	values := basvuruFormuDegerleri(e.facID, e.deptID, "20275501", "programci")
	values.Set("full_name", "Saklanan Aday")
	e.basvuru = basvuruGonder(t, e.aday, slug, values, ornekPDF())
	e.ilkDosyaAnahtar = e.transkriptAnahtari(t)
	if guncelle {
		e.aday.Upload("/etkinlikler/"+slug+"/basvurum/guncelle", values,
			webtest.File{Field: "transcript", Name: "transkript.pdf", Content: ornekPDF()}).
			AssertRedirect("/etkinlikler/" + slug + "/basvurum")
	}
	return e
}

func (e saklamaOrtam) transkriptAnahtari(t *testing.T) string {
	t.Helper()
	key, err := db.SelectOne[string](e.c.Context(), `SELECT f.storage_key FROM application_private_details d
		JOIN files f ON f.id = d.transcript_file_id WHERE d.application_id = ?`, e.basvuru)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (e *saklamaOrtam) arsivle(t *testing.T) {
	t.Helper()
	arsivIcinZamanaGit(t, e.c, map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	etkinlikDurum(e.c, e.evID, "archived")
	at, err := db.SelectOne[time.Time](e.c.Context(), "SELECT archived_at FROM event_archives WHERE event_id = ?", e.evID)
	if err != nil {
		t.Fatal(err)
	}
	e.arsivZamani = at
}

func saklamaCalistir(t *testing.T, c *laraveltest.Client, want int) {
	t.Helper()
	got, err := services.From(c.Context()).Basvuru.ApplyRetention(c.Context())
	if err != nil || got != want {
		t.Fatalf("verisi silinen etkinlik = %d, beklenen = %d, hata = %v", got, want, err)
	}
}

func saklamaDosyaVar(t *testing.T, c *laraveltest.Client, key string, want bool) {
	t.Helper()
	got, err := storage.From(c.Context()).Exists(c.Context(), key)
	if err != nil || got != want {
		t.Fatalf("diskte %s var = %v, beklenen = %v, hata = %v", key, got, want, err)
	}
}

func TestSaklamaSuresiDolmadanDokunulmazTamSuredeSilinir(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-varsayilan", 0, false)
	// Arşivlenmemiş etkinliğe ne kadar zaman geçerse geçsin dokunulmaz.
	e.c.Travel(800 * 24 * time.Hour)
	saklamaCalistir(t, e.c, 0)
	e.c.AssertDatabaseHas("application_private_details", db.Values{"application_id": e.basvuru, "full_name": "Saklanan Aday", "purged_at": nil})
	e.c.Travel(-800 * 24 * time.Hour)
	e.arsivle(t)

	e.c.TravelTo(e.arsivZamani.Add(365*24*time.Hour - time.Second))
	saklamaCalistir(t, e.c, 0)
	e.c.AssertDatabaseHas("application_private_details", db.Values{"application_id": e.basvuru, "full_name": "Saklanan Aday", "purged_at": nil})
	saklamaDosyaVar(t, e.c, e.ilkDosyaAnahtar, true)

	e.c.TravelTo(e.arsivZamani.Add(365 * 24 * time.Hour))
	saklamaCalistir(t, e.c, 1)
	e.c.AssertDatabaseHas("application_private_details", db.Values{"application_id": e.basvuru, "full_name": nil, "phone": nil,
		"university_email": nil, "student_number": nil, "grade_average": nil, "transcript_file_id": nil,
		"transcript_visibility": nil, "transcript_mime": nil, "transcript_size_bytes": nil,
		"faculty_id": e.facID, "department_id": e.deptID, "class_year": 3})
	e.c.AssertDatabaseCount("application_answers", 0)
	e.c.AssertDatabaseCount("github_profiles", 0)
	e.c.AssertDatabaseCount("files", 0)
	e.c.AssertDatabaseCount("file_deletions", 0)
	e.c.AssertDatabaseCount("students", 1)
	saklamaDosyaVar(t, e.c, e.ilkDosyaAnahtar, false)
	e.c.AssertDatabaseHas("audit_logs", db.Values{"event_id": e.evID, "action": "kisisel_veriler_silindi", "actor_user_id": nil})
	saklamaCalistir(t, e.c, 0)
}

func TestSaklamaAyarliSureEskiSurumlerVeSayfalar(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-ayarli", 10, true)
	guncel := e.transkriptAnahtari(t)
	// Yeni transkript yüklenince eskisi beklemeden silinir.
	saklamaDosyaVar(t, e.c, e.ilkDosyaAnahtar, false)
	saklamaDosyaVar(t, e.c, guncel, true)
	e.c.AssertDatabaseCount("files", 1)
	// Daha önce yetim kalmış bir sürüm de saklama süresi dolunca gitmeli.
	const yetim = "transcripts/yetim-surum.pdf"
	if err := storage.From(e.c.Context()).Put(e.c.Context(), yetim, ornekPDF()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(e.c.Context(), `INSERT INTO files
		(event_id, owner_student_id, quota_scope, storage_key, visibility, mime_type, size_bytes, sha256, created_at)
		SELECT event_id, owner_student_id, 'kisi', ?, visibility, mime_type, size_bytes, sha256, created_at
		FROM files WHERE storage_key = ?`, yetim, guncel); err != nil {
		t.Fatal(err)
	}
	e.arsivle(t)
	stats := func() string {
		body, err := db.SelectOne[string](e.c.Context(), `SELECT concat_ws('|', count(*), min(faculty_name), min(department_name),
			min(class_year)) FROM application_private_details WHERE event_id = ?`, e.evID)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	once := stats()

	e.c.TravelTo(e.arsivZamani.Add(10*24*time.Hour - time.Second))
	saklamaCalistir(t, e.c, 0)
	e.c.TravelTo(e.arsivZamani.Add(10 * 24 * time.Hour))
	saklamaCalistir(t, e.c, 1)
	e.c.AssertDatabaseCount("files", 0)
	saklamaDosyaVar(t, e.c, guncel, false)
	saklamaDosyaVar(t, e.c, yetim, false)
	if got := stats(); got != once {
		t.Fatalf("istatistik alanları değişti: %q -> %q", once, got)
	}

	e.org.Post("/cikis", url.Values{})
	girisYap(e.org, e.orgUser.Email, eskiParola)
	e.org.Get(e.base+"/basvurular").AssertOK().AssertProp("applications.0.full_name", "Silinmiş kayıt")
	dosya := fmt.Sprintf("%s/basvurular/%d", e.base, e.basvuru)
	e.org.Get(dosya).AssertOK().
		AssertProp("application.full_name", "Silinmiş kayıt").
		AssertProp("application.has_transcript", false).
		AssertProp("evaluation.data_purged", true)
	e.org.Get(dosya + "/transkript").AssertNotFound()
	e.org.Get(e.base + "/secim").AssertOK()
	e.org.Get(e.base + "/kabul").AssertOK()
	e.org.Get(e.base+"/istatistik").AssertOK().AssertProp("stats.applications.submitted", 1)
	csv := e.org.Get(e.base + "/basvurular/disa-aktar").AssertOK()
	if !strings.Contains(csv.Body, "Silinmiş kayıt") || strings.Contains(csv.Body, "Saklanan Aday") {
		t.Fatalf("dışa aktarım beklenmedik: %q", csv.Body)
	}
}

// Kota doluyken de transkript değiştirilebilir; eski dosya aynı işlemde silindiği için iki kez sayılmaz.
func TestSaklamaKotaDoluykenTranskriptDegisir(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-kota", 0, false)
	if _, err := db.Exec(e.c.Context(), `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
		VALUES (?, 'depolama_kotasi_mb', CAST(? AS jsonb), now())`, e.evID, `{"etkinlik":1,"takim":1,"kisi":1}`); err != nil {
		t.Fatal(err)
	}
	pdf := func(kib int) []byte { return append(ornekPDF(), []byte("\n%"+strings.Repeat("a", kib<<10))...) }
	guncelle := func(content []byte) *webtest.Response {
		values := basvuruFormuDegerleri(e.facID, e.deptID, "20275501", "programci")
		return e.aday.From("/etkinlikler/saklama-kota/basvurum").Upload("/etkinlikler/saklama-kota/basvurum/guncelle", values,
			webtest.File{Field: "transcript", Name: "t.pdf", Content: content})
	}
	guncelle(pdf(900)).AssertRedirect("/etkinlikler/saklama-kota/basvurum")
	buyuk := e.transkriptAnahtari(t)
	guncelle(pdf(800)).AssertRedirect("/etkinlikler/saklama-kota/basvurum")
	kucuk := e.transkriptAnahtari(t)
	saklamaDosyaVar(t, e.c, buyuk, false)
	guncelle(pdf(1100)).AssertRedirectBackWithErrors("transcript")
	if e.transkriptAnahtari(t) != kucuk {
		t.Fatal("reddedilen yükleme transkripti değiştirdi")
	}
	saklamaDosyaVar(t, e.c, kucuk, true)
	e.c.AssertDatabaseCount("files", 1)
}

func TestSaklamaDiskHatasindaKuyruktaKalirVeSonraSilinir(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-disk", 1, false)
	e.arsivle(t)
	disk := storage.From(e.c.Context())
	// Dosyanın yerine dolu bir klasör koymak silmeyi hataya düşürür.
	if err := disk.Delete(e.c.Context(), e.ilkDosyaAnahtar); err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(e.c.Context(), e.ilkDosyaAnahtar+"/engel", []byte("x")); err != nil {
		t.Fatal(err)
	}
	e.c.TravelTo(e.arsivZamani.Add(24 * time.Hour))
	saklamaCalistir(t, e.c, 1)
	e.c.AssertDatabaseCount("files", 0)
	e.c.AssertDatabaseHas("file_deletions", db.Values{"storage_key": e.ilkDosyaAnahtar, "attempts": 1})

	if err := disk.DeleteDirectory(e.c.Context(), e.ilkDosyaAnahtar); err != nil {
		t.Fatal(err)
	}
	// Bekleme süresi dolmadan yeniden denenmez.
	saklamaCalistir(t, e.c, 0)
	e.c.AssertDatabaseCount("file_deletions", 1)
	e.c.Travel(time.Hour)
	// Diskte artık olmayan dosya başarı sayılır.
	saklamaCalistir(t, e.c, 0)
	e.c.AssertDatabaseCount("file_deletions", 0)
}

func TestSaklamaOncekiRetOnceligiKorunur(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-oncelik", 1, false)
	zamanaGitVeGirisYap(t, e.c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{e.org: e.orgUser.Email})
	e.org.Post(fmt.Sprintf("%s/basvurular/%d/karar", e.base, e.basvuru), url.Values{"outcome": {"rejected"}, "reason": {"Kontenjan"}}).
		AssertRedirect(fmt.Sprintf("%s/basvurular/%d", e.base, e.basvuru))
	e.arsivle(t)
	oncekiRet := func() int {
		n, err := db.SelectOne[int](e.c.Context(), `SELECT count(*)::int FROM applications a
			JOIN selection_decisions s ON s.application_id = a.id AND s.outcome = 'rejected'
			JOIN students st ON st.id = a.student_id WHERE a.event_id = ?`, e.evID)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	e.c.TravelTo(e.arsivZamani.Add(24 * time.Hour))
	saklamaCalistir(t, e.c, 1)
	if got := oncekiRet(); got != 1 {
		t.Fatalf("öğrenciye bağlı önceki ret = %d", got)
	}
}

func TestSaklamaKisitlariVeGirisDenemeleri(t *testing.T) {
	e := saklamaOrtamiHazirla(t, "saklama-kisit", 0, false)
	veritabaniEtkinlikHatasi(t, e.c, "23514", `UPDATE application_private_details SET phone = NULL WHERE application_id = ?`, e.basvuru)
	veritabaniEtkinlikHatasi(t, e.c, "23514", `UPDATE application_private_details SET purged_at = now() WHERE application_id = ?`, e.basvuru)
	for _, value := range []string{`0`, `3651`, `1.5`, `"30"`, `null`} {
		veritabaniEtkinlikHatasi(t, e.c, "23514", `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
			VALUES (?, 'kisisel_veri_saklama_gun', CAST(? AS jsonb), now())`, e.evID, value)
	}

	now := date.Now(e.c.Context())
	if _, err := db.Exec(e.c.Context(), `DELETE FROM login_attempts`); err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Time{now.Add(-30*24*time.Hour - time.Second), now.Add(-30 * 24 * time.Hour)} {
		if err := db.Table("login_attempts").Insert(e.c.Context(), db.Values{
			"principal_digest": make([]byte, 32), "source_digest": make([]byte, 32), "succeeded": false, "attempted_at": at,
		}); err != nil {
			t.Fatal(err)
		}
	}
	saklamaCalistir(t, e.c, 0)
	e.c.AssertDatabaseCount("login_attempts", 1)
}
