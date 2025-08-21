package commands

import (
	"context"
	"fmt"
	"html"
	"os"

	"github.com/elithsar/rss-feed/internal/rss"
)

func AggCommand(state *State, cmd Command) error {
	url := "https://www.wagslane.dev/index.xml"

	rssFeed, err := rss.FetchFeed(context.Background(), url)

	if err != nil {
		fmt.Printf("could not fetch RSS feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Title: %s\n", html.EscapeString(rssFeed.Channel.Title))
	fmt.Printf("Description: %s\n", html.EscapeString(rssFeed.Channel.Description))
	fmt.Printf("Link: %s\n", rssFeed.Channel.Link)
	for _, item := range rssFeed.Channel.Item {
		fmt.Printf("Item Title: %s\n", html.EscapeString(item.Title))
		fmt.Printf("Item Link: %s\n", item.Link)
		fmt.Printf("Item Description: %s\n", html.EscapeString(item.Description))
		fmt.Printf("Item PubDate: %s\n", item.PubDate)
		fmt.Println()
	}

	return nil
}
