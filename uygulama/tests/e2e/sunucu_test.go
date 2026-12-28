// Package e2e_test uygulamayı izole bir şemada gerçek bir süreç olarak ayağa kaldırır ve
// tarayıcı testlerini ya da yük ölçümünü ona karşı çalıştırır. Yalnız E2E=1 ile çalışır.
package e2e_test

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/tests"
)

func TestUctanUca(t *testing.T) {
	if os.Getenv("E2E") != "1" {
		t.Skip("E2E=1 verilmedi")
	}
	client := os.Getenv("E2E_ISTEMCI")
	if client == "" {
		client = "tarayici"
	}
	if client != "tarayici" && client != "yuk" {
		t.Fatal("E2E_ISTEMCI tarayici ya da yuk olmalı.")
	}
	appDir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	pool, dsn := isolatedSchema(t)
	tmp := t.TempDir()
	base := filepath.Join(tmp, "base")
	copyPublic(t, filepath.Join(appDir, "public"), filepath.Join(base, "public"))
	if err := os.MkdirAll(filepath.Join(base, "storage", "app", "private"), 0o700); err != nil {
		t.Fatal(err)
	}
	out := os.Getenv("E2E_CIKTI")
	if out == "" {
		out = filepath.Join(os.TempDir(), "gamejam-e2e")
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(tmp, "app.exe")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = appDir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("derleme: %v\n%s", err, output)
	}

	port := freePort(t)
	address := "http://127.0.0.1:" + port
	password := randomHex(t, 16)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	redact := strings.NewReplacer(dsn, "<DATABASE_URL>", password, "<DEMO_PAROLA>")
	// .env'in süreç ortamına kopyaladığı değerler alt sürece sızmasın diye ortam sıfırdan kurulur.
	env := append(systemEnv(),
		"APP_ENV=local", "APP_DEBUG=false", "APP_KEY=base64:"+base64.StdEncoding.EncodeToString(key),
		"APP_URL="+address, "APP_BASE_PATH="+base, "SERVER_HOST=127.0.0.1", "SERVER_PORT="+port,
		"DATABASE_URL="+dsn, "DEMO_PAROLA="+password, "MAIL_MAILER=log", "QUEUE_CONNECTION=sync",
		"BROADCAST_CONNECTION=discard", "INERTIA_SSR=false", "OTEL_SDK_DISABLED=true")

	logFile, err := os.Create(filepath.Join(tmp, "sunucu.log"))
	if err != nil {
		t.Fatal(err)
	}
	// Süreçler durdurulduktan sonra günlük, sırları ayıklanarak çıktı klasörüne kopyalanır.
	t.Cleanup(func() {
		_ = logFile.Close()
		data, err := os.ReadFile(logFile.Name())
		if err == nil {
			_ = os.WriteFile(filepath.Join(out, "sunucu-"+client+".log"), []byte(redact.Replace(string(data))), 0o600)
		}
	})
	command := func(args ...string) *exec.Cmd {
		cmd := exec.Command(bin, args...)
		cmd.Dir, cmd.Env = base, env
		return cmd
	}
	for _, args := range [][]string{{"migrate"}, {"db:seed", "ornek_veri"}} {
		if output, err := command(args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", args[0], err, redact.Replace(string(output)))
		}
	}
	fixtures(t, pool, client)

	for _, args := range [][]string{{"serve", "--port", port}, {"queue:work", "kimlik"}} {
		cmd := command(args...)
		cmd.Stdout, cmd.Stderr = logFile, logFile
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		})
	}
	waitReady(t, address)

	var run *exec.Cmd
	if client == "tarayici" {
		run = exec.Command("python", filepath.Join(appDir, "tests", "e2e", "akislar.py"))
	} else {
		run = exec.Command("go", "run", filepath.Join(appDir, "..", "perf", "go", "main.go"))
	}
	run.Dir = tmp
	run.Env = append(systemEnv(), "E2E_ADRES="+address, "DEMO_PAROLA="+password, "E2E_CIKTI="+out,
		"E2E_POSTA="+filepath.Join(base, "storage", "app", "private", "kimlik-postalari"),
		"E2E_AKIS="+os.Getenv("E2E_AKIS"), "PYTHONIOENCODING=utf-8")
	if client == "yuk" {
		run.Env = append(run.Env, loadTargets(t, pool)...)
	}
	output, runErr := run.CombinedOutput()
	_, _ = io.WriteString(os.Stdout, redact.Replace(string(output)))

	if client == "yuk" {
		var votes struct {
			Total  int
			Voters int
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := pool.SelectOneInto(ctx, &votes, `SELECT count(*) AS total, count(DISTINCT voter_user_id) AS voters
			FROM public_votes v JOIN events e ON e.id = v.event_id WHERE e.slug = 'baun-game-jam-2026-bahar'`); err != nil {
			t.Error(err)
		}
		t.Logf("veritabanı: public_votes satırı %d, tekil seçmen %d", votes.Total, votes.Voters)
	}
	if runErr != nil {
		t.Errorf("%s istemcisi başarısız: %v", client, runErr)
	}
}

// loadTargets yük programının HTTP'den okuyamayacağı kimlikleri verir: kamusal bir oyun,
// halk oyuna açılacak oyun ve o oyunun takımında olmayan 20 katılımcı.
func loadTargets(t *testing.T, pool *db.DB) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var target struct {
		Public  string
		VoteID  int64
		Vote    string
		Voters  string
		Version string
		Maximum string
	}
	err := pool.SelectOneInto(ctx, &target, `WITH v AS (
			SELECT g.id, g.slug, g.event_id, g.team_id FROM games g JOIN events e ON e.id = g.event_id
			WHERE e.slug = 'baun-game-jam-2026-bahar' ORDER BY g.id LIMIT 1
		)
		SELECT (SELECT g.slug FROM games g JOIN events e ON e.id = g.event_id
				WHERE e.slug = 'baun-game-jam-2025-kis' AND g.status = 'published' ORDER BY g.id LIMIT 1) AS public,
			v.id AS vote_id, v.slug AS vote,
			(SELECT string_agg(email, ',') FROM (
				SELECT u.email FROM team_members m JOIN users u ON u.id = m.user_id
				WHERE m.event_id = v.event_id AND m.team_id <> v.team_id AND m.left_at IS NULL ORDER BY u.email LIMIT 20) x) AS voters,
			current_setting('server_version') AS version, current_setting('max_connections') AS maximum
		FROM v`)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PostgreSQL %s, max_connections %s", target.Version, target.Maximum)
	return []string{"E2E_OYUN=" + target.Public, "E2E_OY_ID=" + strconv.FormatInt(target.VoteID, 10),
		"E2E_OY_OYUN=" + target.Vote, "E2E_SECMENLER=" + target.Voters}
}

func isolatedSchema(t *testing.T) (*db.DB, string) {
	c := tests.New(t)
	cfg := config.From(c.Context())
	testURL := cfg.Database.URL
	if conn := cfg.Database.Connections[cfg.Database.Default]; conn.URL != "" {
		testURL = conn.URL
	}
	address, err := url.Parse(testURL)
	if err != nil || address.Path == "" || !slices.Contains([]string{"127.0.0.1", "localhost", "::1"}, address.Hostname()) {
		t.Fatal("Yerel test veritabanı adresi bulunamadı.")
	}
	schema := "e2e_" + randomHex(t, 8)
	query := address.Query()
	query.Set("search_path", schema)
	address.RawQuery = query.Encode()
	pool, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatal("Test havuzu açılamadı.")
	}
	t.Cleanup(func() { _ = pool.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal("Test şeması açılamadı.")
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 30*time.Second)
		defer stop()
		if _, err := pool.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("%s şeması kaldırılamadı: %v", schema, err)
			return
		}
		t.Logf("%s şeması kaldırıldı", schema)
	})
	return pool, address.String()
}

// fixtures demo verisinde bulunmayan iki durumu kurar: şu an süren bir eğitim (QR ekranı
// yalnız eğitim saatinde açılır) ve sayfalama ile yük için yeterli sayıda başvuru.
func fixtures(t *testing.T, pool *db.DB, client string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	count := 30
	if client == "yuk" {
		count = 100
	}
	for _, query := range []string{
		`UPDATE trainings SET starts_at = now() - interval '1 hour', ends_at = now() + interval '3 hours', status = 'scheduled'
			WHERE title = 'Oyun Tasarımı ve Ses Atmosferi'`,
		`WITH s AS (
			INSERT INTO students (student_number, university_email, email_verified_at)
			SELECT 'Y' || lpad(i::text, 6, '0'), 'ek' || i || '@ornek.edu.tr', now() FROM generate_series(1, ` + strconv.Itoa(count) + `) i
			RETURNING id, student_number, university_email
		), f AS (
			INSERT INTO files (event_id, owner_student_id, quota_scope, storage_key, visibility, mime_type, size_bytes, sha256)
			SELECT e.id, s.id, 'kisi', 'transcripts/fixture/' || s.id || '.pdf', 'private', 'application/pdf', 100, sha256(s.university_email::bytea)
			FROM s, events e WHERE e.slug = 'baun-game-jam-2026-guz'
			RETURNING id, event_id, owner_student_id
		), a AS (
			INSERT INTO applications (event_id, student_id, form_version_id, category, status, submitted_at)
			SELECT f.event_id, f.owner_student_id,
				(SELECT max(v.id) FROM application_form_versions v WHERE v.event_id = f.event_id), 'programci', 'submitted', now()
			FROM f
			RETURNING id, event_id, student_id
		)
		INSERT INTO application_private_details (event_id, application_id, full_name, phone, university_email, student_number,
			faculty_id, department_id, faculty_name, department_name, class_year, grade_average, transcript_file_id, transcript_size_bytes)
		SELECT a.event_id, a.id, 'Ek Aday ' || s.student_number, '5550000000', s.university_email, s.student_number,
			d.faculty_id, d.department_id, d.faculty_name, d.department_name, 1 + (a.id % 4), 3.00, f.id, 100
		FROM a JOIN s ON s.id = a.student_id JOIN f ON f.owner_student_id = a.student_id
		CROSS JOIN (SELECT faculty_id, department_id, faculty_name, department_name FROM application_private_details LIMIT 1) d`,
	} {
		result, err := pool.Exec(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			t.Fatalf("hazırlık verisi yazılmadı: %v", err)
		}
	}
}

func copyPublic(t *testing.T, from, to string) {
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		// hot dosyası uygulamayı Vite geliştirme sunucusuna yönlendirir; derlenmiş çıktı sınanmalı.
		if rel == "hot" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func systemEnv() []string {
	keep := []string{"PATH", "PATHEXT", "SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "COMSPEC", "TEMP", "TMP", "USERPROFILE",
		"HOMEDRIVE", "HOMEPATH", "HOME", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA", "PROGRAMFILES", "PROGRAMFILES(X86)",
		"NUMBER_OF_PROCESSORS", "GOPATH", "GOCACHE", "GOMODCACHE", "GOROOT"}
	var env []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if slices.Contains(keep, strings.ToUpper(name)) {
			env = append(env, entry)
		}
	}
	return env
}

func randomHex(t *testing.T, n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func freePort(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func waitReady(t *testing.T, address string) {
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		response, err := http.Get(address + "/up")
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return
			}
		}
	}
	t.Fatal("Sunucu 30 saniyede hazır olmadı.")
}
