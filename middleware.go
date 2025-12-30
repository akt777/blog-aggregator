package main

import (
	"context"
	"github.com/akt777/blog-aggregator/internal/database"
) 

// middleware function to make sure only logged in
// users are able to execute specific command
func middlewareLoggedIn(handler func(s *state, c command, u database.User) error) func(s *state, c command) error {
	return func(s *state, c command) error{
		usr, err := s.db.GetUser(context.Background(), s.cfg.CurrentUser)
		if err != nil {
			return err
		}
		return handler(s, c, usr)
	}
}