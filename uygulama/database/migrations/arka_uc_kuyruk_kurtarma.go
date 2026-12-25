package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Önceki migration dosyalarına dokunmadan son adımı kaydet.
func init() {
	All = append(All, db.Migration{
		Name: "2026_12_25_000020_add_certificate_batch_retry",
		Run:  addCertificateBatchRetry,
	})
}

func addCertificateBatchRetry(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE certificate_batches ADD COLUMN last_requeued_at timestamptz;
		CREATE INDEX certificate_batches_retry_idx ON certificate_batches
			((COALESCE(last_requeued_at, requested_at)), id) WHERE status = 'queued';
		CREATE INDEX mail_deliveries_queued_retry_idx ON mail_deliveries
			((COALESCE(next_attempt_at, created_at)), id) WHERE status = 'queued';`)
	return err
}
