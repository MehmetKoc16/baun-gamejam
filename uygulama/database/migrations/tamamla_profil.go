package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000021_add_user_profile",
		Run:  addUserProfile,
	})
}

func addUserProfile(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE users
		ADD COLUMN phone varchar(32),
		ADD COLUMN github_url varchar(255),
		ADD COLUMN bio varchar(500),
		ADD COLUMN archive_name_consent boolean NOT NULL DEFAULT false`)
	return err
}
