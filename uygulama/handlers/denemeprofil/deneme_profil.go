package denemeprofil

import (
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]int64{"id": models.CurrentUser(r).ID})
}
