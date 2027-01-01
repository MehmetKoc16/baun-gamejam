package services

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type IstekBilgisi struct {
	IP        string
	UserAgent string
}

func Istekten(r *web.Request) IstekBilgisi {
	ip, err := netip.ParseAddr(r.IP())
	var address string
	if err == nil {
		address = ip.Unmap().WithZone("").String()
	}
	agent := []rune(strings.ToValidUTF8(strings.ReplaceAll(r.UserAgent(), "\x00", ""), ""))
	return IstekBilgisi{IP: address, UserAgent: string(agent[:min(len(agent), 512)])}
}

// Denetim anlık görüntüleri yalnız bu açık alan listesinden oluşur.
type AuditState struct {
	ReasonCode              string   `json:"reason_code,omitempty"`
	Active                  *bool    `json:"is_active,omitempty"`
	SystemAdmin             *bool    `json:"is_system_admin,omitempty"`
	RevokedSessions         *int64   `json:"revoked_sessions,omitempty"`
	SessionReference        *string  `json:"session_reference,omitempty"`
	EventStatus             string   `json:"event_status,omitempty"`
	Role                    string   `json:"role,omitempty"`
	SettingKey              string   `json:"setting_key,omitempty"`
	Capacity                *int32   `json:"capacity,omitempty"`
	ApplicationStatus       string   `json:"application_status,omitempty"`
	Category                string   `json:"category,omitempty"`
	FormVersion             *int     `json:"form_version,omitempty"`
	ChangedFields           []string `json:"changed_fields,omitempty"`
	FileID                  *int64   `json:"file_id,omitempty"`
	FacultyID               *int64   `json:"faculty_id,omitempty"`
	RubricVersion           *int     `json:"rubric_version,omitempty"`
	CriterionID             *int64   `json:"criterion_id,omitempty"`
	DecisionOutcome         string   `json:"decision_outcome,omitempty"`
	WaitlistPosition        *int     `json:"waitlist_position,omitempty"`
	ExportCount             *int     `json:"export_count,omitempty"`
	InvitationStatus        string   `json:"invitation_status,omitempty"`
	InvitationCount         *int     `json:"invitation_count,omitempty"`
	MailDeliveryID          *int64   `json:"mail_delivery_id,omitempty"`
	TrainingID              *int64   `json:"training_id,omitempty"`
	TrainingStatus          string   `json:"training_status,omitempty"`
	MaterialKind            string   `json:"material_kind,omitempty"`
	Visibility              string   `json:"visibility,omitempty"`
	Rating                  *int     `json:"rating,omitempty"`
	RecipientCount          *int     `json:"recipient_count,omitempty"`
	AttendanceSessionID     *int64   `json:"attendance_session_id,omitempty"`
	AttendanceSessionStatus string   `json:"attendance_session_status,omitempty"`
	AttendanceRecordID      *int64   `json:"attendance_record_id,omitempty"`
	AttendanceStatus        string   `json:"attendance_status,omitempty"`
	AttendanceSource        string   `json:"attendance_source,omitempty"`
	TeamID                  *int64   `json:"team_id,omitempty"`
	TeamRunID               *int64   `json:"team_run_id,omitempty"`
	TeamRunStatus           string   `json:"team_run_status,omitempty"`
	InputCount              *int     `json:"input_count,omitempty"`
	TeamCount               *int     `json:"team_count,omitempty"`
	GameID                  *int64   `json:"game_id,omitempty"`
	GameStatus              string   `json:"game_status,omitempty"`
	GameVersionID           *int64   `json:"game_version_id,omitempty"`
	VersionNo               *int     `json:"version_no,omitempty"`
	SupportRequestID        *int64   `json:"support_request_id,omitempty"`
	SupportStatus           string   `json:"support_status,omitempty"`
	MediaPostID             *int64   `json:"media_post_id,omitempty"`
	MediaKind               string   `json:"media_kind,omitempty"`
	MediaStatus             string   `json:"media_status,omitempty"`
	TagCount                *int     `json:"tag_count,omitempty"`
	Reason                  string   `json:"reason,omitempty"`
	MailKind                string   `json:"mail_kind,omitempty"`
	TemplateVersion         *int     `json:"template_version,omitempty"`
	CertificateKind         string   `json:"certificate_kind,omitempty"`
	CertificateStatus       string   `json:"certificate_status,omitempty"`
	BatchID                 *int64   `json:"batch_id,omitempty"`
	TargetRoles             []string `json:"target_roles,omitempty"`
	SendEmail               *bool    `json:"send_email,omitempty"`
	Amount                  string   `json:"amount,omitempty"`
	Currency                string   `json:"currency,omitempty"`
	FinanceKind             string   `json:"finance_kind,omitempty"`
	BudgetLineID            *int64   `json:"budget_line_id,omitempty"`
	SponsorID               *int64   `json:"sponsor_id,omitempty"`
	IsPublic                *bool    `json:"is_public,omitempty"`
	InventoryItemID         *int64   `json:"inventory_item_id,omitempty"`
	AssignmentID            *int64   `json:"assignment_id,omitempty"`
	Quantity                *int     `json:"quantity,omitempty"`
	TaskStatus              string   `json:"task_status,omitempty"`
	ExportFormat            string   `json:"export_format,omitempty"`
	ExportScope             string   `json:"export_scope,omitempty"`
}

func audit(ctx context.Context, info IstekBilgisi, actor, target *int64, action, resource string, before, after *AuditState) error {
	return auditScoped(ctx, info, actor, target, nil, action, resource, before, after)
}

func auditScoped(ctx context.Context, info IstekBilgisi, actor, target, event *int64, action, resource string, before, after *AuditState) error {
	state := func(s *AuditState) any {
		if s == nil {
			return nil
		}
		data, _ := json.Marshal(s)
		return string(data)
	}
	_, err := db.Exec(ctx, `INSERT INTO audit_logs
		(actor_user_id, resource_id, event_id, action, resource_type, before_state, after_state, ip_address, user_agent, occurred_at)
		VALUES (?, ?, ?, ?, ?, CAST(? AS jsonb), CAST(? AS jsonb), CAST(NULLIF(?, '') AS inet), ?, ?)`,
		actor, target, event, action, resource, state(before), state(after), info.IP, info.UserAgent, date.Now(ctx))
	return err
}

type AuditEntry struct {
	ID           int64     `json:"id"`
	ActorUserID  *int64    `json:"actor_user_id"`
	ResourceID   *int64    `json:"resource_id"`
	EventID      *int64    `json:"event_id"`
	ActorName    *string   `json:"actor_name"`
	TargetName   *string   `json:"target_name"`
	EventName    *string   `json:"event_name"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	BeforeState  *string   `json:"before_state"`
	AfterState   *string   `json:"after_state"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	OccurredAt   time.Time `json:"occurred_at"`
}

const AuditPageSize = 25

func (Kimlik) AuditEntries(ctx context.Context, userID, beforeID int64, action string) ([]AuditEntry, error) {
	q := db.Table("audit_logs").Select("id", "actor_user_id", "resource_id", "event_id", "action", "resource_type", "user_agent", "occurred_at").
		SelectRaw(`before_state::text AS before_state, after_state::text AS after_state, host(ip_address) AS ip_address,
			(SELECT name FROM users WHERE id = audit_logs.actor_user_id) AS actor_name,
			(SELECT name FROM users WHERE id = audit_logs.resource_id AND audit_logs.resource_type = 'user') AS target_name,
			(SELECT name FROM events WHERE id = audit_logs.event_id) AS event_name`)
	if userID > 0 {
		q = q.WhereRaw("(actor_user_id = ? OR (event_id IS NULL AND resource_id = ?))", userID, userID)
	}
	if action != "" {
		q = q.Where("action", "=", action)
	}
	if beforeID > 0 {
		q = q.Where("id", "<", beforeID)
	}
	rows, err := q.OrderByDesc("id").Limit(AuditPageSize + 1).Get[AuditEntry](ctx)
	for i := range rows {
		rows[i].IPAddress = maskVisitorIP(rows[i].IPAddress)
	}
	return rows, err
}
