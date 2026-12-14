package commands

import (
	"context"
	"fmt"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/services"
)

type ArsivDoldur struct{}

func (*ArsivDoldur) Name() string { return "arsiv:doldur" }
func (*ArsivDoldur) Description() string {
	return "Eksik etkinlik arşivi anlık görüntülerini doldur"
}
func (*ArsivDoldur) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "yonetici-id", Required: true, Description: "Aktif sistem yöneticisinin kullanıcı kimliği"}}
}
func (*ArsivDoldur) Run(ctx context.Context, c *console.Console) error {
	actor, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil || actor <= 0 {
		return fmt.Errorf("geçerli bir yönetici kimliği girin")
	}
	count, err := services.From(ctx).Arsiv.Backfill(ctx, actor)
	if err != nil {
		return err
	}
	c.Success(fmt.Sprintf("%d arşiv anlık görüntüsü dolduruldu.", count))
	return nil
}
