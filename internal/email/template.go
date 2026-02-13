// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email template rendering functionality for digest features.
package email

import (
	"fmt"
	"strings"
	"time"
)

// FormatDateForDigest formats a time.Time value as a Chinese date string.
// Format: "2006年01月02日"
func FormatDateForDigest(t time.Time) string {
	return t.Format("2006年01月02日")
}

// BuildDigestTemplate builds a complete HTML email template from digest data.
// The template is self-contained with inline CSS styles (no external dependencies).
// It follows Wails v3 HTML email patterns suitable for email clients.
func BuildDigestTemplate(data *DigestData) string {
	var articlesHTML strings.Builder
	for _, article := range data.Articles {
		articlesHTML.WriteString(buildArticleHTML(article))
	}

	var linksHTML strings.Builder
	for _, article := range data.Articles {
		linksHTML.WriteString(fmt.Sprintf("<p style=\"margin: 5px 0;\">&bull; <a href=\"%s\" style=\"color: #007AFF; text-decoration: none;\">%s</a></p>\n",
			article.URL, escapeHTML(getDisplayTitle(article))))
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f5f5f5; }
		.container { background-color: #ffffff; border-radius: 8px; padding: 30px; }
		.header { text-align: center; border-bottom: 2px solid #e0e0e0; padding-bottom: 20px; margin-bottom: 25px; }
		.header h2 { margin: 0; color: #333; font-size: 24px; }
		.article { margin-bottom: 25px; padding: 20px; background: #f9f9f9; border-radius: 8px; border-left: 3px solid #007AFF; }
		.feed-title { font-size: 12px; color: #666; text-transform: uppercase; font-weight: 600; margin-bottom: 8px; }
		.title { font-size: 18px; font-weight: 600; margin-bottom: 10px; }
		.title a { color: #333; text-decoration: none; }
		.title a:hover { text-decoration: underline; }
		.summary { color: #555; font-size: 14px; line-height: 1.5; }
		.links-section { margin-top: 35px; padding-top: 20px; border-top: 2px solid #e0e0e0; }
		.links-section h3 { margin: 0 0 15px 0; color: #333; font-size: 18px; }
		.footer { text-align: center; color: #999; font-size: 12px; margin-top: 30px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h2>RSS 每日摘要 - %s</h2>
		</div>
		%s
		<div class="links-section">
			<h3>文章链接:</h3>
			%s
		</div>
		<div class="footer">
			由 MrRSS 自动发送 | %s
		</div>
	</div>
</body>
</html>`, data.Date, articlesHTML.String(), linksHTML.String(), data.Date)
}

// buildArticleHTML builds HTML for a single article in the digest.
func buildArticleHTML(article ArticleDigest) string {
	summary := article.Summary
	if summary == "" {
		summary = article.TranslatedFirst
	}

	displayTitle := getDisplayTitle(article)
	titleHTML := fmt.Sprintf("<a href=\"%s\" style=\"color: #333; text-decoration: none;\">%s</a>",
		article.URL, escapeHTML(displayTitle))

	return fmt.Sprintf(`
		<div class="article">
			<div class="feed-title">%s</div>
			<div class="title">%s</div>
			<div class="summary">%s</div>
		</div>`,
		escapeHTML(article.FeedTitle),
		titleHTML,
		escapeHTML(summary),
	)
}

// getDisplayTitle returns the translated title if available, otherwise the original title.
func getDisplayTitle(article ArticleDigest) string {
	if article.TranslatedTitle != "" {
		return article.TranslatedTitle
	}
	return article.Title
}

// escapeHTML escapes special HTML characters to prevent XSS and ensure proper rendering.
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}
