package services

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	quotaScopeEvent  = "etkinlik"
	quotaScopeTeam   = "takim"
	quotaScopePerson = "kisi"
)

type fileRow struct {
	EventID        int64
	OwnerUserID    *int64
	OwnerStudentID *int64
	TeamID         *int64
	QuotaScope     string
	StorageKey     string
	Visibility     string
	MimeType       string
	SizeBytes      int64
	ExpandedBytes  int64
	SHA256         []byte
	// ReplacesID aynı işlemde silinecek eski dosyadır; kota hesabında iki kez sayılmaz.
	ReplacesID int64
}

func insertFile(tx context.Context, row fileRow, field string) (int64, error) {
	scope := row.QuotaScope
	if scope == "" {
		scope = quotaScopeEvent
	}
	if row.ReplacesID != 0 {
		if _, err := db.Exec(tx, `SELECT set_config('app.replaced_file_id', ?, true)`, strconv.FormatInt(row.ReplacesID, 10)); err != nil {
			return 0, err
		}
	}
	id, err := db.SelectOne[int64](tx, `INSERT INTO files
		(event_id, owner_user_id, owner_student_id, team_id, quota_scope,
		 storage_key, visibility, mime_type, size_bytes, expanded_bytes, sha256, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		row.EventID, row.OwnerUserID, row.OwnerStudentID, row.TeamID, scope,
		row.StorageKey, row.Visibility, row.MimeType, row.SizeBytes, row.ExpandedBytes, row.SHA256, date.Now(tx))
	if err != nil {
		if quotaErr := mapFileQuotaError(err, field); quotaErr != nil {
			return 0, quotaErr
		}
		return 0, err
	}
	if row.ReplacesID != 0 {
		if _, err := db.Exec(tx, `SELECT set_config('app.replaced_file_id', '', true)`); err != nil {
			return 0, err
		}
	}
	return id, nil
}

func mapFileQuotaError(err error, field string) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "files_event_quota":
		return eventInput(field, "Etkinliğin depolama alanı doldu.")
	case "files_team_quota":
		return eventInput(field, "Takımınızın depolama alanı doldu. Eski taslak dosyalarını silin.")
	case "files_person_quota":
		return eventInput(field, "Bu etkinlikteki kişisel depolama alanınız doldu.")
	default:
		return nil
	}
}
