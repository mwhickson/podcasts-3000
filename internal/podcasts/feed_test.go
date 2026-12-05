package podcasts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFeed(t *testing.T) {
	data := []byte(`<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Example</title><description><![CDATA[<p>Desc &amp; details</p><p>More</p>]]></description><item><guid>one</guid><title>Episode one</title><description><![CDATA[<p>Shownotes</p><ul><li>One</li><li>Two</li></ul>]]></description><pubDate>Mon, 02 Jan 2023 15:04:05 +0000</pubDate><itunes:duration>1:02:03</itunes:duration><enclosure url="https://example.test/one.mp3"/></item></channel></rss>`)
	podcast, episodes, err := parseFeed(data)
	if err != nil || podcast.Title != "Example" || podcast.Description != "Desc & details\nMore" || len(episodes) != 1 || episodes[0].AudioURL != "https://example.test/one.mp3" || episodes[0].Description != "Shownotes\nOne\nTwo" || episodes[0].DurationSeconds != 3723 {
		t.Fatalf("unexpected parse result: %#v %#v %v", podcast, episodes, err)
	}
}

func TestFeedDetailsFetchesDescriptionAndLatestEpisodeDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != DefaultUserAgent {
			t.Errorf("User-Agent = %q, want %q", got, DefaultUserAgent)
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<rss><channel><title>Details podcast</title><description><![CDATA[<p>A &amp; B details</p>]]></description><item><guid>old</guid><title>Old</title><pubDate>Mon, 02 Jan 2023 15:04:05 +0000</pubDate><enclosure url="https://example.test/old.mp3"/></item><item><guid>new</guid><title>New</title><pubDate>Wed, 05 Jun 2024 09:08:07 +0000</pubDate><enclosure url="https://example.test/new.mp3"/></item></channel></rss>`))
	}))
	defer server.Close()
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	details, err := store.FeedDetails(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if details.Title != "Details podcast" || details.Description != "A & B details" || details.FeedURL != server.URL {
		t.Fatalf("feed details = %#v", details)
	}
	if details.ReleaseDate == nil || details.ReleaseDate.Format("2006-01-02") != "2024-06-05" {
		t.Fatalf("release date = %v, want 2024-06-05", details.ReleaseDate)
	}
}

func TestFeedDetailsRejectsInvalidURL(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err = store.FeedDetails(context.Background(), "not a feed url"); err == nil {
		t.Fatal("invalid feed URL was accepted")
	}
}

func TestHTMLToTextPreservesContentWithoutMarkup(t *testing.T) {
	got := htmlToText(`<div>Hello <strong>world</strong><br>5 &lt; 6</div>`)
	if got != "Hello world\n5 < 6" {
		t.Fatalf("htmlToText() = %q", got)
	}
}

func TestSubscribeUsesExplicitUserAgentAndPersistsState(t *testing.T) {
	var gotUA string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<rss><channel><title>Test</title><item><guid>g</guid><title>Episode</title><enclosure url="https://example.test/audio.mp3"/></item></channel></rss>`))
	}))
	defer server.Close()
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	podcast, err := store.Subscribe(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != DefaultUserAgent {
		t.Fatalf("User-Agent = %q", gotUA)
	}
	if podcast.ID == 0 {
		t.Fatal("expected persisted podcast ID")
	}
	if err = store.SaveProgress(context.Background(), 1, 42, false); err != nil {
		t.Fatal(err)
	}
	last, err := store.GetLastPlayed(context.Background())
	if err != nil || last.PositionSeconds != 42 {
		t.Fatalf("last played = %#v, err=%v", last, err)
	}
}

func TestOPMLRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}

	defer store.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<rss><channel><title>OPML podcast</title></channel></rss>`))
	}))
	defer server.Close()
	if _, err = store.Subscribe(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "feeds.opml")
	if err = store.ExportOPML(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestImportOPMLContinuesAfterFailedSubscription(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "unavailable", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`<rss><channel><title>Imported podcast</title></channel></rss>`))
	}))
	defer server.Close()
	path := filepath.Join(dir, "feeds.opml")
	opml := `<opml version="2.0"><body><outline type="rss" xmlUrl="` + server.URL + `/bad"/><outline type="rss" xmlUrl="` + server.URL + `/good"/></body></opml>`
	if err = os.WriteFile(path, []byte(opml), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := store.ImportOPMLResults(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Error == "" || results[1].Error != "" {
		t.Fatalf("unexpected import results: %#v", results)
	}
	podcasts, err := store.ListPodcasts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(podcasts) != 1 || podcasts[0].Title != "Imported podcast" {
		t.Fatalf("podcasts after import = %#v", podcasts)
	}
}

func TestListPodcastsReturnsEmptySliceWhenUnsubscribed(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	podcasts, err := store.ListPodcasts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if podcasts == nil {
		t.Fatal("ListPodcasts returned nil; Wails would serialize this as null")
	}
	if len(podcasts) != 0 {
		t.Fatalf("podcast count = %d, want 0", len(podcasts))
	}
}

func TestRefreshFeedsUsesCustomUserAgentAndUpsertsEpisodes(t *testing.T) {
	const firstFeed = `<rss><channel><title>Original title</title><item><guid>one</guid><title>Episode one</title><enclosure url="https://example.test/one.mp3"/></item></channel></rss>`
	const secondFeed = `<rss><channel><title>Updated title</title><item><guid>one</guid><title>Episode one updated</title><enclosure url="https://example.test/one-new.mp3"/></item><item><guid>two</guid><title>Episode two</title><enclosure url="https://example.test/two.mp3"/></item></channel></rss>`
	var gotUA string
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		gotUA = r.Header.Get("User-Agent")
		body := firstFeed
		if calls > 1 {
			body = secondFeed
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	podcast, err := store.Subscribe(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA != DefaultUserAgent {
		t.Fatalf("subscribe User-Agent = %q, want %q", gotUA, DefaultUserAgent)
	}
	const customUA = "Mozilla/5.0 Podcasts3000/9999.999.99"
	if err := store.SetPodcastUserAgent(context.Background(), podcast.ID, customUA); err != nil {
		t.Fatal(err)
	}
	if err := store.RefreshFeeds(context.Background(), podcast.ID); err != nil {
		t.Fatal(err)
	}
	if gotUA != customUA {
		t.Fatalf("refresh User-Agent = %q, want %q", gotUA, customUA)
	}
	podcasts, err := store.ListPodcasts(context.Background())
	if err != nil || len(podcasts) != 1 || podcasts[0].Title != "Updated title" || podcasts[0].CustomUserAgent != customUA {
		t.Fatalf("podcasts after refresh = %#v, err=%v", podcasts, err)
	}
	episodes, err := store.ListEpisodes(context.Background(), podcast.ID)
	if err != nil || len(episodes) != 2 {
		t.Fatalf("episodes after refresh = %#v, err=%v", episodes, err)
	}
	byGUID := map[string]Episode{}
	for _, episode := range episodes {
		byGUID[episode.GUID] = episode
	}
	if byGUID["one"].Title != "Episode one updated" || byGUID["one"].AudioURL != "https://example.test/one-new.mp3" {
		t.Fatalf("existing episode was not updated: %#v", byGUID["one"])
	}
	if byGUID["two"].Title != "Episode two" {
		t.Fatalf("new episode was not inserted: %#v", byGUID["two"])
	}
}

func TestParseFeedAtomEntries(t *testing.T) {
	data := []byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title>Atom Example</title><entry><id>atom-1</id><title>Atom episode</title><summary>Atom summary</summary><published>2024-02-03T04:05:06Z</published><link rel="enclosure" type="audio/mpeg" href="https://example.test/atom.mp3"/></entry></feed>`)
	podcast, episodes, err := parseFeed(data)
	if err != nil {
		t.Fatal(err)
	}
	if podcast.Title != "Atom Example" || len(episodes) != 1 {
		t.Fatalf("unexpected Atom parse result: %#v %#v", podcast, episodes)
	}
	episode := episodes[0]
	if episode.GUID != "atom-1" || episode.Title != "Atom episode" || episode.AudioURL != "https://example.test/atom.mp3" || episode.PubDate == nil {
		t.Fatalf("unexpected Atom episode: %#v", episode)
	}
}

func TestParseDurationValues(t *testing.T) {
	tests := map[string]int{
		"1:02:03": 3723,
		"90":      90,
		"0:45":    45,
		"bad":     0,
		"":        0,
	}
	for input, want := range tests {
		if got := parseDuration(input); got != want {
			t.Errorf("parseDuration(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestParseDateLayouts(t *testing.T) {
	tests := map[string]bool{
		"Mon, 02 Jan 2023 15:04:05 +0000": true,
		"2024-02-03T04:05:06Z":            true,
		"3 Feb 24 04:05 UTC":              true,
		"not a date":                      false,
		"":                                false,
	}
	for input, want := range tests {
		if got := parseDate(input) != nil; got != want {
			t.Errorf("parseDate(%q) present = %t, want %t", input, got, want)
		}
	}
}

func TestOPMLImportFlattensNestedOutlinesAndExportIncludesFeeds(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<rss><channel><title>Nested podcast</title></channel></rss>`))
	}))
	defer server.Close()

	path := filepath.Join(dir, "nested.opml")
	opml := `<opml version="2.0"><body><outline text="Groups"><outline text="News" title="News"><outline type="rss" xmlUrl="` + server.URL + `"/></outline></outline></body></opml>`
	if err := os.WriteFile(path, []byte(opml), 0o600); err != nil {
		t.Fatal(err)
	}
	results, err := store.ImportOPMLResults(context.Background(), path)
	if err != nil || len(results) != 1 || results[0].Error != "" {
		t.Fatalf("import results = %#v, err=%v", results, err)
	}
	exportPath := filepath.Join(dir, "exported.opml")
	if err := store.ExportOPML(context.Background(), exportPath); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), server.URL) {
		t.Fatalf("exported OPML does not contain feed URL: %s", data)
	}
}
