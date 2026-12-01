package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/kerokeroe/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 0
	if len(cmd.args) < 1 {
		limit = 2
	} else {
		parsed, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = parsed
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
