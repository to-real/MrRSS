# Email Digest Feature - End-to-End Testing Guide

## Overview

This document provides comprehensive testing procedures for the email digest feature in MrRSS. It includes backend tests, frontend tests, and integration tests to verify the complete functionality.

## Test Environment Setup

### Prerequisites

1. **Go Installation**: Ensure Go 1.25+ is installed
2. **Node.js**: Ensure Node.js 18+ is installed for frontend tests
3. **Test Email Services**: Configure test email accounts:
   - SMTP: Use services like Mailtrap, Ethereal Email, or Gmail with App Password
   - Resend: Get an API key from https://resend.com

### Test Accounts

**Recommended Testing Services:**

| Service | Purpose | Notes |
|---------|---------|-------|
| Mailtrap | SMTP testing | Free tier available, no emails sent to real recipients |
| Ethereal Email | SMTP testing | Generates disposable SMTP accounts |
| Resend | API testing | Free tier includes 3000 emails/month |

## Backend Tests

### Test 1: Application Build Verification

**Command:**
```bash
cd "e:/RSS reader/MrRSS"
go build ./...
```

**Expected Result:**
- No compilation errors
- Binary `mrss.exe` (or `mrss` on Linux/macOS) is created

**Verification:**
```bash
# On Windows
ls -la mrss.exe

# On Linux/macOS
ls -la mrss
```

**Success Criteria:**
- [x] Build completes without errors
- [x] No warnings about missing dependencies
- [x] Binary file is created

---

### Test 2: Email Scheduler Initialization

**Procedure:**

1. Enable email digest in database:
```sql
INSERT OR REPLACE INTO settings (key, value) VALUES
('email_enabled', 'true'),
('email_provider', 'smtp'),
('email_address', 'test@example.com'),
('email_schedule_time', '09:00'),
('smtp_host', 'smtp.mailtrap.io'),
('smtp_port', '587'),
('smtp_username', 'test_username'),
('smtp_password', 'encrypted_password_here');
```

2. Start the application:
```bash
./mrss
```

3. Check logs for scheduler initialization:
```bash
# Expected log messages:
"Email scheduler started, checking every minute for scheduled time: 09:00"
"Created SMTP sender for smtp.mailtrap.io"
```

**Success Criteria:**
- [x] Log message "Email scheduler started" appears
- [x] Scheduled time is correctly logged
- [x] Sender is created based on provider

**Test with Disabled Email:**

1. Set `email_enabled = 'false'`
2. Start application
3. Expected log: `"Email digest is disabled, not starting scheduler"`

---

### Test 3: Email Configuration Saving

#### 3.1 SMTP Configuration

**API Request:**
```bash
curl -X POST http://localhost:3498/api/email/config \
  -H "Content-Type: application/json" \
  -d '{
    "email_enabled": "true",
    "email_provider": "smtp",
    "email_address": "recipient@example.com",
    "email_schedule_time": "08:30",
    "smtp_host": "smtp.gmail.com",
    "smtp_port": "587",
    "smtp_username": "sender@gmail.com",
    "smtp_password": "app_specific_password"
  }'
```

**Verification:**
```bash
# Get configuration back
curl http://localhost:3498/api/email/config

# Expected response
{
  "email_enabled": "true",
  "email_provider": "smtp",
  "email_address": "recipient@example.com",
  "email_schedule_time": "08:30",
  "smtp_host": "smtp.gmail.com",
  "smtp_port": "587",
  "smtp_username": "sender@gmail.com",
  "smtp_password": "app_specific_password",
  "resend_api_key": "",
  "resend_from_email": ""
}
```

**Database Verification:**
```sql
SELECT key, value FROM settings WHERE key LIKE 'email%' OR key LIKE 'smtp%' OR key LIKE 'resend%';
```

#### 3.2 Resend Configuration

**API Request:**
```bash
curl -X POST http://localhost:3498/api/email/config \
  -H "Content-Type: application/json" \
  -d '{
    "email_enabled": "true",
    "email_provider": "resend",
    "email_address": "recipient@example.com",
    "email_schedule_time": "09:00",
    "resend_api_key": "re_xxxxxxxxxxxx",
    "resend_from_email": "noreply@example.com"
  }'
```

**Success Criteria:**
- [x] Settings are saved to database
- [x] Encrypted settings (passwords, API keys) are encrypted
- [x] GET request returns saved values
- [x] Provider switching works

---

### Test 4: Test Email Sending

#### 4.1 SMTP Test Email

**Procedure:**

1. Configure SMTP settings
2. Send test email:
```bash
curl -X POST http://localhost:3498/api/email/test
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Test email sent successfully"
}
```

**Email Content Verification:**
- Subject: "MrRSS Digest Test"
- Sender: Configured SMTP account
- Recipient: Configured recipient
- Contains test article with translated title

#### 4.2 Resend Test Email

**Procedure:**

1. Switch to Resend provider
2. Send test email using same endpoint
3. Verify email received from configured sender

**Success Criteria:**
- [x] Test email is received
- [x] Email contains test data
- [x] HTML formatting is correct
- [x] Translated titles are displayed

#### 4.3 Error Handling Tests

**Test Missing Configuration:**
```bash
# Clear email settings
DELETE FROM settings WHERE key LIKE 'email%' OR key LIKE 'smtp%';

curl -X POST http://localhost:3498/api/email/test

# Expected: 400 Bad Request
```

**Test Invalid Configuration:**
```bash
# Set incomplete SMTP config
curl -X POST http://localhost:3498/api/email/config \
  -d '{
    "email_enabled": "true",
    "email_provider": "smtp",
    "smtp_host": "",
    "smtp_port": ""
  }'

curl -X POST http://localhost:3498/api/email/test

# Expected: 400 Bad Request with validation error
```

---

### Test 5: Scheduled Sending

#### 5.1 Daily Digest at Scheduled Time

**Procedure:**

1. Configure email with schedule time 2 minutes in future
2. Add test articles to database:
```sql
INSERT INTO articles (feed_id, title, url, published_at, translated_title, summary)
SELECT
  1,
  'Test Article ' || (ROW_NUMBER() OVER (ORDER BY (SELECT NULL))),
  'https://example.com/' || (ROW_NUMBER() OVER (ORDER BY (SELECT NULL))),
  datetime('now', '-1 day'),
  'Translated: Test Article ' || (ROW_NUMBER() OVER (ORDER BY (SELECT NULL))),
  'Test summary for article'
FROM (SELECT 1 UNION SELECT 2 UNION SELECT 3);
```

3. Start application
4. Wait for scheduled time
5. Check logs for: `"Daily digest sent successfully"`

**Verification:**
- [x] Email is received at scheduled time
- [x] Email contains articles from yesterday
- [x] `last_email_sent` setting is updated

#### 5.2 Duplicate Send Prevention

**Procedure:**

1. Set `last_email_sent` to today:
```sql
INSERT OR REPLACE INTO settings (key, value)
VALUES ('last_email_sent', '2026-02-13');
```

2. Wait for scheduled time
3. Verify no email is sent
4. Check log: Should show "Already sent today" logic

**Success Criteria:**
- [x] No duplicate emails sent on same day
- [x] `last_email_sent` prevents duplicate sends

---

### Test 6: Time Zone Handling

#### 6.1 Different Time Zones

**Test in UTC:**
```bash
TZ=UTC ./mrss
# Configure schedule time: 09:00
# Verify email sent at 09:00 UTC
```

**Test in EST:**
```bash
TZ=America/New_York ./mrss
# Configure schedule time: 09:00
# Verify email sent at 09:00 EST
```

**Test in CST:**
```bash
TZ=Asia/Shanghai ./mrss
# Configure schedule time: 09:00
# Verify email sent at 09:00 CST
```

**Success Criteria:**
- [x] Schedule time respects local timezone
- [x] Date format in email uses local date
- [x] No timezone-related errors in logs

---

### Test 7: Email Content Verification

**Expected Email Structure:**

```
Subject: RSS 每日摘要 - 2026年02月13日

From: configured_sender
To: configured_recipient

HTML Content:
- Container with max-width 600px
- Header: "RSS 每日摘要 - [DATE]"
- Article sections:
  * Feed title (uppercase, small)
  * Article title (linked to original)
  * Summary/translation
- Links section
- Footer: "由 MrRSS 自动发送 | [DATE]"
```

**Test Cases:**
1. [x] Email with translated titles
2. [x] Email with summaries
3. [x] Email with original titles (no translation)
4. [x] Email with mixed content
5. [x] HTML rendering in different email clients

---

## Frontend Tests

### Test 8: Email Settings UI Rendering

**Manual Test Procedure:**

1. Open MrRSS application
2. Open Settings (Ctrl+,)
3. Click on "Email" tab
4. Verify UI elements

**Expected UI Elements:**
- [x] Enable Email Digest toggle
- [x] Email Provider dropdown (SMTP/Resend)
- [x] Recipient Email input
- [x] Schedule Time input
- [x] SMTP Settings section (when SMTP selected)
  - SMTP Host input
  - SMTP Port input
  - Username input
  - Password input (masked)
- [x] Resend Settings section (when Resend selected)
  - API Key input (masked)
  - From Email input
- [x] Send Test Email button
- [x] Configuration Tip box

---

### Test 9: Enable/Disable Toggle

**Procedure:**

1. Start with email disabled
2. Enable email digest toggle
3. Verify email configuration section expands
4. Disable email digest toggle
5. Verify email configuration section collapses

**Success Criteria:**
- [x] Toggle state persists after reload
- [x] Configuration section shows/hides correctly
- [x] Settings saved on toggle change

---

### Test 10: Provider Switching

**Procedure:**

1. Select SMTP provider
2. Fill SMTP settings
3. Switch to Resend provider
4. Verify SMTP settings hidden
5. Verify Resend settings shown
6. Switch back to SMTP
7. Verify SMTP settings restored

**Success Criteria:**
- [x] Settings are maintained when switching
- [x] UI updates immediately
- [x] Both providers work correctly

---

### Test 11: Settings Persistence

**Procedure:**

1. Configure all email settings
2. Close application
3. Reopen application
4. Go to Email settings
5. Verify all settings are loaded

**Success Criteria:**
- [x] Enable state persists
- [x] Provider selection persists
- [x] All form fields retain values
- [x] Password fields show masked values

---

### Test 12: Test Email Button

**Procedure:**

1. Configure email settings
2. Click "Send Test Email" button
3. Verify button shows loading state
4. Wait for response
5. Verify result message shows

**Success Criteria:**
- [x] Button disabled during sending
- [x] "Sending..." text shown
- [x] Success/error message displayed
- [x] Message auto-dismisses after 5 seconds

---

### Test 13: Form Validation

**Test Cases:**

1. **Enable with empty recipient**
   - Enable email
   - Leave recipient empty
   - Try to save
   - Expected: Validation error "Recipient Email is required"

2. **Invalid email format**
   - Enter "invalid-email" in recipient field
   - Expected: "Invalid email format"

3. **SMTP with missing host**
   - Select SMTP
   - Leave SMTP host empty
   - Expected: "SMTP Host is required"

4. **Resend with missing API key**
   - Select Resend
   - Leave API key empty
   - Expected: "Resend API Key is required"

**Success Criteria:**
- [x] All validation errors shown
- [x] Error messages disappear when corrected
- [x] Save blocked when invalid

---

### Test 14: i18n Translations

**English Language:**

1. Set language to English
2. Open Email settings
3. Verify all labels in English

**Expected Labels:**
- "Email Settings"
- "Enable Email Digest"
- "Receive daily email digest of unread articles"
- "Email Provider"
- "Choose email service provider"
- etc.

**Chinese Language:**

1. Set language to Chinese
2. Open Email settings
3. Verify all labels in Chinese

**Expected Labels:**
- "邮件设置"
- "启用邮件摘要"
- "接收未读文章的每日邮件摘要"
- "邮件提供商"
- "选择邮件服务提供商"
- etc.

**Success Criteria:**
- [x] All labels translated
- [x] No missing translation keys
- [x] Placeholders translated
- [x] Validation messages translated

---

## Integration Tests

### Test 15: Scheduler Lifecycle

**Test 15.1: Scheduler Starts with Application**

1. Enable email digest in settings
2. Start application
3. Check logs for: "Email scheduler started"
4. Wait 1 minute
5. Verify scheduler tick (check scheduled time)

**Success Criteria:**
- [x] Scheduler starts automatically
- [x] No errors during startup
- [x] Scheduler runs in background

**Test 15.2: Scheduler Stops with Application**

1. Start application with email enabled
2. Wait for scheduler to start
3. Close application
4. Check logs for: "Email scheduler stopping"

**Success Criteria:**
- [x] Scheduler stops gracefully
- [x] No goroutine leaks
- [x] No "context canceled" errors

**Test 15.3: Scheduler Restart on Settings Change**

1. Start application with email disabled
2. Enable email and configure
3. Save settings
4. Verify scheduler starts

**Success Criteria:**
- [x] Scheduler restarts automatically
- [x] New configuration applied
- [x] No duplicate schedulers

---

### Test 16: Database Concurrency

**Procedure:**

1. Start application with email enabled
2. While scheduler is running, add new articles
3. Verify no database locks
4. Check scheduler can query articles

**Success Criteria:**
- [x] No "database is locked" errors
- [x] Scheduler queries succeed
- [x] Article updates work normally

---

### Test 17: Error Recovery

**Test 17.1: Network Error Recovery**

1. Configure with invalid SMTP server
2. Send test email
3. Verify error is handled gracefully
4. Fix configuration
5. Send test email again
6. Verify success

**Success Criteria:**
- [x] Error message shown to user
- [x] No crash on network error
- [x] Recovery works after fix

**Test 17.2: Invalid Configuration Recovery**

1. Save invalid configuration
2. Restart application
3. Verify app starts with email disabled
4. User can fix configuration

**Success Criteria:**
- [x] Application doesn't crash
- [x] Graceful fallback to disabled state
- [x] User can reconfigure

---

## Automated Test Suite

### Running Backend Tests

```bash
# Run all email tests
go test -v ./internal/email/...

# Run with coverage
go test -v -coverprofile=coverage.out ./internal/email/...
go tool cover -html=coverage.out

# Run specific test
go test -v ./internal/email -run TestSchedulerStart

# Run handler tests
go test -v ./internal/handlers/email/...
```

### Running Frontend Tests

```bash
cd frontend

# Run unit tests
npm test

# Run E2E tests
npm run test:e2e

# Run tests for EmailTab component
npm test -- EmailTab
```

---

## Test Checklist Summary

### Backend Tests
- [ ] Application builds without errors
- [ ] Email scheduler initializes when enabled
- [ ] Email scheduler logs "disabled" message when not enabled
- [ ] Email configuration saves correctly (SMTP)
- [ ] Email configuration saves correctly (Resend)
- [ ] Encrypted settings are properly encrypted
- [ ] Test email sends successfully (SMTP)
- [ ] Test email sends successfully (Resend)
- [ ] Test email contains correct content
- [ ] Daily digest sends at scheduled time
- [ ] `last_email_sent` prevents duplicate sends
- [ ] Time zone handling works correctly
- [ ] Invalid configuration is rejected
- [ ] Missing configuration is handled gracefully

### Frontend Tests
- [ ] Email settings UI renders correctly
- [ ] Enable/disable toggle works
- [ ] Provider switching works
- [ ] Settings persist after reload
- [ ] Test email button shows loading state
- [ ] Test email result displays correctly
- [ ] Form validation works
- [ ] i18n translations work (English)
- [ ] i18n translations work (Chinese)

### Integration Tests
- [ ] Scheduler starts with application
- [ ] Scheduler stops with application
- [ ] Scheduler restarts on configuration change
- [ ] No database locks occur
- [ ] Network errors are handled gracefully
- [ ] Invalid configuration doesn't crash app

---

## Known Issues and Workarounds

### Issue 1: SMTP Authentication Fails

**Symptom:** Test email fails with authentication error

**Workaround:**
- Use app-specific password for Gmail
- Enable "less secure apps" if required
- Check SMTP port (587 for TLS, 465 for SSL)

### Issue 2: Email Not Received

**Symptom:** Test returns success but email not received

**Workaround:**
- Check spam/junk folder
- Verify recipient email address
- Check email provider's sending limits
- Use Mailtrap for testing

### Issue 3: Scheduler Doesn't Send

**Symptom:** Scheduled time passes but no email sent

**Workaround:**
- Check system timezone
- Verify `last_email_sent` value
- Check application logs for errors
- Manually trigger for testing

---

## Test Report Template

```
## Email Digest E2E Test Report

**Date:** [DATE]
**Tester:** [NAME]
**Environment:** [OS] [Go Version] [Node Version]

### Backend Tests
| Test ID | Test Name | Status | Notes |
|---------|-----------|--------|-------|
| 1 | Application Build | PASS/FAIL | |
| 2 | Scheduler Initialization | PASS/FAIL | |
| 3.1 | SMTP Config Save | PASS/FAIL | |
| 3.2 | Resend Config Save | PASS/FAIL | |
| 4.1 | SMTP Test Email | PASS/FAIL | |
| 4.2 | Resend Test Email | PASS/FAIL | |
| 5 | Scheduled Sending | PASS/FAIL | |
| 6 | Time Zone Handling | PASS/FAIL | |
| 7 | Email Content | PASS/FAIL | |

### Frontend Tests
| Test ID | Test Name | Status | Notes |
|---------|-----------|--------|-------|
| 8 | UI Rendering | PASS/FAIL | |
| 9 | Enable/Disable | PASS/FAIL | |
| 10 | Provider Switching | PASS/FAIL | |
| 11 | Settings Persistence | PASS/FAIL | |
| 12 | Test Email Button | PASS/FAIL | |
| 13 | Form Validation | PASS/FAIL | |
| 14 | i18n Translations | PASS/FAIL | |

### Integration Tests
| Test ID | Test Name | Status | Notes |
|---------|-----------|--------|-------|
| 15.1 | Scheduler Start | PASS/FAIL | |
| 15.2 | Scheduler Stop | PASS/FAIL | |
| 15.3 | Scheduler Restart | PASS/FAIL | |
| 16 | Database Concurrency | PASS/FAIL | |
| 17.1 | Error Recovery | PASS/FAIL | |

### Issues Found
1. [Description]
2. [Description]

### Overall Result
PASS / FAIL

### Notes
[Additional observations]
```

---

## Continuous Integration

### GitHub Actions Workflow

```yaml
name: Email Digest Tests

on:
  push:
    paths:
      - 'internal/email/**'
      - 'internal/handlers/email/**'
      - 'frontend/src/components/modals/settings/EmailTab.vue'
  pull_request:
    paths:
      - 'internal/email/**'
      - 'internal/handlers/email/**'
      - 'frontend/src/components/modals/settings/EmailTab.vue'

jobs:
  backend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.25'
      - name: Run email tests
        run: go test -v ./internal/email/... ./internal/handlers/email/...

  frontend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-node@v3
        with:
          node-version: '18'
      - name: Install dependencies
        working-directory: ./frontend
        run: npm ci
      - name: Run tests
        working-directory: ./frontend
        run: npm test
```

---

## References

- [Email Digest Design](../plans/2025-02-13-email-digest-design.md)
- [Email Digest Implementation](../plans/2025-02-13-email-digest-implementation.md)
- [SMTP Settings Guide](https://docs.example.com/smtp-setup)
- [Resend API Documentation](https://resend.com/docs)
