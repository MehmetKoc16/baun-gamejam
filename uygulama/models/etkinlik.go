package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const (
	EventDraft     = "draft"
	EventPublished = "published"
	EventArchived  = "archived"
	EventPublic    = "public"
	EventPrivate   = "private"
	EventOrganizer = "organizer"
)

type EventDates struct {
	ApplicationOpensAt  time.Time `json:"application_opens_at"`
	ApplicationClosesAt time.Time `json:"application_closes_at"`
	TrainingStartsAt    time.Time `json:"training_starts_at"`
	TrainingEndsAt      time.Time `json:"training_ends_at"`
	JamStartsAt         time.Time `json:"jam_starts_at"`
	SubmissionClosesAt  time.Time `json:"submission_closes_at"`
	ResultsPublishAt    time.Time `json:"results_publish_at"`
}

func (d EventDates) Ordered() bool {
	return d.ApplicationOpensAt.Before(d.ApplicationClosesAt) &&
		!d.TrainingStartsAt.Before(d.ApplicationClosesAt) &&
		d.TrainingStartsAt.Before(d.TrainingEndsAt) &&
		!d.JamStartsAt.Before(d.TrainingEndsAt) &&
		d.JamStartsAt.Before(d.SubmissionClosesAt) &&
		!d.ResultsPublishAt.Before(d.SubmissionClosesAt)
}

type Event struct {
	ID             int64  `json:"id"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	EventYear      int    `json:"event_year"`
	Description    string `json:"description"`
	Location       string `json:"location"`
	ContactDetails string `json:"contact_details"`
	Rules          string `json:"rules"`
	Status         string `json:"status"`
	Visibility     string `json:"visibility"`
	EventDates
	CopiedFromEventID *int64 `json:"copied_from_event_id"`
}

func activeOrganizer(userID int64) *db.Query {
	return db.Table("event_memberships").Where("user_id", "=", userID).
		Where("role", "=", EventOrganizer).WhereNull("revoked_at")
}

func ManageEvents(ctx context.Context, user *User) error {
	if !user.IsActive {
		return auth.Allow(false)
	}
	if user.IsSystemAdmin {
		return nil
	}
	allowed, err := activeOrganizer(user.ID).Exists(ctx)
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}

func ManageEvent(eventID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsActive {
			if user.IsSystemAdmin {
				return nil
			}
			allowed, err := activeOrganizer(user.ID).Where("event_id", "=", eventID).Exists(ctx)
			if err != nil || allowed {
				return err
			}
		}
		return auth.DenyAsNotFound()
	}
}
