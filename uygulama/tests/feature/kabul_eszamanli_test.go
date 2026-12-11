package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/tests"
)

func TestKabul02SonKontenjanIcinIkiEsZamanliOnayKotayiAsmaz(t *testing.T) {
	// NEDEN: Kabul 02 — iki ayrı PostgreSQL oturumu son 1 kişilik kontenjan için aynı anda iki bekleyen daveti onaylamaya çalıştığında
	// tam biri başarılı olmalı, diğeri trigger'dan 23514 almalı ve accepted_count=1 kalmalıdır.
	c := tests.New(t)
	cfg := config.From(c.Context())
	testURL := cfg.Database.URL
	if cfg.Database.Default != "" {
		if connCfg, ok := cfg.Database.Connections[cfg.Database.Default]; ok && connCfg.URL != "" {
			testURL = connCfg.URL
		}
	}
	if testURL == "" {
		t.Fatal("test veritabanı URL'si bulunamadı")
	}

	pool1, err := db.Open(db.Config{URL: testURL, MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatalf("1. bağlantı havuzu açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = pool1.Close() })

	pool2, err := db.Open(db.Config{URL: testURL, MaxConnections: 2}, postgres.Driver)
	if err != nil {
		t.Fatalf("2. bağlantı havuzu açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = pool2.Close() })

	var randBytes [6]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		t.Fatal(err)
	}
	suffix := hex.EncodeToString(randBytes[:])
	ctx := context.Background()
	now := date.Now(c.Context()).UTC()

	var (
		orgID, user1ID, user2ID int64
		student1ID, student2ID  int64
		eventID, formVerID      int64
		app1ID, app2ID          int64
		dec1ID, dec2ID          int64
		inv1ID, inv2ID          int64
	)

	// Kalıcı (COMMIT edilen) kurulum verisini 1. havuzda oluştur ki iki ayrı oturum görebilsin.
	setupTx, err := pool1.Begin(ctx)
	if err != nil {
		t.Fatalf("kurulum transaction başlatılamadı: %v", err)
	}
	setupOK := false
	defer func() {
		if !setupOK {
			_ = setupTx.Rollback(ctx)
		}
	}()

	if err := setupTx.SelectOneInto(ctx, &orgID, `INSERT INTO users
		(name, email, password, is_system_admin, is_active, created_at, updated_at)
		VALUES (?, ?, 'x', false, true, ?, ?) RETURNING id`,
		"Kabul02 Org", "kabul02-org-"+suffix+"@ornek.edu.tr", now, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &user1ID, `INSERT INTO users
		(name, email, password, is_system_admin, is_active, created_at, updated_at)
		VALUES (?, ?, 'x', false, true, ?, ?) RETURNING id`,
		"Kabul02 Aday 1", "kabul02-u1-"+suffix+"@ogr.ornek.edu.tr", now, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &user2ID, `INSERT INTO users
		(name, email, password, is_system_admin, is_active, created_at, updated_at)
		VALUES (?, ?, 'x', false, true, ?, ?) RETURNING id`,
		"Kabul02 Aday 2", "kabul02-u2-"+suffix+"@ogr.ornek.edu.tr", now, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &eventID, `INSERT INTO events
		(slug, name, event_year, status, visibility,
		 application_opens_at, application_closes_at, training_starts_at, training_ends_at,
		 jam_starts_at, submission_closes_at, results_publish_at, created_at)
		VALUES (?, ?, 2027, 'published', 'public', ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		"kabul02-"+suffix, "Kabul 02 Eş Zamanlılık",
		now.Add(-48*time.Hour), now.Add(-24*time.Hour),
		now.Add(24*time.Hour), now.Add(48*time.Hour),
		now.Add(72*time.Hour), now.Add(96*time.Hour), now.Add(120*time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, `INSERT INTO event_quotas (event_id, category, capacity, accepted_count)
		VALUES (?, 'programci', 1, 0)`, eventID); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &formVerID, `INSERT INTO application_form_versions
		(event_id, version_no, created_at) VALUES (?, 1, ?) RETURNING id`, eventID, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &student1ID, `INSERT INTO students
		(user_id, student_number, university_email, email_verified_at)
		VALUES (?, ?, ?, ?) RETURNING id`,
		user1ID, "K02A-"+suffix, "kabul02-u1-"+suffix+"@ogr.ornek.edu.tr", now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &student2ID, `INSERT INTO students
		(user_id, student_number, university_email, email_verified_at)
		VALUES (?, ?, ?, ?) RETURNING id`,
		user2ID, "K02B-"+suffix, "kabul02-u2-"+suffix+"@ogr.ornek.edu.tr", now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &app1ID, `INSERT INTO applications
		(event_id, student_id, form_version_id, category, status, created_at, updated_at, submitted_at)
		VALUES (?, ?, ?, 'programci', 'submitted', ?, ?, ?) RETURNING id`,
		eventID, student1ID, formVerID, now, now, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &app2ID, `INSERT INTO applications
		(event_id, student_id, form_version_id, category, status, created_at, updated_at, submitted_at)
		VALUES (?, ?, ?, 'programci', 'submitted', ?, ?, ?) RETURNING id`,
		eventID, student2ID, formVerID, now, now, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &dec1ID, `INSERT INTO selection_decisions
		(event_id, application_id, organizer_user_id, outcome, reason, decided_at)
		VALUES (?, ?, ?, 'selected', 'Kabul 02 test 1', ?) RETURNING id`,
		eventID, app1ID, orgID, now); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &dec2ID, `INSERT INTO selection_decisions
		(event_id, application_id, organizer_user_id, outcome, reason, decided_at)
		VALUES (?, ?, ?, 'selected', 'Kabul 02 test 2', ?) RETURNING id`,
		eventID, app2ID, orgID, now); err != nil {
		t.Fatal(err)
	}
	expiresAt := now.Add(72 * time.Hour)
	if err := setupTx.SelectOneInto(ctx, &inv1ID, `INSERT INTO invitations
		(event_id, application_id, user_id, category, decision_id, decision_outcome, status, created_at, expires_at)
		VALUES (?, ?, ?, 'programci', ?, 'selected', 'pending', ?, ?) RETURNING id`,
		eventID, app1ID, user1ID, dec1ID, now, expiresAt); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.SelectOneInto(ctx, &inv2ID, `INSERT INTO invitations
		(event_id, application_id, user_id, category, decision_id, decision_outcome, status, created_at, expires_at)
		VALUES (?, ?, ?, 'programci', ?, 'selected', 'pending', ?, ?) RETURNING id`,
		eventID, app2ID, user2ID, dec2ID, now, expiresAt); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.Commit(ctx); err != nil {
		t.Fatalf("kurulum commit edilemedi: %v", err)
	}
	setupOK = true

	// Test sonunda yalnız bu testin kurulum satırlarını temizle (diğer testlerin boş tablo kontrollerini etkilemesin).
	t.Cleanup(func() {
		cleanTx, err := pool1.Begin(context.Background())
		if err != nil {
			t.Errorf("temizlik transaction başlatılamadı: %v", err)
			return
		}
		defer func() { _ = cleanTx.Rollback(context.Background()) }()
		stmts := []struct {
			sql  string
			args []any
		}{
			{`ALTER TABLE invitations DISABLE TRIGGER invitations_status_guard`, nil},
			{`ALTER TABLE selection_decisions DISABLE TRIGGER selection_decisions_append_only`, nil},
			{`ALTER TABLE application_form_versions DISABLE TRIGGER application_form_versions_append_only`, nil},
			{`DELETE FROM invitations WHERE event_id = ?`, []any{eventID}},
			{`DELETE FROM selection_decisions WHERE event_id = ?`, []any{eventID}},
			{`DELETE FROM applications WHERE event_id = ?`, []any{eventID}},
			{`DELETE FROM application_form_versions WHERE event_id = ?`, []any{eventID}},
			{`DELETE FROM event_quotas WHERE event_id = ?`, []any{eventID}},
			{`DELETE FROM events WHERE id = ?`, []any{eventID}},
			{`DELETE FROM students WHERE id IN (?, ?)`, []any{student1ID, student2ID}},
			{`DELETE FROM users WHERE id IN (?, ?, ?)`, []any{orgID, user1ID, user2ID}},
			{`ALTER TABLE invitations ENABLE TRIGGER invitations_status_guard`, nil},
			{`ALTER TABLE selection_decisions ENABLE TRIGGER selection_decisions_append_only`, nil},
			{`ALTER TABLE application_form_versions ENABLE TRIGGER application_form_versions_append_only`, nil},
		}
		for _, s := range stmts {
			if _, err := cleanTx.Exec(context.Background(), s.sql, s.args...); err != nil {
				t.Errorf("temizlik SQL hatası (%s): %v", s.sql, err)
				return
			}
		}
		if err := cleanTx.Commit(context.Background()); err != nil {
			t.Errorf("temizlik commit hatası: %v", err)
		}
	})

	// İki goroutine, iki ayrı DB oturumunda aynı anda son 1 kişilik kontenjanı onaylamaya çalışır.
	tx1Locked := make(chan struct{})
	tx2Started := make(chan struct{})
	var (
		wg   sync.WaitGroup
		err1 error
		err2 error
	)
	respondedAt := now.Add(time.Minute)

	wg.Add(2)
	go func() {
		defer wg.Done()
		tx1, err := pool1.Begin(ctx)
		if err != nil {
			err1 = err
			close(tx1Locked)
			return
		}
		if _, err := tx1.Exec(ctx, `UPDATE invitations SET status = 'confirmed', responded_at = ? WHERE id = ?`, respondedAt, inv1ID); err != nil {
			err1 = err
			_ = tx1.Rollback(ctx)
			close(tx1Locked)
			return
		}
		// 1. oturum event_quotas satır kilidini tutuyor; 2. oturumun denemesini tetikle.
		close(tx1Locked)
		<-tx2Started
		// 2. oturumun PostgreSQL'de satır kilidi kuyruğuna girmesi için kısa bekleme.
		time.Sleep(100 * time.Millisecond)
		err1 = tx1.Commit(ctx)
	}()

	go func() {
		defer wg.Done()
		<-tx1Locked
		tx2, err := pool2.Begin(ctx)
		if err != nil {
			err2 = err
			close(tx2Started)
			return
		}
		close(tx2Started)
		_, err = tx2.Exec(ctx, `UPDATE invitations SET status = 'confirmed', responded_at = ? WHERE id = ?`, respondedAt, inv2ID)
		if err != nil {
			err2 = err
			_ = tx2.Rollback(ctx)
			return
		}
		err2 = tx2.Commit(ctx)
	}()

	wg.Wait()

	if err1 != nil {
		t.Fatalf("1. oturum onaylayamadı: %v", err1)
	}
	if err2 == nil {
		t.Fatal("2. oturum son kontenjan doluyken 23514 hatası almalıydı, ancak başarılı oldu")
	}
	var stateErr interface{ SQLState() string }
	if errors.As(err2, &stateErr) {
		if stateErr.SQLState() != "23514" {
			t.Fatalf("2. oturum beklenen SQLSTATE 23514, gelen %s (%v)", stateErr.SQLState(), err2)
		}
	} else if db.FailureOf(err2) != db.CheckViolation {
		t.Fatalf("2. oturum beklenen CheckViolation (23514), gelen: %v", err2)
	}

	var acceptedCount int32
	if err := pool1.SelectOneInto(ctx, &acceptedCount, `SELECT accepted_count FROM event_quotas WHERE event_id = ? AND category = 'programci'`, eventID); err != nil {
		t.Fatal(err)
	}
	if acceptedCount != 1 {
		t.Fatalf("accepted_count beklenen 1, gelen %d", acceptedCount)
	}
	var status1, status2 string
	if err := pool1.SelectOneInto(ctx, &status1, `SELECT status FROM invitations WHERE id = ?`, inv1ID); err != nil {
		t.Fatal(err)
	}
	if err := pool1.SelectOneInto(ctx, &status2, `SELECT status FROM invitations WHERE id = ?`, inv2ID); err != nil {
		t.Fatal(err)
	}
	if status1 != "confirmed" || status2 != "pending" {
		t.Fatalf("beklenen inv1=confirmed inv2=pending, gelen inv1=%s inv2=%s", status1, status2)
	}
}
