package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/denemebasvuru"
	"app/handlers/denemedigeroturumlar"
	"app/handlers/denemeoturum"
	"app/handlers/denemeprofil"
	"app/handlers/denemesayfa"
	"app/handlers/denemetranskript"
)

func denemeWeb(route *routing.Router) {
	deneme := route.Prefix("/deneme")
	deneme.Post("/giris", denemeoturum.Store).Middleware(middleware.ThrottlePerMinute(5))
	deneme.Get("/sayfa", denemesayfa.Show)
	deneme.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/cikis", denemeoturum.Destroy)
		route.Post("/diger-oturumlari-kapat", denemedigeroturumlar.Destroy)
		route.Get("/profil", denemeprofil.Show)
		route.Post("/transkript", denemetranskript.Store)
		route.Post("/basvuru", denemebasvuru.Store)
	})
}
