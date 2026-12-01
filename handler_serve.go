package main

import (
	"context"
	"encoding/json"
	"net/http"
)

func handleGetFeeds(s *state) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dbRow, err := s.db.GetFeeds(context.Background())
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
	mux.HandleFunc("GET /feeds", handleGetFeeds(s))
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		return err
	}
	return nil
}
