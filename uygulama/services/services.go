package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Kimlik          Kimlik
	Etkinlik        Etkinlik
	Basvuru         Basvuru
	Fakulte         Fakulte
	Degerlendirme   Degerlendirme
	Kabul           Kabul
	Kamp            Kamp
	Yoklama         Yoklama
	Hakedis         Hakedis
	Jam             Jam
	Sosyal          Sosyal
	Sertifika       Sertifika
	Bildirim        Bildirim
	Butce           Butce
	Envanter        Envanter
	Gorev           Gorev
	GorselTema      GorselTema
	Arsiv           Arsiv
	Istatistik      Istatistik
	GitHubToken     string
	GameSandboxHost string
	// CanliYayin, duvar yenileme sinyallerinin yayın bağlantısına (Reverb veya log)
	// gidip gitmediğini belirtir; kapalıysa istemci ETag'li kısa yoklamaya düşer.
	CanliYayin bool
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		GitHubToken:     env.String("GITHUB_TOKEN", ""),
		GameSandboxHost: env.String("GAME_SANDBOX_HOST", ""),
		CanliYayin:      env.String("BROADCAST_CONNECTION", "discard") != "discard",
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
