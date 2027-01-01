package models

import (
	"time"

	"github.com/google/uuid"
)

// Lead captures interested prospects automatically from AI Agent conversations and Chatbot Workflows.
type Lead struct {
	BaseModel
	OrganizationID uuid.UUID `gorm:"type:uuid;index;not null;uniqueIndex:idx_lead_org_contact" json:"organization_id"`
	ContactID      uuid.UUID `gorm:"type:uuid;index;not null;uniqueIndex:idx_lead_org_contact" json:"contact_id"`
	ContactName    string    `gorm:"size:255" json:"contact_name"`
	PhoneNumber    string    `gorm:"size:50;index" json:"phone_number"`
	SourceType     string    `gorm:"size:40;index;default:'ai_agent'" json:"source_type"` // ai_agent, chatbot_workflow
	SourceName     string    `gorm:"size:255" json:"source_name"`
	IntentLevel    string    `gorm:"size:30;index;default:'enquiry'" json:"intent_level"` // hot, qualified, enquiry
	Summary        string    `gorm:"type:text" json:"summary"`                            // 1-line "What the client wants"
	ExtractedData  JSONB     `gorm:"type:jsonb;default:'{}'" json:"extracted_data"`
	LastMessage    string    `gorm:"type:text" json:"last_message"`
	NeedsHuman     bool      `gorm:"default:false;index" json:"needs_human"`
	Stage            string     `gorm:"size:30;index;default:'new'" json:"stage"` // new, contacted, converted, closed
	IsRead           bool       `gorm:"default:false;index" json:"is_read"`
	EmailAlertSent   bool       `gorm:"default:false" json:"email_alert_sent"`
	MeetingID        *uuid.UUID `gorm:"type:uuid;index" json:"meeting_id,omitempty"`
	MeetingProvider  string     `gorm:"size:50" json:"meeting_provider,omitempty"`
	MeetingLink      string     `gorm:"size:500" json:"meeting_link,omitempty"`
	MeetingTime      *time.Time `json:"meeting_time,omitempty"`
	MeetingStatus    string     `gorm:"size:30" json:"meeting_status,omitempty"` // scheduled, pending, failed
	MeetingAttendees JSONB      `gorm:"type:jsonb;default:'{}'" json:"meeting_attendees,omitempty"`
	LastActivityAt   time.Time  `gorm:"index" json:"last_activity_at"`
}

func (Lead) TableName() string {
	return "leads"
}
