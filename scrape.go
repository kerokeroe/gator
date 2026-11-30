package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kerokeroe/gator/internal/database"
)

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return err
	}
	rssFeed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}
	for _, item := range rssFeed.Channel.Item {
		publishedAt := sql.NullTime{}
		t, err := time.Parse(time.RFC1123, item.PubDate)
		if err == nil {
			publishedAt.Time = t
			publishedAt.Valid = true
		}

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: publishedAt,
			FeedID:      nextFeed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), params)
		if err != nil && !strings.Contains(err.Error(), "duplicate key") {
			fmt.Println(err)
		}
	}
	return nil
}
