package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/elithsar/rss-feed/internal/database"
)

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(state *State, cmd Command) error {
		user, err := state.Db.GetUserByName(context.Background(), state.Cfg.CurrentUsername)
		if err != nil {
			fmt.Printf("could not find user: %v\n", err)
			os.Exit(1)
		}

		return handler(state, cmd, user)
	}
}
