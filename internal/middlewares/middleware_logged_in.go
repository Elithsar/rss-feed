package middlewares

import (
	"context"
	"fmt"
	"os"

	"github.com/elithsar/rss-feed/internal/commands"
	"github.com/elithsar/rss-feed/internal/database"
)

func MiddlewareLoggedIn(handler func(s *commands.State, cmd commands.Command, user database.User) error) func(*commands.State, commands.Command) error {
	return func(state *commands.State, cmd commands.Command) error {
		user, err := state.Db.GetUserByName(context.Background(), state.Cfg.CurrentUsername)
		if err != nil {
			fmt.Printf("could not find user: %v\n", err)
			os.Exit(1)
		}

		return handler(state, cmd, user)
	}
}
