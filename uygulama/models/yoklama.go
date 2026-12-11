package models

const (
	AttendanceSessionScheduled = "scheduled"
	AttendanceSessionClosed    = "closed"
	AttendanceSessionCancelled = "cancelled"

	AttendanceSourceManual = "manual"
	AttendanceSourceQR     = "qr"

	AttendancePresent   = "present"
	AttendanceLate      = "late"
	AttendanceExcused   = "excused_absence"
	AttendanceUnexcused = "unexcused_absence"

	MailKindAttendanceWarning = "devamsizlik_uyarisi"

	DefaultAttendanceThresholdPercent = 70
	DefaultQRValiditySeconds          = 30
	DefaultWarningMarginPercent       = 10
)
