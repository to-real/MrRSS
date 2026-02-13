// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type SMTPSender struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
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
	// Validate recipient address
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
	msg.WriteString(fmt.Sprintf("From: %s\r\n", from.String()))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", toAddr.String()))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(htmlContent)

	// Get SMTP server address
	smtpAddr := fmt.Sprintf("%s:%d", s.Host, s.Port)

	// Check if TLS is needed (port 465 = SSL, 587 = STARTTLS)
	var tlsConfig *tls.Config
	if s.Port == 465 {
		tlsConfig = &tls.Config{
			ServerName:         s.Host,
			InsecureSkipVerify: false,
			MinVersion:         tls.VersionTLS12,
		}
	}

	// Connect to SMTP server
	var conn net.Conn
	var client *smtp.Client
	var auth smtp.Auth

	if tlsConfig != nil {
		// Direct TLS connection (port 465)
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		tlsConn, err := tls.DialWithDialer(dialer, "tcp", smtpAddr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect with TLS: %w", err)
		}
		conn = tlsConn

		client, err = smtp.NewClient(conn, s.Host)
		if err != nil {
			conn.Close()
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
	} else {
		// Plain connection with STARTTLS (port 587 or other)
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
			tlsConfig = &tls.Config{
				ServerName:         s.Host,
				InsecureSkipVerify: false,
				MinVersion:         tls.VersionTLS12,
			}
			if err := client.StartTLS(tlsConfig); err != nil {
				client.Close()
				return fmt.Errorf("failed to start TLS: %w", err)
			}
		}
	}

	defer client.Close()

	// Authenticate
	auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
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

	_, err = writer.Write([]byte(msg.String()))
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

func (s *SMTPSender) SendDigest(ctx context.Context, data *DigestData) error {
	subject := fmt.Sprintf("RSS Daily Digest - %s", data.Date)
	htmlContent := s.buildDigestContent(data)
	return s.Send(ctx, data.Recipient, subject, htmlContent)
}

func (s *SMTPSender) buildDigestContent(data *DigestData) string {
	var articlesHTML strings.Builder
	for _, article := range data.Articles {
		articlesHTML.WriteString(s.buildArticleHTML(article))
	}

	var linksHTML strings.Builder
	for _, article := range data.Articles {
		linksHTML.WriteString(fmt.Sprintf("<p>&#8226; <a href=\"%s\">%s</a></p>\n",
			article.URL, escapeHTML(article.TranslatedTitle)))
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body { font-family: sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f5f5f5; }
		.container { background-color: #ffffff; border-radius: 8px; padding: 30px; }
		.header { text-align: center; border-bottom: 2px solid #e0e0e0; padding-bottom: 20px; margin-bottom: 25px; }
		.article { margin-bottom: 25px; padding: 20px; background: #f9f9f9; border-radius: 8px; border-left: 3px solid #007AFF; }
		.feed-title { font-size: 12px; color: #666; text-transform: uppercase; font-weight: 600; }
		.title { font-size: 18px; font-weight: 600; }
		.summary { color: #555; }
		.links-section { margin-top: 35px; padding-top: 20px; border-top: 2px solid #e0e0e0; }
		.footer { text-align: center; color: #999; font-size: 12px; margin-top: 30px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h2>Daily RSS Digest - %s</h2>
		</div>
		%s
		<div class="links-section">
			<h3>English Links:</h3>
			%s
		</div>
		<div class="footer">
			Automated by MrRSS | %s
		</div>
	</div>
</body>
</html>`, data.Date, articlesHTML.String(), linksHTML.String(), data.Date)
}

func (s *SMTPSender) buildArticleHTML(article ArticleDigest) string {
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

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}
