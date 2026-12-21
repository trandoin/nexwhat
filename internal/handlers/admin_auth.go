package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/shridarpatil/whatomate/internal/middleware"
	"github.com/shridarpatil/whatomate/internal/models"
	"github.com/valyala/fasthttp"
	"github.com/zerodha/fastglue"
)

const (
	adminOTPTTL         = 10 * time.Minute
	adminOTPMaxAttempts = 5
	adminOTPMaxRequests = 5
	adminOTPReqWindow   = 15 * time.Minute
)

func hashOTP(email, otp string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email)) + ":" + strings.TrimSpace(otp)))
	return hex.EncodeToString(sum[:])
}

func generateSecure6DigitOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// RequireSuperAdminMiddleware strictly enforces that all /api/admin/* endpoints
// (except /api/admin/auth/*) can only be called by an authenticated Super Admin.
func (a *App) RequireSuperAdminMiddleware() fastglue.FastMiddleware {
	return func(r *fastglue.Request) *fastglue.Request {
		if string(r.RequestCtx.Method()) == "OPTIONS" {
			return r
		}
		path := string(r.RequestCtx.Path())
		if !strings.HasPrefix(path, "/api/admin/") || strings.HasPrefix(path, "/api/admin/auth/") {
			return r
		}

		isSuperAdmin, ok := r.RequestCtx.UserValue(middleware.ContextKeyIsSuperAdmin).(bool)
		if !ok || !isSuperAdmin {
			_ = r.SendErrorEnvelope(fasthttp.StatusForbidden, "Super admin privileges required", nil, "")
			return nil
		}
		return r
	}
}

// VerifyAdminPasscode checks the Master Portal security gate code server-side.
func (a *App) VerifyAdminPasscode(r *fastglue.Request) error {
	var req struct {
		Passcode string `json:"passcode"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	expected := strings.TrimSpace(a.Config.Admin.SecretCode)
	if expected == "" {
		expected = "ADMIN9988"
	}

	provided := strings.TrimSpace(req.Passcode)
	if len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(strings.ToUpper(provided)), []byte(strings.ToUpper(expected))) != 1 {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "ACCESS DENIED: Invalid Master Security Code", nil, "")
	}

	return r.SendEnvelope(map[string]any{
		"verified": true,
	})
}

// RequestAdminOTP sends a 6-digit one-time verification code to a verified Super Admin email.
func (a *App) RequestAdminOTP(r *fastglue.Request) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !strings.Contains(email, "@") {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Valid Super Admin email address is required", nil, "")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Rate-limit OTP requests per email (max 5 per 15 minutes)
	reqCountKey := fmt.Sprintf("admin_otp_req:%s", email)
	if a.Redis != nil {
		count, err := a.Redis.Incr(ctx, reqCountKey).Result()
		if err == nil {
			if count == 1 {
				_ = a.Redis.Expire(ctx, reqCountKey, adminOTPReqWindow)
			}
			if count > adminOTPMaxRequests {
				return r.SendErrorEnvelope(fasthttp.StatusTooManyRequests, "Too many OTP requests. Please wait 15 minutes before trying again.", nil, "")
			}
		}
	}

	// Verify user exists, is active, and is a Super Admin
	var user models.User
	if err := a.DB.Where("LOWER(email) = ? AND is_super_admin = ? AND is_active = ?", email, true, true).First(&user).Error; err != nil {
		// Return a generic message to avoid exposing valid admin emails
		a.Log.Warn("Admin OTP requested for non-super-admin or unknown email", "email", email)
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "No active Super Admin account found for this email", nil, "")
	}

	// Require SMTP configuration to deliver OTP securely
	if a.Config.SMTP.Host == "" || a.Config.SMTP.From == "" {
		a.Log.Error("SMTP is not configured; cannot send Super Admin OTP email")
		return r.SendErrorEnvelope(fasthttp.StatusServiceUnavailable, "Email OTP delivery is not configured on the server. Please configure [smtp] settings in config.toml.", nil, "")
	}

	otp, err := generateSecure6DigitOTP()
	if err != nil {
		a.Log.Error("Failed to generate OTP", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to generate verification code", nil, "")
	}

	// Store hashed OTP in Redis with 10-minute TTL
	if a.Redis == nil {
		return r.SendErrorEnvelope(fasthttp.StatusServiceUnavailable, "OTP store unavailable", nil, "")
	}

	otpKey := fmt.Sprintf("admin_otp:%s", email)
	attemptsKey := fmt.Sprintf("admin_otp_attempts:%s", email)
	hashed := hashOTP(email, otp)

	if err := a.Redis.Set(ctx, otpKey, hashed, adminOTPTTL).Err(); err != nil {
		a.Log.Error("Failed to store OTP in Redis", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to save verification code", nil, "")
	}
	_ = a.Redis.Del(ctx, attemptsKey)

	// Send OTP email via SMTP
	if err := a.sendAdminOTPEmail(user.Email, user.FullName, otp); err != nil {
		a.Log.Error("Failed to send Super Admin OTP email", "error", err, "email", user.Email)
		_ = a.Redis.Del(ctx, otpKey)
		return r.SendErrorEnvelope(fasthttp.StatusBadGateway, "Failed to send verification email. Please verify SMTP credentials.", nil, "")
	}

	a.Log.Info("Super Admin OTP sent", "email", user.Email)

	return r.SendEnvelope(map[string]any{
		"success":          true,
		"message":          "A 6-digit verification code has been sent to your Super Admin email.",
		"expires_in_secs":  int(adminOTPTTL.Seconds()),
	})
}

// VerifyAdminOTP validates the 6-digit email OTP and issues real Super Admin JWT tokens.
func (a *App) VerifyAdminOTP(r *fastglue.Request) error {
	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}
	if err := a.decodeRequest(r, &req); err != nil {
		return nil
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	otp := strings.TrimSpace(req.OTP)
	if email == "" || len(otp) != 6 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Email and 6-digit verification code are required", nil, "")
	}

	if a.Redis == nil {
		return r.SendErrorEnvelope(fasthttp.StatusServiceUnavailable, "OTP store unavailable", nil, "")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	otpKey := fmt.Sprintf("admin_otp:%s", email)
	attemptsKey := fmt.Sprintf("admin_otp_attempts:%s", email)

	storedHash, err := a.Redis.Get(ctx, otpKey).Result()
	if err != nil || storedHash == "" {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Verification code expired or not found. Please request a new code.", nil, "")
	}

	providedHash := hashOTP(email, otp)
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(providedHash)) != 1 {
		attempts, _ := a.Redis.Incr(ctx, attemptsKey).Result()
		_ = a.Redis.Expire(ctx, attemptsKey, adminOTPTTL)
		if attempts >= adminOTPMaxAttempts {
			_ = a.Redis.Del(ctx, otpKey, attemptsKey)
			return r.SendErrorEnvelope(fasthttp.StatusTooManyRequests, "Too many invalid attempts. Please request a new verification code.", nil, "")
		}
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Invalid verification code", nil, "")
	}

	// Valid OTP — consume immediately (single-use)
	_ = a.Redis.Del(ctx, otpKey, attemptsKey)

	// Re-verify Super Admin user in DB
	var user models.User
	if err := a.DB.Preload("Role").Where("LOWER(email) = ? AND is_super_admin = ? AND is_active = ?", email, true, true).First(&user).Error; err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Super Admin account is no longer active", nil, "")
	}

	accessToken, err := a.generateAccessToken(&user)
	if err != nil {
		a.Log.Error("Failed to generate admin access token", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to generate token", nil, "")
	}

	refreshToken, err := a.generateRefreshToken(&user)
	if err != nil {
		a.Log.Error("Failed to generate admin refresh token", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Failed to generate token", nil, "")
	}

	a.setAuthCookies(r, accessToken, refreshToken)
	a.Log.Info("Super Admin authenticated via Email OTP", "user_id", user.ID, "email", user.Email)

	return r.SendEnvelope(map[string]any{
		"token":      accessToken,
		"expires_in": a.Config.JWT.AccessExpiryMins * 60,
		"user":       user,
	})
}

func (a *App) sendAdminOTPEmail(toEmail, fullName, otp string) error {
	cfg := a.Config.SMTP
	port := cfg.Port
	if port == 0 {
		port = 587
	}
	addr := fmt.Sprintf("%s:%d", cfg.Host, port)

	if fullName == "" {
		fullName = "Super Admin"
	}

	subject := "Your NexWhat Master Portal Verification Code"
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n"+
			"<div style=\"font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; max-width: 520px; margin: 0 auto; padding: 24px; background: #0a0c14; color: #f1f5f9; border-radius: 16px; border: 1px solid #1e293b;\">"+
			"<h2 style=\"margin: 0 0 8px; color: #10b981; font-size: 20px;\">NexWhat Security Verification</h2>"+
			"<p style=\"color: #94a3b8; font-size: 14px; margin: 0 0 20px;\">Hello %s, use the one-time verification code below to sign in to the NexWhat Master Admin Portal.</p>"+
			"<div style=\"background: #111827; border: 1px solid #10b981; border-radius: 12px; padding: 18px; text-align: center; font-size: 32px; font-weight: 800; letter-spacing: 8px; color: #ffffff; font-family: monospace;\">%s</div>"+
			"<p style=\"color: #94a3b8; font-size: 12px; margin: 20px 0 0;\">This code expires in <strong>10 minutes</strong> and can only be used once. If you did not request this login, please ignore this email and review your security settings immediately.</p>"+
			"</div>",
		cfg.From, toEmail, subject, fullName, otp,
	)

	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	// Extract bare email address for SMTP MAIL FROM envelope (required by Hostinger/RFC 5321)
	envelopeFrom := cfg.From
	if parsed, err := mail.ParseAddress(cfg.From); err == nil && parsed.Address != "" {
		envelopeFrom = parsed.Address
	}

	// Port 465 uses implicit TLS; port 587 uses STARTTLS
	if port == 465 {
		tlsCfg := &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}
		conn, err := tls.Dial("tcp", addr, tlsCfg)
		if err != nil {
			return err
		}
		defer conn.Close()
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
		if err := client.Rcpt(toEmail); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return client.Quit()
	}

	return smtp.SendMail(addr, auth, envelopeFrom, []string{toEmail}, []byte(body))
}
