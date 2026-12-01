package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kerokeroe/gator/internal/database"
)

type fakeStore struct {
	feeds []database.GetFeedsRow
	err   error
}

func (f fakeStore) GetFeeds(ctx context.Context) ([]database.GetFeedsRow, error) {
	return f.feeds, f.err
}

func TestGetFeedsOK(t *testing.T) {
	store := fakeStore{feeds: []database.GetFeedsRow{
		{FeedName: "Lane's Blog", Url: "https://wagslane.dev/index.xml", Username: "kero"},
	}}
	req := httptest.NewRequest("GET", "/feeds", nil)
	rec := httptest.NewRecorder()

	handleGetFeeds(store)(rec, req)

	if rec.Code != 200 {
		t.Errorf("got status %d, want 200", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), ("Lane's Blog")) {
		t.Errorf("got body %q, want it to contain %q", rec.Body.String(), "Lane's Blog")
	}
}

func TestGetFeedsDBErrror(t *testing.T) {
	store := fakeStore{err: errors.New("db down")}
	req := httptest.NewRequest("GET", "/feeds", nil)
	rec := httptest.NewRecorder()

	handleGetFeeds(store)(rec, req)

	if rec.Code != 500 {
		t.Errorf("got status %d, want 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), ("couldn't get feeds")) {
		t.Errorf("got body %q, want it to contain %q", rec.Body.String(), "couldn't get feeds")
	}
}
