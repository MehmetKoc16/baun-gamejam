package denemesayfa

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	basvuruSayisi, err := db.Table("deneme_basvurular").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("deneme/Sayfa", inertia.Props{
		"baslik":        "Game Jam Başvuruları",
		"basvuruSayisi": basvuruSayisi,
	})
}
