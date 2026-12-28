package models

const (
	CertificateParticipant         = "katilim"
	CertificateInstructor          = "egitmen"
	CertificateAssistantInstructor = "yardimci_egitmen"
	CertificateJudge               = "juri"
	CertificateAward               = "odul"

	CertificateBatchQueued    = "queued"
	CertificateBatchCompleted = "completed"
	CertificateBatchFailed    = "failed"

	NotificationAnnouncement = "duyuru"
	NotificationCertificate  = "sertifika"
	NotificationReminder     = "hatirlatma"

	MailKindAnnouncement        = "duyuru"
	MailKindTrainingReminder    = "hatirlatma_egitim"
	MailKindSubmissionReminder  = "hatirlatma_teslim"
	MailKindApplicationReminder = "hatirlatma_basvuru"
	MailKindJuryReminder        = "juri_hatirlatma"

	DefaultReminderHours = 24
	MaxReminderHours     = 168
	NotificationPageSize = 100
)

// CertificateKinds belge türlerini, türün gerektirdiği etkinlik rolüyle eşler.
var CertificateKinds = map[string]string{
	CertificateParticipant:         EventParticipant,
	CertificateInstructor:          EventInstructor,
	CertificateAssistantInstructor: EventAssistantInstructor,
	CertificateJudge:               EventJudge,
	CertificateAward:               EventParticipant,
}

// AnnouncementRoles duyurunun hedefleyebileceği aktif etkinlik rolleridir; başvuru
// sahibi ve ziyaretçi etkinlik içi duyuru almaz.
var AnnouncementRoles = []string{EventOrganizer, EventInstructor, EventAssistantInstructor, EventJudge, EventParticipant}
