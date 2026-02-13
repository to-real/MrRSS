// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email scheduling functionality for digest features.
package email

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ArticleFetcher defines interface for fetching articles for digest.
type ArticleFetcher interface {
	GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error)
}

// Scheduler handles daily email scheduling.
type Scheduler struct {
	config         *Config
	db              DBInterface
	sender          Sender
	articleFetcher  ArticleFetcher
	ticker          *time.Ticker
	done            chan bool
}

// NewScheduler creates a new email scheduler.
func NewScheduler(cfg *Config, db DBInterface, sender Sender, fetcher ArticleFetcher) *Scheduler {
	return &Scheduler{
		config:         cfg,
		db:              db,
		sender:          sender,
		articleFetcher:  fetcher,
		done:            make(chan bool),
	}
}

// Start begins the email scheduler goroutine.
// If email is not enabled, it logs and returns immediately.
func (s *Scheduler) Start(ctx context.Context) {
	if !s.config.Enabled {
		log.Println("Email scheduler is disabled")
		return
	}

	// Create ticker that checks every minute
	s.ticker = time.NewTicker(1 * time.Minute)

	log.Printf("Email scheduler started, checking every minute for scheduled time: %s", s.config.ScheduleTime)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.checkAndSend(ctx)
			case <-s.done:
				log.Println("Email scheduler stopping (done signal)")
				return
			case <-ctx.Done():
				log.Println("Email scheduler stopping (context cancelled)")
				return
			}
		}
	}()
}

// Stop gracefully stops the scheduler.
func (s *Scheduler) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	select {
	case s.done <- true:
		// Signal sent successfully
	case <-time.After(5 * time.Second):
		log.Println("Timeout waiting for scheduler to stop")
	}
}

// checkAndSend checks if it's time to send the daily digest and sends it if so.
func (s *Scheduler) checkAndSend(ctx context.Context) {
	now := time.Now()

	// Check if we should send now
	if !s.shouldSendToday(now) {
		return
	}

	// Send digest
	if err := s.sendDailyDigest(ctx); err != nil {
		log.Printf("Failed to send daily digest: %v", err)
		return
	}

	// Record that we sent today
	todayStr := now.Format("2006-01-02")
	if err := s.db.SetSetting("last_email_sent", todayStr); err != nil {
		log.Printf("Failed to record last email sent date: %v", err)
	} else {
		log.Printf("Daily digest sent successfully at %s", now.Format(time.RFC3339))
	}
}

// shouldSendToday checks if the digest should be sent today based on:
// 1. Current time is after scheduled time
// 2. We haven't already sent today
func (s *Scheduler) shouldSendToday(now time.Time) bool {
	// Parse scheduled time
	scheduledTime, err := time.Parse("15:04", s.config.ScheduleTime)
	if err != nil {
		log.Printf("Invalid schedule time format: %s, error: %v", s.config.ScheduleTime, err)
		return false
	}

	// Get today's scheduled time in local timezone
	scheduledDateTime := time.Date(now.Year(), now.Month(), now.Day(),
		scheduledTime.Hour(), scheduledTime.Minute(), 0, 0, now.Location())

	// Check if we've passed scheduled time today
	if now.Before(scheduledDateTime) {
		return false
	}

	// Check if we already sent today
	lastSentStr, _ := s.db.GetSetting("last_email_sent")
	if lastSentStr != "" {
		lastSent, err := time.Parse("2006-01-02", lastSentStr)
		if err == nil && lastSent.Format("2006-01-02") == now.Format("2006-01-02") {
			return false // Already sent today
		}
	}

	return true
}

// sendDailyDigest sends the daily digest email with articles from yesterday.
func (s *Scheduler) sendDailyDigest(ctx context.Context) error {
	// Get articles from yesterday
	now := time.Now()
	yesterdayStart := now.AddDate(0, 0, -1)
	yesterdayStart = time.Date(yesterdayStart.Year(), yesterdayStart.Month(), yesterdayStart.Day(), 0, 0, 0, 0, time.Local)
	yesterdayEnd := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	articles, err := s.articleFetcher.GetArticlesForDigest(yesterdayStart, yesterdayEnd)
	if err != nil {
		return fmt.Errorf("failed to get articles: %w", err)
	}

	if len(articles) == 0 {
		log.Println("No articles to send in digest")
		return nil
	}

	data := &DigestData{
		Date:      FormatDateForDigest(now),
		Articles:   articles,
		Recipient: s.config.ToAddress,
	}

	return s.sender.SendDigest(ctx, data)
}

// shouldSendNow is a helper function for testing send timing logic.
// It checks if an email should be sent at the given time based on:
// 1. Current time is after scheduled time
// 2. Last sent date is not today
func shouldSendNow(now time.Time, scheduleTime string, lastSent time.Time) bool {
	// Parse scheduled time
	scheduled, err := time.Parse("15:04", scheduleTime)
	if err != nil {
		return false
	}

	// Get today's scheduled time in same location as now
	scheduledDateTime := time.Date(now.Year(), now.Month(), now.Day(),
		scheduled.Hour(), scheduled.Minute(), 0, 0, now.Location())

	// Must be past scheduled time
	if now.Before(scheduledDateTime) {
		return false
	}

	// Must not have sent today
	if lastSent.Format("2006-01-02") == now.Format("2006-01-02") {
		return false
	}

	return true
}
