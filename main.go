package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/billyggroves/gator/internal/config"
	"github.com/billyggroves/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("postgres", cfg.Db_url)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	dbQueries := database.New(db)

	s := state{
		dbQueries,
		&cfg,
	}

	cs := commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}

	cs.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cs.register("agg", handlerAgg)
	cs.register("browse", middlewareLoggedIn(handlerBrowse))
	cs.register("feeds", handlerPrintFeeds)
	cs.register("follow", middlewareLoggedIn(handlerFollow))
	cs.register("following", middlewareLoggedIn(handlerFollowing))
	cs.register("login", handlerLogin)
	cs.register("register", handlerRegister)
	cs.register("reset", handlerReset)
	cs.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cs.register("users", handlerListUsers)

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Missing command and/or arguments")
		os.Exit(1)
	}

	c := command{
		Name: args[1],
		Args: args[2:],
	}

	run_err := cs.run(&s, c)
	if run_err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.Current_user)
		if err != nil {
			return fmt.Errorf("couldn't get current user: %w", err)
		}

		return handler(s, cmd, user)
	}
}
