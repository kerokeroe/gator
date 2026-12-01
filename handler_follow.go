package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kerokeroe/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("url is needed")
	}

	userID := user.ID

	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	feedID := feed.ID
	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    userID,
		FeedID:    feedID,
	}
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Printf("%v, %v \n", feedFollow.FeedName, feedFollow.Username)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	userID := user.ID

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), userID)
	if err != nil {
		return err
	}
	for _, follow := range follows {
		fmt.Printf("%v \n", follow.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("feed urls is needed")
	}
	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	params := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	return s.db.DeleteFeedFollow(context.Background(), params)
}
