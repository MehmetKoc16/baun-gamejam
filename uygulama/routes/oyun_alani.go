package routes

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/oyunalani"
)

// GameSandbox HTML5 oyunlarını oturum/CSRF middleware'i olmadan (Set-Cookie göndermeden) sunar.
// İsteğe bağlı GAME_SANDBOX_HOST tanımlıysa yalnız o alan adında yanıt verir.
func GameSandbox(hostPtr *string) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		target := route
		if hostPtr != nil {
			if host := strings.TrimSpace(*hostPtr); host != "" {
				target = route.Domain(host)
			}
		}
		target.Get("/oyun-alani/{bundle}/{path...}", oyunalani.Serve).Name(oyunalani.SandboxRouteName)
		// Yayınlanmamış sürümler: belirteç yolda olduğundan göreli alt kaynak istekleri de yetkili olur.
		target.Get("/oyun-alani-imzali/{bundle}/{token}/{path...}", oyunalani.Serve).Name(oyunalani.SignedSandboxRouteName)
	}
}
