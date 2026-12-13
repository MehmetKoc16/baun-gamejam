package etkinlik

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func OrganizerTasksIndex(r *web.Request) *web.Response {
	page, err := services.From(r).Gorev.Page(r, eventID(r))
	if err != nil {
		return payoutError(err)
	}
	return eventPage("Etkinlik/Gorevler", inertia.Props{"page": page})
}

type organizerTaskForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AssigneeID  string `json:"assignee_id"`
	DueAt       string `json:"due_at"`
	Status      string `json:"status"`
}

func (f organizerTaskForm) input() (services.OrganizerTaskInput, *web.Response) {
	in := services.OrganizerTaskInput{Title: f.Title, Description: f.Description, Status: f.Status}
	id, err := optionalID(f.AssigneeID)
	if err != nil {
		return in, web.Invalid("assignee_id", "Geçersiz organizatör seçimi.")
	}
	in.AssigneeID = id
	if raw := strings.TrimSpace(f.DueAt); raw != "" {
		due, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return in, web.Invalid("due_at", "Son tarihi saat dilimiyle girin (ör. 2027-03-08T10:00:00+03:00).")
		}
		in.DueAt = &due
	}
	return in, nil
}

func OrganizerTaskStore(r *web.Request) *web.Response {
	form, err := r.Bind[organizerTaskForm]()
	if err != nil {
		return payoutError(err)
	}
	in, invalid := form.input()
	if invalid != nil {
		return invalid
	}
	if _, err := services.From(r).Gorev.Create(r, eventID(r), in, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "gorevler", "Görev oluşturuldu.")
}

func OrganizerTaskUpdate(r *web.Request) *web.Response {
	id, ok := pathID(r, "task")
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[organizerTaskForm]()
	if err != nil {
		return payoutError(err)
	}
	in, invalid := form.input()
	if invalid != nil {
		return invalid
	}
	if err := services.From(r).Gorev.Update(r, eventID(r), id, in, services.Istekten(r)); err != nil {
		return payoutError(err)
	}
	return payoutSaved(r, "gorevler", "Görev güncellendi.")
}
