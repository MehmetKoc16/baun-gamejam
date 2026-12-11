package feature_test

import (
	"context"
	"errors"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

const denemeAlici = "yarismaci@example.test"

var errGeciciEposta = errors.New("deneme e-posta hatası")

func TestKabulEpostasiKuyrugaAtilir(t *testing.T) {
	// NEDEN: Kabul bildirimi alıcısıyla birlikte kuyruğa aktarılmalı.
	client := tests.New(t)
	kuyruk := queuetest.New(client)
	if _, err := queue.Dispatch(client.Context(), jobs.DenemeKabulEpostasi{Alici: denemeAlici}); err != nil {
		t.Fatal(err)
	}
	kuyruk.AssertPushed(func(pushed queuetest.Job[jobs.DenemeKabulEpostasi]) bool {
		return pushed.Job.Alici == denemeAlici
	})
}

func TestKabulEpostasiDogruAliciyaGonderilir(t *testing.T) {
	// NEDEN: Job çalıştığında kabul mailable'ı kayıtlı alıcıya gönderilmeli.
	client := tests.New(t)
	epostalar := mailtest.New(client)
	client.Attempt(jobs.DenemeKabulEpostasi{Alici: denemeAlici}).AssertSucceeded()
	epostalar.AssertSent(func(_ jobs.DenemeKabulMesaji, email *mail.Email) bool {
		return email.HasTo(denemeAlici)
	})
}

func TestIsciUcuncuDenemedeBasarir(t *testing.T) {
	// NEDEN: İki geçici hatadan sonra aynı job üçüncü rezervasyonda başarıyla tamamlanmalı.
	denemeKuyrukIslet(t, 2, queue.Succeeded)
}

func TestUcHataSonrasiJobFailedJobsTablosunaYazilir(t *testing.T) {
	// NEDEN: Üç deneme de hatalıysa job kalıcı hata kaydına taşınmalı.
	denemeKuyrukIslet(t, 3, queue.Failed)
}

type denemeTekrarJob struct {
	HataSayisi int
}

func (denemeTekrarJob) JobOptions() queue.Options {
	return (jobs.DenemeKabulEpostasi{}).JobOptions()
}

func (j denemeTekrarJob) Handle(ctx context.Context) error {
	if queue.AttemptOf(ctx).Number() <= j.HataSayisi {
		return errGeciciEposta
	}
	return (jobs.DenemeKabulEpostasi{Alici: denemeAlici}).Handle(ctx)
}

func denemeKuyrukIslet(t *testing.T, hataSayisi int, sonDurum queue.Outcome) {
	t.Helper()
	client := tests.New(t, laraveltest.Queue("database"), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Jobs = append(options.Jobs, denemeTekrarJob{})
	})).FreezeSecond()
	epostalar := mailtest.New(client)
	ctx := client.Context()
	const kanal = "deneme_eposta"
	kanallar := []string{kanal}
	id, err := queue.OnQueue(kanal).Dispatch(ctx, denemeTekrarJob{HataSayisi: hataSayisi})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}

	for i, beklenen := range []queue.Outcome{queue.Retrying, queue.Retrying, sonDurum} {
		reserved, err := worker.Reserve(ctx, kanallar)
		if err != nil || reserved == nil {
			t.Fatalf("%d. deneme rezerve edilemedi: %v", i+1, err)
		}
		if deneme := reserved.Attempts(); deneme != i+1 {
			t.Fatalf("deneme numarası %d, beklenen %d", deneme, i+1)
		}
		result, err := worker.Process(ctx, reserved)
		if err != nil || result.Outcome != beklenen {
			t.Fatalf("%d. deneme: sonuç %v, beklenen %v, hata %v", i+1, result.Outcome, beklenen, err)
		}
		if beklenen != queue.Succeeded && !errors.Is(result.Err, errGeciciEposta) {
			t.Fatalf("%d. deneme: beklenmeyen job hatası: %v", i+1, result.Err)
		}
		if beklenen == queue.Retrying {
			client.AssertDatabaseMissing("failed_jobs", db.Values{"job_id": string(id)})
			gecikme := []time.Duration{10 * time.Second, time.Minute}[i]
			client.Travel(gecikme - time.Second)
			if erken, err := worker.Reserve(ctx, kanallar); err != nil || erken != nil {
				t.Fatalf("job gecikme bitmeden rezerve edilememeli: %v", err)
			}
			client.Travel(time.Second)
		}
	}

	client.AssertDatabaseEmpty("jobs")
	if sonDurum == queue.Failed {
		client.AssertDatabaseHas("failed_jobs", db.Values{"job_id": string(id), "queue": kanal})
		epostalar.AssertNothingSent()
		return
	}
	client.AssertDatabaseMissing("failed_jobs", db.Values{"job_id": string(id)})
	epostalar.AssertSent(func(_ jobs.DenemeKabulMesaji, email *mail.Email) bool {
		return email.HasTo(denemeAlici)
	})
}
