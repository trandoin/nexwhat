package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// MasterCopilotAssist handles POST /api/copilot/assist — the unified, context-aware cross-platform AI Co-Pilot.
// Works across WhatsApp Forms, Templates & Campaigns, Inbox Replies, Chatbot Workflows, AI Agents, Leads & E-Commerce Hub.
func (a *App) MasterCopilotAssist(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		Prompt       string              `json:"prompt"`
		CurrentRoute string              `json:"current_route"`
		ContactID    string              `json:"contact_id"`
		History      []map[string]string `json:"history"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Please enter a request for Co-Pilot", nil, "")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// Gather full organization context across all NexWhat modules
	var ctxParts []string

	var org models.Organization
	if a.DB.Where("id = ?", orgID).First(&org).Error == nil && org.Name != "" {
		ctxParts = append(ctxParts, "Organization: "+org.Name)
	}

	// Default WhatsApp Account (needed for creating forms/templates)
	var defaultAccount models.WhatsAppAccount
	defaultAccountName := ""
	if a.DB.Where("organization_id = ?", orgID).Order("is_default_outgoing desc, created_at asc").First(&defaultAccount).Error == nil {
		defaultAccountName = defaultAccount.Name
		ctxParts = append(ctxParts, "WhatsApp Account: "+defaultAccountName)
	}

	// Vector RAG business facts
	if ragMatches := a.retrieveOrgRAGContext(ctx, orgID, prompt, 4); len(ragMatches) > 0 {
		lines := make([]string, 0, len(ragMatches))
		for _, m := range ragMatches {
			lines = append(lines, fmt.Sprintf("- [%s]: %s", m.DocumentTitle, m.Content))
		}
		ctxParts = append(ctxParts, "Business Knowledge Base (RAG):\n"+strings.Join(lines, "\n"))
	}

	// Active E-Commerce Hub products
	var products []models.CatalogProduct
	if a.DB.Where("organization_id = ? AND is_active = true", orgID).Order("updated_at desc").Limit(10).Find(&products).Error == nil && len(products) > 0 {
		lines := make([]string, 0, len(products))
		for _, p := range products {
			lines = append(lines, fmt.Sprintf("- %s (%s %.2f, SKU: %s)", p.Name, p.Currency, float64(p.Price)/100.0, p.RetailerID))
		}
		ctxParts = append(ctxParts, "E-Commerce Products:\n"+strings.Join(lines, "\n"))
	}

	// Existing WhatsApp Forms
	var forms []models.WhatsAppFlow
	if a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Limit(10).Find(&forms).Error == nil && len(forms) > 0 {
		lines := make([]string, 0, len(forms))
		for _, f := range forms {
			fid := f.MetaFlowID
			if fid == "" {
				fid = f.ID.String()
			}
			lines = append(lines, fmt.Sprintf("- Form \"%s\" (flow_id: %s, status: %s)", f.Name, fid, f.Status))
		}
		ctxParts = append(ctxParts, "Existing WhatsApp Forms:\n"+strings.Join(lines, "\n"))
	}

	// Existing AI Agents
	var agents []models.AIAgent
	if a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Limit(8).Find(&agents).Error == nil && len(agents) > 0 {
		lines := make([]string, 0, len(agents))
		for _, ag := range agents {
			lines = append(lines, fmt.Sprintf("- AI Agent \"%s\" (id: %s, status: %s): %s", ag.Name, ag.ID.String(), ag.Status, ag.Goal))
		}
		ctxParts = append(ctxParts, "Existing AI Agents:\n"+strings.Join(lines, "\n"))
	}

	// Recent Hot Leads
	var hotLeads []models.Lead
	if a.DB.Where("organization_id = ?", orgID).Order("last_activity_at desc").Limit(5).Find(&hotLeads).Error == nil && len(hotLeads) > 0 {
		lines := make([]string, 0, len(hotLeads))
		for _, l := range hotLeads {
			lines = append(lines, fmt.Sprintf("- %s (%s) [%s/%s]: %s", l.ContactName, l.PhoneNumber, l.IntentLevel, l.Stage, l.Summary))
		}
		ctxParts = append(ctxParts, "Recent Leads:\n"+strings.Join(lines, "\n"))
	}

	// Active Conversation context when user is in Inbox (/chat/:contactId)
	if req.ContactID != "" {
		if cid, err := uuid.Parse(req.ContactID); err == nil {
			var contact models.Contact
			if a.DB.Where("id = ? AND organization_id = ?", cid, orgID).First(&contact).Error == nil {
				var msgs []models.Message
				_ = a.DB.Where("organization_id = ? AND contact_id = ?", orgID, cid).Order("created_at desc").Limit(10).Find(&msgs)
				lines := make([]string, 0, len(msgs))
				for i := len(msgs) - 1; i >= 0; i-- {
					dir := "Customer"
					if msgs[i].Direction == models.DirectionOutgoing {
						dir = "Business"
					}
					lines = append(lines, fmt.Sprintf("%s: %s", dir, msgs[i].Content))
				}
				ctxParts = append(ctxParts, fmt.Sprintf("Active WhatsApp Chat with %s (%s):\n%s", contact.ProfileName, contact.PhoneNumber, strings.Join(lines, "\n")))
			}
		}
	}

	var histLines []string
	for _, h := range req.History {
		role := "User"
		if h["role"] == "assistant" {
			role = "Co-Pilot"
		}
		if t := strings.TrimSpace(h["text"]); t != "" {
			histLines = append(histLines, fmt.Sprintf("%s: %s", role, t))
		}
	}
	historyTranscript := "No previous turns in this session."
	if len(histLines) > 0 {
		historyTranscript = strings.Join(histLines, "\n")
	}
	systemPrompt := wrapSystemPromptWithGuardrails("NexWhat Master Co-Pilot", fmt.Sprintf(`You are **NexWhat Master Co-Pilot**, an inbuilt cross-platform AI assistant inside the NexWhat WhatsApp Business platform.
Current User Page: %s
Default WhatsApp Account: %s

=== LIVE ORGANIZATION CONTEXT ===
%s
=================================

MEMORY & CONTINUITY RULE:
- Always read the Previous Conversation History carefully and maintain full continuity with earlier user instructions, refinements, and already-executed actions.
- Never forget earlier requirements or ask for details the user already gave in previous turns.

You can help the user with ANY task across NexWhat AND propose 1-click executable actions!
Return STRICT JSON ONLY (no markdown fences) with this exact schema:
{
  "reply": "Clear, helpful, well-formatted response (use **bold** and bullet points).",
  "actions": [
    {
      "type": "create_whatsapp_form | apply_form_screens | insert_chat_reply | create_template | navigate",
      "label": "Short button label, e.g. 'Create WhatsApp Form' or 'Insert Reply'",
      "payload": { ... }
    }
  ]
}

Action payload schemas (include in "actions" ONLY when the user wants to create/apply/draft something):
1. "create_whatsapp_form" OR "apply_form_screens":
   {
     "name": "Form Name",
     "category": "LEAD_GENERATION | APPOINTMENT_BOOKING | SURVEY | CONTACT_US | OTHER",
     "whatsapp_account": "%s",
     "screens": [
       {
         "id": "SCREEN_ONE",
         "title": "Screen Title",
         "terminal": true,
         "layout": {
           "type": "SingleColumnLayout",
           "children": [
             { "type": "TextHeading", "text": "Heading" },
             { "type": "TextInput", "name": "full_name", "label": "Your Name", "input-type": "text", "required": true },
             { "type": "Dropdown", "name": "service", "label": "Select Service", "data-source": [{"id": "opt1", "title": "Option 1"}] },
             { "type": "DatePicker", "name": "preferred_date", "label": "Preferred Date" },
             { "type": "Footer", "label": "Submit", "on-click-action": { "name": "complete", "payload": {} } }
           ]
         }
       }
     ]
   }
   (Use "apply_form_screens" if user is on /flows and wants to populate the open form editor, or "create_whatsapp_form" to create a brand new form!)
2. "insert_chat_reply" (when on /chat or asked to draft a customer reply):
   { "text": "Ready-to-send WhatsApp message with *bold* formatting" }
3. "create_template" (when asked to write a WhatsApp Template / Campaign message):
   {
     "name": "lowercase_underscore_name",
     "category": "MARKETING | UTILITY",
     "language": "en",
     "header_text": "Optional short header",
     "body_text": "Template body with {{1}} variables",
     "footer_text": "Optional footer"
   }
4. "navigate":
   { "path": "/leads | /integrations | /ecommerce | /flows | /chatbot/flows | /agents | /templates | /campaigns" }`,
		req.CurrentRoute, defaultAccountName, strings.Join(ctxParts, "\n\n"), defaultAccountName))

	userPrompt := fmt.Sprintf("=== PREVIOUS CONVERSATION HISTORY ===\n%s\n=====================================\n\nCurrent User Request: %s", historyTranscript, prompt)

	raw, err := a.callAgentLLM(ctx, orgID, systemPrompt, userPrompt, true)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "Co-Pilot AI is temporarily unavailable: "+err.Error(), nil, "")
	}

	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed struct {
		Reply   string           `json:"reply"`
		Actions []map[string]any `json:"actions"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil || strings.TrimSpace(parsed.Reply) == "" {
		// Graceful fallback if LLM returned plain text
		safeReply, _ := applyOutboundGuardrails("NexWhat Master Co-Pilot", raw)
		return r.SendEnvelope(map[string]any{
			"reply":   safeReply,
			"actions": []any{},
		})
	}

	safeReply, _ := applyOutboundGuardrails("NexWhat Master Co-Pilot", parsed.Reply)
	if parsed.Actions == nil {
		parsed.Actions = []map[string]any{}
	}

	return r.SendEnvelope(map[string]any{
		"reply":   safeReply,
		"actions": parsed.Actions,
	})
}
