package handlers

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

const platformAIConfigKey = "ai_config"

// PlatformAIConfig holds global AI provider & model configuration managed from Master Portal.
type PlatformAIConfig struct {
	Provider        string `json:"provider"`          // vertex, google, openai, anthropic
	VertexProjectID string `json:"vertex_project_id"` // e.g. project-ae2b564e-fd7c-4dd8-a73
	VertexLocation  string `json:"vertex_location"`   // e.g. global, us-central1, asia-south1
	DefaultModel    string `json:"default_model"`     // e.g. gemini-3.1-flash-lite-preview
	WorkflowModel   string `json:"workflow_model"`    // optional stronger model for Playbook/Flow Builder
	GoogleAPIKey    string `json:"google_api_key"`
	OpenAIAPIKey    string `json:"openai_api_key"`
	AnthropicAPIKey string `json:"anthropic_api_key"`
}

var (
	platformAICacheMu       sync.RWMutex
	platformAICacheVal      *PlatformAIConfig
	platformAICacheLoadedAt time.Time
)

func maskSecretKey(k string) string {
	k = strings.TrimSpace(k)
	if k == "" {
		return ""
	}
	if len(k) <= 8 {
		return "••••••••"
	}
	return k[:4] + "••••••••" + k[len(k)-4:]
}

func strFromMap(m models.JSONB, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

// getEffectivePlatformAIConfig merges env/TOML defaults with Super Admin DB overrides (cached 30s).
func (a *App) getEffectivePlatformAIConfig() (PlatformAIConfig, string) {
	platformAICacheMu.RLock()
	if platformAICacheVal != nil && time.Since(platformAICacheLoadedAt) < 30*time.Second {
		cp := *platformAICacheVal
		platformAICacheMu.RUnlock()
		return cp, "database"
	}
	platformAICacheMu.RUnlock()

	cfg := PlatformAIConfig{
		Provider:        strings.ToLower(strings.TrimSpace(a.Config.AI.DefaultProvider)),
		VertexProjectID: strings.TrimSpace(a.Config.AI.VertexProjectID),
		VertexLocation:  strings.TrimSpace(a.Config.AI.VertexLocation),
		DefaultModel:    strings.TrimSpace(a.Config.AI.VertexModel),
		GoogleAPIKey:    strings.TrimSpace(a.Config.AI.GoogleKey),
		OpenAIAPIKey:    strings.TrimSpace(a.Config.AI.OpenAIKey),
		AnthropicAPIKey: strings.TrimSpace(a.Config.AI.AnthropicKey),
	}
	if cfg.VertexLocation == "" {
		cfg.VertexLocation = "global"
	}
	if cfg.DefaultModel == "" {
		cfg.DefaultModel = "gemini-3.1-flash-lite-preview"
	}
	if cfg.Provider == "" {
		switch {
		case cfg.VertexProjectID != "":
			cfg.Provider = "vertex"
		case cfg.GoogleAPIKey != "":
			cfg.Provider = "google"
		case cfg.OpenAIAPIKey != "":
			cfg.Provider = "openai"
		case cfg.AnthropicAPIKey != "":
			cfg.Provider = "anthropic"
		default:
			cfg.Provider = "vertex"
		}
	}

	source := "env"
	var row models.PlatformSetting
	if err := a.DB.Where("key = ?", platformAIConfigKey).First(&row).Error; err == nil && row.Value != nil {
		source = "database"
		if v := strFromMap(row.Value, "provider"); v != "" {
			cfg.Provider = strings.ToLower(v)
		}
		if v := strFromMap(row.Value, "vertex_project_id"); v != "" {
			cfg.VertexProjectID = v
		}
		if v := strFromMap(row.Value, "vertex_location"); v != "" {
			cfg.VertexLocation = v
		}
		if v := strFromMap(row.Value, "default_model"); v != "" {
			cfg.DefaultModel = v
		}
		// workflow_model can be explicitly cleared to ""
		if raw, exists := row.Value["workflow_model"]; exists {
			if v, ok := raw.(string); ok {
				cfg.WorkflowModel = strings.TrimSpace(v)
			}
		}
		if v := strFromMap(row.Value, "google_api_key"); v != "" {
			cfg.GoogleAPIKey = v
		}
		if v := strFromMap(row.Value, "openai_api_key"); v != "" {
			cfg.OpenAIAPIKey = v
		}
		if v := strFromMap(row.Value, "anthropic_api_key"); v != "" {
			cfg.AnthropicAPIKey = v
		}

		platformAICacheMu.Lock()
		cp := cfg
		platformAICacheVal = &cp
		platformAICacheLoadedAt = time.Now()
		platformAICacheMu.Unlock()
	}

	return cfg, source
}

func invalidatePlatformAICache() {
	platformAICacheMu.Lock()
	platformAICacheVal = nil
	platformAICacheLoadedAt = time.Time{}
	platformAICacheMu.Unlock()
}

// GetAdminAISettings returns current global AI Engine configuration for the Master Portal.
func (a *App) GetAdminAISettings(r *fastglue.Request) error {
	cfg, source := a.getEffectivePlatformAIConfig()

	authMode := "gce_metadata_or_none"
	if strings.TrimSpace(a.Config.AI.VertexCredentialsFile) != "" {
		authMode = "service_account_file"
	}

	return r.SendEnvelope(map[string]any{
		"source":            source,
		"vertex_auth_mode":  authMode,
		"provider":          cfg.Provider,
		"vertex_project_id": cfg.VertexProjectID,
		"vertex_location":   cfg.VertexLocation,
		"default_model":     cfg.DefaultModel,
		"workflow_model":    cfg.WorkflowModel,
		"has_google_key":    cfg.GoogleAPIKey != "",
		"has_openai_key":    cfg.OpenAIAPIKey != "",
		"has_anthropic_key": cfg.AnthropicAPIKey != "",
		"google_key_mask":   maskSecretKey(cfg.GoogleAPIKey),
		"openai_key_mask":   maskSecretKey(cfg.OpenAIAPIKey),
		"anthropic_key_mask": maskSecretKey(cfg.AnthropicAPIKey),
	})
}

// UpdateAdminAISettings saves global AI Engine configuration from the Master Portal.
func (a *App) UpdateAdminAISettings(r *fastglue.Request) error {
	var req struct {
		Provider        string `json:"provider"`
		VertexProjectID string `json:"vertex_project_id"`
		VertexLocation  string `json:"vertex_location"`
		DefaultModel    string `json:"default_model"`
		WorkflowModel   string `json:"workflow_model"`
		GoogleAPIKey    string `json:"google_api_key"`
		OpenAIAPIKey    string `json:"openai_api_key"`
		AnthropicAPIKey string `json:"anthropic_api_key"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	switch provider {
	case "vertex", "google", "openai", "anthropic":
	default:
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Provider must be vertex, google, openai, or anthropic", nil, "")
	}

	current, _ := a.getEffectivePlatformAIConfig()
	val := models.JSONB{
		"provider":          provider,
		"vertex_project_id": strings.TrimSpace(req.VertexProjectID),
		"vertex_location":   strings.TrimSpace(req.VertexLocation),
		"default_model":     strings.TrimSpace(req.DefaultModel),
		"workflow_model":    strings.TrimSpace(req.WorkflowModel),
		"google_api_key":    current.GoogleAPIKey,
		"openai_api_key":    current.OpenAIAPIKey,
		"anthropic_api_key": current.AnthropicAPIKey,
	}

	if k := strings.TrimSpace(req.GoogleAPIKey); k != "" {
		val["google_api_key"] = k
	}
	if k := strings.TrimSpace(req.OpenAIAPIKey); k != "" {
		val["openai_api_key"] = k
	}
	if k := strings.TrimSpace(req.AnthropicAPIKey); k != "" {
		val["anthropic_api_key"] = k
	}

	setting := models.PlatformSetting{
		Key:       platformAIConfigKey,
		Value:     val,
		UpdatedAt: time.Now(),
	}
	if err := a.DB.Save(&setting).Error; err != nil {
		a.Log.Error("Failed to save platform AI settings", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to save AI settings", nil, "")
	}

	invalidatePlatformAICache()
	return a.GetAdminAISettings(r)
}

// TestAdminAISettings verifies live connectivity to the configured AI provider & model.
func (a *App) TestAdminAISettings(r *fastglue.Request) error {
	var req struct {
		UseWorkflowModel bool `json:"use_workflow_model"`
	}
	_ = a.decodeRequest(r, &req)

	cfg, _ := a.getEffectivePlatformAIConfig()
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	reply, err := a.callAgentLLM(ctx, uuid.Nil,
		"You are a health check responder. Reply with exactly: OK",
		"Ping", req.UseWorkflowModel)
	elapsedMs := time.Since(start).Milliseconds()

	if err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "AI provider test failed: "+err.Error(), map[string]any{
			"provider":   cfg.Provider,
			"model":      cfg.DefaultModel,
			"latency_ms": elapsedMs,
		}, "")
	}

	modelUsed := cfg.DefaultModel
	if req.UseWorkflowModel && cfg.WorkflowModel != "" {
		modelUsed = cfg.WorkflowModel
	}

	return r.SendEnvelope(map[string]any{
		"ok":         true,
		"provider":   cfg.Provider,
		"model":      modelUsed,
		"latency_ms": elapsedMs,
		"reply":      strings.TrimSpace(reply),
	})
}
