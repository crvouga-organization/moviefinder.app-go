package tmdbAPI

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

type Fixture struct {
	tmdbAPI *Client
}

func NewFixture(t *testing.T) *Fixture {
	t.Helper()
	if os.Getenv("MOVIEFINDER_LIVE_TMDB") == "1" {
		client, err := NewFromEnv(slog.Default())
		if err != nil {
			t.Fatal(err)
		}
		return &Fixture{tmdbAPI: client}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer fixture" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/configuration":
			fmt.Fprint(w, `{"images":{"base_url":"http://example.org/","secure_base_url":"https://example.org/","backdrop_sizes":["original"],"logo_sizes":["original"],"poster_sizes":["original"],"profile_sizes":["original"]}}`)
		case "/discover/movie":
			if r.URL.Query().Get("page") != "1" {
				http.Error(w, "missing page", 400)
				return
			}
			fmt.Fprint(w, `{"page":1,"total_pages":1,"total_results":1,"results":[{"id":7,"title":"Fixture"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := New("fixture", slog.Default())
	client.BaseURL = server.URL
	return &Fixture{tmdbAPI: client}
}
