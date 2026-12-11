package feature_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/services"
	"app/tests"
)

func TestAktifBasvuruTekildir(t *testing.T) {
	// NEDEN: Tekillik PostgreSQL'de uygulanmalı ve iptal edilen kayıt yeni başvuruyu engellememeli.
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	jam := db.Values{"user_id": user.ID, "etkinlik_kodu": "bahar"}
	if err := db.Table("deneme_basvurular").Insert(ctx, jam); err != nil {
		t.Fatal(err)
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return db.Table("deneme_basvurular").Insert(ctx, jam)
	})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("unique ihlali bekleniyordu, alınan hata: %v", err)
	}

	if err := db.Table("deneme_basvurular").Insert(ctx, db.Values{
		"user_id": user.ID, "etkinlik_kodu": "yaz",
	}); err != nil {
		t.Fatalf("farklı etkinliğe başvuru eklenemedi: %v", err)
	}
	if _, err := db.Table("deneme_basvurular").WhereEq("user_id", user.ID).
		WhereEq("etkinlik_kodu", "bahar").Update(ctx, db.Values{"iptal_at": date.Now(ctx)}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("deneme_basvurular").Insert(ctx, jam); err != nil {
		t.Fatalf("iptalden sonra başvuru eklenemedi: %v", err)
	}
	client.AssertDatabaseCount("deneme_basvurular", 3)
}

func TestSonKontenjanSatirKilidiyleBirKezAyrilir(t *testing.T) {
	// NEDEN: Son yer yalnızca bir kez ayrılmalı ve servis gerçekten satır kilidi istemeli.
	var sorgular []string
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(_ context.Context, query db.ExecutedQuery) {
			sorgular = append(sorgular, strings.ToLower(query.SQL))
		}
	}))
	ctx := client.Context()
	if err := db.Table("deneme_kontenjanlar").Insert(ctx, db.Values{"etkinlik_kodu": "bahar", "kalan": 1}); err != nil {
		t.Fatal(err)
	}
	sorgular = nil
	if err := services.DenemeKontenjanAyir(ctx, "bahar"); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(sorgular, func(sql string) bool {
		return strings.HasPrefix(sql, "select ") && strings.Contains(sql, `from "deneme_kontenjanlar"`) && strings.Contains(sql, "for update")
	}) {
		t.Fatalf("SELECT ... FOR UPDATE çalışmadı: %v", sorgular)
	}
	if err := services.DenemeKontenjanAyir(ctx, "bahar"); !errors.Is(err, services.ErrKontenjanDolu) {
		t.Fatalf("kontenjan dolu hatası bekleniyordu, alınan hata: %v", err)
	}
	client.AssertDatabaseHas("deneme_kontenjanlar", db.Values{"etkinlik_kodu": "bahar", "kalan": 0})
}
