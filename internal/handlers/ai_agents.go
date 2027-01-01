package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/flowgraph"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// AgentPlaybookStep defines a single instruction or conditional step in an Agent's Playbook.
type AgentPlaybookStep struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // ask, do, conditional, handover
	Condition string `json:"condition,omitempty"`
	Title     string `json:"title"`
	Detail    string `json:"detail,omitempty"`
}

// AgentFieldDef defines a structured piece of data the agent should extract from conversations.
type AgentFieldDef struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Type        string `json:"type"` // text, phone, email, number, date
	PromptHint  string `json:"prompt_hint,omitempty"`
	Required    bool   `json:"required"`
}

// BuilderChatTurn stores a single turn of the Agent Studio AI Builder conversation in PostgreSQL.
type BuilderChatTurn struct {
	Instruction string `json:"instruction"`
	Action      string `json:"action"` // answer, propose_change, applied, discarded
	Reply       string `json:"reply"`
	Summary     string `json:"summary,omitempty"`
	Time        string `json:"time"`
}

// AgentPlaybook is the structured JSON stored in AIAgent.Playbook.
type AgentPlaybook struct {
	Goal            string              `json:"goal"`
	Steps           []AgentPlaybookStep `json:"steps"`
	FieldsToExtract []AgentFieldDef     `json:"fields_to_extract"`
	Limits          []string            `json:"limits"`
	Tone            string              `json:"tone"`            // formal, warm, casual
	ReplyLength     string              `json:"reply_length"`    // short, balanced, detailed
	ActivationMode  string              `json:"activation_mode"` // chatbot (default: triggered via Chatbot Workflow) | direct (replies to all messages)
	HandoverRules   []string            `json:"handover_rules"`
	Greeting        string              `json:"greeting"`
	BuilderChat     []BuilderChatTurn   `json:"builder_chat,omitempty"`
}

func defaultPlaybookFromBrief(brief string) (string, AgentPlaybook) {
	lower := strings.ToLower(brief)
	name := "WhatsApp Sales & Support Assistant"
	goal := strings.TrimSpace(brief)
	if goal == "" {
		goal = "Assist incoming WhatsApp customers, answer product/service questions, collect contact details, and hand over complex requests to a human."
	}

	fields := []AgentFieldDef{
		{Key: "customer_name", Label: "Customer Name", Type: "text", PromptHint: "What is your name?", Required: true},
		{Key: "mobile_number", Label: "Mobile Number", Type: "phone", PromptHint: "What is your mobile number?", Required: true},
		{Key: "requirement", Label: "Requirement", Type: "text", PromptHint: "What are you looking for?", Required: true},
	}

	switch {
	case strings.Contains(lower, "real estate") || strings.Contains(lower, "flat") || strings.Contains(lower, "property"):
		name = "Real Estate Enquiry Assistant"
		fields = []AgentFieldDef{
			{Key: "customer_name", Label: "Customer Name", Type: "text", PromptHint: "May I know your name?", Required: true},
			{Key: "flat_size", Label: "Flat / Property Type", Type: "text", PromptHint: "Are you looking for 2 BHK, 3 BHK, or a plot?", Required: true},
			{Key: "budget", Label: "Budget", Type: "text", PromptHint: "What is your approximate budget?", Required: true},
			{Key: "visit_date", Label: "Preferred Site Visit", Type: "date", PromptHint: "When would you like to schedule a site visit?", Required: false},
		}
	case strings.Contains(lower, "clinic") || strings.Contains(lower, "doctor") || strings.Contains(lower, "dental") || strings.Contains(lower, "hospital"):
		name = "Clinic Appointment Assistant"
		fields = []AgentFieldDef{
			{Key: "patient_name", Label: "Patient Name", Type: "text", PromptHint: "What is the patient's full name?", Required: true},
			{Key: "mobile_number", Label: "Mobile Number", Type: "phone", PromptHint: "What is your contact number?", Required: true},
			{Key: "preferred_slot", Label: "Preferred Slot", Type: "text", PromptHint: "Which day and time slot works best?", Required: true},
		}
	case strings.Contains(lower, "coach") || strings.Contains(lower, "course") || strings.Contains(lower, "class") || strings.Contains(lower, "school"):
		name = "Admissions & Coaching Counsellor"
		fields = []AgentFieldDef{
			{Key: "student_name", Label: "Student Name", Type: "text", PromptHint: "What is the student's name?", Required: true},
			{Key: "course_interest", Label: "Course / Class", Type: "text", PromptHint: "Which course or batch are you interested in?", Required: true},
			{Key: "mobile_number", Label: "Phone Number", Type: "phone", PromptHint: "Please share your WhatsApp/phone number.", Required: true},
		}
	case strings.Contains(lower, "toy") || strings.Contains(lower, "d2c") || strings.Contains(lower, "store") || strings.Contains(lower, "shop") || strings.Contains(lower, "ecommerce") || strings.Contains(lower, "order"):
		name = "D2C Store & Order Assistant"
		fields = []AgentFieldDef{
			{Key: "customer_name", Label: "Customer Name", Type: "text", PromptHint: "What is your name?", Required: true},
			{Key: "product_interest", Label: "Product Interest", Type: "text", PromptHint: "Which product or category are you looking for?", Required: true},
			{Key: "delivery_address", Label: "Delivery Address", Type: "text", PromptHint: "What is your delivery city / pincode?", Required: false},
		}
	}

	fieldLabels := make([]string, 0, len(fields))
	for _, f := range fields {
		fieldLabels = append(fieldLabels, f.Label)
	}

	pb := AgentPlaybook{
		Goal: goal,
		Greeting: fmt.Sprintf("Hi! Welcome to %s. How can I help you today?", name),
		Steps: []AgentPlaybookStep{
			{ID: "step_1", Kind: "do", Title: "Greet the customer warmly and understand their request", Detail: "Keep the first reply concise and friendly."},
			{ID: "step_2", Kind: "ask", Title: "Collect key details: " + strings.Join(fieldLabels, ", "), Detail: "Ask naturally one or two questions at a time without overwhelming the user."},
			{ID: "step_3", Kind: "conditional", Condition: "customer asks about pricing, catalog, or availability", Title: "Share accurate details from Knowledge Library and recommend the best option"},
			{ID: "step_4", Kind: "handover", Condition: "customer asks for a custom quote, discount, refund, or human agent", Title: "Hand over smoothly to a human team member in Conversations"},
		},
		FieldsToExtract: fields,
		Limits: []string{
			"Never promise discounts or timelines not explicitly stated in the business knowledge base",
			"Never fabricate order statuses, prices, or policy terms",
			"Immediately stop messaging if the customer replies STOP or asks to opt out",
		},
		Tone:        "warm",
		ReplyLength: "balanced",
		HandoverRules: []string{
			"Customer asks for a custom order, refund, or complex support",
			"Customer explicitly asks to speak with a human agent",
		},
	}

	return name, pb
}

// resolveOrgLLMConfig finds the best available LLM provider & API key for an organization.
func (a *App) resolveOrgLLMConfig(orgID uuid.UUID, preferWorkflowModel bool) (provider, model, apiKey string) {
	if orgID != uuid.Nil {
		var settings models.ChatbotSettings
		if err := a.DB.Where("organization_id = ?", orgID).First(&settings).Error; err == nil {
			if settings.AI.APIKey != "" {
				p := strings.ToLower(string(settings.AI.Provider))
				m := settings.AI.Model
				if m == "" {
					switch p {
					case "google", "gemini":
						m = "gemini-2.5-flash"
					case "anthropic":
						m = "claude-3-5-sonnet-latest"
					default:
						p = "openai"
						m = "gpt-4o-mini"
					}
				}
				return p, m, settings.AI.APIKey
			}
		}
	}

	pCfg, _ := a.getEffectivePlatformAIConfig()
	selectedModel := pCfg.DefaultModel
	if preferWorkflowModel && pCfg.WorkflowModel != "" {
		selectedModel = pCfg.WorkflowModel
	}

	switch pCfg.Provider {
	case "vertex":
		if pCfg.VertexProjectID != "" {
			if selectedModel == "" {
				selectedModel = "gemini-3.1-flash-lite-preview"
			}
			return "vertex", selectedModel, "vertex-sa"
		}
	case "google", "gemini":
		if pCfg.GoogleAPIKey != "" {
			if selectedModel == "" {
				selectedModel = "gemini-2.5-flash"
			}
			return "google", selectedModel, pCfg.GoogleAPIKey
		}
	case "openai":
		if pCfg.OpenAIAPIKey != "" {
			if selectedModel == "" {
				selectedModel = "gpt-4o-mini"
			}
			return "openai", selectedModel, pCfg.OpenAIAPIKey
		}
	case "anthropic":
		if pCfg.AnthropicAPIKey != "" {
			if selectedModel == "" {
				selectedModel = "claude-3-5-sonnet-latest"
			}
			return "anthropic", selectedModel, pCfg.AnthropicAPIKey
		}
	}

	// Graceful fallback chain if primary provider isn't configured
	if pCfg.VertexProjectID != "" {
		return "vertex", selectedModel, "vertex-sa"
	}
	if pCfg.GoogleAPIKey != "" {
		return "google", "gemini-2.5-flash", pCfg.GoogleAPIKey
	}
	if pCfg.OpenAIAPIKey != "" {
		return "openai", "gpt-4o-mini", pCfg.OpenAIAPIKey
	}
	if pCfg.AnthropicAPIKey != "" {
		return "anthropic", "claude-3-5-sonnet-latest", pCfg.AnthropicAPIKey
	}
	return "", "", ""
}

// callAgentLLM executes a prompt against Vertex AI, Gemini, OpenAI, or Anthropic and returns the text response.
func (a *App) callAgentLLM(ctx context.Context, orgID uuid.UUID, systemPrompt, userPrompt string, expectJSON bool) (string, error) {
	provider, model, apiKey := a.resolveOrgLLMConfig(orgID, expectJSON)
	if apiKey == "" {
		return "", fmt.Errorf("no AI provider key configured")
	}

	client := &http.Client{Timeout: 35 * time.Second}

	switch provider {
	case "vertex":
		return a.callVertexAI(ctx, model, systemPrompt, userPrompt, expectJSON)

	case "google", "gemini":
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
		genCfg := map[string]any{"temperature": 0.3, "maxOutputTokens": 2048}
		if expectJSON {
			genCfg["responseMimeType"] = "application/json"
		}
		payload := map[string]any{
			"systemInstruction": map[string]any{
				"parts": []map[string]string{{"text": systemPrompt}},
			},
			"contents": []map[string]any{
				{"role": "user", "parts": []map[string]string{{"text": userPrompt}}},
			},
			"generationConfig": genCfg,
		}
		bodyBytes, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("gemini error (%d): %s", resp.StatusCode, string(raw))
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
			return "", fmt.Errorf("empty gemini response")
		}
		return parsed.Candidates[0].Content.Parts[0].Text, nil

	case "anthropic":
		payload := map[string]any{
			"model":      model,
			"max_tokens": 2048,
			"system":     systemPrompt,
			"messages":   []map[string]string{{"role": "user", "content": userPrompt}},
		}
		bodyBytes, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("anthropic error (%d): %s", resp.StatusCode, string(raw))
		}
		var parsed struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Content) == 0 {
			return "", fmt.Errorf("empty anthropic response")
		}
		return parsed.Content[0].Text, nil

	default: // OpenAI
		payload := map[string]any{
			"model": model,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
			"temperature": 0.3,
		}
		if expectJSON {
			payload["response_format"] = map[string]string{"type": "json_object"}
		}
		bodyBytes, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("openai error (%d): %s", resp.StatusCode, string(raw))
		}
		var parsed struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
			return "", fmt.Errorf("empty openai response")
		}
		return parsed.Choices[0].Message.Content, nil
	}
}

func extractJSONBlock(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}

func playbookToJSONB(pb AgentPlaybook) models.JSONB {
	b, _ := json.Marshal(pb)
	var out models.JSONB
	_ = json.Unmarshal(b, &out)
	return out
}

func jsonbToPlaybook(raw models.JSONB) AgentPlaybook {
	var pb AgentPlaybook
	if raw == nil {
		return pb
	}
	b, _ := json.Marshal(raw)
	_ = json.Unmarshal(b, &pb)
	return pb
}

// ListAIAgents returns all AI Agents for the current organization.
func (a *App) ListAIAgents(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var agents []models.AIAgent
	if err := a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Find(&agents).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to load agents", nil, "")
	}

	return r.SendEnvelope(map[string]any{
		"agents": agents,
		"total":  len(agents),
	})
}

// GetAIAgent returns a single AI Agent by ID.
func (a *App) GetAIAgent(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	return r.SendEnvelope(agent)
}

// CreateAIAgent creates a new AI Agent directly.
func (a *App) CreateAIAgent(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		Name            string             `json:"name"`
		Description     string             `json:"description"`
		Goal            string             `json:"goal"`
		WhatsAppAccount string             `json:"whatsapp_account"`
		Playbook        *AgentPlaybook     `json:"playbook"`
		KnowledgeIDs    models.StringArray `json:"knowledge_ids"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	name := strings.TrimSpace(req.Name)
	var pb AgentPlaybook
	if req.Playbook != nil {
		pb = *req.Playbook
	} else {
		genName, genPB := defaultPlaybookFromBrief(req.Goal)
		if name == "" {
			name = genName
		}
		pb = genPB
	}
	if name == "" {
		name = "New AI Agent"
	}

	agent := models.AIAgent{
		OrganizationID:  orgID,
		WhatsAppAccount: req.WhatsAppAccount,
		Name:            name,
		Status:          "draft",
		Description:     req.Description,
		Goal:            pb.Goal,
		Playbook:        playbookToJSONB(pb),
		KnowledgeIDs:    req.KnowledgeIDs,
		Version:         1,
		CreatedByID:     &userID,
		UpdatedByID:     &userID,
	}

	if err := a.DB.Create(&agent).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create AI agent", nil, "")
	}

	return r.SendEnvelope(agent)
}

// UpdateAIAgent updates an existing AI Agent's metadata, playbook, knowledge, or status.
func (a *App) UpdateAIAgent(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	var req struct {
		Name            *string             `json:"name"`
		Description     *string             `json:"description"`
		Goal            *string             `json:"goal"`
		WhatsAppAccount *string             `json:"whatsapp_account"`
		Status          *string             `json:"status"`
		Playbook        *AgentPlaybook      `json:"playbook"`
		KnowledgeIDs    *models.StringArray `json:"knowledge_ids"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	updates := map[string]any{
		"updated_by_id": userID,
		"version":       agent.Version + 1,
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Goal != nil {
		updates["goal"] = *req.Goal
	}
	if req.WhatsAppAccount != nil {
		updates["whats_app_account"] = *req.WhatsAppAccount
	}
	if req.Status != nil && (*req.Status == "draft" || *req.Status == "live" || *req.Status == "paused") {
		updates["status"] = *req.Status
	}
	if req.Playbook != nil {
		updates["playbook"] = playbookToJSONB(*req.Playbook)
		if req.Playbook.Goal != "" {
			updates["goal"] = req.Playbook.Goal
		}
	}
	if req.KnowledgeIDs != nil {
		updates["knowledge_ids"] = *req.KnowledgeIDs
	}

	if err := a.DB.Model(agent).Updates(updates).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to update AI agent", nil, "")
	}

	_ = a.DB.Where("id = ?", id).First(agent)
	return r.SendEnvelope(agent)
}

// DeleteAIAgent removes an AI Agent.
func (a *App) DeleteAIAgent(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	if err := a.DB.Delete(agent).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to delete AI agent", nil, "")
	}

	return r.SendEnvelope(map[string]any{"deleted": true})
}

// GenerateAIAgentFromPrompt turns a plain-English business brief into a ready-to-use AI Agent Playbook.
func (a *App) GenerateAIAgentFromPrompt(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		Prompt          string `json:"prompt"`
		WhatsAppAccount string `json:"whatsapp_account"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	brief := strings.TrimSpace(req.Prompt)
	if brief == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Please describe what your agent should do", nil, "")
	}

	name, pb := defaultPlaybookFromBrief(brief)

	systemPrompt := `You are an expert WhatsApp Business AI Agent Architect. Given a business brief, return STRICT JSON (no markdown) with this exact schema:
{
  "name": "Short descriptive agent name (2-4 words)",
  "description": "One sentence summary of what the agent handles",
  "playbook": {
    "goal": "Clear mission statement",
    "greeting": "Friendly opening WhatsApp message",
    "steps": [
      {"id": "step_1", "kind": "do|ask|conditional|handover", "condition": "optional condition for conditional/handover", "title": "Short action title", "detail": "How to execute"}
    ],
    "fields_to_extract": [
      {"key": "snake_case_key", "label": "Human Label", "type": "text|phone|email|number|date", "prompt_hint": "How to ask naturally", "required": true}
    ],
    "limits": ["Strict guardrail rule 1", "Strict guardrail rule 2"],
    "tone": "warm",
    "reply_length": "balanced",
    "handover_rules": ["When to escalate to a human agent"]
  }
}`

	if llmResp, llmErr := a.callAgentLLM(r.RequestCtx, orgID, systemPrompt, "Business brief: "+brief, true); llmErr == nil {
		var parsed struct {
			Name        string        `json:"name"`
			Description string        `json:"description"`
			Playbook    AgentPlaybook `json:"playbook"`
		}
		if json.Unmarshal([]byte(extractJSONBlock(llmResp)), &parsed) == nil && parsed.Name != "" && len(parsed.Playbook.Steps) > 0 {
			name = parsed.Name
			pb = parsed.Playbook
			if parsed.Description != "" && pb.Goal == "" {
				pb.Goal = parsed.Description
			}
		}
	}

	// Default to org's first WhatsApp account if none provided
	waAccount := strings.TrimSpace(req.WhatsAppAccount)
	if waAccount == "" {
		var acc models.WhatsAppAccount
		if err := a.DB.Where("organization_id = ?", orgID).First(&acc).Error; err == nil {
			waAccount = acc.Name
		}
	}

	agent := models.AIAgent{
		OrganizationID:  orgID,
		WhatsAppAccount: waAccount,
		Name:            name,
		Status:          "draft",
		Description:     pb.Goal,
		Goal:            pb.Goal,
		Playbook:        playbookToJSONB(pb),
		KnowledgeIDs:    models.StringArray{},
		Version:         1,
		CreatedByID:     &userID,
		UpdatedByID:     &userID,
	}

	if err := a.DB.Create(&agent).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to save generated agent", nil, "")
	}

	return r.SendEnvelope(agent)
}

// RefineAIAgentPlaybook handles the conversational AI Builder chat (answers questions directly, proposes changes for user approval before saving).
func (a *App) RefineAIAgentPlaybook(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	var req struct {
		Instruction string              `json:"instruction"`
		Preview     bool                `json:"preview"`
		History     []map[string]string `json:"history"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	instruction := strings.TrimSpace(req.Instruction)
	if instruction == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Message is required", nil, "")
	}

	currentPB := jsonbToPlaybook(agent.Playbook)
	if currentPB.ActivationMode == "" {
		currentPB.ActivationMode = "chatbot"
	}
	curJSON, _ := json.Marshal(currentPB)
	histJSON, _ := json.Marshal(req.History)

	// Pull per-business Vector RAG Knowledge Base context so the AI Builder knows the real business offerings
	var kbContextParts []string
	if ragMatches := a.retrieveOrgRAGContext(r.RequestCtx, orgID, instruction+" services products pricing about", 4); len(ragMatches) > 0 {
		for _, m := range ragMatches {
			kbContextParts = append(kbContextParts, fmt.Sprintf("[%s]: %s", m.DocumentTitle, m.Content))
		}
	}
	kbContext := strings.Join(kbContextParts, "\n")
	if kbContext == "" {
		kbContext = "No business documents indexed yet."
	}

	action := "propose_change"
	reply := ""
	summary := "Proposed playbook update based on your request."
	proposedPB := currentPB

	systemPrompt := `You are NexWhat AI Builder Co-Pilot helping a business owner design and refine their WhatsApp AI Agent.
Think carefully about the user's true intent using the Business Knowledge Base, Current Playbook, and Conversation History before deciding what to do:

1. If the user is ASKING A QUESTION, exploring ideas, or their intent is unclear/ambiguous -> set "action": "answer". Give a clear, helpful, business-aware answer (or ask 1 brief clarifying question) in "reply" WITHOUT modifying the playbook.
   - Note on activation_mode: "chatbot" means the agent starts when a customer chooses it in a Chatbot Workflow menu (Transfer -> AI Agent); "direct" means it replies automatically to all incoming WhatsApp messages.
2. If the user clearly wants to CHANGE, ADD, REMOVE, or ALIGN the agent with their business -> set "action": "propose_change".
   - Explain clearly in "reply" WHAT you are proposing to change and WHY it fits their business (use bullet points if multiple changes), and ask them to click "Approve & Apply".
   - Put a concise 1-sentence summary in "summary" and return the complete updated AgentPlaybook in "playbook" (using real offerings/facts from the Business Knowledge Base whenever relevant).

Return STRICT JSON (no markdown):
{
  "action": "answer" | "propose_change",
  "reply": "Thoughtful conversational response or bulleted explanation of proposed changes",
  "summary": "Short 1-sentence summary (for propose_change)",
  "playbook": { ...complete AgentPlaybook object... }
}`
	userPrompt := fmt.Sprintf("Agent Name: %s\nStatus: %s\n\nBusiness Knowledge Base:\n%s\n\nCurrent Playbook:\n%s\n\nRecent Builder Chat History:\n%s\n\nLatest User Message:\n%s",
		agent.Name, agent.Status, kbContext, string(curJSON), string(histJSON), instruction)

	if llmResp, llmErr := a.callAgentLLM(r.RequestCtx, orgID, systemPrompt, userPrompt, true); llmErr == nil {
		var parsed struct {
			Action   string        `json:"action"`
			Reply    string        `json:"reply"`
			Summary  string        `json:"summary"`
			Playbook AgentPlaybook `json:"playbook"`
		}
		if json.Unmarshal([]byte(extractJSONBlock(llmResp)), &parsed) == nil {
			if strings.EqualFold(parsed.Action, "answer") {
				action = "answer"
				reply = strings.TrimSpace(parsed.Reply)
				if reply == "" {
					reply = "Here is how your agent is currently configured."
				}
			} else if len(parsed.Playbook.Steps) > 0 {
				action = "propose_change"
				proposedPB = parsed.Playbook
				if proposedPB.ActivationMode == "" {
					proposedPB.ActivationMode = currentPB.ActivationMode
				}
				if parsed.Summary != "" {
					summary = parsed.Summary
				}
				reply = strings.TrimSpace(parsed.Reply)
				if reply == "" {
					reply = summary
				}
			}
		}
	} else {
		// Deterministic fallback when LLM is unavailable
		lower := strings.ToLower(instruction)
		isQuestion := strings.HasSuffix(lower, "?") ||
			strings.HasPrefix(lower, "how ") ||
			strings.HasPrefix(lower, "what ") ||
			strings.HasPrefix(lower, "why ") ||
			strings.HasPrefix(lower, "when ") ||
			strings.HasPrefix(lower, "does ") ||
			strings.HasPrefix(lower, "can ")
		if isQuestion {
			action = "answer"
			if currentPB.ActivationMode == "direct" {
				reply = fmt.Sprintf("%s is set to Direct mode — it automatically replies to incoming WhatsApp messages. You can switch it to 'Via Chatbot' in the top bar so it only starts when a customer chooses it in a Chatbot Workflow.", agent.Name)
			} else {
				reply = fmt.Sprintf("%s is bound to Chatbot mode — it starts when a customer selects it or reaches a 'Transfer to AI Agent' step in your Chatbot Workflow. You can also switch it to 'Direct' mode in the top bar if you want it to reply to all messages directly.", agent.Name)
			}
		} else {
			if strings.Contains(lower, "short") {
				proposedPB.ReplyLength = "short"
				summary = "Update reply length to Short."
			}
			if strings.Contains(lower, "formal") {
				proposedPB.Tone = "formal"
				summary = "Update tone to Formal."
			} else if strings.Contains(lower, "casual") {
				proposedPB.Tone = "casual"
				summary = "Update tone to Casual."
			}
			if strings.Contains(lower, "direct") {
				proposedPB.ActivationMode = "direct"
				summary = "Switch agent activation mode to Direct (all messages)."
			} else if strings.Contains(lower, "chatbot") || strings.Contains(lower, "workflow") {
				proposedPB.ActivationMode = "chatbot"
				summary = "Bind agent activation mode to Chatbot Workflows."
			}
			reply = "I've prepared this update: " + summary + " Click Approve & Apply to save it."
		}
	}

	// Persist Builder Chat turn into PostgreSQL so every agent permanently remembers its chat history across devices
	nowLabel := time.Now().Format("03:04 PM")
	currentPB.BuilderChat = append(currentPB.BuilderChat, BuilderChatTurn{
		Instruction: instruction,
		Action:      action,
		Reply:       reply,
		Summary:     summary,
		Time:        nowLabel,
	})
	if len(currentPB.BuilderChat) > 30 {
		currentPB.BuilderChat = currentPB.BuilderChat[len(currentPB.BuilderChat)-30:]
	}
	proposedPB.BuilderChat = currentPB.BuilderChat

	// Answer-only turn OR preview-before-approval turn: persist chat history ONLY (do not bump version or mutate playbook config)
	if action == "answer" {
		_ = a.DB.Model(agent).Update("playbook", playbookToJSONB(currentPB))
		return r.SendEnvelope(map[string]any{
			"action": "answer",
			"reply":  reply,
			"agent":  agent,
		})
	}
	if req.Preview {
		_ = a.DB.Model(agent).Update("playbook", playbookToJSONB(currentPB))
		return r.SendEnvelope(map[string]any{
			"action":            "propose_change",
			"reply":             reply,
			"summary":           summary,
			"proposed_playbook": proposedPB,
			"agent":             agent,
		})
	}

	newVersion := agent.Version + 1
	updates := map[string]any{
		"playbook":      playbookToJSONB(proposedPB),
		"goal":          proposedPB.Goal,
		"version":       newVersion,
		"updated_by_id": userID,
	}
	if err := a.DB.Model(agent).Updates(updates).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to update playbook", nil, "")
	}
	_ = a.DB.Where("id = ?", id).First(agent)

	return r.SendEnvelope(map[string]any{
		"action":  "applied",
		"reply":   reply,
		"summary": summary,
		"agent":   agent,
	})
}

// SimulateAIAgentChat powers the live split-screen "Try" WhatsApp simulator inside Agent Studio.
func (a *App) SimulateAIAgentChat(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	var req struct {
		Message     string              `json:"message"`
		History     []map[string]string `json:"history"`
		FoundFields map[string]string   `json:"found_fields"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	pb := jsonbToPlaybook(agent.Playbook)
	found := map[string]string{}
	for k, v := range req.FoundFields {
		if strings.TrimSpace(v) != "" {
			found[k] = v
		}
	}

	reply, updatedFields, handover, handoverReason := a.runAgentTurn(r.RequestCtx, orgID, agent, pb, req.History, req.Message, found)

	return r.SendEnvelope(map[string]any{
		"reply":             reply,
		"found_fields":      updatedFields,
		"handover":          handover,
		"handover_reason":   handoverReason,
		"agent_version":     agent.Version,
	})
}

var (
	emailExtractRe = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	phoneExtractRe = regexp.MustCompile(`(?:\+?\d[\d\s\-]{8,14}\d)`)
)

// runAgentTurn executes one conversational turn for either the simulator or live WhatsApp runtime.
func (a *App) runAgentTurn(
	ctx context.Context,
	orgID uuid.UUID,
	agent *models.AIAgent,
	pb AgentPlaybook,
	history []map[string]string,
	userMsg string,
	found map[string]string,
) (reply string, updatedFields map[string]string, handover bool, handoverReason string) {
	updatedFields = map[string]string{}
	for k, v := range found {
		updatedFields[k] = v
	}

	// Layers 1 & 2: Input sanitization, secret redaction, prompt-injection firewall, and identity probe guard
	inGuard := applyInboundGuardrails(agent.Name, userMsg)
	if inGuard.ShortCircuit {
		safeReply, _ := applyOutboundGuardrails(agent.Name, inGuard.ShortCircuitText)
		return safeReply, updatedFields, false, ""
	}
	userMsg = inGuard.SanitizedInput

	msgLower := strings.ToLower(strings.TrimSpace(userMsg))

	// Always-on human handover check
	if strings.Contains(msgLower, "human") || strings.Contains(msgLower, "real person") ||
		strings.Contains(msgLower, "refund") || strings.Contains(msgLower, "complaint") ||
		strings.Contains(msgLower, "custom order") || strings.Contains(msgLower, "talk to agent") {
		return "I've notified our team and handed this conversation over to a human specialist. Someone will be with you shortly!", updatedFields, true, "Customer requested human assistance / complex support"
	}

	// Load attached Knowledge Library content (AIContext records) + Per-Business Vector RAG chunks
	var knowledgeSnippets []string
	if len(agent.KnowledgeIDs) > 0 {
		var contexts []models.AIContext
		if err := a.DB.Where("organization_id = ? AND id IN ?", orgID, []string(agent.KnowledgeIDs)).Find(&contexts).Error; err == nil {
			for _, c := range contexts {
				if strings.TrimSpace(c.StaticContent) != "" {
					knowledgeSnippets = append(knowledgeSnippets, fmt.Sprintf("[%s]: %s", c.Name, c.StaticContent))
				}
			}
		}
	}
	// Per-business Vector RAG retrieval from uploaded PDFs, docs, and URLs
	if ragMatches := a.retrieveOrgRAGContext(ctx, orgID, userMsg, 5); len(ragMatches) > 0 {
		for _, m := range ragMatches {
			knowledgeSnippets = append(knowledgeSnippets, fmt.Sprintf("[Doc: %s | Relevance %.2f]: %s", m.DocumentTitle, m.Score, m.Content))
		}
	}
	// Auto-link E-Commerce Hub catalog products so AI Agents can recommend products & prices in chat
	var hubProducts []models.CatalogProduct
	if err := a.DB.Where("organization_id = ? AND is_active = true", orgID).Order("updated_at desc").Limit(15).Find(&hubProducts).Error; err == nil && len(hubProducts) > 0 {
		var prodLines []string
		for _, p := range hubProducts {
			line := fmt.Sprintf("- %s (%s %.2f, SKU: %s)", p.Name, p.Currency, float64(p.Price)/100.0, p.RetailerID)
			if p.Description != "" {
				d := p.Description
				if len(d) > 90 {
					d = d[:87] + "..."
				}
				line += " — " + d
			}
			prodLines = append(prodLines, line)
		}
		knowledgeSnippets = append(knowledgeSnippets, "[E-Commerce Hub Products]:\n"+strings.Join(prodLines, "\n"))
	}

	pbJSON, _ := json.Marshal(pb)
	histJSON, _ := json.Marshal(history)
	foundJSON, _ := json.Marshal(updatedFields)

	systemPrompt := wrapSystemPromptWithGuardrails(agent.Name, fmt.Sprintf(`You are "NexWhat AI", acting as "%s", a WhatsApp Business AI Agent.
Follow this Playbook strictly:
%s

Knowledge Base:
%s

Tone: %s | Reply length: %s
Already extracted customer fields: %s

WhatsApp Formatting Rules (CRITICAL):
- Format replies specifically for WhatsApp mobile readability.
- Use short scannable paragraphs separated by a blank line (\n\n).
- Use WhatsApp *bold* (single asterisk, NEVER **double asterisks** or # headings) for key services, prices, or highlights.
- When listing 2 or more services, options, or details, use clean bullet points (• Item).
- Put your closing question on its own separate line at the end so it is easy to read and reply to.

Return STRICT JSON (no markdown):
{
  "reply": "Your cleanly formatted WhatsApp reply to the customer",
  "extracted_fields": {"field_key": "value_if_mentioned_by_user"},
  "handover": false,
  "handover_reason": ""
}`, agent.Name, string(pbJSON), strings.Join(knowledgeSnippets, "\n"), pb.Tone, pb.ReplyLength, string(foundJSON)))

	userPrompt := fmt.Sprintf("Recent history: %s\n\nLatest customer message: %s", string(histJSON), userMsg)

	llmResp, llmErr := a.callAgentLLM(ctx, orgID, systemPrompt, userPrompt, true)
	if llmErr != nil {
		a.Log.Warn("AI Agent LLM call failed, using deterministic fallback", "error", llmErr, "agent", agent.Name)
	} else {
		var parsed struct {
			Reply           string            `json:"reply"`
			ExtractedFields map[string]string `json:"extracted_fields"`
			Handover        bool              `json:"handover"`
			HandoverReason  string            `json:"handover_reason"`
		}
		if json.Unmarshal([]byte(extractJSONBlock(llmResp)), &parsed) == nil && parsed.Reply != "" {
			for k, v := range parsed.ExtractedFields {
				if strings.TrimSpace(v) != "" {
					updatedFields[k] = strings.TrimSpace(v)
				}
			}
			// Layers 6, 7 & 8: Post-generation brand/vendor scrubber, policy safety & eval scoring
			safeReply, _ := applyOutboundGuardrails(agent.Name, parsed.Reply)
			return safeReply, updatedFields, parsed.Handover, parsed.HandoverReason
		}
	}

	// Deterministic fallback if no LLM API key is configured on the server/org yet
	if email := emailExtractRe.FindString(userMsg); email != "" {
		updatedFields["email"] = email
	}
	if phone := phoneExtractRe.FindString(userMsg); phone != "" {
		updatedFields["mobile_number"] = strings.TrimSpace(phone)
	}

	// If this is a greeting, send greeting + first missing field question
	if len(history) == 0 && (msgLower == "hi" || msgLower == "hello" || msgLower == "hey" || msgLower == "start") {
		greeting := pb.Greeting
		if greeting == "" {
			greeting = fmt.Sprintf("Hi! Welcome to %s. How can I help you today?", agent.Name)
		}
		return greeting, updatedFields, false, ""
	}

	// Ask for next missing required field (capture at most 1 text field per turn in fallback mode)
	capturedOne := false
	for _, f := range pb.FieldsToExtract {
		if f.Required && updatedFields[f.Key] == "" {
			if !capturedOne && len(history) >= 1 && f.Type == "text" && len(userMsg) > 1 && len(userMsg) < 120 && !strings.Contains(msgLower, "?") {
				updatedFields[f.Key] = strings.TrimSpace(userMsg)
				capturedOne = true
				continue
			}
			q := f.PromptHint
			if q == "" {
				q = fmt.Sprintf("Could you please share your %s?", f.Label)
			}
			return fmt.Sprintf("Thanks! %s", q), updatedFields, false, ""
		}
	}

	return fmt.Sprintf("Thank you! I have noted all your details and our %s team is ready to assist you further. Would you like to confirm or ask anything else?", agent.Name), updatedFields, false, ""
}

// ConvertAgentToFlow converts an AI Agent's Playbook into a real v2 ChatbotFlow graph.
func (a *App) ConvertAgentToFlow(r *fastglue.Request) error {
	orgID, userID, err := a.getOrgAndUserID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	id, err := parsePathUUID(r, "id", "agent")
	if err != nil {
		return nil
	}

	agent, err := findByIDAndOrg[models.AIAgent](a.DB, r, id, orgID, "AI Agent")
	if err != nil {
		return nil
	}

	pb := jsonbToPlaybook(agent.Playbook)
	graph := buildChatGraphFromPlaybook(agent.Name, pb)
	graphBytes, _ := json.Marshal(graph)
	var graphJSONB models.JSONB
	_ = json.Unmarshal(graphBytes, &graphJSONB)

	waAccount := agent.WhatsAppAccount
	if waAccount == "" {
		var acc models.WhatsAppAccount
		if err := a.DB.Where("organization_id = ?", orgID).First(&acc).Error; err == nil {
			waAccount = acc.Name
		}
	}

	var flow models.ChatbotFlow
	if agent.LinkedFlowID != nil && *agent.LinkedFlowID != uuid.Nil {
		if err := a.DB.Where("id = ? AND organization_id = ?", *agent.LinkedFlowID, orgID).First(&flow).Error; err == nil {
			_ = a.DB.Model(&flow).Updates(map[string]any{
				"name":          agent.Name + " Flow",
				"description":   agent.Goal,
				"graph":         graphJSONB,
				"updated_by_id": userID,
			})
			return r.SendEnvelope(map[string]any{"flow": flow, "graph": graph})
		}
	}

	flow = models.ChatbotFlow{
		OrganizationID:  orgID,
		WhatsAppAccount: waAccount,
		Name:            agent.Name + " Flow",
		IsEnabled:       true,
		Description:     agent.Goal,
		Graph:           graphJSONB,
		CreatedByID:     &userID,
		UpdatedByID:     &userID,
	}
	if err := a.DB.Create(&flow).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to create flow from agent", nil, "")
	}

	_ = a.DB.Model(agent).Update("linked_flow_id", flow.ID)

	return r.SendEnvelope(map[string]any{
		"flow":  flow,
		"graph": graph,
	})
}

func buildChatGraphFromPlaybook(name string, pb AgentPlaybook) ChatGraph {
	nodes := []ChatNode{
		{
			ID:       "start_1",
			Type:     ChatNodeStart,
			Label:    "Start",
			Position: flowgraph.Position{X: 300, Y: 40},
			Config:   map[string]any{},
		},
	}
	edges := []ChatEdge{}
	prevID := "start_1"
	y := 180.0

	// Greeting message node
	greeting := pb.Greeting
	if greeting == "" {
		greeting = fmt.Sprintf("Hi! Welcome to %s. How can I help you today?", name)
	}
	nodes = append(nodes, ChatNode{
		ID:       "greet_1",
		Type:     ChatNodeMessage,
		Label:    "Welcome Greeting",
		Position: flowgraph.Position{X: 300, Y: y},
		Config:   map[string]any{"message": greeting},
	})
	edges = append(edges, ChatEdge{From: prevID, To: "greet_1", Condition: "default"})
	prevID = "greet_1"
	y += 150

	// Add prompt nodes for each extracted field
	for idx, f := range pb.FieldsToExtract {
		nodeID := fmt.Sprintf("ask_%d", idx+1)
		q := f.PromptHint
		if q == "" {
			q = fmt.Sprintf("Could you share your %s?", f.Label)
		}
		nodes = append(nodes, ChatNode{
			ID:       nodeID,
			Type:     ChatNodePrompt,
			Label:    "Ask: " + f.Label,
			Position: flowgraph.Position{X: 300, Y: y},
			Config: map[string]any{
				"message":    q,
				"input_type": f.Type,
				"store_as":   f.Key,
			},
		})
		edges = append(edges, ChatEdge{From: prevID, To: nodeID, Condition: "default"})
		prevID = nodeID
		y += 150
	}

	// Handover to AI Agent node (uses real visual Transfer node configured for AI Agent)
	nodes = append(nodes, ChatNode{
		ID:       "ai_handoff_1",
		Type:     ChatNodeTransfer,
		Label:    "AI Agent Handoff",
		Position: flowgraph.Position{X: 300, Y: y},
		Config: map[string]any{
			"transfer_target": "ai_agent",
			"body":            "Connecting you with our AI Assistant...",
			"notes":           pb.Goal,
		},
	})
	edges = append(edges, ChatEdge{From: prevID, To: "ai_handoff_1", Condition: "default"})
	y += 160

	// End node
	nodes = append(nodes, ChatNode{
		ID:       "end_1",
		Type:     ChatNodeEnd,
		Label:    "End",
		Position: flowgraph.Position{X: 300, Y: y},
		Config:   map[string]any{"message": "Thank you for chatting with us!"},
	})
	edges = append(edges, ChatEdge{From: "ai_handoff_1", To: "end_1", Condition: "default"})

	g := ChatGraph{
		Version:   2,
		Nodes:     nodes,
		Edges:     edges,
		EntryNode: "start_1",
	}
	g.BuildMaps()
	return g
}

// GenerateChatbotFlowFromPrompt is the Phase 2 AI Workflow Builder Agent:
// takes plain-English requirements and returns a ready-to-use v2 ChatGraph for ChatbotFlowBuilderView.vue.
func (a *App) GenerateChatbotFlowFromPrompt(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		Prompt       string              `json:"prompt"`
		CurrentGraph models.JSONB        `json:"current_graph"`
		History      []map[string]string `json:"history"`
		ImageBase64  string              `json:"image_base64"`
		ImageMime    string              `json:"image_mime"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" && strings.TrimSpace(req.ImageBase64) == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Please describe the workflow or attach an image", nil, "")
	}
	if prompt == "" {
		prompt = "Analyze the attached image (flowchart, menu, or reference screenshot) and build the exact matching WhatsApp workflow tailored to our business."
	}

	// Gather the organization's real business context: Org name, Vector RAG Knowledge Base, and AI Agents
	var businessContextParts []string
	var org models.Organization
	if err := a.DB.Where("id = ?", orgID).First(&org).Error; err == nil && org.Name != "" {
		businessContextParts = append(businessContextParts, "Business / Organization Name: "+org.Name)
	}
	var kbDocs []models.KnowledgeDocument
	if err := a.DB.Where("organization_id = ? AND status = ?", orgID, "indexed").Order("created_at desc").Limit(10).Find(&kbDocs).Error; err == nil && len(kbDocs) > 0 {
		var docLines []string
		for _, d := range kbDocs {
			preview := d.RawPreview
			if len(preview) > 180 {
				preview = preview[:180] + "..."
			}
			docLines = append(docLines, fmt.Sprintf("- %s (%s): %s", d.Title, d.SourceType, preview))
		}
		businessContextParts = append(businessContextParts, "Indexed Business Knowledge Base Sources:\n"+strings.Join(docLines, "\n"))
	}
	if ragMatches := a.retrieveOrgRAGContext(r.RequestCtx, orgID, prompt+" services products pricing about", 5); len(ragMatches) > 0 {
		var ragLines []string
		for _, m := range ragMatches {
			ragLines = append(ragLines, fmt.Sprintf("- [%s]: %s", m.DocumentTitle, m.Content))
		}
		businessContextParts = append(businessContextParts, "Relevant Business Facts (Vector RAG):\n"+strings.Join(ragLines, "\n"))
	}
	var orgAgents []models.AIAgent
	if err := a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Limit(5).Find(&orgAgents).Error; err == nil && len(orgAgents) > 0 {
		var agLines []string
		for _, ag := range orgAgents {
			agLines = append(agLines, fmt.Sprintf("- AI Agent \"%s\" (id: %s, status: %s): %s", ag.Name, ag.ID.String(), ag.Status, ag.Goal))
		}
		businessContextParts = append(businessContextParts, "Available AI Agents:\n"+strings.Join(agLines, "\n"))
	}
	var orgForms []models.WhatsAppFlow
	if err := a.DB.Where("organization_id = ?", orgID).Order("updated_at desc").Limit(15).Find(&orgForms).Error; err == nil && len(orgForms) > 0 {
		var formLines []string
		for _, f := range orgForms {
			fid := f.MetaFlowID
			if fid == "" {
				fid = f.ID.String()
			}
			formLines = append(formLines, fmt.Sprintf("- WhatsApp Form \"%s\" (flow_id: %s, status: %s)", f.Name, fid, f.Status))
		}
		businessContextParts = append(businessContextParts, "Available WhatsApp Forms (ALWAYS use one of these real flow_id values inside whatsapp_flow nodes):\n"+strings.Join(formLines, "\n"))
	}
	businessContext := strings.Join(businessContextParts, "\n\n")
	if businessContext == "" {
		businessContext = "No business knowledge base uploaded yet."
	}

	systemPrompt := fmt.Sprintf(`You are NexWhat AI Workflow Architect for the WhatsApp Chatbot Builder.
ALWAYS tailor the workflow name, welcome menu, button options, messages, and lead capture questions to THIS SPECIFIC BUSINESS using its Business Context & Knowledge Base below.
If the user asks for options, menus, or dropdowns, ALWAYS use a "buttons" node (supports up to 10 reply options — WhatsApp renders 1-3 as quick-reply buttons and 4-10 as a dropdown list!).

=== BUSINESS CONTEXT & KNOWLEDGE BASE ===
%s
=========================================

STRICT Node & Edge Rules (CRITICAL):
- ONLY use these valid node types: "start", "buttons", "message", "prompt", "condition", "timing", "transfer", "api_call", "whatsapp_flow", "goto_flow", "end". NEVER use "ai_response".
- "buttons" node config MUST use: {"body": "Welcome to *Business*! Please choose an option:", "buttons": [{"id": "btn_1", "title": "Short Label (<=20 chars)", "type": "reply"}, ...]}
- Every edge leaving a "buttons" node MUST set "condition": "button:<btn_id>" (e.g. "button:btn_1").
- "message" node config uses: {"message": "Formatted WhatsApp message with *bold* and • bullets"}
- "prompt" node config uses: {"body": "Question to ask?", "input_type": "text|phone|email|number", "store_as": "field_key"}
- "transfer" node config uses: {"transfer_target": "ai_agent", "ai_agent_id": "<agent id from context>", "body": "Connecting you with our AI Assistant..."} OR {"transfer_target": "human", "team_id": "_general", "body": "Connecting you with our team..."}
- Space nodes cleanly: Start at (300, 40), vertical step ~170px, horizontal branches spread by ~280px (e.g. x=60, 340, 620).

Return STRICT JSON (no markdown):
{
  "name": "Business-Specific Workflow Name",
  "description": "Short description",
  "reply": "Clear 2-3 sentence explanation of the exact menu/options & nodes you built for this business",
  "graph": {
    "version": 2,
    "entry_node": "start_1",
    "nodes": [...],
    "edges": [...]
  }
}`, businessContext)

	userPrompt := "Build this WhatsApp workflow:\n" + prompt
	if req.CurrentGraph != nil {
		curBytes, _ := json.Marshal(req.CurrentGraph)
		if len(req.History) > 0 {
			histBytes, _ := json.Marshal(req.History)
			userPrompt = fmt.Sprintf("Recent Co-Pilot conversation history:\n%s\n\nCurrent workflow on canvas (PRESERVE all existing nodes/branches unless the user asks to change them):\n%s\n\nLatest user message:\n%s", string(histBytes), string(curBytes), prompt)
		} else {
			userPrompt = fmt.Sprintf("Current workflow on canvas (PRESERVE all existing nodes/branches unless the user asks to change them):\n%s\n\nUser request:\n%s", string(curBytes), prompt)
		}
	}

	var llmResp string
	var llmErr error
	if strings.TrimSpace(req.ImageBase64) != "" {
		llmResp, llmErr = a.callVertexAIWithImage(r.RequestCtx, systemPrompt, userPrompt, req.ImageBase64, req.ImageMime, true)
	} else {
		llmResp, llmErr = a.callAgentLLM(r.RequestCtx, orgID, systemPrompt, userPrompt, true)
	}
	if llmErr == nil {
		var parsed struct {
			Name        string    `json:"name"`
			Description string    `json:"description"`
			Reply       string    `json:"reply"`
			Graph       ChatGraph `json:"graph"`
		}
		if err := json.Unmarshal([]byte(extractJSONBlock(llmResp)), &parsed); err == nil && len(parsed.Graph.Nodes) > 0 {
			if parsed.Graph.Version == 0 {
				parsed.Graph.Version = 2
			}
			if parsed.Graph.EntryNode == "" {
				parsed.Graph.EntryNode = parsed.Graph.Nodes[0].ID
			}
			// Sanitize any legacy ai_response node type into a real transfer->ai_agent node
			for i := range parsed.Graph.Nodes {
				if parsed.Graph.Nodes[i].Type == ChatNodeAIResponse {
					parsed.Graph.Nodes[i].Type = ChatNodeTransfer
					if parsed.Graph.Nodes[i].Config == nil {
						parsed.Graph.Nodes[i].Config = map[string]any{}
					}
					parsed.Graph.Nodes[i].Config["transfer_target"] = "ai_agent"
				}
			}
			return r.SendEnvelope(parsed)
		} else {
			a.Log.Warn("Workflow Co-Pilot JSON parse failed, falling back", "error", err)
		}
	} else {
		a.Log.Warn("Workflow Co-Pilot LLM call failed, falling back", "error", llmErr)
	}

	// NEVER overwrite an existing canvas workflow with a generic fallback!
	if req.CurrentGraph != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "AI could not apply this edit right now — your current workflow was kept intact. Please try again.", nil, "")
	}

	// Deterministic fallback only for brand-new empty canvas
	name, pb := defaultPlaybookFromBrief(prompt)
	graph := buildChatGraphFromPlaybook(name, pb)
	return r.SendEnvelope(map[string]any{
		"name":        name + " Workflow",
		"description": pb.Goal,
		"graph":       graph,
	})
}
