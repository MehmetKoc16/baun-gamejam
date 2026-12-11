package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createDenemeBasvurular(ctx context.Context) error {
	if err := schema.Create(ctx, "deneme_basvurular", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("etkinlik_kodu")
		table.Timestamps()
	}); err != nil {
		return err
	}
	// Timestamp() PostgreSQL'de saat dilimsiz bir sütun oluşturur.
	if _, err := db.Exec(ctx, `ALTER TABLE deneme_basvurular ADD COLUMN iptal_at timestamptz NULL`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX deneme_basvurular_aktif_unique
		ON deneme_basvurular (user_id, etkinlik_kodu) WHERE iptal_at IS NULL`)
	return err
}

func createDenemeKontenjanlar(ctx context.Context) error {
	return schema.Create(ctx, "deneme_kontenjanlar", func(table *schema.Blueprint) {
		table.ID()
		table.String("etkinlik_kodu").Unique()
		table.Integer("kalan")
	})
}
