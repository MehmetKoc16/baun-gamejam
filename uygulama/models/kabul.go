package models

const (
	EventParticipant = "participant"

	InvitationPending   = "pending"
	InvitationConfirmed = "confirmed"
	InvitationDeclined  = "declined"
	InvitationExpired   = "expired"
	InvitationWithdrawn = "withdrawn"

	MailKindInvitation = "invitation"
	MailKindReminder   = "reminder"

	MailStatusQueued  = "queued"
	MailStatusSent    = "sent"
	MailStatusFailed  = "failed"
	MailStatusSkipped = "skipped"
)
