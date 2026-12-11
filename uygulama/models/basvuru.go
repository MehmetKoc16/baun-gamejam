package models

import (
	"context"

	"go.laravel.com/auth"
)

const (
	ApplicationDraft     = "draft"
	ApplicationSubmitted = "submitted"
	ApplicationWithdrawn = "withdrawn"

	FieldTypeText        = "text"
	FieldTypeNumber      = "number"
	FieldTypeBoolean     = "boolean"
	FieldTypeChoice      = "choice"
	FieldTypeMultiChoice = "multi_choice"
	FieldTypeURL         = "url"

	FileVisibilityPrivate = "private"
	FileVisibilityPublic  = "public"

	MaxTranscriptBytes = 10 * 1024 * 1024

	DecisionSelected   = "selected"
	DecisionWaitlisted = "waitlisted"
	DecisionRejected   = "rejected"

	GitHubStatusOK          = "ok"
	GitHubStatusUnavailable = "unavailable"
	GitHubStatusNotFound    = "not_found"
)

// IsEventOrganizer yalnızca etkinliğe aktif organizer olarak atanmış kullanıcıya true döner.
// Sistem yöneticisi etkinliğe ayrıca organizer atanmamışsa transkript indiremez ve değerlendirme yapamaz.
func IsEventOrganizer(ctx context.Context, user *User, eventID int64) (bool, error) {
	if user == nil || !user.IsActive {
		return false, nil
	}
	return activeOrganizer(user.ID).Where("event_id", "=", eventID).Exists(ctx)
}

func EventOrganizerOnly(eventID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := IsEventOrganizer(ctx, user, eventID)
		if err != nil {
			return err
		}
		if allowed {
			return nil
		}
		return auth.DenyAsNotFound()
	}
}

func DownloadEventTranscript(eventID int64) auth.Ability[User] {
	return EventOrganizerOnly(eventID)
}
