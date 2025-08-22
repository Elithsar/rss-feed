package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/elithsar/rss-feed/internal/database"
)

func UnfollowCommand(state *State, cmd Command, user database.User) error {
	if len(cmd.Arguments) < 1 {
		fmt.Println("usage: unfollow <url>")
		os.Exit(1)
	}
	url := cmd.Arguments[0]
	feed, err := state.Db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		fmt.Printf("could not find feed: %v\n", err)
		os.Exit(1)
	}

	err = state.Db.DeleteFeedFollowByUserAndUrl(context.Background(), database.DeleteFeedFollowByUserAndUrlParams{
		Name: user.Name,
		Url:  feed.Url,
	})

	if err != nil {
		fmt.Printf("could not create feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Feed unfollowed successfully:\n")

	return nil
}
