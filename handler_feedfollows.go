package main

import (
	"context"
	"fmt"
	"time"

	"github.com/akt777/blog-aggregator/internal/database"
	"github.com/google/uuid"
)

// function handles the follow command
// Creates a new feed follow record in the db
func handlerFollow(s *state, c command, usr database.User) error {
	url := c.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	id := uuid.New()

	feedfollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: id,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: usr.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Println(feedfollow.FeedName)
	fmt.Println(feedfollow.UserName)
	return nil
}

// function handles the following command
// prints all the feeds for the logged in user
func handlerFollowing(s *state, c command, usr database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), usr.ID)
	if err != nil {
		return err
	}
	for i := range feeds {
		f, err := s.db.GetFeedByID(context.Background(), feeds[i].FeedID)
		if err != nil {
			return err
		}
		fmt.Println(f.Name)
	}
	return nil
}

// function handles the unfollow command
// deletes a feed follows record for a given feed
func handlerUnfollow(s *state, c command, usr database.User) error {
	/*
	Add a new unfollow command that accepts a feed's URL as an 
	argument and unfollows it for the current user. 
	This is, of course, a "logged in" command - use the new middleware.
	*/
	url := c.args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}
	if err := s.db.DeleteFeedFollowsById(context.Background(), database.DeleteFeedFollowsByIdParams{
		FeedID: feed.ID,
		UserID: usr.ID,
	}); err != nil {
		return err
	}
	return nil
}