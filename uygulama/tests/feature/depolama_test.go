package feature_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/migrations"
	"app/tests"
)

func diskDosyaSayisi(t *testing.T, ctx context.Context) int {
	t.Helper()
	n := 0
	for _, err := range storage.From(ctx).AllFiles(ctx, "") {
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	return n
}

// boyutluPDF temiz bir PDF üretir ve toplam bayt sayısını hedefe tamamlar.
func boyutluPDF(sizeBytes int) []byte {
	prefix := []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n")
	suffix := []byte("\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
	padLen := sizeBytes - len(prefix) - len(suffix)
	if padLen < 0 {
		padLen = 0
	}
	out := make([]byte, 0, len(prefix)+padLen+len(suffix))
	out = append(out, prefix...)
	out = append(out, bytes.Repeat([]byte("%"), padLen)...)
	out = append(out, suffix...)
	return out
}

// sıkıştırılamayanRastgeleZIP sabit boyuta yakın geçerli bir ZIP üretir.
func boyutluZIP(t *testing.T, payloadBytes int) []byte {
	t.Helper()
	raw := make([]byte, payloadBytes)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	hdr := &zip.FileHeader{Name: "veri.bin", Method: zip.Store}
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDepolamaKotasiAyarDogrulamasiVeDBKisitlari(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	etkinlikAdmin(t, c)
	evID := kampEtkinligiHazirla(t, c, "kota-ayar")
	path := etkinlikYolu(evID)

	// Geçersiz depolama_kotasi_mb değerleri uygulamada reddedilir.
	for _, bad := range []string{
		`{"etkinlik":0,"takim":10,"kisi":10}`,
		`{"etkinlik":10241,"takim":10,"kisi":10}`,
		`{"etkinlik":100,"takim":10}`,
		`{"etkinlik":100,"takim":10,"kisi":10,"ekstra":1}`,
		`{"etkinlik":"100","takim":10,"kisi":10}`,
		`123`,
	} {
		c.From(path).Post(path+"/ayarlar", url.Values{"key": {"depolama_kotasi_mb"}, "value": {bad}}).
			AssertRedirectBackWithErrors("value")
	}

	// Geçerli depolama_kotasi_mb kabul edilir.
	c.Post(path+"/ayarlar", url.Values{
		"key":   {"depolama_kotasi_mb"},
		"value": {`{"etkinlik":200,"takim":50,"kisi":25}`},
	}).AssertRedirect(path)

	// kisisel_veri_saklama_gun 1..3650 doğrulaması.
	for _, bad := range []string{`0`, `3651`, `-1`, `"365"`} {
		c.From(path).Post(path+"/ayarlar", url.Values{"key": {"kisisel_veri_saklama_gun"}, "value": {bad}}).
			AssertRedirectBackWithErrors("value")
	}
	c.Post(path+"/ayarlar", url.Values{"key": {"kisisel_veri_saklama_gun"}, "value": {`365`}}).AssertRedirect(path)

	// Doğrudan SQL ile geçersiz JSON 23514 ile reddedilir.
	for _, bad := range []string{
		`{"etkinlik":0,"takim":10,"kisi":10}`,
		`{"etkinlik":10241,"takim":10,"kisi":10}`,
		`{"etkinlik":10,"takim":10}`,
		`{"etkinlik":1.5,"takim":10,"kisi":10}`,
		`"metin"`,
	} {
		veritabaniEtkinlikHatasi(t, c, "23514",
			`UPDATE event_settings SET value = CAST(? AS jsonb) WHERE event_id = ? AND setting_key = 'depolama_kotasi_mb'`,
			bad, evID)
	}
}

func TestDepolamaKotasiUcSinirTemizlikVeEtkinlikIzolasyonu(t *testing.T) {
	// 1) Kişi kotası (1 MiB) + başka etkinlik etkilenmez + reddedilen yüklemede disk/DB artığı kalmaz.
	t.Run("kisi-kotasi-ve-etkinlik-izolasyonu", func(t *testing.T) {
		c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
		epostalar := mailtest.New(c)
		etkinlikAdmin(t, c)
		facID, deptID := fakulteVeBolumOlustur(t, c)
		evA := basvuruEtkinligiHazirla(t, c, "kota-kisi-a")
		evB := basvuruEtkinligiHazirla(t, c, "kota-kisi-b")

		c.Post(etkinlikYolu(evA)+"/ayarlar", url.Values{
			"key":   {"depolama_kotasi_mb"},
			"value": {`{"etkinlik":500,"takim":100,"kisi":1}`},
		}).AssertRedirect(etkinlikYolu(evA))
		c.Post(etkinlikYolu(evB)+"/ayarlar", url.Values{
			"key":   {"depolama_kotasi_mb"},
			"value": {`{"etkinlik":500,"takim":100,"kisi":1}`},
		}).AssertRedirect(etkinlikYolu(evB))

		basvuruPenceresineGit(t, c)
		ogrenciA := c.NewBrowser()
		email := "kota-aday@" + ornekEpostaAlani
		basvuranOturumuAc(t, ogrenciA, epostalar, "kota-kisi-a", email)

		// 600 KiB transkript sığar.
		values := basvuruFormuDegerleri(facID, deptID, "20276001", "programci")
		basvuruGonder(t, ogrenciA, "kota-kisi-a", values, boyutluPDF(600*1024))
		filesBefore := diskDosyaSayisi(t, c.Context())

		// Eskisinin yerine geçecek dosya tek başına 1 MiB sınırını aşarsa reddedilir; disk ve files artmaz.
		ogrenciA.From("/etkinlikler/kota-kisi-a/basvurum").Upload("/etkinlikler/kota-kisi-a/basvurum/guncelle", values, webtest.File{
			Field: "transcript", Name: "buyuk.pdf", Content: boyutluPDF(1100 * 1024),
		}).AssertRedirectBackWithErrors("transcript").
			AssertInvalidMessage("transcript", "Bu etkinlikteki kişisel depolama alanınız doldu.")

		c.AssertDatabaseCount("files", 1)
		if got := diskDosyaSayisi(t, c.Context()); got != filesBefore {
			t.Fatalf("reddedilen yüklemede diskte artık kaldı: önce=%d sonra=%d", filesBefore, got)
		}

		// Başka etkinliğin (evB) kotası etkilenmez: aynı öğrenci 600 KiB yükleyebilir.
		ogrenciB := c.NewBrowser()
		basvuranOturumuAc(t, ogrenciB, epostalar, "kota-kisi-b", email)
		basvuruGonder(t, ogrenciB, "kota-kisi-b", values, boyutluPDF(600*1024))
		c.AssertDatabaseCount("files", 2)
	})

	// 2) Takım kotası (1 MiB, HTML5 expanded_bytes dahil) + disk temizliği.
	t.Run("takim-kotasi-ve-html5-acilan-bayt", func(t *testing.T) {
		env := jamTeslimOrtamHazirla(t, "kota-takim")
		env.c.Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{
			"key":   {"depolama_kotasi_mb"},
			"value": {`{"etkinlik":500,"takim":1,"kisi":50}`},
		}).AssertRedirect(etkinlikYolu(env.evID))

		gameURL := fmt.Sprintf("/etkinlikler/%s/takim/%d/oyun", env.slug, env.team1ID)
		env.u1Browser.Post(gameURL, url.Values{"title": {"Kota Oyunu"}}).AssertRedirect(gameURL)

		// 700 KiB kaynak arşivi sığar.
		env.u1Browser.Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"source"}}, webtest.File{
			Field: "file", Name: "kaynak.zip", Content: boyutluZIP(t, 700*1024),
		}).AssertRedirect(gameURL)
		filesBefore := diskDosyaSayisi(t, env.c.Context())

		// 600 KiB derleme (toplam > 1 MiB) takım kotasından reddedilir; disk ve DB temiz kalır.
		env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"build"}}, webtest.File{
			Field: "file", Name: "derleme.zip", Content: boyutluZIP(t, 600*1024),
		}).AssertRedirectBackWithErrors("file").
			AssertInvalidMessage("file", "Takımınızın depolama alanı doldu. Eski taslak dosyalarını silin.")

		env.c.AssertDatabaseCount("files", 1)
		if got := diskDosyaSayisi(t, env.c.Context()); got != filesBefore {
			t.Fatalf("reddedilen takım dosyasında diskte artık kaldı: önce=%d sonra=%d", filesBefore, got)
		}

		// Küçük sıkıştırılmış ama açılınca 1.2 MiB olan HTML5 paketi expanded_bytes yüzünden reddedilir.
		bigHTML5 := zipOlustur(t, map[string]string{
			"index.html": "<!doctype html><h1>ok</h1>",
			"data.txt":   strings.Repeat("A", 1200*1024),
		})
		env.u1Browser.From(gameURL).Upload(gameURL+"/dosyalar", url.Values{"asset_type": {"html5"}}, webtest.File{
			Field: "file", Name: "html5.zip", Content: bigHTML5,
		}).AssertRedirectBackWithErrors("file").
			AssertInvalidMessage("file", "Takımınızın depolama alanı doldu. Eski taslak dosyalarını silin.")
		env.c.AssertDatabaseCount("files", 1)
		if got := diskDosyaSayisi(t, env.c.Context()); got != filesBefore {
			t.Fatalf("reddedilen HTML5 paketinde diskte artık kaldı: önce=%d sonra=%d", filesBefore, got)
		}

		// guard_file_identity: quota_scope, team_id, expanded_bytes değiştirilemez (23514).
		fileID, err := db.SelectOne[int64](env.c.Context(), `SELECT id FROM files WHERE event_id = ? LIMIT 1`, env.evID)
		if err != nil {
			t.Fatal(err)
		}
		veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE files SET expanded_bytes = 999 WHERE id = ?`, fileID)
		veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE files SET quota_scope = 'etkinlik', team_id = NULL WHERE id = ?`, fileID)
	})

	// 3) Etkinlik kotası (1 MiB) + disk temizliği.
	t.Run("etkinlik-kotasi", func(t *testing.T) {
		e := butceOrtamiHazirla(t, "kota-etkinlik")
		e.c.Post(e.base+"/ayarlar", url.Values{
			"key":   {"depolama_kotasi_mb"},
			"value": {`{"etkinlik":1,"takim":100,"kisi":50}`},
		}).AssertRedirect(e.base)

		line := e.kalemEkle(t, "gider", "mekan", "Kira", "100")
		entry := e.kayitEkle(t, line, 0, "50", "İlk ödeme")
		uploadURL := fmt.Sprintf("%s/kayitlar/%d/belgeler", e.butce, entry)

		e.org.Upload(uploadURL, nil, webtest.File{
			Field: "receipt", Name: "m1.pdf", Content: boyutluPDF(700 * 1024),
		}).AssertRedirect(e.butce)
		filesBefore := diskDosyaSayisi(t, e.c.Context())

		e.org.From(e.butce).Upload(uploadURL, nil, webtest.File{
			Field: "receipt", Name: "m2.pdf", Content: boyutluPDF(600 * 1024),
		}).AssertRedirectBackWithErrors("receipt").
			AssertInvalidMessage("receipt", "Etkinliğin depolama alanı doldu.")

		e.c.AssertDatabaseCount("files", 1)
		if got := diskDosyaSayisi(t, e.c.Context()); got != filesBefore {
			t.Fatalf("reddedilen makbuzda diskte artık kaldı: önce=%d sonra=%d", filesBefore, got)
		}
	})
}

func TestDepolamaKotasiEsZamanliIkiYuklemedenYalnizBiriSigar(t *testing.T) {
	c := tests.New(t)
	cfg := config.From(c.Context())
	testURL := cfg.Database.URL
	if conn := cfg.Database.Connections[cfg.Database.Default]; conn.URL != "" {
		testURL = conn.URL
	}
	address, err := url.Parse(testURL)
	if err != nil || address.Host == "" || address.Path == "" {
		t.Fatal("Test veritabanı adresi kullanılamadı.")
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	schema := "depolama_" + hex.EncodeToString(nonce[:])
	query := address.Query()
	query.Set("search_path", schema)
	address.RawQuery = query.Encode()

	firstPool, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatal("Birinci test havuzu açılamadı.")
	}
	t.Cleanup(func() { _ = firstPool.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := firstPool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := firstPool.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("Depolama test şeması kaldırılamadı: %v", err)
		}
	})
	if _, err := (db.Migrator{DB: firstPool, Migrations: migrations.All}).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	secondPool, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatal("İkinci test havuzu açılamadı.")
	}
	t.Cleanup(func() { _ = secondPool.Close() })

	now := date.Now(c.Context()).UTC().Truncate(time.Second)
	var eventID int64
	if err := firstPool.SelectOneInto(ctx, &eventID, `INSERT INTO events
		(slug, name, event_year, status, visibility, application_opens_at, application_closes_at, training_starts_at,
		 training_ends_at, jam_starts_at, submission_closes_at, results_publish_at, created_at)
		VALUES (?, 'Depolama yarışı', 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		schema, now.Add(-6*time.Hour), now.Add(-5*time.Hour), now.Add(-4*time.Hour), now.Add(-3*time.Hour),
		now.Add(-2*time.Hour), now.Add(-time.Hour), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, err := firstPool.Exec(ctx, `INSERT INTO event_settings (event_id, setting_key, value, updated_at)
		VALUES (?, 'depolama_kotasi_mb', '{"etkinlik":1,"takim":1,"kisi":1}'::jsonb, ?)`, eventID, now); err != nil {
		t.Fatal(err)
	}

	const insertFileSQL = `INSERT INTO files
		(event_id, quota_scope, storage_key, visibility, mime_type, size_bytes, expanded_bytes, sha256, created_at)
		VALUES (?, 'etkinlik', ?, 'private', 'application/pdf', ?, 0, ?, ?)`
	sum1 := sha256.Sum256([]byte("dosya-1"))
	sum2 := sha256.Sum256([]byte("dosya-2"))
	const sizeBytes = int64(700 * 1024)

	first, err := firstPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = first.Rollback(ctx) }()
	second, err := secondPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Rollback(ctx) }()

	var firstPID, secondPID int
	if err := first.SelectOneInto(ctx, &firstPID, "SELECT pg_backend_pid()"); err != nil {
		t.Fatal(err)
	}
	if err := second.SelectOneInto(ctx, &secondPID, "SELECT pg_backend_pid()"); err != nil {
		t.Fatal(err)
	}

	if _, err := first.Exec(ctx, insertFileSQL, eventID, "es-zamanli/1.pdf", sizeBytes, sum1[:], now); err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)
	go func() {
		_, err := second.Exec(ctx, insertFileSQL, eventID, "es-zamanli/2.pdf", sizeBytes, sum2[:], now)
		if err == nil {
			err = second.Commit(ctx)
		}
		result <- err
	}()

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		if err := firstPool.SelectOneInto(ctx, &blocked, "SELECT ?::integer = ANY(pg_blocking_pids(?::integer))", firstPID, secondPID); err != nil {
			t.Fatal(err)
		}
		if blocked {
			break
		}
		select {
		case err := <-result:
			t.Fatalf("İkinci yükleme ilk işlemin kota kilidini beklemedi: %v", err)
		case <-ctx.Done():
			t.Fatal("İkinci yüklemenin kota kilidini beklediği gözlenemedi.")
		case <-ticker.C:
		}
	}

	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" || pgErr.ConstraintName != "files_event_quota" {
			t.Fatalf("İkinci yükleme files_event_quota (23514) ile reddedilmeliydi: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("İkinci yüklemenin sonucu alınamadı.")
	}

	var count int
	if err := firstPool.SelectOneInto(ctx, &count, "SELECT count(*) FROM files WHERE event_id = ?", eventID); err != nil || count != 1 {
		t.Fatalf("Yalnız bir dosya bekleniyordu, sayı %d, hata %v", count, err)
	}
}
