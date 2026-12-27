package etkinlik

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/services"
)

type publishCriteriaRequest struct {
	Criteria     []services.CriterionInput `json:"criteria"`
	CriteriaJSON string                    `json:"criteria_json"`
}

type storeScoresRequest struct {
	OrganizerUserID int64                 `json:"organizer_user_id"`
	CriterionID     int64                 `json:"criterion_id"`
	Score           string                `json:"score"`
	Scores          []services.ScoreInput `json:"scores"`
	ScoresJSON      string                `json:"scores_json"`
}

type updateScoreRequest struct {
	Score string `json:"score"`
}

type storeNoteRequest struct {
	Body string `json:"body"`
}

type storeDecisionRequest struct {
	Outcome          string `json:"outcome"`
	Reason           string `json:"reason"`
	WaitlistPosition string `json:"waitlist_position"`
}

func CriteriaIndex(r *web.Request) *web.Response {
	event, groups, activeVer, err := services.From(r).Degerlendirme.CriteriaVersions(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Kriterler", inertia.Props{
		"event":        event,
		"versions":     groups,
		"activeRubric": activeVer,
	})
}

func CriteriaPublish(r *web.Request) *web.Response {
	req, err := r.Bind[publishCriteriaRequest]()
	if err != nil {
		return respondError(err)
	}
	items := req.Criteria
	if strings.TrimSpace(req.CriteriaJSON) != "" {
		if err := json.Unmarshal([]byte(req.CriteriaJSON), &items); err != nil {
			return web.Invalid("criteria", "Kriter listesi geçerli bir JSON dizisi olmalıdır.")
		}
	}
	id := eventID(r)
	ver, err := services.From(r).Degerlendirme.PublishCriteria(r, id, items)
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Değerlendirme kriterleri v"+strconv.Itoa(ver)+" olarak yayınlandı.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/kriterler")
}

func StoreScores(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	req, err := r.Bind[storeScoresRequest]()
	if err != nil {
		return respondError(err)
	}
	// İstemci başka bir organizatörün kimliğini gönderirse IDOR girişimi olarak reddedilir.
	if req.OrganizerUserID > 0 && req.OrganizerUserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	items := req.Scores
	if strings.TrimSpace(req.ScoresJSON) != "" {
		if err := json.Unmarshal([]byte(req.ScoresJSON), &items); err != nil {
			return web.Invalid("scores", "Puan listesi geçerli bir JSON dizisi olmalıdır.")
		}
	}
	if len(items) == 0 && req.CriterionID > 0 {
		items = []services.ScoreInput{{CriterionID: req.CriterionID, Score: req.Score}}
	}
	id := eventID(r)
	if err := services.From(r).Degerlendirme.SaveScores(r, id, appID, items); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Puanlarınız kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/basvurular/" + strconv.FormatInt(appID, 10))
}

func UpdateScore(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	scoreID, err := r.PathInt("score")
	if err != nil || scoreID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	req, err := r.Bind[updateScoreRequest]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Degerlendirme.UpdateOwnScore(r, id, appID, scoreID, req.Score); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Puan güncellendi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/basvurular/" + strconv.FormatInt(appID, 10))
}

func StoreNote(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	req, err := r.Bind[storeNoteRequest]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	if err := services.From(r).Degerlendirme.AddNote(r, id, appID, req.Body); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Özel not kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/basvurular/" + strconv.FormatInt(appID, 10))
}

func RefreshGitHub(r *web.Request) *web.Response {
	id := eventID(r)
	if err := auth.Authorize(r, models.EventOrganizerOnly(id)); err != nil {
		return respondError(err)
	}
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	exists, err := db.Table("applications").Where("id", "=", appID).Where("event_id", "=", id).Exists(r)
	if err != nil {
		return respondError(err)
	}
	if !exists {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := queue.Dispatch(r, jobs.RefreshGitHubProfile{EventID: id, ApplicationID: appID}); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "GitHub profil bilgisi yenilenmek üzere sıraya alındı.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/basvurular/" + strconv.FormatInt(appID, 10))
}

func StoreDecision(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	req, err := r.Bind[storeDecisionRequest]()
	if err != nil {
		return respondError(err)
	}
	var waitPos *int
	if trimmed := strings.TrimSpace(req.WaitlistPosition); trimmed != "" {
		v, convErr := strconv.Atoi(trimmed)
		if convErr != nil || v <= 0 {
			return web.Invalid("waitlist_position", "Yedek sırası pozitif bir tam sayı olmalıdır.")
		}
		waitPos = &v
	}
	id := eventID(r)
	if err := services.From(r).Degerlendirme.DecideManual(r, id, appID, req.Outcome, req.Reason, waitPos); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abort(http.StatusNotFound)
		}
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Seçim kararı kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/basvurular/" + strconv.FormatInt(appID, 10))
}

func ReviewApplication(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	input, err := r.Bind[services.ApplicationReview]()
	if err != nil {
		return respondError(err)
	}
	id := eventID(r)
	result, err := services.From(r).Degerlendirme.ReviewApplication(r, id, appID, input)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", result.Notice)
	base := management + "/" + strconv.FormatInt(id, 10) + "/basvurular"
	if result.NextID > 0 {
		return web.Redirect(base + "/" + strconv.FormatInt(result.NextID, 10))
	}
	return web.Redirect(base + "?kategori=" + url.QueryEscape(result.Category) + "&gorunum=kadro")
}

func SelectionIndex(r *web.Request) *web.Response {
	proposal, err := services.From(r).Degerlendirme.ProposeSelection(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Secim", inertia.Props{
		"proposal": proposal,
	})
}

func SelectionApprove(r *web.Request) *web.Response {
	id := eventID(r)
	count, err := services.From(r).Degerlendirme.ApplyProposal(r, id)
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", strconv.Itoa(count)+" başvuru için otomatik seçim kararları kaydedildi.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/secim")
}

func ApplicationsExport(r *web.Request) *web.Response {
	filename, content, err := services.From(r).Degerlendirme.ExportCSV(r, eventID(r), services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	return web.Attachment(filename, strings.NewReader(content)).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}
