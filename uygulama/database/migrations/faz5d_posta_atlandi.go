package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addMailDeliverySkippedStatus(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		-- Konusu artık geçerli olmayan ileti (eğitim ertelendi, takım teslim etti, davet
		-- yanıtlandı, jüri tüm değerlendirmeleri onayladı) gönderilmez ve son duruma alınır;
		-- aksi hâlde satır hiç işlenmeyecek bir 'queued' kayıt olarak kalırdı.
		ALTER TABLE mail_deliveries DROP CONSTRAINT mail_deliveries_status_check;
		ALTER TABLE mail_deliveries
			ADD CONSTRAINT mail_deliveries_status_check CHECK (status IN ('queued', 'sent', 'failed', 'skipped')),
			ADD CONSTRAINT mail_deliveries_skipped_check CHECK (status <> 'skipped' OR (next_attempt_at IS NULL AND last_error IS NOT NULL));
	`)
	return err
}
