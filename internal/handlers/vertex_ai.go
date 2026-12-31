package handlers

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type vertexTokenCache struct {
	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
}

var globalVertexTokenCache vertexTokenCache

type gcpServiceAccountKey struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

func (a *App) getVertexAccessToken(ctx context.Context) (string, error) {
	globalVertexTokenCache.mu.Lock()
	if globalVertexTokenCache.accessToken != "" && time.Now().Before(globalVertexTokenCache.expiresAt) {
		tok := globalVertexTokenCache.accessToken
		globalVertexTokenCache.mu.Unlock()
		return tok, nil
	}
	globalVertexTokenCache.mu.Unlock()

	credPath := strings.TrimSpace(a.Config.AI.VertexCredentialsFile)
	if credPath != "" {
		if data, err := os.ReadFile(credPath); err == nil {
			tok, expiresIn, err := exchangeServiceAccountJWT(ctx, data)
			if err == nil && tok != "" {
				globalVertexTokenCache.mu.Lock()
				globalVertexTokenCache.accessToken = tok
				globalVertexTokenCache.expiresAt = time.Now().Add(time.Duration(expiresIn-300) * time.Second)
				globalVertexTokenCache.mu.Unlock()
				return tok, nil
			}
		}
	}

	// Fallback: Google Compute Engine Metadata Server (works automatically on GCP VMs)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Metadata-Flavor", "Google")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("vertex auth failed (no valid credentials file and metadata server unreachable): %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("gcp metadata token error (%d): %s", resp.StatusCode, string(raw))
	}
	var metaResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &metaResp); err != nil || metaResp.AccessToken == "" {
		return "", fmt.Errorf("empty metadata access token")
	}

	ttl := metaResp.ExpiresIn - 300
	if ttl < 60 {
		ttl = 60
	}
	globalVertexTokenCache.mu.Lock()
	globalVertexTokenCache.accessToken = metaResp.AccessToken
	globalVertexTokenCache.expiresAt = time.Now().Add(time.Duration(ttl) * time.Second)
	globalVertexTokenCache.mu.Unlock()
	return metaResp.AccessToken, nil
}

func exchangeServiceAccountJWT(ctx context.Context, keyJSON []byte) (string, int, error) {
	var sa gcpServiceAccountKey
	if err := json.Unmarshal(keyJSON, &sa); err != nil {
		return "", 0, fmt.Errorf("parse service account json: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return "", 0, fmt.Errorf("service account json missing client_email or private_key")
	}
	tokenURI := sa.TokenURI
	if tokenURI == "" {
		tokenURI = "https://oauth2.googleapis.com/token"
	}

	block, _ := pem.Decode([]byte(sa.PrivateKey))
	if block == nil {
		return "", 0, fmt.Errorf("invalid PEM private key in service account json")
	}

	var rsaKey *rsa.PrivateKey
	if pkcs8, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		var ok bool
		rsaKey, ok = pkcs8.(*rsa.PrivateKey)
		if !ok {
			return "", 0, fmt.Errorf("private key is not RSA")
		}
	} else if pkcs1, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		rsaKey = pkcs1
	} else {
		return "", 0, fmt.Errorf("failed to parse RSA private key: %w", err)
	}

	now := time.Now().Unix()
	headerBytes, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claimsBytes, _ := json.Marshal(map[string]any{
		"iss":   sa.ClientEmail,
		"scope": "https://www.googleapis.com/auth/cloud-platform",
		"aud":   tokenURI,
		"iat":   now,
		"exp":   now + 3600,
	})

	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(headerBytes) + "." + enc.EncodeToString(claimsBytes)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", 0, fmt.Errorf("sign service account jwt: %w", err)
	}
	assertion := signingInput + "." + enc.EncodeToString(sig)

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", assertion)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", 0, fmt.Errorf("oauth2 token exchange failed (%d): %s", resp.StatusCode, string(raw))
	}

	var tokResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &tokResp); err != nil || tokResp.AccessToken == "" {
		return "", 0, fmt.Errorf("invalid oauth2 token response")
	}
	return tokResp.AccessToken, tokResp.ExpiresIn, nil
}

// callVertexAI invokes Google Cloud Vertex AI Gemini generateContent endpoint.
func (a *App) callVertexAI(ctx context.Context, model, systemPrompt, userPrompt string, expectJSON bool) (string, error) {
	return a.callVertexAIWithModelAndImage(ctx, model, systemPrompt, userPrompt, "", "", expectJSON)
}

// callVertexAIWithImage invokes Vertex AI Gemini with the configured default model and an optional base64 image.
func (a *App) callVertexAIWithImage(ctx context.Context, systemPrompt, userPrompt, imageBase64, imageMime string, expectJSON bool) (string, error) {
	return a.callVertexAIWithModelAndImage(ctx, "", systemPrompt, userPrompt, imageBase64, imageMime, expectJSON)
}

func (a *App) callVertexAIWithModelAndImage(ctx context.Context, model, systemPrompt, userPrompt, imageBase64, imageMime string, expectJSON bool) (string, error) {
	pCfg, _ := a.getEffectivePlatformAIConfig()
	projectID := strings.TrimSpace(pCfg.VertexProjectID)
	if projectID == "" {
		return "", fmt.Errorf("vertex project_id not configured")
	}
	location := strings.TrimSpace(pCfg.VertexLocation)
	if location == "" {
		location = "global"
	}
	if model == "" {
		model = strings.TrimSpace(pCfg.DefaultModel)
	}
	if model == "" {
		model = "gemini-3.1-flash-lite-preview"
	}
	// Gemini 3.x models on Vertex AI are served via the global endpoint
	if strings.HasPrefix(strings.ToLower(model), "gemini-3") {
		location = "global"
	}

	accessToken, err := a.getVertexAccessToken(ctx)
	if err != nil {
		return "", err
	}

	host := fmt.Sprintf("%s-aiplatform.googleapis.com", location)
	if location == "global" {
		host = "aiplatform.googleapis.com"
	}
	endpoint := fmt.Sprintf(
		"https://%s/v1/projects/%s/locations/%s/publishers/google/models/%s:generateContent",
		host, projectID, location, model,
	)

	genCfg := map[string]any{
		"temperature":     0.3,
		"maxOutputTokens": 8192,
	}
	if expectJSON {
		genCfg["responseMimeType"] = "application/json"
	}

	userParts := []map[string]any{{"text": userPrompt}}
	if strings.TrimSpace(imageBase64) != "" {
		mime := strings.TrimSpace(imageMime)
		if mime == "" {
			mime = "image/png"
		}
		userParts = append(userParts, map[string]any{
			"inlineData": map[string]any{
				"mimeType": mime,
				"data":     imageBase64,
			},
		})
	}

	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{"role": "user", "parts": userParts},
		},
		"generationConfig": genCfg,
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("vertex ai error (%d): %s", resp.StatusCode, string(raw))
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
		return "", fmt.Errorf("empty vertex ai response")
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

// embedTextVertexAI generates a dense semantic vector embedding using Vertex AI text-embedding-004.
func (a *App) embedTextVertexAI(ctx context.Context, text string) ([]float64, error) {
	pCfg, _ := a.getEffectivePlatformAIConfig()
	projectID := strings.TrimSpace(pCfg.VertexProjectID)
	if projectID == "" {
		return nil, fmt.Errorf("vertex project_id not configured")
	}
	location := strings.TrimSpace(pCfg.VertexLocation)
	if location == "" || location == "global" {
		// text-embedding-004 requires a regional Vertex AI endpoint
		location = "us-central1"
	}

	accessToken, err := a.getVertexAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/text-embedding-004:predict",
		location, projectID, location,
	)

	payload := map[string]any{
		"instances": []map[string]string{
			{"content": text},
		},
	}
	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("vertex embedding error (%d): %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		Predictions []struct {
			Embeddings struct {
				Values []float64 `json:"values"`
			} `json:"embeddings"`
		} `json:"predictions"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Predictions) == 0 || len(parsed.Predictions[0].Embeddings.Values) == 0 {
		return nil, fmt.Errorf("empty vertex embedding response")
	}
	return parsed.Predictions[0].Embeddings.Values, nil
}

// extractPDFTextWithVertexAI extracts clean, structured text from any PDF (including scanned brochures/price lists) via Vertex AI.
func (a *App) extractPDFTextWithVertexAI(ctx context.Context, pdfBytes []byte) (string, error) {
	pCfg, _ := a.getEffectivePlatformAIConfig()
	projectID := strings.TrimSpace(pCfg.VertexProjectID)
	if projectID == "" {
		return "", fmt.Errorf("vertex project_id not configured")
	}
	model := strings.TrimSpace(pCfg.DefaultModel)
	if model == "" {
		model = "gemini-3.1-flash-lite-preview"
	}
	location := strings.TrimSpace(pCfg.VertexLocation)
	if location == "" || strings.HasPrefix(strings.ToLower(model), "gemini-3") {
		location = "global"
	}

	accessToken, err := a.getVertexAccessToken(ctx)
	if err != nil {
		return "", err
	}

	host := fmt.Sprintf("%s-aiplatform.googleapis.com", location)
	if location == "global" {
		host = "aiplatform.googleapis.com"
	}
	endpoint := fmt.Sprintf(
		"https://%s/v1/projects/%s/locations/%s/publishers/google/models/%s:generateContent",
		host, projectID, location, model,
	)

	b64 := base64.StdEncoding.EncodeToString(pdfBytes)
	payload := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]any{
					{
						"inlineData": map[string]string{
							"mimeType": "application/pdf",
							"data":     b64,
						},
					},
					{
						"text": "Extract ALL factual text, product names, prices, tables, FAQs, policies, phone numbers, and details from this PDF verbatim in clean plain text. Preserve structure with headings and bullet points. Do not add commentary.",
					},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature":     0.0,
			"maxOutputTokens": 8192,
		},
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("vertex pdf extraction error (%d): %s", resp.StatusCode, string(raw))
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
		return "", fmt.Errorf("empty pdf extraction response")
	}
	return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text), nil
}
