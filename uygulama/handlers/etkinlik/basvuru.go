package etkinlik

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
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
	page, _ := strconv.Atoi(strings.TrimSpace(params.Get("sayfa")))
	sortBy := strings.TrimSpace(params.Get("sirala"))
	sortDir := strings.TrimSpace(params.Get("yon"))
	rosterView := params.Get("gorunum") == "kadro"

	filter := services.ApplicationFilter{
		Category: category,
		Status:   status,
		Class:    classYear,
		Decision: decision,
		MinScore: minScore,
		MaxScore: maxScore,
		Search:   strings.TrimSpace(params.Get("ara")),
		Sort:     sortBy,
		Dir:      sortDir,
		Page:     page,
	}
	desk, err := services.From(r).Degerlendirme.ApplicationDesk(r, eventID(r), filter)
	if err != nil {
		return respondError(err)
	}
	categories := make([]string, 0, len(desk.Quotas))
	for _, quota := range desk.Quotas {
		categories = append(categories, quota.Category)
	}
	slices.Sort(categories)

	var current *applicationFile
	if !filter.HasFilters() && !rosterView {
		for _, candidate := range desk.Queue {
			if candidate.CurrentOutcome != "" {
				continue
			}
			_, file, err := loadApplicationFile(r, candidate.ID)
			if err != nil {
				return respondError(err)
			}
			current = &file
			break
		}
	}

	applications := desk.Applications
	queue := desk.Queue
	pagination := desk.RosterPage
	if filter.HasFilters() {
		queue = make([]services.ApplicationQueueRow, 0)
		pagination = desk.ApplicationsPage
	} else if current == nil {
		applications = make([]services.RankedApplication, 0)
		queue = desk.RosterQueue
		pagination = desk.RosterPage
	}

	return eventPage("Etkinlik/Basvurular", inertia.Props{
		"event":            desk.Event,
		"applications":     applications,
		"categories":       categories,
		"isOrganizer":      desk.IsOrganizer,
		"categoryFilter":   category,
		"statusFilter":     status,
		"classFilter":      classYear,
		"decisionFilter":   decision,
		"minScoreFilter":   minScore,
		"maxScoreFilter":   maxScore,
		"searchFilter":     filter.Search,
		"quotas":           desk.Quotas,
		"selectedCategory": desk.SelectedCategory,
		"queue":            queue,
		"current":          current,
		"pagination":       pagination,
		"sort":             desk.Sort,
		"dir":              desk.Dir,
		"rosterView":       rosterView,
	})
}

type applicationFile struct {
	Application           services.ApplicationDetail     `json:"application"`
	CanDownloadTranscript bool                           `json:"canDownloadTranscript"`
	Evaluation            services.ApplicationEvaluation `json:"evaluation"`
}

func loadApplicationFile(r *web.Request, appID int64) (models.Event, applicationFile, error) {
	event, detail, canDownload, err := services.From(r).Basvuru.DetailForEvent(r, eventID(r), appID)
	if err != nil {
		return event, applicationFile{}, err
	}
	eval, err := services.From(r).Degerlendirme.ApplicationDetail(r, event, detail)
	return event, applicationFile{detail, canDownload, eval}, err
}

func ApplicationShow(r *web.Request) *web.Response {
	appID, err := r.PathInt("application")
	if err != nil || appID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	event, file, err := loadApplicationFile(r, appID)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return respondError(err)
	}
	desk, err := services.From(r).Degerlendirme.ApplicationDesk(r, event.ID, services.ApplicationFilter{Category: file.Application.Category})
	if err != nil {
		return respondError(err)
	}
	return eventPage("Etkinlik/BasvuruDetay", inertia.Props{
		"event":                 event,
		"application":           file.Application,
		"canDownloadTranscript": file.CanDownloadTranscript,
		"evaluation":            file.Evaluation,
		"queue":                 desk.Queue,
		"quotas":                desk.Quotas,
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
