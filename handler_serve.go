package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/kerokeroe/gator/internal/database"
)

type feedsGetter interface {
	GetFeeds(ctx context.Context) ([]database.GetFeedsRow, error)
}

func handleGetFeeds(store feedsGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dbRow, err := store.GetFeeds(context.Background())
		if err != nil {
			http.Error(w, "couldn't get feeds", http.StatusInternalServerError)
			return
		}
		parsedRow, err := json.Marshal(dbRow)
		if err != nil {
			http.Error(w, "couldn't encode feeds", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(parsedRow)
	}
}
func handlerServe(s *state, cmd command) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /feeds", handleGetFeeds(s.db))
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		return err
	}
	return nil
}
