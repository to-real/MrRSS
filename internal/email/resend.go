// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ResendSender struct {
	APIKey     string
	FromEmail   string
	HTTPClient *http.Client
}

type ResendEmailRequest struct {
	From    string
	To      string
	Subject string
	Html    string
}

func NewResendSender(apiKey, fromEmail string) *ResendSender {
	return &ResendSender{
		APIKey:     apiKey,
		FromEmail:   fromEmail,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (r *ResendSender) Send(ctx context.Context, to, subject, htmlContent string) error {
	reqBody := ResendEmailRequest{
		From:    r.FromEmail,
		To:      to,
		Subject: subject,
		Html:    htmlContent,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.APIKey)

	resp, err := r.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (r *ResendSender) SendDigest(ctx context.Context, data *DigestData) error {
	subject := fmt.Sprintf("📅 RSS 每日摘要 - %s", data.Date)
	htmlContent := r.buildDigestContent(data)
	return r.Send(ctx, data.Recipient, subject, htmlContent)
}

func (r *ResendSender) buildRequest(data *DigestData) (*http.Request, error) {
	subject := fmt.Sprintf("📅 RSS 每日摘要 - %s", data.Date)
	htmlContent := r.buildDigestContent(data)

	reqBody := ResendEmailRequest{
		From:    r.FromEmail,
		To:      data.Recipient,
		Subject: subject,
		Html:    htmlContent,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.APIKey)

	return req, nil
}

func (r *ResendSender) buildDigestContent(data *DigestData) string {
	smtp := &SMTPSender{}
	return smtp.buildDigestContent(data)
}
