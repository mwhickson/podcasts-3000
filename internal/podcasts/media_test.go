package podcasts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPurgeCacheScopes(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title) VALUES('https://example.test/feed','Example')`)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, _ := result.LastInsertId()
	result, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "one", "One", "https://example.test/one.mp3")
	if err != nil {
		t.Fatal(err)
	}
	episodeID, _ := result.LastInsertId()
	cachePath := filepath.Join(dir, "media", "one.mp3")
	if err := os.WriteFile(cachePath, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`UPDATE episodes SET local_cache_path=?,is_downloaded=1 WHERE id=?`, cachePath, episodeID); err != nil {
		t.Fatal(err)
	}
	if err := store.PurgeCache(context.Background(), "episode", episodeID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Fatalf("cache file still exists, stat error: %v", err)
	}
	var downloaded int
	if err := store.DB().QueryRow(`SELECT is_downloaded FROM episodes WHERE id=?`, episodeID).Scan(&downloaded); err != nil {
		t.Fatal(err)
	}
	if downloaded != 0 {
		t.Fatalf("is_downloaded = %d, want 0", downloaded)
	}
}

func TestUnsubscribeRemovesPodcastAndCacheFiles(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title) VALUES('https://example.test/unsubscribe','Unsubscribe me')`)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, _ := result.LastInsertId()
	result, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "episode", "Episode", "https://example.test/audio.mp3")
	if err != nil {
		t.Fatal(err)
	}
	episodeID, _ := result.LastInsertId()
	cachePath := filepath.Join(dir, "media", "episode.mp3")
	partialPath := cachePath + ".part"
	for _, path := range []string{cachePath, partialPath} {
		if err := os.WriteFile(path, []byte("audio"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.DB().Exec(`UPDATE episodes SET local_cache_path=?,is_downloaded=1 WHERE id=?`, cachePath, episodeID); err != nil {
		t.Fatal(err)
	}
	if err := store.Unsubscribe(context.Background(), podcastID); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{cachePath, partialPath} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("cache file %q still exists, stat error: %v", path, err)
		}
	}
	var count int
	if err := store.DB().QueryRow(`SELECT COUNT(*) FROM podcasts WHERE id=?`, podcastID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("podcast count = %d, want 0", count)
	}
	if err := store.DB().QueryRow(`SELECT COUNT(*) FROM episodes WHERE id=?`, episodeID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("episode count = %d, want 0", count)
	}
}

func newTestStoreWithEpisode(t *testing.T, audioURL, customUA string) (*Store, int64, int64) {
	t.Helper()
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title,custom_user_agent) VALUES(?,?,?)`, "https://example.test/feed.xml", "Example", customUA)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	result, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "episode-1", "Episode 1", audioURL)
	if err != nil {
		t.Fatal(err)
	}
	episodeID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return store, podcastID, episodeID
}

func TestDownloadUsesCustomUserAgentAndNotifiesCompletion(t *testing.T) {
	var gotUA string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("audio-bytes"))
	}))
	defer server.Close()

	const customUA = "Podcasts3000-Test/1.0"
	store, _, episodeID := newTestStoreWithEpisode(t, server.URL+"/audio.mp3", customUA)
	completed := make(chan int64, 1)
	store.SetDownloadListener(func(id int64) { completed <- id })

	if err := store.Download(context.Background(), episodeID); err != nil {
		t.Fatal(err)
	}
	if gotUA != customUA {
		t.Fatalf("User-Agent = %q, want %q", gotUA, customUA)
	}
	select {
	case id := <-completed:
		if id != episodeID {
			t.Fatalf("download notification = %d, want %d", id, episodeID)
		}
	case <-time.After(time.Second):
		t.Fatal("download completion listener was not called")
	}

	var path string
	var downloaded int
	if err := store.DB().QueryRow(`SELECT local_cache_path,is_downloaded FROM episodes WHERE id=?`, episodeID).Scan(&path, &downloaded); err != nil {
		t.Fatal(err)
	}
	if downloaded != 1 || path == "" {
		t.Fatalf("download state = (%q,%d), want (path,1)", path, downloaded)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "audio-bytes" {
		t.Fatalf("cached data = %q, err=%v", data, err)
	}
	if _, err := os.Stat(path + ".part"); !os.IsNotExist(err) {
		t.Fatalf("partial file still exists, stat error: %v", err)
	}
}

func TestDownloadFailureLeavesNoCachedFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	store, _, episodeID := newTestStoreWithEpisode(t, server.URL+"/audio.mp3", "")
	if err := store.Download(context.Background(), episodeID); err == nil {
		t.Fatal("Download succeeded for failing enclosure")
	}
	entries, err := os.ReadDir(store.cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("cache directory contains %d entries after failed download", len(entries))
	}
	var downloaded int
	if err := store.DB().QueryRow(`SELECT is_downloaded FROM episodes WHERE id=?`, episodeID).Scan(&downloaded); err != nil {
		t.Fatal(err)
	}
	if downloaded != 0 {
		t.Fatalf("is_downloaded = %d, want 0", downloaded)
	}
}

func TestGetAudioSourcePrefersCachedCopy(t *testing.T) {
	audio := "https://example.test/stream.mp3"
	store, _, episodeID := newTestStoreWithEpisode(t, audio, "")
	cachePath := filepath.Join(store.cacheDir, cacheName(episodeID, audio))
	if err := os.WriteFile(cachePath, []byte("cached"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`UPDATE episodes SET local_cache_path=?,is_downloaded=1 WHERE id=?`, cachePath, episodeID); err != nil {
		t.Fatal(err)
	}
	notifications := make(chan int64, 1)
	store.SetDownloadListener(func(id int64) { notifications <- id })

	source, err := store.GetAudioSource(context.Background(), episodeID, "http://media.test")
	if err != nil {
		t.Fatal(err)
	}
	if want := "http://media.test/media/" + filepath.Base(cachePath); source != want {
		t.Fatalf("GetAudioSource() = %q, want %q", source, want)
	}
	select {
	case id := <-notifications:
		t.Fatalf("unexpected download notification for episode %d", id)
	default:
	}
}

func TestGetAudioSourceFallsBackToRemoteThenUsesCache(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("downloaded"))
	}))
	defer server.Close()

	audio := server.URL + "/audio.mp3"
	store, _, episodeID := newTestStoreWithEpisode(t, audio, "")
	notifications := make(chan int64, 1)
	store.SetDownloadListener(func(id int64) { notifications <- id })

	source, err := store.GetAudioSource(context.Background(), episodeID, "http://media.test")
	if err != nil {
		t.Fatal(err)
	}
	if source != audio {
		t.Fatalf("initial source = %q, want remote %q", source, audio)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		var downloaded int
		if err := store.DB().QueryRow(`SELECT is_downloaded FROM episodes WHERE id=?`, episodeID).Scan(&downloaded); err != nil {
			t.Fatal(err)
		}
		if downloaded == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("background download did not complete")
		}
		time.Sleep(10 * time.Millisecond)
	}
	localSource, err := store.GetAudioSource(context.Background(), episodeID, "http://media.test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(localSource, "http://media.test/media/") {
		t.Fatalf("local source = %q, want loopback media URL", localSource)
	}
	select {
	case id := <-notifications:
		if id != episodeID {
			t.Fatalf("download notification = %d, want %d", id, episodeID)
		}
	default:
		t.Fatal("missing download completion notification")
	}
}

func TestServeMediaSupportsRangeRequests(t *testing.T) {
	store, _, _ := newTestStoreWithEpisode(t, "https://example.test/audio.mp3", "")
	path := filepath.Join(store.cacheDir, "range.mp3")
	if err := os.WriteFile(path, []byte("01234567"), 0o644); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/media/range.mp3", nil)
	req.Header.Set("Range", "bytes=2-5")
	recorder := httptest.NewRecorder()
	store.ServeMedia(recorder, req)
	if recorder.Code != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206", recorder.Code)
	}
	if got := recorder.Header().Get("Accept-Ranges"); got != "bytes" {
		t.Fatalf("Accept-Ranges = %q, want bytes", got)
	}
	if got := recorder.Header().Get("Content-Range"); got != "bytes 2-5/8" {
		t.Fatalf("Content-Range = %q", got)
	}
	if got := recorder.Body.String(); got != "2345" {
		t.Fatalf("body = %q, want 2345", got)
	}
}

func TestPurgeCachePodcastAndAllScopes(t *testing.T) {
	store, podcastID, episodeID := newTestStoreWithEpisode(t, "https://example.test/one.mp3", "")
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title) VALUES(?,?)`, "https://example.test/other.xml", "Other")
	if err != nil {
		t.Fatal(err)
	}
	otherPodcastID, _ := result.LastInsertId()
	result, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, otherPodcastID, "other", "Other", "https://example.test/two.mp3")
	if err != nil {
		t.Fatal(err)
	}
	otherEpisodeID, _ := result.LastInsertId()
	paths := map[int64]string{
		episodeID:      filepath.Join(store.cacheDir, "one.mp3"),
		otherEpisodeID: filepath.Join(store.cacheDir, "two.mp3"),
	}
	for id, path := range paths {
		if err := os.WriteFile(path, []byte("audio"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := store.DB().Exec(`UPDATE episodes SET local_cache_path=?,is_downloaded=1 WHERE id=?`, path, id); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.PurgeCache(context.Background(), "podcast", podcastID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(paths[episodeID]); !os.IsNotExist(err) {
		t.Fatalf("podcast cache file still exists, stat error: %v", err)
	}
	if _, err := os.Stat(paths[otherEpisodeID]); err != nil {
		t.Fatalf("unrelated cache file was removed: %v", err)
	}
	if err := store.PurgeCache(context.Background(), "all", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(paths[otherEpisodeID]); !os.IsNotExist(err) {
		t.Fatalf("remaining cache file still exists, stat error: %v", err)
	}
	if err := store.PurgeCache(context.Background(), "unknown", 0); err == nil {
		t.Fatal("PurgeCache accepted an unknown scope")
	}
}

func TestSaveProgressCompletionPurgesCache(t *testing.T) {
	store, _, episodeID := newTestStoreWithEpisode(t, "https://example.test/audio.mp3", "")
	path := filepath.Join(store.cacheDir, "complete.mp3")
	if err := os.WriteFile(path, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`UPDATE episodes SET local_cache_path=?,is_downloaded=1 WHERE id=?`, path, episodeID); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProgress(context.Background(), episodeID, 100, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("cache file still exists after completion, stat error: %v", err)
	}
	var completed, downloaded int
	var localPath string
	if err := store.DB().QueryRow(`SELECT ps.is_completed,e.is_downloaded,COALESCE(e.local_cache_path,'') FROM playback_state ps JOIN episodes e ON e.id=ps.episode_id WHERE e.id=?`, episodeID).Scan(&completed, &downloaded, &localPath); err != nil {
		t.Fatal(err)
	}
	if completed != 1 || downloaded != 0 || localPath != "" {
		t.Fatalf("completed state = (%d,%d,%q), want (1,0,'')", completed, downloaded, localPath)
	}
}

func TestMarkPodcastPlayedMarksAllEpisodes(t *testing.T) {
	store, podcastID, episodeID := newTestStoreWithEpisode(t, "https://example.test/one.mp3", "")
	result, err := store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "two", "Episode 2", "https://example.test/two.mp3")
	if err != nil {
		t.Fatal(err)
	}
	otherEpisodeID, _ := result.LastInsertId()
	if err := store.MarkPodcastPlayed(context.Background(), podcastID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.DB().QueryRow(`SELECT COUNT(*) FROM playback_state WHERE episode_id IN (?,?) AND is_completed=1`, episodeID, otherEpisodeID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("completed episodes = %d, want 2", count)
	}
}
