package etkinlik

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func JuryCriteriaIndex(r *web.Request) *web.Response {
	event, version, criteria, err := services.From(r).Jam.JuryCriteria(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/JuriKriterleri", inertia.Props{"event": event, "active_version": version, "criteria": criteria})
}

func JuryCriteriaPublish(r *web.Request) *web.Response {
	form, err := r.Bind[struct {
		Criteria []services.JuryCriterionInput `json:"criteria"`
		JSON     string                        `json:"criteria_json"`
	}]()
	if err != nil {
		return jamRespondError(err)
	}
	if form.JSON != "" && json.Unmarshal([]byte(form.JSON), &form.Criteria) != nil {
		return web.Invalid("criteria", "Kriter listesi geçerli bir JSON dizisi olmalıdır.")
	}
	if err := services.From(r).Jam.PublishJuryCriteria(r, eventID(r), form.Criteria); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "juri-kriterleri", "Yeni jüri kriter sürümü yayımlandı.")
}

func JuryAssignmentsIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Jam.JuryAssignmentOverview(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/JuriAtama", inertia.Props{"page": page})
}

func JuryAssignmentsStore(r *web.Request) *web.Response {
	form, err := r.Bind[services.JuryAssignmentInput]()
	if err != nil {
		return jamRespondError(err)
	}
	if err := services.From(r).Jam.AssignJuries(r, eventID(r), form); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "juri-atamalari", "Jüri atamaları kaydedildi.")
}

func JuryAssignmentsDestroy(r *web.Request) *web.Response {
	id, err := r.PathInt("assignment")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := services.From(r).Jam.RevokeJuryAssignment(r, eventID(r), id); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "juri-atamalari", "Jüri ataması geri alındı.")
}

func JuryRemindersStore(r *web.Request) *web.Response {
	count, err := services.From(r).Jam.QueueJuryReminders(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "juri-atamalari", fmt.Sprintf("%d jüri hatırlatması kuyruğa alındı.", count))
}

func JamResultsIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Jam.ResultOverview(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	canManage, err := services.From(r).Jam.CanManageJamResults(r, eventID(r))
	if err != nil {
		return jamRespondError(err)
	}
	return eventPage("Etkinlik/Sonuclar", inertia.Props{"page": page, "can_manage": canManage})
}

func JamResultsStore(r *web.Request) *web.Response {
	if err := services.From(r).Jam.CalculateResults(r, eventID(r)); err != nil {
		return jamRespondError(err)
	}
	return jamSaved(r, "sonuclar", "Sonuçlar ve ödüller hesaplandı.")
}
