// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
//
// Package email provides email sending functionality for digest features.
package email

import (
	"fmt"
	"time"
)

// ArticleFetcher defines the interface for fetching articles for digest.
type ArticleFetcher interface {
	GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error)
}

// DBFetcher defines the interface for fetching articles from the database.
// This is a subset of database.DB methods needed for email digest.
// Using an interface avoids circular import between email and database packages.
type DBFetcher interface {
	GetArticlesForDigest(start, end time.Time) ([]ArticleDigest, error)
}

// DatabaseArticleFetcher implements ArticleFetcher interface using database.
type DatabaseArticleFetcher struct {
	db DBFetcher
}

// NewDatabaseArticleFetcher creates a new DatabaseArticleFetcher.
func NewDatabaseArticleFetcher(db DBFetcher) *DatabaseArticleFetcher {
	return &DatabaseArticleFetcher{
		db: db,
	}
}

// GetArticlesForDigest fetches articles for digest using the database.
func (f *DatabaseArticleFetcher) GetArticlesForDigest(startDate, endDate time.Time) ([]ArticleDigest, error) {
	articles, err := f.db.GetArticlesForDigest(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch articles from database: %w", err)
	}
	return articles, nil
}

// ArticleFetcherAdapter is an alias for DatabaseArticleFetcher for backward compatibility.
type ArticleFetcherAdapter = DatabaseArticleFetcher

// NewArticleFetcherAdapter creates a new adapter for digest article fetching.
// This is a convenience function that wraps any DBFetcher.
func NewArticleFetcherAdapter(db DBFetcher) *DatabaseArticleFetcher {
	return NewDatabaseArticleFetcher(db)
}
