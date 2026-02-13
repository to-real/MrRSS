// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email sending functionality for digest features.
package email

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// DigestData contains data for daily digest email
type DigestData struct {
	Date      string           `json:"date"`
	Articles  []ArticleDigest `json:"articles"`
	Recipient string          `json:"recipient"`
}

// ArticleDigest represents a single article in digest
type ArticleDigest struct {
	FeedTitle       string    `json:"feed_title"`
	Title           string    `json:"title"`
	TranslatedTitle string    `json:"translated_title,omitempty"` // Translated article title
	TranslatedFirst string    `json:"translated_first,omitempty"` // First paragraph translation
	Summary         string    `json:"summary,omitempty"`         // AI summary
	URL             string    `json:"url"`                       // Original article URL
	PublishedAt     time.Time `json:"published_at"`
}

// Sender defines the interface for email sending services
type Sender interface {
	// Send sends an email to the specified recipient
	Send(ctx context.Context, to, subject, htmlContent string) error

	// SendDigest sends a daily digest email containing articles
	SendDigest(ctx context.Context, data *DigestData) error
}

// Config holds email configuration
type Config struct {
	Enabled      bool   `json:"enabled"`                // Email digest feature enabled
	Provider     string `json:"provider"`               // "smtp" or "resend"
	ToAddress    string `json:"to_address"`             // Recipient email address
	ScheduleTime string `json:"schedule_time"`          // Format: "HH:MM", e.g., "09:00"

	// SMTP specific settings
	SMTPHost     string `json:"smtp_host"`
	SMTPPort     int    `json:"smtp_port"`
	SMTPUsername string `json:"smtp_username"`
	SMTPPassword string `json:"smtp_password"`

	// Resend specific settings
	ResendAPIKey   string `json:"resend_api_key"`
	ResendFromEmail string `json:"resend_from_email"`
}

// DBInterface defines the minimal database interface needed for email settings
type DBInterface interface {
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
	GetEncryptedSetting(key string) (string, error)
	SetEncryptedSetting(key, value string) error
}

// LoadConfig loads email configuration from the database.
// It uses default values for any settings that are not found or are empty.
func LoadConfig(db DBInterface) (*Config, error) {
	cfg := &Config{
		// Set defaults
		Provider:     "smtp",
		ScheduleTime: "09:00",
		SMTPPort:     587,
	}

	// Load basic settings
	enabled, _ := db.GetSetting("email_enabled")
	if enabled == "true" {
		cfg.Enabled = true
	}

	provider, _ := db.GetSetting("email_provider")
	if provider != "" {
		cfg.Provider = provider
	}

	toAddress, _ := db.GetSetting("email_address")
	cfg.ToAddress = toAddress

	scheduleTime, _ := db.GetSetting("email_schedule_time")
	if scheduleTime != "" {
		cfg.ScheduleTime = scheduleTime
	}

	// Load SMTP settings
	smtpHost, _ := db.GetSetting("smtp_host")
	cfg.SMTPHost = smtpHost

	smtpPort, _ := db.GetSetting("smtp_port")
	if smtpPort != "" {
		if port, err := strconv.Atoi(smtpPort); err == nil {
			cfg.SMTPPort = port
		}
	}

	smtpUsername, _ := db.GetSetting("smtp_username")
	cfg.SMTPUsername = smtpUsername

	smtpPassword, _ := db.GetEncryptedSetting("smtp_password")
	cfg.SMTPPassword = smtpPassword

	// Load Resend settings
	resendAPIKey, _ := db.GetEncryptedSetting("resend_api_key")
	cfg.ResendAPIKey = resendAPIKey

	resendFromEmail, _ := db.GetSetting("resend_from_email")
	cfg.ResendFromEmail = resendFromEmail

	return cfg, nil
}

// Validate checks if the configuration has enough information to send emails.
// It returns an error if the current provider's required settings are missing.
func (c *Config) Validate() error {
	if !c.Enabled {
		return fmt.Errorf("email is not enabled")
	}

	if c.ToAddress == "" {
		return fmt.Errorf("recipient email address is required")
	}

	switch c.Provider {
	case "smtp":
		if c.SMTPHost == "" {
			return fmt.Errorf("SMTP host is required")
		}
		if c.SMTPPort <= 0 || c.SMTPPort > 65535 {
			return fmt.Errorf("SMTP port must be between 1 and 65535")
		}
		if c.SMTPUsername == "" {
			return fmt.Errorf("SMTP username is required")
		}
		if c.SMTPPassword == "" {
			return fmt.Errorf("SMTP password is required")
		}
	case "resend":
		if c.ResendAPIKey == "" {
			return fmt.Errorf("Resend API key is required")
		}
		if c.ResendFromEmail == "" {
			return fmt.Errorf("Resend from email is required")
		}
	default:
		return fmt.Errorf("unknown email provider: %s", c.Provider)
	}

	return nil
}
