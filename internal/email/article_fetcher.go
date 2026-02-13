// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email sending functionality for digest features.
package email

import (
	"fmt"
	"time"

	"MrRSS/internal/models"
)

// DBArticleFetcher defines the interface for fetching articles from the database.
// This is a subset of database.DB methods needed for email digest.
type DBArticleFetcher interface {
	// GetArticlesForDigest retrieves articles published between start and end dates.
	// Returns articles with feed information for email digest.
	GetArticlesForDigest(start, end time.Time) ([]DigestArticle, error)
}

// DigestArticle represents an article from the database suitable for digest.
type DigestArticle struct {
	ID             int64
	FeedID         int64
	FeedTitle      string
	Title           string
	TranslatedTitle string
	TranslatedFirst string
	Summary         string
	URL             string
	PublishedAt     time.Time
	Author          string
}

// ArticleFetcherAdapter adapts database.ArticleFetcher to email.ArticleFetcher.
type ArticleFetcherAdapter struct {
	fetcher DBArticleFetcher
}

// NewArticleFetcherAdapter creates a new adapter for digest article fetching.
func NewArticleFetcherAdapter(fetcher DBArticleFetcher) *ArticleFetcherAdapter {
	return &ArticleFetcherAdapter{
		fetcher: fetcher,
	}
}

// GetArticlesForDigest fetches articles for digest using the database fetcher.
func (a *ArticleFetcherAdapter) GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error) {
	articles, err := a.fetcher.GetArticlesForDigest(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch articles from database: %w", err)
	}

	// Convert database articles to email digest format
	result := make([]ArticleDigest, len(articles))
	for i, a := range articles {
		result[i] = ArticleDigest{
			FeedTitle:       a.FeedTitle,
			Title:            a.Title,
			TranslatedTitle:   a.TranslatedTitle,
			TranslatedFirst:   a.TranslatedFirst,
			Summary:          a.Summary,
			URL:              a.URL,
			PublishedAt:       a.PublishedAt,
		}
	}

	return result, nil
}

// ToArticleDigest converts a models.Article to ArticleDigest.
// This is useful when articles come from other sources.
func ToArticleDigest(article models.Article, feedTitle string) ArticleDigest {
	return ArticleDigest{
		FeedTitle:       feedTitle,
		Title:            article.Title,
		TranslatedTitle:   article.TranslatedTitle,
		TranslatedFirst:   article.Summary, // Use summary as translated first paragraph
		Summary:          article.Summary,
		URL:              article.URL,
		PublishedAt:       article.PublishedAt,
	}
}
