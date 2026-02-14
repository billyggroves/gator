package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/billyggroves/gator/internal/database"

	"github.com/google/uuid"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>\n", cmd.Name)
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("Feed %s not found\n", cmd.Args[0])
	}

	rf := database.RemoveFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	resp, err := s.db.RemoveFollow(context.Background(), rf)
	if err != nil {
		return fmt.Errorf("Follow failed")
	}

	fmt.Printf("%v: User: %s is no longer following %s\n", resp, user.Name, feed.Name)

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>\n", cmd.Name)
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("Feed %s not found\n", cmd.Args[0])
	}

	ff := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), ff)
	if err != nil {
		return fmt.Errorf("Follow failed")
	}

	fmt.Printf("User: %s is now following %s\n", follow.UserName, follow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Could not and any follows for User: %s\n", s.cfg.Current_user)
	}

	for _, follow := range follows {
		fmt.Printf("Feed: %s   User: %s\n", follow.FeedName, follow.UserName)
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>\n", cmd.Name)
	}
	name := cmd.Args[0]
	url := cmd.Args[1]

	new_feed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), new_feed)
	if err != nil {
		fmt.Printf("Error creating feed: %s\n", err)
		return err
	}

	fmt.Printf("Feed: %s has been added\n", feed.Name)

	ff := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), ff)
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Printf("%s is now following %s\n", follow.UserName, follow.FeedName)

	return nil
}

func handlerPrintFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println(feed.Feed + ": " + feed.Link + " User: " + feed.User.String)
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.Args) != 0 {
		limit, err = strconv.Atoi(cmd.Args[0])

	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}

	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Println("Posts: ")

	for _, post := range posts {
		fmt.Println("  - " + post.Title)
		fmt.Println("       - " + post.Url + "\n")
	}
	fmt.Println("")

	return nil
}
