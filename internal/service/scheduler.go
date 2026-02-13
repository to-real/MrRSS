// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package service provides business logic services for email scheduling.
package service

import (
	"context"
	"fmt"
	"log"
	"sync"

	"MrRSS/internal/database"
	"MrRSS/internal/email"
)

// EmailSchedulerService manages the email digest scheduler lifecycle.
type EmailSchedulerService struct {
	mu              sync.RWMutex
	scheduler       *email.Scheduler
	db              email.DBInterface
	dbImpl          *database.DB // Actual database for article fetching
	articleFetcher  email.ArticleFetcher
	running         bool
}

// NewEmailSchedulerService creates a new email scheduler service.
func NewEmailSchedulerService(db *database.DB) *EmailSchedulerService {
	return &EmailSchedulerService{
		db:     db,
		dbImpl:  db,
	}
}

// Start begins the email scheduler if enabled.
// Returns error if configuration is invalid.
// Logs and returns nil if email is not enabled (not an error).
func (s *EmailSchedulerService) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		log.Println("Email scheduler already running")
		return nil
	}

	// Load email configuration
	cfg, err := email.LoadConfig(s.db)
	if err != nil {
		return fmt.Errorf("failed to load email config: %w", err)
	}

	// Check if email is enabled
	if !cfg.Enabled {
		log.Println("Email digest is disabled, not starting scheduler")
		return nil
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Printf("Email configuration invalid: %v, not starting scheduler", err)
		return fmt.Errorf("invalid email configuration: %w", err)
	}

	// Create sender based on provider
	var sender email.Sender
	switch cfg.Provider {
	case "smtp":
		sender = email.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword)
		log.Printf("Created SMTP sender for %s", cfg.SMTPHost)
	case "resend":
		sender = email.NewResendSender(cfg.ResendAPIKey, cfg.ResendFromEmail)
		log.Println("Created Resend sender")
	default:
		return fmt.Errorf("unknown email provider: %s", cfg.Provider)
	}

	// Create article fetcher if not already set
	if s.articleFetcher == nil {
		// Use the database as article fetcher
		s.articleFetcher = email.NewArticleFetcherAdapter(s.dbImpl)
	}

	// Create and start scheduler
	s.scheduler = email.NewScheduler(cfg, s.db, sender, s.articleFetcher)
	s.scheduler.Start(ctx)
	s.running = true

	log.Println("Email scheduler started")
	return nil
}

// Stop stops the email scheduler gracefully.
func (s *EmailSchedulerService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	if s.scheduler != nil {
		s.scheduler.Stop()
		log.Println("Email scheduler stopped")
	}

	s.running = false
}

// IsRunning returns whether the scheduler is currently running.
func (s *EmailSchedulerService) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// Restart stops and starts the scheduler with new configuration.
// Useful when settings are updated.
func (s *EmailSchedulerService) Restart(ctx context.Context) error {
	s.Stop()
	return s.Start(ctx)
}
