package commands

import (
	"context"
	"fmt"
	"os"
)

func FeedsCommand(state *State, cmd Command) error {
	usersFeeds, err := state.Db.GetUsersFeeds(context.Background())
	if err != nil {
		fmt.Printf("could not find user's feeds: %v\n", err)
		os.Exit(1)
	}

	for _, usersFeed := range usersFeeds {
		fmt.Printf("* %s: %s - %s\n", usersFeed.UserName, usersFeed.Url, usersFeed.Name)
	}

	return nil
}
