package jobs

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/queue"
)

type DenemeKabulEpostasi struct {
	Alici string
}

func (DenemeKabulEpostasi) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j DenemeKabulEpostasi) Handle(ctx context.Context) error {
	return mail.To(mail.Addr(j.Alici)).Send(ctx, DenemeKabulMesaji{})
}

type DenemeKabulMesaji struct{}

func (DenemeKabulMesaji) Build() mail.Message {
	return mail.Message{
		Subject: "Game Jam başvurun kabul edildi",
		Text:    "Game Jam başvurun kabul edildi.",
	}
}
