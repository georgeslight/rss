package commands

import (
	"context"
	"fmt"

	"codeberg.org/ligeros/rss/internal/database"
)

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.Db.GetUser(context.Background(), s.Cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("you must be logged in to run this command")
		}
		return handler(s, cmd, user)
	}
}
