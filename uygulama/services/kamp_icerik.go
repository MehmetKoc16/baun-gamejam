package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

var (
	ErrCampForbidden = &web.Error{Status: http.StatusForbidden, Message: "Bu işlem için yetkiniz bulunmuyor."}
	zipMagicHeader   = []byte{'P', 'K', 0x03, 0x04}
)

type MaterialInput struct {
	Title       string
	Kind        string
	Visibility  string
	ExternalURL string
	File        *web.Upload
}

type storedMaterialFile struct {
	storageKey       string
	mimeType         string
	sizeBytes        int64
	sha256           []byte
	originalFilename string
}

func sanitizeDownloadFilename(raw, fallback string) string {
	base := filepath.Base(strings.TrimSpace(raw))
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '/' || r == '\\' || r == '"' || r == '\'' || r == ';' {
			return '_'
		}
		return r
	}, base)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		return fallback
	}
	if len([]rune(base)) > 120 {
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		runes := []rune(stem)
		if len(runes) > 100 {
			stem = string(runes[:100])
		}
		base = stem + ext
	}
	return base
}

func validateMaterialHTTPURL(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" || len(cleaned) > 2000 {
		return "", eventInput("external_url", "Geçerli bir http veya https bağlantısı girin.")
	}
	for _, r := range cleaned {
		if r < 32 || r == 127 {
			return "", eventInput("external_url", "Bağlantı geçersiz karakter içeriyor.")
		}
	}
	parsed, err := url.Parse(cleaned)
	if err != nil {
		return "", eventInput("external_url", "Geçerli bir http veya https bağlantısı girin.")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return "", eventInput("external_url", "Yalnızca http veya https bağlantıları kabul edilir.")
	}
	return cleaned, nil
}

func storeMaterialUpload(ctx context.Context, eventID, trainingID int64, kind string, upload *web.Upload) (*storedMaterialFile, error) {
	if upload == nil {
		return nil, eventInput("file", "Bu materyal türü için dosya yüklenmesi zorunludur.")
	}
	if upload.Size <= 0 || upload.Size > models.MaxTrainingMaterialBytes {
		return nil, eventInput("file", "Dosya boyutu en fazla 15 MB olabilir.")
	}

	ext := strings.ToLower(filepath.Ext(upload.Name))
	var mimeType string
	switch kind {
	case models.MaterialKindPDF:
		if ext != ".pdf" {
			return nil, eventInput("file", "PDF materyali için .pdf uzantılı bir dosya yükleyin.")
		}
		mimeType = "application/pdf"
	case models.MaterialKindSlides:
		switch ext {
		case ".pptx":
			mimeType = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
		case ".odp":
			mimeType = "application/vnd.oasis.opendocument.presentation"
		default:
			return nil, eventInput("file", "Sunum materyali .pptx veya .odp uzantılı olmalıdır.")
		}
	case models.MaterialKindSource:
		if ext != ".zip" {
			return nil, eventInput("file", "Kaynak kod arşivi .zip uzantılı olmalıdır.")
		}
		mimeType = "application/zip"
	case models.MaterialKindNote:
		switch ext {
		case ".txt":
			mimeType = "text/plain"
		case ".md":
			mimeType = "text/markdown"
		default:
			return nil, eventInput("file", "Not materyali .txt veya .md uzantılı olmalıdır.")
		}
	default:
		return nil, eventInput("kind", "Geçersiz dosya materyali türü.")
	}

	birak, err := agirDosyaBaslat(ctx, "file")
	if err != nil {
		return nil, err
	}
	defer birak()
	f, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, models.MaxTrainingMaterialBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > models.MaxTrainingMaterialBytes {
		return nil, eventInput("file", "Dosya boyutu en fazla 15 MB olabilir.")
	}

	switch kind {
	case models.MaterialKindPDF:
		if err := inspectPDF(data, false, "file"); err != nil {
			return nil, err
		}
	case models.MaterialKindSlides:
		if len(data) < 4 || !bytes.Equal(data[:4], zipMagicHeader) {
			return nil, eventInput("file", "Yüklenen dosya geçerli bir ZIP/sunum imzasına sahip değil.")
		}
		if err := inspectZIP(data, zipPolicySlides, "file"); err != nil {
			return nil, err
		}
	case models.MaterialKindSource:
		if len(data) < 4 || !bytes.Equal(data[:4], zipMagicHeader) {
			return nil, eventInput("file", "Yüklenen dosya geçerli bir ZIP/sunum imzasına sahip değil.")
		}
		if err := inspectZIP(data, zipPolicySource, "file"); err != nil {
			return nil, err
		}
	case models.MaterialKindNote:
		if !utf8.Valid(data) || bytes.Contains(data, []byte{0}) {
			return nil, eventInput("file", "Not dosyası geçerli UTF-8 metin olmalıdır.")
		}
		if err := rejectEICAR(data, "file"); err != nil {
			return nil, err
		}
	}

	sum := sha256.Sum256(data)
	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("materials/%d/%d/%s%s", eventID, trainingID, hex.EncodeToString(rnd[:]), ext)
	if err := storage.From(ctx).Put(ctx, key, data); err != nil {
		return nil, err
	}
	return &storedMaterialFile{
		storageKey:       key,
		mimeType:         mimeType,
		sizeBytes:        int64(len(data)),
		sha256:           sum[:],
		originalFilename: sanitizeDownloadFilename(upload.Name, "materyal"+ext),
	}, nil
}

func loadSingleTraining(ctx context.Context, eventID, trainingID int64) (TrainingView, error) {
	tr, err := db.SelectOne[TrainingView](ctx, `SELECT id, event_id, title,
		coalesce(description, '') AS description, coalesce(location, '') AS location,
		starts_at, ends_at, planned_minutes, status, schedule_version
		FROM trainings WHERE id = ? AND event_id = ?`, trainingID, eventID)
	if err != nil {
		return TrainingView{}, err
	}
	instRows, err := db.Select[TrainingInstructorView](ctx, `SELECT ti.id, ti.user_id,
		coalesce(m.public_name, u.name) AS public_name, ti.role
		FROM training_instructors ti
		JOIN users u ON u.id = ti.user_id
		LEFT JOIN event_memberships m
			ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role AND m.revoked_at IS NULL
		WHERE ti.event_id = ? AND ti.training_id = ?
		ORDER BY CASE ti.role WHEN 'instructor' THEN 0 ELSE 1 END, ti.id ASC`, eventID, trainingID)
	if err != nil {
		return TrainingView{}, err
	}
	if instRows == nil {
		instRows = []TrainingInstructorView{}
	}
	tr.Instructors = instRows
	return tr, nil
}

func (Kamp) TrainingDetail(ctx context.Context, slug string, trainingID int64) (TrainingDetailView, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return TrainingDetailView{}, err
	}
	tr, err := loadSingleTraining(ctx, access.Event.ID, trainingID)
	if err != nil {
		return TrainingDetailView{}, err
	}

	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return TrainingDetailView{}, err
	}
	canManageMaterials := access.IsOrganizer || isAssigned
	canAnswerQuestions := access.IsOrganizer || isAssigned
	canAskQuestions := access.IsParticipant || access.IsOrganizer || isAssigned

	materials := []TrainingMaterialView{}
	if canManageMaterials || access.IsParticipant {
		matQuery := `SELECT id, title, kind, visibility, (file_id IS NOT NULL) AS has_file,
			coalesce(original_filename, '') AS original_filename,
			coalesce(external_url, '') AS external_url, created_at
			FROM training_materials
			WHERE event_id = ? AND training_id = ?`
		if !canManageMaterials {
			matQuery += ` AND visibility = 'participants'`
		}
		matQuery += ` ORDER BY id ASC`
		rows, err := db.Select[TrainingMaterialView](ctx, matQuery, access.Event.ID, trainingID)
		if err != nil {
			return TrainingDetailView{}, err
		}
		for i := range rows {
			rows[i].CanDownload = rows[i].HasFile && (canManageMaterials || (access.IsParticipant && rows[i].Visibility == models.MaterialVisibilityParticipants))
		}
		materials = rows
	}

	qRows, err := db.Select[struct {
		ID           int64
		AuthorUserID int64
		AuthorName   string
		Body         string
		CreatedAt    time.Time
	}](ctx, `SELECT q.id, q.author_user_id,
		coalesce((SELECT m.public_name FROM event_memberships m
			WHERE m.event_id = q.event_id AND m.user_id = q.author_user_id AND m.revoked_at IS NULL
			ORDER BY m.id ASC LIMIT 1), u.name) AS author_name,
		q.body, q.created_at
		FROM training_questions q
		JOIN users u ON u.id = q.author_user_id
		WHERE q.event_id = ? AND q.training_id = ?
		ORDER BY q.created_at ASC, q.id ASC`, access.Event.ID, trainingID)
	if err != nil {
		return TrainingDetailView{}, err
	}

	aRows, err := db.Select[struct {
		ID         int64
		QuestionID int64
		AuthorName string
		Body       string
		CreatedAt  time.Time
	}](ctx, `SELECT a.id, a.question_id,
		coalesce((SELECT m.public_name FROM event_memberships m
			WHERE m.event_id = a.event_id AND m.user_id = a.author_user_id AND m.revoked_at IS NULL
			ORDER BY m.id ASC LIMIT 1), u.name) AS author_name,
		a.body, a.created_at
		FROM training_answers a
		JOIN training_questions q ON q.id = a.question_id AND q.event_id = a.event_id
		JOIN users u ON u.id = a.author_user_id
		WHERE q.event_id = ? AND q.training_id = ?
		ORDER BY a.created_at ASC, a.id ASC`, access.Event.ID, trainingID)
	if err != nil {
		return TrainingDetailView{}, err
	}

	ansByQuestion := make(map[int64][]TrainingAnswerView)
	for _, a := range aRows {
		ansByQuestion[a.QuestionID] = append(ansByQuestion[a.QuestionID], TrainingAnswerView{
			ID:         a.ID,
			AuthorName: a.AuthorName,
			Body:       a.Body,
			CreatedAt:  a.CreatedAt,
		})
	}
	questions := make([]TrainingQuestionView, 0, len(qRows))
	for _, q := range qRows {
		answers := ansByQuestion[q.ID]
		if answers == nil {
			answers = []TrainingAnswerView{}
		}
		questions = append(questions, TrainingQuestionView{
			ID:         q.ID,
			AuthorName: q.AuthorName,
			Body:       q.Body,
			CreatedAt:  q.CreatedAt,
			CanDelete:  q.AuthorUserID == access.User.ID && len(answers) == 0,
			Answers:    answers,
		})
	}

	var myFeedback *TrainingFeedbackItem
	if access.IsParticipant {
		row, err := db.SelectOne[TrainingFeedbackItem](ctx, `SELECT id, rating,
			coalesce(comment_body, '') AS comment, created_at
			FROM training_feedback
			WHERE event_id = ? AND training_id = ? AND user_id = ?`, access.Event.ID, trainingID, access.User.ID)
		if err == nil {
			myFeedback = &row
		} else if !errors.Is(err, sql.ErrNoRows) {
			return TrainingDetailView{}, err
		}
	}

	canSubmitFeedback := access.IsParticipant &&
		tr.Status != models.TrainingCancelled &&
		!date.Now(ctx).Before(tr.EndsAt) &&
		myFeedback == nil

	var feedbackSummary *TrainingFeedbackSummary
	if access.IsOrganizer || isAssigned {
		fbRows, err := db.Select[struct {
			ID         int64
			Rating     int
			Comment    string
			AuthorName string
			CreatedAt  time.Time
		}](ctx, `SELECT f.id, f.rating, coalesce(f.comment_body, '') AS comment,
			coalesce((SELECT m.public_name FROM event_memberships m
				WHERE m.event_id = f.event_id AND m.user_id = f.user_id AND m.revoked_at IS NULL
				ORDER BY m.id ASC LIMIT 1), u.name) AS author_name,
			f.created_at
			FROM training_feedback f
			JOIN users u ON u.id = f.user_id
			WHERE f.event_id = ? AND f.training_id = ?
			ORDER BY f.created_at DESC, f.id DESC`, access.Event.ID, trainingID)
		if err != nil {
			return TrainingDetailView{}, err
		}
		items := make([]TrainingFeedbackItem, 0, len(fbRows))
		var sum int
		for _, r := range fbRows {
			sum += r.Rating
			item := TrainingFeedbackItem{
				ID:        r.ID,
				Rating:    r.Rating,
				Comment:   r.Comment,
				CreatedAt: r.CreatedAt,
			}
			// Eğitmen yorumları yazar adı olmadan görür; organizatör yazar adını da görebilir.
			if access.IsOrganizer {
				item.AuthorName = r.AuthorName
			}
			items = append(items, item)
		}
		var avg float64
		if len(fbRows) > 0 {
			avg = math.Round((float64(sum)/float64(len(fbRows)))*100) / 100
		}
		feedbackSummary = &TrainingFeedbackSummary{
			Count:         len(fbRows),
			AverageRating: avg,
			Items:         items,
		}
	}

	var attendanceSessions []AttendanceSessionSummary
	if access.IsOrganizer || isAssigned {
		attendanceSessions, err = loadTrainingAttendanceSessions(ctx, access.Event.ID, trainingID)
		if err != nil {
			return TrainingDetailView{}, err
		}
	}
	if attendanceSessions == nil {
		attendanceSessions = []AttendanceSessionSummary{}
	}

	return TrainingDetailView{
		Event:               access.Event,
		TimeZone:            eventTimeZone(ctx, access.Event.ID),
		Training:            tr,
		IsOrganizer:         access.IsOrganizer,
		IsAssigned:          isAssigned,
		IsParticipant:       access.IsParticipant,
		CanManageMaterials:  canManageMaterials,
		CanAskQuestions:     canAskQuestions,
		CanAnswerQuestions:  canAnswerQuestions,
		CanSubmitFeedback:   canSubmitFeedback,
		CanManageAttendance: access.IsOrganizer || isAssigned,
		Materials:           materials,
		Questions:           questions,
		MyFeedback:          myFeedback,
		FeedbackSummary:     feedbackSummary,
		AttendanceSessions:  attendanceSessions,
	}, nil
}

func (Kamp) AddMaterial(ctx context.Context, slug string, trainingID int64, in MaterialInput, info IstekBilgisi) (int64, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return 0, err
	}
	if _, err := db.SelectOne[int64](ctx, `SELECT id FROM trainings WHERE id = ? AND event_id = ?`, trainingID, access.Event.ID); err != nil {
		return 0, err
	}
	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return 0, err
	}
	if !access.IsOrganizer && !isAssigned {
		return 0, ErrCampForbidden
	}
	if access.Event.Status == models.EventArchived {
		return 0, eventInput("status", "Arşivlenmiş etkinlikte materyal eklenemez.")
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 200 {
		return 0, eventInput("title", "Materyal başlığı 1 ile 200 karakter arasında olmalıdır.")
	}
	kind := strings.TrimSpace(in.Kind)
	visibility := strings.TrimSpace(in.Visibility)
	if visibility == "" {
		visibility = models.MaterialVisibilityParticipants
	}
	if visibility != models.MaterialVisibilityParticipants && visibility != models.MaterialVisibilityStaff {
		return 0, eventInput("visibility", "Geçerli bir görünürlük seçin.")
	}

	isFileKind := kind == models.MaterialKindPDF || kind == models.MaterialKindSlides ||
		kind == models.MaterialKindSource || kind == models.MaterialKindNote
	isURLKind := kind == models.MaterialKindVideo || kind == models.MaterialKindLink
	if !isFileKind && !isURLKind {
		return 0, eventInput("kind", "Geçerli bir materyal türü seçin.")
	}

	var stored *storedMaterialFile
	var cleanURL string
	if isFileKind {
		stored, err = storeMaterialUpload(ctx, access.Event.ID, trainingID, kind, in.File)
		if err != nil {
			return 0, err
		}
	} else {
		cleanURL, err = validateMaterialHTTPURL(in.ExternalURL)
		if err != nil {
			return 0, err
		}
	}

	materialID, err := db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		var fileID *int64
		var origName any
		var extURL any
		now := date.Now(tx)

		if stored != nil {
			ownerID := access.User.ID
			fid, err := insertFile(tx, fileRow{
				EventID:     access.Event.ID,
				OwnerUserID: &ownerID,
				QuotaScope:  quotaScopeEvent,
				StorageKey:  stored.storageKey,
				Visibility:  "private",
				MimeType:    stored.mimeType,
				SizeBytes:   stored.sizeBytes,
				SHA256:      stored.sha256,
			}, "file")
			if err != nil {
				return 0, err
			}
			fileID = &fid
			origName = stored.originalFilename
		} else {
			extURL = cleanURL
		}

		matID, err := db.SelectOne[int64](tx, `INSERT INTO training_materials
			(event_id, training_id, file_id, external_url, title, kind, visibility, original_filename, uploaded_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			access.Event.ID, trainingID, fileID, extURL, title, kind, visibility, origName, access.User.ID, now)
		if err != nil {
			return 0, err
		}

		if err := auditScoped(tx, info, &access.User.ID, &matID, &access.Event.ID, "materyal_eklendi", "training_material", nil,
			&AuditState{
				TrainingID:   &trainingID,
				MaterialKind: kind,
				Visibility:   visibility,
				FileID:       fileID,
			}); err != nil {
			return 0, err
		}
		return matID, nil
	})
	if err != nil && stored != nil {
		_ = storage.From(ctx).Delete(ctx, stored.storageKey)
	}
	return materialID, err
}

func (Kamp) DeleteMaterial(ctx context.Context, slug string, trainingID, materialID int64, info IstekBilgisi) error {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return err
	}
	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return err
	}
	if !access.IsOrganizer && !isAssigned {
		return ErrCampForbidden
	}
	if access.Event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte materyal silinemez.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.SelectOne[struct {
			ID         int64
			Kind       string
			Visibility string
			FileID     *int64
		}](tx, `SELECT id, kind, visibility, file_id FROM training_materials
			WHERE id = ? AND event_id = ? AND training_id = ? FOR UPDATE`, materialID, access.Event.ID, trainingID)
		if err != nil {
			return err
		}
		if _, err := db.Exec(tx, `DELETE FROM training_materials WHERE id = ?`, row.ID); err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &row.ID, &access.Event.ID, "materyal_silindi", "training_material",
			&AuditState{
				TrainingID:   &trainingID,
				MaterialKind: row.Kind,
				Visibility:   row.Visibility,
				FileID:       row.FileID,
			}, nil)
	})
}

// ResolveMaterialForDownload yalnız etkinliğin organizatörüne, o eğitime atanmış eğitmenlere
// veya (visibility = participants ise) onaylı katılımcılara indirme anahtarını döner; diğer herkes 404 alır.
func (Kamp) ResolveMaterialForDownload(ctx context.Context, slug string, trainingID, materialID int64, info IstekBilgisi) (string, string, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return "", "", err
	}
	row, err := db.SelectOne[struct {
		MaterialID       int64
		FileID           int64
		Visibility       string
		Kind             string
		OriginalFilename string
		StorageKey       string
	}](ctx, `SELECT m.id AS material_id, f.id AS file_id, m.visibility, m.kind,
		coalesce(m.original_filename, '') AS original_filename, f.storage_key
		FROM training_materials m
		JOIN files f ON f.id = m.file_id AND f.event_id = m.event_id
		WHERE m.id = ? AND m.event_id = ? AND m.training_id = ? AND f.visibility = 'private'`,
		materialID, access.Event.ID, trainingID)
	if err != nil {
		return "", "", err
	}

	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return "", "", err
	}
	allowed := access.IsOrganizer || isAssigned ||
		(row.Visibility == models.MaterialVisibilityParticipants && access.IsParticipant)
	if !allowed {
		return "", "", sql.ErrNoRows
	}

	if err := auditScoped(ctx, info, &access.User.ID, &row.FileID, &access.Event.ID, "materyal_indirildi", "file", nil,
		&AuditState{TrainingID: &trainingID, FileID: &row.FileID, MaterialKind: row.Kind}); err != nil {
		return "", "", err
	}
	filename := sanitizeDownloadFilename(row.OriginalFilename, filepath.Base(row.StorageKey))
	return row.StorageKey, filename, nil
}

func (Kamp) AskQuestion(ctx context.Context, slug string, trainingID int64, body string, info IstekBilgisi) (int64, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return 0, err
	}
	if _, err := db.SelectOne[int64](ctx, `SELECT id FROM trainings WHERE id = ? AND event_id = ?`, trainingID, access.Event.ID); err != nil {
		return 0, err
	}
	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return 0, err
	}
	if !access.IsParticipant && !access.IsOrganizer && !isAssigned {
		return 0, ErrCampForbidden
	}
	if access.Event.Status == models.EventArchived {
		return 0, eventInput("status", "Arşivlenmiş etkinlikte soru sorulamaz.")
	}
	body = strings.TrimSpace(body)
	if body == "" || len([]rune(body)) > 4000 {
		return 0, eventInput("body", "Soru metni 1 ile 4000 karakter arasında olmalıdır.")
	}

	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		qID, err := db.SelectOne[int64](tx, `INSERT INTO training_questions
			(event_id, training_id, author_user_id, body, created_at)
			VALUES (?, ?, ?, ?, ?) RETURNING id`,
			access.Event.ID, trainingID, access.User.ID, body, date.Now(tx))
		if err != nil {
			return 0, err
		}
		// Soru metni denetim kaydına yazılmaz.
		if err := auditScoped(tx, info, &access.User.ID, &qID, &access.Event.ID, "egitim_sorusu_soruldu", "training_question", nil,
			&AuditState{TrainingID: &trainingID}); err != nil {
			return 0, err
		}
		return qID, nil
	})
}

func (Kamp) DeleteQuestion(ctx context.Context, slug string, trainingID, questionID int64, info IstekBilgisi) error {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return err
	}
	if access.Event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte soru silinemez.")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		q, err := db.SelectOne[struct {
			ID           int64
			AuthorUserID int64
		}](tx, `SELECT id, author_user_id FROM training_questions
			WHERE id = ? AND event_id = ? AND training_id = ? FOR UPDATE`, questionID, access.Event.ID, trainingID)
		if err != nil {
			return err
		}
		if q.AuthorUserID != access.User.ID {
			return ErrCampForbidden
		}
		hasAnswers, err := db.SelectOne[bool](tx, `SELECT EXISTS (SELECT 1 FROM training_answers WHERE question_id = ?)`, q.ID)
		if err != nil {
			return err
		}
		if hasAnswers {
			return eventInput("question", "Cevaplanmış soru silinemez.")
		}
		if _, err := db.Exec(tx, `DELETE FROM training_questions WHERE id = ?`, q.ID); err != nil {
			return err
		}
		return auditScoped(tx, info, &access.User.ID, &q.ID, &access.Event.ID, "egitim_sorusu_silindi", "training_question",
			&AuditState{TrainingID: &trainingID}, nil)
	})
}

func (Kamp) AnswerQuestion(ctx context.Context, slug string, trainingID, questionID int64, body string, info IstekBilgisi) (int64, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return 0, err
	}
	if _, err := db.SelectOne[int64](ctx, `SELECT id FROM training_questions
		WHERE id = ? AND event_id = ? AND training_id = ?`, questionID, access.Event.ID, trainingID); err != nil {
		return 0, err
	}
	isAssigned, err := models.IsAssignedTrainingInstructor(ctx, access.User, access.Event.ID, trainingID)
	if err != nil {
		return 0, err
	}
	if !access.IsOrganizer && !isAssigned {
		return 0, ErrCampForbidden
	}
	if access.Event.Status == models.EventArchived {
		return 0, eventInput("status", "Arşivlenmiş etkinlikte cevap yazılamaz.")
	}
	body = strings.TrimSpace(body)
	if body == "" || len([]rune(body)) > 4000 {
		return 0, eventInput("body", "Cevap metni 1 ile 4000 karakter arasında olmalıdır.")
	}

	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		aID, err := db.SelectOne[int64](tx, `INSERT INTO training_answers
			(event_id, question_id, author_user_id, body, created_at)
			VALUES (?, ?, ?, ?, ?) RETURNING id`,
			access.Event.ID, questionID, access.User.ID, body, date.Now(tx))
		if err != nil {
			return 0, err
		}
		// Cevap metni denetim kaydına yazılmaz.
		if err := auditScoped(tx, info, &access.User.ID, &aID, &access.Event.ID, "egitim_sorusu_cevaplandi", "training_answer", nil,
			&AuditState{TrainingID: &trainingID}); err != nil {
			return 0, err
		}
		return aID, nil
	})
}

func (Kamp) SubmitFeedback(ctx context.Context, slug string, trainingID int64, rating int, comment string, info IstekBilgisi) (int64, error) {
	access, err := resolveCampAccess(ctx, slug)
	if err != nil {
		return 0, err
	}
	if !access.IsParticipant {
		return 0, ErrCampForbidden
	}
	if access.Event.Status == models.EventArchived {
		return 0, eventInput("status", "Arşivlenmiş etkinlikte değerlendirme yapılamaz.")
	}
	if rating < 1 || rating > 5 {
		return 0, eventInput("rating", "Puan 1 ile 5 arasında olmalıdır.")
	}
	comment = strings.TrimSpace(comment)
	if len([]rune(comment)) > 2000 {
		return 0, eventInput("comment_body", "Yorum en fazla 2000 karakter olabilir.")
	}

	return db.TransactionValue(ctx, func(tx context.Context) (int64, error) {
		tr, err := db.SelectOne[struct {
			ID     int64
			EndsAt time.Time
			Status string
		}](tx, `SELECT id, ends_at, status FROM trainings WHERE id = ? AND event_id = ? FOR SHARE`, trainingID, access.Event.ID)
		if err != nil {
			return 0, err
		}
		if tr.Status == models.TrainingCancelled {
			return 0, eventInput("feedback", "İptal edilmiş eğitim değerlendirilemez.")
		}
		now := date.Now(tx)
		if now.Before(tr.EndsAt) {
			return 0, eventInput("feedback", "Eğitim henüz tamamlanmadığı için değerlendirme yapılamaz.")
		}
		stillParticipant, err := models.HasEventRole(tx, access.User, access.Event.ID, models.EventParticipant)
		if err != nil {
			return 0, err
		}
		if !stillParticipant {
			return 0, ErrCampForbidden
		}

		fbID, err := db.SelectOne[int64](tx, `INSERT INTO training_feedback
			(event_id, training_id, user_id, rating, comment_body, created_at)
			VALUES (?, ?, ?, ?, NULLIF(?, ''), ?) RETURNING id`,
			access.Event.ID, trainingID, access.User.ID, rating, comment, now)
		if db.IsUniqueViolation(err) {
			return 0, eventInput("feedback", "Bu eğitimi zaten değerlendirdiniz.")
		}
		if err != nil {
			return 0, err
		}
		rVal := rating
		if err := auditScoped(tx, info, &access.User.ID, &fbID, &access.Event.ID, "egitim_degerlendirildi", "training_feedback", nil,
			&AuditState{TrainingID: &trainingID, Rating: &rVal}); err != nil {
			return 0, err
		}
		return fbID, nil
	})
}
