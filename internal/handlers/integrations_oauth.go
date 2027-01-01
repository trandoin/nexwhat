package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

// oauthStatePayload is HMAC-signed so callbacks can securely identify orgID + provider without needing cookies.
type oauthStatePayload struct {
	OrgID    string `json:"org_id"`
	Provider string `json:"provider"`
	Shop     string `json:"shop,omitempty"`
	Exp      int64  `json:"exp"`
}

func (a *App) signOAuthState(p oauthStatePayload) string {
	b, _ := json.Marshal(p)
	enc := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, []byte(a.Config.JWT.Secret))
	mac.Write([]byte(enc))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return enc + "." + sig
}

func (a *App) verifyOAuthState(token string) (*oauthStatePayload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid oauth state")
	}
	mac := hmac.New(sha256.New, []byte(a.Config.JWT.Secret))
	mac.Write([]byte(parts[0]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return nil, fmt.Errorf("invalid oauth state signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var p oauthStatePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if time.Now().Unix() > p.Exp {
		return nil, fmt.Errorf("oauth session expired, please try again")
	}
	return &p, nil
}

func (a *App) resolvePublicBaseURL(r *fastglue.Request) string {
	var ps models.PlatformSetting
	if err := a.DB.Where("key = 'app_public_url'").First(&ps).Error; err == nil && strings.TrimSpace(ps.Value) != "" {
		return strings.TrimRight(strings.TrimSpace(ps.Value), "/")
	}
	if envURL := strings.TrimRight(os.Getenv("APP_PUBLIC_URL"), "/"); envURL != "" {
		return envURL
	}
	scheme := "https"
	host := string(r.RequestCtx.Host())
	if strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1") {
		scheme = "http"
	}
	if proto := string(r.RequestCtx.Request.Header.Peek("X-Forwarded-Proto")); proto != "" {
		scheme = proto
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

func (a *App) getPlatformOAuthCreds(provider string) (clientID, clientSecret string) {
	// Check PlatformSetting table first (if configured in Master Portal), then environment variables
	prefix := strings.ToUpper(provider)
	keyMap := map[string][2]string{
		"google_calendar":  {"GOOGLE_OAUTH_CLIENT_ID", "GOOGLE_OAUTH_CLIENT_SECRET"},
		"google_sheets":    {"GOOGLE_OAUTH_CLIENT_ID", "GOOGLE_OAUTH_CLIENT_SECRET"},
		"outlook_calendar": {"MICROSOFT_OAUTH_CLIENT_ID", "MICROSOFT_OAUTH_CLIENT_SECRET"},
		"shopify":          {"SHOPIFY_API_KEY", "SHOPIFY_API_SECRET"},
		"hubspot":          {"HUBSPOT_CLIENT_ID", "HUBSPOT_CLIENT_SECRET"},
		"zoom":             {"ZOOM_CLIENT_ID", "ZOOM_CLIENT_SECRET"},
		"slack":            {"SLACK_CLIENT_ID", "SLACK_CLIENT_SECRET"},
		"zoho_crm":         {"ZOHO_CLIENT_ID", "ZOHO_CLIENT_SECRET"},
		"salesforce":       {"SALESFORCE_CLIENT_ID", "SALESFORCE_CLIENT_SECRET"},
		"stripe":           {"STRIPE_CLIENT_ID", "STRIPE_SECRET_KEY"},
		"razorpay":         {"RAZORPAY_CLIENT_ID", "RAZORPAY_CLIENT_SECRET"},
	}
	pair, ok := keyMap[provider]
	if !ok {
		return os.Getenv(prefix + "_CLIENT_ID"), os.Getenv(prefix + "_CLIENT_SECRET")
	}
	clientID = strings.TrimSpace(os.Getenv(pair[0]))
	clientSecret = strings.TrimSpace(os.Getenv(pair[1]))
	if clientID == "" {
		var s models.PlatformSetting
		if err := a.DB.Where("key = ?", strings.ToLower(pair[0])).First(&s).Error; err == nil {
			clientID = strings.TrimSpace(s.Value)
		}
	}
	if clientSecret == "" {
		var s models.PlatformSetting
		if err := a.DB.Where("key = ?", strings.ToLower(pair[1])).First(&s).Error; err == nil {
			clientSecret = strings.TrimSpace(s.Value)
		}
	}
	return clientID, clientSecret
}

// StartIntegrationOAuth generates a 1-click consent/approval URL for the requested provider.
// POST /api/integrations/{provider}/oauth/start
func (a *App) StartIntegrationOAuth(r *fastglue.Request) error {
	orgID, err := a.getOrgID(r)
	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Unauthorized", nil, "")
	}
	provider, _ := r.RequestCtx.UserValue("provider").(string)
	provider = strings.TrimSpace(provider)

	var req struct {
		StoreURL string `json:"store_url"`
	}
	_ = a.decodeRequest(r, &req)

	baseURL := a.resolvePublicBaseURL(r)
	callbackURL := fmt.Sprintf("%s/api/integrations/oauth/%s/callback", baseURL, provider)
	state := a.signOAuthState(oauthStatePayload{
		OrgID:    orgID.String(),
		Provider: provider,
		Shop:     strings.TrimSpace(req.StoreURL),
		Exp:      time.Now().Add(20 * time.Minute).Unix(),
	})

	switch provider {
	// WooCommerce has a native 1-click REST approval flow (/wc-auth/v1/authorize) requiring ZERO platform OAuth app!
	case "woocommerce":
		store := strings.TrimRight(strings.TrimSpace(req.StoreURL), "/")
		if store == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Enter your WooCommerce store URL (e.g. https://mystore.com)", nil, "")
		}
		if !strings.HasPrefix(store, "http://") && !strings.HasPrefix(store, "https://") {
			store = "https://" + store
		}
		params := url.Values{
			"app_name":     {"NexWhat WhatsApp"},
			"scope":        {"read_write"},
			"user_id":      {state},
			"return_url":   {baseURL + "/integrations?connected=woocommerce"},
			"callback_url": {callbackURL},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": store + "/wc-auth/v1/authorize?" + params.Encode(),
		})

	case "google_calendar", "google_sheets":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click Google OAuth is not configured on the server yet (set GOOGLE_OAUTH_CLIENT_ID & GOOGLE_OAUTH_CLIENT_SECRET), or expand Advanced below.", nil, "")
		}
		scope := "https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/userinfo.email"
		if provider == "google_sheets" {
			scope = "https://www.googleapis.com/auth/spreadsheets https://www.googleapis.com/auth/userinfo.email"
		}
		params := url.Values{
			"client_id":     {clientID},
			"redirect_uri":  {callbackURL},
			"response_type": {"code"},
			"scope":         {scope},
			"access_type":   {"offline"},
			"prompt":        {"consent"},
			"state":         {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode(),
		})

	case "outlook_calendar":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click Microsoft OAuth is not configured on the server yet (set MICROSOFT_OAUTH_CLIENT_ID & MICROSOFT_OAUTH_CLIENT_SECRET), or expand Advanced below.", nil, "")
		}
		params := url.Values{
			"client_id":     {clientID},
			"redirect_uri":  {callbackURL},
			"response_type": {"code"},
			"scope":         {"offline_access User.Read Calendars.ReadWrite OnlineMeetings.ReadWrite"},
			"state":         {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": "https://login.microsoftonline.com/common/oauth2/v2.0/authorize?" + params.Encode(),
		})

	case "shopify":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click Shopify OAuth requires SHOPIFY_API_KEY & SHOPIFY_API_SECRET on the server, or expand Advanced below.", nil, "")
		}
		shop := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(req.StoreURL), "https://"), "http://")
		shop = strings.TrimRight(shop, "/")
		if shop == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Enter your Shopify store domain (e.g. mystore.myshopify.com)", nil, "")
		}
		if !strings.Contains(shop, ".") {
			shop += ".myshopify.com"
		}
		params := url.Values{
			"client_id":    {clientID},
			"scope":        {"read_products,read_orders,write_orders"},
			"redirect_uri": {callbackURL},
			"state":        {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": fmt.Sprintf("https://%s/admin/oauth/authorize?%s", shop, params.Encode()),
		})

	case "hubspot":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click HubSpot OAuth requires HUBSPOT_CLIENT_ID & HUBSPOT_CLIENT_SECRET on the server, or expand Advanced below.", nil, "")
		}
		params := url.Values{
			"client_id":    {clientID},
			"redirect_uri": {callbackURL},
			"scope":        {"crm.objects.contacts.read crm.objects.contacts.write"},
			"state":        {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": "https://app.hubspot.com/oauth/authorize?" + params.Encode(),
		})

	case "slack":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click Slack OAuth requires SLACK_CLIENT_ID & SLACK_CLIENT_SECRET on the server, or expand Advanced below.", nil, "")
		}
		params := url.Values{
			"client_id":    {clientID},
			"scope":        {"incoming-webhook"},
			"redirect_uri": {callbackURL},
			"state":        {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": "https://slack.com/oauth/v2/authorize?" + params.Encode(),
		})

	case "zoom":
		clientID, _ := a.getPlatformOAuthCreds(provider)
		if clientID == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "1-click Zoom OAuth requires ZOOM_CLIENT_ID & ZOOM_CLIENT_SECRET on the server, or expand Advanced below.", nil, "")
		}
		params := url.Values{
			"response_type": {"code"},
			"client_id":     {clientID},
			"redirect_uri":  {callbackURL},
			"state":         {state},
		}
		return r.SendEnvelope(map[string]any{
			"auth_url": "https://zoom.us/oauth/authorize?" + params.Encode(),
		})

	default:
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Use the quick setup form below to connect this provider.", nil, "")
	}
}

// HandleIntegrationOAuthCallback completes 1-click OAuth / WooCommerce approval callbacks and saves org credentials automatically.
// GET/POST /api/integrations/oauth/{provider}/callback
func (a *App) HandleIntegrationOAuthCallback(r *fastglue.Request) error {
	provider, _ := r.RequestCtx.UserValue("provider").(string)
	provider = strings.TrimSpace(provider)
	baseURL := a.resolvePublicBaseURL(r)

	// WooCommerce sends an async POST with JSON {user_id, consumer_key, consumer_secret}
	if provider == "woocommerce" && string(r.RequestCtx.Method()) == "POST" {
		var wcPayload struct {
			UserID         string `json:"user_id"`
			ConsumerKey    string `json:"consumer_key"`
			ConsumerSecret string `json:"consumer_secret"`
		}
		if err := json.Unmarshal(r.RequestCtx.PostBody(), &wcPayload); err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid WooCommerce callback payload", nil, "")
		}
		st, err := a.verifyOAuthState(wcPayload.UserID)
		if err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, err.Error(), nil, "")
		}
		orgID, err := uuid.Parse(st.OrgID)
		if err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid org", nil, "")
		}
		store := st.Shop
		if !strings.HasPrefix(store, "http://") && !strings.HasPrefix(store, "https://") && store != "" {
			store = "https://" + store
		}
		a.saveOAuthIntegration(orgID, "woocommerce", store, models.JSONB{
			"store_url":               store,
			"consumer_key":            wcPayload.ConsumerKey,
			"consumer_secret":         wcPayload.ConsumerSecret,
			"auto_sync_products":      true,
			"send_order_confirmation": true,
		})
		return r.SendEnvelope(map[string]string{"status": "ok"})
	}

	// Standard OAuth 2.0 GET callback (?code=...&state=...)
	code := string(r.RequestCtx.QueryArgs().Peek("code"))
	stateStr := string(r.RequestCtx.QueryArgs().Peek("state"))
	errParam := string(r.RequestCtx.QueryArgs().Peek("error"))
	if errParam != "" || code == "" || stateStr == "" {
		r.RequestCtx.Redirect(baseURL+"/integrations?oauth_error="+url.QueryEscape(fallbackStr(errParam, "cancelled")), fasthttp.StatusFound)
		return nil
	}

	st, err := a.verifyOAuthState(stateStr)
	if err != nil {
		r.RequestCtx.Redirect(baseURL+"/integrations?oauth_error="+url.QueryEscape(err.Error()), fasthttp.StatusFound)
		return nil
	}
	orgID, err := uuid.Parse(st.OrgID)
	if err != nil {
		r.RequestCtx.Redirect(baseURL+"/integrations?oauth_error=invalid_org", fasthttp.StatusFound)
		return nil
	}

	clientID, clientSecret := a.getPlatformOAuthCreds(provider)
	callbackURL := fmt.Sprintf("%s/api/integrations/oauth/%s/callback", baseURL, provider)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var saveErr error
	switch provider {
	case "google_calendar", "google_sheets":
		form := url.Values{
			"code":          {code},
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"redirect_uri":  {callbackURL},
			"grant_type":    {"authorization_code"},
		}
		tok, err := exchangeOAuthToken(ctx, "https://oauth2.googleapis.com/token", form, "")
		if err != nil {
			saveErr = err
		} else {
			a.saveOAuthIntegration(orgID, provider, "", models.JSONB{
				"client_id":             clientID,
				"client_secret":         clientSecret,
				"refresh_token":         tok.RefreshToken,
				"access_token":          tok.AccessToken,
				"calendar_id":           "primary",
				"auto_schedule":         true,
				"default_duration_mins": 30,
				"timezone":              "Asia/Kolkata",
				"send_whatsapp_confirm": true,
				"send_email_invite":     true,
			})
		}

	case "outlook_calendar":
		form := url.Values{
			"code":          {code},
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"redirect_uri":  {callbackURL},
			"grant_type":    {"authorization_code"},
		}
		tok, err := exchangeOAuthToken(ctx, "https://login.microsoftonline.com/common/oauth2/v2.0/token", form, "")
		if err != nil {
			saveErr = err
		} else {
			a.saveOAuthIntegration(orgID, provider, "", models.JSONB{
				"tenant_id":             "common",
				"client_id":             clientID,
				"client_secret":         clientSecret,
				"refresh_token":         tok.RefreshToken,
				"access_token":          tok.AccessToken,
				"auto_schedule":         true,
				"default_duration_mins": 30,
				"timezone":              "Asia/Kolkata",
				"send_whatsapp_confirm": true,
				"send_email_invite":     true,
			})
		}

	case "shopify":
		shop := string(r.RequestCtx.QueryArgs().Peek("shop"))
		if shop == "" {
			shop = st.Shop
		}
		form := url.Values{
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"code":          {code},
		}
		tok, err := exchangeOAuthToken(ctx, fmt.Sprintf("https://%s/admin/oauth/access_token", shop), form, "")
		if err != nil {
			saveErr = err
		} else {
			a.saveOAuthIntegration(orgID, "shopify", shop, models.JSONB{
				"store_domain":            shop,
				"access_token":            tok.AccessToken,
				"auto_sync_products":      true,
				"send_order_confirmation": true,
			})
		}

	case "hubspot":
		form := url.Values{
			"grant_type":    {"authorization_code"},
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"redirect_uri":  {callbackURL},
			"code":          {code},
		}
		tok, err := exchangeOAuthToken(ctx, "https://api.hubapi.com/oauth/v1/token", form, "")
		if err != nil {
			saveErr = err
		} else {
			a.saveOAuthIntegration(orgID, "hubspot", "", models.JSONB{
				"access_token":  tok.AccessToken,
				"refresh_token": tok.RefreshToken,
				"sync_scope":    "all_leads",
			})
		}

	case "slack":
		form := url.Values{
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"code":          {code},
			"redirect_uri":  {callbackURL},
		}
		req, _ := http.NewRequestWithContext(ctx, "POST", "https://slack.com/api/oauth.v2.access", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			saveErr = err
		} else {
			defer resp.Body.Close()
			raw, _ := io.ReadAll(resp.Body)
			var out struct {
				OK              bool `json:"ok"`
				IncomingWebhook struct {
					URL     string `json:"url"`
					Channel string `json:"channel"`
				} `json:"incoming_webhook"`
			}
			_ = json.Unmarshal(raw, &out)
			if !out.OK || out.IncomingWebhook.URL == "" {
				saveErr = fmt.Errorf("Slack did not return a webhook URL")
			} else {
				a.saveOAuthIntegration(orgID, "slack", out.IncomingWebhook.Channel, models.JSONB{
					"webhook_url":           out.IncomingWebhook.URL,
					"notify_hot_lead":       true,
					"notify_meeting_booked": true,
					"notify_new_order":      true,
				})
			}
		}

	case "zoom":
		form := url.Values{
			"grant_type":   {"authorization_code"},
			"code":         {code},
			"redirect_uri": {callbackURL},
		}
		basic := "Basic " + base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret))
		tok, err := exchangeOAuthToken(ctx, "https://zoom.us/oauth/token", form, basic)
		if err != nil {
			saveErr = err
		} else {
			a.saveOAuthIntegration(orgID, "zoom", "", models.JSONB{
				"client_id":     clientID,
				"client_secret": clientSecret,
				"access_token":  tok.AccessToken,
				"refresh_token": tok.RefreshToken,
				"auto_schedule": true,
			})
		}
	}

	if saveErr != nil {
		r.RequestCtx.Redirect(baseURL+"/integrations?oauth_error="+url.QueryEscape(saveErr.Error()), fasthttp.StatusFound)
		return nil
	}
	r.RequestCtx.Redirect(baseURL+"/integrations?connected="+url.QueryEscape(provider), fasthttp.StatusFound)
	return nil
}

type oauthTokenResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func exchangeOAuthToken(ctx context.Context, tokenURL string, form url.Values, authHeader string) (*oauthTokenResp, error) {
	req, _ := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("OAuth exchange HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var tok oauthTokenResp
	if err := json.Unmarshal(raw, &tok); err != nil || tok.AccessToken == "" {
		return nil, fmt.Errorf("invalid OAuth token response")
	}
	return &tok, nil
}

func (a *App) saveOAuthIntegration(orgID uuid.UUID, provider, accountLabel string, cfg models.JSONB) {
	meta, ok := getProviderMeta(provider)
	if !ok {
		return
	}
	now := time.Now()
	var rec models.OrgIntegration
	err := a.DB.Where("organization_id = ? AND provider = ?", orgID, provider).First(&rec).Error
	if err != nil {
		rec = models.OrgIntegration{
			OrganizationID: orgID,
			Provider:       provider,
			Category:       meta.Category,
			DisplayName:    meta.DisplayName,
			IsEnabled:      true,
			Status:         "connected",
			AccountEmail:   accountLabel,
			Config:         cfg,
			LastSyncedAt:   &now,
		}
		_ = a.DB.Create(&rec)
		return
	}
	merged := models.JSONB{}
	if rec.Config != nil {
		for k, v := range rec.Config {
			merged[k] = v
		}
	}
	for k, v := range cfg {
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		merged[k] = v
	}
	updates := map[string]any{
		"is_enabled":     true,
		"status":         "connected",
		"config":         merged,
		"last_error":     "",
		"last_synced_at": &now,
	}
	if accountLabel != "" {
		updates["account_email"] = accountLabel
	}
	_ = a.DB.Model(&rec).Updates(updates)
}

// HandlePaymentWebhook processes real-time Razorpay & Stripe payment webhooks to auto-mark orders paid & send WhatsApp receipt.
// POST /api/webhooks/payments/{provider}
func (a *App) HandlePaymentWebhook(r *fastglue.Request) error {
	provider, _ := r.RequestCtx.UserValue("provider").(string)
	provider = strings.TrimSpace(strings.ToLower(provider))
	body := r.RequestCtx.PostBody()

	var order models.CommerceOrder
	var found bool

	switch provider {
	case "razorpay":
		var payload struct {
			Event   string `json:"event"`
			Payload struct {
				PaymentLink struct {
					Entity struct {
						ID          string `json:"id"`
						ReferenceID string `json:"reference_id"`
						Status      string `json:"status"`
					} `json:"entity"`
				} `json:"payment_link"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid Razorpay payload", nil, "")
		}
		if payload.Event != "payment_link.paid" && payload.Payload.PaymentLink.Entity.Status != "paid" {
			return r.SendEnvelope(map[string]string{"status": "ignored"})
		}
		plinkID := payload.Payload.PaymentLink.Entity.ID
		refID := payload.Payload.PaymentLink.Entity.ReferenceID
		if plinkID != "" && a.DB.Where("payment_link_id = ?", plinkID).First(&order).Error == nil {
			found = true
		} else if refID != "" && a.DB.Where("order_number = ?", refID).First(&order).Error == nil {
			found = true
		}

		// Optional HMAC-SHA256 verification if org configured webhook_secret
		if found {
			sig := string(r.RequestCtx.Request.Header.Peek("X-Razorpay-Signature"))
			var integ models.OrgIntegration
			if a.DB.Where("organization_id = ? AND provider = 'razorpay'", order.OrganizationID).First(&integ).Error == nil {
				if secret := jsonbStr(integ.Config, "webhook_secret"); secret != "" && sig != "" {
					mac := hmac.New(sha256.New, []byte(secret))
					mac.Write(body)
					if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sig)) {
						return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Invalid signature", nil, "")
					}
				}
			}
		}

	case "stripe":
		var payload struct {
			Type string `json:"type"`
			Data struct {
				Object struct {
					ID                string `json:"id"`
					ClientReferenceID string `json:"client_reference_id"`
					PaymentStatus     string `json:"payment_status"`
				} `json:"object"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid Stripe payload", nil, "")
		}
		if payload.Type != "checkout.session.completed" && payload.Data.Object.PaymentStatus != "paid" {
			return r.SendEnvelope(map[string]string{"status": "ignored"})
		}
		if payload.Data.Object.ID != "" && a.DB.Where("payment_link_id = ?", payload.Data.Object.ID).First(&order).Error == nil {
			found = true
		} else if uid, err := uuid.Parse(payload.Data.Object.ClientReferenceID); err == nil {
			if a.DB.Where("id = ?", uid).First(&order).Error == nil {
				found = true
			}
		}
	}

	if !found || order.PaymentStatus == "paid" {
		return r.SendEnvelope(map[string]string{"status": "ok"})
	}

	now := time.Now()
	_ = a.DB.Model(&order).Updates(map[string]any{
		"payment_status": "paid",
		"order_status":   "confirmed",
		"paid_at":        &now,
	})

	// Send instant WhatsApp Payment Receipt
	amountStr := fmt.Sprintf("%s %.2f", order.Currency, float64(order.Subtotal)/100.0)
	receipt := fmt.Sprintf(
		"✅ *Payment Received — Order %s Confirmed!*\n\nThank you %s! We have received your payment of *%s*.\n\nWe're preparing your order now and will share tracking updates right here on WhatsApp.",
		order.OrderNumber, fallbackStr(order.CustomerName, ""), amountStr,
	)
	targetContact := &models.Contact{PhoneNumber: order.PhoneNumber}
	if order.ContactID != nil {
		targetContact.ID = *order.ContactID
	}
	_ = a.sendOrgWhatsAppText(context.Background(), order.OrganizationID, targetContact, receipt, map[string]any{
		"sent_by_ecommerce": true,
		"order_id":          order.ID.String(),
		"payment_confirmed": true,
	})

	return r.SendEnvelope(map[string]string{"status": "paid"})
}

var adminOAuthKeys = []string{
	"app_public_url",
	"google_oauth_client_id",
	"google_oauth_client_secret",
	"microsoft_oauth_client_id",
	"microsoft_oauth_client_secret",
	"shopify_api_key",
	"shopify_api_secret",
	"hubspot_client_id",
	"hubspot_client_secret",
	"slack_client_id",
	"slack_client_secret",
	"zoom_client_id",
	"zoom_client_secret",
}

// GetAdminOAuthSettings returns platform-wide OAuth App credentials (with secrets masked) for the Master Portal.
func (a *App) GetAdminOAuthSettings(r *fastglue.Request) error {
	values := map[string]string{}
	configured := map[string]bool{}

	for _, k := range adminOAuthKeys {
		val := strings.TrimSpace(os.Getenv(strings.ToUpper(k)))
		var ps models.PlatformSetting
		if err := a.DB.Where("key = ?", k).First(&ps).Error; err == nil && strings.TrimSpace(ps.Value) != "" {
			val = strings.TrimSpace(ps.Value)
		}
		isSecret := strings.Contains(k, "secret")
		if val != "" {
			configured[k] = true
			if isSecret {
				values[k] = "••••••••"
			} else {
				values[k] = val
			}
		} else {
			values[k] = ""
			configured[k] = false
		}
	}

	if values["app_public_url"] == "" {
		values["app_public_url"] = a.resolvePublicBaseURL(r)
	}

	return r.SendEnvelope(map[string]any{
		"settings":   values,
		"configured": configured,
	})
}

// UpdateAdminOAuthSettings saves platform-wide OAuth App credentials in platform_settings so all client orgs get 1-Click Connect.
func (a *App) UpdateAdminOAuthSettings(r *fastglue.Request) error {
	var req map[string]string
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	allowed := map[string]bool{}
	for _, k := range adminOAuthKeys {
		allowed[k] = true
	}

	for k, v := range req {
		if !allowed[k] {
			continue
		}
		trimmed := strings.TrimSpace(v)
		// Preserve existing secret when masked placeholder is sent back
		if strings.Contains(k, "secret") && (trimmed == "" || strings.Contains(trimmed, "••••")) {
			continue
		}
		var ps models.PlatformSetting
		err := a.DB.Where("key = ?", k).First(&ps).Error
		if err != nil {
			_ = a.DB.Create(&models.PlatformSetting{Key: k, Value: trimmed})
		} else {
			_ = a.DB.Model(&ps).Update("value", trimmed)
		}
	}

	return a.GetAdminOAuthSettings(r)
}
