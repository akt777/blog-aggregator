package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/akt777/blog-aggregator/internal/database"
	"github.com/google/uuid"
)

// agg command handler function
// calls the FetchFeed() function
// gets the feed from an RSS
func handlerAgg(s *state, c command) error {
	if len(c.args) < 1 {
		return fmt.Errorf("usage: agg <time_between_requests>")
	}
	t, err := time.ParseDuration(c.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %s\n", t.String())
	ticker := time.NewTicker(t)
	defer ticker.Stop()
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

// aggFeed command handler function
// creates a new feed record in the db
func handlerAddFeed(s *state, c command, usr database.User) error {
	if len(c.args) != 2 {
		return fmt.Errorf("feed name and url required")
	}
	id := uuid.New()

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: id,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: c.args[0],
		Url: c.args[1],
		UserID: usr.ID,
	})
	if err != nil {
		return err
	} 

	idff := uuid.New()
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: idff,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: usr.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Println(feed)
	return nil
}

// function handlerfeeds handles the feeds command
// displays a list of all the feeds from the database
// for the logged in user
func handlerFeeds(s *state, c command) error {
	feeds, err := s.db.ListFeeds(context.Background())
	if err != nil {
		return err
	}
	for i := range feeds {
		fmt.Printf("Name: %s\n", feeds[i].Name)
		fmt.Printf("Url: %s\n", feeds[i].Url)
		user, err := s.db.GetUserById(context.Background(), feeds[i].UserID)
		if err != nil {
			return err
		}
		fmt.Printf("UserName: %s\n", user.Name)
	}
	return nil
}

// function handles browse command
// returns a list of records based on the limit provided
func handlerBrowse(s *state, c command, usr database.User) error {
	limit := 2
	if len(c.args) == 1 {
		l, err := strconv.Atoi(c.args[0])
		if err != nil {
			return err
		}
		limit = l
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: usr.ID,
        Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for i := range posts {
		fmt.Printf("Title: %v\n", posts[i].Title)
		if posts[i].Description.Valid {
			fmt.Printf("Description: %s\n", posts[i].Description.String)
		} else {
			fmt.Println("Description: N/A")
		}
	}
	return nil
}