package migrations

import (
	"context"

	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{
		Name: "2026_12_28_000022_create_event_faqs",
		Run:  createEventFAQs,
	})
}

func createEventFAQs(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `
		CREATE TABLE event_faqs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			event_id bigint NOT NULL REFERENCES events(id),
			question text NOT NULL CHECK (char_length(question) BETWEEN 1 AND 200),
			answer text NOT NULL CHECK (char_length(answer) BETWEEN 1 AND 2000),
			position integer NOT NULL CHECK (position BETWEEN 1 AND 30),
			UNIQUE (event_id, position)
		);
		CREATE TRIGGER event_faqs_archived_guard BEFORE INSERT OR UPDATE OR DELETE ON event_faqs
			FOR EACH ROW EXECUTE FUNCTION guard_event_not_archived();
	`)
	return err
}
