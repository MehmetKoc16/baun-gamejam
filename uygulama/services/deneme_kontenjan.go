package services

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
)

var ErrKontenjanDolu = errors.New("kontenjan dolu")

func DenemeKontenjanAyir(ctx context.Context, etkinlikKodu string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		kalan, err := db.Table("deneme_kontenjanlar").WhereEq("etkinlik_kodu", etkinlikKodu).
			LockForUpdate().Value[int](ctx, "kalan")
		if err != nil {
			return fmt.Errorf("kontenjanı oku: %w", err)
		}
		if kalan <= 0 {
			return ErrKontenjanDolu
		}
		_, err = db.Table("deneme_kontenjanlar").WhereEq("etkinlik_kodu", etkinlikKodu).
			Update(ctx, db.Values{"kalan": kalan - 1})
		return err
	})
}
