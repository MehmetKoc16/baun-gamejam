package etkinlik

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func InventoryIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Envanter.Page(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Envanter", inertia.Props{"page": page})
}

func formQuantity(raw string) (int, bool) {
	q, err := strconv.Atoi(strings.TrimSpace(raw))
	return q, err == nil
}

type inventoryItemForm struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
	Quantity string `json:"quantity"`
}

func InventoryItemStore(r *web.Request) *web.Response {
	form, err := r.Bind[inventoryItemForm]()
	if err != nil {
		return payoutError(err)
	}
	quantity := 0
	if strings.TrimSpace(form.Quantity) != "" {
		var ok bool
		if quantity, ok = formQuantity(form.Quantity); !ok {
			return web.Invalid("quantity", "Başlangıç stokunu tam sayı olarak girin.")
		}
	}
	if _, err := services.From(r).Envanter.CreateItem(r, eventID(r), form.Name, form.Category, form.Unit, quantity, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "envanter", "Envanter kalemi eklendi.")
}

type inventoryMovementForm struct {
	Kind     string `json:"kind"`
	Quantity string `json:"quantity"`
	Reason   string `json:"reason"`
}

func InventoryMovementStore(r *web.Request) *web.Response {
	id, ok := pathID(r, "item")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[inventoryMovementForm]()
	if err != nil {
		return payoutError(err)
	}
	quantity, ok := formQuantity(form.Quantity)
	if !ok {
		return web.Invalid("quantity", "Miktarı tam sayı olarak girin.")
	}
	if err := services.From(r).Envanter.AddMovement(r, eventID(r), id, form.Kind, quantity, form.Reason, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "envanter", "Stok hareketi kaydedildi.")
}

type inventoryAssignForm struct {
	Quantity string `json:"quantity"`
	UserID   string `json:"user_id"`
	TeamID   string `json:"team_id"`
	Note     string `json:"note"`
}

func InventoryAssignmentStore(r *web.Request) *web.Response {
	id, ok := pathID(r, "item")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[inventoryAssignForm]()
	if err != nil {
		return payoutError(err)
	}
	quantity, ok := formQuantity(form.Quantity)
	if !ok {
		return web.Invalid("quantity", "Miktarı tam sayı olarak girin.")
	}
	userID, err := optionalID(form.UserID)
	if err != nil {
		return web.Invalid("assignee", "Geçersiz kişi seçimi.")
	}
	teamID, err := optionalID(form.TeamID)
	if err != nil {
		return web.Invalid("assignee", "Geçersiz takım seçimi.")
	}
	if _, err := services.From(r).Envanter.Assign(r, eventID(r), id, services.InventoryAssignInput{
		Quantity: quantity, UserID: userID, TeamID: teamID, Note: form.Note,
	}, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "envanter", "Zimmet kaydedildi.")
}

func InventoryReturnStore(r *web.Request) *web.Response {
	id, ok := pathID(r, "assignment")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[struct {
		ReturnNote string `json:"return_note"`
	}]()
	if err != nil {
		return payoutError(err)
	}
	if err := services.From(r).Envanter.Return(r, eventID(r), id, form.ReturnNote, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "envanter", "İade kaydedildi.")
}
