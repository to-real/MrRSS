// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email template rendering functionality for digest features.
package email

import (
	"strings"
	"testing"
	"time"
)

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestBuildDigestTemplate(t *testing.T) {
	// Create test data with the required fields
	testDate := time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
	data := &DigestData{
		Date: FormatDateForDigest(testDate),
		Articles: []ArticleDigest{
			{
				FeedTitle:       "Simon Willison's Weblog",
				Title:           "AI Boundary Conditions",
				TranslatedTitle:  "AI 的边界条件",
				TranslatedFirst:  "This is a test article about AI boundaries and their implications.",
				Summary:         "A summary of AI boundary conditions.",
				URL:             "https://example.com/ai-boundaries",
				PublishedAt:     testDate,
			},
			{
				FeedTitle:       "Another Feed",
				Title:           "AI Boundary Conditions Part 2",
				TranslatedTitle: "AI 的边界条件",
				TranslatedFirst:  "More insights on AI boundaries.",
				Summary:         "Additional summary content.",
				URL:             "https://example.com/ai-boundaries-2",
				PublishedAt:     testDate,
			},
		},
		Recipient: "user@example.com",
	}

	// Call BuildDigestTemplate with this data
	html := BuildDigestTemplate(data)

	// Verify output contains expected strings

	// Check date string
	if !contains(html, "2025年02月13日") {
		t.Errorf("Expected date '2025年02月13日' not found in output")
	}

	// Check feed titles
	if !contains(html, "Simon Willison's Weblog") {
		t.Errorf("Expected feed title 'Simon Willison's Weblog' not found in output")
	}
	if !contains(html, "Another Feed") {
		t.Errorf("Expected feed title 'Another Feed' not found in output")
	}

	// Check translated titles (Chinese characters - UTF-8)
	if !contains(html, "AI 的边界条件") {
		t.Errorf("Expected translated title 'AI 的边界条件' not found in output")
	}

	// Check links
	if !contains(html, "https://example.com/ai-boundaries") {
		t.Errorf("Expected link 'https://example.com/ai-boundaries' not found in output")
	}
	if !contains(html, "https://example.com/ai-boundaries-2") {
		t.Errorf("Expected link 'https://example.com/ai-boundaries-2' not found in output")
	}

	// Check footer
	if !contains(html, "MrRSS") {
		t.Errorf("Expected footer 'MrRSS' not found in output")
	}

	// Verify HTML structure
	expectedHTMLTags := []string{
		"<!DOCTYPE html>",
		"<html",
		"<head>",
		"<body>",
		"</html>",
	}
	for _, tag := range expectedHTMLTags {
		if !contains(html, tag) {
			t.Errorf("Expected HTML tag '%s' not found in output", tag)
		}
	}
}

func TestBuildDigestTemplate_EmptyArticles(t *testing.T) {
	testDate := time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
	data := &DigestData{
		Date:      FormatDateForDigest(testDate),
		Articles:  []ArticleDigest{},
		Recipient: "user@example.com",
	}

	html := BuildDigestTemplate(data)

	// Should still have valid HTML structure
	if !contains(html, "<!DOCTYPE html>") {
		t.Error("Expected valid HTML structure even with empty articles")
	}
	if !contains(html, "MrRSS") {
		t.Error("Expected footer in output")
	}
}

func TestBuildDigestTemplate_SingleArticle(t *testing.T) {
	testDate := time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
	data := &DigestData{
		Date: FormatDateForDigest(testDate),
		Articles: []ArticleDigest{
			{
				FeedTitle:       "Test Feed",
				Title:           "Test Title",
				TranslatedTitle: "测试标题",
				TranslatedFirst: "Test first paragraph.",
				Summary:         "Test summary.",
				URL:             "https://example.com/test",
				PublishedAt:     testDate,
			},
		},
		Recipient: "user@example.com",
	}

	html := BuildDigestTemplate(data)

	// Check that single article content is present
	if !contains(html, "Test Feed") {
		t.Errorf("Expected feed title not found")
	}
	if !contains(html, "测试标题") {
		t.Errorf("Expected Chinese title not found - UTF-8 issue?")
	}
	if !contains(html, "https://example.com/test") {
		t.Errorf("Expected link not found")
	}
}

func TestBuildDigestTemplate_NoTranslation(t *testing.T) {
	testDate := time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
	data := &DigestData{
		Date: FormatDateForDigest(testDate),
		Articles: []ArticleDigest{
			{
				FeedTitle:   "Test Feed",
				Title:       "Original English Title",
				Summary:     "Original English summary.",
				URL:         "https://example.com/test",
				PublishedAt: testDate,
				// TranslatedTitle and TranslatedFirst are empty
			},
		},
		Recipient: "user@example.com",
	}

	html := BuildDigestTemplate(data)

	// Should fall back to original title when translation is missing
	if !contains(html, "Original English Title") {
		t.Errorf("Expected original title to be used when translation is missing")
	}
}

func TestFormatDateForDigest(t *testing.T) {
	tests := []struct {
		name     string
		input    time.Time
		expected string
	}{
		{
			name:     "Standard date",
			input:    time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC),
			expected: "2025年02月13日",
		},
		{
			name:     "Single digit month and day",
			input:    time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
			expected: "2025年01月05日",
		},
		{
			name:     "End of year",
			input:    time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
			expected: "2025年12月31日",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDateForDigest(tt.input)
			if result != tt.expected {
				t.Errorf("FormatDateForDigest(%v) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestBuildDigestTemplate_SelfContained(t *testing.T) {
	testDate := time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
	data := &DigestData{
		Date: FormatDateForDigest(testDate),
		Articles: []ArticleDigest{
			{
				FeedTitle:       "Test Feed",
				Title:           "Test",
				TranslatedTitle: "Test",
				URL:             "https://example.com",
				PublishedAt:     testDate,
			},
		},
		Recipient: "user@example.com",
	}

	html := BuildDigestTemplate(data)

	// Check for inline CSS (no external stylesheets)
	if contains(html, "<link rel=\"stylesheet\"") || contains(html, "href=\"http") {
		t.Error("Template should use inline CSS, not external stylesheets")
	}

	// Check for inline style attribute
	if !contains(html, "style=\"") {
		t.Error("Template should use inline CSS styles")
	}
}
