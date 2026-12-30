package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/middleware"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// PlanTierInfo holds pricing (in INR) and limits for a subscription tier.
type PlanTierInfo struct {
	ID           string
	Name         string
	MonthlyPrice int // INR
	AnnualPrice  int // INR per month (billed annually = AnnualPrice * 12)
	PhoneNumbers int
	Contacts     int
	AgentSeats   int
}

var subscriptionPlans = map[string]PlanTierInfo{
	"starter": {
		ID:           "starter",
		Name:         "Starter",
		MonthlyPrice: 299,
		AnnualPrice:  239,
		PhoneNumbers: 1,
		Contacts:     2500,
		AgentSeats:   2,
	},
	"growth": {
		ID:           "growth",
		Name:         "Growth",
		MonthlyPrice: 599,
		AnnualPrice:  479,
		PhoneNumbers: 2,
		Contacts:     25000,
		AgentSeats:   5,
	},
	"pro": {
		ID:           "pro",
		Name:         "Pro Max",
		MonthlyPrice: 999,
		AnnualPrice:  799,
		PhoneNumbers: 5,
		Contacts:     100000,
		AgentSeats:   15,
	},
}

// OrgSubscriptionState is the normalized subscription status of an organization.
type OrgSubscriptionState struct {
	PlanTier          string `json:"plan_tier"`
	Status            string `json:"status"`
	BillingCycle      string `json:"billing_cycle"`
	PaidAt            string `json:"paid_at,omitempty"`
	ExpiresAt         string `json:"expires_at,omitempty"`
	ActivationRequest any    `json:"activation_request,omitempty"`
	Invoices          any    `json:"invoices,omitempty"`
}

// ExtractOrgSubscription reads plan_tier and status from Organization.Settings.
// Legacy organizations without explicit status/plan_tier remain active on "growth"
// so existing deployments are not locked out; all new signups explicitly store
// status="pending_payment" and plan_tier="none".
func ExtractOrgSubscription(settings models.JSONB) OrgSubscriptionState {
	state := OrgSubscriptionState{
		PlanTier:     "growth",
		Status:       "active",
		BillingCycle: "annual",
	}
	if settings == nil {
		return state
	}
	if p, ok := settings["plan_tier"].(string); ok && p != "" {
		state.PlanTier = strings.ToLower(strings.TrimSpace(p))
	}
	if s, ok := settings["status"].(string); ok && s != "" {
		state.Status = strings.ToLower(strings.TrimSpace(s))
	}
	if c, ok := settings["billing_cycle"].(string); ok && c != "" {
		state.BillingCycle = strings.ToLower(strings.TrimSpace(c))
	}
	if paidAt, ok := settings["paid_at"].(string); ok {
		state.PaidAt = paidAt
	}
	if expiresAt, ok := settings["expires_at"].(string); ok {
		state.ExpiresAt = expiresAt
	}
	if req, ok := settings["plan_activation_request"]; ok {
		state.ActivationRequest = req
	}
	if inv, ok := settings["invoices"]; ok {
		state.Invoices = inv
	}
	return state
}

// IsActive returns true if the organization has an active paid or admin-activated plan.
func (s OrgSubscriptionState) IsActive() bool {
	if s.Status != "active" {
		return false
	}
	return s.PlanTier == "starter" || s.PlanTier == "growth" || s.PlanTier == "pro"
}

// HasFeature checks tier-level entitlements for an active subscription.
func (s OrgSubscriptionState) HasFeature(feature string) bool {
	if !s.IsActive() {
		return false
	}
	switch feature {
	case "core":
		return true
	case "chatbot", "calling":
		return s.PlanTier == "growth" || s.PlanTier == "pro"
	case "enterprise":
		return s.PlanTier == "pro"
	default:
		return true
	}
}

// getOrgSubscription loads the current subscription state for an organization ID.
func (a *App) getOrgSubscription(orgID uuid.UUID) (OrgSubscriptionState, string) {
	if orgID == uuid.Nil {
		return OrgSubscriptionState{PlanTier: "pro", Status: "active", BillingCycle: "annual"}, ""
	}
	var org models.Organization
	if err := a.DB.Select("id", "name", "settings").Where("id = ?", orgID).First(&org).Error; err != nil {
		return OrgSubscriptionState{PlanTier: "none", Status: "pending_payment"}, ""
	}
	return ExtractOrgSubscription(org.Settings), org.Name
}

// requiredFeatureForAPIPath determines which plan feature is required for a given API path.
// Returns "" if the path is always allowed without a paid plan.
func requiredFeatureForAPIPath(path string) string {
	// Always allowed for authenticated users regardless of plan status
	if !strings.HasPrefix(path, "/api/") {
		return ""
	}
	exemptPrefixes := []string{
		"/api/auth/",
		"/api/me",
		"/api/billing/",
		"/api/admin/",
		"/api/webhook",
		"/api/config",
	}
	for _, prefix := range exemptPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix) {
			return ""
		}
	}

	// Tier-specific feature paths
	if strings.HasPrefix(path, "/api/chatbot") ||
		strings.HasPrefix(path, "/api/agents") ||
		strings.HasPrefix(path, "/api/knowledge") ||
		strings.HasPrefix(path, "/api/transfers") ||
		strings.HasPrefix(path, "/api/ai-contexts") {
		return "chatbot"
	}
	if strings.HasPrefix(path, "/api/calls") ||
		strings.HasPrefix(path, "/api/calling") ||
		strings.HasPrefix(path, "/api/ivr") {
		return "calling"
	}
	if strings.HasPrefix(path, "/api/webhooks") ||
		strings.HasPrefix(path, "/api/api-keys") ||
		strings.HasPrefix(path, "/api/custom-actions") ||
		strings.HasPrefix(path, "/api/roles") ||
		strings.HasPrefix(path, "/api/sso") {
		return "enterprise"
	}

	// All other /api/* routes require at least an active core plan
	return "core"
}

// PlanEnforcementMiddleware blocks feature APIs for organizations without an active plan
// and enforces tier-based feature entitlements. Super admins always bypass.
func (a *App) PlanEnforcementMiddleware() fastglue.FastMiddleware {
	return func(r *fastglue.Request) *fastglue.Request {
		if string(r.RequestCtx.Method()) == "OPTIONS" {
			return r
		}

		path := string(r.RequestCtx.Path())
		feature := requiredFeatureForAPIPath(path)
		if feature == "" {
			return r
		}

		// Super admins always bypass plan gating
		if isSuperAdmin, ok := r.RequestCtx.UserValue(middleware.ContextKeyIsSuperAdmin).(bool); ok && isSuperAdmin {
			return r
		}

		orgID, ok := r.RequestCtx.UserValue(middleware.ContextKeyOrganizationID).(uuid.UUID)
		if !ok || orgID == uuid.Nil {
			return r
		}

		sub, _ := a.getOrgSubscription(orgID)

		if !sub.IsActive() {
			_ = r.SendErrorEnvelope(
				fasthttp.StatusPaymentRequired,
				"An active subscription plan is required to access this feature. Please purchase a plan in Billing.",
				map[string]any{
					"error_type":          "plan_required",
					"subscription_status": sub.Status,
					"plan_tier":           sub.PlanTier,
				},
				"PlanRequiredError",
			)
			return nil
		}

		if !sub.HasFeature(feature) {
			requiredTier := "Growth"
			if feature == "enterprise" {
				requiredTier = "Pro Max"
			}
			_ = r.SendErrorEnvelope(
				fasthttp.StatusForbidden,
				fmt.Sprintf("Your current %s plan does not include this feature. Upgrade to %s to unlock it.", sub.PlanTier, requiredTier),
				map[string]any{
					"error_type":       "plan_upgrade_required",
					"required_feature": feature,
					"required_tier":    requiredTier,
					"plan_tier":        sub.PlanTier,
				},
				"PlanUpgradeRequiredError",
			)
			return nil
		}

		return r
	}
}

// GetBillingSubscription returns the current organization's live subscription and usage telemetry.
func (a *App) GetBillingSubscription(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	sub, orgName := a.getOrgSubscription(orgID)

	var phoneNumbersCount int64
	_ = a.DB.Model(&models.WhatsAppAccount{}).Where("organization_id = ?", orgID).Count(&phoneNumbersCount)

	var contactsCount int64
	_ = a.DB.Model(&models.Contact{}).Where("organization_id = ?", orgID).Count(&contactsCount)

	var agentsCount int64
	_ = a.DB.Model(&models.User{}).Where("organization_id = ?", orgID).Count(&agentsCount)

	var messagesCount int64
	monthStart := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -time.Now().UTC().Day()+1)
	_ = a.DB.Model(&models.Message{}).Where("organization_id = ? AND created_at >= ?", orgID, monthStart).Count(&messagesCount)

	var primaryAccount models.WhatsAppAccount
	hasConnectedAccount := false
	wabaID := ""
	phoneDisplay := ""
	if err := a.DB.Where("organization_id = ?", orgID).First(&primaryAccount).Error; err == nil {
		hasConnectedAccount = true
		wabaID = primaryAccount.BusinessID
		phoneDisplay = primaryAccount.Name
		if phoneDisplay == "" {
			phoneDisplay = primaryAccount.PhoneID
		}
	}

	razorpayEnabled := a.Config.Razorpay.KeyID != "" && a.Config.Razorpay.KeySecret != ""

	return r.SendEnvelope(map[string]any{
		"organization_id":    orgID.String(),
		"organization_name":  orgName,
		"plan_tier":          sub.PlanTier,
		"status":             sub.Status,
		"is_active":          sub.IsActive(),
		"billing_cycle":      sub.BillingCycle,
		"paid_at":            sub.PaidAt,
		"expires_at":         sub.ExpiresAt,
		"activation_request": sub.ActivationRequest,
		"invoices":           sub.Invoices,
		"razorpay_enabled":   razorpayEnabled,
		"razorpay_key_id":    a.Config.Razorpay.KeyID,
		"usage": map[string]any{
			"phone_numbers_count":   phoneNumbersCount,
			"contacts_count":        contactsCount,
			"agents_count":          agentsCount,
			"conversations_count":   messagesCount,
			"has_connected_account": hasConnectedAccount,
			"connected_waba_id":     wabaID,
			"connected_phone":       phoneDisplay,
		},
	})
}

// CreateRazorpayOrder creates a Razorpay order for purchasing/upgrading a plan.
func (a *App) CreateRazorpayOrder(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	if a.Config.Razorpay.KeyID == "" || a.Config.Razorpay.KeySecret == "" {
		return r.SendErrorEnvelope(fasthttp.StatusServiceUnavailable, "Online payment gateway is not configured yet. Please request manual activation or contact support.", nil, "")
	}

	var req struct {
		PlanTier     string `json:"plan_tier"`
		BillingCycle string `json:"billing_cycle"` // monthly | annual
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	planTier := strings.ToLower(strings.TrimSpace(req.PlanTier))
	plan, ok := subscriptionPlans[planTier]
	if !ok {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid plan tier selected", nil, "")
	}

	cycle := strings.ToLower(strings.TrimSpace(req.BillingCycle))
	if cycle != "monthly" && cycle != "annual" {
		cycle = "annual"
	}

	baseAmountINR := plan.MonthlyPrice
	if cycle == "annual" {
		baseAmountINR = plan.AnnualPrice * 12
	}
	// Include 18% GST
	gstINR := (baseAmountINR * 18) / 100
	totalINR := baseAmountINR + gstINR
	amountPaise := totalINR * 100

	receiptID := fmt.Sprintf("nw_%s_%d", orgID.String()[:8], time.Now().Unix())
	orderPayload := map[string]any{
		"amount":   amountPaise,
		"currency": "INR",
		"receipt":  receiptID,
		"notes": map[string]string{
			"organization_id": orgID.String(),
			"plan_tier":       planTier,
			"billing_cycle":   cycle,
		},
	}

	payloadBytes, _ := json.Marshal(orderPayload)
	httpReq, err := http.NewRequestWithContext(r.RequestCtx, http.MethodPost, "https://api.razorpay.com/v1/orders", bytes.NewReader(payloadBytes))
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to prepare payment order", nil, "")
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.SetBasicAuth(a.Config.Razorpay.KeyID, a.Config.Razorpay.KeySecret)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		a.Log.Error("Razorpay order creation failed", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "Unable to reach Razorpay payment gateway", nil, "")
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		a.Log.Error("Razorpay order API error", "status", resp.StatusCode, "body", string(body))
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "Payment gateway rejected order request", nil, "")
	}

	var rzResp struct {
		ID       string `json:"id"`
		Amount   int    `json:"amount"`
		Currency string `json:"currency"`
	}
	if err := json.Unmarshal(body, &rzResp); err != nil || rzResp.ID == "" {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Invalid response from payment gateway", nil, "")
	}

	return r.SendEnvelope(map[string]any{
		"order_id":        rzResp.ID,
		"amount":          rzResp.Amount,
		"currency":        rzResp.Currency,
		"key_id":          a.Config.Razorpay.KeyID,
		"plan_tier":       planTier,
		"plan_name":       plan.Name,
		"billing_cycle":   cycle,
		"base_amount_inr": baseAmountINR,
		"gst_inr":         gstINR,
		"total_inr":       totalINR,
	})
}

// VerifyRazorpayPayment verifies the Razorpay signature and immediately activates the organization's plan.
func (a *App) VerifyRazorpayPayment(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	if a.Config.Razorpay.KeySecret == "" {
		return r.SendErrorEnvelope(fasthttp.StatusServiceUnavailable, "Payment gateway is not configured", nil, "")
	}

	var req struct {
		RazorpayOrderID   string `json:"razorpay_order_id"`
		RazorpayPaymentID string `json:"razorpay_payment_id"`
		RazorpaySignature string `json:"razorpay_signature"`
		PlanTier          string `json:"plan_tier"`
		BillingCycle      string `json:"billing_cycle"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	if req.RazorpayOrderID == "" || req.RazorpayPaymentID == "" || req.RazorpaySignature == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Missing payment verification parameters", nil, "")
	}

	planTier := strings.ToLower(strings.TrimSpace(req.PlanTier))
	plan, ok := subscriptionPlans[planTier]
	if !ok {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid plan tier", nil, "")
	}

	// Verify HMAC-SHA256 signature: order_id|payment_id
	expectedPayload := req.RazorpayOrderID + "|" + req.RazorpayPaymentID
	mac := hmac.New(sha256.New, []byte(a.Config.Razorpay.KeySecret))
	mac.Write([]byte(expectedPayload))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedSignature), []byte(req.RazorpaySignature)) {
		a.Log.Warn("Invalid Razorpay signature", "org_id", orgID, "order_id", req.RazorpayOrderID)
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Payment signature verification failed", nil, "")
	}

	cycle := strings.ToLower(strings.TrimSpace(req.BillingCycle))
	if cycle != "monthly" && cycle != "annual" {
		cycle = "annual"
	}

	var org models.Organization
	if err := a.DB.Where("id = ?", orgID).First(&org).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusNotFound, "Organization not found", nil, "")
	}

	if org.Settings == nil {
		org.Settings = make(models.JSONB)
	}

	now := time.Now().UTC()
	expiresAt := now.AddDate(0, 1, 0)
	baseAmountINR := plan.MonthlyPrice
	cycleLabel := "Monthly Billing"
	if cycle == "annual" {
		expiresAt = now.AddDate(1, 0, 0)
		baseAmountINR = plan.AnnualPrice * 12
		cycleLabel = "Annual Billing"
	}
	gstINR := (baseAmountINR * 18) / 100
	totalINR := baseAmountINR + gstINR

	// Append invoice to history
	var invoices []any
	if existing, ok := org.Settings["invoices"].([]any); ok {
		invoices = existing
	}
	invoiceID := fmt.Sprintf("INV-%s-%s", now.Format("20060102"), strings.ToUpper(req.RazorpayPaymentID[max(0, len(req.RazorpayPaymentID)-6):]))
	newInvoice := map[string]any{
		"id":          invoiceID,
		"date":        now.Format("02 Jan 2006"),
		"description": fmt.Sprintf("%s Plan • %s", plan.Name, cycleLabel),
		"amount":      fmt.Sprintf("₹%d", baseAmountINR),
		"tax":         fmt.Sprintf("₹%d (18%% GST)", gstINR),
		"total":       fmt.Sprintf("₹%d", totalINR),
		"status":      "paid",
		"payment_id":  req.RazorpayPaymentID,
		"order_id":    req.RazorpayOrderID,
	}
	invoices = append([]any{newInvoice}, invoices...)

	org.Settings["plan_tier"] = planTier
	org.Settings["status"] = "active"
	org.Settings["billing_cycle"] = cycle
	org.Settings["paid_at"] = now.Format(time.RFC3339)
	org.Settings["expires_at"] = expiresAt.Format(time.RFC3339)
	org.Settings["last_payment_id"] = req.RazorpayPaymentID
	org.Settings["invoices"] = invoices
	delete(org.Settings, "plan_activation_request")

	if err := a.DB.Model(&org).Update("settings", org.Settings).Error; err != nil {
		a.Log.Error("Failed to activate plan after Razorpay verification", "error", err, "org_id", orgID)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Payment verified but failed to activate plan. Please contact support.", nil, "")
	}

	a.Log.Info("Organization plan activated via Razorpay", "org_id", orgID, "plan_tier", planTier, "payment_id", req.RazorpayPaymentID)

	return r.SendEnvelope(map[string]any{
		"success":       true,
		"message":       fmt.Sprintf("%s Plan activated successfully!", plan.Name),
		"plan_tier":     planTier,
		"status":        "active",
		"billing_cycle": cycle,
		"expires_at":    expiresAt.Format(time.RFC3339),
		"invoice":       newInvoice,
	})
}

// RequestPlanActivation lets an organization request manual activation (e.g. bank transfer / UPI / admin override).
func (a *App) RequestPlanActivation(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}

	var req struct {
		PlanTier     string `json:"plan_tier"`
		BillingCycle string `json:"billing_cycle"`
		Notes        string `json:"notes"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	planTier := strings.ToLower(strings.TrimSpace(req.PlanTier))
	if _, ok := subscriptionPlans[planTier]; !ok {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid plan tier", nil, "")
	}

	cycle := strings.ToLower(strings.TrimSpace(req.BillingCycle))
	if cycle != "monthly" && cycle != "annual" {
		cycle = "annual"
	}

	var org models.Organization
	if err := a.DB.Where("id = ?", orgID).First(&org).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusNotFound, "Organization not found", nil, "")
	}

	if org.Settings == nil {
		org.Settings = make(models.JSONB)
	}

	activationReq := map[string]any{
		"plan_tier":     planTier,
		"billing_cycle": cycle,
		"notes":         strings.TrimSpace(req.Notes),
		"status":        "pending",
		"requested_at":  time.Now().UTC().Format(time.RFC3339),
	}
	org.Settings["plan_activation_request"] = activationReq

	if err := a.DB.Model(&org).Update("settings", org.Settings).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to submit activation request", nil, "")
	}

	a.Log.Info("Plan activation requested", "org_id", orgID, "plan_tier", planTier)

	return r.SendEnvelope(map[string]any{
		"success": true,
		"message": "Plan activation request submitted. Our team will activate your workspace shortly.",
		"request": activationReq,
	})
}
