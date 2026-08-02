package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"codeberg.org/ligeros/rss/internal/config"
	"codeberg.org/ligeros/rss/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type commands struct {
	handlerFunctions map[string]func(*state, command) error
}

type command struct {
	name string
	args []string
}

type state struct {
	db  *database.Queries
	cfg *config.Config
}

// runs a given command with the provided state if it exists
func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlerFunctions[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return handler(s, cmd)
}

// registers a new handler function for a command name
func (c *commands) register(name string, f func(*state, command) error) {
	c.handlerFunctions[name] = f
}

func createFeedFollow(s *state, feed database.Feed, user database.User) error {
	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	row, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("feed_follow created\nname: %s, user: %s\n", row.FeedName, row.UserName)
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("User-Agent", "gator")
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var feeds *RSSFeed
	if err := xml.Unmarshal(data, &feeds); err != nil {
		return nil, err
	}
	unescapeFeed(feeds)
	return feeds, nil
}

func unescapeFeed(feed *RSSFeed) *RSSFeed {
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}
	return feed
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the 'feeds' handler takes no arguments")
	}
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds: %w", err)
	}

	for _, f := range feeds {
		user, err := s.db.GetUserByID(context.Background(), f.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("feed: %s url: %s user name: %s\n", f.Name, f.Url, user.Name)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("the 'addfeed' handler takes two arguments, name and url")
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}
	f, err := s.db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return err
	}
	fmt.Printf("new feed added: %v", f)
	err = createFeedFollow(s, f, user)
	if err != nil {
		return err
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the 'agg' handler does not accepts arguments")
	}
	in := "https://www.wagslane.dev/index.xml"

	feed, err := fetchFeed(context.Background(), in)
	if err != nil {
		return err
	}
	fmt.Printf("%v", feed)
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the 'reset' handler does not accepts arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error listing users: %w", err)
	}
	for _, u := range users {
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", u.Name)
		} else {
			fmt.Printf("* %s\n", u.Name)
		}
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the 'reset' handler does not accepts arguments")
	}
	return s.db.DeleteAllUsers(context.Background())
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the 'register' handler expects a single argument, the username")
	}
	in := cmd.args[0]

	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      in,
	}
	_, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		return fmt.Errorf("error creating user %s: %w", in, err)
	}

	if err := s.cfg.SetUser(in); err != nil {
		return fmt.Errorf("error setting user %s: %w", in, err)
	}
	fmt.Printf("user %s registered\n", in)
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the 'login' handler expects a single argument, the username")
	}
	in := cmd.args[0]

	if _, err := s.db.GetUser(context.Background(), in); err != nil {
		return fmt.Errorf("user %s not found: %w", in, err)
	}
	if err := s.cfg.SetUser(in); err != nil {
		return fmt.Errorf("error login user %s: %w", in, err)
	}
	fmt.Printf("user set to %s\n", in)
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the 'follow' handler expects a single argument, the url")
	}
	in := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), in)
	if err != nil {
		return err
	}
	err = createFeedFollow(s, feed, user)
	if err != nil {
		return err
	}
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("the 'following' command accepts no arguments")
	}
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("user %s is currently following:\n", user.Name)
	for _, f := range feeds {
		fmt.Printf("%s\n", f.Name)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the 'unfollow' command accepts only 1 argument, the url")
	}
	in := cmd.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), in)
	if err != nil {
		return err
	}
	params := database.DeleteFeedFollowByUserAndFeedIDParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.db.DeleteFeedFollowByUserAndFeedID(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("user: %s succesfully unfollowed feed: %s\n", user.Name, feed.Url)
	return nil
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatal(err)
	}
	s := state{cfg: cfg, db: database.New(db)}
	cmds := commands{handlerFunctions: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerListUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "error: not enough arguments")
		os.Exit(1)
	}

	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}
	if err := cmds.run(&s, cmd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
