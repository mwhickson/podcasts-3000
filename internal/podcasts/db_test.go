package podcasts

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestListEpisodesIncludesPlaybackAndFavoriteState(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title) VALUES('https://example.test/feed.xml','Example')`)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	result, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "episode-1", "Episode 1", "https://example.test/episode.mp3")
	if err != nil {
		t.Fatal(err)
	}
	episodeID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveProgress(context.Background(), episodeID, 15, false); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ToggleFavorite(context.Background(), episodeID); err != nil {
		t.Fatal(err)
	}
	episodes, err := store.ListEpisodes(context.Background(), podcastID)
	if err != nil {
		t.Fatal(err)
	}
	if len(episodes) != 1 || episodes[0].PositionSeconds != 15 || !episodes[0].IsFavorite {
		t.Fatalf("unexpected episode state: %#v", episodes)
	}
}

func TestListEpisodesAcceptsTextAndMissingDates(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	result, err := store.DB().Exec(`INSERT INTO podcasts(feed_url,title) VALUES('https://example.test/dates.xml','Dates')`)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url,pub_date) VALUES(?,?,?,?,?)`, podcastID, "dated", "Dated", "https://example.test/dated.mp3", "2024-01-02 03:04:05")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.DB().Exec(`INSERT INTO episodes(podcast_id,guid,title,audio_url,pub_date) VALUES(?,?,?,?,NULL)`, podcastID, "undated", "Undated", "https://example.test/undated.mp3")
	if err != nil {
		t.Fatal(err)
	}
	episodes, err := store.ListEpisodes(context.Background(), podcastID)
	if err != nil {
		t.Fatal(err)
	}
	if len(episodes) != 2 || episodes[0].PubDate == nil || episodes[1].PubDate != nil {
		t.Fatalf("unexpected dates: %#v", episodes)
	}
}

func TestOpenStoreConfiguresSQLitePragmas(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	var journalMode string
	var foreignKeys, busyTimeout int
	if err := store.DB().QueryRow(`PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if err := store.DB().QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if err := store.DB().QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" || foreignKeys != 1 || busyTimeout != 5000 {
		t.Fatalf("pragmas = (%q,%d,%d), want (wal,1,5000)", journalMode, foreignKeys, busyTimeout)
	}
}

func TestOpenStoreAppliesPragmasToEveryConnection(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	conns := make([]*sql.Conn, 4)
	for i := range conns {
		conn, err := store.DB().Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		conns[i] = conn
		defer conn.Close()
	}
	for i, conn := range conns {
		var foreignKeys, busyTimeout int
		if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
			t.Fatal(err)
		}
		if err := conn.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
			t.Fatal(err)
		}
		if foreignKeys != 1 || busyTimeout != 5000 {
			t.Fatalf("connection %d pragmas = (%d,%d), want (1,5000)", i, foreignKeys, busyTimeout)
		}
	}
}

func TestSaveProgressWaitsForConcurrentWriter(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	result, err := store.DB().ExecContext(ctx, `INSERT INTO podcasts(feed_url,title) VALUES('https://example.test/locked.xml','Locked')`)
	if err != nil {
		t.Fatal(err)
	}
	podcastID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	result, err = store.DB().ExecContext(ctx, `INSERT INTO episodes(podcast_id,guid,title,audio_url) VALUES(?,?,?,?)`, podcastID, "locked", "Locked", "https://example.test/locked.mp3")
	if err != nil {
		t.Fatal(err)
	}
	episodeID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	conn, err := store.DB().Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE episodes SET title='Writer lock' WHERE id=?`, episodeID); err != nil {
		t.Fatal(err)
	}

	commitErr := make(chan error, 1)
	go func() {
		time.Sleep(150 * time.Millisecond)
		commitErr <- tx.Commit()
	}()

	saveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := store.SaveProgress(saveCtx, episodeID, 42, false); err != nil {
		t.Fatalf("SaveProgress did not wait for concurrent writer: %v", err)
	}
	if err := <-commitErr; err != nil {
		t.Fatal(err)
	}

	episodes, err := store.ListEpisodes(ctx, podcastID)
	if err != nil {
		t.Fatal(err)
	}
	if len(episodes) != 1 || episodes[0].PositionSeconds != 42 {
		t.Fatalf("unexpected saved position: %#v", episodes)
	}
}

func TestListEpisodesReturnsEmptySlice(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(filepath.Join(dir, "podcasts.db"), filepath.Join(dir, "media"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	episodes, err := store.ListEpisodes(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if episodes == nil || len(episodes) != 0 {
		t.Fatalf("ListEpisodes = %#v, want non-nil empty slice", episodes)
	}
}
