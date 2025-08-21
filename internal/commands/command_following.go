package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/elithsar/rss-feed/internal/database"
)

func FollowingCommand(state *State, cmd Command, user database.User) error {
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
