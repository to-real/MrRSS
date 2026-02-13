// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email sending functionality for digest features.
package email

import (
	"context"
	"testing"
)

func TestResendSender_BuildRequest(t *testing.T) {
	sender := &ResendSender{
		APIKey:     "test-api-key",
		FromEmail:  "noreply@example.com",
		HTTPClient: nil,
	}

	data := &DigestData{
		Date:      "2025-02-13",
		Articles:   []ArticleDigest{},
		Recipient: "test@example.com",
	}

	req, err := sender.buildRequest(data)
	if err != nil {
		t.Fatalf("Failed to build request: %v", err)
	}

	// Check request properties
	if req.Method != "POST" {
		t.Errorf("Expected POST, got %s", req.Method)
	}

	if req.URL.String() != "https://api.resend.com/emails" {
		t.Errorf("Unexpected URL: %s", req.URL.String())
	}
}
