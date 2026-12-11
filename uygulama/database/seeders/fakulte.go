package seeders

import (
	"context"

	"go.laravel.com/db"
)

func seedFaculties(ctx context.Context) error {
	samples := []struct {
		faculty     string
		departments []string
	}{
		{
			faculty:     "Mühendislik Fakültesi",
			departments: []string{"Bilgisayar Mühendisliği", "Endüstri Mühendisliği", "Elektrik-Elektronik Mühendisliği"},
		},
		{
			faculty:     "Fen Edebiyat Fakültesi",
			departments: []string{"Matematik", "Fizik"},
		},
		{
			faculty:     "Güzel Sanatlar Fakültesi",
			departments: []string{"Grafik Tasarım", "Çizgi Film ve Animasyon"},
		},
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		for _, item := range samples {
			if _, err := db.Exec(tx, `INSERT INTO faculties (name, is_active) VALUES (?, true) ON CONFLICT (name) DO NOTHING`, item.faculty); err != nil {
				return err
			}
			facultyID, err := db.SelectOne[int64](tx, `SELECT id FROM faculties WHERE name = ?`, item.faculty)
			if err != nil {
				return err
			}
			for _, dept := range item.departments {
				if _, err := db.Exec(tx, `INSERT INTO departments (faculty_id, name, is_active) VALUES (?, ?, true) ON CONFLICT (faculty_id, name) DO NOTHING`, facultyID, dept); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
