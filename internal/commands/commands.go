package commands

import (
	"fmt"

	"codeberg.org/ligeros/rss/internal/config"
	"codeberg.org/ligeros/rss/internal/database"
)

// State holds the application state used by all handlers.
type State struct {
	Db  *database.Queries
	Cfg *config.Config
}

// Command represents a CLI command with its name and arguments.
type Command struct {
	Name string
	Args []string
}

// Commands holds a registry of handler functions.
type Commands struct {
	handlerFunctions map[string]func(*State, Command) error
}

// Register adds a handler for the given command name.
func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.handlerFunctions[name] = f
}

// Run executes the registered handler for the given command.
func (c *Commands) Run(s *State, cmd Command) error {
	handler, ok := c.handlerFunctions[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

// New creates a new Commands registry.
func New() *Commands {
	return &Commands{
		handlerFunctions: make(map[string]func(*State, Command) error),
	}
}
