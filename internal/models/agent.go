package models

import (
	"time"

	"github.com/google/uuid"
)

// AIAgent represents an autonomous WhatsApp AI Agent with a structured Playbook
type AIAgent struct {
	BaseModel
	OrganizationID  uuid.UUID   `gorm:"type:uuid;index;not null" json:"organization_id"`
	WhatsAppAccount string      `gorm:"size:100;index" json:"whatsapp_account"`
	Name            string      `gorm:"size:255;not null" json:"name"`
	Status          string      `gorm:"size:20;default:'draft'" json:"status"` // draft, live, paused
	Description     string      `gorm:"type:text" json:"description"`
	Goal            string      `gorm:"type:text" json:"goal"`
	Playbook        JSONB       `gorm:"type:jsonb;default:'{}'" json:"playbook"`      // steps, fields_to_extract, limits, tone, reply_length, handover_rules
	KnowledgeIDs    StringArray `gorm:"type:jsonb;default:'[]'" json:"knowledge_ids"` // Attached AIContext / Library IDs
	LinkedFlowID    *uuid.UUID  `gorm:"type:uuid" json:"linked_flow_id,omitempty"`
	Version         int         `gorm:"default:1" json:"version"`
	ChatsHandled    int         `gorm:"default:0" json:"chats_handled"`
	NeedsHumanCount int         `gorm:"default:0" json:"needs_human_count"`
	CreatedByID     *uuid.UUID  `gorm:"type:uuid" json:"created_by_id,omitempty"`
	UpdatedByID     *uuid.UUID  `gorm:"type:uuid" json:"updated_by_id,omitempty"`
}

func (AIAgent) TableName() string {
	return "ai_agents"
}

// AgentConversationState tracks live per-contact state for an autonomous AI Agent
type AgentConversationState struct {
	BaseModel
	OrganizationID   uuid.UUID  `gorm:"type:uuid;index;not null" json:"organization_id"`
	AgentID          uuid.UUID  `gorm:"type:uuid;index;not null" json:"agent_id"`
	ContactID        uuid.UUID  `gorm:"type:uuid;uniqueIndex:idx_agent_contact_state;not null" json:"contact_id"`
	Mode             string     `gorm:"size:30;default:'ai_active'" json:"mode"` // ai_active, needs_human, human_active
	FoundFields      JSONB      `gorm:"type:jsonb;default:'{}'" json:"found_fields"`
	CurrentStep      string     `gorm:"size:120" json:"current_step"`
	HandoverReason   string     `gorm:"type:text" json:"handover_reason,omitempty"`
	HandoverMessage  string     `gorm:"type:text" json:"handover_message,omitempty"`
	LastAgentReplyAt *time.Time `json:"last_agent_reply_at,omitempty"`
	TurnsCount       int        `gorm:"default:0" json:"turns_count"`
}

func (AgentConversationState) TableName() string {
	return "agent_conversation_states"
}

// PlatformSetting stores global Super Admin platform configuration (e.g. AI Engine defaults)
type PlatformSetting struct {
	Key       string    `gorm:"size:100;primaryKey" json:"key"`
	Value     JSONB     `gorm:"type:jsonb;default:'{}'" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PlatformSetting) TableName() string {
	return "platform_settings"
}
