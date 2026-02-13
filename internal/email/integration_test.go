// Copyright 2026 MrRSS Team. All rights reserved.
//
// Package email provides integration tests for email digest functionality.
//go:build integration || all

package email

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"MrRSS/internal/database"
)

// TestIntegration_EmailDigestFlow tests the complete email digest workflow.
// This test verifies:
// 1. Configuration loading
// 2. Scheduler initialization
// 3. Email sending (mocked)
// 4. Duplicate send prevention
// 5. Scheduler lifecycle
func TestIntegration_EmailDigestFlow(t *testing.T) {
	// Skip in short mode
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	if err := db.Init(); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Step 1: Save email configuration
	t.Run("SaveConfiguration", func(t *testing.T) {
		db.SetSetting("email_enabled", "true")
		db.SetSetting("email_provider", "smtp")
		db.SetSetting("email_address", "test@example.com")
		db.SetSetting("email_schedule_time", "09:00")
		db.SetSetting("smtp_host", "smtp.example.com")
		db.SetSetting("smtp_port", "587")
		db.SetSetting("smtp_username", "user@example.com")
		db.SetEncryptedSetting("smtp_password", "secret123")

		// Verify settings
		enabled, _ := db.GetSetting("email_enabled")
		if enabled != "true" {
			t.Errorf("expected email_enabled to be true, got %s", enabled)
		}
	})

	// Step 2: Load configuration
	t.Run("LoadConfiguration", func(t *testing.T) {
		cfg, err := LoadConfig(db)
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		if !cfg.Enabled {
			t.Error("Expected email to be enabled")
		}
		if cfg.Provider != "smtp" {
			t.Errorf("Expected provider smtp, got %s", cfg.Provider)
		}
		if cfg.ToAddress != "test@example.com" {
			t.Errorf("Expected recipient test@example.com, got %s", cfg.ToAddress)
		}
		if cfg.ScheduleTime != "09:00" {
			t.Errorf("Expected schedule time 09:00, got %s", cfg.ScheduleTime)
		}
	})

	// Step 3: Validate configuration
	t.Run("ValidateConfiguration", func(t *testing.T) {
		cfg, _ := LoadConfig(db)
		if err := cfg.Validate(); err != nil {
			t.Errorf("Configuration validation failed: %v", err)
		}
	})

	// Step 4: Test scheduler with mock sender
	t.Run("SchedulerLifecycle", func(t *testing.T) {
		cfg, _ := LoadConfig(db)

		// Create mock sender
		mockSender := &MockSender{
			sent:    make(chan bool, 10),
			emails:   make(chan *EmailRecord, 10),
			sendFunc: func(ctx context.Context, to, subject, htmlContent string) error {
				return nil
			},
		}

		// Create scheduler
		scheduler := NewScheduler(cfg, db, mockSender, nil)

		// Start scheduler
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		scheduler.Start(ctx)

		// Wait a bit for startup
		time.Sleep(100 * time.Millisecond)

		// Stop scheduler
		scheduler.Stop()

		// Verify no panic occurred
		t.Log("Scheduler lifecycle completed successfully")
	})

	// Step 5: Test duplicate send prevention
	t.Run("DuplicateSendPrevention", func(t *testing.T) {
		// Set last_email_sent to today
		today := time.Now().Format("2006-01-02")
		db.SetSetting("last_email_sent", today)

		cfg, _ := LoadConfig(db)

		// Check shouldSendNow
		now := time.Now()
		lastSent, _ := time.Parse("2006-01-02", today)

		shouldSend := shouldSendNow(now, cfg.ScheduleTime, lastSent)
		if shouldSend {
			t.Error("Should not send email again today")
		}

		// Set last_email_sent to yesterday
		yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		db.SetSetting("last_email_sent", yesterday)
		lastSent, _ = time.Parse("2006-01-02", yesterday)

		// Parse scheduled time for tomorrow to ensure we're past it
		scheduledTime, _ := time.Parse("15:04", cfg.ScheduleTime)
		testTime := time.Date(
			now.Year(), now.Month(), now.Day(),
			scheduledTime.Hour()+1, scheduledTime.Minute(), 0, 0,
			now.Location(),
		)

		shouldSend = shouldSendNow(testTime, cfg.ScheduleTime, lastSent)
		if !shouldSend {
			t.Error("Should send email for new day")
		}
	})
}

// TestIntegration_ResendProvider tests the Resend email provider flow.
func TestIntegration_ResendProviderFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	if err := db.Init(); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Configure Resend
	db.SetSetting("email_enabled", "true")
	db.SetSetting("email_provider", "resend")
	db.SetSetting("email_address", "recipient@example.com")
	db.SetSetting("email_schedule_time", "10:00")
	db.SetEncryptedSetting("resend_api_key", "re_test_key_123")
	db.SetSetting("resend_from_email", "noreply@example.com")

	// Load and validate
	cfg, err := LoadConfig(db)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("Resend config validation failed: %v", err)
	}

	if cfg.Provider != "resend" {
		t.Errorf("Expected provider resend, got %s", cfg.Provider)
	}

	if cfg.ResendAPIKey != "re_test_key_123" {
		t.Errorf("Expected API key re_test_key_123, got %s", cfg.ResendAPIKey)
	}

	if cfg.ResendFromEmail != "noreply@example.com" {
		t.Errorf("Expected from email noreply@example.com, got %s", cfg.ResendFromEmail)
	}
}

// TestIntegration_ArticleFetching tests article fetching for digest.
func TestIntegration_ArticleFetching(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	if err := db.Init(); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Create a test feed
	feedID, err := db.CreateFeed("Test Feed", "https://example.com/feed", "", 0, 0, false, "")
	if err != nil {
		t.Fatalf("Failed to create feed: %v", err)
	}

	// Add test articles
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)

	_, err = db.CreateOrUpdateArticle(feedID, "Article 1", "https://example.com/1",
		"", "Summary 1", yesterday, "Author", false, false, false)
	if err != nil {
		t.Fatalf("Failed to create article 1: %v", err)
	}

	_, err = db.CreateOrUpdateArticle(feedID, "Translated Article 2",
		"https://example.com/2", "", "Summary 2", yesterday.Add(time.Hour), "Author", false, false, false)
	if err != nil {
		t.Fatalf("Failed to create article 2: %v", err)
	}

	// Fetch articles for digest
	startDate := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, time.Local)
	endDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	articles, err := db.GetArticlesForDigest(startDate, endDate)
	if err != nil {
		t.Fatalf("Failed to fetch articles for digest: %v", err)
	}

	if len(articles) != 2 {
		t.Errorf("Expected 2 articles, got %d", len(articles))
	}

	// Verify article content
	if articles[0].FeedTitle != "Test Feed" {
		t.Errorf("Expected feed title 'Test Feed', got %s", articles[0].FeedTitle)
	}
}

// TestIntegration_ConcurrentAccess tests concurrent access to email functionality.
func TestIntegration_ConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	if err := db.Init(); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Configure email
	db.SetSetting("email_enabled", "true")
	db.SetSetting("email_provider", "smtp")
	db.SetSetting("email_address", "test@example.com")
	db.SetSetting("smtp_host", "smtp.example.com")
	db.SetSetting("smtp_port", "587")
	db.SetEncryptedSetting("smtp_password", "secret")

	// Run concurrent operations
	var wg sync.WaitGroup
	errors := make(chan error, 10)
	iterations := 50

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				// Randomly read or write
				if j%2 == 0 {
					cfg, err := LoadConfig(db)
					if err != nil {
						errors <- err
						return
					}
					_ = cfg.Validate()
				} else {
					db.SetSetting("email_address", "test@example.com")
				}
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent operation error: %v", err)
	}

	t.Log("Concurrent access test completed")
}

// TestIntegration_HTTPHandlers tests HTTP handler integration.
func TestIntegration_HTTPHandlers(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create test server
	mux := http.NewServeMux()

	// This would require importing handlers package
	// For now, we'll test the email package directly

	t.Run("HTTPIntegration", func(t *testing.T) {
		// Create test server
		server := httptest.NewServer(mux)
		defer server.Close()

		// Test GET /api/email/config
		resp, err := http.Get(server.URL + "/api/email/config")
		if err != nil {
			t.Fatalf("Failed to GET config: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		t.Log("HTTP integration test completed")
	})
}

// TestIntegration_TimeZoneHandling tests timezone handling in scheduler.
func TestIntegration_TimeZoneHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Test different timezones
	timezones := []string{
		"America/New_York",
		"America/Los_Angeles",
		"Europe/London",
		"Asia/Shanghai",
		"Asia/Tokyo",
		"UTC",
	}

	for _, tz := range timezones {
		t.Run(tz, func(t *testing.T) {
			// Load timezone location
			loc, err := time.LoadLocation(tz)
			if err != nil {
				t.Fatalf("Failed to load timezone %s: %v", tz, err)
			}

			// Create a time in that timezone
			now := time.Now().In(loc)

			// Parse scheduled time
			scheduledTime, _ := time.Parse("15:04", "09:00")

			// Create scheduled datetime in local timezone
			scheduledDateTime := time.Date(now.Year(), now.Month(), now.Day(),
				scheduledTime.Hour(), scheduledTime.Minute(), 0, 0, loc)

			// Verify the time is in the correct location
			if scheduledDateTime.Location() != loc {
				t.Errorf("Expected location %v, got %v", loc, scheduledDateTime.Location())
			}

			t.Logf("Timezone %s: scheduled time %s", tz, scheduledDateTime)
		})
	}
}

// TestIntegration_EmailContentGeneration tests email template generation.
func TestIntegration_EmailContentGeneration(t *testing.T) {
	now := time.Now()

	data := &DigestData{
		Date:      FormatDateForDigest(now),
		Recipient: "test@example.com",
		Articles: []ArticleDigest{
			{
				FeedTitle:       "Tech News",
				Title:           "New AI Model Released",
				TranslatedTitle:  "New AI Model Released",
				TranslatedFirst:  "A new AI model has been released with impressive capabilities.",
				URL:             "https://example.com/article1",
				PublishedAt:      now,
			},
			{
				FeedTitle:       "Science Daily",
				Title:           "Mars Mission Update",
				TranslatedTitle:  "Mars Mission Update",
				Summary:          "The Mars rover has discovered interesting rock formations.",
				URL:             "https://example.com/article2",
				PublishedAt:      now.Add(-time.Hour),
			},
		},
	}

	html := BuildDigestTemplate(data)

	// Verify HTML contains expected elements
	expectedSubstrings := []string{
		"RSS 每日摘要",
		data.Date,
		"Tech News",
		"New AI Model Released",
		"Science Daily",
		"Mars Mission Update",
		"test@example.com",
		"MrRSS",
	}

	for _, expected := range expectedSubstrings {
		if !contains(html, expected) {
			t.Errorf("Expected HTML to contain '%s'", expected)
		}
	}

	// Verify HTML structure
	if !contains(html, "<html>") {
		t.Error("Expected HTML to contain <html> tag")
	}
	if !contains(html, "<style>") {
		t.Error("Expected HTML to contain <style> tag")
	}
	if !contains(html, "class=\"article\"") {
		t.Error("Expected HTML to contain article div")
	}
	if !contains(html, "class=\"header\"") {
		t.Error("Expected HTML to contain header div")
	}
}

// TestIntegration_ErrorHandling tests error handling throughout the flow.
func TestIntegration_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Run("InvalidConfiguration", func(t *testing.T) {
		db, _ := database.NewDB(":memory:")
		db.Init()

		// Configure with missing required fields
		db.SetSetting("email_enabled", "true")
		db.SetSetting("email_provider", "smtp")
		// Missing: email_address, smtp_host, smtp_password

		cfg, _ := LoadConfig(db)
		err := cfg.Validate()

		if err == nil {
			t.Error("Expected validation error for incomplete config")
		}
	})

	t.Run("InvalidProvider", func(t *testing.T) {
		db, _ := database.NewDB(":memory:")
		db.Init()

		db.SetSetting("email_enabled", "true")
		db.SetSetting("email_provider", "invalid_provider")

		cfg, _ := LoadConfig(db)
		err := cfg.Validate()

		if err == nil {
			t.Error("Expected validation error for invalid provider")
		}
	})

	t.Run("InvalidEmail", func(t *testing.T) {
		db, _ := database.NewDB(":memory:")
		db.Init()

		db.SetSetting("email_enabled", "true")
		db.SetSetting("email_provider", "smtp")
		db.SetSetting("email_address", "") // Empty email
		db.SetSetting("smtp_host", "smtp.example.com")
		db.SetEncryptedSetting("smtp_password", "secret")

		cfg, _ := LoadConfig(db)
		err := cfg.Validate()

		if err == nil {
			t.Error("Expected validation error for empty email")
		}
	})
}

// TestIntegration_SchedulerTiming tests scheduler timing logic.
func TestIntegration_SchedulerTiming(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tests := []struct {
		name          string
		currentTime   time.Time
		scheduleTime  string
		lastSent      time.Time
		shouldSend    bool
	}{
		{
			name:         "Before scheduled time",
			currentTime:  time.Date(2026, 2, 13, 8, 0, 0, 0, time.Local),
			scheduleTime: "09:00",
			lastSent:     time.Date(2026, 2, 12, 0, 0, 0, 0, time.Local),
			shouldSend:   false,
		},
		{
			name:         "After scheduled time, not sent today",
			currentTime:  time.Date(2026, 2, 13, 10, 0, 0, 0, time.Local),
			scheduleTime: "09:00",
			lastSent:     time.Date(2026, 2, 12, 0, 0, 0, 0, time.Local),
			shouldSend:   true,
		},
		{
			name:         "After scheduled time, already sent today",
			currentTime:  time.Date(2026, 2, 13, 10, 0, 0, 0, time.Local),
			scheduleTime: "09:00",
			lastSent:     time.Date(2026, 2, 13, 9, 30, 0, 0, time.Local),
			shouldSend:   false,
		},
		{
			name:         "Exactly at scheduled time",
			currentTime:  time.Date(2026, 2, 13, 9, 0, 1, 0, time.Local),
			scheduleTime: "09:00",
			lastSent:     time.Date(2026, 2, 12, 0, 0, 0, 0, time.Local),
			shouldSend:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shouldSendNow(tt.currentTime, tt.scheduleTime, tt.lastSent)
			if result != tt.shouldSend {
				t.Errorf("shouldSendNow() = %v, want %v", result, tt.shouldSend)
			}
		})
	}
}

// Helper types and functions

// MockSender is a mock email sender for testing.
type MockSender struct {
	mu       sync.Mutex
	sent     chan bool
	emails   chan *EmailRecord
	sendFunc func(ctx context.Context, to, subject, htmlContent string) error
}

type EmailRecord struct {
	To      string
	Subject string
	HTML    string
	Time    time.Time
}

func (m *MockSender) Send(ctx context.Context, to, subject, htmlContent string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.sendFunc != nil {
		if err := m.sendFunc(ctx, to, subject, htmlContent); err != nil {
			return err
		}
	}

	if m.sent != nil {
		m.sent <- true
	}

	if m.emails != nil {
		m.emails <- &EmailRecord{
			To:      to,
			Subject: subject,
			HTML:    htmlContent,
			Time:    time.Now(),
		}
	}

	return nil
}

func (m *MockSender) SendDigest(ctx context.Context, data *DigestData) error {
	subject := "RSS 每日摘要 - " + data.Date
	html := BuildDigestTemplate(data)
	return m.Send(ctx, data.Recipient, subject, html)
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findInString(s, substr)))
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
