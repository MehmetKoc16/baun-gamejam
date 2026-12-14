package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/models"
	"app/services"
	"app/tests"
)

func TestEszamanliMedyaBildirimiVeKaldirmaKilitlenmez(t *testing.T) {
	c := tests.New(t)
	ctx, cancel := context.WithTimeout(c.Context(), 20*time.Second)
	defer cancel()
	cfg := config.From(ctx)
	testURL := cfg.Database.URL
	if conn := cfg.Database.Connections[cfg.Database.Default]; conn.URL != "" {
		testURL = conn.URL
	}
	address, err := url.Parse(testURL)
	if err != nil || address.Host == "" || address.Path == "" {
		t.Fatal("Test veritabanı adresi kullanılamadı")
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	schema := "medya_yaris_" + hex.EncodeToString(nonce[:])
	locked, release := make(chan struct{}), make(chan struct{})
	open := func(name string, listener func(context.Context, db.ExecutedQuery)) *db.DB {
		t.Helper()
		params := address.Query()
		params.Set("search_path", schema)
		params.Set("application_name", schema+name)
		address.RawQuery = params.Encode()
		pool, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2, Listener: listener}, postgres.Driver)
		if err != nil {
			t.Fatal("Bağımsız test havuzu açılamadı")
		}
		t.Cleanup(func() { _ = pool.Close() })
		return pool
	}
	reporter := open("_reporter", func(ctx context.Context, query db.ExecutedQuery) {
		if strings.Contains(query.SQL, "SELECT id FROM media_posts WHERE event_id") && strings.Contains(query.SQL, "FOR SHARE") {
			close(locked)
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
	})
	if _, err := reporter.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := reporter.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err := (db.Migrator{DB: reporter, Migrations: migrations.All}).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	moderator := open("_moderator", nil)
	dbctx := reporter.Context(ctx)
	now := date.Now(ctx)
	addUser := func(name string) models.User {
		t.Helper()
		user, err := db.SelectOne[models.User](dbctx, `INSERT INTO users (name,email,password,is_active,created_at,updated_at)
   VALUES (?,?,'x',true,?,?) RETURNING id, name, is_active`, name, name+"@ornek.edu.tr", now, now)
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	participant, organizer := addUser("katilimci"), addUser("organizator")
	eventID, err := db.SelectOne[int64](dbctx, `INSERT INTO events (slug,name,event_year,status,visibility,application_opens_at,application_closes_at,
  training_starts_at,training_ends_at,jam_starts_at,submission_closes_at,results_publish_at,created_at)
  VALUES (?, 'Medya yarışı', 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		schema, now.Add(-7*time.Hour), now.Add(-6*time.Hour), now.Add(-5*time.Hour), now.Add(-4*time.Hour),
		now.Add(-3*time.Hour), now.Add(-2*time.Hour), now.Add(time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(dbctx, `INSERT INTO event_memberships (event_id,user_id,role,public_name,granted_at)
  VALUES (?,?,'participant','Katılımcı',?),(?,?,'organizer','Organizatör',?)`, eventID, participant.ID, now, eventID, organizer.ID, now); err != nil {
		t.Fatal(err)
	}
	postID, err := db.SelectOne[int64](dbctx, `INSERT INTO media_posts (event_id,author_user_id,kind,link_url,visibility,status,moderated_at,created_at)
  VALUES (?,?,'link','https://example.org','public','approved',?,?) RETURNING id`, eventID, participant.ID, now, now)
	if err != nil {
		t.Fatal(err)
	}

	results := make(chan error, 2)
	go func() {
		results <- (services.Sosyal{}).ReportPost(auth.WithUser(dbctx, &participant), schema, postID, "İncelensin", services.IstekBilgisi{})
	}()
	select {
	case <-locked:
	case err := <-results:
		t.Fatalf("İçerik bildirimi gönderi kilidine ulaşmadı: %v", err)
	case <-ctx.Done():
		t.Fatal("Bildirim gönderiyi kilitlemedi")
	}
	go func() {
		results <- (services.Sosyal{}).Moderate(auth.WithUser(moderator.Context(ctx), &organizer), eventID, postID, "kaldir", "Kaldırma gerekçesi", services.IstekBilgisi{})
	}()
	for {
		waiting, err := db.SelectOne[bool](dbctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
   WHERE application_name = ? AND wait_event_type = 'Lock')`, schema+"_moderator")
		if err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case err := <-results:
			t.Fatalf("Moderasyon kilit beklemeden tamamlandı: %v", err)
		case <-ctx.Done():
			t.Fatal("Moderasyon kilit beklemesine ulaşmadı")
		case <-time.After(10 * time.Millisecond):
		}
	}
	close(release)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	resolved, err := db.SelectOne[bool](dbctx, `SELECT p.status = 'removed' AND r.resolution = 'kaldirildi'
  FROM media_posts p JOIN media_reports r ON r.post_id = p.id WHERE p.id = ?`, postID)
	if err != nil || !resolved {
		t.Fatalf("Bildirim ve moderasyon sonucu geçersiz: %v", err)
	}
}
