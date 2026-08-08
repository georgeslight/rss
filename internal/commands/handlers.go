package commands

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	"codeberg.org/ligeros/rss/internal/database"
	"github.com/google/uuid"
)

func HandlerFeeds(s *State, cmd Command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("the 'feeds' handler takes no arguments")
	}
	feeds, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds: %w", err)
	}

	for _, f := range feeds {
		user, err := s.Db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("feed: %s url: %s user name: %s\n", f.Name, f.Url, user.Name)
	}
	return nil
}

func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("the 'addfeed' handler takes two arguments, name and url")
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
	}
	f, err := s.Db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return err
	}
	fmt.Printf("new feed added: %v", f)
	err = CreateFeedFollow(s, f, user)
	if err != nil {
		return err
	}
	return nil
}

func HandlerAgg(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'agg' command accepts only 1 argument: 'time_between_reqs'")
	}
	in := cmd.Args[0]

	duration, err := time.ParseDuration(in)
	if err != nil {
		return fmt.Errorf("error parsing duration: %w\n", err)
	}
	ticker := time.NewTicker(duration)
	fmt.Printf("Collecting feeds every %v\n", duration)
	for ; ; <-ticker.C {
		if err := ScrapeFeeds(s); err != nil {
			log.Printf("error scraping feeds: %v", err)
		}
	}
}

func HandlerListUsers(s *State, cmd Command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("the 'reset' handler does not accepts arguments")
	}

	users, err := s.Db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error listing users: %w", err)
	}
	for _, u := range users {
		if u.Name == s.Cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", u.Name)
		} else {
			fmt.Printf("* %s\n", u.Name)
		}
	}
	return nil
}

func HandlerReset(s *State, cmd Command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("the 'reset' handler does not accepts arguments")
	}
	return s.Db.DeleteAllUsers(context.Background())
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'register' handler expects a single argument, the username")
	}
	in := cmd.Args[0]

	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      in,
	}
	_, err := s.Db.CreateUser(context.Background(), newUser)
	if err != nil {
		return fmt.Errorf("error creating user %s: %w", in, err)
	}

	if err := s.Cfg.SetUser(in); err != nil {
		return fmt.Errorf("error setting user %s: %w", in, err)
	}
	fmt.Printf("user %s registered\n", in)
	return nil
}

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'login' handler expects a single argument, the username")
	}
	in := cmd.Args[0]

	if _, err := s.Db.GetUser(context.Background(), in); err != nil {
		return fmt.Errorf("user %s not found: %w", in, err)
	}
	if err := s.Cfg.SetUser(in); err != nil {
		return fmt.Errorf("error login user %s: %w", in, err)
	}
	fmt.Printf("user set to %s\n", in)
	return nil
}

func HandlerBrowse(s *State, cmd Command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 1 {
		return fmt.Errorf("the 'browse' command accepts at most one argument, the limit")
	}
	if len(cmd.Args) == 1 {
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %s", cmd.Args[0])
		}
		limit = n
	}

	posts, err := s.Db.GetPostsByUserID(context.Background(), database.GetPostsByUserIDParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("error fetching posts: %w", err)
	}
	for i, p := range posts {
		publishedAt := "unknown"
		if p.PublishedAt.Valid {
			publishedAt = p.PublishedAt.Time.Format(time.RFC1123)
		}
		fmt.Printf("%d. %s\n   url: %s\n   published: %s\n", i+1, p.Title, p.Url, publishedAt)
	}
	return nil
}

func HandlerRead(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'read' command accepts exactly one argument, the post number from 'browse'")
	}
	n, err := strconv.Atoi(cmd.Args[0])
	if err != nil || n < 1 {
		return fmt.Errorf("invalid post number: %s", cmd.Args[0])
	}

	posts, err := s.Db.GetPostsByUserID(context.Background(), database.GetPostsByUserIDParams{
		UserID: user.ID,
		Limit:  int32(n),
	})
	if err != nil {
		return fmt.Errorf("error fetching posts: %w", err)
	}
	if n > len(posts) {
		return fmt.Errorf("post %d not found: you only have %d posts", n, len(posts))
	}

	post := posts[n-1]
	if err := openURL(post.Url); err != nil {
		return fmt.Errorf("error opening %s: %w", post.Url, err)
	}
	fmt.Printf("opening %s\n", post.Url)
	return nil
}

func openURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'follow' handler expects a single argument, the url")
	}
	in := cmd.Args[0]
	feed, err := s.Db.GetFeedByURL(context.Background(), in)
	if err != nil {
		return err
	}
	err = CreateFeedFollow(s, feed, user)
	if err != nil {
		return err
	}
	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("the 'following' command accepts no arguments")
	}
	feeds, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("user %s is currently following:\n", user.Name)
	for _, f := range feeds {
		fmt.Printf("%s\n", f.Name)
	}
	return nil
}

func HandlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("the 'unfollow' command accepts only 1 argument, the url")
	}
	in := cmd.Args[0]
	feed, err := s.Db.GetFeedByURL(context.Background(), in)
	if err != nil {
		return err
	}
	params := database.DeleteFeedFollowByUserAndFeedIDParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.Db.DeleteFeedFollowByUserAndFeedID(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("user: %s succesfully unfollowed feed: %s\n", user.Name, feed.Url)
	return nil
}
