# Email Digest Feature Design

**Date:** 2025-02-13
**Status:** Approved
**Author:** Design discussion with user

## Overview

Add daily email digest functionality to MrRSS, sending translated article summaries every morning at 9 AM.

## Requirements

1. Send daily email at 9 AM with previous day's articles
2. Support both SMTP and Resend email providers
3. Email format: translated first paragraph + AI summary + original English link
4. User-configurable schedule and provider

## Architecture

```
internal/
├── email/              # New email module
│   ├── sender.go       # Sender interface and config
│   ├── smtp.go         # SMTP implementation
│   ├── resend.go       # Resend API implementation
│   ├── template.go     # Email template renderer
│   └── scheduler.go    # Daily scheduler
├── schedulers/         # New scheduler management (extensible)
│   └── daily_job.go   # Daily digest job
└── handlers/
    └── email/          # API handlers
        ├── config.go    # Config save/load
        └── test.go     # Test send
```

## Data Models

### Configuration Settings

| Key | Type | Description |
|-----|------|-------------|
| `email_enabled` | bool | Enable/disable email push |
| `email_provider` | string | "smtp" or "resend" |
| `email_address` | string | Recipient email |
| `email_schedule_time` | string | Send time, default "09:00" |
| `smtp_host` | string | SMTP server address |
| `smtp_port` | int | Port, default 587 |
| `smtp_username` | string | Sender email account |
| `smtp_password` | string | Password/auth token (encrypted) |
| `resend_api_key` | string | API key (encrypted) |
| `resend_from_email` | string | Sender email (verified in Resend) |
| `last_email_sent` | string | Track last sent date |

### Email Template Format

```
📅 2025年2月13日 RSS 每日摘要

━━━━━━━━━━━━━━━━━━━━━━━━

📌 Simon Willison
• AI 的边界：在实践中遇到的问题
   [摘要] 作者讨论了在实际项目中应用大模型时遇到的...

📌 Paul Graham
• 如何判断创业时机
   [摘要] 判断创业时机是否成熟，关键看三个信号...

━━━━━━━━━━━━━━━━━━━━━━━━

🔗 英文原文链接：
• [AI 的边界：在实践中遇到的问题](https://...)
• [如何判断创业时机](https://...)

---
由 MrRSS 自动发送
```

## Implementation Details

### 1. Email Module

**Sender Interface**
```go
type Sender interface {
    Send(ctx context.Context, to, subject, htmlContent string) error
    SendDigest(ctx context.Context, data *DigestData) error
}
```

**SMTP Implementation**
- Use `net/smtp` package
- Support TLS/STARTTLS
- Port 587 default

**Resend Implementation**
- Use HTTP client to call Resend API
- API endpoint: `https://api.resend.com/emails`

### 2. Template Renderer

- Parse HTML template with digest data
- Include: date, feed title, translated title, summary, original link
- Clean, minimal HTML design

### 3. Scheduler

**Timing Mechanism**
- Check every minute if current time >= schedule time
- Skip if already sent today (check `last_email_sent`)
- Run on application startup

**Article Selection**
- Get articles from previous day (00:00 to 23:59)
- Use existing `GetArticles` API
- Group by feed
- Use existing translation and summary modules

### 4. API Handlers

**Config Endpoints**
- `GET /api/email/config` - Get current config
- `POST /api/email/config` - Save config
- `POST /api/email/test` - Send test email

**Frontend UI**
- Settings page section for email configuration
- Form fields for all config options
- Test email button

## Integration Points

1. **Translation Module** (`internal/translation/`)
   - Reuse `Translator.Translate()` for article content

2. **Summary Module** (`internal/summary/`)
   - Reuse for article summaries

3. **Database Module** (`internal/database/`)
   - Use existing settings storage
   - Encrypted settings for passwords/API keys

4. **Main Application**
   - Start scheduler on app init
   - Respect application lifecycle

## Security Considerations

- SMTP passwords and API keys stored encrypted
- No sensitive data in logs
- Validate email addresses before sending
- Rate limiting for test emails

## Testing

1. Unit tests for template rendering
2. Integration tests for SMTP and Resend
3. Manual testing with test email button
4. Scheduler timing verification

## Future Enhancements

- Per-feed email preferences
- Multiple recipient support
- Digest frequency options (weekly, hourly)
- Custom email templates
