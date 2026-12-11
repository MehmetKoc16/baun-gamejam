package models

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

const (
	EventInstructor          = "instructor"
	EventAssistantInstructor = "assistant_instructor"

	TrainingScheduled = "scheduled"
	TrainingCompleted = "completed"
	TrainingCancelled = "cancelled"

	MaterialKindNote   = "note"
	MaterialKindSlides = "slides"
	MaterialKindPDF    = "pdf"
	MaterialKindSource = "source"
	MaterialKindVideo  = "video"
	MaterialKindLink   = "link"

	MaterialVisibilityParticipants = "participants"
	MaterialVisibilityStaff        = "staff"

	MaxTrainingMaterialBytes = 15 * 1024 * 1024 // framework istek gövdesi sınırı 16 MB; altında kalınır ki anlaşılır doğrulama mesajı dönsün

	MailKindScheduleChange = "program_degisikligi"
)

func HasEventRole(ctx context.Context, user *User, eventID int64, roles ...string) (bool, error) {
	if user == nil || !user.IsActive || len(roles) == 0 {
		return false, nil
	}
	placeholders := strings.Repeat("?,", len(roles))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, 2+len(roles))
	args = append(args, eventID, user.ID)
	for _, r := range roles {
		args = append(args, r)
	}
	return db.SelectOne[bool](ctx, `SELECT EXISTS (
		SELECT 1 FROM event_memberships
		WHERE event_id = ? AND user_id = ? AND role IN (`+placeholders+`) AND revoked_at IS NULL
	)`, args...)
}

func CanAccessCamp(ctx context.Context, user *User, eventID int64) (bool, error) {
	return HasEventRole(ctx, user, eventID, EventOrganizer, EventInstructor, EventAssistantInstructor, EventParticipant)
}

func IsAssignedTrainingInstructor(ctx context.Context, user *User, eventID, trainingID int64) (bool, error) {
	if user == nil || !user.IsActive {
		return false, nil
	}
	return db.SelectOne[bool](ctx, `SELECT EXISTS (
		SELECT 1
		FROM training_instructors ti
		JOIN event_memberships m ON m.event_id = ti.event_id AND m.user_id = ti.user_id AND m.role = ti.role
		WHERE ti.event_id = ? AND ti.training_id = ? AND ti.user_id = ? AND m.revoked_at IS NULL
	)`, eventID, trainingID, user.ID)
}
