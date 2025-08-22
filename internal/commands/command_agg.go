package commands

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/elithsar/rss-feed/internal/database"
	"github.com/elithsar/rss-feed/internal/rss"
	"github.com/google/uuid"
	"github.com/lib/pq"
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

	for _, item := range rssFeed.Channel.Item {
		pubDateParsed, err := time.Parse(time.RFC1123Z, item.PubDate)

		if err != nil {
			fmt.Printf("could not parse pubDate: %v\n", err)
			os.Exit(1)
		}

		_, err = state.Db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: pubDateParsed, Valid: true},
			FeedID:      feed.ID,
		})

		if err != nil {
			// Check duplicate key error code
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
				continue
			}
			fmt.Printf("could not create post: %v\n", err)
			os.Exit(1)
		}
	}

	return nil
}
