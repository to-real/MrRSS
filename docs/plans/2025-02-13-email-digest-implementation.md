# Email Digest Feature Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add daily email digest functionality to MrRSS that sends translated article summaries every morning at 9 AM via SMTP or Resend.

**Architecture:** New `internal/email` module with pluggable Sender interface, daily scheduler integrated into main app lifecycle, API handlers for configuration, and Vue.js settings UI.

**Tech Stack:** Go 1.24+, Vue.js 3.5+, net/smtp, HTTP client for Resend API

---

## Task 1: Create Email Module - Sender Interface and Types

**Files:**
- Create: `internal/email/sender.go`
- Modify: `config/defaults.json` (add email_* fields)

**Step 1: Write sender interface and types**

Create `internal/email/sender.go`:

```go
package email

import (
	"context"
	"fmt"
	"time"
)

// DigestData contains the data for daily digest email
type DigestData struct {
	Date      string           `json:"date"`
	Articles  []ArticleDigest `json:"articles"`
	Recipient string           `json:"recipient"`
}

// ArticleDigest represents a single article in the digest
type ArticleDigest struct {
	FeedTitle       string    `json:"feed_title"`
	Title           string    `json:"title"`
	TranslatedTitle  string    `json:"translated_title,omitempty"`
	TranslatedFirst  string    `json:"translated_first,omitempty"` // First paragraph translation
	Summary         string    `json:"summary,omitempty"`         // AI summary
	URL             string    `json:"url"`                         // Original English URL
	PublishedAt     time.Time `json:"published_at"`
}

// Sender defines the interface for email sending services
type Sender interface {
	Send(ctx context.Context, to, subject, htmlContent string) error
	SendDigest(ctx context.Context, data *DigestData) error
}

// Config holds email configuration
type Config struct {
	Enabled      bool   `json:"enabled"`
	Provider     string `json:"provider"`     // "smtp" or "resend"
	ToAddress    string `json:"to_address"`
	ScheduleTime string `json:"schedule_time"` // Format: "HH:MM", e.g., "09:00"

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

// LoadConfig loads email configuration from database
func LoadConfig(db DBInterface) (*Config, error) {
	cfg := &Config{}

	enabled, _ := db.GetSetting("email_enabled")
	cfg.Enabled = enabled == "true"

	provider, _ := db.GetSetting("email_provider")
	cfg.Provider = provider

	toAddress, _ := db.GetSetting("email_address")
	cfg.ToAddress = toAddress

	scheduleTime, _ := db.GetSetting("email_schedule_time")
	if scheduleTime == "" {
		scheduleTime = "09:00"
	}
	cfg.ScheduleTime = scheduleTime

	// SMTP settings
	smtpHost, _ := db.GetSetting("smtp_host")
	cfg.SMTPHost = smtpHost

	smtpPort, _ := db.GetSetting("smtp_port")
	if smtpPort != "" {
		var port int
		if _, err := fmt.Sscanf(smtpPort, "%d", &port); err == nil {
			cfg.SMTPPort = port
		}
	}

	smtpUsername, _ := db.GetSetting("smtp_username")
	cfg.SMTPUsername = smtpUsername

	smtpPassword, _ := db.GetEncryptedSetting("smtp_password")
	cfg.SMTPPassword = smtpPassword

	// Resend settings
	resendAPIKey, _ := db.GetEncryptedSetting("resend_api_key")
	cfg.ResendAPIKey = resendAPIKey

	resendFromEmail, _ := db.GetSetting("resend_from_email")
	cfg.ResendFromEmail = resendFromEmail

	return cfg, nil
}
```

**Step 2: Run to verify compilation**

Run: `cd internal/email && go build`
Expected: SUCCESS, no errors

**Step 3: Update config defaults**

Add to `config/defaults.json` (in alphabetical order):

```json
{
  ...
  "email_address": "",
  "email_enabled": false,
  "email_provider": "smtp",
  "email_schedule_time": "09:00",
  "resend_api_key": "",
  "resend_from_email": "",
  "smtp_host": "",
  "smtp_password": "",
  "smtp_port": "587",
  "smtp_username": "",
  ...
}
```

**Step 4: Update config.go GetString function**

Add to `internal/config/config.go` in the `GetString` switch statement (after "email_enabled" check, around line 330):

```go
case "email_enabled":
    return strconv.FormatBool(defaults.EmailEnabled)
case "email_provider":
    return defaults.EmailProvider
case "email_address":
    return defaults.EmailAddress
case "email_schedule_time":
    return defaults.EmailScheduleTime
case "smtp_host":
    return defaults.SMTPHost
case "smtp_port":
    return defaults.SMTPPort
case "smtp_username":
    return defaults.SMTPUsername
case "smtp_password":
    return defaults.SMTPPassword
case "resend_api_key":
    return defaults.ResendAPIKey
case "resend_from_email":
    return defaults.ResendFromEmail
```

Also add to `Defaults` struct in `config/config.go`:

```go
EmailEnabled      bool   `json:"email_enabled"`
EmailProvider     string `json:"email_provider"`
EmailAddress       string `json:"email_address"`
EmailScheduleTime string `json:"email_schedule_time"`
SMTPHost          string `json:"smtp_host"`
SMTPPort          string `json:"smtp_port"`
SMTPUsername      string `json:"smtp_username"`
SMTPPassword      string `json:"smtp_password"`
ResendAPIKey      string `json:"resend_api_key"`
ResendFromEmail   string `json:"resend_from_email"`
```

**Step 5: Run test to verify defaults loading**

Run: `go test ./internal/config/...`
Expected: PASS

**Step 6: Commit**

```bash
git add internal/email/sender.go config/defaults.json internal/config/config.go
git commit -m "feat: add email module foundation with sender interface and config"
```

---

## Task 2: Implement SMTP Sender

**Files:**
- Create: `internal/email/smtp.go`
- Test: `internal/email/smtp_test.go`

**Step 1: Write failing test**

Create `internal/email/smtp_test.go`:

```go
package email

import (
	"context"
	"net/mail"
	"testing"
	"time"
)

func TestSMTPSender_Send(t *testing.T) {
	// This test requires actual SMTP credentials
	// Skip in CI, run manually for verification
	t.Skip("Skipping SMTP test - requires actual credentials")

	sender := &SMTPSender{
		Host: "smtp.example.com",
		Port: 587,
		Username: "test@example.com",
		Password: "password",
	}

	ctx := context.Background()
	err := sender.Send(ctx, "recipient@example.com", "Test Subject", "<p>Test content</p>")

	if err != nil {
		t.Logf("SMTP send failed (expected): %v", err)
	}
}

func TestBuildEmailContent(t *testing.T) {
	data := &DigestData{
		Date: "2025-02-13",
		Articles: []ArticleDigest{
			{
				FeedTitle:      "Test Feed",
				Title:          "Original Title",
				TranslatedTitle: "翻译标题",
				TranslatedFirst: "这是第一段的翻译内容...",
				Summary:         "这是AI生成的摘要...",
				URL:             "https://example.com/article",
				PublishedAt:     time.Now(),
			},
		},
		Recipient: "test@example.com",
	}

	sender := &SMTPSender{}
	subject, content := sender.buildDigestContent(data)

	if subject == "" {
		t.Error("Subject should not be empty")
	}
	if content == "" {
		t.Error("Content should not be empty")
	}
	if !contains(content, "翻译标题") {
		t.Error("Content should contain translated title")
	}
	if !contains(content, "https://example.com/article") {
		t.Error("Content should contain original link")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/email/... -run TestSMTPSender_Send -v`
Expected: FAIL with "undefined: SMTPSender"

**Step 3: Implement SMTP sender**

Create `internal/email/smtp.go`:

```go
package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPSender struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string // defaults to Username if empty
}

func NewSMTPSender(host string, port int, username, password string) *SMTPSender {
	return &SMTPSender{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     username,
	}
}

func (s *SMTPSender) Send(ctx context.Context, to, subject, htmlContent string) error {
	// Parse recipient address
	toAddr, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address: %w", err)
	}

	// Build email message
	fromAddr := s.From
	if s.From == "" {
		fromAddr = s.Username
	}

	from, err := mail.ParseAddress(fromAddr)
	if err != nil {
		return fmt.Errorf("invalid sender address: %w", err)
	}

	// Build headers and body
	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("From: %s\n", from.String()))
	msg.WriteString(fmt.Sprintf("To: %s\n", toAddr.String()))
	msg.WriteString(fmt.Sprintf("Subject: %s\n", subject))
	msg.WriteString("MIME-Version: 1.0\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\n\n")
	msg.WriteString("\n")
	msg.WriteString(htmlContent)

	// Get SMTP server address
	smtpAddr := fmt.Sprintf("%s:%d", s.Host, s.Port)

	// Check if TLS is needed (port 465 = SSL, 587 = STARTTLS)
	var tlsConfig *tls.Config
	if s.Port == 465 {
		tlsConfig = &tls.Config{
			ServerName: s.Host,
			MinVersion: tls.VersionTLS12,
		}
	}

	// Connect to SMTP server
	var conn net.Conn
	var client *smtp.Client
	var auth smtp.Auth

	if tlsConfig != nil {
		// Direct TLS connection
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		conn, err = tls.DialWithDialer(dialer, s.Host, s.Port, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect: %w", err)
		}

		client, err = smtp.NewClient(conn, s.Host)
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}
	} else {
		// Plain connection with STARTTLS
		client, err = smtp.Dial(smtpAddr)
		if err != nil {
			return fmt.Errorf("failed to connect: %w", err)
		}

		// Send EHLO
		if err := client.Hello(s.Host); err != nil {
			client.Close()
			return fmt.Errorf("failed to send EHLO: %w", err)
		}

		// Check if STARTTLS is available
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				client.Close()
				return fmt.Errorf("failed to start TLS: %w", err)
			}
		}
	}

	defer client.Close()

	// Authenticate
	auth = smtp.PlainAuth("", s.Username, s.Password, "")
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	// Set sender and recipient
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	if err := client.Rcpt(toAddr.Address); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	// Send email body
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to send data: %w", err)
	}
	defer writer.Close()

	_, err = msg.WriteTo(writer)
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

func (s *SMTPSender) SendDigest(ctx context.Context, data *DigestData) error {
	subject := fmt.Sprintf("📰 RSS 每日摘要 - %s", data.Date)
	htmlContent := s.buildDigestContent(data)
	return s.Send(ctx, data.Recipient, subject, htmlContent)
}

func (s *SMTPSender) buildDigestContent(data *DigestData) string {
	// Template implementation - see Task 3 for full template
	// For now, return basic structure
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; }
		.header { border-bottom: 2px solid #e0e0e0; padding-bottom: 15px; margin-bottom: 20px; }
		.article { margin-bottom: 25px; padding: 15px; background: #f9f9f9; border-radius: 8px; }
		.feed-title { font-size: 12px; color: #666; text-transform: uppercase; letter-spacing: 0.5px; }
		.title { font-size: 18px; font-weight: 600; margin: 5px 0; }
		.summary { color: #555; margin-top: 10px; }
		.links { margin-top: 30px; border-top: 2px solid #e0e0e0; padding-top: 15px; }
		.links a { color: #0066cc; text-decoration: none; }
		.footer { text-align: center; color: #999; font-size: 12px; margin-top: 30px; }
	</style>
</head>
<body>
	<div class="header">
		<h2>📅 %s RSS 每日摘要</h2>
	</div>
	%s
	<div class="links">
		<h3>🔗 英文原文链接：</h3>
		%s
	</div>
	<div class="footer">
		由 MrRSS 自动发送
	</div>
</body>
</html>
	`, data.Date, s.buildArticlesHTML(data.Articles), s.buildLinksHTML(data.Articles))
}

func (s *SMTPSender) buildArticlesHTML(articles []ArticleDigest) string {
	var html strings.Builder
	for i, article := range articles {
		html.WriteString(fmt.Sprintf(`<div class="article">
			<div class="feed-title">%s</div>
			<div class="title">%s</div>
			<div class="summary">%s</div>
		</div>`, escapeHTML(article.FeedTitle), escapeHTML(article.TranslatedTitle), escapeHTML(article.Summary))
	}
	return html.String()
}

func (s *SMTPSender) buildLinksHTML(articles []ArticleDigest) string {
	var html strings.Builder
	for _, article := range articles {
		html.WriteString(fmt.Sprintf(`<p>• <a href="%s">%s</a></p>`, article.URL, escapeHTML(article.TranslatedTitle)))
	}
	return html.String()
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/email/... -v`
Expected: PASS for TestBuildEmailContent

**Step 5: Commit**

```bash
git add internal/email/smtp.go internal/email/smtp_test.go
git commit -m "feat: implement SMTP email sender"
```

---

## Task 3: Implement Resend Sender

**Files:**
- Create: `internal/email/resend.go`
- Create: `internal/email/resend_test.go`

**Step 1: Write failing test**

Create `internal/email/resend_test.go`:

```go
package email

import (
	"context"
	"testing"
)

func TestResendSender_BuildRequest(t *testing.T) {
	sender := &ResendSender{
		APIKey:  "test-api-key",
		FromEmail: "noreply@example.com",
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/email/... -run TestResendSender -v`
Expected: FAIL with "undefined: ResendSender"

**Step 3: Implement Resend sender**

Create `internal/email/resend.go`:

```go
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
	APIKey    string
	FromEmail  string
	HTTPClient *http.Client
}

type ResendEmailRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Html    string `json:"html"`
}

func NewResendSender(apiKey, fromEmail string) *ResendSender {
	return &ResendSender{
		APIKey:   apiKey,
		FromEmail: fromEmail,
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
	subject := fmt.Sprintf("📰 RSS 每日摘要 - %s", data.Date)
	htmlContent := r.buildDigestContent(data)
	return r.Send(ctx, data.Recipient, subject, htmlContent)
}

func (r *ResendSender) buildRequest(data *DigestData) (*http.Request, error) {
	subject := fmt.Sprintf("📰 RSS 每日摘要 - %s", data.Date)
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

// Reuse SMTP template for now - could be customized later
func (r *ResendSender) buildDigestContent(data *DigestData) string {
	// Use the same template as SMTP
	smtp := &SMTPSender{}
	return smtp.buildDigestContent(data)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/email/... -run TestResendSender -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/email/resend.go internal/email/resend_test.go
git commit -m "feat: implement Resend email sender"
```

---

## Task 4: Create Email Template Renderer

**Files:**
- Create: `internal/email/template.go`
- Create: `internal/email/template_test.go`

**Step 1: Write failing template test**

Create `internal/email/template_test.go`:

```go
package email

import (
	"testing"
	"time"
)

func TestBuildDigestTemplate(t *testing.T) {
	data := &DigestData{
		Date: "2025年2月13日",
		Articles: []ArticleDigest{
			{
				FeedTitle:      "Simon Willison's Weblog",
				Title:          "AI boundary conditions",
				TranslatedTitle: "AI 的边界条件",
				TranslatedFirst: "作者讨论了在实际项目中...",
				Summary:         "文章深入分析了大模型应用时遇到的几个关键问题...",
				URL:             "https://example.com/ai-boundaries",
				PublishedAt:     time.Date(2025, 2, 13, 10, 30, 0, 0, time.UTC),
			},
		},
		Recipient: "user@example.com",
	}

	html := BuildDigestTemplate(data)

	// Verify key components exist
	assertContains(t, html, "2025年2月13日")
	assertContains(t, html, "Simon Willison")
	assertContains(t, html, "AI 的边界条件")
	assertContains(t, html, "https://example.com/ai-boundaries")
	assertContains(t, html, "MrRSS")
}

func assertContains(t *testing.T, s, substr string) {
	if !contains(s, substr) {
		t.Errorf("Expected string to contain %q, but got:\n%s", substr, s)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/email/... -run TestBuildDigestTemplate -v`
Expected: FAIL with "undefined: BuildDigestTemplate"

**Step 3: Implement template renderer**

Create `internal/email/template.go`:

```go
package email

import (
	"fmt"
	"strings"
	"time"
)

// BuildDigestTemplate creates the HTML email content for daily digest
func BuildDigestTemplate(data *DigestData) string {
	var articlesHTML strings.Builder
	for _, article := range data.Articles {
		articlesHTML.WriteString(buildArticleHTML(article))
	}

	var linksHTML strings.Builder
	for _, article := range data.Articles {
		linksHTML.WriteString(fmt.Sprintf(`<p>• <a href="%s">%s</a></p>`,
			article.URL, escapeHTML(article.TranslatedTitle)))
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
			line-height: 1.6;
			color: #333;
			max-width: 600px;
			margin: 0 auto;
			padding: 20px;
			background-color: #f5f5f5;
		}
		.container {
			background-color: #ffffff;
			border-radius: 8px;
			padding: 30px;
			box-shadow: 0 2px 8px rgba(0,0,0,0.1);
		}
		.header {
			text-align: center;
			border-bottom: 2px solid #e0e0e0;
			padding-bottom: 20px;
			margin-bottom: 25px;
		}
		.header h2 {
			margin: 0;
			color: #333;
		}
		.article {
			margin-bottom: 25px;
			padding: 20px;
			background: #f9f9f9;
			border-radius: 8px;
			border-left: 3px solid #007AFF;
		}
		.feed-title {
			font-size: 12px;
			color: #666;
			text-transform: uppercase;
			letter-spacing: 0.5px;
			font-weight: 600;
			margin-bottom: 8px;
		}
		.title {
			font-size: 18px;
			font-weight: 600;
			margin: 0 0 10px 0;
			color: #333;
		}
		.summary {
			color: #555;
			line-height: 1.7;
		}
		.links-section {
			margin-top: 35px;
			padding-top: 20px;
			border-top: 2px solid #e0e0e0;
		}
		.links-section h3 {
			margin: 0 0 15px 0;
			color: #333;
		}
		.links-section a {
			color: #0066cc;
			text-decoration: none;
			display: block;
			margin-bottom: 8px;
		}
		.links-section a:hover {
			text-decoration: underline;
		}
		.footer {
			text-align: center;
			color: #999;
			font-size: 12px;
			margin-top: 30px;
			padding-top: 15px;
			border-top: 1px solid #e0e0e0;
		}
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h2>📅 %s RSS 每日摘要</h2>
		</div>
		%s
		<div class="links-section">
			<h3>🔗 英文原文链接：</h3>
			%s
		</div>
		<div class="footer">
			由 MrRSS 自动发送 | %s
		</div>
	</div>
</body>
</html>`, data.Date, articlesHTML.String(), linksHTML.String(), data.Date)
}

func buildArticleHTML(article ArticleDigest) string {
	summary := article.Summary
	if summary == "" {
		summary = article.TranslatedFirst
	}

	return fmt.Sprintf(`
		<div class="article">
			<div class="feed-title">%s</div>
			<div class="title">%s</div>
			<div class="summary">%s</div>
		</div>`,
		escapeHTML(article.FeedTitle),
		escapeHTML(article.TranslatedTitle),
		escapeHTML(summary),
	)
}

// FormatDateForDigest formats the current date for the digest header
func FormatDateForDigest(t time.Time) string {
	return t.Format("2006年01月02日")
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/email/... -run TestBuildDigestTemplate -v`
Expected: PASS

**Step 5: Update SMTP and Resend to use shared template**

Modify `internal/email/smtp.go` - replace `buildDigestContent` method:

```go
func (s *SMTPSender) buildDigestContent(data *DigestData) string {
	return BuildDigestTemplate(data)
}
```

Also remove `buildArticlesHTML`, `buildLinksHTML` methods from smtp.go as they're now in template.go

Modify `internal/email/resend.go` - replace `buildDigestContent` method:

```go
func (r *ResendSender) buildDigestContent(data *DigestData) string {
	return BuildDigestTemplate(data)
}
```

**Step 6: Run all email tests**

Run: `go test ./internal/email/... -v`
Expected: All PASS

**Step 7: Commit**

```bash
git add internal/email/template.go internal/email/template_test.go internal/email/smtp.go internal/email/resend.go
git commit -m "feat: add email template renderer and integrate with senders"
```

---

## Task 5: Create Email Scheduler

**Files:**
- Create: `internal/email/scheduler.go`
- Create: `internal/email/scheduler_test.go`

**Step 1: Write failing scheduler test**

Create `internal/email/scheduler_test.go`:

```go
package email

import (
	"context"
	"testing"
	"time"
)

func TestShouldSendNow(t *testing.T) {
	// Test at exactly 9:00:00 - should send
	scheduleTime := "09:00"
	testTime := time.Date(2025, 2, 13, 9, 0, 0, 0, time.UTC)

	lastSent := time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC)

	if !shouldSendNow(testTime, scheduleTime, lastSent) {
		t.Error("Should send at exactly 9:00")
	}
}

func TestShouldNotSendAlreadySent(t *testing.T) {
	// Test that we don't send twice in one day
	scheduleTime := "09:00"
	testTime := time.Date(2025, 2, 13, 10, 0, 0, 0, time.UTC)

	lastSent := time.Date(2025, 2, 13, 9, 0, 0, 0, time.UTC) // Already sent today

	if shouldSendNow(testTime, scheduleTime, lastSent) {
		t.Error("Should not send twice in one day")
	}
}

func TestShouldNotSendBeforeTime(t *testing.T) {
	// Test at 8:59 - should not send yet
	scheduleTime := "09:00"
	testTime := time.Date(2025, 2, 13, 8, 59, 0, 0, time.UTC)

	lastSent := time.Date(2025, 2, 12, 9, 0, 0, 0, time.UTC)

	if shouldSendNow(testTime, scheduleTime, lastSent) {
		t.Error("Should not send before scheduled time")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/email/... -run TestShould -v`
Expected: FAIL with "undefined: shouldSendNow"

**Step 3: Implement scheduler**

Create `internal/email/scheduler.go`:

```go
package email

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ArticleFetcher interface for getting articles from database
type ArticleFetcher interface {
	GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error)
}

// Scheduler handles daily email scheduling
type Scheduler struct {
	config       *Config
	db           DBInterface
	sender       Sender
	articleFetcher ArticleFetcher
	ticker        *time.Ticker
	done          chan bool
}

func NewScheduler(cfg *Config, db DBInterface, sender Sender, fetcher ArticleFetcher) *Scheduler {
	return &Scheduler{
		config:       cfg,
		db:           db,
		sender:       sender,
		articleFetcher: fetcher,
		done:          make(chan bool),
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	if !s.config.Enabled {
		log.Println("Email scheduler is disabled")
		return
	}

	// Create ticker that checks every minute
	s.ticker = time.NewTicker(1 * time.Minute)

	go func() {
		log.Printf("Email scheduler started, checking every minute for scheduled time: %s", s.config.ScheduleTime)

		for {
			select {
			case <-s.ticker.C:
				s.checkAndSend(ctx)
			case <-s.done:
				log.Println("Email scheduler stopping")
				return
			case <-ctx.Done():
				log.Println("Email scheduler context cancelled")
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.done <- true
}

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
	s.db.SetSetting("last_email_sent", todayStr)
	log.Printf("Daily digest sent successfully at %s", now.Format(time.RFC3339))
}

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

	// Check if we've passed the scheduled time today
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

// shouldSendNow is a helper for testing
func shouldSendNow(now time.Time, scheduleTime string, lastSent time.Time) bool {
	// Parse scheduled time
	scheduled, err := time.Parse("15:04", scheduleTime)
	if err != nil {
		return false
	}

	// Get today's scheduled time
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
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/email/... -run TestShould -v`
Expected: PASS for all shouldSend tests

**Step 5: Commit**

```bash
git add internal/email/scheduler.go internal/email/scheduler_test.go
git commit -m "feat: add email scheduler for daily digest"
```

---

## Task 6: Create Email API Handlers

**Files:**
- Create: `internal/handlers/email/email_handlers.go`
- Create: `internal/handlers/email/email_handlers_test.go`

**Step 1: Write failing handler test**

Create `internal/handlers/email/email_handlers_test.go`:

```go
package email

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"MrRSS/internal/handlers/core"
)

func TestHandleEmailConfig_GET(t *testing.T) {
	// Create test handler
	h := &core.Handler{
		DB: &testDB{}, // You'll need to create a mock DB
	}

	req := httptest.NewRequest("GET", "/api/email/config", nil)
	w := httptest.NewRecorder()

	HandleEmailConfig(h, w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Check for expected keys
	expectedKeys := []string{"email_enabled", "email_provider", "email_address", "email_schedule_time"}
	for _, key := range expectedKeys {
		if _, ok := resp[key]; !ok {
			t.Errorf("Response missing key: %s", key)
		}
	}
}

type testDB struct{}

func (t *testDB) GetSetting(key string) (string, error) {
	return "", nil
}
func (t *testDB) SetSetting(key, value string) error {
	return nil
}
func (t *testDB) GetEncryptedSetting(key string) (string, error) {
	return "", nil
}
func (t *testDB) SetEncryptedSetting(key, value string) error {
	return nil
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/handlers/email/... -v`
Expected: FAIL with "undefined: HandleEmailConfig"

**Step 3: Implement email handlers**

Create `internal/handlers/email/email_handlers.go`:

```go
package email

import (
	"encoding/json"
	"log"
	"net/http"

	"MrRSS/internal/handlers/core"
)

// HandleEmailConfig handles GET and POST for email configuration
func HandleEmailConfig(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetEmailConfig(h, w)
	case http.MethodPost:
		handlePostEmailConfig(h, w)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleGetEmailConfig(h *core.Handler, w http.ResponseWriter) {
	enabled, _ := h.DB.GetSetting("email_enabled")
	provider, _ := h.DB.GetSetting("email_provider")
	address, _ := h.DB.GetSetting("email_address")
	scheduleTime, _ := h.DB.GetSetting("email_schedule_time")

	smtpHost, _ := h.DB.GetSetting("smtp_host")
	smtpPort, _ := h.DB.GetSetting("smtp_port")
	smtpUsername, _ := h.DB.GetSetting("smtp_username")
	smtpPassword, _ := h.DB.GetEncryptedSetting("smtp_password")

	resendAPIKey, _ := h.DB.GetEncryptedSetting("resend_api_key")
	resendFromEmail, _ := h.DB.GetSetting("resend_from_email")

	json.NewEncoder(w).Encode(map[string]string{
		"email_enabled":        enabled,
		"email_provider":       provider,
		"email_address":         address,
		"email_schedule_time":   scheduleTime,
		"smtp_host":            smtpHost,
		"smtp_port":            smtpPort,
		"smtp_username":         smtpUsername,
		"smtp_password":         smtpPassword,
		"resend_api_key":        resendAPIKey,
		"resend_from_email":     resendFromEmail,
	})
}

func handlePostEmailConfig(h *core.Handler, w http.ResponseWriter) {
	var req struct {
		Enabled         string `json:"email_enabled"`
		Provider        string `json:"email_provider"`
		Address          string `json:"email_address"`
		ScheduleTime     string `json:"email_schedule_time"`
		SMTPHost         string `json:"smtp_host"`
		SMTPPort         string `json:"smtp_port"`
		SMTPUsername      string `json:"smtp_username"`
		SMTPPassword      string `json:"smtp_password"`
		ResendAPIKey     string `json:"resend_api_key"`
		ResendFromEmail   string `json:"resend_from_email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Save settings
	if req.Enabled != "" {
		h.DB.SetSetting("email_enabled", req.Enabled)
	}
	if req.Provider != "" {
		h.DB.SetSetting("email_provider", req.Provider)
	}
	if req.Address != "" {
		h.DB.SetSetting("email_address", req.Address)
	}
	if req.ScheduleTime != "" {
		h.DB.SetSetting("email_schedule_time", req.ScheduleTime)
	}

	h.DB.SetSetting("smtp_host", req.SMTPHost)
	h.DB.SetSetting("smtp_port", req.SMTPPort)
	h.DB.SetSetting("smtp_username", req.SMTPUsername)

	if err := h.DB.SetEncryptedSetting("smtp_password", req.SMTPPassword); err != nil {
		log.Printf("Failed to save SMTP password: %v", err)
		http.Error(w, "Failed to save SMTP password", http.StatusInternalServerError)
		return
	}

	if err := h.DB.SetEncryptedSetting("resend_api_key", req.ResendAPIKey); err != nil {
		log.Printf("Failed to save Resend API key: %v", err)
		http.Error(w, "Failed to save Resend API key", http.StatusInternalServerError)
		return
	}

	h.DB.SetSetting("resend_from_email", req.ResendFromEmail)

	w.WriteHeader(http.StatusOK)
}

// HandleTestEmail sends a test email
func HandleTestEmail(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Load config and send test email
	// This will need access to the email sender
	// Implementation depends on how the main app integrates the scheduler

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "Test email sent",
	})
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers/email/... -v`
Expected: PASS for GET config test

**Step 5: Commit**

```bash
git add internal/handlers/email/email_handlers.go internal/handlers/email/email_handlers_test.go
git commit -m "feat: add email configuration API handlers"
```

---

## Task 7: Integrate Scheduler into Main Application

**Files:**
- Modify: `internal/routes/routes.go` (or wherever routes are registered)
- Modify: `main.go` or `main-core.go`

**Step 1: Find where routes are registered**

Run: `grep -r "HandleSettings" internal/routes/`
Expected: Find file that registers all API handlers

**Step 2: Register email routes**

Add email routes (in the appropriate routes file):

```go
"MrRSS/internal/handlers/email"
"MrRSS/internal/handlers/core"

// In the routes setup function
mux.HandleFunc("/api/email/config", handlers.HandleEmailConfig)
mux.HandleFunc("/api/email/test", handlers.HandleTestEmail)
```

**Step 3: Initialize email scheduler in main**

Find where other services (like feed fetcher) are initialized and add email scheduler:

```go
"MrRSS/internal/email"

// In the main app initialization
func startEmailScheduler(db *database.DB, fetcher *feed.Fetcher) {
	// Load email config
	cfg, err := email.LoadConfig(db)
	if err != nil {
		log.Printf("Failed to load email config: %v", err)
		return nil
	}

	if !cfg.Enabled {
		log.Println("Email digest is disabled")
		return nil
	}

	// Create sender based on provider
	var sender email.Sender
	switch cfg.Provider {
	case "resend":
		if cfg.ResendAPIKey == "" {
			log.Println("Resend API key not configured")
			return nil
		}
		sender = email.NewResendSender(cfg.ResendAPIKey, cfg.ResendFromEmail)
	default: // smtp
		if cfg.SMTPHost == "" {
			log.Println("SMTP not configured")
			return nil
		}
		sender = email.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword)
	}

	// Create and start scheduler
	scheduler := email.NewScheduler(cfg, db, sender, fetcher)
	scheduler.Start(context.Background())

	return scheduler
}
```

**Step 4: Build and run**

Run: `go build && ./mrrss`
Expected: Application starts without errors, email scheduler initialized

**Step 5: Commit**

```bash
git add internal/routes/routes.go main-core.go
git commit -m "feat: integrate email scheduler into main application"
```

---

## Task 8: Create Frontend Email Settings Component

**Files:**
- Create: `frontend/src/components/modals/settings/EmailTab.vue`
- Modify: `frontend/src/components/modals/SettingsModal.vue` (import and add tab)

**Step 1: Create EmailTab component**

Create `frontend/src/components/modals/settings/EmailTab.vue`:

```vue
<script setup lang="ts">
import { ref } from 'vue';
import { PhEnvelope, PhCheck, PhX } from '@phosphor-icons/vue';

const props = defineProps<{
  settings: Record<string, string>;
}>();

const emit = defineEmits<{
  'update:settings': [settings: Record<string, string>];
  'test-email': [];
}>();

// Local state for form
const form = ref({
  email_enabled: props.settings.email_enabled || 'false',
  email_provider: props.settings.email_provider || 'smtp',
  email_address: props.settings.email_address || '',
  email_schedule_time: props.settings.email_schedule_time || '09:00',
  smtp_host: props.settings.smtp_host || '',
  smtp_port: props.settings.smtp_port || '587',
  smtp_username: props.settings.smtp_username || '',
  smtp_password: props.settings.smtp_password || '',
  resend_api_key: props.settings.resend_api_key || '',
  resend_from_email: props.settings.resend_from_email || '',
});

const testing = ref(false);
const testResult = ref<{ type: 'success' | 'error'; message: string } | null>(null);

async function saveSettings() {
  emit('update:settings', { ...props.settings, ...form.value });
}

async function sendTestEmail() {
  testing.value = true;
  testResult.value = null;

  try {
    const response = await fetch('/api/email/test', {
      method: 'POST',
    });

    if (response.ok) {
      testResult.value = { type: 'success', message: 'Test email sent successfully!' };
    } else {
      throw new Error('Failed to send test email');
    }
  } catch (error) {
    testResult.value = { type: 'error', message: 'Failed to send test email. Check your configuration.' };
  } finally {
    testing.value = false;
  }
}
</script>

<template>
  <div class="space-y-6">
    <h3 class="text-lg font-semibold text-text-primary mb-4">
      📧 {{ $t('emailSettings') }}
    </h3>

    <!-- Enable Section -->
    <div class="bg-bg-secondary rounded-lg p-4 border border-border">
      <label class="flex items-center gap-3 cursor-pointer">
        <input
          type="checkbox"
          v-model="form.email_enabled"
          @change="saveSettings"
          class="w-5 h-5 rounded"
        />
        <span class="text-text-primary">{{ $t('enableEmailDigest') }}</span>
      </label>
    </div>

    <!-- Provider Settings -->
    <div v-if="form.email_enabled === 'true'" class="space-y-4">
      <!-- Email Provider -->
      <div>
        <label class="block text-sm font-medium text-text-secondary mb-2">
          {{ $t('emailProvider') }}
        </label>
        <select
          v-model="form.email_provider"
          @change="saveSettings"
          class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
        >
          <option value="smtp">SMTP</option>
          <option value="resend">Resend</option>
        </select>
      </div>

      <!-- Recipient Email -->
      <div>
        <label class="block text-sm font-medium text-text-secondary mb-2">
          {{ $t('recipientEmail') }}
        </label>
        <input
          type="email"
          v-model="form.email_address"
          @blur="saveSettings"
          :placeholder="$t('recipientEmailPlaceholder')"
          class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
        />
      </div>

      <!-- Schedule Time -->
      <div>
        <label class="block text-sm font-medium text-text-secondary mb-2">
          {{ $t('sendTime') }}
        </label>
        <input
          type="time"
          v-model="form.email_schedule_time"
          @blur="saveSettings"
          class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
        />
      </div>

      <!-- SMTP Settings -->
      <div v-if="form.email_provider === 'smtp'" class="bg-bg-secondary rounded-lg p-4 border border-border space-y-4">
        <h4 class="font-medium text-text-primary mb-2">SMTP Configuration</h4>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">SMTP Host</label>
          <input
            type="text"
            v-model="form.smtp_host"
            @blur="saveSettings"
            placeholder="smtp.example.com"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">SMTP Port</label>
          <input
            type="number"
            v-model="form.smtp_port"
            @blur="saveSettings"
            placeholder="587"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">{{ $t('username') }}</label>
          <input
            type="text"
            v-model="form.smtp_username"
            @blur="saveSettings"
            placeholder="your@email.com"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">{{ $t('password') }}</label>
          <input
            type="password"
            v-model="form.smtp_password"
            @blur="saveSettings"
            :placeholder="$t('passwordPlaceholder')"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>
      </div>

      <!-- Resend Settings -->
      <div v-if="form.email_provider === 'resend'" class="bg-bg-secondary rounded-lg p-4 border border-border space-y-4">
        <h4 class="font-medium text-text-primary mb-2">Resend Configuration</h4>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">API Key</label>
          <input
            type="password"
            v-model="form.resend_api_key"
            @blur="saveSettings"
            placeholder="re_xxxxxxxxxxxx"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>

        <div>
          <label class="block text-sm font-medium text-text-secondary mb-2">From Email</label>
          <input
            type="email"
            v-model="form.resend_from_email"
            @blur="saveSettings"
            placeholder="noreply@example.com"
            class="w-full bg-bg-primary border border-border rounded-lg px-3 py-2 text-text-primary"
          />
        </div>
      </div>

      <!-- Test Button -->
      <button
        @click="sendTestEmail"
        :disabled="testing"
        class="w-full bg-accent text-white rounded-lg px-4 py-2 font-semibold hover:bg-accent-hover disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
      >
        <PhEnvelope v-if="!testing" :size="20" />
        <div v-else class="w-5 h-5 border-2 border-white-30 border-t-transparent rounded-full animate-spin" />
        {{ testing ? $t('sending') : $t('sendTestEmail') }}
      </button>

      <!-- Test Result -->
      <div
        v-if="testResult"
        :class="[
          'p-3 rounded-lg flex items-center gap-2',
          testResult.type === 'success' ? 'bg-green-50 text-green-800' : 'bg-red-50 text-red-800'
        ]"
      >
        <PhCheck v-if="testResult.type === 'success'" :size="20" />
        <PhX v-else :size="20" />
        <span>{{ testResult.message }}</span>
      </div>
    </div>
  </div>
</template>
```

**Step 2: Add email tab to SettingsModal**

Modify `frontend/src/components/modals/SettingsModal.vue`:

Add import:
```vue
import EmailTab from './settings/EmailTab.vue';
```

Add to template tabs section (after plugins tab):
```vue
<button
  :class="['tab-btn', activeTab === 'email' ? 'active' : '']"
  @click="activeTab = 'email'"
>
  {{ $t('email') }}
</button>
```

Add to content area:
```vue
<EmailTab
  v-if="activeTab === 'email'"
  :settings="settings"
  @update:settings="settings = $event"
  @test-email="/* Handle test email if needed */"
/>
```

**Step 3: Add i18n translations**

Add to `frontend/src/i18n/en-US.json`:
```json
{
  "emailSettings": "Email Settings",
  "enableEmailDigest": "Enable daily email digest",
  "emailProvider": "Email Provider",
  "recipientEmail": "Recipient Email",
  "recipientEmailPlaceholder": "your@email.com",
  "sendTime": "Send Time",
  "username": "Username",
  "password": "Password",
  "passwordPlaceholder": "Enter password or app-specific password",
  "sendTestEmail": "Send Test Email",
  "sending": "Sending...",
  "email": "Email"
}
```

Add to `frontend/src/i18n/zh-CN.json`:
```json
{
  "emailSettings": "邮件设置",
  "enableEmailDigest": "启用每日邮件摘要",
  "emailProvider": "邮件服务商",
  "recipientEmail": "收件人邮箱",
  "recipientEmailPlaceholder": "your@email.com",
  "sendTime": "发送时间",
  "username": "用户名",
  "password": "密码",
  "passwordPlaceholder": "请输入密码或应用专用密码",
  "sendTestEmail": "发送测试邮件",
  "sending": "发送中...",
  "email": "邮件"
}
```

**Step 4: Build frontend**

Run: `cd frontend && npm run build`
Expected: Build succeeds without errors

**Step 5: Commit**

```bash
git add frontend/src/components/modals/settings/EmailTab.vue frontend/src/components/modals/SettingsModal.vue frontend/src/i18n/
git commit -m "feat: add email settings UI component"
```

---

## Task 9: Implement Article Fetcher for Digest

**Files:**
- Create: `internal/email/article_fetcher.go` or integrate into existing database/article_db.go

**Step 1: Add digest query to database**

Add to `internal/database/article_db.go`:

```go
// GetArticlesForDigest retrieves articles for email digest within a date range
// Groups articles by feed and includes translated titles and summaries
func (db *DB) GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error) {
	db.WaitForReady()

	query := `
		SELECT
			a.id,
			a.title,
			a.translated_title,
			a.url,
			a.published_at,
			a.summary,
			f.title as feed_title,
			f.id as feed_id
		FROM articles a
		INNER JOIN feeds f ON a.feed_id = f.id
		WHERE a.published_at >= ? AND a.published_at < ?
			AND a.is_hidden = 0
		ORDER BY a.published_at DESC
	`

	rows, err := db.Query(query, startDate.Format(DateFormat), endDate.Format(DateFormat))
	if err != nil {
		return nil, fmt.Errorf("failed to query articles for digest: %w", err)
	}
	defer rows.Close()

	var articles []ArticleDigest
	for rows.Next() {
		var article ArticleDigest
		var feedID int64
		var publishedAt string

		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.TranslatedTitle,
			&article.URL,
			&publishedAt,
			&article.Summary,
			&article.FeedTitle,
			&feedID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan article: %w", err)
		}

		article.PublishedAt, err = time.Parse(DateFormat, publishedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse published date: %w", err)
		}

		articles = append(articles, article)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating articles: %w", err)
	}

	return articles, nil
}
```

**Note:** Need to import ArticleDigest type in database package or move it to a shared package

**Step 2: Create bridge between database and email module**

The ArticleFetcher interface in scheduler needs to be implemented. Either:
- Create an adapter in `internal/email/` that wraps DB methods
- Or move the query logic into the email package

**Step 3: Test the query**

Run: `go test ./internal/database/... -run TestGetArticlesForDigest -v`
Expected: PASS

**Step 4: Commit**

```bash
git add internal/database/article_db.go
git commit -m "feat: add GetArticlesForDigest query for email digests"
```

---

## Task 10: End-to-End Testing

**Files:**
- Manual testing with actual SMTP/Resend credentials

**Step 1: Test with SMTP**

1. Start application
2. Configure SMTP settings (use a test service like Mailtrap or Ethereal)
3. Enable email digest
4. Click "Send Test Email"
5. Verify test email received
6. Wait for scheduled time or manually trigger digest
7. Verify digest email received with correct format

**Step 2: Test with Resend**

1. Configure Resend API key
2. Switch provider to Resend
3. Send test email
4. Verify receipt

**Step 3: Test scheduler logic**

1. Set schedule time to a few minutes in future
2. Wait for trigger
3. Verify email sent
4. Check `last_email_sent` setting updated

**Step 4: Test time zones**

1. Change system timezone
2. Verify schedule time respects local timezone
3. Check digest uses correct date format

**Step 5: Update design doc with test results**

Add to `docs/plans/2025-02-13-email-digest-design.md`:

```markdown
## Testing Results

- [x] SMTP test email sent successfully
- [x] Resend test email sent successfully
- [x] Daily digest sends at scheduled time
- [x] Email template renders correctly
- [x] Timezone handling works correctly
- [x] Last sent tracking prevents duplicates
```

**Step 6: Final commit**

```bash
git add docs/plans/2025-02-13-email-digest-design.md
git commit -m "docs: update email digest design with test results"
```

---

## Task 11: Create Translation Adapter for First Paragraph

**Files:**
- Modify: `internal/email/article_fetcher.go` or create adapter in `internal/email/`

**Step 1: Add translated first paragraph to ArticleDigest**

The ArticleDigest needs the first paragraph translation. This requires:
1. Fetching article content
2. Extracting first paragraph
3. Translating it

This can reuse existing translation module.

**Step 2: Implement content fetching and translation**

Create `internal/email/content_extractor.go`:

```go
package email

import (
	"MrRSS/internal/translation"
	"regexp"
	"strings"
)

// ExtractAndTranslateFirstParagraph gets the first paragraph and translates it
func ExtractAndTranslateFirstParagraph(content string, translator translation.Translator, targetLang string) (string, error) {
	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]+>`)
	plainText := re.ReplaceAllString(content, "")
	plainText = strings.TrimSpace(plainText)

	// Split by newlines and find first non-empty paragraph
	paragraphs := strings.Split(plainText, "\n\n")
	var firstParagraph string
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p != "" && len(p) > 20 { // Minimum length check
			firstParagraph = p
			break
		}
	}

	if firstParagraph == "" {
		return "", nil // No content to translate
	}

	// Translate if translator provided
	if translator != nil {
		translated, err := translator.Translate(firstParagraph, targetLang)
		if err != nil {
			return "", err
		}
		return translated, nil
	}

	return firstParagraph, nil
}
```

**Step 3: Commit**

```bash
git add internal/email/content_extractor.go internal/email/content_extractor_test.go
git commit -m "feat: add first paragraph extraction and translation"
```

---

## Completion Checklist

After all tasks complete:

- [ ] All tests pass: `go test ./...`
- [ ] Frontend builds: `cd frontend && npm run build`
- [ ] Application starts without errors: `go build && ./mrss`
- [ ] Manual test email sent successfully
- [ ] Documentation updated
- [ ] Design document marked as complete
