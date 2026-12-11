package etkinlik

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// RequireJamOrganizer takım ve tema yönetimi için yalnız etkinliğin aktif organizatörüne izin verir.
// Sistem yöneticisi etkinliğe ayrıca organizatör atanmamışsa 404 alır (Kabul 11).
type RequireJamOrganizer struct{}

func (RequireJamOrganizer) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.EventOrganizerOnly(eventID(r))); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

func jamRespondError(err error) *web.Response {
	var invalid *services.EventInputError
	if errors.As(err, &invalid) {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if errors.Is(err, sql.ErrNoRows) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func jamSaved(r *web.Request, subpage, message string) *web.Response {
	inertia.Flash(r, "notice", message)
	return web.Redirect(management + "/" + strconv.FormatInt(eventID(r), 10) + "/" + subpage)
}

func TeamsIndex(r *web.Request) *web.Response {
	overview, err := services.From(r).Jam.TeamManagementOverview(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/Takimlar", inertia.Props{"overview": overview})
}

type teamPreviewForm struct {
	Seed      string `json:"seed"`
	RulesJSON string `json:"rules_json"`
}

func TeamsPreview(r *web.Request) *web.Response {
	form, err := r.Bind[teamPreviewForm]()
	if err != nil {
		return jamRespondError(err)
	}
	var override *services.TeamRulesConfig
	if raw := strings.TrimSpace(form.RulesJSON); raw != "" {
		var cfg services.TeamRulesConfig
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			return web.Invalid("rules", "Takım kuralları geçerli JSON biçiminde olmalıdır.")
		}
		override = &cfg
	}
	if _, err := services.From(r).Jam.PreviewTeams(r, eventID(r), override, form.Seed, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Takım ön izlemesi oluşturuldu.")
}

func TeamsApply(r *web.Request) *web.Response {
	runID, err := r.PathInt("run")
	if err != nil || runID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.ApplyTeamRun(r, eventID(r), runID, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Takım dağılımı uygulandı.")
}

type teamMoveForm struct {
	UserID       int64  `json:"user_id"`
	TargetTeamID int64  `json:"target_team_id"`
	Reason       string `json:"reason"`
}

func TeamMoveMember(r *web.Request) *web.Response {
	form, err := r.Bind[teamMoveForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.MoveMember(r, eventID(r), form.UserID, form.TargetTeamID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Katılımcı başka takıma taşındı.")
}

type teamReasonUserForm struct {
	UserID int64  `json:"user_id"`
	Reason string `json:"reason"`
}

func TeamRemoveMember(r *web.Request) *web.Response {
	form, err := r.Bind[teamReasonUserForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.RemoveMemberFromTeam(r, eventID(r), form.UserID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Katılımcı takımdan çıkarıldı.")
}

func TeamAddMember(r *web.Request) *web.Response {
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[teamReasonUserForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.AddUnassignedMember(r, eventID(r), teamID, form.UserID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Katılımcı takıma eklendi.")
}

type teamMergeForm struct {
	SourceTeamID int64  `json:"source_team_id"`
	TargetTeamID int64  `json:"target_team_id"`
	Reason       string `json:"reason"`
}

func TeamsMerge(r *web.Request) *web.Response {
	form, err := r.Bind[teamMergeForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.MergeTeams(r, eventID(r), form.SourceTeamID, form.TargetTeamID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Takımlar birleştirildi.")
}

func TeamRemoveParticipant(r *web.Request) *web.Response {
	form, err := r.Bind[teamReasonUserForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.RemoveParticipantFromEvent(r, eventID(r), form.UserID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "takimlar", "Katılımcının etkinliğe katılımı sonlandırıldı.")
}

func ThemeIndex(r *web.Request) *web.Response {
	view, err := services.From(r).Jam.ThemeForOrganizer(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/Tema", inertia.Props{"page": view})
}

type themeForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	RevealAt    string `json:"reveal_at"`
}

func ThemeSave(r *web.Request) *web.Response {
	form, err := r.Bind[themeForm]()
	if err != nil {
		return jamRespondError(err)
	}
	revealAt, err := time.Parse(time.RFC3339, strings.TrimSpace(form.RevealAt))
	if err != nil {
		return web.Invalid("reveal_at", "Açıklama zamanını saat dilimiyle girin (ör. 2027-03-14T18:00:00+03:00).")
	}
	if err := services.From(r).Jam.SaveTheme(r, eventID(r), form.Title, form.Description, revealAt, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "tema", "Game Jam teması kaydedildi.")
}

type extendDeadlineForm struct {
	ExtendedUntil string `json:"extended_until"`
	Reason        string `json:"reason"`
}

func ExtendDeadline(r *web.Request) *web.Response {
	form, err := r.Bind[extendDeadlineForm]()
	if err != nil {
		return jamRespondError(err)
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(form.ExtendedUntil))
	if err != nil {
		return web.Invalid("extended_until", "Yeni teslim zamanını saat dilimiyle girin (ör. 2027-03-16T15:00:00+03:00).")
	}
	if err := services.From(r).Jam.ExtendDeadline(r, eventID(r), until, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "tema", "Teslim süresi uzatıldı.")
}

func JamMonitoring(r *web.Request) *web.Response {
	view, err := services.From(r).Jam.JamMonitoringOverview(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/JamIzleme", inertia.Props{"page": view})
}

type organizerJuryForm struct {
	Reason string `json:"reason"`
}

func JamSelectJury(r *web.Request) *web.Response {
	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	versionID, err := r.PathInt("version")
	if err != nil || versionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[organizerJuryForm]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.SelectJuryVersionByOrganizer(r, eventID(r), gameID, versionID, form.Reason, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "izleme", "Jüri sürümü organizatör tarafından güncellendi.")
}

func JamPublishGame(r *web.Request) *web.Response {
	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.PublishGame(r, eventID(r), gameID, services.Istekten(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "izleme", "Oyun yayınlandı.")
}
