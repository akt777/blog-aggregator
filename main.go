package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/akt777/blog-aggregator/internal/config"
	_ "github.com/lib/pq"
	"github.com/akt777/blog-aggregator/internal/database"
)

func main() {
	// read the config file
	cfg, err := config.Read()
	if err != nil {
		fmt.Print(err)
		os.Exit(1)
	}
	// connect to postgres db
	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// update state with db using the created db connection
	dbQueries := database.New(db)
	// create state with config and db
	st := state {
		db: dbQueries,
		cfg: &cfg,
	}
	commands := commands {
		commandMap: make(map[string]func(*state, command)error),
	}
	// get user inputs
	args := os.Args
	if len(args) <= 1 {
		fmt.Println("not enough arguments were provided")
		os.Exit(1)
	}
	name := args[1]
	arguments := args[2:]
	cmd := command {
		name: name,
		args: arguments,
	}
	// Register a handler function for resgister command
	commands.Register("register", handlerRegister)

	// Register a handler function for the login command.
	commands.Register("login", handlerLogin)

	// Register a handler function for the reset command
	commands.Register("reset", handlerReset)

	// Register a handler function for the users command
	commands.Register("users", handlerUsers)

	// Register a handler function for the agg command
	commands.Register("agg", handlerAgg)

	// Register a handler function for the aggFeed command
	commands.Register("addfeed", middlewareLoggedIn(handlerAddFeed))

	// Register a handler function for the feeds command
	commands.Register("feeds", handlerFeeds)

	// Register a handler function for the follow command
	commands.Register("follow", middlewareLoggedIn(handlerFollow))

	// Register a handler function for the following command
	commands.Register("following", middlewareLoggedIn(handlerFollowing))

	// Register a handler function for the unfollow command
	commands.Register("unfollow", middlewareLoggedIn(handlerUnfollow))

	// Register a handler function for the browse command
	commands.Register("browse", middlewareLoggedIn(handlerBrowse))

	if err := commands.Run(&st, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}