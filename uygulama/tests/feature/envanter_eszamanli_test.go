package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/tests"
)

func TestEnvanterEsZamanliIkiZimmettenYalnizBiriSonStoguAlir(t *testing.T) {
	// NEDEN: Depoda tek adet kalmışken iki bağımsız PostgreSQL oturumu aynı anda zimmet yazarsa yalnız biri
	// başarılı olmalı; stok satırındaki tek UPDATE ve CHECK kısıtı miktarın eksiye düşmesini engeller.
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
	schema := "envanter_" + hex.EncodeToString(nonce[:])
	query := address.Query()
	query.Set("search_path", schema)
	address.RawQuery = query.Encode()
	pool1, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatal("Birinci test havuzu açılamadı.")
	}
	t.Cleanup(func() { _ = pool1.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := pool1.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool1.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("Yarış için oluşturulan şema kaldırılamadı: %v", err)
		}
	})
	if _, err := (db.Migrator{DB: pool1, Migrations: migrations.All}).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	pool2, err := db.Open(db.Config{URL: address.String(), MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatal("İkinci test havuzu açılamadı.")
	}
	t.Cleanup(func() { _ = pool2.Close() })

	now := date.Now(c.Context()).UTC().Truncate(time.Second)
	setup, err := pool1.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = setup.Rollback(ctx) }()
	var org, event, item int64
	var members [2]int64
	if err := setup.SelectOneInto(ctx, &org, `INSERT INTO users
		(name,email,password,is_system_admin,is_active,created_at,updated_at)
		VALUES ('Envanter', ?, 'x', false, true, ?, ?) RETURNING id`, schema+"@ornek.edu.tr", now, now); err != nil {
		t.Fatal(err)
	}
	if err := setup.SelectOneInto(ctx, &event, `INSERT INTO events
		(slug,name,event_year,status,visibility,application_opens_at,application_closes_at,training_starts_at,
		 training_ends_at,jam_starts_at,submission_closes_at,results_publish_at,created_at)
		VALUES (?, 'Envanter yarışı', 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		schema, now.Add(-6*time.Hour), now.Add(-5*time.Hour), now.Add(-4*time.Hour), now.Add(-3*time.Hour),
		now.Add(-2*time.Hour), now.Add(-time.Hour), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	for i := range members {
		if err := setup.SelectOneInto(ctx, &members[i], `INSERT INTO users
			(name,email,password,is_system_admin,is_active,created_at,updated_at)
			VALUES ('Katılımcı', ?, 'x', false, true, ?, ?) RETURNING id`, schema+"-"+string(rune('a'+i))+"@ornek.edu.tr", now, now); err != nil {
			t.Fatal(err)
		}
		if _, err := setup.Exec(ctx, `INSERT INTO event_memberships (event_id,user_id,public_name,role,granted_at)
			VALUES (?, ?, 'Katılımcı', 'participant', ?)`, event, members[i], now); err != nil {
			t.Fatal(err)
		}
	}
	if err := setup.SelectOneInto(ctx, &item, `INSERT INTO inventory_items (event_id,name,unit,created_by,created_at)
		VALUES (?, 'Son VR gözlüğü', 'adet', ?, ?) RETURNING id`, event, org, now); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.Exec(ctx, `INSERT INTO inventory_movements (event_id,item_id,kind,quantity,reason,actor_user_id,occurred_at)
		VALUES (?, ?, 'stok_giris', 1, 'İlk stok', ?, ?)`, event, item, org, now); err != nil {
		t.Fatal(err)
	}
	if err := setup.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	firstInserted := make(chan struct{})
	secondStarted := make(chan struct{})
	result := make(chan error, 2)
	assign := func(pool *db.DB, member int64, before, after func()) {
		if before != nil {
			before()
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			result <- err
			if after != nil {
				after()
			}
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		_, err = tx.Exec(ctx, `INSERT INTO inventory_assignments (event_id,item_id,quantity,assignee_user_id,assigned_by,assigned_at)
			VALUES (?, ?, 1, ?, ?, ?)`, event, item, member, org, now)
		if after != nil {
			after()
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		result <- err
	}
	go assign(pool1, members[0], nil, func() {
		close(firstInserted)
		<-secondStarted
		time.Sleep(150 * time.Millisecond)
	})
	go assign(pool2, members[1], func() {
		<-firstInserted
		close(secondStarted)
	}, nil)
	var winners, rejected int
	for range 2 {
		switch err := <-result; {
		case err == nil:
			winners++
		case strings.Contains(err.Error(), "23514"):
			rejected++
		default:
			t.Fatalf("Beklenmeyen zimmet sonucu: %v", err)
		}
	}
	var available, assignments, movements int
	if err := pool2.SelectOneInto(ctx, &available, `SELECT available_quantity FROM inventory_items WHERE id = ?`, item); err != nil {
		t.Fatal(err)
	}
	if err := pool2.SelectOneInto(ctx, &assignments, `SELECT count(*) FROM inventory_assignments WHERE item_id = ?`, item); err != nil {
		t.Fatal(err)
	}
	if err := pool2.SelectOneInto(ctx, &movements, `SELECT count(*) FROM inventory_movements WHERE item_id = ? AND kind = 'zimmet'`, item); err != nil {
		t.Fatal(err)
	}
	if winners != 1 || rejected != 1 || available != 0 || assignments != 1 || movements != 1 {
		t.Fatalf("Kazanan %d, reddedilen %d, depoda %d, zimmet %d, hareket %d; 1/1/0/1/1 bekleniyor.",
			winners, rejected, available, assignments, movements)
	}
}
