package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"codeberg.org/ligeros/rss/internal/database"
	feed "codeberg.org/ligeros/rss/internal/feed"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// CreateFeedFollow creates a feed follow record for the given user and feed.
func CreateFeedFollow(s *State, feed database.Feed, user database.User) error {
	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	row, err := s.Db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("feed_follow created\nname: %s, user: %s\n", row.FeedName, row.UserName)
	return nil
}

func ScrapeFeeds(s *State) error {
	f, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	rssFeed, err := feed.FetchFeed(context.Background(), f.Url)
	if err != nil {
		return err
	}
	if _, err := s.Db.MarkFeedFetched(context.Background(), f.ID); err != nil {
		return err
	}
	for _, item := range rssFeed.Items {
		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: parsePublishedAt(item.PubDate),
			FeedID:      f.ID,
		}
		if _, err := s.Db.CreatePost(context.Background(), params); err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				continue
			}
			log.Printf("error creating post: %v", err)
		}
	}
	return nil
}

func parsePublishedAt(raw string) sql.NullTime {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		time.RFC3339Nano,
	}
	for _, format := range formats {
		if t, err := time.Parse(format, raw); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}
