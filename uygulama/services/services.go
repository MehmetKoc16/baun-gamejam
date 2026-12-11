package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Kimlik        Kimlik
	Etkinlik      Etkinlik
	Basvuru       Basvuru
	Fakulte       Fakulte
	Degerlendirme Degerlendirme
	Kabul         Kabul
	Kamp          Kamp
	Yoklama       Yoklama
	Hakedis       Hakedis
	Jam           Jam
	GitHubToken   string
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		GitHubToken: env.String("GITHUB_TOKEN", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
