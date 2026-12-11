package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/etkinlik"
	"app/handlers/kimlik"
	"app/handlers/welcome"
	"app/handlers/yonetim"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/etkinlikler", etkinlik.PublicIndex)
	route.Get("/etkinlikler/{slug}", etkinlik.PublicShow)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/giris", kimlik.LoginPage).Name("login")
		route.Post("/giris", kimlik.Login)
	})
	route.Get("/aktivasyon", kimlik.ActivationPage)
	route.Post("/aktivasyon", kimlik.Activate).Middleware(middleware.ThrottlePerMinute(20))
	route.Get("/parolami-unuttum", kimlik.RequestResetPage)
	route.Post("/parolami-unuttum", kimlik.RequestReset).Middleware(middleware.ThrottlePerMinute(10))
	route.Get("/parola-sifirla", kimlik.ResetPage)
	route.Post("/parola-sifirla", kimlik.Reset).Middleware(middleware.ThrottlePerMinute(20))

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/cikis", kimlik.Logout)
		route.Get("/parola-degistir", kimlik.PasswordPage)
		route.Post("/parola-degistir", kimlik.ChangePassword)
		route.Get("/oturumlar", kimlik.Sessions).Name("dashboard")
		route.Post("/oturumlar/digerlerini-kapat", kimlik.CloseOthers)
		route.Delete("/oturumlar/{session}", kimlik.CloseOne)
		route.Prefix("/yonetim/etkinlikler").Group(func(route *routing.Router) {
			route.Get("/", etkinlik.Index)
			route.Middleware(yonetim.RequireAdmin{}).Group(func(route *routing.Router) {
				route.Get("/yeni", etkinlik.Create)
				route.Post("/", etkinlik.Store)
			})
			route.Prefix("/{event}").Middleware(etkinlik.RequireOrganizer{}).Group(func(route *routing.Router) {
				route.Get("/", etkinlik.Edit)
				route.Put("/", etkinlik.Update)
				route.Post("/durum", etkinlik.StoreStatus)
				route.Get("/kopyala", etkinlik.CreateCopy)
				route.Post("/kopyala", etkinlik.StoreCopy)
				route.Post("/uyeler", etkinlik.StoreMembership)
				route.Delete("/uyeler/{membership}", etkinlik.DestroyMembership)
				route.Post("/ayarlar", etkinlik.StoreSetting)
				route.Post("/kontenjanlar", etkinlik.StoreQuota)
			})
		})
		route.Prefix("/yonetim").Middleware(yonetim.RequireAdmin{}).Group(func(route *routing.Router) {
			route.Get("/kullanicilar", yonetim.Accounts)
			route.Post("/kullanicilar", yonetim.CreateAccount)
			route.Post("/kullanicilar/{user}/pasiflestir", yonetim.Deactivate)
			route.Get("/denetim", yonetim.Audit)
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
