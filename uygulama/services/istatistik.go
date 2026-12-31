package services

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type Istatistik struct{}

type DistributionRow struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type StatsFilter struct {
	Category  string `json:"category"`
	FacultyID int64  `json:"faculty_id"`
}

type ApplicationStats struct {
	Submitted      int     `json:"submitted"`
	Draft          int     `json:"draft"`
	Withdrawn      int     `json:"withdrawn"`
	Selected       int     `json:"selected"`
	Waitlisted     int     `json:"waitlisted"`
	Rejected       int     `json:"rejected"`
	Confirmed      int     `json:"confirmed"`
	Repeat         int     `json:"repeat"`
	AcceptanceRate *string `json:"acceptance_rate"`
}

type AttendanceStats struct {
	ClosedSessions   int     `json:"closed_sessions"`
	Participants     int     `json:"participants"`
	AverageRate      *string `json:"average_rate"`
	MeetingThreshold int     `json:"meeting_threshold"`
	ThresholdPercent int     `json:"threshold_percent"`
	TrainingCount    int     `json:"training_count"`
	TrainingHours    string  `json:"training_hours"`
}

type JamStats struct {
	Teams           int `json:"teams"`
	Games           int `json:"games"`
	SubmittedGames  int `json:"submitted_games"`
	PublishedGames  int `json:"published_games"`
	JuryAssignments int `json:"jury_assignments"`
	JuryCompleted   int `json:"jury_completed"`
}

type FacultyOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type EventStats struct {
	Event         EventSummary      `json:"event"`
	Filter        StatsFilter       `json:"filter"`
	Categories    []string          `json:"categories"`
	Faculties     []FacultyOption   `json:"faculties"`
	Applications  ApplicationStats  `json:"applications"`
	ByCategory    []DistributionRow `json:"by_category"`
	ByFaculty     []DistributionRow `json:"by_faculty"`
	ByDepartment  []DistributionRow `json:"by_department"`
	ByClass       []DistributionRow `json:"by_class"`
	Attendance    AttendanceStats   `json:"attendance"`
	Jam           JamStats          `json:"jam"`
	CanSeeFinance bool              `json:"can_see_finance"`
	Budget        *BudgetSummary    `json:"budget"`
	Payouts       []PayoutTotals    `json:"payouts"`
}

// Başvuru istatistikleri yalnız gönderilmiş başvurular üzerinden ve filtreli hesaplanır;
// sonuç yalnız sayılardan oluşur, kişi düzeyinde satır döndürülmez.
const statsApplicationsCTE = `WITH apps AS (
	SELECT a.id, a.student_id, a.category, a.status, d.faculty_id, d.faculty_name, d.department_name, d.class_year
	FROM applications a JOIN application_private_details d ON d.event_id = a.event_id AND d.application_id = a.id
	WHERE a.event_id = ? AND (? = '' OR a.category = ?) AND (?::bigint = 0 OR d.faculty_id = ?)
), latest AS (
	SELECT DISTINCT ON (s.application_id) s.application_id, s.outcome
	FROM selection_decisions s JOIN apps ON apps.id = s.application_id
	WHERE s.event_id = ? ORDER BY s.application_id, s.decided_at DESC, s.id DESC
)`

func statsArgs(eventID int64, f StatsFilter) []any {
	return []any{eventID, f.Category, f.Category, f.FacultyID, f.FacultyID, eventID}
}

func applicationStats(ctx context.Context, eventID int64, f StatsFilter) (ApplicationStats, error) {
	args := append(statsArgs(eventID, f), eventID)
	return db.SelectOne[ApplicationStats](ctx, statsApplicationsCTE+`
		SELECT count(*) FILTER (WHERE apps.status = 'submitted')::int AS submitted,
			count(*) FILTER (WHERE apps.status = 'draft')::int AS draft,
			count(*) FILTER (WHERE apps.status = 'withdrawn')::int AS withdrawn,
			count(*) FILTER (WHERE latest.outcome = 'selected' AND apps.status = 'submitted')::int AS selected,
			count(*) FILTER (WHERE latest.outcome = 'waitlisted' AND apps.status = 'submitted')::int AS waitlisted,
			count(*) FILTER (WHERE latest.outcome = 'rejected' AND apps.status = 'submitted')::int AS rejected,
			count(*) FILTER (WHERE EXISTS (SELECT 1 FROM invitations i WHERE i.event_id = ? AND i.application_id = apps.id
				AND i.status = 'confirmed'))::int AS confirmed,
			count(*) FILTER (WHERE apps.status = 'submitted' AND EXISTS (
				SELECT 1 FROM applications o JOIN events oe ON oe.id = o.event_id JOIN events ce ON ce.id = ?
				WHERE o.student_id = apps.student_id AND o.event_id <> ce.id AND o.status = 'submitted'
					AND (oe.event_year < ce.event_year OR (oe.event_year = ce.event_year AND oe.id < ce.id))))::int AS repeat,
			CASE WHEN count(*) FILTER (WHERE apps.status = 'submitted') = 0 THEN NULL
				ELSE round(100.0 * count(*) FILTER (WHERE latest.outcome = 'selected' AND apps.status = 'submitted')
					/ count(*) FILTER (WHERE apps.status = 'submitted'), 2)::text END AS acceptance_rate
		FROM apps LEFT JOIN latest ON latest.application_id = apps.id`, append(args, eventID)...)
}

func distribution(ctx context.Context, eventID int64, f StatsFilter, column string) ([]DistributionRow, error) {
	rows, err := db.Select[DistributionRow](ctx, statsApplicationsCTE+`
		SELECT `+column+`::text AS label, count(*)::int AS count FROM apps WHERE apps.status = 'submitted'
		GROUP BY 1 ORDER BY count(*) DESC, 1`, statsArgs(eventID, f)...)
	return append([]DistributionRow{}, rows...), err
}

// attendanceRateSQL katılımcı başına kapalı oturumlardaki devam oranının ortalamasını verir;
// mazeretli devamsızlık paydadan düşer (yoklama modülündeki hesapla aynı kural).
const attendanceRateSQL = `WITH closed AS (
	SELECT id FROM attendance_sessions WHERE event_id = ? AND status = 'closed'
), people AS (
	SELECT m.user_id FROM event_memberships m JOIN users u ON u.id = m.user_id
	WHERE m.event_id = ? AND m.role = 'participant' AND m.revoked_at IS NULL AND u.is_active
), per AS (
	SELECT p.user_id,
		count(r.id) FILTER (WHERE r.status IN ('present', 'late')) AS attended,
		count(r.id) FILTER (WHERE r.status = 'excused_absence') AS excused
	FROM people p CROSS JOIN closed c
	LEFT JOIN attendance_records r ON r.event_id = ? AND r.attendance_session_id = c.id AND r.participant_user_id = p.user_id
	GROUP BY p.user_id
), rates AS (
	SELECT CASE WHEN (SELECT count(*) FROM closed) - excused <= 0 THEN 100.0
		ELSE 100.0 * attended / ((SELECT count(*) FROM closed) - excused) END AS rate FROM per
)
SELECT (SELECT count(*) FROM closed)::int AS closed_sessions, (SELECT count(*) FROM people)::int AS participants,
	CASE WHEN (SELECT count(*) FROM closed) = 0 THEN NULL ELSE (SELECT round(avg(rate), 2)::text FROM rates) END AS average_rate,
	(SELECT count(*) FROM rates WHERE rate >= ?)::int AS meeting_threshold`

func attendanceStats(ctx context.Context, eventID int64) (AttendanceStats, error) {
	cfg, err := loadAttendanceEventConfig(ctx, eventID)
	if err != nil {
		return AttendanceStats{}, err
	}
	stats, err := db.SelectOne[AttendanceStats](ctx, attendanceRateSQL, eventID, eventID, eventID, cfg.ThresholdPercent)
	if err != nil {
		return AttendanceStats{}, err
	}
	stats.ThresholdPercent = cfg.ThresholdPercent
	training, err := db.SelectOne[struct {
		Count int
		Hours string
	}](ctx, `SELECT count(*)::int AS count, round(COALESCE(sum(planned_minutes), 0) / 60.0, 1)::text AS hours
		FROM trainings WHERE event_id = ? AND status <> 'cancelled'`, eventID)
	stats.TrainingCount, stats.TrainingHours = training.Count, training.Hours
	return stats, err
}

func jamStats(ctx context.Context, eventID int64) (JamStats, error) {
	return db.SelectOne[JamStats](ctx, `SELECT
		(SELECT count(*) FROM teams WHERE event_id = ? AND archived_at IS NULL)::int AS teams,
		(SELECT count(*) FROM games WHERE event_id = ?)::int AS games,
		(SELECT count(*) FROM games g WHERE g.event_id = ? AND EXISTS (SELECT 1 FROM game_versions v
			WHERE v.event_id = g.event_id AND v.game_id = g.id AND v.submitted_at IS NOT NULL))::int AS submitted_games,
		(SELECT count(*) FROM games WHERE event_id = ? AND status = 'published')::int AS published_games,
		(SELECT count(*) FROM judge_assignments WHERE event_id = ? AND revoked_at IS NULL)::int AS jury_assignments,
		(SELECT count(*) FROM judge_assignments a WHERE a.event_id = ? AND a.revoked_at IS NULL AND NOT EXISTS (
			SELECT 1 FROM judging_criteria c WHERE c.event_id = a.event_id AND c.rubric_version = a.rubric_version
			AND NOT EXISTS (SELECT 1 FROM evaluations v WHERE v.event_id = a.event_id AND v.game_id = a.game_id
				AND v.judge_user_id = a.judge_user_id AND v.criterion_id = c.id AND v.status = 'approved')))::int AS jury_completed`,
		eventID, eventID, eventID, eventID, eventID, eventID)
}

func (Istatistik) Event(ctx context.Context, eventID int64, f StatsFilter) (EventStats, error) {
	if err := auth.Authorize(ctx, models.ManageEvent(eventID)); err != nil {
		return EventStats{}, err
	}
	event, err := payoutEvent(ctx, eventID)
	if err != nil {
		return EventStats{}, err
	}
	out := EventStats{Event: event, Filter: f}
	if out.Categories, err = db.Select[string](ctx, `SELECT category FROM event_quotas WHERE event_id = ? ORDER BY category`, eventID); err != nil {
		return out, err
	}
	out.Categories = append([]string{}, out.Categories...)
	faculties, err := db.Select[FacultyOption](ctx, `SELECT DISTINCT d.faculty_id AS id, d.faculty_name AS name
		FROM application_private_details d WHERE d.event_id = ? ORDER BY 2`, eventID)
	if err != nil {
		return out, err
	}
	out.Faculties = append([]FacultyOption{}, faculties...)
	if out.Applications, err = applicationStats(ctx, eventID, f); err != nil {
		return out, err
	}
	for column, target := range map[string]*[]DistributionRow{"apps.category": &out.ByCategory, "apps.faculty_name": &out.ByFaculty,
		"apps.department_name": &out.ByDepartment, "apps.class_year": &out.ByClass} {
		if *target, err = distribution(ctx, eventID, f, column); err != nil {
			return out, err
		}
	}
	if out.Attendance, err = attendanceStats(ctx, eventID); err != nil {
		return out, err
	}
	if out.Jam, err = jamStats(ctx, eventID); err != nil {
		return out, err
	}
	out.CanSeeFinance, err = hasFinanceAccess(ctx, models.CurrentUser(ctx), eventID)
	if err != nil {
		return out, err
	}
	out.Payouts = []PayoutTotals{}
	if out.CanSeeFinance {
		budget, err := loadBudgetSummary(ctx, eventID)
		if err != nil {
			return out, err
		}
		out.Budget = &budget
		report, err := loadPayoutReport(ctx, event, nil, nil)
		if err != nil {
			return out, err
		}
		out.Payouts = append(out.Payouts, report.Totals.V...)
	}
	return out, nil
}

func distributionTable(title, label string, rows []DistributionRow) RaporTablosu {
	t := RaporTablosu{Baslik: title, Basliklar: []string{label, "Başvuru sayısı"}, Sayisal: []bool{false, true}}
	for _, r := range rows {
		t.Satirlar = append(t.Satirlar, []string{r.Label, strconv.Itoa(r.Count)})
	}
	return t
}

func optional(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ExportEvent yalnız toplu sayıları dışa aktarır: ad, e-posta, öğrenci no veya puan satırı içermez.
func (Istatistik) ExportEvent(ctx context.Context, eventID int64, f StatsFilter, bicim string, info IstekBilgisi) (DisaAktarim, error) {
	if err := gecerliBicim(bicim); err != nil {
		return DisaAktarim{}, err
	}
	stats, err := (Istatistik{}).Event(ctx, eventID, f)
	if err != nil {
		return DisaAktarim{}, err
	}
	a, at, j := stats.Applications, stats.Attendance, stats.Jam
	summary := RaporTablosu{Baslik: "Özet", Basliklar: []string{"Ölçüt", "Değer"}, Sayisal: []bool{false, true}}
	for _, row := range [][2]string{
		{"Gönderilen başvuru", strconv.Itoa(a.Submitted)}, {"Taslak başvuru", strconv.Itoa(a.Draft)},
		{"Geri çekilen başvuru", strconv.Itoa(a.Withdrawn)}, {"Asil seçilen", strconv.Itoa(a.Selected)},
		{"Yedek", strconv.Itoa(a.Waitlisted)}, {"Reddedilen", strconv.Itoa(a.Rejected)},
		{"Katılımını onaylayan", strconv.Itoa(a.Confirmed)}, {"Tekrar başvuran", strconv.Itoa(a.Repeat)},
		{"Kabul oranı (%)", optional(a.AcceptanceRate)}, {"Eğitim sayısı", strconv.Itoa(at.TrainingCount)},
		{"Planlanan eğitim saati", at.TrainingHours}, {"Kapalı yoklama oturumu", strconv.Itoa(at.ClosedSessions)},
		{"Katılımcı", strconv.Itoa(at.Participants)}, {"Ortalama devam oranı (%)", optional(at.AverageRate)},
		{fmt.Sprintf("Devam koşulunu sağlayan (%%%d)", at.ThresholdPercent), strconv.Itoa(at.MeetingThreshold)},
		{"Takım", strconv.Itoa(j.Teams)}, {"Oyun", strconv.Itoa(j.Games)}, {"Teslim edilen oyun", strconv.Itoa(j.SubmittedGames)},
		{"Yayınlanan oyun", strconv.Itoa(j.PublishedGames)}, {"Jüri ataması", strconv.Itoa(j.JuryAssignments)},
		{"Tamamlanan jüri değerlendirmesi", strconv.Itoa(j.JuryCompleted)},
	} {
		summary.Satirlar = append(summary.Satirlar, []string{row[0], row[1]})
	}
	tables := []RaporTablosu{summary,
		distributionTable("Kategori dağılımı", "Kategori", stats.ByCategory),
		distributionTable("Fakülte dağılımı", "Fakülte", stats.ByFaculty),
		distributionTable("Bölüm dağılımı", "Bölüm", stats.ByDepartment),
		distributionTable("Sınıf dağılımı", "Sınıf", stats.ByClass),
	}
	if stats.Budget != nil {
		budget := RaporTablosu{Baslik: "Bütçe özeti",
			Basliklar: []string{"Para birimi", "Gerçekleşen gelir", "Gerçekleşen gider", "Eğitmen hakedişi", "Bakiye"},
			Sayisal:   []bool{false, true, true, true, true}}
		for _, t := range stats.Budget.Totals {
			budget.Satirlar = append(budget.Satirlar, []string{t.Currency, t.ActualIncome, t.ActualExpense, t.InstructorCost, t.Balance})
		}
		payouts := RaporTablosu{Baslik: "Eğitmen hakedişleri",
			Basliklar: []string{"Para birimi", "Net onaylı süre (dk)", "Toplam hakediş", "Ödenen", "Bekleyen"},
			Sayisal:   []bool{false, true, true, true, true}}
		for _, p := range stats.Payouts {
			payouts.Satirlar = append(payouts.Satirlar, []string{p.Currency, strconv.FormatInt(p.Minutes, 10), p.Amount, p.Paid, p.Unpaid})
		}
		tables = append(tables, budget, payouts)
	}
	now := date.Now(ctx)
	sub := fmt.Sprintf("%d · üretim %s", stats.Event.EventYear, now.UTC().Format("2006-01-02 15:04 UTC"))
	if f.Category != "" || f.FacultyID != 0 {
		sub += fmt.Sprintf(" · filtre: kategori=%q fakülte=%d", f.Category, f.FacultyID)
	}
	out, err := raporuYaz(Rapor{Baslik: "Etkinlik istatistikleri — " + stats.Event.Name, Alt: sub, Uretim: now, Tablolar: tables},
		bicim, "istatistik-"+stats.Event.Slug)
	if err != nil {
		return DisaAktarim{}, err
	}
	actor := models.CurrentUser(ctx)
	count := len(summary.Satirlar)
	return out, auditScoped(ctx, info, &actor.ID, &eventID, &eventID, "istatistik_disa_aktarildi", "event", nil,
		&AuditState{ExportFormat: bicim, ExportScope: "etkinlik_istatistik", ExportCount: &count, Category: f.Category})
}

type YearlyStatsRow struct {
	EventID        int64   `json:"event_id"`
	Slug           string  `json:"slug"`
	Name           string  `json:"name"`
	EventYear      int     `json:"event_year"`
	Status         string  `json:"status"`
	Submitted      int     `json:"submitted"`
	Selected       int     `json:"selected"`
	Confirmed      int     `json:"confirmed"`
	AcceptanceRate *string `json:"acceptance_rate"`
	Participants   int     `json:"participants"`
	AttendanceRate *string `json:"attendance_rate"`
	TrainingHours  string  `json:"training_hours"`
	Teams          int     `json:"teams"`
	Games          int     `json:"games"`
}

type YearlyStats struct {
	FromYear int              `json:"from_year"`
	ToYear   int              `json:"to_year"`
	Rows     []YearlyStatsRow `json:"rows"`
}

// Yearly yıllar arası karşılaştırmadır: sistem yöneticisi tüm etkinlikleri, organizatör yalnız
// organizatörü olduğu etkinlikleri görür.
func (Istatistik) Yearly(ctx context.Context, from, to int) (YearlyStats, error) {
	if err := auth.Authorize(ctx, models.ManageEvents); err != nil {
		return YearlyStats{}, err
	}
	if from < 1900 || from > 9999 {
		from = 1900
	}
	if to < from || to > 9999 {
		to = 9999
	}
	events, err := (Etkinlik{}).Managed(ctx)
	if err != nil {
		return YearlyStats{}, err
	}
	rows := []YearlyStatsRow{}
	for _, ev := range events {
		if ev.EventYear < from || ev.EventYear > to {
			continue
		}
		apps, err := applicationStats(ctx, ev.ID, StatsFilter{})
		if err != nil {
			return YearlyStats{}, err
		}
		att, err := attendanceStats(ctx, ev.ID)
		if err != nil {
			return YearlyStats{}, err
		}
		jam, err := jamStats(ctx, ev.ID)
		if err != nil {
			return YearlyStats{}, err
		}
		rows = append(rows, YearlyStatsRow{EventID: ev.ID, Slug: ev.Slug, Name: ev.Name, EventYear: ev.EventYear, Status: ev.Status,
			Submitted: apps.Submitted, Selected: apps.Selected, Confirmed: apps.Confirmed, AcceptanceRate: apps.AcceptanceRate,
			Participants: att.Participants, AttendanceRate: att.AverageRate, TrainingHours: att.TrainingHours,
			Teams: jam.Teams, Games: jam.Games})
	}
	return YearlyStats{FromYear: from, ToYear: to, Rows: rows}, nil
}

func (Istatistik) ExportYearly(ctx context.Context, from, to int, bicim string, info IstekBilgisi) (DisaAktarim, error) {
	if err := gecerliBicim(bicim); err != nil {
		return DisaAktarim{}, err
	}
	stats, err := (Istatistik{}).Yearly(ctx, from, to)
	if err != nil {
		return DisaAktarim{}, err
	}
	t := RaporTablosu{Baslik: "Yıllara göre etkinlikler",
		Basliklar: []string{"Yıl", "Etkinlik", "Durum", "Başvuru", "Asil", "Onaylayan", "Kabul oranı (%)", "Katılımcı",
			"Devam oranı (%)", "Eğitim saati", "Takım", "Oyun"},
		Sayisal: []bool{true, false, false, true, true, true, true, true, true, true, true, true}}
	for _, r := range stats.Rows {
		t.Satirlar = append(t.Satirlar, []string{strconv.Itoa(r.EventYear), r.Name, r.Status, strconv.Itoa(r.Submitted),
			strconv.Itoa(r.Selected), strconv.Itoa(r.Confirmed), optional(r.AcceptanceRate), strconv.Itoa(r.Participants),
			optional(r.AttendanceRate), r.TrainingHours, strconv.Itoa(r.Teams), strconv.Itoa(r.Games)})
	}
	now := date.Now(ctx)
	out, err := raporuYaz(Rapor{Baslik: "Yıllar arası karşılaştırma", Alt: fmt.Sprintf("%d–%d · üretim %s", stats.FromYear,
		stats.ToYear, now.UTC().Format("2006-01-02 15:04 UTC")), Uretim: now, Tablolar: []RaporTablosu{t}}, bicim, "yillar-arasi-istatistik")
	if err != nil {
		return DisaAktarim{}, err
	}
	actor := models.CurrentUser(ctx)
	count := len(stats.Rows)
	return out, auditScoped(ctx, info, &actor.ID, nil, nil, "istatistik_disa_aktarildi", "event", nil,
		&AuditState{ExportFormat: bicim, ExportScope: "yillar_arasi", ExportCount: &count})
}
