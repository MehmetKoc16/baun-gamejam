package seeders

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Tarihler yükleme anına göre kurulur; adlarda yıl ya da mevsim olursa takvimle çelişir.
const (
	demoSlugA = "baun-game-jam-3"
	demoSlugB = "baun-game-jam-2"
	demoSlugC = "baun-game-jam-1"
)

type demoUserSpec struct {
	Key           string
	Name          string
	Email         string
	IsSystemAdmin bool
	Category      string
	StudentNo     string
	Phone         string
	ClassYear     int
	GPA           string
}

type demoUsers struct {
	Admin        models.User
	OrgMali      models.User
	OrgGenel     models.User
	Instructor   models.User
	Assistant    models.User
	Judge1       models.User
	Judge2       models.User
	Visitor      models.User
	Applicants   []models.User
	Participants []models.User
	SpecsByID    map[int64]demoUserSpec
}

type demoDept struct {
	FacultyID      int64
	DepartmentID   int64
	FacultyName    string
	DepartmentName string
}

func seedOrnekVeri(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "fakulteler"); err != nil {
		return err
	}

	existingCount, err := db.SelectOne[int](ctx, `SELECT COUNT(*)::int FROM events WHERE slug IN (?, ?, ?)`,
		demoSlugA, demoSlugB, demoSlugC)
	if err != nil {
		return err
	}
	if existingCount == 3 {
		return nil
	}

	rawPassword, generated, err := resolveDemoPassword()
	if err != nil {
		return err
	}
	passwordHash, err := hash.Make(ctx, rawPassword)
	if err != nil {
		return err
	}

	users, err := ensureDemoUsers(ctx, passwordHash)
	if err != nil {
		return err
	}
	if err := seedDemoProfiles(ctx, users); err != nil {
		return fmt.Errorf("demo profilleri: %w", err)
	}
	depts, err := loadDemoDepartments(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx).UTC().Truncate(time.Second)

	eventAID, err := seedEventA(ctx, now, users, depts)
	if err != nil {
		return fmt.Errorf("etkinlik A: %w", err)
	}
	eventBID, err := seedEventB(ctx, now, users, depts)
	if err != nil {
		return fmt.Errorf("etkinlik B: %w", err)
	}
	if _, err := seedEventC(ctx, now, users, depts); err != nil {
		return fmt.Errorf("etkinlik C: %w", err)
	}

	// Kabul 20 demosu: Etkinlik C arşivlendikten sonra Etkinlik A ve B'nin temasını değiştirerek
	// yeni tema sürümlerinin eski arşivi etkilemediğini göster.
	orgMaliCtx := asUser(ctx, users.OrgMali)
	if _, err := services.From(ctx).GorselTema.Save(orgMaliCtx, eventAID, services.VisualThemeInput{
		PrimaryColor:    "#047857",
		AccentColor:     "#0d9488",
		BackgroundColor: "#f0fdf4",
		TextColor:       "#052e16",
		FontFamily:      "sans",
		Layout:          "vitrin",
	}, services.IstekBilgisi{}); err != nil {
		return fmt.Errorf("etkinlik A yeni tema: %w", err)
	}
	if _, err := services.From(ctx).GorselTema.Save(orgMaliCtx, eventBID, services.VisualThemeInput{
		PrimaryColor:    "#6d28d9",
		AccentColor:     "#9333ea",
		BackgroundColor: "#faf5ff",
		TextColor:       "#1e1b4b",
		FontFamily:      "mono",
		Layout:          "kompakt",
	}, services.IstekBilgisi{}); err != nil {
		return fmt.Errorf("etkinlik B yeni tema: %w", err)
	}

	if generated {
		_, _ = fmt.Fprintf(os.Stdout, "Demo hesap parolası (DEMO_PAROLA tanımlı değil): %s\n", rawPassword)
	}
	return nil
}

func resolveDemoPassword() (string, bool, error) {
	if raw := strings.TrimSpace(os.Getenv("DEMO_PAROLA")); raw != "" {
		return raw, false, nil
	}
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", false, err
	}
	out := make([]byte, 16)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), true, nil
}

func asUser(ctx context.Context, u models.User) context.Context {
	cp := u
	return auth.WithUser(ctx, &cp)
}

func demoUserSpecs() []demoUserSpec {
	specs := []demoUserSpec{
		{Key: "admin", Name: "Defne Yılmaz", Email: "yonetici@ornek.edu.tr", IsSystemAdmin: true},
		{Key: "org_mali", Name: "Kerem Kaya", Email: "org.mali@ornek.edu.tr"},
		{Key: "org_genel", Name: "Selin Demir", Email: "org.genel@ornek.edu.tr"},
		{Key: "instructor", Name: "Mert Aydın", Email: "egitmen@ornek.edu.tr"},
		{Key: "assistant", Name: "Zeynep Çelik", Email: "yardimci.egitmen@ornek.edu.tr"},
		{Key: "judge1", Name: "Barış Öztürk", Email: "juri1@ornek.edu.tr"},
		{Key: "judge2", Name: "Ece Şahin", Email: "juri2@ornek.edu.tr"},
		{Key: "visitor", Name: "Cem Arslan", Email: "ziyaretci@ornek.edu.tr"},
		{Key: "applicant1", Name: "Beren Koç", Email: "basvuran1@ornek.edu.tr", Category: "programci", StudentNo: "2026000201", Phone: "5550000201", ClassYear: 3, GPA: "3.45"},
		{Key: "applicant2", Name: "Emir Acar", Email: "basvuran2@ornek.edu.tr", Category: "tasarimci", StudentNo: "2026000202", Phone: "5550000202", ClassYear: 2, GPA: "3.20"},
		{Key: "applicant3", Name: "Duru Polat", Email: "basvuran3@ornek.edu.tr", Category: "ses", StudentNo: "2026000203", Phone: "5550000203", ClassYear: 4, GPA: "3.60"},
	}

	participantNames := []string{
		"Arda Yıldız", "Elif Korkmaz", "Kaan Özdemir", "Miray Çetin",
		"Yusuf Şimşek", "Nehir Aksoy", "Ege Karahan", "İrem Doğan",
		"Caner Bulut", "Sude Kurt", "Umut Kılıç", "Melis Aslan",
		"Doruk Yücel", "Azra Tekin", "Oğuz Eren", "Lara Güneş",
		"Tuna Yalçın", "Ceren Koçak", "Rüzgar Özer", "Ada Sezer",
		"Berat Kaplan", "Nisa Çakır", "Poyraz Ateş", "İpek Yavuz",
	}

	for i, name := range participantNames {
		num := i + 1
		category := "programci"
		if num >= 13 && num <= 18 {
			category = "tasarimci"
		} else if num >= 19 {
			category = "ses"
		}
		specs = append(specs, demoUserSpec{
			Key:       fmt.Sprintf("participant%02d", num),
			Name:      name,
			Email:     fmt.Sprintf("katilimci%02d@ornek.edu.tr", num),
			Category:  category,
			StudentNo: fmt.Sprintf("20260001%02d", num),
			Phone:     fmt.Sprintf("55500001%02d", num),
			ClassYear: (i % 4) + 1,
			GPA:       fmt.Sprintf("%.2f", 2.75+float64(i%10)*0.11),
		})
	}
	return specs
}

func ensureDemoUsers(ctx context.Context, passwordHash string) (demoUsers, error) {
	now := date.Now(ctx)
	res := demoUsers{SpecsByID: make(map[int64]demoUserSpec)}

	for _, sp := range demoUserSpecs() {
		if _, err := db.Exec(ctx, `INSERT INTO users
			(name, email, email_verified_at, password, is_system_admin, is_active, activated_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, true, ?, ?, ?)
			ON CONFLICT (email) DO NOTHING`,
			sp.Name, sp.Email, now, passwordHash, sp.IsSystemAdmin, now, now, now); err != nil {
			return res, err
		}
		u, err := db.SelectOne[models.User](ctx, `SELECT id, name, email, email_verified_at, password,
			remember_token, is_active, is_system_admin, activated_at, created_at, updated_at
			FROM users WHERE email = ?`, sp.Email)
		if err != nil {
			return res, err
		}
		res.SpecsByID[u.ID] = sp

		switch {
		case sp.Key == "admin":
			res.Admin = u
		case sp.Key == "org_mali":
			res.OrgMali = u
		case sp.Key == "org_genel":
			res.OrgGenel = u
		case sp.Key == "instructor":
			res.Instructor = u
		case sp.Key == "assistant":
			res.Assistant = u
		case sp.Key == "judge1":
			res.Judge1 = u
		case sp.Key == "judge2":
			res.Judge2 = u
		case sp.Key == "visitor":
			res.Visitor = u
		case strings.HasPrefix(sp.Key, "applicant"):
			res.Applicants = append(res.Applicants, u)
		case strings.HasPrefix(sp.Key, "participant"):
			res.Participants = append(res.Participants, u)
		}
	}
	return res, nil
}

func loadDemoDepartments(ctx context.Context) ([]demoDept, error) {
	rows, err := db.Select[demoDept](ctx, `SELECT f.id AS faculty_id, d.id AS department_id,
		f.name AS faculty_name, d.name AS department_name
		FROM departments d JOIN faculties f ON f.id = d.faculty_id
		WHERE f.is_active AND d.is_active ORDER BY f.id, d.id`)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("aktif fakülte ve bölüm bulunamadı")
	}
	return rows, nil
}

func ensureDemoStudent(ctx context.Context, user models.User, sp demoUserSpec, verifiedAt time.Time) (int64, error) {
	if _, err := db.Exec(ctx, `INSERT INTO students (user_id, student_number, university_email, email_verified_at)
		VALUES (?, ?, ?, ?) ON CONFLICT (university_email) DO NOTHING`,
		user.ID, sp.StudentNo, user.Email, verifiedAt); err != nil {
		return 0, err
	}
	return db.SelectOne[int64](ctx, `SELECT id FROM students WHERE university_email = ?`, user.Email)
}

func makeDemoPDF() []byte {
	return []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
}

// demoImage gorseller/ klasöründeki hazır bir görseli yüklenmiş dosya gibi verir.
func demoImage(name string) (*web.Upload, func(), error) {
	data, err := demoImageFiles.ReadFile("gorseller/" + name)
	if err != nil {
		return nil, nil, err
	}
	contentType := "image/jpeg"
	if strings.HasSuffix(name, ".png") {
		contentType = "image/png"
	}
	return makeUpload(name, contentType, data)
}

func makeUpload(filename, contentType string, data []byte) (*web.Upload, func(), error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	h.Set("Content-Type", contentType)
	part, err := writer.CreatePart(h)
	if err != nil {
		return nil, nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, nil, err
	}

	httpReq := httptest.NewRequest("POST", "/", &body)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	r := web.NewRequest(httpReq)
	type uploadForm struct {
		File *web.Upload `json:"file"`
	}
	form, err := r.Bind[uploadForm]()
	if err != nil {
		return nil, nil, err
	}
	if form.File == nil {
		return nil, nil, fmt.Errorf("yükleme nesnesi oluşturulamadı")
	}
	cleanup := func() {
		_ = os.Remove(form.File.Path())
	}
	return form.File, cleanup, nil
}

func seedEventBaseRoles(ctx context.Context, adminCtx context.Context, eventID int64, users demoUsers) error {
	svc := services.From(ctx).Etkinlik
	roles := []struct {
		email string
		role  string
	}{
		{users.OrgMali.Email, models.EventOrganizer},
		{users.OrgGenel.Email, models.EventOrganizer},
		{users.Instructor.Email, models.EventInstructor},
		{users.Assistant.Email, models.EventAssistantInstructor},
		{users.Judge1.Email, models.EventJudge},
		{users.Judge2.Email, models.EventJudge},
		{users.Visitor.Email, "visitor"},
	}
	for _, r := range roles {
		if err := svc.Grant(adminCtx, eventID, r.email, r.role); err != nil {
			return err
		}
	}
	return svc.SaveSetting(adminCtx, eventID, "mali_yetkili_kullanicilar", fmt.Sprintf("[%d]", users.OrgMali.ID))
}

func seedEventA(ctx context.Context, now time.Time, users demoUsers, depts []demoDept) (int64, error) {
	if id, err := db.SelectOne[int64](ctx, `SELECT id FROM events WHERE slug = ?`, demoSlugA); err == nil {
		return id, nil
	}

	svc := services.From(ctx)
	adminCtx := asUser(ctx, users.Admin)
	orgCtx := asUser(ctx, users.OrgMali)

	eventID, err := svc.Etkinlik.Create(adminCtx, models.Event{
		Slug:           demoSlugA,
		Name:           "3. BAÜN Game Jam",
		EventYear:      now.Year(),
		Description:    "48 saatlik oyun geliştirme maratonu ve öncesi 5 günlük yoğun eğitim kampı. Başvurular tüm bölümlere açıktır.",
		Location:       "BAÜN Çağış Yerleşkesi, Mühendislik Fakültesi",
		ContactDetails: "gamejam-iletisim@ornek.edu.tr",
		Rules:          "Özgün içerik üretimi esastır. Takımlar 3–5 kişiden oluşur ve oyunlar son teslim saatine kadar yüklenir.",
		Visibility:     models.EventPublic,
		EventDates: models.EventDates{
			ApplicationOpensAt:  now.AddDate(0, 0, -5),
			ApplicationClosesAt: now.AddDate(0, 0, 14),
			TrainingStartsAt:    now.AddDate(0, 0, 20),
			TrainingEndsAt:      now.AddDate(0, 0, 25),
			JamStartsAt:         now.AddDate(0, 0, 27),
			SubmissionClosesAt:  now.AddDate(0, 0, 29),
			ResultsPublishAt:    now.AddDate(0, 0, 32),
		},
	})
	if err != nil {
		return 0, err
	}

	if err := seedEventBaseRoles(ctx, adminCtx, eventID, users); err != nil {
		return 0, err
	}
	for _, appUser := range users.Applicants {
		if err := svc.Etkinlik.Grant(adminCtx, eventID, appUser.Email, "applicant"); err != nil {
			return 0, err
		}
	}

	settings := map[string]string{
		"saat_dilimi":            `"Europe/Istanbul"`,
		"izinli_eposta_alanlari": `["ornek.edu.tr"]`,
		"oncelikli_siniflar":     `[2, 3]`,
		"yedek_sayisi":           `5`,
		"takim_boyutu":           `{"min":3,"max":5}`,
		"notlar_paylasimli":      `true`,
	}
	for k, v := range settings {
		if err := svc.Etkinlik.SaveSetting(orgCtx, eventID, k, v); err != nil {
			return 0, err
		}
	}

	quotas := map[string]int32{"programci": 12, "tasarimci": 6, "ses": 6}
	for cat, capVal := range quotas {
		if err := svc.Etkinlik.SaveQuota(orgCtx, eventID, cat, capVal); err != nil {
			return 0, err
		}
	}

	if _, err := svc.Basvuru.PublishFormVersion(orgCtx, eventID, []services.FormFieldInput{
		{FieldKey: "github", Label: "GitHub profili", FieldType: models.FieldTypeURL, IsRequired: false, SortOrder: 1},
		{FieldKey: "portfolyo", Label: "Portfolyo bağlantısı", FieldType: models.FieldTypeURL, IsRequired: false, SortOrder: 2},
		{FieldKey: "oyun_motoru", Label: "Tercih edilen oyun motoru", FieldType: models.FieldTypeChoice, IsRequired: true, SortOrder: 3, Choices: []string{"Godot", "Unity", "Unreal Engine", "Diğer"}},
		{FieldKey: "deneyim", Label: "Önceki oyun geliştirme deneyimi", FieldType: models.FieldTypeText, IsRequired: true, SortOrder: 4},
		{FieldKey: "motivasyon", Label: "Katılım motivasyonu", FieldType: models.FieldTypeText, IsRequired: true, SortOrder: 5},
	}); err != nil {
		return 0, err
	}

	if _, err := svc.Degerlendirme.PublishCriteria(orgCtx, eventID, []services.CriterionInput{
		{Key: "teknik_yeterlilik", Label: "Teknik Yeterlilik", MaxScore: "100", Weight: "40"},
		{Key: "portfolyo_deneyim", Label: "Portfolyo ve Deneyim", MaxScore: "100", Weight: "35"},
		{Key: "motivasyon_uyum", Label: "Motivasyon ve Ekip Uyumu", MaxScore: "100", Weight: "25"},
	}); err != nil {
		return 0, err
	}

	if _, err := svc.GorselTema.Save(orgCtx, eventID, services.VisualThemeInput{
		PrimaryColor:    "#1d4ed8",
		AccentColor:     "#0369a1",
		BackgroundColor: "#ffffff",
		TextColor:       "#111827",
		FontFamily:      "sans",
		Layout:          "klasik",
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	if err := svc.Etkinlik.Transition(orgCtx, eventID, models.EventPublished); err != nil {
		return 0, err
	}
	if err := seedEventAOperations(ctx, eventID, now, users); err != nil {
		return 0, err
	}
	if err := seedEventFAQs(ctx, eventID, users, demoFAQsA); err != nil {
		return 0, err
	}

	engines := []string{"Godot", "Unity", "Godot"}
	var firstAppID int64
	for i, appUser := range users.Applicants {
		sp := users.SpecsByID[appUser.ID]
		dept := depts[i%len(depts)]
		studentID, err := ensureDemoStudent(ctx, appUser, sp, now.Add(-48*time.Hour))
		if err != nil {
			return 0, err
		}
		upload, cleanup, err := makeUpload("transkript.pdf", "application/pdf", makeDemoPDF())
		if err != nil {
			return 0, err
		}
		appID, err := svc.Basvuru.Create(ctx, services.IstekBilgisi{}, demoSlugA, services.ApplicantSession{
			EventID:         eventID,
			StudentID:       studentID,
			UniversityEmail: appUser.Email,
		}, services.ApplicationInput{
			FullName:      appUser.Name,
			StudentNumber: sp.StudentNo,
			Phone:         sp.Phone,
			FacultyID:     dept.FacultyID,
			DepartmentID:  dept.DepartmentID,
			ClassYear:     sp.ClassYear,
			GradeAverage:  sp.GPA,
			Category:      sp.Category,
			Answers: map[string]any{
				"github":      fmt.Sprintf("https://github.com/baun-demo-aday-%d", i+1),
				"portfolyo":   fmt.Sprintf("https://ornek.edu.tr/portfolyo/aday-%d", i+1),
				"oyun_motoru": engines[i%len(engines)],
				"deneyim":     "İki küçük prototip geliştirdim ve üniversite kulübü atölyelerine katıldım.",
				"motivasyon":  "Disiplinlerarası bir takımla 48 saatte oynanabilir bir oyun üretmek istiyorum.",
			},
			Transcript: upload,
		})
		cleanup()
		if err != nil {
			return 0, err
		}
		if i == 0 {
			firstAppID = appID
		}
	}

	// İlk başvuru değerlendirilmiş olsun (diğerleri değerlendirme bekliyor).
	_, groups, _, err := svc.Degerlendirme.CriteriaVersions(orgCtx, eventID)
	if err != nil {
		return 0, err
	}
	if len(groups) > 0 && firstAppID > 0 {
		scores := make([]services.ScoreInput, 0, len(groups[0].Criteria))
		sampleVals := []string{"88", "82", "90"}
		for i, c := range groups[0].Criteria {
			scores = append(scores, services.ScoreInput{
				CriterionID: c.ID,
				Score:       sampleVals[i%len(sampleVals)],
			})
		}
		if err := svc.Degerlendirme.SaveScores(orgCtx, eventID, firstAppID, scores); err != nil {
			return 0, err
		}
		if err := svc.Degerlendirme.AddNote(orgCtx, eventID, firstAppID, "Güçlü teknik altyapı ve net portfolyo örnekleri."); err != nil {
			return 0, err
		}
	}

	return eventID, nil
}

// seedHistoricalApplications geçmiş tarihli (başvuru penceresi kapanmış) etkinlikler için
// doğrudan başvuru + transkript satırları yazar; ardından seçim ve kabul servislerle yürütülür.
func seedHistoricalApplications(ctx context.Context, eventID int64, submittedAt time.Time, participants []models.User, specs map[int64]demoUserSpec, depts []demoDept) error {
	formVersionID, err := db.SelectOne[int64](ctx, `SELECT id FROM application_form_versions WHERE event_id = ? ORDER BY version_no DESC LIMIT 1`, eventID)
	if err != nil {
		return err
	}
	pdfData := makeDemoPDF()
	pdfSum := sha256.Sum256(pdfData)

	for i, u := range participants {
		sp := specs[u.ID]
		dept := depts[i%len(depts)]
		studentID, err := ensureDemoStudent(ctx, u, sp, submittedAt.Add(-time.Hour))
		if err != nil {
			return err
		}
		var rnd [16]byte
		if _, err := rand.Read(rnd[:]); err != nil {
			return err
		}
		storageKey := fmt.Sprintf("transcripts/%d/demo-%s.pdf", eventID, hex.EncodeToString(rnd[:]))
		if err := storage.From(ctx).Put(ctx, storageKey, pdfData); err != nil {
			return err
		}
		fileID, err := db.SelectOne[int64](ctx, `INSERT INTO files
			(event_id, owner_student_id, quota_scope, storage_key, visibility, mime_type, size_bytes, sha256, created_at)
			VALUES (?, ?, 'kisi', ?, 'private', 'application/pdf', ?, ?, ?) RETURNING id`,
			eventID, studentID, storageKey, int64(len(pdfData)), pdfSum[:], submittedAt)
		if err != nil {
			return err
		}
		appID, err := db.SelectOne[int64](ctx, `INSERT INTO applications
			(event_id, student_id, form_version_id, category, status, created_at, updated_at, submitted_at)
			VALUES (?, ?, ?, ?, 'submitted', ?, ?, ?) RETURNING id`,
			eventID, studentID, formVersionID, sp.Category, submittedAt, submittedAt, submittedAt)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `INSERT INTO application_private_details
			(event_id, application_id, full_name, phone, university_email, student_number,
			 faculty_id, department_id, faculty_name, department_name, class_year, grade_average,
			 transcript_file_id, transcript_visibility, transcript_mime, transcript_size_bytes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CAST(? AS numeric(3,2)), ?, 'private', 'application/pdf', ?)`,
			eventID, appID, u.Name, sp.Phone, u.Email, sp.StudentNo,
			dept.FacultyID, dept.DepartmentID, dept.FacultyName, dept.DepartmentName, sp.ClassYear, sp.GPA,
			fileID, int64(len(pdfData))); err != nil {
			return err
		}
	}
	return nil
}
