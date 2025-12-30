package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/akt777/blog-aggregator/internal/database"
	"github.com/google/uuid"
)

// login command handler function
// it handles success or failure of user login
func handlerLogin(s *state, c command) error {
	// use the state's config to set up the user to the given username
	if len(c.args) != 1 {
		return fmt.Errorf("username is required")
	}
	_, err := s.db.GetUser(context.Background(), c.args[0])
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user does not exist")
		}
		return err
	}
	err = s.cfg.SetUser(c.args[0])
	if err != nil {
		return fmt.Errorf("error in SetUSer(): %v", err)
	}
	fmt.Println("User setup completed successfully!")
	return nil
}

// register command handler function
// creates a user record in the db users
func handlerRegister(s *state, c command) error {
	if len(c.args) != 1 {
		return fmt.Errorf("username is required")
	}
	_, err := s.db.GetUser(context.Background(), c.args[0])
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			id := uuid.New()
			user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
				ID: id,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				Name: c.args[0],
			})
			if err != nil {
				return err
			}
			if err := s.cfg.SetUser(c.args[0]); err != nil {
				return err
			}
			fmt.Println("user was created")
			fmt.Println(user)
		} else {
			return err
		}
	} else {
		return fmt.Errorf("user already exists")
	}
	return nil
}

// reset command handler function
// deletes all records from the users table
func handlerReset(s *state, c command) error {
	if err := s.db.ResetDB(context.Background()); err != nil {
		return err
	}
	fmt.Println("users table reset successfully")
	return nil
}

// users command handler function
// prints all the users in the db
// marks the current user as (current)
func handlerUsers(s *state, c command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return nil
	}
	for _, val := range users {
		if val.Name == s.cfg.CurrentUser {
			fmt.Printf("* %s (current)\n", val.Name)
		} else {
			fmt.Printf("* %s\n", val.Name)
		}
	}
	return nil
}
