package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/kerokeroe/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit, err := parseLimit(cmd.args)
	if err != nil {
		return err
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}
	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}
	for _, post := range posts {
		if post.PublishedAt.Valid == true {
			fmt.Printf("%v\nPosted on: %v\n%v\n", post.Title, post.PublishedAt.Time.Format("Jan 2 2006, 15:04"), post.Url)
		} else {
			fmt.Printf("%v\nPosted on: unknown date\n%v\n", post.Title, post.Url)

		}
		fmt.Println("---------------------------")

	}

	return nil
}

func parseLimit(args []string) (int, error) {
	if len(args) == 0 {
		return 2, nil
	}
	num, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, err
	}
	if num >= 1 {
		return num, nil
	}
	return 0, errors.New("the number must be bigger than 0")
}
