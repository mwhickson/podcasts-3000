package podcasts

import (
	"context"
	"net/http"
	"net/http/httptest"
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
		_, _ = w.Write([]byte(`{"results":[{"feedUrl":"https://example.test/feed.xml","collectionName":"Example","collectionDescription":"Description","artworkUrl600":"https://example.test/art.jpg"},{"collectionName":"No feed"}]}`))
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
