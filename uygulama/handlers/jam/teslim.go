package jam

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/handlers/oyunalani"
	"app/models"
	"app/services"
)

type teamTaskCreateForm struct {
	Title          string `json:"title"`
	Body           string `json:"body"`
	AssigneeUserID string `json:"assignee_user_id"`
	DueAt          string `json:"due_at"`
}

type teamTaskUpdateForm struct {
	Status         string `json:"status"`
	AssigneeUserID string `json:"assignee_user_id"`
	UpdateAssignee bool   `json:"update_assignee"`
}

type devlogForm struct {
	Body string `json:"body"`
}

type supportCreateForm struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type gameDraftForm struct {
	Title            string `json:"title"`
	Description      string `json:"description"`
	Genre            string `json:"genre"`
	Engine           string `json:"engine"`
	Technologies     string `json:"technologies"`
	RepositoryURL    string `json:"repository_url"`
	DownloadURL      string `json:"download_url"`
	VideoURL         string `json:"video_url"`
	PlayInstructions string `json:"play_instructions"`
	CreditsJSON      string `json:"credits_json"`
}

type gameAssetUploadForm struct {
	AssetType string      `json:"asset_type"`
	File      *web.Upload `json:"file"`
}

func teamURL(slug string, teamID int64) string {
	return "/etkinlikler/" + slug + "/takim/" + strconv.FormatInt(teamID, 10)
}

func teamGameURL(slug string, teamID int64) string {
	return teamURL(slug, teamID) + "/oyun"
}

func parseOptionalUserID(raw string) (*int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "0" {
		return nil, nil
	}
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return nil, &services.EventInputError{Field: "assignee_user_id", Message: "Geçersiz üye seçimi."}
	}
	return &id, nil
}

func TaskStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[teamTaskCreateForm]()
	if err != nil {
		return respondError(err)
	}
	assignee, err := parseOptionalUserID(form.AssigneeUserID)
	if err != nil {
		return respondError(err)
	}
	var dueAt *time.Time
	if rawDue := strings.TrimSpace(form.DueAt); rawDue != "" {
		parsed, err := time.Parse(time.RFC3339, rawDue)
		if err != nil {
			return web.Invalid("due_at", "Bitiş zamanını geçerli biçimde girin.")
		}
		dueAt = &parsed
	}
	if _, err := services.From(r).Jam.CreateTeamTask(r, slug, teamID, form.Title, form.Body, assignee, dueAt, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Görev eklendi.")
	return web.Redirect(teamURL(slug, teamID))
}

func TaskUpdate(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	taskID, err := r.PathInt("task")
	if err != nil || taskID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[teamTaskUpdateForm]()
	if err != nil {
		return respondError(err)
	}
	assignee, err := parseOptionalUserID(form.AssigneeUserID)
	if err != nil {
		return respondError(err)
	}
	updateAssignee := form.UpdateAssignee || strings.TrimSpace(form.AssigneeUserID) != ""
	if err := services.From(r).Jam.UpdateTeamTask(r, slug, teamID, taskID, form.Status, assignee, updateAssignee, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Görev güncellendi.")
	return web.Redirect(teamURL(slug, teamID))
}

func DevlogStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[devlogForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Jam.CreateDevlog(r, slug, teamID, form.Body, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Devlog girişi kaydedildi.")
	return web.Redirect(teamURL(slug, teamID))
}

func SupportStore(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[supportCreateForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Jam.CreateSupportRequest(r, slug, teamID, form.Title, form.Body, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Destek talebiniz eğitmenlere iletildi.")
	return web.Redirect(teamURL(slug, teamID))
}

func SupportIndex(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	view, err := services.From(r).Jam.SupportQueue(r, slug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Kamp/Destek", inertia.Props{
		"queue": view,
	}).WithHeader("Cache-Control", "no-store")
}

func SupportAssign(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	reqID, err := r.PathInt("support")
	if err != nil || reqID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.AssignSupportRequest(r, slug, reqID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Destek talebini üstlendiniz.")
	return web.Redirect("/etkinlikler/" + slug + "/destek")
}

func SupportResolve(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	reqID, err := r.PathInt("support")
	if err != nil || reqID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.ResolveSupportRequest(r, slug, reqID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Destek talebi çözüldü olarak işaretlendi.")
	return web.Redirect("/etkinlikler/" + slug + "/destek")
}

func attachHTML5URLs(r *web.Request, view *services.TeamGameView) {
	isGamePublished := view.GameStatus == models.GameStatusPublished
	if view.Draft != nil && view.Draft.HasHTML5 {
		view.Draft.HTML5PlayURL = oyunalani.BuildPlayURL(r, view.Draft.HTML5BundleKey, false)
	}
	for i := range view.Versions {
		if view.Versions[i].HasHTML5 {
			isPublic := isGamePublished && view.Versions[i].IsJurySubmission
			view.Versions[i].HTML5PlayURL = oyunalani.BuildPlayURL(r, view.Versions[i].HTML5BundleKey, isPublic)
		}
	}
}

func GameShowOwn(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	view, err := services.From(r).Jam.TeamGameWorkspace(r, slug, 0)
	if err != nil {
		return respondError(err)
	}
	return renderTeamGame(r, slug, view)
}

func GameShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Jam.TeamGameWorkspace(r, slug, teamID)
	if err != nil {
		return respondError(err)
	}
	return renderTeamGame(r, slug, view)
}

func renderTeamGame(r *web.Request, slug string, view services.TeamGameView) *web.Response {
	feedback, err := services.From(r).Jam.TeamJuryFeedback(r, slug, view.TeamID)
	if err != nil {
		return respondError(err)
	}
	attachHTML5URLs(r, &view)
	return inertia.Render("Jam/Oyun", inertia.Props{
		"page":          view,
		"jury_feedback": feedback,
	}).WithHeader("Cache-Control", "no-store")
}

func GameSaveDraft(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[gameDraftForm]()
	if err != nil {
		return respondError(err)
	}

	var techs []string
	for part := range strings.SplitSeq(form.Technologies, ",") {
		if s := strings.TrimSpace(part); s != "" {
			techs = append(techs, s)
		}
	}

	var credits []services.GameCreditItem
	if raw := strings.TrimSpace(form.CreditsJSON); raw != "" {
		if err := json.Unmarshal([]byte(raw), &credits); err != nil {
			return web.Invalid("credits", "Üye görevleri okunamadı.")
		}
	}

	input := services.GameDraftInput{
		Title:            form.Title,
		Description:      form.Description,
		Genre:            form.Genre,
		Engine:           form.Engine,
		Technologies:     techs,
		RepositoryURL:    form.RepositoryURL,
		DownloadURL:      form.DownloadURL,
		VideoURL:         form.VideoURL,
		PlayInstructions: form.PlayInstructions,
		Credits:          credits,
	}
	if _, err := services.From(r).Jam.SaveGameDraft(r, slug, teamID, input, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Oyun taslağı kaydedildi.")
	return web.Redirect(teamGameURL(slug, teamID))
}

func GameUploadAsset(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[gameAssetUploadForm]()
	if err != nil {
		return respondError(err)
	}
	if _, err := services.From(r).Jam.UploadGameAsset(r, slug, teamID, form.AssetType, form.File, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Dosya yüklendi.")
	return web.Redirect(teamGameURL(slug, teamID))
}

func GameDeleteAsset(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	assetID, err := r.PathInt("asset")
	if err != nil || assetID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.DeleteGameAsset(r, slug, teamID, assetID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Dosya kaldırıldı.")
	return web.Redirect(teamGameURL(slug, teamID))
}

func serveGameAssetResponse(r *web.Request, storageKey, mimeType, filename, assetType string, isPublic bool) *web.Response {
	data, err := storage.From(r).Get(r, storageKey)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	res := (&web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {mimeType}},
		Body:   data,
	}).WithHeader("X-Content-Type-Options", "nosniff")

	if assetType == models.GameAssetCover || assetType == models.GameAssetScreenshot {
		if isPublic {
			res = res.WithHeader("Cache-Control", "public, max-age=300")
		} else {
			res = res.WithHeader("Cache-Control", "private, no-store")
		}
		return res
	}
	if filename == "" {
		filename = assetType + ".zip"
	}
	return res.
		WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename)).
		WithHeader("Cache-Control", "private, no-store")
}

func GameDownloadAsset(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	assetID, err := r.PathInt("asset")
	if err != nil || assetID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, mimeType, filename, assetType, err := services.From(r).Jam.TeamGameAssetFile(r, slug, teamID, assetID)
	if err != nil {
		return respondError(err)
	}
	return serveGameAssetResponse(r, key, mimeType, filename, assetType, false)
}

func GameSubmit(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	sub, err := services.From(r).Jam.SubmitGameVersion(r, slug, teamID, services.Istekten(r))
	if err != nil {
		return respondError(err)
	}
	notice := fmt.Sprintf("v%d teslim edildi ve jüri sürümü oldu.", sub.VersionNo)
	if sub.JuryVersionNo != sub.VersionNo {
		notice = fmt.Sprintf("v%d teslim edildi. Jüri hâlâ v%d sürümünü görecek; yenisini göstermek için teslim geçmişinden seçin.",
			sub.VersionNo, sub.JuryVersionNo)
	}
	inertia.Flash(r, "notice", notice)
	return web.Redirect(teamGameURL(slug, teamID))
}

func GameSelectJury(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	teamID, err := r.PathInt("team")
	if err != nil || teamID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	versionID, err := r.PathInt("version")
	if err != nil || versionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.SelectJuryVersionByTeam(r, slug, teamID, versionID, services.Istekten(r)); err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Jüri sürümü kesinleştirildi.")
	return web.Redirect(teamGameURL(slug, teamID))
}

func PublicGameShow(r *web.Request) *web.Response {
	eventSlug := r.PathValue("slug")
	gameSlug := r.PathValue("game")
	view, err := services.From(r).Jam.PublicGamePage(r, eventSlug, gameSlug)
	if err != nil {
		return respondError(err)
	}
	if view.Version.HasHTML5 {
		view.Version.HTML5PlayURL = oyunalani.BuildPlayURL(r, view.Version.HTML5BundleKey, true)
	}
	vote, err := services.From(r).Jam.PublicVoteAccess(r, eventSlug, gameSlug)
	if err != nil {
		return respondError(err)
	}
	return inertia.Render("Oyun/Sayfa", inertia.Props{
		"game": view,
		"vote": vote,
	}).WithHeader("Cache-Control", "no-store")
}

func PublicGameAsset(r *web.Request) *web.Response {
	eventSlug := r.PathValue("slug")
	gameSlug := r.PathValue("game")
	assetID, err := r.PathInt("asset")
	if err != nil || assetID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, mimeType, filename, assetType, err := services.From(r).Jam.PublicGameAssetFile(r, eventSlug, gameSlug, assetID)
	if err != nil {
		return respondError(err)
	}
	return serveGameAssetResponse(r, key, mimeType, filename, assetType, true)
}
