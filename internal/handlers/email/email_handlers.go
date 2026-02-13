// Copyright 2026 MrRSS Team. All rights reserved.
package email

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	emailpkg "MrRSS/internal/email"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
)

// emailSettingsKeys defines all email-related setting keys and whether they are encrypted
var emailSettingsKeys = map[string]bool{
	// Non-encrypted settings
	"email_enabled":       false,
	"email_provider":      false,
	"email_address":       false,
	"email_schedule_time": false,
	"smtp_host":           false,
	"smtp_port":           false,
	"smtp_username":       false,
	"resend_from_email":   false,
	// Encrypted settings (passwords and API keys)
	"smtp_password":   true,
	"resend_api_key":  true,
}

// safeGetEncryptedSetting safely retrieves an encrypted setting, returning empty string on error.
func safeGetEncryptedSetting(h *core.Handler, key string) string {
	value, err := h.DB.GetEncryptedSetting(key)
	if err != nil {
		log.Printf("Warning: Failed to decrypt email setting %s: %v. Returning empty string.", key, err)
		return ""
	}
	return value
}

// safeGetSetting safely retrieves a setting, returning empty string on error.
func safeGetSetting(h *core.Handler, key string) string {
	value, err := h.DB.GetSetting(key)
	if err != nil {
		log.Printf("Warning: Failed to retrieve email setting %s: %v. Returning empty string.", key, err)
		return ""
	}
	return value
}

// HandleEmailConfig handles GET and POST requests for email configuration.
//
// GET /api/email/config - Returns all email configuration values
// POST /api/email/config - Saves email configuration values
func HandleEmailConfig(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetEmailConfig(h, w, r)
	case http.MethodPost:
		handlePostEmailConfig(h, w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetEmailConfig returns all email configuration values as JSON
func handleGetEmailConfig(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	config := make(map[string]string, len(emailSettingsKeys))

	for key := range emailSettingsKeys {
		if emailSettingsKeys[key] {
			config[key] = safeGetEncryptedSetting(h, key)
		} else {
			config[key] = safeGetSetting(h, key)
		}
	}

	response.JSON(w, config)
}

// handlePostEmailConfig saves email configuration values
func handlePostEmailConfig(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req map[string]string
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	// Save each setting
	for key, value := range req {
		if isEncrypted, exists := emailSettingsKeys[key]; exists {
			if isEncrypted {
				if err := h.DB.SetEncryptedSetting(key, value); err != nil {
					log.Printf("Failed to save encrypted email setting %s: %v", key, err)
					response.Error(w, err, http.StatusInternalServerError)
					return
				}
			} else {
				// Only save non-empty values for non-encrypted settings
				// This allows partial updates
				if value != "" {
					h.DB.SetSetting(key, value)
				}
			}
		}
		// Ignore unknown keys silently
	}

	// Return updated config
	handleGetEmailConfig(h, w, r)
}

// HandleTestEmail sends a test email to verify configuration
//
// POST /api/email/test
func HandleTestEmail(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	// Load current email configuration
	cfg, err := emailpkg.LoadConfig(h.DB)
	if err != nil {
		log.Printf("Failed to load email config for test: %v", err)
		response.Error(w, fmt.Errorf("failed to load email configuration"), http.StatusBadRequest)
		return
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Printf("Email configuration validation failed: %v", err)
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	// Create appropriate sender based on provider
	var sender emailpkg.Sender
	switch cfg.Provider {
	case "smtp":
		sender = emailpkg.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword)
	case "resend":
		sender = emailpkg.NewResendSender(cfg.ResendAPIKey, cfg.ResendFromEmail)
	default:
		response.Error(w, fmt.Errorf("unknown email provider: %s", cfg.Provider), http.StatusBadRequest)
		return
	}

	// Create test email data
	now := time.Now()
	testData := &emailpkg.DigestData{
		Date:      now.Format("2006-01-02 15:04:05"),
		Recipient: cfg.ToAddress,
		Articles: []emailpkg.ArticleDigest{
			{
				FeedTitle:       "Test Feed",
				Title:           "Test Article",
				TranslatedTitle: "Test Article (Translated)",
				TranslatedFirst: "This is a test email to verify your email digest configuration is working correctly.",
				URL:             "https://example.com/test",
				PublishedAt:     now,
			},
		},
	}

	// Send test email
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := sender.SendDigest(ctx, testData); err != nil {
		log.Printf("Failed to send test email: %v", err)
		response.Error(w, fmt.Errorf("failed to send test email: %w", err), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Test email sent successfully",
	})
}
