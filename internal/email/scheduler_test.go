// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email scheduling functionality for digest features.
package email

import (
	"context"
	"errors"
	"testing"
	"time"
)

// MockDB implements DBInterface for testing
type MockDB struct {
	settings map[string]string
}

func NewMockDB() *MockDB {
	return &MockDB{
		settings: make(map[string]string),
	}
}

func (m *MockDB) GetSetting(key string) (string, error) {
	if val, ok := m.settings[key]; ok {
		return val, nil
	}
	return "", nil
}

func (m *MockDB) SetSetting(key, value string) error {
	m.settings[key] = value
	return nil
}

func (m *MockDB) GetEncryptedSetting(key string) (string, error) {
	if val, ok := m.settings[key]; ok {
		return val, nil
	}
	return "", nil
}

func (m *MockDB) SetEncryptedSetting(key, value string) error {
	m.settings[key] = value
	return nil
}

// MockFetcher implements ArticleFetcher for testing
type MockFetcher struct {
	articles []ArticleDigest
	err      error
}

func (m *MockFetcher) GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error) {
	return m.articles, m.err
}

// MockSender implements Sender for testing
type MockSender struct {
	sent     bool
	sentData *DigestData
	err      error
}

func (m *MockSender) Send(ctx context.Context, to, subject, htmlContent string) error {
	m.sent = true
	return m.err
}

func (m *MockSender) SendDigest(ctx context.Context, data *DigestData) error {
	m.sent = true
	m.sentData = data
	return m.err
}

func TestShouldSendNow(t *testing.T) {
	tests := []struct {
		name         string
		scheduleTime string
		testTime     time.Time
		lastSent     time.Time
		expected     bool
	}{
		{
			name:         "at exactly 9:00:00 - should send",
			scheduleTime: "09:00",
			testTime:     time.Date(2025, 2, 13, 9, 0, 0, 0, time.UTC),
			lastSent:     time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC),
			expected:     true,
		},
		{
			name:         "at 10:00:00 same day - should send",
			scheduleTime: "09:00",
			testTime:     time.Date(2025, 2, 13, 10, 0, 0, 0, time.UTC),
			lastSent:     time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC),
			expected:     true,
		},
		{
			name:         "at 8:59:59 - before scheduled time",
			scheduleTime: "09:00",
			testTime:     time.Date(2025, 2, 13, 8, 59, 59, 0, time.UTC),
			lastSent:     time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC),
			expected:     false,
		},
		{
			name:         "at 9:00:01 - should send",
			scheduleTime: "09:00",
			testTime:     time.Date(2025, 2, 13, 9, 0, 1, 0, time.UTC),
			lastSent:     time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC),
			expected:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shouldSendNow(tt.testTime, tt.scheduleTime, tt.lastSent)
			if result != tt.expected {
				t.Errorf("shouldSendNow() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestShouldNotSendAlreadySent(t *testing.T) {
	// Test that we don't send twice in one day
	scheduleTime := "09:00"
	testTime := time.Date(2025, 2, 13, 10, 0, 0, 0, time.UTC)
	lastSent := time.Date(2025, 2, 13, 9, 0, 0, 0, time.UTC) // Already sent today

	result := shouldSendNow(testTime, scheduleTime, lastSent)
	if result {
		t.Error("Should not send twice in one day")
	}
}

func TestShouldNotSendBeforeTime(t *testing.T) {
	// Test at 8:59 - should not send yet
	scheduleTime := "09:00"
	testTime := time.Date(2025, 2, 13, 8, 59, 0, 0, time.UTC)
	lastSent := time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC)

	result := shouldSendNow(testTime, scheduleTime, lastSent)
	if result {
		t.Error("Should not send before scheduled time")
	}
}

func TestSchedulerShouldSendToday(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	// Set last sent to yesterday
	db.SetSetting("last_email_sent", "2025-02-12")

	sender := &MockSender{}
	fetcher := &MockFetcher{
		articles: []ArticleDigest{
			{
				FeedTitle:  "Test Feed",
				Title:       "Test Article",
				URL:         "https://example.com/article",
				PublishedAt: time.Date(2025, 2, 13, 10, 0, 0, 0, time.UTC),
			},
		},
	}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	// Test at 10:00 AM (after scheduled time)
	testTime := time.Date(2025, 2, 13, 10, 0, 0, 0, time.Local)

	result := scheduler.shouldSendToday(testTime)
	if !result {
		t.Error("Should send today - time is after schedule and not sent yet today")
	}
}

func TestSchedulerShouldNotSendTodayAlreadySent(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	// Set last sent to today
	today := time.Now().Format("2006-01-02")
	db.SetSetting("last_email_sent", today)

	sender := &MockSender{}
	fetcher := &MockFetcher{}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	// Test at 10:00 AM (after scheduled time but already sent)
	testTime := time.Now()

	result := scheduler.shouldSendToday(testTime)
	if result {
		t.Error("Should not send today - already sent today")
	}
}

func TestSchedulerShouldNotSendTodayBeforeSchedule(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	// No last sent set

	sender := &MockSender{}
	fetcher := &MockFetcher{}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	// Test at 8:00 AM (before scheduled time)
	testTime := time.Date(2025, 2, 13, 8, 0, 0, 0, time.Local)

	result := scheduler.shouldSendToday(testTime)
	if result {
		t.Error("Should not send today - before scheduled time")
	}
}

func TestSendDailyDigest(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	sender := &MockSender{}

	expectedArticle := ArticleDigest{
		FeedTitle:       "Test Feed",
		Title:            "Test Article",
		TranslatedTitle:   "Test Article Translation",
		TranslatedFirst:   "First paragraph translation",
		Summary:          "Article summary",
		URL:              "https://example.com/article",
		PublishedAt:       time.Date(2025, 2, 13, 10, 0, 0, 0, time.UTC),
	}

	fetcher := &MockFetcher{
		articles: []ArticleDigest{expectedArticle},
	}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	ctx := context.Background()
	err := scheduler.sendDailyDigest(ctx)

	if err != nil {
		t.Errorf("sendDailyDigest() returned error: %v", err)
	}

	if !sender.sent {
		t.Error("Sender.SendDigest was not called")
	}

	if sender.sentData == nil {
		t.Fatal("Sent data is nil")
	}

	if sender.sentData.Recipient != "test@example.com" {
		t.Errorf("Expected recipient test@example.com, got %s", sender.sentData.Recipient)
	}

	if len(sender.sentData.Articles) != 1 {
		t.Errorf("Expected 1 article, got %d", len(sender.sentData.Articles))
	}
}

func TestSendDailyDigestNoArticles(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	sender := &MockSender{}
	fetcher := &MockFetcher{
		articles: []ArticleDigest{}, // No articles
	}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	ctx := context.Background()
	err := scheduler.sendDailyDigest(ctx)

	// Should return nil (no error) when there are no articles
	if err != nil {
		t.Errorf("sendDailyDigest() with no articles should return nil, got: %v", err)
	}

	if sender.sent {
		t.Error("Sender should not be called when there are no articles")
	}
}

func TestSendDailyDigestFetchError(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	sender := &MockSender{}
	mockErr := errors.New("fetch error")
	fetcher := &MockFetcher{
		err: mockErr,
	}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	ctx := context.Background()
	err := scheduler.sendDailyDigest(ctx)

	if err == nil {
		t.Error("sendDailyDigest() should return error when fetcher fails")
	}

	if sender.sent {
		t.Error("Sender should not be called when fetcher fails")
	}
}

func TestNewScheduler(t *testing.T) {
	cfg := &Config{
		Enabled:      true,
		ScheduleTime: "09:00",
		ToAddress:    "test@example.com",
	}

	db := NewMockDB()
	sender := &MockSender{}
	fetcher := &MockFetcher{}

	scheduler := NewScheduler(cfg, db, sender, fetcher)

	if scheduler == nil {
		t.Fatal("NewScheduler() returned nil")
	}

	if scheduler.config != cfg {
		t.Error("Scheduler config not set correctly")
	}

	if scheduler.db != db {
		t.Error("Scheduler db not set correctly")
	}

	if scheduler.sender != sender {
		t.Error("Scheduler sender not set correctly")
	}

	if scheduler.articleFetcher != fetcher {
		t.Error("Scheduler articleFetcher not set correctly")
	}

	if scheduler.done == nil {
		t.Error("Scheduler done channel not initialized")
	}
}
