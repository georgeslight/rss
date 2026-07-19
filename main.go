package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"codeberg.org/ligeros/rss/internal/config"
	"codeberg.org/ligeros/rss/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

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
