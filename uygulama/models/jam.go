package models

const (
	TeamRunPreview   = "preview"
	TeamRunApplied   = "applied"
	TeamRunDiscarded = "discarded"
	TeamRunFailed    = "failed"

	TaskStatusOpen       = "open"
	TaskStatusInProgress = "in_progress"
	TaskStatusDone       = "done"

	SupportStatusOpen     = "open"
	SupportStatusAssigned = "assigned"
	SupportStatusResolved = "resolved"
	SupportStatusClosed   = "closed"

	GameStatusDraft     = "draft"
	GameStatusPublished = "published"
	GameStatusArchived  = "archived"

	GameAssetCover      = "cover"
	GameAssetScreenshot = "screenshot"
	GameAssetVideo      = "video"
	GameAssetSource     = "source"
	GameAssetBuild      = "build"
	GameAssetHTML5      = "html5"

	MaxTeamLogoBytes      = 2 * 1024 * 1024
	MaxGameImageBytes     = 2 * 1024 * 1024
	MaxGameArchiveBytes   = 15 * 1024 * 1024
	MaxHTML5UnpackedBytes = 60 * 1024 * 1024
	MaxHTML5FileCount     = 500
)
