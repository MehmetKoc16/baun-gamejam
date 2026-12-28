package seeders

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/services"
)

type seededTeam struct {
	ID      int64
	Name    string
	Members []models.User
}

func loadEventTeamsWithMembers(ctx context.Context, eventID int64, usersByID map[int64]models.User) ([]seededTeam, error) {
	teamRows, err := db.Select[struct {
		ID   int64
		Name string
	}](ctx, `SELECT id, name FROM teams WHERE event_id = ? AND archived_at IS NULL ORDER BY id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	out := make([]seededTeam, 0, len(teamRows))
	for _, tr := range teamRows {
		memberIDs, err := db.Select[int64](ctx, `SELECT user_id FROM team_members
			WHERE event_id = ? AND team_id = ? AND left_at IS NULL ORDER BY id ASC`, eventID, tr.ID)
		if err != nil {
			return nil, err
		}
		var members []models.User
		for _, mid := range memberIDs {
			if u, ok := usersByID[mid]; ok {
				members = append(members, u)
			}
		}
		out = append(out, seededTeam{ID: tr.ID, Name: tr.Name, Members: members})
	}
	return out, nil
}

func buildUserMap(users demoUsers) map[int64]models.User {
	m := make(map[int64]models.User, len(users.Participants)+8)
	for _, u := range users.Participants {
		m[u.ID] = u
	}
	m[users.Admin.ID] = users.Admin
	m[users.OrgMali.ID] = users.OrgMali
	m[users.OrgGenel.ID] = users.OrgGenel
	m[users.Instructor.ID] = users.Instructor
	m[users.Assistant.ID] = users.Assistant
	m[users.Judge1.ID] = users.Judge1
	m[users.Judge2.ID] = users.Judge2
	m[users.Visitor.ID] = users.Visitor
	return m
}

func seedEventB(ctx context.Context, now time.Time, users demoUsers, depts []demoDept) (int64, error) {
	if id, err := db.SelectOne[int64](ctx, `SELECT id FROM events WHERE slug = ?`, demoSlugB); err == nil {
		return id, nil
	}

	svc := services.From(ctx)
	adminCtx := asUser(ctx, users.Admin)
	orgCtx := asUser(ctx, users.OrgMali)
	instCtx := asUser(ctx, users.Instructor)
	juri1Ctx := asUser(ctx, users.Judge1)
	userMap := buildUserMap(users)

	dates := models.EventDates{
		ApplicationOpensAt:  now.AddDate(0, 0, -30),
		ApplicationClosesAt: now.AddDate(0, 0, -20),
		TrainingStartsAt:    now.AddDate(0, 0, -15),
		TrainingEndsAt:      now.AddDate(0, 0, -5),
		JamStartsAt:         now.AddDate(0, 0, -2),
		SubmissionClosesAt:  now.AddDate(0, 0, 2),
		ResultsPublishAt:    now.AddDate(0, 0, 5),
	}
	eventID, err := svc.Etkinlik.Create(adminCtx, models.Event{
		Slug:           demoSlugB,
		Name:           "BAÜN Game Jam 2026 Bahar",
		EventYear:      now.Year(),
		Description:    "Eğitim kampı tamamlanmış, takımlar kurulmuş ve oyun geliştirme maratonu devam ediyor.",
		Location:       "BAÜN Teknokent Atölye Salonu",
		ContactDetails: "İletişim: gamejam-iletisim@ornek.edu.tr",
		Rules:          "Oyunlar son teslim saatine kadar yüklenmelidir; jüri değerlendirmesi teslim sonrası tamamlanır.",
		Visibility:     models.EventPublic,
		EventDates:     dates,
	})
	if err != nil {
		return 0, err
	}

	if err := seedEventBaseRoles(ctx, adminCtx, eventID, users); err != nil {
		return 0, err
	}

	settings := map[string]string{
		"saat_dilimi":               `"Europe/Istanbul"`,
		"izinli_eposta_alanlari":    `["ornek.edu.tr"]`,
		"devam_esigi_yuzde":         `70`,
		"medya_on_onay":             `true`,
		"takim_boyutu":              `{"min":3,"max":5}`,
		"takim_kurallari":           `{"takim_sayisi":6,"kategori_dagilimi":{"programci":2,"tasarimci":1,"ses":1}}`,
		"yaratici_girdi_turleri":    `{"kelime":2,"renk":1}`,
		"yaratici_girdi_son_tarihi": fmt.Sprintf("%q", now.Add(24*time.Hour).Format(time.RFC3339)),
	}
	for k, v := range settings {
		if err := svc.Etkinlik.SaveSetting(orgCtx, eventID, k, v); err != nil {
			return 0, err
		}
	}

	for cat, capVal := range map[string]int32{"programci": 12, "tasarimci": 6, "ses": 6} {
		if err := svc.Etkinlik.SaveQuota(orgCtx, eventID, cat, capVal); err != nil {
			return 0, err
		}
	}

	if err := svc.Etkinlik.Transition(orgCtx, eventID, models.EventPublished); err != nil {
		return 0, err
	}

	// 24 katılımcı için geçmiş başvuru + seçim onayı + davet + kabul.
	if err := seedHistoricalApplications(ctx, eventID, now.AddDate(0, 0, -25), users.Participants, users.SpecsByID, depts); err != nil {
		return 0, err
	}
	if _, err := svc.Degerlendirme.ApplyProposal(orgCtx, eventID); err != nil {
		return 0, err
	}
	if _, err := svc.Kabul.SendInvitations(orgCtx, eventID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	for _, p := range users.Participants {
		if err := svc.Kabul.ConfirmInvitation(asUser(ctx, p), demoSlugB, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// Kamp eğitimleri, materyaller (dosyasız bağlantı), yoklama ve hakediş tarifesi.
	trainings := []struct {
		title    string
		desc     string
		loc      string
		startsAt time.Time
		endsAt   time.Time
		matTitle string
		matURL   string
		matKind  string
	}{
		{
			title:    "Godot 4 ile 2D Oyun Mimarisi",
			desc:     "Sahne ağacı, sinyaller ve durum makineleri ile hızlı prototipleme.",
			loc:      "Derslik B-101",
			startsAt: now.AddDate(0, 0, -13),
			endsAt:   now.AddDate(0, 0, -13).Add(2 * time.Hour),
			matTitle: "Godot 4 Resmi Belgeler — 2D Rehberi",
			matURL:   "https://ornek.edu.tr/kamp-materyal/godot-2d",
			matKind:  models.MaterialKindLink,
		},
		{
			title:    "Oyun Tasarımı ve Ses Atmosferi",
			desc:     "Çekirdek döngü tasarımı, seviye dengesi ve dinamik ses efektleri.",
			loc:      "Atölye B-204",
			startsAt: now.AddDate(0, 0, -10),
			endsAt:   now.AddDate(0, 0, -10).Add(2 * time.Hour),
			matTitle: "Oyun Ses Tasarımı Kayıt Videosu",
			matURL:   "https://ornek.edu.tr/kamp-materyal/ses-tasarimi-video",
			matKind:  models.MaterialKindVideo,
		},
	}

	var trainingIDs []int64
	for idx, tr := range trainings {
		trID, err := svc.Kamp.CreateTraining(orgCtx, eventID, services.TrainingInput{
			Title:          tr.title,
			Description:    tr.desc,
			Location:       tr.loc,
			StartsAt:       tr.startsAt,
			EndsAt:         tr.endsAt,
			PlannedMinutes: 120,
		}, services.IstekBilgisi{})
		if err != nil {
			return 0, err
		}
		trainingIDs = append(trainingIDs, trID)

		if _, err := svc.Kamp.AssignInstructor(orgCtx, eventID, trID, users.Instructor.ID, models.EventInstructor, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if _, err := svc.Kamp.AssignInstructor(orgCtx, eventID, trID, users.Assistant.ID, models.EventAssistantInstructor, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if _, err := svc.Kamp.AddMaterial(instCtx, demoSlugB, trID, services.MaterialInput{
			Title:       tr.matTitle,
			Kind:        tr.matKind,
			Visibility:  models.MaterialVisibilityParticipants,
			ExternalURL: tr.matURL,
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}

		// Yoklama oturumu ve kayıtları.
		sessID, err := svc.Yoklama.CreateSession(instCtx, demoSlugB, trID, services.AttendanceSessionInput{
			OpensAt:  tr.startsAt,
			ClosesAt: tr.endsAt,
		}, services.IstekBilgisi{})
		if err != nil {
			return 0, err
		}
		for pi, p := range users.Participants {
			st := models.AttendancePresent
			if pi%9 == 8 {
				st = models.AttendanceLate
			} else if idx == 1 && pi == 23 {
				st = models.AttendanceExcused
			}
			if err := svc.Yoklama.RecordManual(instCtx, demoSlugB, trID, sessID, services.ManualAttendanceInput{
				ParticipantUserID: p.ID,
				Status:            st,
			}, services.IstekBilgisi{}); err != nil {
				return 0, err
			}
		}
		if err := svc.Yoklama.CloseSession(instCtx, demoSlugB, trID, sessID, services.IstekBilgisi{}); err != nil {
			return 0, err
		}

		// Eğitimi tamamlandı olarak işaretle.
		if _, err := svc.Kamp.UpdateTraining(orgCtx, eventID, trID, services.TrainingInput{
			Title:          tr.title,
			Description:    tr.desc,
			Location:       tr.loc,
			StartsAt:       tr.startsAt,
			EndsAt:         tr.endsAt,
			PlannedMinutes: 120,
			Status:         models.TrainingCompleted,
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// İlk eğitimde soru-cevap ve değerlendirme.
	qID, err := svc.Kamp.AskQuestion(asUser(ctx, users.Participants[0]), demoSlugB, trainingIDs[0],
		"Godot 4'te sahneler arası veri paylaşımı için autoload mı yoksa sinyal mi önerirsiniz?", services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	if _, err := svc.Kamp.AnswerQuestion(instCtx, demoSlugB, trainingIDs[0], qID,
		"Gevşek bağlılık için önce sinyalleri, oyun geneli durum için hafif bir autoload düğümünü tercih edin.", services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if _, err := svc.Kamp.SubmitFeedback(asUser(ctx, users.Participants[0]), demoSlugB, trainingIDs[0], 5,
		"Canlı örnekler çok anlaşılırdı.", services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	// Hakediş tarifeleri ve 1. eğitim için onaylı hakediş.
	if err := svc.Hakedis.CreateRate(orgCtx, eventID, services.RateCardInput{
		UserID:       users.Instructor.ID,
		Role:         models.EventInstructor,
		HourlyAmount: "450.00",
		Currency:     "TRY",
		ValidFrom:    now.AddDate(0, 0, -20),
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if err := svc.Hakedis.CreateRate(orgCtx, eventID, services.RateCardInput{
		UserID:       users.Assistant.ID,
		Role:         models.EventAssistantInstructor,
		HourlyAmount: "275.00",
		Currency:     "TRY",
		ValidFrom:    now.AddDate(0, 0, -20),
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if err := svc.Hakedis.CreatePayouts(orgCtx, eventID, trainingIDs[0], services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	payoutIDs, err := db.Select[int64](ctx, `SELECT id FROM payouts WHERE event_id = ? ORDER BY id ASC`, eventID)
	if err != nil {
		return 0, err
	}
	for _, pid := range payoutIDs {
		if err := svc.Hakedis.Approve(orgCtx, eventID, pid, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// Yaratıcı girdiler (ilk 4 katılımcı), ardından girdi son tarihini geçmişe çek.
	creativeSamples := [][3]string{
		{"saat", "gölge", "#2563EB"},
		{"pusula", "fırtına", "#D97706"},
		{"yankı", "köprü", "#059669"},
		{"kıvılcım", "labirent", "#7C3AED"},
	}
	for i, cs := range creativeSamples {
		if err := svc.Jam.SaveCreativeInputs(asUser(ctx, users.Participants[i]), demoSlugB, []services.CreativeInputItem{
			{InputType: "kelime", Position: 1, InputValue: cs[0]},
			{InputType: "kelime", Position: 2, InputValue: cs[1]},
			{InputType: "renk", Position: 1, InputValue: cs[2]},
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}
	if err := svc.Etkinlik.SaveSetting(orgCtx, eventID, "yaratici_girdi_son_tarihi",
		fmt.Sprintf("%q", now.AddDate(0, 0, -3).Format(time.RFC3339))); err != nil {
		return 0, err
	}

	// Takımlar: önizleme + uygula + ilk 3 takımın profilini güncelle.
	runID, err := svc.Jam.PreviewTeams(orgCtx, eventID, nil, "baun-bahar-2026", services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	if err := svc.Jam.ApplyTeamRun(orgCtx, eventID, runID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	teams, err := loadEventTeamsWithMembers(ctx, eventID, userMap)
	if err != nil {
		return 0, err
	}
	teamProfiles := []struct {
		name string
		bio  string
		repo string
	}{
		{"Piksel Kıvılcım", "2D bulmaca ve zaman mekanikleri üzerine çalışan takım.", "https://github.com/baun-demo/piksel-kivilcim"},
		{"Kuzey Yıldızı", "Atmosferik keşif ve ses odaklı oyun ekibi.", "https://github.com/baun-demo/kuzey-yildizi"},
		{"Yankı Atölyesi", "Ritim ve platform türlerini harmanlayan ekip.", "https://github.com/baun-demo/yanki-atolyesi"},
	}
	for i := 0; i < len(teams) && i < len(teamProfiles); i++ {
		if len(teams[i].Members) == 0 {
			continue
		}
		tp := teamProfiles[i]
		if err := svc.Jam.UpdateTeamProfile(asUser(ctx, teams[i].Members[0]), demoSlugB, teams[i].ID, tp.name, tp.bio, tp.repo, nil, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		teams[i].Name = tp.name
	}

	if err := seedEventFAQs(ctx, eventID, users, demoFAQsB); err != nil {
		return 0, err
	}
	if err := seedEventLogistics(ctx, eventID, users, teams, dates.JamStartsAt, dates.SubmissionClosesAt); err != nil {
		return 0, err
	}

	// Açıklanmış Jam teması.
	if err := svc.Jam.SaveTheme(orgCtx, eventID, "Zamanın Kıyısında",
		"Zamanın yavaşladığı, geri aktığı ya da kırıldığı bir dünyada geçen özgün oyun deneyimi.",
		now.AddDate(0, 0, -2), services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	// Görevler, devlog ve destek talebi.
	if len(teams) >= 2 && len(teams[0].Members) >= 2 && len(teams[1].Members) >= 1 {
		lead0 := asUser(ctx, teams[0].Members[0])
		assignee := teams[0].Members[1].ID
		t1ID, err := svc.Jam.CreateTeamTask(lead0, demoSlugB, teams[0].ID, "Temel zaman geri sarma mekaniği",
			"Oyuncunun son 5 saniyeyi geri sarabilmesi için durum kaydı eklenecek.", &assignee, nil, services.IstekBilgisi{})
		if err != nil {
			return 0, err
		}
		if err := svc.Jam.UpdateTeamTask(lead0, demoSlugB, teams[0].ID, t1ID, models.TaskStatusDone, nil, false, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if _, err := svc.Jam.CreateTeamTask(lead0, demoSlugB, teams[0].ID, "Seviye 3 ses efektleri",
			"Saat tik-tak ve geçiş efektleri entegre edilecek.", &assignee, nil, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if _, err := svc.Jam.CreateDevlog(lead0, demoSlugB, teams[0].ID,
			"İlk oynanabilir prototipi tamamladık, zaman kırılması mekaniği test edildi.", services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if _, err := svc.Jam.CreateSupportRequest(asUser(ctx, teams[1].Members[0]), demoSlugB, teams[1].ID,
			"Shader performans sorusu", "2D ışık katmanında kare hızı düşüşü yaşıyoruz, yönlendirme rica ederiz.", services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// En az 2 takımın teslim edilmiş oyun sürümü (HTML5 değil, bağlantılı).
	gameSpecsB := []struct {
		title  string
		desc   string
		genre  string
		engine string
		repo   string
		dl     string
		bg     color.RGBA
		fg     color.RGBA
	}{
		{
			title:  "Kum Saati Kaçışı",
			desc:   "Zamanı 5 saniye geri sararak engelleri aştığınız 2D bulmaca-platform oyunu.",
			genre:  "Bulmaca / Platform",
			engine: "Godot 4",
			repo:   "https://github.com/baun-demo/kum-saati-kacisi",
			dl:     "https://ornek.edu.tr/demo-oyunlar/kum-saati-kacisi",
			bg:     color.RGBA{R: 30, G: 41, B: 59, A: 255},
			fg:     color.RGBA{R: 251, G: 191, B: 36, A: 255},
		},
		{
			title:  "Kuzeyin Yankısı",
			desc:   "Ses dalgalarıyla yolunuzu bulduğunuz atmosferik keşif oyunu.",
			genre:  "Keşif / Macera",
			engine: "Unity",
			repo:   "https://github.com/baun-demo/kuzeyin-yankisi",
			dl:     "https://ornek.edu.tr/demo-oyunlar/kuzeyin-yankisi",
			bg:     color.RGBA{R: 15, G: 23, B: 42, A: 255},
			fg:     color.RGBA{R: 56, G: 189, B: 248, A: 255},
		},
	}

	var submittedGameIDs []int64
	for i, gs := range gameSpecsB {
		if i >= len(teams) || len(teams[i].Members) == 0 {
			break
		}
		memberCtx := asUser(ctx, teams[i].Members[0])
		credits := make([]services.GameCreditItem, 0, len(teams[i].Members))
		for _, m := range teams[i].Members {
			credits = append(credits, services.GameCreditItem{
				UserID:     m.ID,
				PublicName: m.Name,
				Role:       users.SpecsByID[m.ID].Category,
			})
		}
		if _, err := svc.Jam.SaveGameDraft(memberCtx, demoSlugB, teams[i].ID, services.GameDraftInput{
			Title:            gs.title,
			Description:      gs.desc,
			Genre:            gs.genre,
			Engine:           gs.engine,
			Technologies:     []string{gs.engine, "GDScript", "Aseprite"},
			RepositoryURL:    gs.repo,
			DownloadURL:      gs.dl,
			PlayInstructions: "Yön tuşları ile hareket edin, R tuşu ile zamanı geri sarın.",
			Credits:          credits,
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		pngBytes, err := makeDemoPNG(320, 200, gs.bg, gs.fg)
		if err != nil {
			return 0, err
		}
		up, cleanup, err := makeUpload("kapak.png", "image/png", pngBytes)
		if err != nil {
			return 0, err
		}
		_, err = svc.Jam.UploadGameAsset(memberCtx, demoSlugB, teams[i].ID, models.GameAssetCover, up, services.IstekBilgisi{})
		cleanup()
		if err != nil {
			return 0, err
		}
		// İlk teslim kendiliğinden jüri sürümü olur.
		if _, err := svc.Jam.SubmitGameVersion(memberCtx, demoSlugB, teams[i].ID, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		gameID, err := db.SelectOne[int64](ctx, `SELECT id FROM games WHERE event_id = ? AND team_id = ?`, eventID, teams[i].ID)
		if err != nil {
			return 0, err
		}
		submittedGameIDs = append(submittedGameIDs, gameID)
	}

	// Jüri kriterleri, atamalar ve 1 taslak değerlendirme.
	if err := svc.Jam.PublishJuryCriteria(orgCtx, eventID, []services.JuryCriterionInput{
		{Key: "tema_uyumu", Label: "Tema Uyumu", MinScore: "0", MaxScore: "10", Weight: "25"},
		{Key: "oynanis", Label: "Oynanış ve Mekanik", MinScore: "0", MaxScore: "10", Weight: "30"},
		{Key: "gorsel_ses", Label: "Görsel ve Ses Tasarımı", MinScore: "0", MaxScore: "10", Weight: "25"},
		{Key: "ozgunluk", Label: "Özgünlük", MinScore: "0", MaxScore: "10", Weight: "20"},
	}); err != nil {
		return 0, err
	}
	if err := svc.Jam.AssignJuries(orgCtx, eventID, services.JuryAssignmentInput{
		JudgeIDs: []int64{users.Judge1.ID, users.Judge2.ID},
		GameIDs:  submittedGameIDs,
	}); err != nil {
		return 0, err
	}
	if len(submittedGameIDs) > 0 {
		_, _, criteria, err := svc.Jam.JuryCriteria(orgCtx, eventID)
		if err != nil {
			return 0, err
		}
		draftItems := make([]services.JuryScoreInput, 0, len(criteria))
		for _, c := range criteria {
			draftItems = append(draftItems, services.JuryScoreInput{
				CriterionID: c.ID,
				Score:       "8",
				Feedback:    "Taslak not: mekanik akıcı, son seviye dengesi tekrar incelenecek.",
			})
		}
		if err := svc.Jam.SaveJuryReview(juri1Ctx, demoSlugB, submittedGameIDs[0], draftItems, false); err != nil {
			return 0, err
		}
	}

	// Duyurular.
	if _, err := svc.Bildirim.CreateAnnouncement(orgCtx, eventID, services.AnnouncementInput{
		Title:     "Oyun Teslim Penceresi Açık",
		Body:      "Tüm takımlar son teslim saatine kadar oyun taslaklarını güncelleyip jüri sürümünü seçebilir.",
		Roles:     []string{models.EventParticipant, models.EventInstructor, models.EventJudge},
		SendEmail: false,
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	// Medya gönderileri (kodla üretilmiş PNG + bağlantı).
	imgB, err := makeDemoPNG(320, 200, color.RGBA{R: 76, G: 29, B: 149, A: 255}, color.RGBA{R: 233, G: 213, B: 255, A: 255})
	if err != nil {
		return 0, err
	}
	upB, cleanupB, err := makeUpload("jam-anisi.png", "image/png", imgB)
	if err != nil {
		return 0, err
	}
	postID, _, err := svc.Sosyal.CreatePost(orgCtx, demoSlugB, services.MediaPostInput{
		Kind:       models.MediaKindImage,
		Caption:    "Bahar maratonundan gece kodlama karesi!",
		Visibility: models.MediaVisibilityPublic,
		TeamID:     teams[0].ID,
		Upload:     upB,
	}, services.IstekBilgisi{})
	cleanupB()
	if err != nil {
		return 0, err
	}
	if err := svc.Sosyal.SetLike(asUser(ctx, users.Participants[0]), demoSlugB, postID, true); err != nil {
		return 0, err
	}
	if err := svc.Sosyal.AddComment(asUser(ctx, users.Participants[1]), demoSlugB, postID,
		"Harika bir enerji vardı, herkese başarılar!", services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if _, _, err := svc.Sosyal.CreatePost(asUser(ctx, users.Participants[0]), demoSlugB, services.MediaPostInput{
		Kind:       models.MediaKindLink,
		Caption:    "Takımımızın ilk oynanış ön izleme bağlantısı (moderasyon bekliyor).",
		LinkURL:    "https://ornek.edu.tr/demo-videolar/kum-saati-onizleme",
		Visibility: models.MediaVisibilityPublic,
		TeamID:     teams[0].ID,
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	return eventID, nil
}

func seedEventC(ctx context.Context, now time.Time, users demoUsers, depts []demoDept) (int64, error) {
	if id, err := db.SelectOne[int64](ctx, `SELECT id FROM events WHERE slug = ?`, demoSlugC); err == nil {
		return id, nil
	}

	svc := services.From(ctx)
	adminCtx := asUser(ctx, users.Admin)
	orgCtx := asUser(ctx, users.OrgMali)
	instCtx := asUser(ctx, users.Instructor)
	juri1Ctx := asUser(ctx, users.Judge1)
	juri2Ctx := asUser(ctx, users.Judge2)
	userMap := buildUserMap(users)

	// Aşama C-1: Teslim, jüri, halk oyu ve sonuç hesaplama servislerinin açık pencereden
	// geçebilmesi için geçici olarak submission_closes_at ve results_publish_at ileri verilir;
	// sonuç hesaplandıktan sonra geçmiş tarihlere güncellenip sertifikalar üretilir ve arşivlenir.
	eventC := models.Event{
		Slug:           demoSlugC,
		Name:           "BAÜN Game Jam 2025 Kış",
		EventYear:      now.Year() - 1,
		Description:    "Tamamlanmış ve arşivlenmiş kış dönemi oyun geliştirme etkinliği.",
		Location:       "BAÜN Kongre ve Kültür Merkezi",
		ContactDetails: "İletişim: gamejam-iletisim@ornek.edu.tr",
		Rules:          "48 saatte özgün oyun geliştirme ve kamuya açık vitrin yayını.",
		Visibility:     models.EventPublic,
		EventDates: models.EventDates{
			ApplicationOpensAt:  now.AddDate(0, 0, -400),
			ApplicationClosesAt: now.AddDate(0, 0, -380),
			TrainingStartsAt:    now.AddDate(0, 0, -375),
			TrainingEndsAt:      now.AddDate(0, 0, -365),
			JamStartsAt:         now.AddDate(0, 0, -360),
			SubmissionClosesAt:  now.Add(2 * time.Hour),
			ResultsPublishAt:    now.Add(4 * time.Hour),
		},
	}

	eventID, err := svc.Etkinlik.Create(adminCtx, eventC)
	if err != nil {
		return 0, err
	}
	if err := seedEventBaseRoles(ctx, adminCtx, eventID, users); err != nil {
		return 0, err
	}

	// İlk 12 katılımcı (6 programcı, 3 tasarımcı, 3 ses -> 3 takım x 4 kişi).
	cParticipants := make([]models.User, 0, 12)
	cParticipants = append(cParticipants, users.Participants[0:6]...)
	cParticipants = append(cParticipants, users.Participants[12:15]...)
	cParticipants = append(cParticipants, users.Participants[18:21]...)

	settings := map[string]string{
		"saat_dilimi":        `"Europe/Istanbul"`,
		"devam_esigi_yuzde":  `70`,
		"medya_on_onay":      `false`,
		"takim_boyutu":       `{"min":3,"max":5}`,
		"takim_kurallari":    `{"takim_sayisi":3,"kategori_dagilimi":{"programci":2,"tasarimci":1,"ses":1}}`,
		"esitlik_kurallari":  `["en_yuksek_medyan","erken_teslim"]`,
		"odul_kategorileri":  `[{"key":"genel_derece","title":"Genel Derece","kaynak":"genel","adet":3},{"key":"halkin_secimi","title":"Halkın Seçimi","kaynak":"halk_oyu","adet":1}]`,
		"halk_oyu_penceresi": fmt.Sprintf(`{"baslangic":%q,"bitis":%q}`, now.Add(-1*time.Hour).Format(time.RFC3339), now.Add(3*time.Hour).Format(time.RFC3339)),
	}
	for k, v := range settings {
		if err := svc.Etkinlik.SaveSetting(orgCtx, eventID, k, v); err != nil {
			return 0, err
		}
	}

	for cat, capVal := range map[string]int32{"programci": 6, "tasarimci": 3, "ses": 3} {
		if err := svc.Etkinlik.SaveQuota(orgCtx, eventID, cat, capVal); err != nil {
			return 0, err
		}
	}

	// Etkinlik C'nin kendi görsel teması (logo + kapak kodla üretilmiş PNG).
	logoPNG, err := makeDemoPNG(160, 160, color.RGBA{R: 30, G: 58, B: 138, A: 255}, color.RGBA{R: 245, G: 158, B: 11, A: 255})
	if err != nil {
		return 0, err
	}
	coverPNG, err := makeDemoPNG(480, 240, color.RGBA{R: 15, G: 23, B: 42, A: 255}, color.RGBA{R: 59, G: 130, B: 246, A: 255})
	if err != nil {
		return 0, err
	}
	logoUp, cleanLogo, err := makeUpload("kis-logo.png", "image/png", logoPNG)
	if err != nil {
		return 0, err
	}
	coverUp, cleanCover, err := makeUpload("kis-kapak.png", "image/png", coverPNG)
	if err != nil {
		cleanLogo()
		return 0, err
	}
	_, err = svc.GorselTema.Save(orgCtx, eventID, services.VisualThemeInput{
		PrimaryColor:    "#1e3a8a",
		AccentColor:     "#b45309",
		BackgroundColor: "#f8fafc",
		TextColor:       "#0f172a",
		FontFamily:      "serif",
		Layout:          "vitrin",
		Logo:            logoUp,
		Cover:           coverUp,
	}, services.IstekBilgisi{})
	cleanLogo()
	cleanCover()
	if err != nil {
		return 0, err
	}

	if err := svc.Etkinlik.Transition(orgCtx, eventID, models.EventPublished); err != nil {
		return 0, err
	}

	// 12 katılımcı için başvuru -> seçim -> davet -> onay.
	if err := seedHistoricalApplications(ctx, eventID, now.AddDate(0, 0, -390), cParticipants, users.SpecsByID, depts); err != nil {
		return 0, err
	}
	if _, err := svc.Degerlendirme.ApplyProposal(orgCtx, eventID); err != nil {
		return 0, err
	}
	if _, err := svc.Kabul.SendInvitations(orgCtx, eventID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	for _, p := range cParticipants {
		if err := svc.Kabul.ConfirmInvitation(asUser(ctx, p), demoSlugC, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// Kamp eğitimi, yoklama ve onaylı + ödenmiş hakediş.
	trStart := now.AddDate(0, 0, -372)
	trEnd := trStart.Add(2 * time.Hour)
	trID, err := svc.Kamp.CreateTraining(orgCtx, eventID, services.TrainingInput{
		Title:          "Hızlı Oyun Prototipleme Atölyesi",
		Description:    "48 saatlik yarışma öncesi kapsam yönetimi ve oynanış testi.",
		Location:       "Konferans Salonu A",
		StartsAt:       trStart,
		EndsAt:         trEnd,
		PlannedMinutes: 120,
	}, services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	if _, err := svc.Kamp.AssignInstructor(orgCtx, eventID, trID, users.Instructor.ID, models.EventInstructor, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if _, err := svc.Kamp.AssignInstructor(orgCtx, eventID, trID, users.Assistant.ID, models.EventAssistantInstructor, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	sessID, err := svc.Yoklama.CreateSession(instCtx, demoSlugC, trID, services.AttendanceSessionInput{
		OpensAt:  trStart,
		ClosesAt: trEnd,
	}, services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	for _, p := range cParticipants {
		if err := svc.Yoklama.RecordManual(instCtx, demoSlugC, trID, sessID, services.ManualAttendanceInput{
			ParticipantUserID: p.ID,
			Status:            models.AttendancePresent,
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}
	if err := svc.Yoklama.CloseSession(instCtx, demoSlugC, trID, sessID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if _, err := svc.Kamp.UpdateTraining(orgCtx, eventID, trID, services.TrainingInput{
		Title:          "Hızlı Oyun Prototipleme Atölyesi",
		Description:    "48 saatlik yarışma öncesi kapsam yönetimi ve oynanış testi.",
		Location:       "Konferans Salonu A",
		StartsAt:       trStart,
		EndsAt:         trEnd,
		PlannedMinutes: 120,
		Status:         models.TrainingCompleted,
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	if err := svc.Hakedis.CreateRate(orgCtx, eventID, services.RateCardInput{
		UserID:       users.Instructor.ID,
		Role:         models.EventInstructor,
		HourlyAmount: "400.00",
		Currency:     "TRY",
		ValidFrom:    now.AddDate(0, 0, -380),
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if err := svc.Hakedis.CreateRate(orgCtx, eventID, services.RateCardInput{
		UserID:       users.Assistant.ID,
		Role:         models.EventAssistantInstructor,
		HourlyAmount: "250.00",
		Currency:     "TRY",
		ValidFrom:    now.AddDate(0, 0, -380),
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if err := svc.Hakedis.CreatePayouts(orgCtx, eventID, trID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	cPayouts, err := db.Select[int64](ctx, `SELECT id FROM payouts WHERE event_id = ? ORDER BY id ASC`, eventID)
	if err != nil {
		return 0, err
	}
	for _, pid := range cPayouts {
		if err := svc.Hakedis.Approve(orgCtx, eventID, pid, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		if err := svc.Hakedis.RecordPayment(orgCtx, eventID, pid, 0, now.AddDate(0, 0, -350),
			"Kış kampı eğitim hakediş ödemesi", services.IstekBilgisi{}); err != nil {
			return 0, err
		}
	}

	// Takımlar + Tema.
	runID, err := svc.Jam.PreviewTeams(orgCtx, eventID, nil, "baun-kis-2025", services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	if err := svc.Jam.ApplyTeamRun(orgCtx, eventID, runID, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	teams, err := loadEventTeamsWithMembers(ctx, eventID, userMap)
	if err != nil {
		return 0, err
	}
	if err := svc.Jam.SaveTheme(orgCtx, eventID, "Kayıp Sinyal",
		"Uzak bir istasyondan gelen kesik sinyalleri çözmeye dayalı gizemli bir yolculuk.",
		now.AddDate(0, 0, -360), services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	// 3 oyun: taslak + kapak + teslim + jüri sürümü + yayınla.
	gameSpecsC := []struct {
		teamName string
		title    string
		desc     string
		genre    string
		engine   string
		repo     string
		dl       string
		j1Score  string
		j2Score  string
		bg       color.RGBA
		fg       color.RGBA
	}{
		{
			teamName: "Kutup Sinyali",
			title:    "Frekans 94",
			desc:     "Buzul araştırma üssünden gelen radyo dalgalarını çözümlediğiniz anlatı odaklı bulmaca oyunu.",
			genre:    "Bulmaca / Anlatı",
			engine:   "Godot 4",
			repo:     "https://github.com/baun-demo/frekans-94",
			dl:       "https://ornek.edu.tr/demo-oyunlar/frekans-94",
			j1Score:  "9.5",
			j2Score:  "9.0",
			bg:       color.RGBA{R: 30, G: 58, B: 138, A: 255},
			fg:       color.RGBA{R: 251, G: 191, B: 36, A: 255},
		},
		{
			teamName: "Buzul Yankısı",
			title:    "Son İstasyon",
			desc:     "Kar fırtınasında enerji hatlarını onararak hayatta kalmaya çalıştığınız strateji oyunu.",
			genre:    "Strateji",
			engine:   "Unity",
			repo:     "https://github.com/baun-demo/son-istasyon",
			dl:       "https://ornek.edu.tr/demo-oyunlar/son-istasyon",
			j1Score:  "8.5",
			j2Score:  "8.0",
			bg:       color.RGBA{R: 15, G: 118, B: 110, A: 255},
			fg:       color.RGBA{R: 204, G: 251, B: 241, A: 255},
		},
		{
			teamName: "Kıvılcım Tayfası",
			title:    "Mors Kulesi",
			desc:     "Mors alfabesiyle kule savunması yaptığınız ritmik aksiyon oyunu.",
			genre:    "Aksiyon / Ritim",
			engine:   "Godot 4",
			repo:     "https://github.com/baun-demo/mors-kulesi",
			dl:       "https://ornek.edu.tr/demo-oyunlar/mors-kulesi",
			j1Score:  "7.5",
			j2Score:  "8.0",
			bg:       color.RGBA{R: 124, G: 45, B: 18, A: 255},
			fg:       color.RGBA{R: 254, G: 215, B: 170, A: 255},
		},
	}

	type createdGame struct {
		id      int64
		slug    string
		j1Score string
		j2Score string
	}
	var cGames []createdGame
	for i, gs := range gameSpecsC {
		if i >= len(teams) || len(teams[i].Members) == 0 {
			break
		}
		memberCtx := asUser(ctx, teams[i].Members[0])
		if err := svc.Jam.UpdateTeamProfile(memberCtx, demoSlugC, teams[i].ID, gs.teamName,
			"BAÜN Game Jam 2025 Kış yarışma takımı.", gs.repo, nil, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		credits := make([]services.GameCreditItem, 0, len(teams[i].Members))
		for _, m := range teams[i].Members {
			credits = append(credits, services.GameCreditItem{
				UserID:     m.ID,
				PublicName: m.Name,
				Role:       users.SpecsByID[m.ID].Category,
			})
		}
		if _, err := svc.Jam.SaveGameDraft(memberCtx, demoSlugC, teams[i].ID, services.GameDraftInput{
			Title:            gs.title,
			Description:      gs.desc,
			Genre:            gs.genre,
			Engine:           gs.engine,
			Technologies:     []string{gs.engine, "C#", "FMOD"},
			RepositoryURL:    gs.repo,
			DownloadURL:      gs.dl,
			PlayInstructions: "Fare ve klavye ile oynanır.",
			Credits:          credits,
		}, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		pngBytes, err := makeDemoPNG(320, 200, gs.bg, gs.fg)
		if err != nil {
			return 0, err
		}
		up, cleanup, err := makeUpload("oyun-kapak.png", "image/png", pngBytes)
		if err != nil {
			return 0, err
		}
		_, err = svc.Jam.UploadGameAsset(memberCtx, demoSlugC, teams[i].ID, models.GameAssetCover, up, services.IstekBilgisi{})
		cleanup()
		if err != nil {
			return 0, err
		}
		// İlk teslim kendiliğinden jüri sürümü olur.
		if _, err := svc.Jam.SubmitGameVersion(memberCtx, demoSlugC, teams[i].ID, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		gameRow, err := db.SelectOne[struct {
			ID   int64
			Slug string
		}](ctx, `SELECT id, slug FROM games WHERE event_id = ? AND team_id = ?`, eventID, teams[i].ID)
		if err != nil {
			return 0, err
		}
		if err := svc.Jam.PublishGame(orgCtx, eventID, gameRow.ID, services.IstekBilgisi{}); err != nil {
			return 0, err
		}
		cGames = append(cGames, createdGame{id: gameRow.ID, slug: gameRow.Slug, j1Score: gs.j1Score, j2Score: gs.j2Score})
	}

	// Jüri kriterleri, atamalar ve her iki jüriden onaylı değerlendirmeler.
	if err := svc.Jam.PublishJuryCriteria(orgCtx, eventID, []services.JuryCriterionInput{
		{Key: "tema_uyumu", Label: "Tema Uyumu", MinScore: "0", MaxScore: "10", Weight: "25"},
		{Key: "oynanis", Label: "Oynanış", MinScore: "0", MaxScore: "10", Weight: "30"},
		{Key: "gorsel_ses", Label: "Görsel ve Ses", MinScore: "0", MaxScore: "10", Weight: "25"},
		{Key: "ozgunluk", Label: "Özgünlük", MinScore: "0", MaxScore: "10", Weight: "20"},
	}); err != nil {
		return 0, err
	}
	gameIDs := make([]int64, 0, len(cGames))
	for _, g := range cGames {
		gameIDs = append(gameIDs, g.id)
	}
	if err := svc.Jam.AssignJuries(orgCtx, eventID, services.JuryAssignmentInput{
		JudgeIDs: []int64{users.Judge1.ID, users.Judge2.ID},
		GameIDs:  gameIDs,
	}); err != nil {
		return 0, err
	}
	_, _, criteria, err := svc.Jam.JuryCriteria(orgCtx, eventID)
	if err != nil {
		return 0, err
	}
	for _, g := range cGames {
		items1 := make([]services.JuryScoreInput, 0, len(criteria))
		items2 := make([]services.JuryScoreInput, 0, len(criteria))
		for _, c := range criteria {
			items1 = append(items1, services.JuryScoreInput{CriterionID: c.ID, Score: g.j1Score, Feedback: "Tema yorumu ve oynanış dengesi çok başarılı."})
			items2 = append(items2, services.JuryScoreInput{CriterionID: c.ID, Score: g.j2Score, Feedback: "Atmosfer ve teknik sunum özenli."})
		}
		if err := svc.Jam.SaveJuryReview(juri1Ctx, demoSlugC, g.id, items1, true); err != nil {
			return 0, err
		}
		if err := svc.Jam.SaveJuryReview(juri2Ctx, demoSlugC, g.id, items2, true); err != nil {
			return 0, err
		}
	}

	// Halk oyları: ziyaretçi + 2. ve 3. takım üyelerinden 1. oyuna oy (kendi takımı hariç).
	if len(cGames) >= 2 {
		if err := svc.Jam.CastPublicVote(asUser(ctx, users.Visitor), demoSlugC, cGames[0].slug); err != nil {
			return 0, err
		}
		if len(teams) >= 2 && len(teams[1].Members) > 0 {
			if err := svc.Jam.CastPublicVote(asUser(ctx, teams[1].Members[0]), demoSlugC, cGames[0].slug); err != nil {
				return 0, err
			}
		}
		if len(teams) >= 3 && len(teams[2].Members) > 0 {
			if err := svc.Jam.CastPublicVote(asUser(ctx, teams[2].Members[0]), demoSlugC, cGames[1].slug); err != nil {
				return 0, err
			}
		}
	}

	// Sonuçları ve ödülleri hesapla.
	if err := svc.Jam.CalculateResults(orgCtx, eventID); err != nil {
		return 0, err
	}

	// Medya: arşivde görünecek 2 herkese açık onaylı fotoğraf.
	mediaSpecs := []struct {
		caption string
		bg      color.RGBA
		fg      color.RGBA
	}{
		{"Kış 2025 ödül töreni sahne karesi", color.RGBA{R: 30, G: 58, B: 138, A: 255}, color.RGBA{R: 253, G: 224, B: 71, A: 255}},
		{"Final sunumlarında tüm takımlar bir arada", color.RGBA{R: 15, G: 118, B: 110, A: 255}, color.RGBA{R: 240, G: 253, B: 250, A: 255}},
	}
	for i, ms := range mediaSpecs {
		pngBytes, err := makeDemoPNG(320, 200, ms.bg, ms.fg)
		if err != nil {
			return 0, err
		}
		up, cleanup, err := makeUpload(fmt.Sprintf("arsiv-foto-%d.png", i+1), "image/png", pngBytes)
		if err != nil {
			return 0, err
		}
		_, _, err = svc.Sosyal.CreatePost(orgCtx, demoSlugC, services.MediaPostInput{
			Kind:       models.MediaKindImage,
			Caption:    ms.caption,
			Visibility: models.MediaVisibilityPublic,
			Upload:     up,
		}, services.IstekBilgisi{})
		cleanup()
		if err != nil {
			return 0, err
		}
	}

	// Sponsorlar ve bütçe.
	spLogoPNG, err := makeDemoPNG(160, 80, color.RGBA{R: 17, G: 24, B: 39, A: 255}, color.RGBA{R: 251, G: 191, B: 36, A: 255})
	if err != nil {
		return 0, err
	}
	spUp, cleanSp, err := makeUpload("sponsor-logo.png", "image/png", spLogoPNG)
	if err != nil {
		return 0, err
	}
	sponsorID, err := svc.Butce.SaveSponsor(orgCtx, eventID, 0, services.SponsorInput{
		Name:         "Marmara Piksel Stüdyosu",
		Level:        "ana",
		Category:     "Oyun Teknolojileri",
		SupportType:  "nakdi",
		WebsiteURL:   "https://ornek.edu.tr/sponsor-marmara-piksel",
		ContactName:  "Temsilci Adı",
		ContactEmail: "sponsor-iletisim@ornek.edu.tr",
		ContactPhone: "5550000901",
		IsPublic:     true,
		Logo:         spUp,
	}, services.IstekBilgisi{})
	cleanSp()
	if err != nil {
		return 0, err
	}

	incomeLineID, err := svc.Butce.SaveBudgetLine(orgCtx, eventID, 0, services.BudgetLineInput{
		Kind:          models.FinanceIncome,
		Category:      "sponsorluk",
		Title:         "Ana Sponsorluk Desteği",
		PlannedAmount: "45000.00",
		Currency:      "TRY",
	}, services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	expenseLineID, err := svc.Butce.SaveBudgetLine(orgCtx, eventID, 0, services.BudgetLineInput{
		Kind:          models.FinanceExpense,
		Category:      "yemek",
		Title:         "Yarışma İkram ve Kumanya",
		PlannedAmount: "18000.00",
		Currency:      "TRY",
	}, services.IstekBilgisi{})
	if err != nil {
		return 0, err
	}
	occurredDate := now.AddDate(0, 0, -358).Format(time.DateOnly)
	if _, err := svc.Butce.CreateEntry(orgCtx, eventID, services.FinanceEntryInput{
		BudgetLineID: incomeLineID,
		SponsorID:    sponsorID,
		Amount:       "45000.00",
		OccurredOn:   occurredDate,
		Description:  "Ana sponsor nakdi katkı transferi",
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}
	if _, err := svc.Butce.CreateEntry(orgCtx, eventID, services.FinanceEntryInput{
		BudgetLineID: expenseLineID,
		Amount:       "16500.00",
		OccurredOn:   occurredDate,
		Description:  "48 saatlik yarışma yemek ve sıcak içecek gideri",
	}, services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	// Aşama C-2: Sonuç yayın tarihini geçmişe çek -> tüm sertifikaları üret -> birini iptal et -> arşivle.
	eventC.SubmissionClosesAt = now.AddDate(0, 0, -358)
	eventC.ResultsPublishAt = now.AddDate(0, 0, -355)
	if err := svc.Etkinlik.Update(orgCtx, eventID, eventC); err != nil {
		return 0, err
	}

	certKinds := []string{
		models.CertificateParticipant,
		models.CertificateInstructor,
		models.CertificateAssistantInstructor,
		models.CertificateJudge,
		models.CertificateAward,
	}
	for _, kind := range certKinds {
		batchID, err := svc.Sertifika.QueueIssue(orgCtx, eventID, kind, services.IstekBilgisi{})
		if err != nil {
			return 0, err
		}
		if err := svc.Sertifika.ProcessBatch(ctx, batchID); err != nil {
			return 0, err
		}
	}

	// Kabul 22 demosu: katilim sertifikalarından birini iptal et.
	revokeCertID, err := db.SelectOne[int64](ctx, `SELECT id FROM certificates
		WHERE event_id = ? AND kind = ? AND revoked_at IS NULL ORDER BY id DESC LIMIT 1`,
		eventID, models.CertificateParticipant)
	if err != nil {
		return 0, err
	}
	if err := svc.Sertifika.Revoke(orgCtx, eventID, revokeCertID,
		"Demo: hatalı bilgi nedeniyle belge iptal edildi.", services.IstekBilgisi{}); err != nil {
		return 0, err
	}

	if err := seedEventFAQs(ctx, eventID, users, demoFAQsC); err != nil {
		return 0, err
	}

	// SON ADIM: Arşivle (event_archives anlık görüntüsü bu anda oluşur).
	if err := svc.Etkinlik.Transition(orgCtx, eventID, models.EventArchived); err != nil {
		return 0, err
	}

	return eventID, nil
}
