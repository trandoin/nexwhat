package models

import (
	"time"

	"github.com/google/uuid"
)

// OrgIntegration stores organization-specific third-party integrations
// (Google Calendar, Outlook, Cal.com, Zoom, Google Sheets, HubSpot, Zoho, Shopify, Razorpay, Slack, Zapier, etc.)
type OrgIntegration struct {
	BaseModel
	OrganizationID uuid.UUID `gorm:"type:uuid;index;not null;uniqueIndex:idx_org_integration_provider" json:"organization_id"`
	Provider       string    `gorm:"size:60;not null;uniqueIndex:idx_org_integration_provider" json:"provider"` // google_calendar, outlook_calendar, calcom, zoom, google_sheets, hubspot, zoho_crm, salesforce, shopify, woocommerce, razorpay, stripe, slack, zapier_webhook
	Category       string    `gorm:"size:40;index;not null" json:"category"`                                   // calendar, crm, ecommerce, payments, notifications
	DisplayName    string    `gorm:"size:120" json:"display_name"`
	IsEnabled      bool      `gorm:"default:false;index" json:"is_enabled"`
	Status         string    `gorm:"size:30;default:'disconnected'" json:"status"` // connected, disconnected, error
	AccountEmail   string    `gorm:"size:255" json:"account_email"`
	Config         JSONB     `gorm:"type:jsonb;default:'{}'" json:"config"` // credentials, tokens, webhook_url, meeting defaults, cc_team_ids, cc_user_ids, cc_emails, auto_schedule, confirmation_template
	LastSyncedAt   *time.Time `json:"last_synced_at,omitempty"`
	LastError      string    `gorm:"type:text" json:"last_error,omitempty"`
}

func (OrgIntegration) TableName() string {
	return "org_integrations"
}

// ScheduledMeeting tracks meetings automatically or manually booked from WhatsApp leads.
type ScheduledMeeting struct {
	BaseModel
	OrganizationID  uuid.UUID  `gorm:"type:uuid;index;not null" json:"organization_id"`
	LeadID          *uuid.UUID `gorm:"type:uuid;index" json:"lead_id,omitempty"`
	ContactID       uuid.UUID  `gorm:"type:uuid;index;not null" json:"contact_id"`
	Provider        string     `gorm:"size:50;not null" json:"provider"` // google_calendar, outlook_calendar, calcom, zoom, smtp_ics
	ExternalEventID string     `gorm:"size:255" json:"external_event_id,omitempty"`
	Title           string     `gorm:"size:255;not null" json:"title"`
	Description     string     `gorm:"type:text" json:"description"`
	StartTime       time.Time  `gorm:"index;not null" json:"start_time"`
	EndTime         time.Time  `gorm:"not null" json:"end_time"`
	Timezone        string     `gorm:"size:64;default:'Asia/Kolkata'" json:"timezone"`
	MeetingLink     string     `gorm:"size:500" json:"meeting_link"`
	ClientEmail     string     `gorm:"size:255" json:"client_email"`
	CCEmails        JSONB      `gorm:"type:jsonb;default:'[]'" json:"cc_emails"`
	CCTeamNames     JSONB      `gorm:"type:jsonb;default:'[]'" json:"cc_team_names"`
	Status          string     `gorm:"size:30;default:'scheduled'" json:"status"` // scheduled, cancelled, failed
	WhatsAppSent    bool       `gorm:"default:false" json:"whatsapp_sent"`
	EmailInviteSent bool       `gorm:"default:false" json:"email_invite_sent"`
}

func (ScheduledMeeting) TableName() string {
	return "scheduled_meetings"
}
