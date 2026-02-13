package config

import "testing"

func TestGetString_KnownKeys(t *testing.T) {
	// A few representative keys
	if v := GetString("language"); v == "" {
		t.Fatalf("expected non-empty language default")
	}
	if v := GetString("update_interval"); v == "" {
		t.Fatalf("expected non-empty update_interval default")
	}
	if v := GetString("show_article_preview_images"); v == "" {
		t.Fatalf("expected non-empty show_article_preview_images default")
	}
}

func TestGetString_EmailConfiguration(t *testing.T) {
	// Test all email configuration fields
	tests := []struct {
		key      string
		wantType string // "string" or "bool"
	}{
		{"email_address", "string"},
		{"email_enabled", "bool"},
		{"email_provider", "string"},
		{"email_schedule_time", "string"},
		{"resend_api_key", "string"},
		{"resend_from_email", "string"},
		{"smtp_host", "string"},
		{"smtp_password", "string"},
		{"smtp_port", "string"},
		{"smtp_username", "string"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			v := GetString(tt.key)
			if v == "" {
				t.Fatalf("expected non-empty value for %q", tt.key)
			}
			// For boolean fields, verify the returned value is "true" or "false"
			if tt.wantType == "bool" && v != "true" && v != "false" {
				t.Fatalf("expected bool string for %q, got %q", tt.key, v)
			}
		})
	}
}

func TestGetString_EmailDefaults(t *testing.T) {
	// Verify specific default values for email configuration
	if v := GetString("email_enabled"); v != "false" {
		t.Fatalf("expected email_enabled default to be 'false', got %q", v)
	}
	if v := GetString("email_provider"); v != "smtp" {
		t.Fatalf("expected email_provider default to be 'smtp', got %q", v)
	}
	if v := GetString("email_schedule_time"); v != "09:00" {
		t.Fatalf("expected email_schedule_time default to be '09:00', got %q", v)
	}
	if v := GetString("smtp_port"); v != "587" {
		t.Fatalf("expected smtp_port default to be '587', got %q", v)
	}
}

func TestGetString_UnknownKey(t *testing.T) {
	if v := GetString("this_key_does_not_exist"); v != "" {
		t.Fatalf("expected empty string for unknown key, got %q", v)
	}
}
