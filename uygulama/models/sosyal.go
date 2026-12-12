package models

const (
	EventJudge = "judge"

	MediaKindImage = "image"
	MediaKindLink  = "link"

	MediaVisibilityPublic = "public"
	MediaVisibilityEvent  = "event"

	MediaStatusPending  = "pending"
	MediaStatusApproved = "approved"
	MediaStatusRejected = "rejected"
	MediaStatusRemoved  = "removed"

	ReportResolutionRemoved   = "kaldirildi"
	ReportResolutionDismissed = "reddedildi"

	MaxMediaImageBytes  = 8 * 1024 * 1024
	MaxMediaImageSide   = 8000
	MaxMediaImagePixels = 24_000_000
	MediaImageMaxSide   = 1600
	MediaThumbMaxSide   = 480
	MaxMediaPersonTags  = 10

	DefaultMediaDailyLimit = 20
)
