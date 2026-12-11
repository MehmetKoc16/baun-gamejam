package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/services"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("kabul-posta-yeniden-dene", func(ctx context.Context) error {
		_, err := services.From(ctx).Kabul.RetryDueMailDeliveries(ctx)
		return err
	}).EveryMinute()
	s.Call("kabul-suresi-dolan-davetler", func(ctx context.Context) error {
		_, err := services.From(ctx).Kabul.ExpireOverdueInvitations(ctx, 0, services.IstekBilgisi{})
		return err
	}).EveryMinute()
	s.Call("yoklama-devamsizlik-uyarilari", SendAttendanceWarnings).Daily()
}

func SendAttendanceWarnings(ctx context.Context) error {
	_, err := services.From(ctx).Yoklama.QueueAttendanceWarnings(ctx)
	return err
}
