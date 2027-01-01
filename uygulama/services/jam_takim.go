package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	randv2 "math/rand/v2"
	"net/url"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

var (
	pngMagicHeader  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	jpegMagicHeader = []byte{0xFF, 0xD8, 0xFF}
)

type TeamSnapshotMember struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Category   string `json:"category"`
}

type TeamSnapshot struct {
	Index   int                  `json:"index"`
	Slug    string               `json:"slug"`
	Name    string               `json:"name"`
	Members []TeamSnapshotMember `json:"members"`
}

type TeamGenerationResultSnapshot struct {
	Teams []TeamSnapshot `json:"teams"`
}

type TeamGenerationRunView struct {
	ID             int64                        `json:"id"`
	Status         string                       `json:"status"`
	Seed           string                       `json:"seed"`
	RulesSnapshot  TeamRulesConfig              `json:"rules_snapshot"`
	ResultSnapshot TeamGenerationResultSnapshot `json:"result_snapshot"`
	Reason         string                       `json:"reason"`
	CreatedByName  string                       `json:"created_by_name"`
	CreatedAt      time.Time                    `json:"created_at"`
}

type TeamMemberView struct {
	ID              int64      `json:"id"`
	TeamID          int64      `json:"team_id"`
	TeamName        string     `json:"team_name"`
	UserID          int64      `json:"user_id"`
	PublicName      string     `json:"public_name"`
	Category        string     `json:"category"`
	GameRole        string     `json:"game_role"`
	JoinedAt        time.Time  `json:"joined_at"`
	LeftAt          *time.Time `json:"left_at"`
	DepartureReason string     `json:"departure_reason"`
	ChangedByName   string     `json:"changed_by_name"`
}

type ActiveTeamView struct {
	ID             int64            `json:"id"`
	Slug           string           `json:"slug"`
	Name           string           `json:"name"`
	Profile        string           `json:"profile"`
	RepositoryURL  string           `json:"repository_url"`
	HasLogo        bool             `json:"has_logo"`
	Members        []TeamMemberView `json:"members"`
	MissingByCat   map[string]int   `json:"missing_by_category"`
	IsUnderstaffed bool             `json:"is_understaffed"`
}

type UnassignedParticipantView struct {
	UserID     int64  `json:"user_id"`
	PublicName string `json:"public_name"`
	Category   string `json:"category"`
}

type TeamManagementView struct {
	Event                  models.Event                `json:"event"`
	TimeZone               string                      `json:"time_zone"`
	Rules                  *TeamRulesConfig            `json:"rules"`
	CategoryCounts         map[string]int              `json:"category_counts"`
	ActiveTeams            []ActiveTeamView            `json:"active_teams"`
	UnderstaffedTeams      []ActiveTeamView            `json:"understaffed_teams"`
	UnassignedParticipants []UnassignedParticipantView `json:"unassigned_participants"`
	Runs                   []TeamGenerationRunView     `json:"runs"`
	MemberHistory          []TeamMemberView            `json:"member_history"`
	MissingInputs          []MissingInputParticipant   `json:"missing_inputs"`
}

type TeamCreativeInputGroup struct {
	UserID     int64               `json:"user_id"`
	PublicName string              `json:"public_name"`
	Category   string              `json:"category"`
	Items      []CreativeInputItem `json:"items"`
}

type TeamWorkspaceView struct {
	Event                       EventSummary             `json:"event"`
	TimeZone                    string                   `json:"time_zone"`
	RulesText                   string                   `json:"rules_text"`
	JamStartsAt                 time.Time                `json:"jam_starts_at"`
	EffectiveSubmissionDeadline time.Time                `json:"effective_submission_deadline"`
	ServerNow                   time.Time                `json:"server_now"`
	Theme                       *RevealedThemeView       `json:"theme"`
	Team                        ActiveTeamView           `json:"team"`
	LogoURL                     string                   `json:"logo_url"`
	CanEdit                     bool                     `json:"can_edit"`
	IsOrganizer                 bool                     `json:"is_organizer"`
	IsParticipant               bool                     `json:"is_participant"`
	CreativeInputs              []TeamCreativeInputGroup `json:"creative_inputs"`
	Tasks                       []TeamTaskView           `json:"tasks"`
	Devlogs                     []DevlogView             `json:"devlogs"`
	SupportRequests             []SupportRequestView     `json:"support_requests"`
	GameSummary                 *TeamGameSummary         `json:"game_summary"`
	WorkspaceAllocation         *TeamWorkspaceAllocation `json:"workspace_allocation"`
}

func teamSizeBoundsSetting(ctx context.Context, eventID int64) (minSize, maxSize int, hasBounds bool, err error) {
	raw, err := db.SelectOne[string](ctx, `SELECT value::text FROM event_settings
		WHERE event_id = ? AND setting_key = 'takim_boyutu'`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, err
	}
	var b struct {
		Min *int `json:"min"`
		Max *int `json:"max"`
	}
	if json.Unmarshal([]byte(raw), &b) != nil || b.Min == nil || b.Max == nil {
		return 0, 0, false, nil
	}
	return *b.Min, *b.Max, true, nil
}

func randomSeedHex() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func validateTeamRulesInput(rules TeamRulesConfig) error {
	if rules.TeamCount < 1 || rules.TeamCount > 500 {
		return eventInput("takim_sayisi", "Takım sayısı 1 ile 500 arasında olmalıdır.")
	}
	if len(rules.CategoryDistribution) == 0 {
		return eventInput("kategori_dagilimi", "En az bir kategori dağılımı belirtilmelidir.")
	}
	for cat, count := range rules.CategoryDistribution {
		clean := strings.TrimSpace(cat)
		if clean == "" || clean != cat || count < 1 || count > 50 {
			return eventInput("kategori_dagilimi", "Kategori dağılımı geçerli kategori adları ve pozitif sayılar içermelidir.")
		}
	}
	return nil
}

// buildBalancedTeams tohumlu deterministik karıştırma ile önce zorunlu kategori
// kotalarını doğrular ve dağıtır, ardından fazla katılımcıları takımlar arası
// boyut farkı en fazla 1 olacak şekilde dengeli dağıtır.
func buildBalancedTeams(participants []activeParticipantRow, rules TeamRulesConfig, seed string, minSize, maxSize int, hasBounds bool) ([]TeamSnapshot, string) {
	byCat := make(map[string][]activeParticipantRow)
	for _, p := range participants {
		if p.Category == "" {
			continue
		}
		byCat[p.Category] = append(byCat[p.Category], p)
	}
	for cat := range byCat {
		sort.Slice(byCat[cat], func(i, j int) bool {
			return byCat[cat][i].UserID < byCat[cat][j].UserID
		})
	}

	ruleCats := make([]string, 0, len(rules.CategoryDistribution))
	for cat := range rules.CategoryDistribution {
		ruleCats = append(ruleCats, cat)
	}
	sort.Strings(ruleCats)

	// Kabul 10: önce tüm kategorilerde yeterli katılımcı olduğunu doğrula.
	for _, cat := range ruleCats {
		perTeam := rules.CategoryDistribution[cat]
		needed := rules.TeamCount * perTeam
		have := len(byCat[cat])
		if have < needed {
			return nil, fmt.Sprintf("%d takım için %d %s gerekiyor, %d var.", rules.TeamCount, needed, categoryLabelTR(cat), have)
		}
	}

	sum := sha256.Sum256([]byte(seed))
	s1 := binary.LittleEndian.Uint64(sum[0:8])
	s2 := binary.LittleEndian.Uint64(sum[8:16])
	rng := randv2.New(randv2.NewPCG(s1, s2))

	teams := make([]TeamSnapshot, rules.TeamCount)
	catCountsPerTeam := make([]map[string]int, rules.TeamCount)
	for i := range rules.TeamCount {
		teams[i] = TeamSnapshot{
			Index:   i + 1,
			Slug:    fmt.Sprintf("takim-%d", i+1),
			Name:    fmt.Sprintf("Takım %d", i+1),
			Members: []TeamSnapshotMember{},
		}
		catCountsPerTeam[i] = make(map[string]int)
	}

	var extras []activeParticipantRow

	// 1) Kuraldaki zorunlu kategori kotasını her takıma dağıt.
	for _, cat := range ruleCats {
		pool := append([]activeParticipantRow(nil), byCat[cat]...)
		rng.Shuffle(len(pool), func(i, j int) {
			pool[i], pool[j] = pool[j], pool[i]
		})
		perTeam := rules.CategoryDistribution[cat]
		pos := 0
		for tIdx := range rules.TeamCount {
			for range perTeam {
				p := pool[pos]
				pos++
				teams[tIdx].Members = append(teams[tIdx].Members, TeamSnapshotMember{
					UserID:     p.UserID,
					PublicName: p.PublicName,
					Category:   p.Category,
				})
				catCountsPerTeam[tIdx][cat]++
			}
		}
		if pos < len(pool) {
			extras = append(extras, pool[pos:]...)
		}
	}

	// 2) Kuralda belirtilmeyen diğer kategorilerdeki katılımcıları da fazlalara ekle.
	otherCats := make([]string, 0)
	for cat := range byCat {
		if _, inRule := rules.CategoryDistribution[cat]; !inRule {
			otherCats = append(otherCats, cat)
		}
	}
	sort.Strings(otherCats)
	for _, cat := range otherCats {
		pool := append([]activeParticipantRow(nil), byCat[cat]...)
		rng.Shuffle(len(pool), func(i, j int) {
			pool[i], pool[j] = pool[j], pool[i]
		})
		extras = append(extras, pool...)
	}

	// 3) Fazla katılımcıları toplam üye sayısı en az olan takıma (eşitlikte aynı kategoriden en az olana) ata.
	for _, p := range extras {
		bestIdx := 0
		for i := 1; i < len(teams); i++ {
			curLen := len(teams[i].Members)
			bestLen := len(teams[bestIdx].Members)
			if curLen < bestLen ||
				(curLen == bestLen && catCountsPerTeam[i][p.Category] < catCountsPerTeam[bestIdx][p.Category]) {
				bestIdx = i
			}
		}
		teams[bestIdx].Members = append(teams[bestIdx].Members, TeamSnapshotMember{
			UserID:     p.UserID,
			PublicName: p.PublicName,
			Category:   p.Category,
		})
		catCountsPerTeam[bestIdx][p.Category]++
	}

	if hasBounds {
		for _, t := range teams {
			n := len(t.Members)
			if n < minSize || n > maxSize {
				return nil, fmt.Sprintf("Oluşan takım boyutu (%d) etkinliğin takım boyutu sınırları (%d-%d) dışında kalıyor.", n, minSize, maxSize)
			}
		}
	}

	return teams, ""
}

func (Jam) PreviewTeams(ctx context.Context, eventID int64, overrideRules *TeamRulesConfig, seed string, info IstekBilgisi) (int64, error) {
	var runID int64
	var failReason string

	err := db.Transaction(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takım oluşturulamaz.")
		}

		var rules TeamRulesConfig
		if overrideRules != nil {
			rules = *overrideRules
		} else {
			cfg, err := teamRulesSetting(tx, eventID)
			if err != nil {
				return err
			}
			if cfg == nil {
				return eventInput("rules", "Önce etkinlik ayarlarından takım kurallarını (takim_kurallari) tanımlayın.")
			}
			rules = *cfg
		}
		if err := validateTeamRulesInput(rules); err != nil {
			return err
		}

		seed = strings.TrimSpace(seed)
		if len([]rune(seed)) > 120 || strings.ContainsRune(seed, 0) {
			return eventInput("seed", "Tohum değeri en fazla 120 karakter olabilir.")
		}
		if seed == "" {
			generated, err := randomSeedHex()
			if err != nil {
				return err
			}
			seed = generated
		}

		participants, err := loadActiveParticipants(tx, eventID)
		if err != nil {
			return err
		}
		minSize, maxSize, hasBounds, err := teamSizeBoundsSetting(tx, eventID)
		if err != nil {
			return err
		}

		rulesJSON, err := json.Marshal(rules)
		if err != nil {
			return err
		}
		now := date.Now(tx)

		teams, reason := buildBalancedTeams(participants, rules, seed, minSize, maxSize, hasBounds)
		if reason != "" {
			failReason = reason
			id, err := db.SelectOne[int64](tx, `INSERT INTO team_generation_runs
				(event_id, created_by, status, seed, rules_snapshot, result_snapshot, reason, created_at)
				VALUES (?, ?, ?, ?, CAST(? AS jsonb), '{}'::jsonb, ?, ?) RETURNING id`,
				eventID, actor.ID, models.TeamRunFailed, seed, string(rulesJSON), reason, now)
			if err != nil {
				return err
			}
			runID = id
			return auditScoped(tx, info, &actor.ID, &id, &eventID, "takim_onizleme_basarisiz", "team_generation_run",
				nil, &AuditState{TeamRunID: &id, TeamRunStatus: models.TeamRunFailed})
		}

		resultJSON, err := json.Marshal(TeamGenerationResultSnapshot{Teams: teams})
		if err != nil {
			return err
		}
		id, err := db.SelectOne[int64](tx, `INSERT INTO team_generation_runs
			(event_id, created_by, status, seed, rules_snapshot, result_snapshot, reason, created_at)
			VALUES (?, ?, ?, ?, CAST(? AS jsonb), CAST(? AS jsonb), NULL, ?) RETURNING id`,
			eventID, actor.ID, models.TeamRunPreview, seed, string(rulesJSON), string(resultJSON), now)
		if err != nil {
			return err
		}
		runID = id
		tc := len(teams)
		return auditScoped(tx, info, &actor.ID, &id, &eventID, "takim_onizleme_olusturuldu", "team_generation_run",
			nil, &AuditState{TeamRunID: &id, TeamRunStatus: models.TeamRunPreview, TeamCount: &tc})
	})
	if err != nil {
		return 0, err
	}
	if failReason != "" {
		return runID, eventInput("rules", failReason)
	}
	return runID, nil
}

func (Jam) ApplyTeamRun(ctx context.Context, eventID, runID int64, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		// Kilit sırası (KARARLAR.md): etkinlik -> aktif üyelikler -> run.
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takım dağılımı uygulanamaz.")
		}

		if _, err := db.Select[int64](tx, `SELECT id FROM team_members
			WHERE event_id = ? AND left_at IS NULL ORDER BY id ASC FOR UPDATE`, eventID); err != nil {
			return err
		}

		run, err := db.SelectOne[struct {
			ID             int64
			Status         string
			ResultSnapshot string
		}](tx, `SELECT id, status, result_snapshot::text AS result_snapshot
			FROM team_generation_runs WHERE event_id = ? AND id = ? FOR UPDATE`, eventID, runID)
		if err != nil {
			return err
		}
		if run.Status != models.TeamRunPreview {
			return eventInput("run", "Yalnızca ön izleme durumundaki takım dağılımları uygulanabilir.")
		}

		var snap TeamGenerationResultSnapshot
		if err := json.Unmarshal([]byte(run.ResultSnapshot), &snap); err != nil || len(snap.Teams) == 0 {
			return eventInput("run", "Ön izleme verisi geçersiz.")
		}

		// Ön izlemedeki tüm katılımcıların hâlâ aktif participant olduğunu doğrula.
		activeParts, err := loadActiveParticipants(tx, eventID)
		if err != nil {
			return err
		}
		activeSet := make(map[int64]string, len(activeParts))
		for _, p := range activeParts {
			activeSet[p.UserID] = p.Category
		}
		for _, t := range snap.Teams {
			for _, m := range t.Members {
				cat, ok := activeSet[m.UserID]
				if !ok || cat == "" {
					return eventInput("run", "Ön izlemedeki bir katılımcı artık etkinlikte aktif değil; yeni ön izleme oluşturun.")
				}
			}
		}

		now := date.Now(tx)
		if _, err := db.Exec(tx, `UPDATE team_members
			SET left_at = ?, changed_by = ?, departure_reason = ?
			WHERE event_id = ? AND left_at IS NULL`, now, actor.ID, "Yeni takım dağılımı uygulandı", eventID); err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE teams SET archived_at = ? WHERE event_id = ? AND archived_at IS NULL`, now, eventID); err != nil {
			return err
		}

		for _, t := range snap.Teams {
			slug := fmt.Sprintf("takim-%d-r%d", t.Index, run.ID)
			teamID, err := db.SelectOne[int64](tx, `INSERT INTO teams (event_id, generation_run_id, slug, name)
				VALUES (?, ?, ?, ?) RETURNING id`, eventID, run.ID, slug, t.Name)
			if err != nil {
				return err
			}
			for _, m := range t.Members {
				cat := activeSet[m.UserID]
				if _, err := db.Exec(tx, `INSERT INTO team_members
					(event_id, team_id, user_id, participant_role, category, joined_at, changed_by)
					VALUES (?, ?, ?, 'participant', ?, ?, ?)`, eventID, teamID, m.UserID, cat, now, actor.ID); err != nil {
					return err
				}
			}
		}

		if _, err := db.Exec(tx, `UPDATE team_generation_runs SET status = ? WHERE event_id = ? AND id = ?`,
			models.TeamRunApplied, eventID, run.ID); err != nil {
			return err
		}
		if _, err := db.Exec(tx, `UPDATE team_generation_runs SET status = ? WHERE event_id = ? AND id <> ? AND status = ?`,
			models.TeamRunDiscarded, eventID, run.ID, models.TeamRunPreview); err != nil {
			return err
		}

		tc := len(snap.Teams)
		return auditScoped(tx, info, &actor.ID, &run.ID, &eventID, "takim_dagilimi_uygulandi", "team_generation_run",
			&AuditState{TeamRunID: &run.ID, TeamRunStatus: models.TeamRunPreview},
			&AuditState{TeamRunID: &run.ID, TeamRunStatus: models.TeamRunApplied, TeamCount: &tc})
	})
}

func (Jam) MoveMember(ctx context.Context, eventID, userID, targetTeamID int64, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takım üyeliği değiştirilemez.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Üye taşıma gerekçesi zorunludur (en fazla 500 karakter).")
		}

		current, err := db.SelectOne[struct {
			ID       int64
			TeamID   int64
			Category string
		}](tx, `SELECT id, team_id, category FROM team_members
			WHERE event_id = ? AND user_id = ? AND left_at IS NULL FOR UPDATE`, eventID, userID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("user_id", "Kullanıcının bu etkinlikte aktif takım üyeliği bulunamadı.")
		}
		if err != nil {
			return err
		}
		if current.TeamID == targetTeamID {
			return eventInput("target_team_id", "Katılımcı zaten seçilen takımda.")
		}

		target, err := db.SelectOne[int64](tx, `SELECT id FROM teams
			WHERE event_id = ? AND id = ? AND archived_at IS NULL FOR SHARE`, eventID, targetTeamID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("target_team_id", "Hedef takım bulunamadı veya arşivlenmiş.")
		}
		if err != nil {
			return err
		}

		now := date.Now(tx)
		if _, err := db.Exec(tx, `UPDATE team_members SET left_at = ?, changed_by = ?, departure_reason = ? WHERE id = ?`,
			now, actor.ID, reason, current.ID); err != nil {
			return err
		}
		newMemberID, err := db.SelectOne[int64](tx, `INSERT INTO team_members
			(event_id, team_id, user_id, participant_role, category, joined_at, changed_by)
			VALUES (?, ?, ?, 'participant', ?, ?, ?) RETURNING id`, eventID, target, userID, current.Category, now, actor.ID)
		if err != nil {
			return err
		}

		oldTeam := current.TeamID
		return auditScoped(tx, info, &actor.ID, &newMemberID, &eventID, "takim_uyesi_tasindi", "team_member",
			&AuditState{TeamID: &oldTeam, Category: current.Category},
			&AuditState{TeamID: &target, Category: current.Category})
	})
}

func (Jam) RemoveMemberFromTeam(ctx context.Context, eventID, userID int64, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takım üyeliği değiştirilemez.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Takımdan çıkarma gerekçesi zorunludur (en fazla 500 karakter).")
		}

		current, err := db.SelectOne[struct {
			ID       int64
			TeamID   int64
			Category string
		}](tx, `SELECT id, team_id, category FROM team_members
			WHERE event_id = ? AND user_id = ? AND left_at IS NULL FOR UPDATE`, eventID, userID)
		if errors.Is(err, sql.ErrNoRows) {
			return eventInput("user_id", "Kullanıcının bu etkinlikte aktif takım üyeliği bulunamadı.")
		}
		if err != nil {
			return err
		}

		now := date.Now(tx)
		if _, err := db.Exec(tx, `UPDATE team_members SET left_at = ?, changed_by = ?, departure_reason = ? WHERE id = ?`,
			now, actor.ID, reason, current.ID); err != nil {
			return err
		}
		oldTeam := current.TeamID
		return auditScoped(tx, info, &actor.ID, &current.ID, &eventID, "takim_uyesi_cikarildi", "team_member",
			&AuditState{TeamID: &oldTeam, Category: current.Category}, nil)
	})
}

func (Jam) AddUnassignedMember(ctx context.Context, eventID, teamID, userID int64, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takım üyeliği değiştirilemez.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Üye ekleme gerekçesi zorunludur (en fazla 500 karakter).")
		}

		if _, err := db.SelectOne[int64](tx, `SELECT id FROM teams
			WHERE event_id = ? AND id = ? AND archived_at IS NULL FOR SHARE`, eventID, teamID); err != nil {
			return err
		}

		parts, err := loadActiveParticipants(tx, eventID)
		if err != nil {
			return err
		}
		var category string
		found := false
		for _, p := range parts {
			if p.UserID == userID {
				category = p.Category
				found = true
				break
			}
		}
		if !found || category == "" {
			return eventInput("user_id", "Kullanıcı bu etkinlikte aktif ve kategorisi tanımlı bir katılımcı olmalıdır.")
		}

		now := date.Now(tx)
		newID, err := db.SelectOne[int64](tx, `INSERT INTO team_members
			(event_id, team_id, user_id, participant_role, category, joined_at, changed_by)
			VALUES (?, ?, ?, 'participant', ?, ?, ?) RETURNING id`, eventID, teamID, userID, category, now, actor.ID)
		if db.IsUniqueViolation(err) {
			return eventInput("user_id", "Bu katılımcı zaten aktif bir takımda yer alıyor.")
		}
		if err != nil {
			return err
		}

		return auditScoped(tx, info, &actor.ID, &newID, &eventID, "takim_uyesi_eklendi", "team_member",
			nil, &AuditState{TeamID: &teamID, Category: category})
	})
}

func (Jam) MergeTeams(ctx context.Context, eventID, sourceTeamID, targetTeamID int64, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte takımlar birleştirilemez.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Birleştirme gerekçesi zorunludur (en fazla 500 karakter).")
		}
		if sourceTeamID == targetTeamID {
			return eventInput("target_team_id", "Kaynak ve hedef takım farklı olmalıdır.")
		}

		if _, err := db.SelectOne[int64](tx, `SELECT id FROM teams WHERE event_id = ? AND id = ? AND archived_at IS NULL FOR UPDATE`, eventID, sourceTeamID); err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM teams WHERE event_id = ? AND id = ? AND archived_at IS NULL FOR UPDATE`, eventID, targetTeamID); err != nil {
			return err
		}

		members, err := db.Select[struct {
			ID       int64
			UserID   int64
			Category string
		}](tx, `SELECT id, user_id, category FROM team_members
			WHERE event_id = ? AND team_id = ? AND left_at IS NULL ORDER BY id ASC FOR UPDATE`, eventID, sourceTeamID)
		if err != nil {
			return err
		}

		now := date.Now(tx)
		for _, m := range members {
			if _, err := db.Exec(tx, `UPDATE team_members SET left_at = ?, changed_by = ?, departure_reason = ? WHERE id = ?`,
				now, actor.ID, reason, m.ID); err != nil {
				return err
			}
			if _, err := db.Exec(tx, `INSERT INTO team_members
				(event_id, team_id, user_id, participant_role, category, joined_at, changed_by)
				VALUES (?, ?, ?, 'participant', ?, ?, ?)`, eventID, targetTeamID, m.UserID, m.Category, now, actor.ID); err != nil {
				return err
			}
		}

		if _, err := db.Exec(tx, `UPDATE teams SET archived_at = ? WHERE event_id = ? AND id = ?`, now, eventID, sourceTeamID); err != nil {
			return err
		}

		return auditScoped(tx, info, &actor.ID, &targetTeamID, &eventID, "takimlar_birlestirildi", "team",
			&AuditState{TeamID: &sourceTeamID}, &AuditState{TeamID: &targetTeamID})
	})
}

func withdrawParticipantTx(tx context.Context, eventID, targetUserID, actorUserID int64, reason string, info IstekBilgisi) error {
	if err := guardSampleAccount(tx, targetUserID); errors.Is(err, ErrSampleAccount) {
		return eventInput("user_id", err.Error())
	} else if err != nil {
		return err
	}
	now := date.Now(tx)

	// 1) Katılımcı üyeliğini kapat.
	if _, err := db.Exec(tx, `UPDATE event_memberships SET revoked_at = ?
		WHERE event_id = ? AND user_id = ? AND role = ? AND revoked_at IS NULL`,
		now, eventID, targetUserID, models.EventParticipant); err != nil {
		return err
	}

	// 2) Onaylı daveti 'withdrawn' yaparak kontenjan koltuğunu bırak (invitations_status_guard trigger).
	if _, err := db.Exec(tx, `UPDATE invitations SET status = 'withdrawn', responded_at = ?
		WHERE event_id = ? AND user_id = ? AND status = 'confirmed'`, now, eventID, targetUserID); err != nil {
		return err
	}

	// 3) Aktif takım üyeliğini gerekçeyle kapat (geçmiş korunur).
	if _, err := db.Exec(tx, `UPDATE team_members SET left_at = ?, changed_by = ?, departure_reason = ?
		WHERE event_id = ? AND user_id = ? AND left_at IS NULL`,
		now, actorUserID, reason, eventID, targetUserID); err != nil {
		return err
	}

	return auditScoped(tx, info, &actorUserID, &targetUserID, &eventID, "katilimci_ayrildi", "event_membership",
		&AuditState{Role: models.EventParticipant}, nil)
}

func (Jam) LeaveEvent(ctx context.Context, slug, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, user, err := loadEventBySlugForMember(tx, slug)
		if err != nil {
			return err
		}
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE id = ? FOR UPDATE`, event.ID); err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikten ayrılınamaz.")
		}
		isPart, err := models.HasEventRole(tx, user, event.ID, models.EventParticipant)
		if err != nil {
			return err
		}
		if !isPart {
			return sql.ErrNoRows
		}
		reason = strings.TrimSpace(reason)
		if reason == "" {
			reason = "Katılımcı etkinlikten ayrıldı"
		}
		if len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Gerekçe en fazla 500 karakter olabilir.")
		}
		return withdrawParticipantTx(tx, event.ID, user.ID, user.ID, reason, info)
	})
}

func (Jam) RemoveParticipantFromEvent(ctx context.Context, eventID, targetUserID int64, reason string, info IstekBilgisi) error {
	return runWithDeadlockRetry(ctx, func(tx context.Context) error {
		event, actor, err := lockEventForOrganizer(tx, eventID)
		if err != nil {
			return err
		}
		if event.Status == models.EventArchived {
			return eventInput("status", "Arşivlenmiş etkinlikte katılımcı çıkarılamaz.")
		}
		reason = strings.TrimSpace(reason)
		if reason == "" || len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
			return eventInput("reason", "Katılımcılığı sonlandırma gerekçesi zorunludur (en fazla 500 karakter).")
		}
		hasRole, err := db.SelectOne[bool](tx, `SELECT EXISTS (
			SELECT 1 FROM event_memberships
			WHERE event_id = ? AND user_id = ? AND role = ? AND revoked_at IS NULL
		)`, eventID, targetUserID, models.EventParticipant)
		if err != nil {
			return err
		}
		if !hasRole {
			return eventInput("user_id", "Kullanıcının bu etkinlikte aktif katılımcı rolü bulunamadı.")
		}
		return withdrawParticipantTx(tx, eventID, targetUserID, actor.ID, reason, info)
	})
}

func loadActiveTeamsWithMembers(ctx context.Context, eventID int64, rules *TeamRulesConfig) ([]ActiveTeamView, []ActiveTeamView, map[int64]bool, error) {
	teams, err := db.Select[struct {
		ID            int64
		Slug          string
		Name          string
		Profile       string
		RepositoryURL string
		HasLogo       bool
	}](ctx, `SELECT id, slug, name, coalesce(profile, '') AS profile,
		coalesce(repository_url, '') AS repository_url, (logo_file_id IS NOT NULL) AS has_logo
		FROM teams
		WHERE event_id = ? AND archived_at IS NULL
		ORDER BY id ASC`, eventID)
	if err != nil {
		return nil, nil, nil, err
	}

	members, err := db.Select[TeamMemberView](ctx, `SELECT tm.id, tm.team_id, t.name AS team_name,
		tm.user_id, coalesce(em.public_name, u.name) AS public_name, tm.category,
		coalesce(tm.game_role, '') AS game_role, tm.joined_at, tm.left_at,
		coalesce(tm.departure_reason, '') AS departure_reason, actor.name AS changed_by_name
		FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
		JOIN users u ON u.id = tm.user_id
		JOIN users actor ON actor.id = tm.changed_by
		LEFT JOIN event_memberships em
			ON em.event_id = tm.event_id AND em.user_id = tm.user_id AND em.role = 'participant' AND em.revoked_at IS NULL
		WHERE tm.event_id = ? AND tm.left_at IS NULL AND t.archived_at IS NULL
		ORDER BY tm.team_id ASC, tm.category ASC, tm.id ASC`, eventID)
	if err != nil {
		return nil, nil, nil, err
	}

	byTeam := make(map[int64][]TeamMemberView)
	assignedUsers := make(map[int64]bool, len(members))
	for _, m := range members {
		byTeam[m.TeamID] = append(byTeam[m.TeamID], m)
		assignedUsers[m.UserID] = true
	}

	activeOut := make([]ActiveTeamView, 0, len(teams))
	understaffed := []ActiveTeamView{}
	for _, t := range teams {
		ms := byTeam[t.ID]
		if ms == nil {
			ms = []TeamMemberView{}
		}
		missing := make(map[string]int)
		isUnder := false
		if rules != nil {
			counts := make(map[string]int)
			for _, m := range ms {
				counts[m.Category]++
			}
			for cat, req := range rules.CategoryDistribution {
				if counts[cat] < req {
					missing[cat] = req - counts[cat]
					isUnder = true
				}
			}
		}
		tv := ActiveTeamView{
			ID:             t.ID,
			Slug:           t.Slug,
			Name:           t.Name,
			Profile:        t.Profile,
			RepositoryURL:  t.RepositoryURL,
			HasLogo:        t.HasLogo,
			Members:        ms,
			MissingByCat:   missing,
			IsUnderstaffed: isUnder,
		}
		activeOut = append(activeOut, tv)
		if isUnder {
			understaffed = append(understaffed, tv)
		}
	}
	return activeOut, understaffed, assignedUsers, nil
}

func (Jam) TeamManagementOverview(ctx context.Context, eventID int64) (TeamManagementView, error) {
	if _, err := requireEventOrganizer(ctx, eventID); err != nil {
		return TeamManagementView{}, err
	}
	event, err := db.SelectOne[models.Event](ctx, "SELECT "+eventColumns+" FROM events WHERE id = ?", eventID)
	if err != nil {
		return TeamManagementView{}, err
	}
	rules, err := teamRulesSetting(ctx, eventID)
	if err != nil {
		return TeamManagementView{}, err
	}
	participants, err := loadActiveParticipants(ctx, eventID)
	if err != nil {
		return TeamManagementView{}, err
	}
	catCounts := make(map[string]int)
	for _, p := range participants {
		if p.Category != "" {
			catCounts[p.Category]++
		}
	}

	activeTeams, understaffed, assignedUsers, err := loadActiveTeamsWithMembers(ctx, eventID, rules)
	if err != nil {
		return TeamManagementView{}, err
	}

	unassigned := []UnassignedParticipantView{}
	for _, p := range participants {
		if !assignedUsers[p.UserID] {
			unassigned = append(unassigned, UnassignedParticipantView{
				UserID:     p.UserID,
				PublicName: p.PublicName,
				Category:   p.Category,
			})
		}
	}

	runRows, err := db.Select[struct {
		ID             int64
		Status         string
		Seed           string
		RulesSnapshot  string
		ResultSnapshot string
		Reason         string
		CreatedByName  string
		CreatedAt      time.Time
	}](ctx, `SELECT r.id, r.status, coalesce(r.seed, '') AS seed,
		r.rules_snapshot::text AS rules_snapshot, r.result_snapshot::text AS result_snapshot,
		coalesce(r.reason, '') AS reason, u.name AS created_by_name, r.created_at
		FROM team_generation_runs r
		JOIN users u ON u.id = r.created_by
		WHERE r.event_id = ?
		ORDER BY r.id DESC
		LIMIT 20`, eventID)
	if err != nil {
		return TeamManagementView{}, err
	}
	runs := make([]TeamGenerationRunView, 0, len(runRows))
	for _, r := range runRows {
		var rulesSnap TeamRulesConfig
		_ = json.Unmarshal([]byte(r.RulesSnapshot), &rulesSnap)
		var resSnap TeamGenerationResultSnapshot
		_ = json.Unmarshal([]byte(r.ResultSnapshot), &resSnap)
		if resSnap.Teams == nil {
			resSnap.Teams = []TeamSnapshot{}
		}
		runs = append(runs, TeamGenerationRunView{
			ID:             r.ID,
			Status:         r.Status,
			Seed:           r.Seed,
			RulesSnapshot:  rulesSnap,
			ResultSnapshot: resSnap,
			Reason:         r.Reason,
			CreatedByName:  r.CreatedByName,
			CreatedAt:      r.CreatedAt,
		})
	}

	history, err := db.Select[TeamMemberView](ctx, `SELECT tm.id, tm.team_id, t.name AS team_name,
		tm.user_id, u.name AS public_name, tm.category,
		coalesce(tm.game_role, '') AS game_role, tm.joined_at, tm.left_at,
		coalesce(tm.departure_reason, '') AS departure_reason, actor.name AS changed_by_name
		FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
		JOIN users u ON u.id = tm.user_id
		JOIN users actor ON actor.id = tm.changed_by
		WHERE tm.event_id = ?
		ORDER BY tm.id DESC
		LIMIT 100`, eventID)
	if err != nil {
		return TeamManagementView{}, err
	}
	if history == nil {
		history = []TeamMemberView{}
	}

	missingInputs, err := loadMissingInputsSummary(ctx, eventID)
	if err != nil {
		return TeamManagementView{}, err
	}

	return TeamManagementView{
		Event:                  event,
		TimeZone:               eventTimeZone(ctx, eventID),
		Rules:                  rules,
		CategoryCounts:         catCounts,
		ActiveTeams:            activeTeams,
		UnderstaffedTeams:      understaffed,
		UnassignedParticipants: unassigned,
		Runs:                   runs,
		MemberHistory:          history,
		MissingInputs:          missingInputs,
	}, nil
}

type teamAccessContext struct {
	Event         models.Event
	User          *models.User
	TeamID        int64
	IsOrganizer   bool
	IsParticipant bool
}

func resolveTeamAccess(ctx context.Context, slug string, requestedTeamID int64) (teamAccessContext, error) {
	event, user, err := loadEventBySlugForMember(ctx, slug)
	if err != nil {
		return teamAccessContext{}, err
	}
	isOrg, err := models.IsEventOrganizer(ctx, user, event.ID)
	if err != nil {
		return teamAccessContext{}, err
	}
	isPart, err := models.HasEventRole(ctx, user, event.ID, models.EventParticipant)
	if err != nil {
		return teamAccessContext{}, err
	}
	if !isOrg && !isPart {
		return teamAccessContext{}, sql.ErrNoRows
	}
	if event.Status == models.EventDraft && !isOrg {
		return teamAccessContext{}, sql.ErrNoRows
	}

	// Önce katılımcının kendi aktif takımı var mı bak.
	var ownTeamID int64
	if isPart {
		tid, err := db.SelectOne[int64](ctx, `SELECT tm.team_id
			FROM team_members tm
			JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
			WHERE tm.event_id = ? AND tm.user_id = ? AND tm.left_at IS NULL AND t.archived_at IS NULL
			LIMIT 1`, event.ID, user.ID)
		if err == nil {
			ownTeamID = tid
		} else if !errors.Is(err, sql.ErrNoRows) {
			return teamAccessContext{}, err
		}
	}

	var teamID int64
	if requestedTeamID > 0 {
		if isOrg {
			// Organizatör etkinliğin herhangi bir aktif takımına erişebilir.
			tid, err := db.SelectOne[int64](ctx, `SELECT id FROM teams
				WHERE event_id = ? AND id = ? AND archived_at IS NULL`, event.ID, requestedTeamID)
			if err != nil {
				return teamAccessContext{}, err
			}
			teamID = tid
		} else {
			// Katılımcı yalnız kendi aktif takımına erişebilir; başka takım 404!
			if ownTeamID == 0 || ownTeamID != requestedTeamID {
				return teamAccessContext{}, sql.ErrNoRows
			}
			teamID = ownTeamID
		}
	} else {
		if ownTeamID > 0 {
			teamID = ownTeamID
		} else if isOrg {
			tid, err := db.SelectOne[int64](ctx, `SELECT id FROM teams
				WHERE event_id = ? AND archived_at IS NULL ORDER BY id ASC LIMIT 1`, event.ID)
			if err != nil {
				return teamAccessContext{}, err
			}
			teamID = tid
		} else {
			return teamAccessContext{}, sql.ErrNoRows
		}
	}

	return teamAccessContext{
		Event:         event,
		User:          user,
		TeamID:        teamID,
		IsOrganizer:   isOrg,
		IsParticipant: isPart && ownTeamID == teamID,
	}, nil
}

// CurrentTeamURL menüdeki "Takımım" bağlantısıdır: kullanıcının yayındaki etkinlikteki aktif takımı,
// birden fazlaysa jam'i en geç başlayan. Koşullar resolveTeamAccess ile aynıdır; bağlantı 404'e çıkmaz.
func CurrentTeamURL(ctx context.Context, userID int64) (string, error) {
	slug, err := db.SelectOne[string](ctx, `SELECT e.slug FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id AND t.archived_at IS NULL
		JOIN events e ON e.id = tm.event_id AND e.status = 'published'
		JOIN event_memberships m ON m.event_id = tm.event_id AND m.user_id = tm.user_id
			AND m.role = 'participant' AND m.revoked_at IS NULL
		WHERE tm.user_id = ? AND tm.left_at IS NULL
		ORDER BY e.jam_starts_at DESC, e.id DESC LIMIT 1`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return "/etkinlikler/" + url.PathEscape(slug) + "/takim", nil
}

func (Jam) TeamWorkspace(ctx context.Context, slug string, requestedTeamID int64) (TeamWorkspaceView, error) {
	access, err := resolveTeamAccess(ctx, slug, requestedTeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}

	teamRow, err := db.SelectOne[struct {
		ID            int64
		Slug          string
		Name          string
		Profile       string
		RepositoryURL string
		HasLogo       bool
	}](ctx, `SELECT id, slug, name, coalesce(profile, '') AS profile,
		coalesce(repository_url, '') AS repository_url, (logo_file_id IS NOT NULL) AS has_logo
		FROM teams WHERE event_id = ? AND id = ? AND archived_at IS NULL`, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}

	members, err := db.Select[TeamMemberView](ctx, `SELECT tm.id, tm.team_id, t.name AS team_name,
		tm.user_id, coalesce(em.public_name, u.name) AS public_name, tm.category,
		coalesce(tm.game_role, '') AS game_role, tm.joined_at, tm.left_at,
		coalesce(tm.departure_reason, '') AS departure_reason, actor.name AS changed_by_name
		FROM team_members tm
		JOIN teams t ON t.event_id = tm.event_id AND t.id = tm.team_id
		JOIN users u ON u.id = tm.user_id
		JOIN users actor ON actor.id = tm.changed_by
		LEFT JOIN event_memberships em
			ON em.event_id = tm.event_id AND em.user_id = tm.user_id AND em.role = 'participant' AND em.revoked_at IS NULL
		WHERE tm.event_id = ? AND tm.team_id = ? AND tm.left_at IS NULL
		ORDER BY tm.category ASC, tm.id ASC`, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	if members == nil {
		members = []TeamMemberView{}
	}

	// Yalnız bu takımın aktif üyelerinin yaratıcı girdileri çekilir.
	inputRows, err := db.Select[struct {
		UserID     int64
		InputType  string
		Position   int
		InputValue string
	}](ctx, `SELECT ci.user_id, ci.input_type, ci.position, ci.input_value
		FROM creative_inputs ci
		JOIN team_members tm
			ON tm.event_id = ci.event_id AND tm.user_id = ci.user_id AND tm.team_id = ? AND tm.left_at IS NULL
		WHERE ci.event_id = ?
		ORDER BY ci.user_id ASC, ci.input_type ASC, ci.position ASC`, access.TeamID, access.Event.ID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	inputsByUser := make(map[int64][]CreativeInputItem)
	for _, r := range inputRows {
		inputsByUser[r.UserID] = append(inputsByUser[r.UserID], CreativeInputItem{
			InputType:  r.InputType,
			Position:   r.Position,
			InputValue: r.InputValue,
		})
	}
	creativeGroups := make([]TeamCreativeInputGroup, 0, len(members))
	for _, m := range members {
		items := inputsByUser[m.UserID]
		if items == nil {
			items = []CreativeInputItem{}
		}
		creativeGroups = append(creativeGroups, TeamCreativeInputGroup{
			UserID:     m.UserID,
			PublicName: m.PublicName,
			Category:   m.Category,
			Items:      items,
		})
	}

	// Kabul 11: tema sorgu düzeyinde reveal_at <= date.Now(ctx) ile korunur.
	theme, err := (Jam{}).RevealedTheme(ctx, access.Event.ID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	deadline, err := (Jam{}).EffectiveSubmissionDeadline(ctx, access.Event.ID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}

	logoURL := ""
	if teamRow.HasLogo {
		logoURL = fmt.Sprintf("/etkinlikler/%s/takim/%d/logo", access.Event.Slug, teamRow.ID)
	}

	tasks, err := listTeamTasks(ctx, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	devlogs, err := listDevlogs(ctx, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	supports, err := listTeamSupportRequests(ctx, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}
	gameSummary, err := loadTeamGameSummary(ctx, access.Event.ID, access.TeamID)
	if err != nil {
		return TeamWorkspaceView{}, err
	}

	now := date.Now(ctx)
	allocation, err := currentTeamWorkspace(ctx, access.Event.ID, access.TeamID, now)
	if err != nil {
		return TeamWorkspaceView{}, err
	}

	return TeamWorkspaceView{
		Event: EventSummary{
			ID:        access.Event.ID,
			Slug:      access.Event.Slug,
			Name:      access.Event.Name,
			EventYear: access.Event.EventYear,
			Status:    access.Event.Status,
		},
		TimeZone:                    eventTimeZone(ctx, access.Event.ID),
		RulesText:                   access.Event.Rules,
		JamStartsAt:                 access.Event.JamStartsAt,
		EffectiveSubmissionDeadline: deadline,
		ServerNow:                   now,
		Theme:                       theme,
		Team: ActiveTeamView{
			ID:            teamRow.ID,
			Slug:          teamRow.Slug,
			Name:          teamRow.Name,
			Profile:       teamRow.Profile,
			RepositoryURL: teamRow.RepositoryURL,
			HasLogo:       teamRow.HasLogo,
			Members:       members,
			MissingByCat:  map[string]int{},
		},
		LogoURL:             logoURL,
		CanEdit:             access.Event.Status != models.EventArchived && (access.IsParticipant || access.IsOrganizer),
		IsOrganizer:         access.IsOrganizer,
		IsParticipant:       access.IsParticipant,
		CreativeInputs:      creativeGroups,
		Tasks:               tasks,
		Devlogs:             devlogs,
		SupportRequests:     supports,
		GameSummary:         gameSummary,
		WorkspaceAllocation: allocation,
	}, nil
}

func storeTeamLogoUpload(ctx context.Context, eventID, teamID int64, upload *web.Upload) (key, mimeType string, sizeBytes int64, sum []byte, err error) {
	if upload.Size <= 0 || upload.Size > models.MaxTeamLogoBytes {
		return "", "", 0, nil, eventInput("logo", "Logo dosyası en fazla 2 MB olabilir.")
	}
	f, err := upload.Open()
	if err != nil {
		return "", "", 0, nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, models.MaxTeamLogoBytes+1))
	if err != nil {
		return "", "", 0, nil, err
	}
	if len(data) == 0 || len(data) > models.MaxTeamLogoBytes {
		return "", "", 0, nil, eventInput("logo", "Logo dosyası en fazla 2 MB olabilir.")
	}
	if err := rejectEICAR(data, "logo"); err != nil {
		return "", "", 0, nil, err
	}

	var ext string
	switch {
	case len(data) >= len(pngMagicHeader) && bytes.Equal(data[:len(pngMagicHeader)], pngMagicHeader):
		mimeType = "image/png"
		ext = ".png"
	case len(data) >= len(jpegMagicHeader) && bytes.Equal(data[:len(jpegMagicHeader)], jpegMagicHeader):
		mimeType = "image/jpeg"
		ext = ".jpg"
	default:
		return "", "", 0, nil, eventInput("logo", "Logo dosyası geçerli bir PNG veya JPEG görseli olmalıdır.")
	}

	digest := sha256.Sum256(data)
	var rnd [32]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", "", 0, nil, err
	}
	key = fmt.Sprintf("team-logos/%d/%d/%s%s", eventID, teamID, hex.EncodeToString(rnd[:]), ext)
	if err := storage.From(ctx).Put(ctx, key, data); err != nil {
		return "", "", 0, nil, err
	}
	return key, mimeType, int64(len(data)), digest[:], nil
}

func (Jam) UpdateTeamProfile(ctx context.Context, slug string, requestedTeamID int64, name, profile, repoURL string, logo *web.Upload, info IstekBilgisi) error {
	access, err := resolveTeamAccess(ctx, slug, requestedTeamID)
	if err != nil {
		return err
	}
	if access.Event.Status == models.EventArchived {
		return eventInput("status", "Arşivlenmiş etkinlikte takım profili düzenlenemez.")
	}

	name = strings.TrimSpace(name)
	profile = strings.TrimSpace(profile)
	repoURL = strings.TrimSpace(repoURL)
	if name == "" || len([]rune(name)) > 120 || strings.ContainsRune(name, 0) {
		return eventInput("name", "Takım adı 1 ile 120 karakter arasında olmalıdır.")
	}
	if len([]rune(profile)) > 4000 || strings.ContainsRune(profile, 0) {
		return eventInput("profile", "Takım profili en fazla 4000 karakter olabilir.")
	}
	repoURL, err = validateGitHubRepoURL("repository_url", repoURL)
	if err != nil {
		return err
	}

	var storedKey, storedMime string
	var storedSize int64
	var storedHash []byte
	if logo != nil {
		storedKey, storedMime, storedSize, storedHash, err = storeTeamLogoUpload(ctx, access.Event.ID, access.TeamID, logo)
		if err != nil {
			return err
		}
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
		// Transaction içinde üyeliği tekrar doğrula (Kabul 12 yarış koruması).
		recheck, err := resolveTeamAccess(tx, slug, access.TeamID)
		if err != nil {
			return err
		}
		var logoFileID any
		if storedKey != "" {
			ownerID := recheck.User.ID
			tid := recheck.TeamID
			fid, err := insertFile(tx, fileRow{
				EventID:     recheck.Event.ID,
				OwnerUserID: &ownerID,
				TeamID:      &tid,
				QuotaScope:  quotaScopeTeam,
				StorageKey:  storedKey,
				Visibility:  "private",
				MimeType:    storedMime,
				SizeBytes:   storedSize,
				SHA256:      storedHash,
			}, "logo")
			if err != nil {
				return err
			}
			logoFileID = fid
		}

		if logoFileID != nil {
			if _, err := db.Exec(tx, `UPDATE teams SET name = ?, profile = NULLIF(?, ''), repository_url = NULLIF(?, ''), logo_file_id = ?
				WHERE event_id = ? AND id = ? AND archived_at IS NULL`,
				name, profile, repoURL, logoFileID, recheck.Event.ID, recheck.TeamID); err != nil {
				return err
			}
		} else {
			if _, err := db.Exec(tx, `UPDATE teams SET name = ?, profile = NULLIF(?, ''), repository_url = NULLIF(?, '')
				WHERE event_id = ? AND id = ? AND archived_at IS NULL`,
				name, profile, repoURL, recheck.Event.ID, recheck.TeamID); err != nil {
				return err
			}
		}

		tid := recheck.TeamID
		return auditScoped(tx, info, &recheck.User.ID, &tid, &recheck.Event.ID, "takim_profili_guncellendi", "team",
			nil, &AuditState{TeamID: &tid})
	})
	if err != nil && storedKey != "" {
		_ = storage.From(ctx).Delete(ctx, storedKey)
	}
	return err
}

func (Jam) TeamLogoFile(ctx context.Context, slug string, teamID int64) (storageKey, mimeType string, err error) {
	access, err := resolveTeamAccess(ctx, slug, teamID)
	if err != nil {
		return "", "", err
	}
	row, err := db.SelectOne[struct {
		StorageKey string
		MimeType   string
	}](ctx, `SELECT f.storage_key, f.mime_type
		FROM teams t
		JOIN files f ON f.event_id = t.event_id AND f.id = t.logo_file_id
		WHERE t.event_id = ? AND t.id = ? AND t.archived_at IS NULL`, access.Event.ID, access.TeamID)
	if err != nil {
		return "", "", err
	}
	return row.StorageKey, row.MimeType, nil
}
