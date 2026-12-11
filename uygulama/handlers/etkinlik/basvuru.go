package etkinlik

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/services"
)

type publishFormRequest struct {
	Fields     []services.FormFieldInput `json:"fields"`
	FieldsJSON string                    `json:"fields_json"`
}

func FormIndex(r *web.Request) *web.Response {
	event, versions, err := services.From(r).Basvuru.FormVersions(r, eventID(r))
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/BasvuruFormu", inertia.Props{
		"event":    event,
		"versions": versions,
	})
}

func FormPublish(r *web.Request) *web.Response {
	req, err := r.Bind[publishFormRequest]()
	if err != nil {
		return respondError(err)
	}
	fields := req.Fields
	if strings.TrimSpace(req.FieldsJSON) != "" {
		if err := json.Unmarshal([]byte(req.FieldsJSON), &fields); err != nil {
			return web.Invalid("fields", "Form alanları geçerli bir JSON dizisi olmalıdır.")
		}
	}
	id := eventID(r)
	versionNo, err := services.From(r).Basvuru.PublishFormVersion(r, id, fields)
	if err != nil {
		return respondError(err)
	}
	inertia.Flash(r, "notice", "Başvuru formu v"+strconv.Itoa(versionNo)+" olarak yayınlandı.")
	return web.Redirect(management + "/" + strconv.FormatInt(id, 10) + "/form")
}

func Applications(r *web.Request) *web.Response {
	params := r.URL.Query()
	category := strings.TrimSpace(params.Get("kategori"))
	status := strings.TrimSpace(params.Get("durum"))
	decision := strings.TrimSpace(params.Get("karar"))
	minScore := strings.TrimSpace(params.Get("min_puan"))
	maxScore := strings.TrimSpace(params.Get("max_puan"))
	classYear, _ := strconv.Atoi(strings.TrimSpace(params.Get("sinif")))
	if classYear < 0 {
		classYear = 0
	}

	filter := services.ApplicationFilter{
		Category: category,
		Status:   status,
		Class:    classYear,
		Decision: decision,
		MinScore: minScore,
		MaxScore: maxScore,
	}
	event, rows, categories, isOrg, err := services.From(r).Degerlendirme.ListApplications(r, eventID(r), filter)
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/Basvurular", inertia.Props{
		"event":          event,
		"applications":   rows,
		"categories":     categories,
		"isOrganizer":    isOrg,
		"categoryFilter": category,
		"statusFilter":   status,
		"classFilter":    classYear,
		"decisionFilter": decision,
		"minScoreFilter": minScore,
		"maxScoreFilter": maxScore,
	})
}

func ApplicationShow(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	event, detail, canDownload, err := services.From(r).Basvuru.DetailForEvent(r, eventID(r), appID)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return respondError(err)
	}
	eval, err := services.From(r).Degerlendirme.ApplicationDetail(r, event, detail)
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/BasvuruDetay", inertia.Props{
		"event":                 event,
		"application":           detail,
		"canDownloadTranscript": canDownload,
		"evaluation":            eval,
	})
}

func ApplicationTranscript(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	key, err := services.From(r).Basvuru.ResolveTranscriptForDownload(r, eventID(r), appID)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return respondError(err)
	}
	return web.DiskDownload(storage.From(r), key, "transkript.pdf").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "no-store")
}
