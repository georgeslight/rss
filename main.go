package main

import (
	"fmt"
	"log"
	"os"

	"codeberg.org/ligeros/rss/internal/config"
)

type commands struct {
	handlerFunctions map[string]func(*state, command) error
}

type command struct {
	name string
	args []string
}

type state struct {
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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the 'login' handler expects a single argument, the username")
	}
	if err := s.cfg.SetUser(cmd.args[0]); err != nil {
		return err
	}
	fmt.Printf("user set to %s\n", cmd.args[0])
	return nil
}

func main() {
	config, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	s := state{cfg: config}
	cmds := commands{handlerFunctions: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "error: not enough arguments")
		os.Exit(1)
	}

	cmd := command{
		name: os.Args[1], // "login"
		args: os.Args[2:], // ["alice"]
	}
	if err := cmds.run(&s, cmd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
