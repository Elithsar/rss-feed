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

func AddFeedCommand(state *State, cmd Command) error {
	if len(cmd.Arguments) < 2 {
		fmt.Println("usage: addfeed <name> <url>")
		os.Exit(1)
	}
	name := cmd.Arguments[0]
	url := cmd.Arguments[1]

	user, err := state.Db.GetUserByName(context.Background(), state.Cfg.CurrentUsername)
	if err != nil {
		fmt.Printf("could not find user: %v\n", err)
		os.Exit(1)
	}

	feed, err := state.Db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})

	if err != nil {
		fmt.Printf("could not create feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Feed created successfully:\n")
	fmt.Printf("ID: %s\n", feed.ID)
	fmt.Printf("Name: %s\n", html.EscapeString(feed.Name))
	fmt.Printf("URL: %s\n", feed.Url)
	fmt.Printf("User ID: %s\n", user.ID)
	fmt.Printf("Created At: %s\n", feed.CreatedAt.Format(time.RFC3339))
	fmt.Printf("Updated At: %s\n", feed.UpdatedAt.Format(time.RFC3339))

	followCmd := Command{
		Name:      "follow",
		Arguments: []string{url},
	}
	return FollowCommand(state, followCmd)
}
