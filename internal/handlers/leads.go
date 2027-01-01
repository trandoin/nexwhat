package handlers

import (
	"crypto/tls"
	"fmt"
	"net/mail"
	"net/smtp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/internal/websocket"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

var leadInterestKeywords = []string{
	"price", "pricing", "cost", "quote", "quotation", "fee", "fees", "package", "plan",
	"buy", "purchase", "order", "interested", "demo", "callback", "call me", "schedule",
	"book", "appointment", "service", "services", "setup", "invoice", "proposal", "hire",
	"kya kya", "kitna", "rate", "charges", "chahiye", "details",
}

func hasBuyingIntent(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return false
	}
	for _, kw := range leadInterestKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func buildLeadSummary(fields map[string]string, fallbackMsg string) string {
	if len(fields) > 0 {
		keys := make([]string, 0, len(fields))
		for k, v := range fields {
			if strings.TrimSpace(v) != "" && !strings.HasPrefix(k, "_") {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			label := strings.ReplaceAll(k, "_", " ")
			if len(label) > 0 {
				label = strings.ToUpper(label[:1]) + label[1:]
			}
			parts = append(parts, fmt.Sprintf("%s: %s", label, strings.TrimSpace(fields[k])))
		}
		if len(parts) > 0 {
			s := strings.Join(parts, " • ")
			if len(s) > 260 {
				return s[:257] + "..."
			}
			return s
		}
	}
	msg := strings.TrimSpace(fallbackMsg)
	if len(msg) > 180 {
		msg = msg[:177] + "..."
	}
	return msg
}

// upsertLeadFromConversation creates or updates a Lead whenever a customer shows interest
// or submits details via an AI Agent or Chatbot Workflow, then fires real-time WS + email alerts.
func (a *App) upsertLeadFromConversation(
	orgID uuid.UUID,
	contact *models.Contact,
	sourceType string,
	sourceName string,
	fields map[string]string,
	lastMessage string,
	needsHuman bool,
) {
	if orgID == uuid.Nil || contact == nil {
		return
	}

	// Only capture as a Lead if fields were extracted, handover triggered, or buying intent detected
	isInterested := hasBuyingIntent(lastMessage)
	if len(fields) == 0 && !needsHuman && !isInterested {
		return
	}

	intent := "enquiry"
	if needsHuman || len(fields) >= 2 || (isInterested && len(fields) >= 1) {
		intent = "hot"
	} else if len(fields) >= 1 || isInterested {
		intent = "qualified"
	}

	contactName := strings.TrimSpace(contact.ProfileName)
	if contactName == "" {
		if n := strings.TrimSpace(fields["customer_name"]); n != "" {
			contactName = n
		} else if n := strings.TrimSpace(fields["name"]); n != "" {
			contactName = n
		} else {
			contactName = contact.PhoneNumber
		}
	}

	now := time.Now()
	var lead models.Lead
	err := a.DB.Where("organization_id = ? AND contact_id = ?", orgID, contact.ID).First(&lead).Error
	isNew := err != nil

	mergedFields := map[string]string{}
	if !isNew && lead.ExtractedData != nil {
		for k, v := range lead.ExtractedData {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				mergedFields[k] = s
			}
		}
	}
	for k, v := range fields {
		if strings.TrimSpace(v) != "" {
			mergedFields[k] = strings.TrimSpace(v)
		}
	}

	extractedJSONB := models.JSONB{}
	for k, v := range mergedFields {
		extractedJSONB[k] = v
	}

	summary := buildLeadSummary(mergedFields, lastMessage)

	// Upgrade intent level (never downgrade a hot lead to enquiry)
	if !isNew && lead.IntentLevel == "hot" {
		intent = "hot"
	}

	if isNew {
		lead = models.Lead{
			OrganizationID: orgID,
			ContactID:      contact.ID,
			ContactName:    contactName,
			PhoneNumber:    contact.PhoneNumber,
			SourceType:     sourceType,
			SourceName:     sourceName,
			IntentLevel:    intent,
			Summary:        summary,
			ExtractedData:  extractedJSONB,
			LastMessage:    lastMessage,
			NeedsHuman:     needsHuman,
			Stage:          "new",
			IsRead:         false,
			LastActivityAt: now,
		}
		if err := a.DB.Create(&lead).Error; err != nil {
			a.Log.Warn("Failed to create lead", "error", err, "contact_id", contact.ID)
			return
		}
	} else {
		updates := map[string]any{
			"contact_name":     contactName,
			"source_type":      sourceType,
			"source_name":      sourceName,
			"intent_level":     intent,
			"summary":          summary,
			"extracted_data":   extractedJSONB,
			"last_message":     lastMessage,
			"needs_human":      needsHuman || lead.NeedsHuman,
			"is_read":          false,
			"last_activity_at": now,
		}
		_ = a.DB.Model(&lead).Updates(updates)
		lead.ContactName = contactName
		lead.SourceType = sourceType
		lead.SourceName = sourceName
		lead.IntentLevel = intent
		lead.Summary = summary
		lead.LastMessage = lastMessage
		lead.NeedsHuman = needsHuman || lead.NeedsHuman
		lead.IsRead = false
		lead.LastActivityAt = now
	}

	// 1. Real-time WebSocket alert to all logged-in workspace users
	if a.WSHub != nil {
		a.WSHub.BroadcastToOrg(orgID, websocket.WSMessage{
			Type: "lead_alert",
			Payload: map[string]any{
				"lead_id":      lead.ID,
				"contact_id":   lead.ContactID,
				"contact_name": lead.ContactName,
				"phone_number": lead.PhoneNumber,
				"intent_level": lead.IntentLevel,
				"source_type":  lead.SourceType,
				"source_name":  lead.SourceName,
				"summary":      lead.Summary,
				"needs_human":  lead.NeedsHuman,
			},
		})
	}

	// 2. Async email notification for Hot / Needs-Human leads (sent once per lead)
	if (lead.IntentLevel == "hot" || lead.NeedsHuman) && !lead.EmailAlertSent && a.Config.SMTP.Host != "" && a.Config.SMTP.From != "" {
		_ = a.DB.Model(&lead).Update("email_alert_sent", true)
		leadCopy := lead
		go a.sendHotLeadEmailAlert(orgID, leadCopy)
	}

	// 3. Auto-schedule meeting if org has Calendar integration enabled & customer gave a time slot,
	//    and sync lead to enabled CRM/Sheets/Slack/Webhook integrations.
	leadSnapshot := lead
	contactSnapshot := *contact
	fieldsCopy := map[string]string{}
	for k, v := range mergedFields {
		fieldsCopy[k] = v
	}
	go func() {
		a.autoScheduleMeetingIfRequested(orgID, &leadSnapshot, &contactSnapshot, fieldsCopy, lastMessage)
		a.dispatchLeadIntegrations(orgID, leadSnapshot, nil)
	}()
}

func (a *App) sendHotLeadEmailAlert(orgID uuid.UUID, lead models.Lead) {
	// Find an admin/owner email for this organization
	var adminUser models.User
	err := a.DB.Where("organization_id = ? AND is_active = true", orgID).Order("is_super_admin desc, created_at asc").First(&adminUser).Error
	if err != nil || strings.TrimSpace(adminUser.Email) == "" {
		return
	}

	cfg := a.Config.SMTP
	port := cfg.Port
	if port == 0 {
		port = 587
	}
	addr := fmt.Sprintf("%s:%d", cfg.Host, port)

	envelopeFrom := cfg.From
	if parsed, err := mail.ParseAddress(cfg.From); err == nil && parsed.Address != "" {
		envelopeFrom = parsed.Address
	}

	subject := fmt.Sprintf("🔥 New WhatsApp Lead: %s (%s)", lead.ContactName, lead.PhoneNumber)
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"New interested lead captured on NexWhat!\r\n\r\n"+
			"Name: %s\r\n"+
			"Phone: %s\r\n"+
			"Intent: %s\r\n"+
			"Source: %s (%s)\r\n"+
			"What They Want:\r\n%s\r\n\r\n"+
			"Latest Message:\r\n%s\r\n\r\n"+
			"Open Conversations in NexWhat to follow up immediately.\r\n",
		cfg.From, adminUser.Email, subject,
		lead.ContactName, lead.PhoneNumber, strings.ToUpper(lead.IntentLevel),
		lead.SourceName, lead.SourceType, lead.Summary, lead.LastMessage,
	)

	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	if port == 465 {
		tlsCfg := &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}
		conn, err := tls.Dial("tcp", addr, tlsCfg)
		if err != nil {
			a.Log.Warn("Hot lead SMTP dial failed", "error", err)
			return
		}
		client, err := smtp.NewClient(conn, cfg.Host)
		if err != nil {
			return
		}
		defer client.Close()
		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return
			}
		}
		if err := client.Mail(envelopeFrom); err != nil {
			return
		}
		if err := client.Rcpt(adminUser.Email); err != nil {
			return
		}
		w, err := client.Data()
		if err != nil {
			return
		}
		_, _ = w.Write([]byte(body))
		_ = w.Close()
		_ = client.Quit()
		return
	}

	_ = smtp.SendMail(addr, auth, envelopeFrom, []string{adminUser.Email}, []byte(body))
}

// ListLeads returns filtered leads captured from AI Agents and Chatbot Workflows.
func (a *App) ListLeads(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	q := a.DB.Where("organization_id = ?", orgID)

	if src := strings.TrimSpace(string(r.RequestCtx.QueryArgs().Peek("source_type"))); src != "" && src != "all" {
		q = q.Where("source_type = ?", src)
	}
	if intent := strings.TrimSpace(string(r.RequestCtx.QueryArgs().Peek("intent"))); intent != "" && intent != "all" {
		q = q.Where("intent_level = ?", intent)
	}
	if stage := strings.TrimSpace(string(r.RequestCtx.QueryArgs().Peek("stage"))); stage != "" && stage != "all" {
		q = q.Where("stage = ?", stage)
	}
	if strings.EqualFold(string(r.RequestCtx.QueryArgs().Peek("needs_human")), "true") {
		q = q.Where("needs_human = true")
	}
	if search := strings.TrimSpace(string(r.RequestCtx.QueryArgs().Peek("search"))); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		q = q.Where("LOWER(contact_name) LIKE ? OR LOWER(phone_number) LIKE ? OR LOWER(summary) LIKE ? OR LOWER(last_message) LIKE ?", like, like, like, like)
	}

	var leads []models.Lead
	if err := q.Order("last_activity_at desc").Limit(250).Find(&leads).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to load leads", nil, "")
	}

	var unreadCount int64
	a.DB.Model(&models.Lead{}).Where("organization_id = ? AND is_read = false", orgID).Count(&unreadCount)

	var hotCount int64
	a.DB.Model(&models.Lead{}).Where("organization_id = ? AND intent_level = ?", orgID, "hot").Count(&hotCount)

	return r.SendEnvelope(map[string]any{
		"leads":        leads,
		"total":        len(leads),
		"unread_count": unreadCount,
		"hot_count":    hotCount,
	})
}

// UpdateLead updates a lead's stage, read status, or summary.
func (a *App) UpdateLead(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	id, err := parsePathUUID(r, "id", "lead")
	if err != nil {
		return nil
	}

	lead, err := findByIDAndOrg[models.Lead](a.DB, r, id, orgID, "Lead")
	if err != nil {
		return nil
	}

	var req struct {
		Stage   *string `json:"stage"`
		IsRead  *bool   `json:"is_read"`
		Summary *string `json:"summary"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	updates := map[string]any{}
	if req.Stage != nil && strings.TrimSpace(*req.Stage) != "" {
		updates["stage"] = strings.TrimSpace(*req.Stage)
	}
	if req.IsRead != nil {
		updates["is_read"] = *req.IsRead
	}
	if req.Summary != nil {
		updates["summary"] = strings.TrimSpace(*req.Summary)
	}

	if len(updates) > 0 {
		_ = a.DB.Model(lead).Updates(updates)
		_ = a.DB.Where("id = ?", id).First(lead)
	}

	return r.SendEnvelope(lead)
}

// MarkAllLeadsRead clears unread badges for all leads in the current organization.
func (a *App) MarkAllLeadsRead(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	_ = a.DB.Model(&models.Lead{}).Where("organization_id = ? AND is_read = false", orgID).Update("is_read", true)
	return r.SendEnvelope(map[string]any{"success": true})
}

// DeleteLead removes a lead record.
func (a *App) DeleteLead(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	id, err := parsePathUUID(r, "id", "lead")
	if err != nil {
		return nil
	}
	if err := a.DB.Where("id = ? AND organization_id = ?", id, orgID).Delete(&models.Lead{}).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to delete lead", nil, "")
	}
	return r.SendEnvelope(map[string]any{"deleted": true})
}
