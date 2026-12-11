package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/services"
)

type KullaniciYonetici struct{}

func (*KullaniciYonetici) Name() string { return "kullanici:yonetici" }

func (*KullaniciYonetici) Description() string { return "İlk sistem yöneticisini oluştur" }

func (*KullaniciYonetici) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "eposta", Required: true, Description: "Sistem yöneticisinin e-posta adresi"}}
}

func (*KullaniciYonetici) Run(ctx context.Context, c *console.Console) error {
	if err := services.From(ctx).Kimlik.BootstrapAdmin(ctx, c.Args[0]); err != nil {
		return err
	}
	c.Success("Yönetici oluşturuldu. Aktivasyon iletisi özel posta kutusunda.")
	return nil
}
