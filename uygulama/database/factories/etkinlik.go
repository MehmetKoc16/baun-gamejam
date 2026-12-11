package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Event = factory.New(func(fake *factory.Faker) models.Event {
	start := time.Date(2027, time.March, 1, 9, 0, 0, 0, time.UTC)
	applicationCloses := start.AddDate(0, 0, 7)
	trainingEnds := applicationCloses.AddDate(0, 0, 7)
	submissionCloses := trainingEnds.AddDate(0, 0, 2)
	return models.Event{
		Slug:       fmt.Sprintf("ornek-etkinlik-%d", fake.Unique().Number(1, 1<<30)),
		Name:       "Örnek Game Jam",
		EventYear:  start.Year(),
		Status:     models.EventDraft,
		Visibility: models.EventPrivate,
		EventDates: models.EventDates{
			ApplicationOpensAt:  start,
			ApplicationClosesAt: applicationCloses,
			TrainingStartsAt:    applicationCloses,
			TrainingEndsAt:      trainingEnds,
			JamStartsAt:         trainingEnds,
			SubmissionClosesAt:  submissionCloses,
			ResultsPublishAt:    submissionCloses,
		},
	}
})
