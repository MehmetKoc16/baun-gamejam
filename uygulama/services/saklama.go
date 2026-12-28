package services

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
)

// duePurgeSQL saklama süresi dolmuş ve silinecek verisi kalmış arşivli etkinlikleri seçer.
// Arşivlenmemiş etkinliğin event_archives kaydı olmadığı için hiç seçilmez.
const duePurgeSQL = `SELECT a.event_id FROM event_archives a
	WHERE a.archived_at <= ?::timestamptz - make_interval(hours => 24 * coalesce((
			SELECT (s.value #>> '{}')::int FROM event_settings s
			WHERE s.event_id = a.event_id AND s.setting_key = 'kisisel_veri_saklama_gun'), 365))
		AND (EXISTS (SELECT 1 FROM application_private_details d WHERE d.event_id = a.event_id AND d.purged_at IS NULL)
			OR EXISTS (SELECT 1 FROM files f WHERE f.event_id = a.event_id AND f.owner_student_id IS NOT NULL)
			OR EXISTS (SELECT 1 FROM applications p JOIN application_answers n ON n.application_id = p.id WHERE p.event_id = a.event_id)
			OR EXISTS (SELECT 1 FROM github_profiles g WHERE g.event_id = a.event_id))`

// ApplyRetention günlük saklama görevidir: süresi dolan etkinliklerin kişisel verilerini siler,
// bekleyen dosya silmelerini dener ve eski giriş denemelerini temizler. Verisi silinen etkinlik sayısını döner.
func (Basvuru) ApplyRetention(ctx context.Context) (int, error) {
	ids, err := db.Select[int64](ctx, duePurgeSQL+` ORDER BY a.event_id`, date.Now(ctx))
	if err != nil {
		return 0, err
	}
	purged := 0
	var failures []error
	for _, id := range ids {
		done, err := purgeEvent(ctx, id)
		if err != nil {
			failures = append(failures, err)
		} else if done {
			purged++
		}
	}
	failures = append(failures, ProcessFileDeletions(ctx))
	// Giriş sınırlaması yalnız son bir dakikaya bakar; 30 günden eskisi gereksizdir.
	_, err = db.Exec(ctx, `DELETE FROM login_attempts WHERE attempted_at < ?`, date.Now(ctx).Add(-30*24*time.Hour))
	failures = append(failures, err)
	return purged, errors.Join(failures...)
}

// purgeEvent students satırına dokunmaz: "önceki yıl reddedilen öncelikli" kuralı başvuruları bu kimlik
// üzerinden eşler. Bu yüzden işlem tam anonimleştirme değildir. Fakülte, bölüm ve sınıf istatistik için kalır.
func purgeEvent(ctx context.Context, eventID int64) (bool, error) {
	return db.TransactionValue(ctx, func(tx context.Context) (bool, error) {
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR UPDATE`, eventID); err != nil {
			return false, err
		}
		// Kilit beklerken başka bir görev aynı etkinliği işlemiş olabilir.
		now := date.Now(tx)
		due, err := db.Select[int64](tx, duePurgeSQL+` AND a.event_id = ?`, now, eventID)
		if err != nil || len(due) == 0 {
			return false, err
		}
		applications, err := db.Select[int64](tx, `UPDATE application_private_details
			SET full_name = NULL, phone = NULL, university_email = NULL, student_number = NULL, grade_average = NULL,
				transcript_file_id = NULL, transcript_visibility = NULL, transcript_mime = NULL,
				transcript_size_bytes = NULL, purged_at = ?
			WHERE event_id = ? AND purged_at IS NULL RETURNING application_id`, now, eventID)
		if err != nil {
			return false, err
		}
		if _, err := db.Exec(tx, `DELETE FROM application_answers
			WHERE application_id IN (SELECT id FROM applications WHERE event_id = ?)`, eventID); err != nil {
			return false, err
		}
		if _, err := db.Exec(tx, `DELETE FROM github_profiles WHERE event_id = ?`, eventID); err != nil {
			return false, err
		}
		// Güncellemeyle yetim kalan eski sürümler de dahil, öğrenciye ait tüm transkriptler.
		files, err := db.Select[int64](tx, `SELECT id FROM files WHERE event_id = ? AND owner_student_id IS NOT NULL`, eventID)
		if err != nil {
			return false, err
		}
		for _, fileID := range files {
			if err := QueueFileDeletion(tx, eventID, fileID); err != nil {
				return false, err
			}
		}
		count := len(applications)
		return true, auditScoped(tx, IstekBilgisi{}, nil, &eventID, &eventID, "kisisel_veriler_silindi", "event", nil,
			&AuditState{ReasonCode: "saklama_suresi_doldu", InputCount: &count})
	})
}

// QueueFileDeletion dosya kaydını siler ve diskteki içeriği kalıcı kuyruğa yazar. Çağıranın işlemi içinde
// kullanılır; disk silme commit'ten sonra ProcessFileDeletions ile yapılır.
func QueueFileDeletion(tx context.Context, eventID, fileID int64) error {
	_, err := db.Exec(tx, `WITH removed AS (DELETE FROM files WHERE event_id = ? AND id = ? RETURNING storage_key)
		INSERT INTO file_deletions (storage_key, created_at) SELECT storage_key, ? FROM removed
		ON CONFLICT (storage_key) DO NOTHING`, eventID, fileID, date.Now(tx))
	return err
}

// discardUpload kaydı oluşmayan yüklemeyi diskten siler; silinemezse unutulmasın diye kuyruğa yazar.
// İstek yarıda kesilse de çalışması için iptal sinyalini izlemez.
func discardUpload(ctx context.Context, storageKey string) {
	ctx = context.WithoutCancel(ctx)
	if storage.From(ctx).Delete(ctx, storageKey) == nil {
		return
	}
	_, _ = db.Exec(ctx, `INSERT INTO file_deletions (storage_key, created_at) VALUES (?, ?)
		ON CONFLICT (storage_key) DO NOTHING`, storageKey, date.Now(ctx))
}

// ProcessFileDeletions zamanı gelen kuyruk satırlarını diskten siler. Zaten olmayan dosya başarı sayılır;
// hata alan satır artan beklemeyle kuyrukta kalır.
func ProcessFileDeletions(ctx context.Context) error {
	now := date.Now(ctx)
	ids, err := db.Select[int64](ctx, `SELECT id FROM file_deletions
		WHERE next_attempt_at IS NULL OR next_attempt_at <= ? ORDER BY id`, now)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := processFileDeletion(ctx, id, now); err != nil {
			return err
		}
	}
	return nil
}

func processFileDeletion(ctx context.Context, id int64, now time.Time) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		// Aynı satırı o anda başka bir istek işliyorsa atlanır.
		rows, err := db.Select[struct {
			StorageKey string
			Attempts   int
		}](tx, `SELECT storage_key, attempts FROM file_deletions
			WHERE id = ? AND (next_attempt_at IS NULL OR next_attempt_at <= ?) FOR UPDATE SKIP LOCKED`, id, now)
		if err != nil || len(rows) == 0 {
			return err
		}
		if deleteErr := storage.From(ctx).Delete(ctx, rows[0].StorageKey); deleteErr != nil {
			_, err = db.Exec(tx, `UPDATE file_deletions SET attempts = attempts + 1, last_error = ?, next_attempt_at = ?
				WHERE id = ?`, deleteErr.Error(), now.Add(time.Hour<<min(rows[0].Attempts, 7)), id)
			return err
		}
		_, err = db.Exec(tx, `DELETE FROM file_deletions WHERE id = ?`, id)
		return err
	})
}
