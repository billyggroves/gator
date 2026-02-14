package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/billyggroves/gator/internal/rss"

	"github.com/billyggroves/gator/internal/database"

	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("Usage: agg <time (i.e. 1s 1m 1h)>\n")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("Error parsing time: %w\n", err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func scrapeFeeds(s *state) error {
	fetch, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Unable to pull a feed to fetch\n")
	}

	fmt.Printf("Fetching feed %s\n\n", fetch.Name)

	err = s.db.MarkFeedFetched(context.Background(), fetch.ID)
	if err != nil {
		return fmt.Errorf("Unable to mark the fetched: %w\n", err)
	}

	feed, err := rss.FetchFeed(context.Background(), fetch.Url)
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Printf("Fetched feed %s\n\n", feed.Channel.Title)

	for _, item := range feed.Channel.Item {
		pubdate, err := parsePubDate(item.PubDate)
		if err != nil {
			fmt.Println("Error parsing pub date")
			continue
		}

		post := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: pubdate.UTC(),
			FeedID:      fetch.ID,
		}

		err = s.db.CreatePost(context.Background(), post)
		if err != nil {
			continue
		}

	}

	return nil
}

func parsePubDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)

	layouts := []string{
		time.RFC1123Z, // "Mon, 02 Jan 2006 15:04:05 -0700"
		time.RFC1123,  // "Mon, 02 Jan 2006 15:04:05 MST"
		time.RFC3339,  // "2006-01-02T15:04:05Z07:00" (Atom often)
		time.RFC3339Nano,
		"Mon, 02 Jan 2006 15:04:05 GMT",
		"02 Jan 2006 15:04:05 -0700",
	}

	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}
