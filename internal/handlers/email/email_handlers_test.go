// Copyright 2026 MrRSS Team. All rights reserved.
package email

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"MrRSS/internal/database"
	emailpkg "MrRSS/internal/email"
	"MrRSS/internal/handlers/core"
)

// setupHandlerWithDB creates a test handler with an in-memory database
func setupHandlerWithDB(t *testing.T) *core.Handler {
	t.Helper()
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("NewDB error: %v", err)
	}
	if err := db.Init(); err != nil {
		t.Fatalf("db Init error: %v", err)
	}
	return core.NewHandler(db, nil, nil, nil)
}

// mockSender is a mock emailpkg.Sender for testing
type mockSender struct {
	sendFunc func(ctx context.Context, to, subject, htmlContent string) error
}

func (m *mockSender) Send(ctx context.Context, to, subject, htmlContent string) error {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, to, subject, htmlContent)
	}
	return nil
}

func (m *mockSender) SendDigest(ctx context.Context, data *emailpkg.DigestData) error {
	return nil
}

func TestHandleEmailConfig_GET(t *testing.T) {
	h := setupHandlerWithDB(t)

	// Set some email configuration values
	h.DB.SetSetting("email_enabled", "true")
	h.DB.SetSetting("email_provider", "smtp")
	h.DB.SetSetting("email_address", "test@example.com")
	h.DB.SetSetting("email_schedule_time", "09:00")
	h.DB.SetSetting("smtp_host", "smtp.example.com")
	h.DB.SetSetting("smtp_port", "587")
	h.DB.SetSetting("smtp_username", "user@example.com")
	h.DB.SetEncryptedSetting("smtp_password", "secret123")
	h.DB.SetEncryptedSetting("resend_api_key", "re_test_key")
	h.DB.SetSetting("resend_from_email", "noreply@example.com")

	req := httptest.NewRequest(http.MethodGet, "/api/email/config", nil)
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var data map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify all email settings are returned
	if data["email_enabled"] != "true" {
		t.Errorf("expected email_enabled true, got %s", data["email_enabled"])
	}
	if data["email_provider"] != "smtp" {
		t.Errorf("expected email_provider smtp, got %s", data["email_provider"])
	}
	if data["email_address"] != "test@example.com" {
		t.Errorf("expected email_address test@example.com, got %s", data["email_address"])
	}
	if data["email_schedule_time"] != "09:00" {
		t.Errorf("expected email_schedule_time 09:00, got %s", data["email_schedule_time"])
	}
	if data["smtp_host"] != "smtp.example.com" {
		t.Errorf("expected smtp_host smtp.example.com, got %s", data["smtp_host"])
	}
	if data["smtp_port"] != "587" {
		t.Errorf("expected smtp_port 587, got %s", data["smtp_port"])
	}
	if data["smtp_username"] != "user@example.com" {
		t.Errorf("expected smtp_username user@example.com, got %s", data["smtp_username"])
	}
	if data["smtp_password"] != "secret123" {
		t.Errorf("expected smtp_password secret123, got %s", data["smtp_password"])
	}
	if data["resend_api_key"] != "re_test_key" {
		t.Errorf("expected resend_api_key re_test_key, got %s", data["resend_api_key"])
	}
	if data["resend_from_email"] != "noreply@example.com" {
		t.Errorf("expected resend_from_email noreply@example.com, got %s", data["resend_from_email"])
	}
}

func TestHandleEmailConfig_GET_EmptySettings(t *testing.T) {
	h := setupHandlerWithDB(t)

	req := httptest.NewRequest(http.MethodGet, "/api/email/config", nil)
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var data map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Verify all keys are present even with empty values
	expectedKeys := []string{
		"email_enabled", "email_provider", "email_address", "email_schedule_time",
		"smtp_host", "smtp_port", "smtp_username", "smtp_password",
		"resend_api_key", "resend_from_email",
	}

	for _, key := range expectedKeys {
		if _, exists := data[key]; !exists {
			t.Errorf("expected key %s to be present", key)
		}
	}
}

func TestHandleEmailConfig_POST(t *testing.T) {
	h := setupHandlerWithDB(t)

	payload := map[string]string{
		"email_enabled":      "true",
		"email_provider":     "smtp",
		"email_address":      "recipient@example.com",
		"email_schedule_time": "08:30",
		"smtp_host":          "smtp.gmail.com",
		"smtp_port":          "587",
		"smtp_username":      "sender@gmail.com",
		"smtp_password":      "mypassword",
		"resend_api_key":     "re_key123",
		"resend_from_email":  "noreply@example.com",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/email/config", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	// Verify settings were saved correctly
	v, _ := h.DB.GetSetting("email_enabled")
	if v != "true" {
		t.Errorf("expected email_enabled true, got %s", v)
	}

	v, _ = h.DB.GetSetting("email_provider")
	if v != "smtp" {
		t.Errorf("expected email_provider smtp, got %s", v)
	}

	v, _ = h.DB.GetSetting("email_address")
	if v != "recipient@example.com" {
		t.Errorf("expected email_address recipient@example.com, got %s", v)
	}

	// Verify encrypted settings
	dec, err := h.DB.GetEncryptedSetting("smtp_password")
	if err != nil {
		t.Errorf("GetEncryptedSetting error: %v", err)
	}
	if dec != "mypassword" {
		t.Errorf("expected smtp_password decrypted to be mypassword, got %s", dec)
	}

	dec, err = h.DB.GetEncryptedSetting("resend_api_key")
	if err != nil {
		t.Errorf("GetEncryptedSetting error: %v", err)
	}
	if dec != "re_key123" {
		t.Errorf("expected resend_api_key decrypted to be re_key123, got %s", dec)
	}
}

func TestHandleEmailConfig_POST_InvalidJSON(t *testing.T) {
	h := setupHandlerWithDB(t)

	req := httptest.NewRequest(http.MethodPost, "/api/email/config", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}

func TestHandleEmailConfig_POST_PartialUpdate(t *testing.T) {
	h := setupHandlerWithDB(t)

	// First set initial values
	h.DB.SetSetting("email_enabled", "false")
	h.DB.SetSetting("email_provider", "smtp")
	h.DB.SetSetting("email_address", "old@example.com")

	// Partial update
	payload := map[string]string{
		"email_enabled": "true",
		"email_address": "new@example.com",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/email/config", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	// Verify updated values
	v, _ := h.DB.GetSetting("email_enabled")
	if v != "true" {
		t.Errorf("expected email_enabled true, got %s", v)
	}

	v, _ = h.DB.GetSetting("email_address")
	if v != "new@example.com" {
		t.Errorf("expected email_address new@example.com, got %s", v)
	}

	// Verify unchanged value is still there
	v, _ = h.DB.GetSetting("email_provider")
	if v != "smtp" {
		t.Errorf("expected email_provider smtp, got %s", v)
	}
}

func TestHandleEmailConfig_METHOD_NOT_ALLOWED(t *testing.T) {
	h := setupHandlerWithDB(t)

	req := httptest.NewRequest(http.MethodPut, "/api/email/config", nil)
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", resp.StatusCode)
	}
}

func TestHandleTestEmail_Success(t *testing.T) {
	h := setupHandlerWithDB(t)

	// Set up minimal email config for testing
	h.DB.SetSetting("email_enabled", "true")
	h.DB.SetSetting("email_provider", "smtp")
	h.DB.SetSetting("email_address", "test@example.com")
	h.DB.SetSetting("smtp_host", "smtp.example.com")
	h.DB.SetSetting("smtp_port", "587")
	h.DB.SetSetting("smtp_username", "user@example.com")
	h.DB.SetEncryptedSetting("smtp_password", "secret")

	// Create mock sender that succeeds
	mockSend := &mockSender{
		sendFunc: func(ctx context.Context, to, subject, htmlContent string) error {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/email/test", nil)
	w := httptest.NewRecorder()

	HandleTestEmail(h, w, req, mockSend)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if data["success"] != true {
		t.Errorf("expected success true, got %v", data["success"])
	}
}

func TestHandleTestEmail_EmailNotConfigured(t *testing.T) {
	h := setupHandlerWithDB(t)

	// No email configuration set

	mockSend := &mockSender{}

	req := httptest.NewRequest(http.MethodPost, "/api/email/test", nil)
	w := httptest.NewRecorder()

	HandleTestEmail(h, w, req, mockSend)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", resp.StatusCode)
	}
}

func TestHandleTestEmail_SenderError(t *testing.T) {
	h := setupHandlerWithDB(t)

	// Set up minimal email config
	h.DB.SetSetting("email_enabled", "true")
	h.DB.SetSetting("email_provider", "smtp")
	h.DB.SetSetting("email_address", "test@example.com")
	h.DB.SetSetting("smtp_host", "smtp.example.com")
	h.DB.SetSetting("smtp_port", "587")
	h.DB.SetSetting("smtp_username", "user@example.com")
	h.DB.SetEncryptedSetting("smtp_password", "secret")

	// Create mock sender that fails
	mockSend := &mockSender{
		sendFunc: func(ctx context.Context, to, subject, htmlContent string) error {
			return context.DeadlineExceeded
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/email/test", nil)
	w := httptest.NewRecorder()

	HandleTestEmail(h, w, req, mockSend)

	resp := w.Result()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d", resp.StatusCode)
	}
}
