package handlers

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/shridarpatil/whatomate/internal/websocket"
	"github.com/shridarpatil/whatomate/pkg/whatsapp"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

type IntegrationProviderMeta struct {
	Provider    string `json:"provider"`
	Category    string `json:"category"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
}

var supportedIntegrations = []IntegrationProviderMeta{
	// Calendar & Meetings
	{Provider: "google_calendar", Category: "calendar", DisplayName: "Google Calendar & Meet", Description: "Auto-schedule meetings with Google Meet links and email calendar invites to clients & CC teams."},
	{Provider: "outlook_calendar", Category: "calendar", DisplayName: "Microsoft Outlook & Teams", Description: "Create Outlook calendar events with Microsoft Teams join links and automatic CC invites."},
	{Provider: "calcom", Category: "calendar", DisplayName: "Cal.com / Calendly", Description: "Share instant booking links and send calendar confirmations via WhatsApp & email."},
	{Provider: "zoom", Category: "calendar", DisplayName: "Zoom Meetings", Description: "Generate instant Zoom meeting rooms via Server-to-Server OAuth for booked callbacks."},
	// CRM & Spreadsheets
	{Provider: "google_sheets", Category: "crm", DisplayName: "Google Sheets", Description: "Automatically append every captured WhatsApp lead and booked meeting as a new spreadsheet row."},
	{Provider: "hubspot", Category: "crm", DisplayName: "HubSpot CRM", Description: "Sync WhatsApp leads, requirements, and meeting bookings directly into HubSpot Contacts."},
	{Provider: "zoho_crm", Category: "crm", DisplayName: "Zoho CRM", Description: "Push qualified WhatsApp leads and callback slots into Zoho CRM via webhook/API."},
	{Provider: "salesforce", Category: "crm", DisplayName: "Salesforce CRM", Description: "Forward WhatsApp leads and intent summaries into Salesforce Leads."},
	// E-Commerce & Payments
	{Provider: "shopify", Category: "ecommerce", DisplayName: "Shopify", Description: "Connect your Shopify store for WhatsApp order updates, cart recovery, and product lookups."},
	{Provider: "woocommerce", Category: "ecommerce", DisplayName: "WooCommerce", Description: "Sync WooCommerce store orders and send automated WhatsApp order notifications."},
	{Provider: "whatsapp_pay", Category: "payments", DisplayName: "WhatsApp Pay (Native UPI)", Description: "Collect in-chat UPI, Card & NetBanking payments directly inside WhatsApp without leaving the chat."},
	{Provider: "razorpay", Category: "payments", DisplayName: "Razorpay", Description: "Generate and share Razorpay payment links directly inside WhatsApp conversations."},
	{Provider: "stripe", Category: "payments", DisplayName: "Stripe", Description: "Accept global payments and send Stripe checkout links over WhatsApp."},
	// Team Alerts & Automation
	{Provider: "slack", Category: "notifications", DisplayName: "Slack / MS Teams Alerts", Description: "Post instant Hot Lead and Meeting Booked notifications to your team channel."},
	{Provider: "zapier_webhook", Category: "notifications", DisplayName: "Zapier / Make / n8n Webhook", Description: "Trigger any external workflow whenever a WhatsApp lead is captured or a meeting is scheduled."},
}

var integrationSecretKeys = map[string]bool{
	"client_secret":   true,
	"refresh_token":   true,
	"access_token":    true,
	"api_key":         true,
	"api_secret":      true,
	"consumer_secret": true,
	"key_secret":      true,
	"secret_key":      true,
	"webhook_secret":  true,
}

func getProviderMeta(provider string) (IntegrationProviderMeta, bool) {
	for _, p := range supportedIntegrations {
		if p.Provider == provider {
			return p, true
		}
	}
	return IntegrationProviderMeta{}, false
}

func maskIntegrationConfig(cfg models.JSONB) map[string]any {
	out := map[string]any{}
	if cfg == nil {
		return out
	}
	for k, v := range cfg {
		if integrationSecretKeys[k] {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				out[k] = "••••••••"
				out["has_"+k] = true
			} else {
				out[k] = ""
			}
		} else {
			out[k] = v
		}
	}
	return out
}

func jsonbStr(cfg models.JSONB, key string) string {
	if cfg == nil {
		return ""
	}
	if v, ok := cfg[key]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func jsonbBool(cfg models.JSONB, key string, fallback bool) bool {
	if cfg == nil {
		return fallback
	}
	if v, ok := cfg[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return fallback
}

func jsonbInt(cfg models.JSONB, key string, fallback int) int {
	if cfg == nil {
		return fallback
	}
	switch v := cfg[key].(type) {
	case float64:
		if int(v) > 0 {
			return int(v)
		}
	case int:
		if v > 0 {
			return v
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func jsonbStringSlice(cfg models.JSONB, key string) []string {
	out := []string{}
	if cfg == nil {
		return out
	}
	raw, ok := cfg[key]
	if !ok || raw == nil {
		return out
	}
	switch arr := raw.(type) {
	case []any:
		for _, item := range arr {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	case []string:
		for _, s := range arr {
			if strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	}
	return out
}

// ListIntegrations returns all supported integrations merged with the organization's saved configuration + scheduled meetings.
func (a *App) ListIntegrations(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var saved []models.OrgIntegration
	_ = a.DB.Where("organization_id = ?", orgID).Find(&saved)
	byProvider := map[string]models.OrgIntegration{}
	for _, item := range saved {
		byProvider[item.Provider] = item
	}

	items := make([]map[string]any, 0, len(supportedIntegrations))
	for _, meta := range supportedIntegrations {
		rec, exists := byProvider[meta.Provider]
		entry := map[string]any{
			"provider":      meta.Provider,
			"category":      meta.Category,
			"display_name":  meta.DisplayName,
			"description":   meta.Description,
			"is_enabled":    false,
			"status":        "disconnected",
			"account_email": "",
			"config":        map[string]any{},
			"last_synced_at": nil,
			"last_error":    "",
		}
		if exists {
			entry["id"] = rec.ID
			entry["is_enabled"] = rec.IsEnabled
			entry["status"] = rec.Status
			entry["account_email"] = rec.AccountEmail
			entry["config"] = maskIntegrationConfig(rec.Config)
			entry["last_synced_at"] = rec.LastSyncedAt
			entry["last_error"] = rec.LastError
		}
		items = append(items, entry)
	}

	// Load meeting automation settings stored under provider = "meeting_automation"
	var meetingSettingsRec models.OrgIntegration
	meetingSettings := map[string]any{
		"auto_schedule":         true,
		"default_duration_mins": 30,
		"timezone":              "Asia/Kolkata",
		"cc_team_ids":           []string{},
		"cc_user_ids":           []string{},
		"cc_emails":             []string{},
		"send_whatsapp_confirm": true,
		"send_email_invite":     true,
		"confirmation_template": "✅ *Meeting Confirmed!*\n\nHi {{name}}, your meeting has been scheduled.\n\n📅 *Date & Time:* {{date_time}}\n🔗 *Meeting Link:* {{meeting_link}}\n📧 *Calendar Invite Sent To:* {{email}}\n\nWe look forward to speaking with you!",
	}
	if err := a.DB.Where("organization_id = ? AND provider = ?", orgID, "meeting_automation").First(&meetingSettingsRec).Error; err == nil && meetingSettingsRec.Config != nil {
		for k, v := range meetingSettingsRec.Config {
			meetingSettings[k] = v
		}
	}

	var meetings []models.ScheduledMeeting
	_ = a.DB.Where("organization_id = ?", orgID).Order("start_time desc").Limit(50).Find(&meetings)

	return r.SendEnvelope(map[string]any{
		"integrations":     items,
		"meeting_settings": meetingSettings,
		"meetings":         meetings,
	})
}

// UpsertIntegration creates or updates an organization-specific integration (or "meeting_automation" settings).
func (a *App) UpsertIntegration(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	provider := strings.TrimSpace(string(r.RequestCtx.UserValue("provider").(string)))
	if provider == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Provider is required", nil, "")
	}

	var req struct {
		IsEnabled    *bool          `json:"is_enabled"`
		AccountEmail string         `json:"account_email"`
		Config       map[string]any `json:"config"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	category := "settings"
	displayName := "Meeting Automation Settings"
	if provider != "meeting_automation" {
		meta, ok := getProviderMeta(provider)
		if !ok {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Unsupported integration provider", nil, "")
		}
		category = meta.Category
		displayName = meta.DisplayName
	}

	var rec models.OrgIntegration
	err = a.DB.Where("organization_id = ? AND provider = ?", orgID, provider).First(&rec).Error
	isNew := err != nil

	mergedCfg := models.JSONB{}
	if !isNew && rec.Config != nil {
		for k, v := range rec.Config {
			mergedCfg[k] = v
		}
	}
	for k, v := range req.Config {
		// Preserve existing masked secrets when user didn't change them
		if integrationSecretKeys[k] {
			if s, ok := v.(string); ok && (strings.TrimSpace(s) == "" || strings.Contains(s, "••••")) {
				continue
			}
		}
		mergedCfg[k] = v
	}

	enabled := true
	if !isNew {
		enabled = rec.IsEnabled
	}
	if req.IsEnabled != nil {
		enabled = *req.IsEnabled
	}

	status := "disconnected"
	if enabled {
		status = "connected"
	}

	now := time.Now()
	if isNew {
		rec = models.OrgIntegration{
			OrganizationID: orgID,
			Provider:       provider,
			Category:       category,
			DisplayName:    displayName,
			IsEnabled:      enabled,
			Status:         status,
			AccountEmail:   strings.TrimSpace(req.AccountEmail),
			Config:         mergedCfg,
			LastSyncedAt:   &now,
		}
		if err := a.DB.Create(&rec).Error; err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to save integration", nil, "")
		}
	} else {
		updates := map[string]any{
			"is_enabled":     enabled,
			"status":         status,
			"config":         mergedCfg,
			"last_error":     "",
			"last_synced_at": &now,
		}
		if strings.TrimSpace(req.AccountEmail) != "" {
			updates["account_email"] = strings.TrimSpace(req.AccountEmail)
		}
		if err := a.DB.Model(&rec).Updates(updates).Error; err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to update integration", nil, "")
		}
		rec.IsEnabled = enabled
		rec.Status = status
		rec.Config = mergedCfg
	}

	return r.SendEnvelope(map[string]any{
		"integration": map[string]any{
			"id":            rec.ID,
			"provider":      rec.Provider,
			"category":      rec.Category,
			"display_name":  rec.DisplayName,
			"is_enabled":    rec.IsEnabled,
			"status":        rec.Status,
			"account_email": rec.AccountEmail,
			"config":        maskIntegrationConfig(rec.Config),
		},
		"message": fmt.Sprintf("%s saved successfully", displayName),
	})
}

// DeleteIntegration disconnects an integration for the organization.
func (a *App) DeleteIntegration(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	provider := strings.TrimSpace(string(r.RequestCtx.UserValue("provider").(string)))
	_ = a.DB.Where("organization_id = ? AND provider = ?", orgID, provider).Delete(&models.OrgIntegration{})
	return r.SendEnvelope(map[string]string{"message": "Integration disconnected"})
}

// TestIntegration verifies credentials or sends a test ping for an organization integration.
func (a *App) TestIntegration(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	provider := strings.TrimSpace(string(r.RequestCtx.UserValue("provider").(string)))

	var rec models.OrgIntegration
	if err := a.DB.Where("organization_id = ? AND provider = ?", orgID, provider).First(&rec).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusNotFound, "Save the integration configuration first before testing", nil, "")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	var testErr error
	switch provider {
	case "google_calendar":
		_, testErr = refreshGoogleAccessToken(ctx, rec.Config)
	case "outlook_calendar":
		_, testErr = refreshOutlookAccessToken(ctx, rec.Config)
	case "slack":
		webhookURL := jsonbStr(rec.Config, "webhook_url")
		if webhookURL == "" {
			testErr = fmt.Errorf("webhook URL is required")
		} else {
			testErr = postJSONWebhook(ctx, webhookURL, "", map[string]any{
				"text": "✅ *NexWhat Integration Connected!* You will now receive instant WhatsApp Lead & Meeting notifications here.",
			})
		}
	case "google_sheets", "zapier_webhook", "zoho_crm", "salesforce":
		webhookURL := jsonbStr(rec.Config, "webhook_url")
		if webhookURL == "" {
			testErr = fmt.Errorf("webhook URL is required")
		} else {
			testErr = postJSONWebhook(ctx, webhookURL, jsonbStr(rec.Config, "webhook_secret"), map[string]any{
				"event":     "nexwhat.test",
				"provider":  provider,
				"message":   "Test connection from NexWhat",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
		}
	case "hubspot":
		token := jsonbStr(rec.Config, "access_token")
		if token == "" {
			testErr = fmt.Errorf("HubSpot private app access token is required")
		} else {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.hubapi.com/crm/v3/objects/contacts?limit=1", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("HubSpot returned HTTP %d", resp.StatusCode)
				}
			}
		}
	case "shopify":
		domain := strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(jsonbStr(rec.Config, "store_domain"), "https://"), "http://"), "/")
		token := jsonbStr(rec.Config, "access_token")
		if domain == "" || token == "" {
			testErr = fmt.Errorf("Shopify store domain and access token are required")
		} else {
			req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://%s/admin/api/2024-10/shop.json", domain), nil)
			req.Header.Set("X-Shopify-Access-Token", token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("Shopify returned HTTP %d", resp.StatusCode)
				}
			}
		}
	case "woocommerce":
		storeURL := strings.TrimRight(jsonbStr(rec.Config, "store_url"), "/")
		ck := jsonbStr(rec.Config, "consumer_key")
		cs := jsonbStr(rec.Config, "consumer_secret")
		if storeURL == "" || ck == "" || cs == "" {
			testErr = fmt.Errorf("WooCommerce store URL, consumer key, and consumer secret are required")
		} else {
			u := fmt.Sprintf("%s/wp-json/wc/v3/products?per_page=1&consumer_key=%s&consumer_secret=%s", storeURL, url.QueryEscape(ck), url.QueryEscape(cs))
			req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("WooCommerce returned HTTP %d", resp.StatusCode)
				}
			}
		}
	case "whatsapp_pay":
		if jsonbStr(rec.Config, "payment_configuration") == "" && jsonbStr(rec.Config, "upi_vpa") == "" {
			testErr = fmt.Errorf("enter your Meta Payment Configuration Name or Merchant UPI ID")
		}
	case "razorpay":
		keyID := jsonbStr(rec.Config, "key_id")
		keySecret := jsonbStr(rec.Config, "key_secret")
		if keyID == "" || keySecret == "" {
			testErr = fmt.Errorf("Razorpay Key ID and Key Secret are required")
		} else {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.razorpay.com/v1/payment_links?count=1", nil)
			req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(keyID+":"+keySecret)))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("Razorpay returned HTTP %d (check Key ID / Secret)", resp.StatusCode)
				}
			}
		}
	case "stripe":
		secretKey := jsonbStr(rec.Config, "secret_key")
		if secretKey == "" {
			testErr = fmt.Errorf("Stripe Secret Key is required")
		} else {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.stripe.com/v1/balance", nil)
			req.Header.Set("Authorization", "Bearer "+secretKey)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("Stripe returned HTTP %d (check Secret Key)", resp.StatusCode)
				}
			}
		}
	case "zoom":
		accountID := jsonbStr(rec.Config, "account_id")
		clientID := jsonbStr(rec.Config, "client_id")
		clientSecret := jsonbStr(rec.Config, "client_secret")
		if jsonbStr(rec.Config, "access_token") == "" && (accountID == "" || clientID == "" || clientSecret == "") {
			testErr = fmt.Errorf("Zoom requires OAuth connection or Account ID + Client ID + Client Secret")
		} else if accountID != "" && clientID != "" && clientSecret != "" {
			u := fmt.Sprintf("https://zoom.us/oauth/token?grant_type=account_credentials&account_id=%s", url.QueryEscape(accountID))
			req, _ := http.NewRequestWithContext(ctx, "POST", u, nil)
			req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret)))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				testErr = err
			} else {
				defer resp.Body.Close()
				if resp.StatusCode >= 300 {
					testErr = fmt.Errorf("Zoom OAuth returned HTTP %d", resp.StatusCode)
				}
			}
		}
	default:
		// Validate at least one non-empty config value exists
		hasVal := false
		for _, v := range rec.Config {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				hasVal = true
				break
			}
		}
		if !hasVal {
			testErr = fmt.Errorf("please fill in the required credentials first")
		}
	}

	now := time.Now()
	if testErr != nil {
		_ = a.DB.Model(&rec).Updates(map[string]any{"status": "error", "last_error": testErr.Error()})
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Connection test failed: "+testErr.Error(), nil, "")
	}

	_ = a.DB.Model(&rec).Updates(map[string]any{"status": "connected", "last_error": "", "last_synced_at": &now})
	return r.SendEnvelope(map[string]any{"status": "connected", "message": "Connection verified successfully!"})
}

// ListScheduledMeetings returns scheduled meetings for the organization.
func (a *App) ListScheduledMeetings(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	var meetings []models.ScheduledMeeting
	_ = a.DB.Where("organization_id = ?", orgID).Order("start_time desc").Limit(100).Find(&meetings)
	return r.SendEnvelope(map[string]any{"meetings": meetings})
}

// ScheduleLeadMeeting handles POST /api/leads/{id}/schedule-meeting (manual 1-click booking from Lead detail drawer).
func (a *App) ScheduleLeadMeeting(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	leadID, err := parsePathUUID(r, "id", "lead")
	if err != nil {
		return nil
	}

	lead, err := findByIDAndOrg[models.Lead](a.DB, r, leadID, orgID, "Lead")
	if err != nil {
		return nil
	}

	var req struct {
		Title             string   `json:"title"`
		Description       string   `json:"description"`
		StartTime         string   `json:"start_time"` // RFC3339 or natural text like "Tomorrow 11 AM"
		DurationMins      int      `json:"duration_mins"`
		Timezone          string   `json:"timezone"`
		ClientEmail       string   `json:"client_email"`
		CCTeamIDs         []string `json:"cc_team_ids"`
		CCEmails          []string `json:"cc_emails"`
		SendWhatsApp      *bool    `json:"send_whatsapp"`
		SendEmailInvite   *bool    `json:"send_email_invite"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	var contact models.Contact
	if err := a.DB.Where("id = ? AND organization_id = ?", lead.ContactID, orgID).First(&contact).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusNotFound, "Contact not found for this lead", nil, "")
	}

	meeting, err := a.createAndConfirmMeeting(context.Background(), orgID, lead, &contact, meetingScheduleParams{
		Title:           req.Title,
		Description:     req.Description,
		RawTimeText:     req.StartTime,
		DurationMins:    req.DurationMins,
		Timezone:        req.Timezone,
		ClientEmail:     req.ClientEmail,
		OverrideTeamIDs: req.CCTeamIDs,
		OverrideCCs:     req.CCEmails,
		SendWhatsApp:    req.SendWhatsApp,
		SendEmailInvite: req.SendEmailInvite,
	})
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Failed to schedule meeting: "+err.Error(), nil, "")
	}

	return r.SendEnvelope(map[string]any{
		"meeting": meeting,
		"lead":    lead,
		"message": "Meeting scheduled and confirmation sent!",
	})
}

type meetingScheduleParams struct {
	Title           string
	Description     string
	RawTimeText     string
	DurationMins    int
	Timezone        string
	ClientEmail     string
	OverrideTeamIDs []string
	OverrideCCs     []string
	SendWhatsApp    *bool
	SendEmailInvite *bool
}

// resolveOrganizationCCAttendees expands selected Team IDs, User IDs, and custom CC emails into deduplicated email addresses + team names.
func (a *App) resolveOrganizationCCAttendees(orgID uuid.UUID, teamIDs, userIDs, extraEmails []string) ([]string, []string) {
	seen := map[string]bool{}
	emails := []string{}
	teamNames := []string{}

	addEmail := func(raw string) {
		e := strings.ToLower(strings.TrimSpace(raw))
		if e != "" && strings.Contains(e, "@") && !seen[e] {
			seen[e] = true
			emails = append(emails, e)
		}
	}

	// 1. Resolve Teams → Team Members → User Emails
	if len(teamIDs) > 0 {
		parsedTeamIDs := make([]uuid.UUID, 0, len(teamIDs))
		for _, idStr := range teamIDs {
			if uid, err := uuid.Parse(strings.TrimSpace(idStr)); err == nil {
				parsedTeamIDs = append(parsedTeamIDs, uid)
			}
		}
		if len(parsedTeamIDs) > 0 {
			var teams []models.Team
			_ = a.DB.Where("organization_id = ? AND id IN ?", orgID, parsedTeamIDs).Find(&teams)
			for _, t := range teams {
				teamNames = append(teamNames, t.Name)
			}
			var members []models.TeamMember
			_ = a.DB.Preload("User").Where("team_id IN ?", parsedTeamIDs).Find(&members)
			for _, m := range members {
				if m.User != nil && m.User.IsActive {
					addEmail(m.User.Email)
				}
			}
		}
	}

	// 2. Resolve individual workspace User IDs
	if len(userIDs) > 0 {
		parsedUserIDs := make([]uuid.UUID, 0, len(userIDs))
		for _, idStr := range userIDs {
			if uid, err := uuid.Parse(strings.TrimSpace(idStr)); err == nil {
				parsedUserIDs = append(parsedUserIDs, uid)
			}
		}
		if len(parsedUserIDs) > 0 {
			var users []models.User
			_ = a.DB.Where("organization_id = ? AND id IN ? AND is_active = true", orgID, parsedUserIDs).Find(&users)
			for _, u := range users {
				addEmail(u.Email)
			}
		}
	}

	// 3. Extra custom CC emails
	for _, e := range extraEmails {
		for _, part := range strings.Split(e, ",") {
			addEmail(part)
		}
	}

	return emails, teamNames
}

// autoScheduleMeetingIfRequested checks whether the org has auto-scheduling enabled and the lead provided a meeting/callback slot.
func (a *App) autoScheduleMeetingIfRequested(orgID uuid.UUID, lead *models.Lead, contact *models.Contact, fields map[string]string, lastMessage string) {
	if lead == nil || contact == nil || lead.MeetingID != nil {
		return // already scheduled
	}

	// Require at least one active calendar integration to auto-schedule
	var calRec models.OrgIntegration
	hasCalendar := a.DB.Where("organization_id = ? AND category = 'calendar' AND is_enabled = true", orgID).First(&calRec).Error == nil
	if !hasCalendar {
		return // Only auto-schedule when the org has connected/enabled a calendar integration
	}
	// Respect auto_schedule toggle stored directly inside the connected calendar connector
	if !jsonbBool(calRec.Config, "auto_schedule", true) {
		return
	}

	// Extract slot text & email from extracted fields
	slotText := ""
	for _, key := range []string{"callback_slot", "meeting_time", "preferred_time", "appointment_time", "slot", "schedule", "meeting_slot", "date_time", "time_slot"} {
		if v := strings.TrimSpace(fields[key]); v != "" {
			slotText = v
			break
		}
	}
	if slotText == "" {
		return
	}

	clientEmail := extractEmailFromFields(fields, lastMessage)
	_, err := a.createAndConfirmMeeting(context.Background(), orgID, lead, contact, meetingScheduleParams{
		RawTimeText: slotText,
		ClientEmail: clientEmail,
	})
	if err != nil {
		a.Log.Warn("Auto-schedule meeting skipped", "error", err, "lead_id", lead.ID, "slot", slotText)
	}
}

var emailExtractRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)

func extractEmailFromFields(fields map[string]string, fallback string) string {
	for _, k := range []string{"email", "client_email", "contact_email", "contact_info"} {
		if v := strings.TrimSpace(fields[k]); v != "" {
			if m := emailExtractRegex.FindString(v); m != "" {
				return m
			}
		}
	}
	for _, v := range fields {
		if m := emailExtractRegex.FindString(v); m != "" {
			return m
		}
	}
	return emailExtractRegex.FindString(fallback)
}

// parseFlexibleMeetingTime parses ISO timestamps or natural phrases like "Tomorrow 11 AM", "Today 4:30 PM", "Monday 10 AM".
func parseFlexibleMeetingTime(raw string, tzName string) (time.Time, error) {
	if strings.TrimSpace(tzName) == "" {
		tzName = "Asia/Kolkata"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+30*60)
	}

	text := strings.TrimSpace(raw)
	if text == "" {
		// Default to tomorrow 11:00 AM
		n := time.Now().In(loc).AddDate(0, 0, 1)
		return time.Date(n.Year(), n.Month(), n.Day(), 11, 0, 0, 0, loc), nil
	}

	// Try standard ISO / RFC3339 / datetime-local formats first
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"02-01-2006 15:04",
		"02/01/2006 15:04",
		"Jan 2, 2006 3:04 PM",
		"2 Jan 2006 3:04 PM",
	} {
		if t, err := time.ParseInLocation(layout, text, loc); err == nil {
			return t, nil
		}
	}

	lower := strings.ToLower(text)
	now := time.Now().In(loc)
	targetDate := now

	if strings.Contains(lower, "day after tomorrow") {
		targetDate = now.AddDate(0, 0, 2)
	} else if strings.Contains(lower, "tomorrow") || strings.Contains(lower, "kal") {
		targetDate = now.AddDate(0, 0, 1)
	} else if strings.Contains(lower, "today") || strings.Contains(lower, "aaj") {
		targetDate = now
	} else {
		weekdays := map[string]time.Weekday{
			"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
			"wednesday": time.Wednesday, "thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
		}
		matchedDay := false
		for name, wd := range weekdays {
			if strings.Contains(lower, name) {
				diff := (int(wd) - int(now.Weekday()) + 7) % 7
				if diff == 0 {
					diff = 7
				}
				targetDate = now.AddDate(0, 0, diff)
				matchedDay = true
				break
			}
		}
		if !matchedDay {
			targetDate = now.AddDate(0, 0, 1)
		}
	}

	// Extract hour/minute (e.g. "11 am", "4:30 pm", "15:00")
	hour, minute := 11, 0
	timeRe := regexp.MustCompile(`(\d{1,2})(?::(\d{2}))?\s*(am|pm)?`)
	if m := timeRe.FindStringSubmatch(lower); len(m) >= 4 {
		h, _ := strconv.Atoi(m[1])
		min := 0
		if m[2] != "" {
			min, _ = strconv.Atoi(m[2])
		}
		ampm := m[3]
		if ampm == "pm" && h < 12 {
			h += 12
		} else if ampm == "am" && h == 12 {
			h = 0
		} else if ampm == "" && h >= 1 && h <= 7 {
			// Assume business afternoon for bare "3" or "4"
			h += 12
		}
		if h >= 0 && h <= 23 && min >= 0 && min <= 59 {
			hour, minute = h, min
		}
	}

	return time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), hour, minute, 0, 0, loc), nil
}

// createAndConfirmMeeting creates the meeting on the org's connected Calendar provider,
// saves ScheduledMeeting + updates Lead, sends instant WhatsApp confirmation, and sends .ics email invites.
func (a *App) createAndConfirmMeeting(ctx context.Context, orgID uuid.UUID, lead *models.Lead, contact *models.Contact, params meetingScheduleParams) (*models.ScheduledMeeting, error) {
	// Load meeting automation settings: prefer active calendar connector's inline config, fallback to legacy meeting_automation record
	var settingsRec models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND provider = ?", orgID, "meeting_automation").First(&settingsRec)

	var calIntegrations []models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND category = 'calendar' AND is_enabled = true", orgID).Find(&calIntegrations)

	var activeCal *models.OrgIntegration
	priority := []string{"google_calendar", "outlook_calendar", "zoom", "calcom"}
	for _, p := range priority {
		for i := range calIntegrations {
			if calIntegrations[i].Provider == p {
				activeCal = &calIntegrations[i]
				break
			}
		}
		if activeCal != nil {
			break
		}
	}

	effectiveCfg := models.JSONB{}
	if settingsRec.Config != nil {
		for k, v := range settingsRec.Config {
			effectiveCfg[k] = v
		}
	}
	if activeCal != nil && activeCal.Config != nil {
		for k, v := range activeCal.Config {
			effectiveCfg[k] = v
		}
	}

	tz := params.Timezone
	if tz == "" {
		tz = jsonbStr(effectiveCfg, "timezone")
	}
	if tz == "" {
		tz = "Asia/Kolkata"
	}

	durationMins := params.DurationMins
	if durationMins <= 0 {
		durationMins = jsonbInt(effectiveCfg, "default_duration_mins", 30)
	}

	startTime, err := parseFlexibleMeetingTime(params.RawTimeText, tz)
	if err != nil {
		return nil, err
	}
	endTime := startTime.Add(time.Duration(durationMins) * time.Minute)

	// Determine client email
	clientEmail := strings.TrimSpace(params.ClientEmail)
	if clientEmail == "" && lead.ExtractedData != nil {
		fieldMap := map[string]string{}
		for k, v := range lead.ExtractedData {
			if s, ok := v.(string); ok {
				fieldMap[k] = s
			}
		}
		clientEmail = extractEmailFromFields(fieldMap, lead.LastMessage)
	}

	// Resolve CC teams & people
	teamIDs := params.OverrideTeamIDs
	if len(teamIDs) == 0 {
		teamIDs = jsonbStringSlice(effectiveCfg, "cc_team_ids")
	}
	userIDs := jsonbStringSlice(effectiveCfg, "cc_user_ids")
	extraCCs := params.OverrideCCs
	if len(extraCCs) == 0 {
		extraCCs = jsonbStringSlice(effectiveCfg, "cc_emails")
	}
	ccEmails, ccTeamNames := a.resolveOrganizationCCAttendees(orgID, teamIDs, userIDs, extraCCs)

	// Load org name for clean meeting title
	var org models.Organization
	_ = a.DB.Where("id = ?", orgID).First(&org)
	orgName := strings.TrimSpace(org.Name)
	if orgName == "" {
		orgName = "NexWhat"
	}

	clientName := strings.TrimSpace(lead.ContactName)
	if clientName == "" {
		clientName = contact.PhoneNumber
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		title = fmt.Sprintf("%s — Meeting with %s", orgName, clientName)
	}
	description := strings.TrimSpace(params.Description)
	if description == "" {
		description = fmt.Sprintf("Scheduled via WhatsApp.\n\nClient: %s (%s)\nRequirement: %s", clientName, contact.PhoneNumber, lead.Summary)
	}

	// Collect all attendees (client + CC)
	allAttendees := []string{}
	if clientEmail != "" {
		allAttendees = append(allAttendees, clientEmail)
	}
	allAttendees = append(allAttendees, ccEmails...)

	providerUsed := "smtp_ics"
	externalEventID := ""
	meetingLink := ""

	if activeCal != nil {
		providerUsed = activeCal.Provider
		switch activeCal.Provider {
		case "google_calendar":
			evID, link, calErr := createGoogleCalendarEvent(ctx, activeCal.Config, title, description, startTime, endTime, tz, allAttendees)
			if calErr == nil {
				externalEventID = evID
				meetingLink = link
			} else {
				a.Log.Warn("Google Calendar API booking fell back to ICS invite", "error", calErr)
				meetingLink = jsonbStr(activeCal.Config, "fallback_meeting_link")
			}
		case "outlook_calendar":
			evID, link, calErr := createOutlookCalendarEvent(ctx, activeCal.Config, title, description, startTime, endTime, tz, allAttendees)
			if calErr == nil {
				externalEventID = evID
				meetingLink = link
			} else {
				a.Log.Warn("Outlook Calendar API booking fell back to ICS invite", "error", calErr)
				meetingLink = jsonbStr(activeCal.Config, "fallback_meeting_link")
			}
		case "zoom":
			evID, link, calErr := createZoomMeeting(ctx, activeCal.Config, title, startTime, durationMins, tz)
			if calErr == nil {
				externalEventID = evID
				meetingLink = link
			} else {
				a.Log.Warn("Zoom API booking fell back to static link", "error", calErr)
				meetingLink = jsonbStr(activeCal.Config, "booking_url")
			}
		case "calcom":
			meetingLink = jsonbStr(activeCal.Config, "booking_url")
		}
	}

	if meetingLink == "" {
		// Clean fallback meeting URL so confirmation always has a join link if org configured one or Jitsi room
		slug := fmt.Sprintf("nexwhat-%s", strings.ReplaceAll(uuid.New().String()[:8], "-", ""))
		meetingLink = "https://meet.jit.si/" + slug
	}

	ccJSONB := models.JSONB{"emails": ccEmails}
	teamJSONB := models.JSONB{"teams": ccTeamNames}

	meeting := &models.ScheduledMeeting{
		OrganizationID:  orgID,
		LeadID:          &lead.ID,
		ContactID:       contact.ID,
		Provider:        providerUsed,
		ExternalEventID: externalEventID,
		Title:           title,
		Description:     description,
		StartTime:       startTime,
		EndTime:         endTime,
		Timezone:        tz,
		MeetingLink:     meetingLink,
		ClientEmail:     clientEmail,
		CCEmails:        ccJSONB,
		CCTeamNames:     teamJSONB,
		Status:          "scheduled",
	}

	if err := a.DB.Create(meeting).Error; err != nil {
		return nil, err
	}

	// Send .ics Calendar Invite Email to client + CC team/people (if SMTP configured)
	shouldSendEmail := jsonbBool(effectiveCfg, "send_email_invite", true)
	if params.SendEmailInvite != nil {
		shouldSendEmail = *params.SendEmailInvite
	}
	if shouldSendEmail && len(allAttendees) > 0 && a.Config.SMTP.Host != "" && a.Config.SMTP.From != "" {
		if emailErr := a.sendMeetingICSEmail(meeting, allAttendees); emailErr == nil {
			meeting.EmailInviteSent = true
			_ = a.DB.Model(meeting).Update("email_invite_sent", true)
		} else {
			a.Log.Warn("Failed to send ICS meeting invite email", "error", emailErr)
		}
	}

	// Send immediate WhatsApp Confirmation Message with Meeting Link & Email details
	shouldSendWA := jsonbBool(effectiveCfg, "send_whatsapp_confirm", true)
	if params.SendWhatsApp != nil {
		shouldSendWA = *params.SendWhatsApp
	}
	if shouldSendWA {
		tmpl := jsonbStr(effectiveCfg, "confirmation_template")
		if tmpl == "" {
			tmpl = "✅ *Meeting Confirmed!*\n\nHi {{name}}, your meeting has been scheduled.\n\n📅 *Date & Time:* {{date_time}}\n🔗 *Meeting Link:* {{meeting_link}}\n📧 *Calendar Invite Sent To:* {{email}}\n\nWe look forward to speaking with you!"
		}
		formattedTime := startTime.Format("Mon, 02 Jan 2006 at 3:04 PM") + " (" + tz + ")"
		emailDisplay := clientEmail
		if emailDisplay == "" {
			emailDisplay = "Your WhatsApp (reply with your email to receive a calendar invite)"
		}
		msgText := strings.NewReplacer(
			"{{name}}", clientName,
			"{{date_time}}", formattedTime,
			"{{meeting_link}}", meetingLink,
			"{{email}}", emailDisplay,
			"{{title}}", title,
		).Replace(tmpl)

		if waErr := a.sendOrgWhatsAppText(ctx, orgID, contact, msgText, map[string]any{
			"sent_by_integration": true,
			"meeting_id":          meeting.ID.String(),
		}); waErr == nil {
			meeting.WhatsAppSent = true
			_ = a.DB.Model(meeting).Update("whatsapp_sent", true)
		} else {
			a.Log.Warn("Failed to send WhatsApp meeting confirmation", "error", waErr)
		}
	}

	// Link meeting back to Lead
	attendeesJSONB := models.JSONB{
		"client_email": clientEmail,
		"cc_emails":    ccEmails,
		"cc_teams":     ccTeamNames,
	}
	_ = a.DB.Model(lead).Updates(map[string]any{
		"meeting_id":        meeting.ID,
		"meeting_provider":  meeting.Provider,
		"meeting_link":      meeting.MeetingLink,
		"meeting_time":      &meeting.StartTime,
		"meeting_status":    "scheduled",
		"meeting_attendees": attendeesJSONB,
		"stage":             "contacted",
	})
	lead.MeetingID = &meeting.ID
	lead.MeetingProvider = meeting.Provider
	lead.MeetingLink = meeting.MeetingLink
	lead.MeetingTime = &meeting.StartTime
	lead.MeetingStatus = "scheduled"
	lead.MeetingAttendees = attendeesJSONB

	// Broadcast WebSocket update + trigger Slack/CRM webhooks
	if a.WSHub != nil {
		a.WSHub.BroadcastToOrg(orgID, websocket.WSMessage{
			Type: "lead_alert",
			Payload: map[string]any{
				"lead_id":      lead.ID,
				"contact_id":   lead.ContactID,
				"contact_name": lead.ContactName,
				"phone_number": lead.PhoneNumber,
				"intent_level": "hot",
				"summary":      fmt.Sprintf("📅 Meeting scheduled for %s — %s", startTime.Format("Jan 2, 3:04 PM"), meetingLink),
				"meeting_link": meetingLink,
			},
		})
	}
	go a.dispatchLeadIntegrations(orgID, *lead, meeting)

	return meeting, nil
}

// sendOrgWhatsAppText sends a WhatsApp message using the org's default outgoing WhatsApp account and records it in messages.
func (a *App) sendOrgWhatsAppText(ctx context.Context, orgID uuid.UUID, contact *models.Contact, text string, meta map[string]any) error {
	var waAccount models.WhatsAppAccount
	err := a.DB.Where("organization_id = ? AND is_default_outgoing = true", orgID).First(&waAccount).Error
	if err != nil {
		err = a.DB.Where("organization_id = ?", orgID).Order("created_at asc").First(&waAccount).Error
		if err != nil {
			return fmt.Errorf("no WhatsApp account connected for this organization")
		}
	}

	waClientAccount := a.toWhatsAppAccount(&waAccount)
	cleanPhone := strings.TrimPrefix(strings.TrimSpace(contact.PhoneNumber), "+")
	rcpt := whatsapp.Recipient{Phone: cleanPhone}
	waMsgID, err := a.WhatsApp.SendTextMessage(ctx, waClientAccount, rcpt, text)
	if err != nil {
		return err
	}

	// Resolve or create real Contact so outgoing message never uses uuid.Nil and always appears in Conversations
	contactID := contact.ID
	if contactID == uuid.Nil {
		var existing models.Contact
		if err := a.DB.Where("organization_id = ? AND phone_number = ?", orgID, cleanPhone).First(&existing).Error; err == nil {
			contactID = existing.ID
		} else {
			newContact := models.Contact{
				OrganizationID:  orgID,
				PhoneNumber:     cleanPhone,
				ProfileName:     cleanPhone,
				WhatsAppAccount: waAccount.Name,
			}
			if createErr := a.DB.Create(&newContact).Error; createErr == nil {
				contactID = newContact.ID
			}
		}
	}

	if contactID != uuid.Nil {
		outMsg := models.Message{
			OrganizationID:    orgID,
			WhatsAppAccount:   waAccount.Name,
			ContactID:         contactID,
			WhatsAppMessageID: waMsgID,
			Direction:         models.DirectionOutgoing,
			MessageType:       models.MessageTypeText,
			Content:           text,
			Status:            models.MessageStatusSent,
			Metadata:          models.JSONB(meta),
		}
		_ = a.DB.Create(&outMsg)
	}
	return nil
}

// sendMeetingICSEmail sends an RFC 5545 calendar invite (.ics) via SMTP to client + CC team/people.
func (a *App) sendMeetingICSEmail(meeting *models.ScheduledMeeting, recipients []string) error {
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

	dtStamp := time.Now().UTC().Format("20060102T150405Z")
	dtStart := meeting.StartTime.UTC().Format("20060102T150405Z")
	dtEnd := meeting.EndTime.UTC().Format("20060102T150405Z")

	var attendeeLines strings.Builder
	for _, rcpt := range recipients {
		attendeeLines.WriteString(fmt.Sprintf("ATTENDEE;RSVP=TRUE:mailto:%s\r\n", rcpt))
	}

	ics := fmt.Sprintf(
		"BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//NexWhat//Meeting Scheduler//EN\r\nMETHOD:REQUEST\r\n"+
			"BEGIN:VEVENT\r\nUID:%s@nexwhat.nexteir.in\r\nDTSTAMP:%s\r\nDTSTART:%s\r\nDTEND:%s\r\n"+
			"SUMMARY:%s\r\nDESCRIPTION:%s\\n\\nJoin Link: %s\r\nLOCATION:%s\r\nORGANIZER:mailto:%s\r\n%s"+
			"STATUS:CONFIRMED\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
		meeting.ID.String(), dtStamp, dtStart, dtEnd,
		strings.ReplaceAll(meeting.Title, "\n", " "),
		strings.ReplaceAll(meeting.Description, "\n", "\\n"),
		meeting.MeetingLink, meeting.MeetingLink, envelopeFrom, attendeeLines.String(),
	)

	boundary := "NEXTEIR_NEXWHAT_MEETING_BOUNDARY"
	toHeader := strings.Join(recipients, ", ")
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: 📅 %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=%s\r\n\r\n"+
			"--%s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Meeting Confirmed!\r\n\r\nTitle: %s\r\nDate & Time: %s (%s)\r\nJoin Link: %s\r\n\r\n%s\r\n\r\n"+
			"--%s\r\nContent-Type: text/calendar; charset=UTF-8; method=REQUEST; name=\"invite.ics\"\r\nContent-Disposition: attachment; filename=\"invite.ics\"\r\n\r\n"+
			"%s\r\n--%s--\r\n",
		cfg.From, toHeader, meeting.Title, boundary,
		boundary,
		meeting.Title, meeting.StartTime.Format("Mon, 02 Jan 2006 at 3:04 PM"), meeting.Timezone, meeting.MeetingLink, meeting.Description,
		boundary, ics, boundary,
	)

	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}
	if port == 465 {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: cfg.Host})
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, cfg.Host)
		if err != nil {
			return err
		}
		defer client.Close()
		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
		if err := client.Mail(envelopeFrom); err != nil {
			return err
		}
		for _, r := range recipients {
			_ = client.Rcpt(r)
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		_, _ = w.Write([]byte(body))
		return w.Close()
	}
	return smtp.SendMail(addr, auth, envelopeFrom, recipients, []byte(body))
}

// --- Google Calendar API v3 ---
func refreshGoogleAccessToken(ctx context.Context, cfg models.JSONB) (string, error) {
	if token := jsonbStr(cfg, "access_token"); token != "" && jsonbStr(cfg, "refresh_token") == "" {
		return token, nil
	}
	clientID := jsonbStr(cfg, "client_id")
	clientSecret := jsonbStr(cfg, "client_secret")
	refreshToken := jsonbStr(cfg, "refresh_token")
	if clientID == "" || clientSecret == "" || refreshToken == "" {
		return "", fmt.Errorf("Google Calendar requires client_id, client_secret, and refresh_token (or access_token)")
	}
	form := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Google OAuth error (%d): %s", resp.StatusCode, string(raw))
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("invalid Google token response")
	}
	return out.AccessToken, nil
}

func createGoogleCalendarEvent(ctx context.Context, cfg models.JSONB, title, desc string, start, end time.Time, tz string, attendees []string) (string, string, error) {
	token, err := refreshGoogleAccessToken(ctx, cfg)
	if err != nil {
		return "", "", err
	}
	calID := jsonbStr(cfg, "calendar_id")
	if calID == "" {
		calID = "primary"
	}

	attList := make([]map[string]string, 0, len(attendees))
	for _, e := range attendees {
		attList = append(attList, map[string]string{"email": e})
	}

	payload := map[string]any{
		"summary":     title,
		"description": desc,
		"start":       map[string]string{"dateTime": start.Format(time.RFC3339), "timeZone": tz},
		"end":         map[string]string{"dateTime": end.Format(time.RFC3339), "timeZone": tz},
		"attendees":   attList,
		"conferenceData": map[string]any{
			"createRequest": map[string]any{
				"requestId":             uuid.New().String(),
				"conferenceSolutionKey": map[string]string{"type": "hangoutsMeet"},
			},
		},
	}
	bodyBytes, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("https://www.googleapis.com/calendar/v3/calendars/%s/events?conferenceDataVersion=1&sendUpdates=all", url.PathEscape(calID))
	req, _ := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Google Calendar HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		ID          string `json:"id"`
		HangoutLink string `json:"hangoutLink"`
		HTMLLink    string `json:"htmlLink"`
	}
	_ = json.Unmarshal(raw, &out)
	link := out.HangoutLink
	if link == "" {
		link = out.HTMLLink
	}
	return out.ID, link, nil
}

// --- Microsoft Outlook / Graph API ---
func refreshOutlookAccessToken(ctx context.Context, cfg models.JSONB) (string, error) {
	if token := jsonbStr(cfg, "access_token"); token != "" && jsonbStr(cfg, "refresh_token") == "" {
		return token, nil
	}
	tenant := jsonbStr(cfg, "tenant_id")
	if tenant == "" {
		tenant = "common"
	}
	clientID := jsonbStr(cfg, "client_id")
	clientSecret := jsonbStr(cfg, "client_secret")
	refreshToken := jsonbStr(cfg, "refresh_token")
	if clientID == "" || clientSecret == "" || refreshToken == "" {
		return "", fmt.Errorf("Outlook requires client_id, client_secret, and refresh_token (or access_token)")
	}
	form := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
		"scope":         {"https://graph.microsoft.com/Calendars.ReadWrite offline_access"},
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenant), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Microsoft OAuth error (%d): %s", resp.StatusCode, string(raw))
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("invalid Microsoft token response")
	}
	return out.AccessToken, nil
}

func createOutlookCalendarEvent(ctx context.Context, cfg models.JSONB, title, desc string, start, end time.Time, tz string, attendees []string) (string, string, error) {
	token, err := refreshOutlookAccessToken(ctx, cfg)
	if err != nil {
		return "", "", err
	}
	attList := make([]map[string]any, 0, len(attendees))
	for _, e := range attendees {
		attList = append(attList, map[string]any{
			"emailAddress": map[string]string{"address": e},
			"type":         "required",
		})
	}
	payload := map[string]any{
		"subject":         title,
		"body":            map[string]string{"contentType": "Text", "content": desc},
		"start":           map[string]string{"dateTime": start.Format("2006-01-02T15:04:05"), "timeZone": tz},
		"end":             map[string]string{"dateTime": end.Format("2006-01-02T15:04:05"), "timeZone": tz},
		"attendees":       attList,
		"isOnlineMeeting": true,
		"onlineMeetingProvider": "teamsForBusiness",
	}
	bodyBytes, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://graph.microsoft.com/v1.0/me/events", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Outlook Calendar HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		ID            string `json:"id"`
		WebLink       string `json:"webLink"`
		OnlineMeeting struct {
			JoinURL string `json:"joinUrl"`
		} `json:"onlineMeeting"`
	}
	_ = json.Unmarshal(raw, &out)
	link := out.OnlineMeeting.JoinURL
	if link == "" {
		link = out.WebLink
	}
	return out.ID, link, nil
}

// --- Zoom Server-to-Server OAuth ---
func createZoomMeeting(ctx context.Context, cfg models.JSONB, title string, start time.Time, durationMins int, tz string) (string, string, error) {
	accountID := jsonbStr(cfg, "account_id")
	clientID := jsonbStr(cfg, "client_id")
	clientSecret := jsonbStr(cfg, "client_secret")
	if accountID == "" || clientID == "" || clientSecret == "" {
		return "", "", fmt.Errorf("Zoom requires account_id, client_id, and client_secret")
	}
	tokenURL := fmt.Sprintf("https://zoom.us/oauth/token?grant_type=account_credentials&account_id=%s", url.QueryEscape(accountID))
	req, _ := http.NewRequestWithContext(ctx, "POST", tokenURL, nil)
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Zoom token error (%d)", resp.StatusCode)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(raw, &tok)
	if tok.AccessToken == "" {
		return "", "", fmt.Errorf("empty Zoom access token")
	}

	payload := map[string]any{
		"topic":      title,
		"type":       2,
		"start_time": start.Format("2006-01-02T15:04:05"),
		"duration":   durationMins,
		"timezone":   tz,
	}
	bodyBytes, _ := json.Marshal(payload)
	mReq, _ := http.NewRequestWithContext(ctx, "POST", "https://api.zoom.us/v2/users/me/meetings", bytes.NewReader(bodyBytes))
	mReq.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	mReq.Header.Set("Content-Type", "application/json")
	mResp, err := http.DefaultClient.Do(mReq)
	if err != nil {
		return "", "", err
	}
	defer mResp.Body.Close()
	mRaw, _ := io.ReadAll(mResp.Body)
	if mResp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Zoom meeting HTTP %d", mResp.StatusCode)
	}
	var out struct {
		ID      int64  `json:"id"`
		JoinURL string `json:"join_url"`
	}
	_ = json.Unmarshal(mRaw, &out)
	return fmt.Sprintf("%d", out.ID), out.JoinURL, nil
}

// --- Async CRM, Google Sheets, Slack & Webhook Dispatch ---
func (a *App) dispatchLeadIntegrations(orgID uuid.UUID, lead models.Lead, meeting *models.ScheduledMeeting) {
	var integrations []models.OrgIntegration
	_ = a.DB.Where("organization_id = ? AND is_enabled = true AND category IN ?", orgID, []string{"crm", "notifications"}).Find(&integrations)
	if len(integrations) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	eventPayload := map[string]any{
		"event":          "lead.captured",
		"lead_id":        lead.ID,
		"contact_name":   lead.ContactName,
		"phone_number":   lead.PhoneNumber,
		"intent_level":   lead.IntentLevel,
		"source_type":    lead.SourceType,
		"source_name":    lead.SourceName,
		"summary":        lead.Summary,
		"extracted_data": lead.ExtractedData,
		"stage":          lead.Stage,
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	}
	if meeting != nil {
		eventPayload["event"] = "meeting.scheduled"
		eventPayload["meeting"] = map[string]any{
			"id":           meeting.ID,
			"provider":     meeting.Provider,
			"title":        meeting.Title,
			"start_time":   meeting.StartTime,
			"meeting_link": meeting.MeetingLink,
			"client_email": meeting.ClientEmail,
		}
	}

	for _, integ := range integrations {
		switch integ.Provider {
		case "slack":
			webhookURL := jsonbStr(integ.Config, "webhook_url")
			if webhookURL == "" {
				continue
			}
			msg := fmt.Sprintf("🔥 *New WhatsApp Lead:* %s (`%s`)\n*Intent:* %s | *Source:* %s\n*Wants:* %s",
				lead.ContactName, lead.PhoneNumber, strings.ToUpper(lead.IntentLevel), lead.SourceName, lead.Summary)
			if meeting != nil {
				msg = fmt.Sprintf("📅 *Meeting Auto-Scheduled:* %s (`%s`)\n*Time:* %s (%s)\n*Link:* %s\n*Client Email:* %s",
					lead.ContactName, lead.PhoneNumber, meeting.StartTime.Format("Mon, 02 Jan 3:04 PM"), meeting.Timezone, meeting.MeetingLink, meeting.ClientEmail)
			}
			_ = postJSONWebhook(ctx, webhookURL, "", map[string]any{"text": msg})

		case "google_sheets", "zapier_webhook", "zoho_crm", "salesforce":
			webhookURL := jsonbStr(integ.Config, "webhook_url")
			if webhookURL == "" {
				continue
			}
			_ = postJSONWebhook(ctx, webhookURL, jsonbStr(integ.Config, "webhook_secret"), eventPayload)

		case "hubspot":
			token := jsonbStr(integ.Config, "access_token")
			if token == "" {
				continue
			}
			email := ""
			if meeting != nil {
				email = meeting.ClientEmail
			}
			props := map[string]string{
				"firstname": lead.ContactName,
				"phone":     lead.PhoneNumber,
				"hs_lead_status": "NEW",
			}
			if email != "" {
				props["email"] = email
			}
			b, _ := json.Marshal(map[string]any{"properties": props})
			req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.hubapi.com/crm/v3/objects/contacts", bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			if resp, err := http.DefaultClient.Do(req); err == nil {
				resp.Body.Close()
			}
		}
	}
}

func postJSONWebhook(ctx context.Context, targetURL, secret string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "NexWhat-Integrations/1.0")
	if secret != "" {
		req.Header.Set("X-NexWhat-Secret", secret)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("endpoint returned HTTP %d", resp.StatusCode)
	}
	return nil
}
