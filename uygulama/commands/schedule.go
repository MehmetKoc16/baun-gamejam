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
	s.Call("sertifika-kuyrugunu-kurtar", func(ctx context.Context) error {
		_, err := services.From(ctx).Sertifika.RetryQueuedBatches(ctx)
		return err
	}).EveryMinute()
	s.Call("kabul-suresi-dolan-davetler", func(ctx context.Context) error {
		_, err := services.From(ctx).Kabul.ExpireOverdueInvitations(ctx, 0, services.IstekBilgisi{})
		return err
	}).EveryMinute()
	s.Call("yoklama-devamsizlik-uyarilari", SendAttendanceWarnings).Daily()
	s.Call("jam-sonuclarini-kesinlestir", func(ctx context.Context) error {
		return services.From(ctx).Jam.FinalizeDueResults(ctx)
	}).EveryMinute()
	s.Call("planli-duyurular", PublishDueAnnouncements).EveryMinute()
	s.Call("hatirlatmalar", QueueReminders).EveryFiveMinutes()
	s.Call("kisisel-veri-saklama", func(ctx context.Context) error {
		_, err := services.From(ctx).Basvuru.ApplyRetention(ctx)
		return err
	}).Daily()
}

func PublishDueAnnouncements(ctx context.Context) error {
	_, err := services.From(ctx).Bildirim.PublishDueAnnouncements(ctx)
	return err
}

func QueueReminders(ctx context.Context) error {
	_, err := services.From(ctx).Bildirim.QueueReminders(ctx)
	return err
}

func SendAttendanceWarnings(ctx context.Context) error {
	_, err := services.From(ctx).Yoklama.QueueAttendanceWarnings(ctx)
	return err
}
