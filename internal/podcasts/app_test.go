package podcasts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsAffirmativeDialogResponse(t *testing.T) {
	tests := map[string]bool{
		"Yes":     true,
		"OK":      true,
		"Ok":      true,
		" yes ":   true,
		"No":      false,
		"Cancel":  false,
		"":        false,
		"Unknown": false,
	}
	for response, want := range tests {
		if got := isAffirmativeDialogResponse(response); got != want {
			t.Errorf("isAffirmativeDialogResponse(%q) = %t, want %t", response, got, want)
		}
	}
}

func TestSearchITunesUsesExplicitUserAgentAndFiltersResults(t *testing.T) {
	var gotUA, gotTerm string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotTerm = r.URL.Query().Get("term")
		if r.URL.Query().Get("media") != "podcast" || r.URL.Query().Get("entity") != "podcast" {
			t.Errorf("unexpected iTunes query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"feedUrl":"https://example.test/feed.xml","collectionName":"Example","collectionDescription":"Description","artworkUrl600":"https://example.test/art.jpg","artistName":"Example Artist","primaryGenreName":"Technology","trackCount":12,"releaseDate":"2024-05-06T07:08:09Z"},{"collectionName":"No feed"}]}`))
	}))
	defer server.Close()

	results, err := searchITunes(context.Background(), server.URL, "science & nature")
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != DefaultUserAgent {
		t.Fatalf("User-Agent = %q, want %q", gotUA, DefaultUserAgent)
	}
	if gotTerm != "science & nature" {
		t.Fatalf("term = %q, want escaped query", gotTerm)
	}
	if len(results) != 1 || results[0].FeedURL != "https://example.test/feed.xml" || results[0].Title != "Example" {
		t.Fatalf("results = %#v", results)
	}
	result := results[0]
	if result.ArtistName != "Example Artist" || result.PrimaryGenre != "Technology" || result.TrackCount != 12 {
		t.Fatalf("search metadata = %#v", result)
	}
	if result.ReleaseDate == nil || result.ReleaseDate.Format("2006-01-02") != "2024-05-06" {
		t.Fatalf("release date = %v, want 2024-05-06", result.ReleaseDate)
	}
}

func TestThemePreferencePersistsAndRejectsInvalidValues(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "podcasts.db")
	mediaDir := filepath.Join(dir, "media")
	store, err := OpenStore(dbPath, mediaDir)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{Store: store}

	theme, err := app.GetTheme()
	if err != nil || theme != "" {
		t.Fatalf("initial theme = %q, err=%v, want empty", theme, err)
	}
	if err = app.SetTheme("dark"); err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = OpenStore(dbPath, mediaDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app = &App{Store: store}
	theme, err = app.GetTheme()
	if err != nil || theme != "dark" {
		t.Fatalf("theme after restart = %q, err=%v, want dark", theme, err)
	}
	if err = app.SetTheme("sepia"); err == nil {
		t.Fatal("invalid theme was accepted")
	}
	theme, err = app.GetTheme()
	if err != nil || theme != "dark" {
		t.Fatalf("theme after invalid save = %q, err=%v, want dark", theme, err)
	}
}

func TestSearchITunesRejectsEmptyQueryAndHTTPErrors(t *testing.T) {
	if _, err := searchITunes(context.Background(), "https://itunes.test", "  "); err == nil {
		t.Fatal("empty search query was accepted")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()
	_, err := searchITunes(context.Background(), server.URL, "query")
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("error = %v, want HTTP 502 error", err)
	}
}

func TestCopyToClipboardRejectsEmptyText(t *testing.T) {
	if err := (&App{}).CopyToClipboard("   "); err == nil {
		t.Fatal("empty clipboard text was accepted")
	}
}
