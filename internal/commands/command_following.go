package commands

import (
	"context"
	"fmt"
	"os"
)

func FollowingCommand(state *State, cmd Command) error {
	user, err := state.Db.GetUserByName(context.Background(), state.Cfg.CurrentUsername)
	if err != nil {
		fmt.Printf("could not find user: %v\n", err)
		os.Exit(1)
	}

	feed, err := state.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		fmt.Printf("could not find follower feeds: %v\n", err)
		os.Exit(1)
	}

	for _, f := range feed {
		fmt.Printf("* %s: %s - %s\n", f.UserName, f.FeedUrl, f.FeedName)
	}

	return nil
}
