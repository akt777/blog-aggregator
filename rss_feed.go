package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
    "strings"

	"github.com/akt777/blog-aggregator/internal/database"
	"github.com/akt777/blog-aggregator/internal/rss"
	"github.com/google/uuid"
)

func fetchFeed(ctx context.Context, feedURL string) (*rss.RSSFeed, error) {
    return rss.FetchFeed(ctx, feedURL)
}

func scrapeFeeds(s *state) {
    feed, err := s.db.GetNextFeedToFetch(context.Background())
    if err != nil {
        fmt.Println("Couldn't get next feeds to fetch", err)
        return
    }
    fmt.Println("Found a feed to fetch!")
    scrapeFeed(s, feed)
}


// function fetches the next feed to be displayed
// based on a specific time interval
// considers the last_fetched_at field to select the oldest/null feed
// updates the feed's last fetched at time
func scrapeFeed(s *state, f database.Feed) error {
    feed, err := fetchFeed(context.Background(), f.Url)
    if err != nil {
        return err
    }
    if err := s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
        ID: f.ID,
        UpdatedAt: time.Now(),
        LastFetchedAt: sql.NullTime{
            Time: time.Now(),
            Valid: true,
        },
    }); err != nil {
        return err
    }
    
    for i := range feed.Channel.Items {
        id := uuid.New()
        publishedAt := sql.NullTime{}
        if t, err := time.Parse(time.RFC1123Z, feed.Channel.Items[i].PubDate); err == nil {
            publishedAt = sql.NullTime{
                Time:  t,
                Valid: true,
            }
        }
        _, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
            ID: id,
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
            Title: feed.Channel.Items[i].Title,
            Url: feed.Channel.Items[i].Link,
            Description: sql.NullString{
                String: feed.Channel.Items[i].Description,
                Valid:  true,
            },
            PublishedAt: publishedAt,
            FeedID: f.ID,
        })
        if err != nil {
            if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
                continue 
            }
            fmt.Printf("Couldn't create post: %v", err)  // Log other errors
            continue
        }
    }
    return nil
}