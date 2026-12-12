package jobs

import "app/services"

// Kimlik iletilerini Laravel'in şifreli, üç denemeli posta işi teslim eder.
var All = []any{
	RefreshGitHubProfile{},
	services.SendInvitationMail{},
	services.SendScheduleChangeMail{},
	services.SendAttendanceWarningMail{},
	services.SendJuryReminderMail{},
	services.SendNotificationMail{},
	services.IssueCertificates{},
}
