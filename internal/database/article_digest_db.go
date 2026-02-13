// Copyright 2026 Ch3nyang & MrRSS Team. All rights reserved.
package database

import (
	"database/sql"
	"log"
	"time"

	"MrRSS/internal/email"
)

// DigestArticle represents an article with feed info for email digest.
// This is a database-internal version of email.ArticleDigest.
type DigestArticle struct {
	ID               int64
	FeedID           int64
	FeedTitle         string
	Title             string
	TranslatedTitle    string
	TranslatedFirst   string
	Summary           string
	URL               string
	PublishedAt       time.Time
	Author            string
}

// GetArticlesForDigest retrieves articles published between start and end dates.
// This is specifically designed for email digest functionality.
// Returns articles with feed information sorted by published date descending.
func (db *DB) GetArticlesForDigest(start, end time.Time) ([]email.DigestArticle, error) {
	db.WaitForReady()

	// Query to get articles with feed info within date range
	// Use SQLite's datetime function to compare with published_at
	// Handle both ISO format and NULL published_at
	query := `
		SELECT a.id, a.feed_id, f.title as feed_title, a.title,
		       a.url, a.translated_title, a.summary, a.published_at, a.author
		FROM articles a
		JOIN feeds f ON a.feed_id = f.id
		WHERE a.is_hidden = 0
		  AND (
		      (a.published_at IS NOT NULL AND a.published_at != ''
		       AND datetime(a.published_at) >= datetime(?) AND datetime(a.published_at) < datetime(?))
		      )
		  )
		ORDER BY a.published_at DESC
		LIMIT 500
	`

	rows, err := db.Query(query, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []email.DigestArticle
	for rows.Next() {
		var a email.DigestArticle
		var author sql.NullString

		err := rows.Scan(&a.ID, &a.FeedID, &a.FeedTitle, &a.Title,
			&a.URL, &a.TranslatedTitle, &a.Summary, &a.PublishedAt, &author)
		if err != nil {
			log.Println("Error scanning article for digest:", err)
			continue
		}

		a.Author = author.String
		// Use summary as translated first paragraph if not set
		a.TranslatedFirst = a.Summary

		articles = append(articles, a)
	}

	return articles, nil
}
