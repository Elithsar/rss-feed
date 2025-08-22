package commands

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/elithsar/rss-feed/internal/database"
)

func BrowseCommand(state *State, cmd Command, user database.User) error {
	limit := 2

	if len(cmd.Arguments) == 1 {
		l, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil || limit < 1 {
			fmt.Println("limit must be a positive integer")
			os.Exit(1)
		}
		limit = l
	}

	posts, err := state.Db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		Name:  user.Name,
		Limit: int32(limit),
	})
	if err != nil {
		fmt.Printf("could not get posts: %v\n", err)
		os.Exit(1)
	}

	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("Link: %s\n", post.Url)

		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		} else {
			fmt.Printf("Description: (no description)\n")
		}

		if post.PublishedAt.Valid {
			fmt.Printf("Published At: %s\n", post.PublishedAt.Time.Format(time.DateTime))
		} else {
			fmt.Printf("Published At: (unknown)\n")
		}

		fmt.Printf("Feed ID: %s\n", post.FeedID)
		fmt.Println()
	}

	return nil
}
