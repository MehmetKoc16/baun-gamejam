package services

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type FeaturedEvent struct {
	PublicEventForApplication
	TrainingStartsAt   time.Time
	TrainingEndsAt     time.Time
	JamStartsAt        time.Time
	SubmissionClosesAt time.Time
	Description        string
	ContactDetails     string
	TimeZone           string
	Quotas             []EventQuota
	TeamRules          *TeamRulesConfig
}

func (Etkinlik) Featured(ctx context.Context) (*FeaturedEvent, error) {
	now := date.Now(ctx)
	rows, err := publicEvents().Select("id", "slug", "name", "event_year").
		SelectRaw(`coalesce(description, '') AS description, coalesce(contact_details, '') AS contact_details,
			coalesce((SELECT value #>> '{}' FROM event_settings WHERE event_id = events.id AND setting_key = 'saat_dilimi'), 'UTC') AS time_zone, `+eventDateColumns).
		OrderByRaw(`CASE
			WHEN application_opens_at <= ? AND application_closes_at > ? THEN 0
			WHEN results_publish_at > ? THEN 1
			ELSE 2 END`, now, now, now).
		OrderByRaw(`CASE
			WHEN application_closes_at > ? AND application_opens_at <= ? THEN application_closes_at
			WHEN application_opens_at > ? THEN application_opens_at
			WHEN training_starts_at > ? THEN training_starts_at
			WHEN jam_starts_at > ? THEN jam_starts_at
			WHEN results_publish_at > ? THEN results_publish_at
			END ASC NULLS LAST`, now, now, now, now, now, now).
		OrderByDesc("results_publish_at").OrderByDesc("id").Limit(1).Get[FeaturedEvent](ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	event := rows[0]
	event.Quotas, err = db.Select[EventQuota](ctx, `SELECT category, capacity FROM event_quotas WHERE event_id = ? ORDER BY category`, event.ID)
	if err != nil {
		return nil, err
	}
	event.TeamRules, err = teamRulesSetting(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	return &event, nil
}
