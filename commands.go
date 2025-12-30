package main

import (
	"fmt"

	"github.com/akt777/blog-aggregator/internal/config"
	"github.com/akt777/blog-aggregator/internal/database"
)

// struct to store cli command and arguments
type command struct {
	name 	string
	args 	[]string
}

// struct to manage confugurations
type state struct {
	db		*database.Queries
	cfg 	*config.Config
}

// command struct to handle different commands
type commands struct {
	commandMap map[string]func(*state, command) error
}

// func runs a command given it's state
func (c *commands) Run(s *state, cmd command) error {
	f, ok := c.commandMap[cmd.name]
	if !ok {
		return fmt.Errorf("command does not exist: %v", cmd.name)
	}
	return f(s, cmd)
}

// func registers a new handler function for a given command name
func (c *commands) Register(name string, f func(*state, command)error) {
	c.commandMap[name] = f
}


