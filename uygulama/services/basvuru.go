package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type Basvuru struct{}

const ApplicationPageSize = 25

var (
	studentNumberFormat = regexp.MustCompile(`^[A-Za-z0-9-]{3,32}$`)
	gpaFormat           = regexp.MustCompile(`^[0-4](\.[0-9]{1,2})?$`)

	ErrApplicationWindowClosed = &web.Error{Status: http.StatusForbidden, Message: "Başvuru penceresi şu anda kapalı."}
	ErrApplicationExists       = errors.New("Bu etkinlik için zaten bir başvurunuz bulunuyor.")
)

type ApplicationValidationError struct {
	Fields validation.Errors
}

func (e *ApplicationValidationError) Error() string {
	return "Başvuru bilgileri doğrulanamadı."
}

type PublicEventForApplication struct {
	ID                  int64     `json:"id"`
	Slug                string    `json:"slug"`
	Name                string    `json:"name"`
	EventYear           int       `json:"event_year"`
	ApplicationOpensAt  time.Time `json:"application_opens_at"`
	ApplicationClosesAt time.Time `json:"application_closes_at"`
	TrainingStartsAt    time.Time `json:"-"`
	ResultsPublishAt    time.Time `json:"results_publish_at"`
}

func (e PublicEventForApplication) WindowOpen(ctx context.Context) bool {
	now := date.Now(ctx)
	return !now.Before(e.ApplicationOpensAt) && now.Before(e.ApplicationClosesAt)
}

func (Basvuru) findPublicEvent(ctx context.Context, slug string) (PublicEventForApplication, error) {
	return publicEvents().Where("slug", "=", slug).
		Select("id", "slug", "name", "event_year", "application_opens_at", "application_closes_at", "training_starts_at", "results_publish_at").
		First[PublicEventForApplication](ctx)
}

func (b Basvuru) PublicEvent(ctx context.Context, slug string) (PublicEventForApplication, error) {
	return b.findPublicEvent(ctx, slug)
}

type ApplicationInput struct {
	FullName      string
	StudentNumber string
	Phone         string
	FacultyID     int64
	DepartmentID  int64
	ClassYear     int
	GradeAverage  string
	Category      string
	Answers       map[string]any
	Transcript    *web.Upload
}

type ApplicationAnswerView struct {
	FieldID   int64  `json:"field_id"`
	FieldKey  string `json:"field_key"`
	Label     string `json:"label"`
	FieldType string `json:"field_type"`
	ValueRaw  string `json:"-"`
	Value     any    `json:"value"`
}

type ApplicationDetail struct {
	ID               int64                   `json:"id"`
	EventID          int64                   `json:"event_id"`
	StudentID        int64                   `json:"-"`
	FormVersionID    int64                   `json:"form_version_id"`
	FormVersionNo    int                     `json:"form_version_no"`
	Category         string                  `json:"category"`
	Status           string                  `json:"status"`
	SelectionOutcome string                  `json:"selection_outcome"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
	SubmittedAt      *time.Time              `json:"submitted_at"`
	FullName         string                  `json:"full_name"`
	Phone            string                  `json:"phone"`
	UniversityEmail  string                  `json:"university_email"`
	StudentNumber    string                  `json:"student_number"`
	FacultyID        int64                   `json:"faculty_id"`
	DepartmentID     int64                   `json:"department_id"`
	FacultyName      string                  `json:"faculty_name"`
	DepartmentName   string                  `json:"department_name"`
	ClassYear        int                     `json:"class_year"`
	GradeAverage     string                  `json:"grade_average"`
	TranscriptFileID int64                   `json:"-"`
	HasTranscript    bool                    `json:"has_transcript"`
	Answers          []ApplicationAnswerView `json:"answers"`
}

type ApplicationListItem struct {
	ID             int64      `json:"id"`
	FullName       string     `json:"full_name"`
	StudentNumber  string     `json:"student_number"`
	Category       string     `json:"category"`
	Status         string     `json:"status"`
	FacultyName    string     `json:"faculty_name"`
	DepartmentName string     `json:"department_name"`
	ClassYear      int        `json:"class_year"`
	GradeAverage   string     `json:"grade_average"`
	SubmittedAt    *time.Time `json:"submitted_at"`
}

type ApplicantWorkspace struct {
	Event       PublicEventForApplication `json:"event"`
	WindowOpen  bool                      `json:"window_open"`
	Categories  []string                  `json:"categories"`
	Faculties   []FacultyRow              `json:"faculties"`
	FormVersion FormVersion               `json:"form_version"`
	Application *ApplicationDetail        `json:"application"`
	Email       string                    `json:"email"`
	SelectionAt *time.Time                `json:"selection_at"`
	TimeZone    string                    `json:"time_zone"`
}

func (b Basvuru) Workspace(ctx context.Context, slug string, sess ApplicantSession) (ApplicantWorkspace, error) {
	event, err := b.findPublicEvent(ctx, slug)
	if err != nil {
		return ApplicantWorkspace{}, err
	}
	categories, err := db.Select[string](ctx, `SELECT category FROM event_quotas WHERE event_id = ? ORDER BY category`, event.ID)
	if err != nil {
		return ApplicantWorkspace{}, err
	}
	faculties, err := (Fakulte{}).List(ctx, true)
	if err != nil {
		return ApplicantWorkspace{}, err
	}
	app, err := b.findByEventAndStudent(ctx, event.ID, sess.StudentID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ApplicantWorkspace{}, err
	}
	selectionAt, err := selectionResultsAt(ctx, event)
	if err != nil {
		return ApplicantWorkspace{}, err
	}
	var pendingAt *time.Time
	if date.Now(ctx).Before(selectionAt) {
		pendingAt = &selectionAt
	} else if app != nil {
		outcomeLabel, err := publishedSelectionLabel(ctx, app.ID)
		if err != nil {
			return ApplicantWorkspace{}, err
		}
		app.SelectionOutcome = outcomeLabel
	}
	var formVersion FormVersion
	if app != nil {
		formVersion, err = loadFormVersionByID(ctx, app.FormVersionID)
	} else {
		formVersion, err = latestFormVersion(ctx, event.ID)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ApplicantWorkspace{}, err
	}
	return ApplicantWorkspace{
		Event:       event,
		WindowOpen:  event.WindowOpen(ctx),
		Categories:  categories,
		Faculties:   faculties,
		FormVersion: formVersion,
		Application: app,
		Email:       sess.UniversityEmail,
		SelectionAt: pendingAt,
		TimeZone:    eventTimeZone(ctx, event.ID),
	}, nil
}

// selectionResultsAt adayın seçim sonucunu görebileceği an. Jam sonuçlarının yayın tarihinden ayrıdır;
// organizatör ayarlamadıysa kabuller kamp başlamadan kesinleştiği için eğitimlerin başlangıcıdır.
func selectionResultsAt(ctx context.Context, event PublicEventForApplication) (time.Time, error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value #>> '{}' FROM event_settings
		WHERE event_id = ? AND setting_key = ?`, event.ID, selectionResultsSetting)
	if errors.Is(err, sql.ErrNoRows) {
		return event.TrainingStartsAt, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	at, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return event.TrainingStartsAt, nil
	}
	return at, nil
}

func (b Basvuru) findByEventAndStudent(ctx context.Context, eventID, studentID int64) (*ApplicationDetail, error) {
	row, err := db.SelectOne[ApplicationDetail](ctx, `SELECT a.id, a.event_id, a.student_id, a.form_version_id,
		v.version_no AS form_version_no, a.category, a.status, a.created_at, a.updated_at, a.submitted_at,
		coalesce(d.full_name, 'Silinmiş kayıt') AS full_name, coalesce(d.phone, '') AS phone,
		coalesce(d.university_email, '') AS university_email, coalesce(d.student_number, '') AS student_number,
		d.faculty_id, d.department_id, d.faculty_name, d.department_name, d.class_year,
		coalesce(d.grade_average::text, '') AS grade_average, coalesce(d.transcript_file_id, 0) AS transcript_file_id
		FROM applications a
		JOIN application_private_details d ON d.application_id = a.id
		JOIN application_form_versions v ON v.id = a.form_version_id
		WHERE a.event_id = ? AND a.student_id = ?`, eventID, studentID)
	if err != nil {
		return nil, err
	}
	row.SelectionOutcome = "değerlendiriliyor"
	row.HasTranscript = row.TranscriptFileID > 0
	answers, err := loadApplicationAnswers(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	row.Answers = answers
	return &row, nil
}

func loadApplicationAnswers(ctx context.Context, applicationID int64) ([]ApplicationAnswerView, error) {
	rows, err := db.Select[ApplicationAnswerView](ctx, `SELECT ans.field_id, f.field_key, f.label, f.field_type, ans.value::text AS value_raw
		FROM application_answers ans
		JOIN application_form_fields f ON f.id = ans.field_id
		WHERE ans.application_id = ?
		ORDER BY f.sort_order, f.id`, applicationID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		var decoded any
		_ = json.Unmarshal([]byte(rows[i].ValueRaw), &decoded)
		rows[i].Value = decoded
	}
	return rows, nil
}

type storedTranscript struct {
	storageKey string
	sizeBytes  int64
	sha256     []byte
}

func storeTranscriptUpload(ctx context.Context, eventID int64, upload *web.Upload) (*storedTranscript, error) {
	if upload == nil {
		return nil, eventInput("transcript", "Transkript PDF dosyası zorunludur.")
	}
	if upload.Size <= 0 || upload.Size > models.MaxTranscriptBytes {
		return nil, eventInput("transcript", "Transkript dosyası en fazla 10 MB olabilir.")
	}
	if upload.ContentType() != "application/pdf" {
		return nil, eventInput("transcript", "Transkript geçerli bir PDF dosyası olmalıdır.")
	}
	birak, err := agirDosyaBaslat(ctx, "transcript")
	if err != nil {
		return nil, err
	}
	defer birak()
	f, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, models.MaxTranscriptBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > models.MaxTranscriptBytes {
		return nil, eventInput("transcript", "Transkript dosyası en fazla 10 MB olabilir.")
	}
	if err := inspectPDF(data, false, "transcript"); err != nil {
		return nil, err
	}

	sum := sha256.Sum256(data)
	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	key := fmt.Sprintf("transcripts/%d/%s.pdf", eventID, hex.EncodeToString(rnd[:]))
	if err := storage.From(ctx).Put(ctx, key, data); err != nil {
		return nil, err
	}
	return &storedTranscript{
		storageKey: key,
		sizeBytes:  int64(len(data)),
		sha256:     sum[:],
	}, nil
}

type validatedBaseFields struct {
	fullName       string
	studentNumber  string
	phone          string
	facultyID      int64
	departmentID   int64
	facultyName    string
	departmentName string
	classYear      int
	gradeAverage   string
	category       string
}

func validateBaseFields(ctx context.Context, eventID int64, input ApplicationInput, allowExistingFaculty, allowExistingDept int64) (validatedBaseFields, validation.Errors) {
	var errs validation.Errors
	out := validatedBaseFields{
		fullName:      strings.TrimSpace(input.FullName),
		studentNumber: strings.TrimSpace(input.StudentNumber),
		phone:         strings.TrimSpace(input.Phone),
		facultyID:     input.FacultyID,
		departmentID:  input.DepartmentID,
		classYear:     input.ClassYear,
		gradeAverage:  strings.TrimSpace(strings.ReplaceAll(input.GradeAverage, ",", ".")),
		category:      strings.TrimSpace(input.Category),
	}

	if out.fullName == "" || len([]rune(out.fullName)) > 150 {
		errs.Add("full_name", "Ad soyad 1 ile 150 karakter arasında olmalıdır.")
	}
	if !studentNumberFormat.MatchString(out.studentNumber) {
		errs.Add("student_number", "Geçerli bir öğrenci numarası girin (3-32 karakter).")
	}
	if len([]rune(out.phone)) < 7 || len([]rune(out.phone)) > 30 {
		errs.Add("phone", "Geçerli bir telefon numarası girin.")
	}
	if out.classYear < 1 || out.classYear > 6 {
		errs.Add("class_year", "Sınıf 1 ile 6 arasında olmalıdır.")
	}
	if !gpaFormat.MatchString(out.gradeAverage) {
		errs.Add("grade_average", "Genel not ortalaması 0.00 ile 4.00 arasında en fazla iki ondalık haneli olmalıdır.")
	} else if gpa, err := strconv.ParseFloat(out.gradeAverage, 64); err != nil || gpa < 0 || gpa > 4 {
		errs.Add("grade_average", "Genel not ortalaması 0.00 ile 4.00 arasında olmalıdır.")
	} else {
		out.gradeAverage = fmt.Sprintf("%.2f", gpa)
	}

	catExists, err := db.Table("event_quotas").Where("event_id", "=", eventID).Where("category", "=", out.category).Exists(ctx)
	if err != nil || !catExists {
		errs.Add("category", "Bu etkinlik için geçerli bir kategori seçin.")
	}

	dept, err := db.SelectOne[struct {
		FacultyName    string
		DepartmentName string
		FacultyActive  bool
		DeptActive     bool
	}](ctx, `SELECT f.name AS faculty_name, d.name AS department_name, f.is_active AS faculty_active, d.is_active AS dept_active
		FROM departments d JOIN faculties f ON f.id = d.faculty_id
		WHERE d.id = ? AND d.faculty_id = ?`, out.departmentID, out.facultyID)
	if err != nil {
		errs.Add("department_id", "Seçilen fakülte ve bölüm eşleşmiyor.")
	} else {
		sameAsBefore := allowExistingFaculty == out.facultyID && allowExistingDept == out.departmentID
		if !sameAsBefore && (!dept.FacultyActive || !dept.DeptActive) {
			errs.Add("department_id", "Seçilen fakülte veya bölüm aktif değil.")
		}
		out.facultyName = dept.FacultyName
		out.departmentName = dept.DepartmentName
	}

	return out, errs
}

func (b Basvuru) Create(ctx context.Context, info IstekBilgisi, slug string, sess ApplicantSession, input ApplicationInput) (int64, error) {
	event, err := b.findPublicEvent(ctx, slug)
	if err != nil {
		return 0, err
	}
	if !event.WindowOpen(ctx) {
		return 0, ErrApplicationWindowClosed
	}

	exists, err := db.Table("applications").Where("event_id", "=", event.ID).Where("student_id", "=", sess.StudentID).Exists(ctx)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, ErrApplicationExists
	}

	formVersion, err := latestFormVersion(ctx, event.ID)
	if err != nil {
		return 0, err
	}

	base, errs := validateBaseFields(ctx, event.ID, input, 0, 0)
	answers, ansErrs := validateDynamicAnswers(formVersion.Fields, input.Answers)
	for k, msgs := range ansErrs.All() {
		for _, m := range msgs {
			errs.Add(k, m)
		}
	}
	if input.Transcript == nil {
		errs.Add("transcript", "Transkript PDF dosyası zorunludur.")
	}
	if len(errs) > 0 {
		return 0, &ApplicationValidationError{Fields: errs}
	}

	stored, err := storeTranscriptUpload(ctx, event.ID, input.Transcript)
	if err != nil {
		return 0, err
	}

	var appID int64
	err = db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.Exec(tx, `UPDATE students SET student_number = ? WHERE id = ?`, base.studentNumber, sess.StudentID); err != nil {
			if db.IsUniqueViolation(err) {
				return eventInput("student_number", "Bu öğrenci numarası başka bir kayıtla eşleşiyor.")
			}
			return err
		}

		now := date.Now(tx)
		studentID := sess.StudentID
		fileID, err := insertFile(tx, fileRow{
			EventID:        event.ID,
			OwnerStudentID: &studentID,
			QuotaScope:     quotaScopePerson,
			StorageKey:     stored.storageKey,
			Visibility:     "private",
			MimeType:       "application/pdf",
			SizeBytes:      stored.sizeBytes,
			SHA256:         stored.sha256,
		}, "transcript")
		if err != nil {
			return err
		}

		appID, err = db.SelectOne[int64](tx, `INSERT INTO applications
			(event_id, student_id, form_version_id, category, status, created_at, updated_at, submitted_at)
			VALUES (?, ?, ?, ?, 'submitted', ?, ?, ?) RETURNING id`,
			event.ID, sess.StudentID, formVersion.ID, base.category, now, now, now)
		if db.IsUniqueViolation(err) {
			return ErrApplicationExists
		}
		if err != nil {
			return err
		}

		if _, err := db.Exec(tx, `INSERT INTO application_private_details
			(event_id, application_id, full_name, phone, university_email, student_number,
			 faculty_id, department_id, faculty_name, department_name, class_year, grade_average,
			 transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CAST(? AS numeric(3,2)), ?, 'private', 'application/pdf', ?)`,
			event.ID, appID, base.fullName, base.phone, sess.UniversityEmail, base.studentNumber,
			base.facultyID, base.departmentID, base.facultyName, base.departmentName, base.classYear, base.gradeAverage,
			fileID, stored.sizeBytes); err != nil {
			return err
		}

		for fieldID, jsonVal := range answers {
			if _, err := db.Exec(tx, `INSERT INTO application_answers (application_id, form_version_id, field_id, value)
				VALUES (?, ?, ?, CAST(? AS jsonb))`, appID, formVersion.ID, fieldID, jsonVal); err != nil {
				return err
			}
		}

		verNo := formVersion.VersionNo
		if err := auditScoped(tx, info, nil, &appID, &event.ID, "basvuru_olusturuldu", "application", nil,
			&AuditState{
				ApplicationStatus: models.ApplicationSubmitted,
				Category:          base.category,
				FormVersion:       &verNo,
				FileID:            &fileID,
			}); err != nil {
			return err
		}

		return queueConfirmationMail(tx, event, sess.UniversityEmail, false)
	})
	if err != nil {
		discardUpload(ctx, stored.storageKey)
		return 0, err
	}
	return appID, nil
}

func (b Basvuru) Update(ctx context.Context, info IstekBilgisi, slug string, sess ApplicantSession, input ApplicationInput) error {
	event, err := b.findPublicEvent(ctx, slug)
	if err != nil {
		return err
	}
	if !event.WindowOpen(ctx) {
		return ErrApplicationWindowClosed
	}

	existing, err := b.findByEventAndStudent(ctx, event.ID, sess.StudentID)
	if err != nil {
		return err
	}
	formVersion, err := loadFormVersionByID(ctx, existing.FormVersionID)
	if err != nil {
		return err
	}

	base, errs := validateBaseFields(ctx, event.ID, input, existing.FacultyID, existing.DepartmentID)
	answers, ansErrs := validateDynamicAnswers(formVersion.Fields, input.Answers)
	for k, msgs := range ansErrs.All() {
		for _, m := range msgs {
			errs.Add(k, m)
		}
	}
	if len(errs) > 0 {
		return &ApplicationValidationError{Fields: errs}
	}

	var stored *storedTranscript
	if input.Transcript != nil {
		stored, err = storeTranscriptUpload(ctx, event.ID, input.Transcript)
		if err != nil {
			return err
		}
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
		lockedStatus, err := db.SelectOne[string](tx, `SELECT status FROM applications WHERE id = ? FOR UPDATE`, existing.ID)
		if err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE students SET student_number = ? WHERE id = ?`, base.studentNumber, sess.StudentID); err != nil {
			if db.IsUniqueViolation(err) {
				return eventInput("student_number", "Bu öğrenci numarası başka bir kayıtla eşleşiyor.")
			}
			return err
		}

		now := date.Now(tx)
		// Eşzamanlı güncelleme eski dosyayı silmiş olabilir; güncel kimlik kilit altında okunur.
		transcriptFileID, err := db.SelectOne[int64](tx, `SELECT transcript_file_id FROM application_private_details
			WHERE application_id = ?`, existing.ID)
		if err != nil {
			return err
		}
		oldFileID := transcriptFileID
		var transcriptSize int64
		changed := changedFieldNames(existing, base, stored != nil)

		if stored != nil {
			studentID := sess.StudentID
			transcriptFileID, err = insertFile(tx, fileRow{
				EventID:        event.ID,
				OwnerStudentID: &studentID,
				QuotaScope:     quotaScopePerson,
				StorageKey:     stored.storageKey,
				Visibility:     "private",
				MimeType:       "application/pdf",
				SizeBytes:      stored.sizeBytes,
				SHA256:         stored.sha256,
				ReplacesID:     oldFileID,
			}, "transcript")
			if err != nil {
				return err
			}
			transcriptSize = stored.sizeBytes
		} else {
			transcriptSize, err = db.SelectOne[int64](tx, `SELECT size_bytes FROM files WHERE id = ?`, transcriptFileID)
			if err != nil {
				return err
			}
		}

		// Puan başvurulan kategoriye verilir; kategori değişirse başvuru yeniden puanlanır.
		stale, err := db.Select[int64](tx, `DELETE FROM application_scores s USING applications a
			WHERE a.id = ? AND s.application_id = a.id AND a.category <> ? RETURNING s.id`, existing.ID, base.category)
		if err != nil {
			return err
		}
		if len(stale) > 0 {
			if err := auditScoped(tx, info, nil, &existing.ID, &event.ID, "basvuru_puanlari_sifirlandi", "application",
				nil, &AuditState{Category: base.category}); err != nil {
				return err
			}
		}

		if _, err := db.Exec(tx, `UPDATE applications SET category = ?, status = 'submitted',
			submitted_at = COALESCE(submitted_at, ?), updated_at = ? WHERE id = ?`,
			base.category, now, now, existing.ID); err != nil {
			return err
		}

		if _, err := db.Exec(tx, `UPDATE application_private_details
			SET full_name = ?, phone = ?, student_number = ?, faculty_id = ?, department_id = ?,
			    faculty_name = ?, department_name = ?, class_year = ?, grade_average = CAST(? AS numeric(3,2)),
			    transcript_file_id = ?, transcript_size_bytes = ?
			WHERE application_id = ?`,
			base.fullName, base.phone, base.studentNumber, base.facultyID, base.departmentID,
			base.facultyName, base.departmentName, base.classYear, base.gradeAverage,
			transcriptFileID, transcriptSize, existing.ID); err != nil {
			return err
		}
		if stored != nil {
			if err := QueueFileDeletion(tx, event.ID, oldFileID); err != nil {
				return err
			}
		}

		if _, err := db.Exec(tx, `DELETE FROM application_answers WHERE application_id = ?`, existing.ID); err != nil {
			return err
		}
		for fieldID, jsonVal := range answers {
			if _, err := db.Exec(tx, `INSERT INTO application_answers (application_id, form_version_id, field_id, value)
				VALUES (?, ?, ?, CAST(? AS jsonb))`, existing.ID, existing.FormVersionID, fieldID, jsonVal); err != nil {
				return err
			}
		}

		if err := auditScoped(tx, info, nil, &existing.ID, &event.ID, "basvuru_guncellendi", "application",
			&AuditState{ApplicationStatus: lockedStatus, Category: existing.Category},
			&AuditState{
				ApplicationStatus: models.ApplicationSubmitted,
				Category:          base.category,
				ChangedFields:     changed,
				FileID:            &transcriptFileID,
			}); err != nil {
			return err
		}

		return queueConfirmationMail(tx, event, sess.UniversityEmail, true)
	})
	if err != nil && stored != nil {
		discardUpload(ctx, stored.storageKey)
	}
	if err == nil && stored != nil {
		// Silinemezse kuyrukta kalır ve günlük görev yeniden dener.
		_ = ProcessFileDeletions(ctx)
	}
	return err
}

func changedFieldNames(before *ApplicationDetail, after validatedBaseFields, newTranscript bool) []string {
	var fields []string
	if before.FullName != after.fullName {
		fields = append(fields, "full_name")
	}
	if before.StudentNumber != after.studentNumber {
		fields = append(fields, "student_number")
	}
	if before.Phone != after.phone {
		fields = append(fields, "phone")
	}
	if before.FacultyID != after.facultyID {
		fields = append(fields, "faculty_id")
	}
	if before.DepartmentID != after.departmentID {
		fields = append(fields, "department_id")
	}
	if before.ClassYear != after.classYear {
		fields = append(fields, "class_year")
	}
	if before.GradeAverage != after.gradeAverage {
		fields = append(fields, "grade_average")
	}
	if before.Category != after.category {
		fields = append(fields, "category")
	}
	if newTranscript {
		fields = append(fields, "transcript")
	}
	slices.Sort(fields)
	return fields
}

func (b Basvuru) Withdraw(ctx context.Context, info IstekBilgisi, slug string, sess ApplicantSession) error {
	event, err := b.findPublicEvent(ctx, slug)
	if err != nil {
		return err
	}
	if !event.WindowOpen(ctx) {
		return ErrApplicationWindowClosed
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.SelectOne[struct {
			ID     int64
			Status string
		}](tx, `SELECT id, status FROM applications WHERE event_id = ? AND student_id = ? FOR UPDATE`, event.ID, sess.StudentID)
		if err != nil {
			return err
		}
		if row.Status == models.ApplicationWithdrawn {
			return nil
		}
		if _, err := db.Exec(tx, `UPDATE applications SET status = 'withdrawn', updated_at = ? WHERE id = ?`, date.Now(tx), row.ID); err != nil {
			return err
		}
		return auditScoped(tx, info, nil, &row.ID, &event.ID, "basvuru_geri_cekildi", "application",
			&AuditState{ApplicationStatus: row.Status},
			&AuditState{ApplicationStatus: models.ApplicationWithdrawn})
	})
}

func queueConfirmationMail(tx context.Context, event PublicEventForApplication, email string, updated bool) error {
	base := strings.TrimRight(config.From(tx).App.URL, "/")
	link := base + "/etkinlikler/" + event.Slug + "/basvuru"
	msg := ApplicantConfirmationMail{EventName: event.Name, Updated: updated, StatusLink: link}
	queueCtx := db.From(tx).AsCommitted().Context(tx)
	return laravelmail.To(laravelmail.Addr(email)).OnConnection(IdentityQueue).Queue(queueCtx, msg)
}

func (Basvuru) ListForEvent(ctx context.Context, eventID int64, category, status string, beforeID int64) (models.Event, []ApplicationListItem, []string, error) {
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return event, nil, nil, err
	}
	categories, err := db.Select[string](ctx, `SELECT category FROM event_quotas WHERE event_id = ? ORDER BY category`, eventID)
	if err != nil {
		return event, nil, nil, err
	}
	var args []any
	query := `SELECT a.id, coalesce(d.full_name, 'Silinmiş kayıt') AS full_name, coalesce(d.student_number, '') AS student_number,
		a.category, a.status, d.faculty_name, d.department_name, d.class_year,
		coalesce(d.grade_average::text, '') AS grade_average, a.submitted_at
		FROM applications a JOIN application_private_details d ON d.application_id = a.id
		WHERE a.event_id = ?`
	args = append(args, eventID)
	if category != "" {
		query += ` AND a.category = ?`
		args = append(args, category)
	}
	if status != "" {
		query += ` AND a.status = ?`
		args = append(args, status)
	}
	if beforeID > 0 {
		query += ` AND a.id < ?`
		args = append(args, beforeID)
	}
	query += ` ORDER BY a.id DESC LIMIT ?`
	args = append(args, ApplicationPageSize+1)

	rows, err := db.Select[ApplicationListItem](ctx, query, args...)
	return event, rows, categories, err
}

func (Basvuru) DetailForEvent(ctx context.Context, eventID, applicationID int64) (models.Event, ApplicationDetail, bool, error) {
	event, err := (Etkinlik{}).Find(ctx, eventID)
	if err != nil {
		return event, ApplicationDetail{}, false, err
	}
	row, err := db.SelectOne[ApplicationDetail](ctx, `SELECT a.id, a.event_id, a.student_id, a.form_version_id,
		v.version_no AS form_version_no, a.category, a.status, a.created_at, a.updated_at, a.submitted_at,
		coalesce(d.full_name, 'Silinmiş kayıt') AS full_name, coalesce(d.phone, '') AS phone,
		coalesce(d.university_email, '') AS university_email, coalesce(d.student_number, '') AS student_number,
		d.faculty_id, d.department_id, d.faculty_name, d.department_name, d.class_year,
		coalesce(d.grade_average::text, '') AS grade_average, coalesce(d.transcript_file_id, 0) AS transcript_file_id
		FROM applications a
		JOIN application_private_details d ON d.application_id = a.id
		JOIN application_form_versions v ON v.id = a.form_version_id
		WHERE a.event_id = ? AND a.id = ?`, eventID, applicationID)
	if err != nil {
		return event, row, false, err
	}
	row.SelectionOutcome = "değerlendiriliyor"
	row.HasTranscript = row.TranscriptFileID > 0
	row.Answers, err = loadApplicationAnswers(ctx, row.ID)
	if err != nil {
		return event, row, false, err
	}
	canDownload, err := models.IsEventOrganizer(ctx, models.CurrentUser(ctx), eventID)
	return event, row, canDownload, err
}

// ResolveTranscriptForDownload yalnız başvuru sahibine veya ilgili etkinliğin aktif organizatörüne izin verir.
// Etkinliğe organizer atanmamış sistem yöneticisi dahil diğer herkes sql.ErrNoRows (404) alır.
func (Basvuru) ResolveTranscriptForDownload(r *web.Request, expectedEventID, applicationID int64) (string, error) {
	row, err := db.SelectOne[struct {
		EventID    int64
		StudentID  int64
		FileID     int64
		StorageKey string
	}](r, `SELECT a.event_id, a.student_id, f.id AS file_id, f.storage_key
		FROM applications a
		JOIN application_private_details d ON d.application_id = a.id
		JOIN files f ON f.id = d.transcript_file_id AND f.event_id = a.event_id
		WHERE a.id = ? AND f.visibility = 'private'`, applicationID)
	if err != nil {
		return "", err
	}
	if expectedEventID > 0 && row.EventID != expectedEventID {
		return "", sql.ErrNoRows
	}

	if auth.ID(r) != "" {
		user := models.CurrentUser(r)
		allowed, err := models.IsEventOrganizer(r, user, row.EventID)
		if err != nil {
			return "", err
		}
		if allowed {
			info := Istekten(r)
			if err := auditScoped(r, info, &user.ID, &row.FileID, &row.EventID, "transkript_indirildi", "file", nil,
				&AuditState{FileID: &row.FileID}); err != nil {
				return "", err
			}
			return row.StorageKey, nil
		}
	}

	if sess, ok := CurrentApplicantSession(r); ok && sess.EventID == row.EventID && sess.StudentID == row.StudentID {
		return row.StorageKey, nil
	}
	if own, ok, err := (Basvuru{}).AccountApplicant(r, row.EventID); err != nil {
		return "", err
	} else if ok && own.StudentID == row.StudentID {
		return row.StorageKey, nil
	}

	return "", sql.ErrNoRows
}
