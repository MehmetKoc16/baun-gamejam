package services

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/models"
)

const maxEventFAQs = 30

type EventFAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func eventFAQs(ctx context.Context, eventID int64) ([]EventFAQ, error) {
	rows, err := db.Select[EventFAQ](ctx, `SELECT question, answer FROM event_faqs WHERE event_id = ? ORDER BY position`, eventID)
	return append([]EventFAQ{}, rows...), err
}

func (s Etkinlik) FAQs(ctx context.Context, eventID int64) (EventSummary, []EventFAQ, error) {
	event, err := s.Find(ctx, eventID)
	if err != nil {
		return EventSummary{}, nil, err
	}
	rows, err := eventFAQs(ctx, eventID)
	return EventSummary{ID: event.ID, Slug: event.Slug, Name: event.Name, EventYear: event.EventYear, Status: event.Status}, rows, err
}

func (Etkinlik) ReplaceFAQs(ctx context.Context, eventID int64, rows []EventFAQ) error {
	return writeEvent(ctx, eventID, func(tx context.Context, _ models.Event) error {
		if rows == nil {
			return eventInput("faqs", "Soru listesini gönderin.")
		}
		if len(rows) > maxEventFAQs {
			return eventInput("faqs", "En fazla 30 soru ekleyebilirsiniz.")
		}
		if _, err := db.Exec(tx, "DELETE FROM event_faqs WHERE event_id = ?", eventID); err != nil {
			return err
		}
		for i, row := range rows {
			field := fmt.Sprintf("faqs.%d.", i)
			question, err := cleanText(field+"question", row.Question, 200, true, "Soru")
			if err != nil {
				return err
			}
			answer, err := cleanText(field+"answer", row.Answer, 2000, true, "Yanıt")
			if err != nil {
				return err
			}
			if _, err := db.Exec(tx, `INSERT INTO event_faqs (event_id, question, answer, position)
				VALUES (?, ?, ?, ?)`, eventID, question, answer, i+1); err != nil {
				return err
			}
		}
		return eventAudit(tx, eventID, eventID, "sss_guncellendi", "event", nil, nil)
	})
}
