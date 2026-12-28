package etkinlik

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func LogisticsIndex(r *web.Request) *web.Response {
	page, err := (services.Lojistik{}).Page(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Lojistik", inertia.Props{"page": page})
}

func LogisticsMealSave(r *web.Request) *web.Response {
	return saveLogisticsForm(r, (services.Lojistik{}).SaveMeal, "Yemek kaydedildi.")
}

func LogisticsWorkspaceSave(r *web.Request) *web.Response {
	return saveLogisticsForm(r, (services.Lojistik{}).SaveWorkspace, "Alan kaydedildi.")
}

func LogisticsAllocationSave(r *web.Request) *web.Response {
	return saveLogisticsForm(r, (services.Lojistik{}).SaveAllocation, "Tahsis kaydedildi.")
}

func LogisticsMealDestroy(r *web.Request) *web.Response {
	return deleteLogisticsRecord(r, (services.Lojistik{}).DeleteMeal, "Yemek silindi.")
}

func LogisticsWorkspaceDestroy(r *web.Request) *web.Response {
	return deleteLogisticsRecord(r, (services.Lojistik{}).DeleteWorkspace, "Alan silindi.")
}

func LogisticsAllocationDestroy(r *web.Request) *web.Response {
	return deleteLogisticsRecord(r, (services.Lojistik{}).DeleteAllocation, "Tahsis silindi.")
}

func saveLogisticsForm[T any](r *web.Request, save func(context.Context, int64, int64, T) error, message string) *web.Response {
	var id int64
	if r.Method != http.MethodPost {
		var ok bool
		if id, ok = pathID(r, "record"); !ok {
			return web.Abort(http.StatusNotFound)
		}
	}
	form, err := r.Bind[T]()
	if err != nil {
		return payoutError(err)
	}
	if err := save(r, eventID(r), id, form); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "lojistik", message)
}

func deleteLogisticsRecord(r *web.Request, remove func(context.Context, int64, int64) error, message string) *web.Response {
	id, ok := pathID(r, "record")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if err := remove(r, eventID(r), id); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "lojistik", message)
}
