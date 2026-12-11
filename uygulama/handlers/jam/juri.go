package jam

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/oyunalani"
	"app/models"
	"app/services"
)

func JuryGamesIndex(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	name, games, err := services.From(r).Jam.MyJuryGames(r, slug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Juri/Oyunlarim", inertia.Props{"slug": slug, "event_name": name, "games": games}).
		WithHeader("Cache-Control", "no-store")
}

func JuryReviewShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	review, err := services.From(r).Jam.JuryReview(r, slug, gameID)
	if err != nil {
		return respondError(err)
	}
	if review.Version.HasHTML5 {
		review.Version.HTML5PlayURL = oyunalani.BuildPlayURL(r, review.Version.HTML5BundleKey, false)
	}
	return inertia.Render("Juri/Degerlendir", inertia.Props{"slug": slug, "review": review}).
		WithHeader("Cache-Control", "no-store")
}

func JuryReviewStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[struct {
		Scores      []services.JuryScoreInput `json:"scores"`
		JSON        string                    `json:"scores_json"`
		Approve     bool                      `json:"approve"`
		JudgeUserID int64                     `json:"judge_user_id"`
		ID          int64                     `json:"id"`
		ScoreID     int64                     `json:"score_id"`
		Score       string                    `json:"score"`
		Feedback    string                    `json:"feedback"`
	}]()
	if err != nil {
		return respondError(err)
	}
	if form.JudgeUserID != 0 && form.JudgeUserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	if form.ID != 0 {
		if form.ScoreID != 0 && form.ScoreID != form.ID {
			return web.Abort(http.StatusNotFound)
		}
		form.ScoreID = form.ID
	}
	if form.JSON != "" && json.Unmarshal([]byte(form.JSON), &form.Scores) != nil {
		return web.Invalid("scores", "Puan listesi geçerli bir JSON dizisi olmalıdır.")
	}
	scorePath := r.PathValue("score")
	if scorePath != "" {
		id, err := r.PathInt("score")
		if err != nil || id <= 0 || (form.ScoreID != 0 && form.ScoreID != id) {
			return web.Abort(http.StatusNotFound)
		}
		form.ScoreID = id
	}
	if form.ScoreID != 0 {
		if len(form.Scores) != 0 {
			return web.Abort(http.StatusNotFound)
		}
		form.Scores = []services.JuryScoreInput{{ID: form.ScoreID, Score: form.Score, Feedback: form.Feedback}}
	}
	if err := services.From(r).Jam.SaveJuryReview(r, slug, gameID, form.Scores, form.Approve); err != nil {
		return respondError(err)
	}
	message := "Değerlendirme taslağı kaydedildi."
	if form.Approve {
		message = "Değerlendirme onaylandı."
	}
	inertia.Flash(r, "notice", message)
	return web.Redirect(fmt.Sprintf("/etkinlikler/%s/juri/oyunlar/%d", slug, gameID))
}

func JuryReviewAsset(r *web.Request) *web.Response {
	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	assetID, err := r.PathInt("asset")
	if err != nil || assetID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, mime, filename, kind, err := services.From(r).Jam.JuryGameAsset(r, r.PathValue("slug"), gameID, assetID)
	if err != nil {
		return respondError(err)
	}
	return serveGameAssetResponse(r, key, mime, filename, kind, false)
}

func PublicResultsShow(r *web.Request) *web.Response {
	page, err := services.From(r).Jam.PublicResults(r, r.PathValue("slug"))
	if err != nil {
		return respondError(err).WithHeader("Cache-Control", "no-store")
	}
	return inertia.Render("Sonuclar/Sayfa", inertia.Props{"page": page}).WithHeader("Cache-Control", "no-store")
}

func PublicVoteStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	game := r.PathValue("game")
	if err := services.From(r).Jam.CastPublicVote(r, slug, game); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Halk oyu kaydedildi.")
	return web.Redirect(fmt.Sprintf("/etkinlikler/%s/oyunlar/%s", slug, game))
}
