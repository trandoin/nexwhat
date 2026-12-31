package handlers

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/pkg/whatsapp"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// HandleIncomingMessageForAIAgent checks if a Live AI Agent should handle an incoming WhatsApp message.
// Returns true if an AI Agent handled and replied to the message.
func (a *App) HandleIncomingMessageForAIAgent(
	ctx context.Context,
	orgID uuid.UUID,
	contact *models.Contact,
	waAccount *models.WhatsAppAccount,
	messageText string,
) bool {
	if contact == nil || waAccount == nil || strings.TrimSpace(messageText) == "" {
		return false
	}

	// Check existing per-contact agent state first
	var state models.AgentConversationState
	hasState := a.DB.Where("organization_id = ? AND contact_id = ?", orgID, contact.ID).First(&state).Error == nil

	if hasState && (state.Mode == "human_active" || state.Mode == "needs_human") {
		// Human is handling or needs to handle — AI stays silent
		return false
	}

	// Resolve which Live AI Agent should handle this message
	var agent models.AIAgent
	if hasState && state.AgentID != uuid.Nil {
		if err := a.DB.Where("id = ? AND organization_id = ? AND status = ?", state.AgentID, orgID, "live").First(&agent).Error; err != nil {
			return false
		}
	} else {
		// Only auto-start an AI Agent on fresh messages if its activation_mode is explicitly "direct".
		// By default ("chatbot"), AI Agents are triggered when a customer selects them via a Chatbot Workflow!
		var candidates []models.AIAgent
		if err := a.DB.Where("organization_id = ? AND status = ? AND (whats_app_account = ? OR whats_app_account = '')",
			orgID, "live", waAccount.Name).Order("updated_at desc").Find(&candidates).Error; err != nil || len(candidates) == 0 {
			return false
		}
		foundDirect := false
		for _, cand := range candidates {
			pb := jsonbToPlaybook(cand.Playbook)
			if strings.EqualFold(pb.ActivationMode, "direct") {
				agent = cand
				foundDirect = true
				break
			}
		}
		if !foundDirect {
			return false
		}
	}

	// Respect STOP / opt-out immediately
	lower := strings.ToLower(strings.TrimSpace(messageText))
	if lower == "stop" || lower == "unsubscribe" || lower == "opt out" {
		_ = a.DB.Model(contact).Update("marketing_opt_out", true)
		now := time.Now()
		if hasState {
			_ = a.DB.Model(&state).Updates(map[string]any{
				"mode":                "human_active",
				"handover_reason":     "Customer opted out (STOP)",
				"last_agent_reply_at": &now,
			})
		}
		return false
	}

	// Load recent conversation history (last 8 messages)
	var recentMsgs []models.Message
	_ = a.DB.Where("organization_id = ? AND contact_id = ?", orgID, contact.ID).
		Order("created_at desc").Limit(8).Find(&recentMsgs)

	history := make([]map[string]string, 0, len(recentMsgs))
	for i := len(recentMsgs) - 1; i >= 0; i-- {
		role := "customer"
		if recentMsgs[i].Direction == models.DirectionOutgoing {
			role = "agent"
		}
		history = append(history, map[string]string{
			"role": role,
			"text": recentMsgs[i].Content,
		})
	}

	found := map[string]string{}
	if hasState && state.FoundFields != nil {
		for k, v := range state.FoundFields {
			if str, ok := v.(string); ok {
				found[k] = str
			}
		}
	}

	pb := jsonbToPlaybook(agent.Playbook)
	reply, updatedFields, handover, handoverReason := a.runAgentTurn(ctx, orgID, &agent, pb, history, messageText, found)
	if strings.TrimSpace(reply) == "" {
		return false
	}

	// Send reply via WhatsApp Cloud API
	waClientAccount := a.toWhatsAppAccount(waAccount)
	rcpt := whatsapp.Recipient{Phone: contact.PhoneNumber}
	waMsgID, err := a.WhatsApp.SendTextMessage(ctx, waClientAccount, rcpt, reply)
	if err != nil {
		a.Log.Error("AI Agent failed to send WhatsApp reply", "error", err, "agent_id", agent.ID, "contact_id", contact.ID)
		return false
	}

	// Save outgoing message with AI Agent metadata
	outMsg := models.Message{
		OrganizationID:    orgID,
		WhatsAppAccount:   waAccount.Name,
		ContactID:         contact.ID,
		WhatsAppMessageID: waMsgID,
		Direction:         models.DirectionOutgoing,
		MessageType:       models.MessageTypeText,
		Content:           reply,
		Status:            models.MessageStatusSent,
		Metadata: models.JSONB{
			"sent_by_agent": true,
			"ai_agent_id":   agent.ID.String(),
			"ai_agent_name": agent.Name,
		},
	}
	_ = a.DB.Create(&outMsg)

	// Persist AgentConversationState
	foundJSONB := models.JSONB{}
	for k, v := range updatedFields {
		foundJSONB[k] = v
	}
	now := time.Now()
	newMode := "ai_active"
	if handover {
		newMode = "needs_human"
	}

	if hasState {
		_ = a.DB.Model(&state).Updates(map[string]any{
			"agent_id":            agent.ID,
			"mode":                newMode,
			"found_fields":        foundJSONB,
			"handover_reason":     handoverReason,
			"handover_message":    messageText,
			"last_agent_reply_at": &now,
			"turns_count":         state.TurnsCount + 1,
		})
	} else {
		newState := models.AgentConversationState{
			OrganizationID:   orgID,
			AgentID:          agent.ID,
			ContactID:        contact.ID,
			Mode:             newMode,
			FoundFields:      foundJSONB,
			HandoverReason:   handoverReason,
			HandoverMessage:  messageText,
			LastAgentReplyAt: &now,
			TurnsCount:       1,
		}
		_ = a.DB.Create(&newState)
		_ = a.DB.Model(&agent).Update("chats_handled", agent.ChatsHandled+1)
	}

	if handover {
		_ = a.DB.Model(&agent).Update("needs_human_count", agent.NeedsHumanCount+1)
	}

	// Capture or update Lead + fire real-time WS & email alerts when interest/fields are detected
	a.upsertLeadFromConversation(orgID, contact, "ai_agent", agent.Name, updatedFields, messageText, handover)

	return true
}

// ListAgentConversations returns all AI Agent conversation states (Needs You / AI Active / Handed Over) for the inbox.
func (a *App) ListAgentConversations(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var states []models.AgentConversationState
	if err := a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Find(&states).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to load agent states", nil, "")
	}

	needsHuman := 0
	aiActive := 0
	for _, s := range states {
		if s.Mode == "needs_human" {
			needsHuman++
		} else if s.Mode == "ai_active" {
			aiActive++
		}
	}

	return r.SendEnvelope(map[string]any{
		"states":            states,
		"needs_human_count": needsHuman,
		"ai_active_count":   aiActive,
	})
}

// SetContactAgentMode lets a human agent Take Over ("human_active") or Hand Back to AI ("ai_active").
func (a *App) SetContactAgentMode(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	contactID, err := parsePathUUID(r, "id", "contact")
	if err != nil {
		return nil
	}

	var req struct {
		Mode    string `json:"mode"` // ai_active | human_active | needs_human
		AgentID string `json:"agent_id"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	if req.Mode != "ai_active" && req.Mode != "human_active" && req.Mode != "needs_human" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid mode (want ai_active, human_active, or needs_human)", nil, "")
	}

	var state models.AgentConversationState
	err = a.DB.Where("organization_id = ? AND contact_id = ?", orgID, contactID).First(&state).Error
	if err != nil {
		var agentUUID uuid.UUID
		if req.AgentID != "" {
			agentUUID, _ = uuid.Parse(req.AgentID)
		}
		state = models.AgentConversationState{
			OrganizationID: orgID,
			AgentID:        agentUUID,
			ContactID:      contactID,
			Mode:           req.Mode,
			FoundFields:    models.JSONB{},
		}
		if err := a.DB.Create(&state).Error; err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to save agent mode", nil, "")
		}
	} else {
		updates := map[string]any{"mode": req.Mode}
		if req.Mode == "ai_active" {
			updates["handover_reason"] = ""
		}
		if err := a.DB.Model(&state).Updates(updates).Error; err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to update agent mode", nil, "")
		}
	}

	return r.SendEnvelope(state)
}

// GetDashboardExecutiveOverview returns a fast single-request executive summary for the Home Dashboard.
func (a *App) GetDashboardExecutiveOverview(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var todaySent, todayReceived int64
	_ = a.DB.Model(&models.Message{}).Where("organization_id = ? AND direction = ? AND created_at >= ?", orgID, models.DirectionOutgoing, todayStart).Count(&todaySent)
	_ = a.DB.Model(&models.Message{}).Where("organization_id = ? AND direction = ? AND created_at >= ?", orgID, models.DirectionIncoming, todayStart).Count(&todayReceived)

	var needsHumanCount int64
	_ = a.DB.Model(&models.AgentConversationState{}).Where("organization_id = ? AND mode = ?", orgID, "needs_human").Count(&needsHumanCount)

	var agents []models.AIAgent
	_ = a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Limit(5).Find(&agents)

	var accountsCount int64
	_ = a.DB.Model(&models.WhatsAppAccount{}).Where("organization_id = ?", orgID).Count(&accountsCount)

	return r.SendEnvelope(map[string]any{
		"today_sent":        todaySent,
		"today_received":    todayReceived,
		"needs_human_count": needsHumanCount,
		"agents":            agents,
		"accounts_count":    accountsCount,
	})
}
