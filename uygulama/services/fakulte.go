package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/models"
)

type Fakulte struct{}

type FacultyRow struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	IsActive    bool            `json:"is_active"`
	Departments []DepartmentRow `json:"departments"`
}

type DepartmentRow struct {
	ID        int64  `json:"id"`
	FacultyID int64  `json:"faculty_id"`
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
}

func (Fakulte) List(ctx context.Context, onlyActive bool) ([]FacultyRow, error) {
	fq := db.Table("faculties").Select("id", "name", "is_active")
	dq := db.Table("departments").Select("id", "faculty_id", "name", "is_active")
	if onlyActive {
		fq = fq.Where("is_active", "=", true)
		dq = dq.Where("is_active", "=", true)
	}
	faculties, err := fq.OrderBy("name").OrderBy("id").Get[FacultyRow](ctx)
	if err != nil {
		return nil, err
	}
	departments, err := dq.OrderBy("name").OrderBy("id").Get[DepartmentRow](ctx)
	if err != nil {
		return nil, err
	}
	byFaculty := make(map[int64][]DepartmentRow, len(faculties))
	for _, d := range departments {
		byFaculty[d.FacultyID] = append(byFaculty[d.FacultyID], d)
	}
	for i := range faculties {
		if deps := byFaculty[faculties[i].ID]; deps != nil {
			faculties[i].Departments = deps
		} else {
			faculties[i].Departments = []DepartmentRow{}
		}
	}
	return faculties, nil
}

func (Fakulte) CreateFaculty(ctx context.Context, info IstekBilgisi, name string) (int64, error) {
	if err := auth.Authorize(ctx, models.SystemAdmin); err != nil {
		return 0, err
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 150 {
		return 0, eventInput("name", "Geçerli bir fakülte adı girin.")
	}
	actor := models.CurrentUser(ctx).ID
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		id, err := db.SelectOne[int64](tx, `INSERT INTO faculties (name, is_active) VALUES (?, true) RETURNING id`, name)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("name", "Bu fakülte adı zaten kayıtlı.")
		}
		if err != nil {
			return 0, err
		}
		return id, audit(tx, info, &actor, &id, "fakulte_olusturuldu", "faculty", nil, &AuditState{Active: new(true)})
	})
}

func (Fakulte) SetFacultyActive(ctx context.Context, info IstekBilgisi, facultyID int64, active bool) error {
	if err := auth.Authorize(ctx, models.SystemAdmin); err != nil {
		return err
	}
	actor := models.CurrentUser(ctx).ID
	return db.Transaction(ctx, func(tx context.Context) error {
		wasActive, err := db.SelectOne[bool](tx, `SELECT is_active FROM faculties WHERE id = ? FOR UPDATE`, facultyID)
		if errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE faculties SET is_active = ? WHERE id = ?`, active, facultyID); err != nil {
			return err
		}
		return audit(tx, info, &actor, &facultyID, "fakulte_durumu_degisti", "faculty",
			&AuditState{Active: &wasActive}, &AuditState{Active: &active})
	})
}

func (Fakulte) CreateDepartment(ctx context.Context, info IstekBilgisi, facultyID int64, name string) (int64, error) {
	if err := auth.Authorize(ctx, models.SystemAdmin); err != nil {
		return 0, err
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 150 {
		return 0, eventInput("name", "Geçerli bir bölüm adı girin.")
	}
	actor := models.CurrentUser(ctx).ID
	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		exists, err := db.Table("faculties").Where("id", "=", facultyID).Exists(tx)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, sql.ErrNoRows
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO departments (faculty_id, name, is_active) VALUES (?, ?, true) RETURNING id`, facultyID, name)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("name", "Bu fakültede aynı adla bölüm zaten kayıtlı.")
		}
		if err != nil {
			return 0, err
		}
		return id, audit(tx, info, &actor, &id, "bolum_olusturuldu", "department", nil,
			&AuditState{Active: new(true), FacultyID: &facultyID})
	})
}

func (Fakulte) SetDepartmentActive(ctx context.Context, info IstekBilgisi, departmentID int64, active bool) error {
	if err := auth.Authorize(ctx, models.SystemAdmin); err != nil {
		return err
	}
	actor := models.CurrentUser(ctx).ID
	return db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.SelectOne[struct {
			FacultyID int64
			IsActive  bool
		}](tx, `SELECT faculty_id, is_active FROM departments WHERE id = ? FOR UPDATE`, departmentID)
		if err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE departments SET is_active = ? WHERE id = ?`, active, departmentID); err != nil {
			return err
		}
		return audit(tx, info, &actor, &departmentID, "bolum_durumu_degisti", "department",
			&AuditState{Active: &row.IsActive, FacultyID: &row.FacultyID},
			&AuditState{Active: &active, FacultyID: &row.FacultyID})
	})
}
