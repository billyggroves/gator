package main

import (
	"context"
	"fmt"
	"time"

	"github.com/billyggroves/gator/internal/database"

	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	user, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("couldn't get current user: %w", err)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User switched successfully!")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	new_user := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	}

	user, err := s.db.CreateUser(context.Background(), new_user)
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}
	fmt.Printf("User %s successfully!\n", user.Name)

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User %s set successfully!\n", user.Name)

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.RemoveUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error removing users: %w", err)
	}
	fmt.Println("Users were successfully removed")
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	names, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error retrieving users: %w", err)
	}
	for _, name := range names {
		if name == s.cfg.Current_user {
			fmt.Printf(" * %s (current)\n", name)
		} else {
			fmt.Printf(" * %s\n", name)
		}
	}
	return nil
}
