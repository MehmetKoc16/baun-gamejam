package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/tests"
)

func TestLojistikEsZamanliTahsislerdenYalnizBiriKaydolur(t *testing.T) {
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
	schema := "lojistik_" + hex.EncodeToString(nonce[:])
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
			t.Errorf("Lojistik test şeması kaldırılamadı: %v", err)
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
	var eventID, workspaceID int64
	var teams [2]int64
	if err := firstPool.SelectOneInto(ctx, &eventID, `INSERT INTO events
		(slug, name, event_year, status, visibility, application_opens_at, application_closes_at, training_starts_at,
		 training_ends_at, jam_starts_at, submission_closes_at, results_publish_at, created_at)
		VALUES (?, 'Lojistik yarışı', 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		schema, now.Add(-6*time.Hour), now.Add(-5*time.Hour), now.Add(-4*time.Hour), now.Add(-3*time.Hour),
		now.Add(-2*time.Hour), now.Add(-time.Hour), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if err := firstPool.SelectOneInto(ctx, &workspaceID, `INSERT INTO event_workspaces (event_id, name, capacity)
		VALUES (?, 'Tek alan', 4) RETURNING id`, eventID); err != nil {
		t.Fatal(err)
	}
	for i := range teams {
		name := fmt.Sprintf("takim-%d", i)
		if err := firstPool.SelectOneInto(ctx, &teams[i], `INSERT INTO teams (event_id, slug, name)
			VALUES (?, ?, ?) RETURNING id`, eventID, name, name); err != nil {
			t.Fatal(err)
		}
	}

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
	if _, err := first.Exec(ctx, lojistikTahsisSQL, eventID, workspaceID, teams[0], now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := second.Exec(ctx, lojistikTahsisSQL, eventID, workspaceID, teams[1], now, now.Add(time.Hour))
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
			t.Fatalf("İkinci tahsis ilk işlemin kilidini beklemedi: %v", err)
		case <-ctx.Done():
			t.Fatal("İkinci işlemin etkinlik kilidini beklediği gözlenemedi.")
		case <-ticker.C:
		}
	}
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != "workspace_allocations_workspace_overlap" {
			t.Fatalf("İkinci tahsis alan çakışmasıyla reddedilmeliydi: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("İkinci işlemin sonucu alınamadı.")
	}
	var count int
	if err := firstPool.SelectOneInto(ctx, &count, "SELECT count(*) FROM workspace_allocations WHERE event_id = ?", eventID); err != nil || count != 1 {
		t.Fatalf("Bir tahsis bekleniyordu, sayı %d, hata %v", count, err)
	}
}
