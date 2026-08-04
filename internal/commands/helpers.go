package commands

import (
	"context"
	"fmt"
	"time"

	"codeberg.org/ligeros/rss/internal/database"
	feed "codeberg.org/ligeros/rss/internal/feed"
	"github.com/google/uuid"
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
	for _, item := range rssFeed.Channel.Item {
		fmt.Printf("* %s\n", item.Title)
	}
	return nil
}
