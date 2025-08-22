package commands

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"os"
	"time"

	"github.com/elithsar/rss-feed/internal/database"
	"github.com/elithsar/rss-feed/internal/rss"
)

func AggCommand(state *State, cmd Command, timeBetweenRequests time.Duration) error {
	fmt.Printf("Collecting feeds every %s...\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(state)
	}
}

func scrapeFeeds(state *State) error {
	feed, err := state.Db.GetNextFeedToFetch(context.Background())

	if err != nil {
		fmt.Printf("could not get next feed to fetch: %v\n", err)
		os.Exit(1)
	}

	state.Db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID:            feed.ID,
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
	})

	rssFeed, err := rss.FetchFeed(context.Background(), feed.Url)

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
