package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
	"app/tests"
)

func TestKabul24JamEsZamanliIkiHalkOyundanBiriKaydedilir(t *testing.T) {
	// NEDEN: İki bağımsız PostgreSQL oturumunda aynı seçmenin farklı oyunlar için yarışan isteklerinden tam biri yazılmalı.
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
	schema := "kabul24_" + hex.EncodeToString(nonce[:])
	// Ayrı şema normal migrasyonları ve gerçek tetikleyicileri kullanır. Şemanın kaldırılması,
	// append-only satırları silme veya bir tetikleyiciyi kapatma gerektirmez.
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
	var voter, event int64
	if err := setup.SelectOneInto(ctx, &voter, `INSERT INTO users
		(name,email,password,is_system_admin,is_active,created_at,updated_at)
		VALUES ('Kabul 24', ?, 'x', false, true, ?, ?) RETURNING id`, schema+"@ornek.edu.tr", now, now); err != nil {
		t.Fatal(err)
	}
	if err := setup.SelectOneInto(ctx, &event, `INSERT INTO events
		(slug,name,event_year,status,visibility,application_opens_at,application_closes_at,training_starts_at,
		 training_ends_at,jam_starts_at,submission_closes_at,results_publish_at,created_at)
		VALUES (?, 'Kabul 24', 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		schema, now.Add(-6*time.Hour), now.Add(-5*time.Hour), now.Add(-4*time.Hour), now.Add(-3*time.Hour),
		now.Add(-2*time.Hour), now.Add(-time.Hour), now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.Exec(ctx, `INSERT INTO event_memberships (event_id,user_id,public_name,role,granted_at)
		VALUES (?, ?, 'Seçmen', 'visitor', ?)`, event, voter, now); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.Exec(ctx, `INSERT INTO event_settings (event_id,setting_key,value,updated_at)
		VALUES (?, 'halk_oyu_penceresi', jsonb_build_object('baslangic', ?::timestamptz, 'bitis', ?::timestamptz), ?)`,
		event, now.Add(-time.Minute), now.Add(time.Minute), now); err != nil {
		t.Fatal(err)
	}
	var games [2]int64
	for i, slug := range []string{"ilk-yayin", "ikinci-yayin"} {
		if err := setup.SelectOneInto(ctx, &games[i], `WITH team AS (
			INSERT INTO teams (event_id,slug,name) VALUES (?, ?, ?) RETURNING id
		) INSERT INTO games (event_id,team_id,slug,status,published_at)
		SELECT ?, id, ?, 'published', ? FROM team RETURNING id`,
			event, slug, slug, event, slug, now); err != nil {
			t.Fatal(err)
		}
		if _, err := setup.Exec(ctx, `INSERT INTO game_versions (event_id,game_id,version_no,title)
			VALUES (?, ?, 1, ?)`, event, games[i], slug); err != nil {
			t.Fatal(err)
		}
		if _, err := setup.Exec(ctx, `UPDATE game_versions SET submitted_at = ?, submitted_by = ?, is_jury_submission = true
			WHERE event_id = ? AND game_id = ?`, now.Add(-90*time.Minute), voter, event, games[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := setup.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	type voteAttempt struct {
		count int64
		err   error
	}
	firstInserted := make(chan struct{})
	secondStarted := make(chan struct{})
	result := make(chan voteAttempt, 2)
	vote := func(pool *db.DB, game int64, before, after func()) {
		tx, err := pool.Begin(ctx)
		if before != nil {
			before()
		}
		if err != nil {
			result <- voteAttempt{err: err}
			if after != nil {
				after()
			}
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		row, err := tx.Exec(ctx, `INSERT INTO public_votes (event_id, game_id, voter_user_id, created_at)
			VALUES (?, ?, ?, ?) ON CONFLICT (event_id, voter_user_id) DO NOTHING`, event, game, voter, now)
		if after != nil {
			after()
		}
		if err != nil {
			result <- voteAttempt{err: err}
			return
		}
		count, err := row.RowsAffected()
		if err == nil {
			err = tx.Commit(ctx)
		}
		result <- voteAttempt{count: count, err: err}
	}
	go vote(pool1, games[0], nil, func() {
		close(firstInserted)
		<-secondStarted
		time.Sleep(100 * time.Millisecond)
	})
	go vote(pool2, games[1], func() {
		<-firstInserted
		close(secondStarted)
	}, nil)
	var winners, duplicates int
	for range 2 {
		attempt := <-result
		switch {
		case attempt.err == nil && attempt.count == 1:
			winners++
		case (attempt.err == nil && attempt.count == 0) || db.IsUniqueViolation(attempt.err):
			duplicates++
		default:
			t.Fatalf("Beklenmeyen oy sonucu: %d, %v", attempt.count, attempt.err)
		}
	}
	var count int
	if err := pool2.SelectOneInto(ctx, &count, `SELECT count(*) FROM public_votes WHERE event_id = ? AND voter_user_id = ?`, event, voter); err != nil {
		t.Fatal(err)
	}
	if winners != 1 || duplicates != 1 || count != 1 {
		t.Fatalf("Kazanan %d, mükerrer %d, kayıt %d. Her birinin 1 olması bekleniyor.", winners, duplicates, count)
	}
}
