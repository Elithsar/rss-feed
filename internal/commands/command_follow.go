package commands

import (
	"context"
	"fmt"
	"html"
	"os"
	"time"

	"github.com/elithsar/rss-feed/internal/database"
	"github.com/google/uuid"
)

func FollowCommand(state *State, cmd Command) error {
	if len(cmd.Arguments) < 1 {
		fmt.Println("usage: follow <url>")
		os.Exit(1)
	}
	url := cmd.Arguments[0]

	user, err := state.Db.GetUserByName(context.Background(), state.Cfg.CurrentUsername)
	if err != nil {
		fmt.Printf("could not find user: %v\n", err)
		os.Exit(1)
	}

	feed, err := state.Db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		fmt.Printf("could not find feed: %v\n", err)
		os.Exit(1)
	}

	rows, err := state.Db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		fmt.Printf("could not create feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Feed followed successfully:\n")
	fmt.Printf("User: %s\n", user.Name)
	fmt.Printf("Feed: %s\n", html.EscapeString(feed.Name))
	fmt.Printf("URL: %s\n", feed.Url)
	fmt.Printf("Created At: %s\n", rows.CreatedAt.Format(time.RFC3339))
	fmt.Printf("Updated At: %s\n", rows.UpdatedAt.Format(time.RFC3339))

	return nil
}
