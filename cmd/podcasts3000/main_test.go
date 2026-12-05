package main

import (
	"strings"
	"testing"
)

func TestEmbeddedFrontendUsesBoundPackageNamespace(t *testing.T) {
	index, err := frontend.ReadFile("frontend/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `src="/app.js"`) {
		t.Fatal("embedded index does not load app.js")
	}
	app, err := frontend.ReadFile("frontend/wailsjs/go/podcasts/App.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(app)
	if !strings.Contains(source, "globalThis.go?.podcasts?.App") {
		t.Fatal("frontend binding does not use the podcasts.App Wails namespace")
	}
	if strings.Contains(source, "globalThis.go?.main?.App") {
		t.Fatal("frontend binding still references the incorrect main.App namespace")
	}
	for _, method := range []string{"RefreshFeeds", "SetPodcastUserAgent", "CopyToClipboard", "MarkPodcastUnplayed", "MarkEpisodesPlayed", "MarkEpisodesUnplayed", "FeedDetails", "GetTheme", "SetTheme"} {
		if !strings.Contains(source, "export async function "+method) {
			t.Fatalf("frontend binding is missing App.%s", method)
		}
	}
	if !strings.Contains(string(index), `id="close-search"`) || !strings.Contains(string(index), `id="search-view"`) {
		t.Fatal("frontend is missing isolated search view controls")
	}
	if strings.Contains(string(index), `id="opml-path"`) {
		t.Fatal("frontend still exposes a raw OPML path input")
	}
	if !strings.Contains(string(index), `id="active-podcast"`) || !strings.Contains(string(index), `class="player"`) || !strings.Contains(string(index), `id="status-bar"`) {
		t.Fatal("frontend is missing artwork header, player, or status regions")
	}
	if !strings.Contains(string(index), `<footer id="window-footer">`) {
		t.Fatal("frontend is missing an in-flow window footer container")
	}
	if !strings.Contains(string(index), `id="episode-toolbar"`) || !strings.Contains(string(index), `id="unplayed-only"`) || !strings.Contains(string(index), `id="episode-sort"`) {
		t.Fatal("frontend is missing episode filtering and sorting toolbar controls")
	}
	if !strings.Contains(string(index), `id="pane-resizer"`) {
		t.Fatal("frontend is missing the resizable pane divider")
	}
	if !strings.Contains(string(index), `id="import-opml"`) || !strings.Contains(string(index), `id="export-opml"`) {
		t.Fatal("frontend is missing OPML controls")
	}
	if !strings.Contains(string(index), `id="settings"`) || !strings.Contains(string(index), `id="custom-ua"`) || !strings.Contains(string(index), `id="copy-feed-url"`) || !strings.Contains(string(index), `id="save-settings"`) {
		t.Fatal("frontend is missing wired podcast settings controls")
	}
	if !strings.Contains(string(index), `id="theme-toggle"`) {
		t.Fatal("frontend is missing the theme toggle")
	}
	css, err := frontend.ReadFile("frontend/style.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), `:root[data-theme="dark"]`) || !strings.Contains(string(css), "--accent") {
		t.Fatal("frontend stylesheet does not define light and dark theme variables")
	}
	if !strings.Contains(string(css), `#window-footer {
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;`) {
		t.Fatal("window footer is not a normal-flow sibling of the main panes")
	}
	if strings.Contains(string(css), `72px`) || strings.Contains(string(css), `bottom: 24px`) || strings.Contains(string(css), `position: fixed`) {
		t.Fatal("frontend still reserves space for fixed footer overlays")
	}
	app, err = frontend.ReadFile("frontend/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), `data-unsubscribe`) {
		t.Fatal("frontend is missing the podcast unsubscribe action")
	}
	if !strings.Contains(string(app), `(await App.ListPodcasts()) || []`) {
		t.Fatal("frontend does not normalize an empty podcast response")
	}
	if strings.Contains(string(app), "alert(") || strings.Contains(string(app), "confirm(") {
		t.Fatal("frontend still uses browser messageboxes")
	}
	for _, method := range []string{"Confirm"} {
		if !strings.Contains(string(app), "App."+method) {
			t.Fatalf("frontend does not use native App.%s dialog binding", method)
		}
	}
	if !strings.Contains(string(app), "App.GetLastPlayed") || !strings.Contains(string(app), "lastPlayed.positionSeconds") || !strings.Contains(string(app), "episode.positionSeconds") {
		t.Fatal("frontend does not restore saved episode playback positions")
	}
	if !strings.Contains(string(app), "App.GetAudioSource") || !strings.Contains(string(app), "loadedmetadata") {
		t.Fatal("frontend does not load episode audio and restore its position")
	}
	if !strings.Contains(string(app), "titleMatch") || !strings.Contains(string(app), "episode.isCompleted") || !strings.Contains(string(app), "pub-desc") {
		t.Fatal("frontend does not implement episode search, unplayed filtering, and publication sorting")
	}
	if !strings.Contains(string(app), "setStatus") || !strings.Contains(string(app), "Buffering episode") || !strings.Contains(string(app), "Loading episodes") {
		t.Fatal("frontend does not report action progress through the status bar")
	}
	if !strings.Contains(string(app), "data-played") || !strings.Contains(string(app), "formatDate") || !strings.Contains(string(app), "formatDuration") {
		t.Fatal("frontend does not display episode metadata or provide played-state controls")
	}
	if !strings.Contains(string(app), "App.UpdateDuration") || !strings.Contains(string(app), "audio.duration") {
		t.Fatal("frontend does not persist confirmed playback duration")
	}
	if !strings.Contains(string(app), "const failures = (results || []).filter((result) => result.error)") || !strings.Contains(string(app), "await loadPodcasts();") {
		t.Fatal("frontend does not refresh subscriptions or report per-feed OPML failures")
	}
	if !strings.Contains(string(app), "window.addEventListener(\"resize\"") || !strings.Contains(string(app), "setSidebarWidth") {
		t.Fatal("frontend does not update layout on resize or support pane resizing")
	}
	if !strings.Contains(string(app), "play(lastPlayed.id, Math.max(0, lastPlayed.positionSeconds || 0), false)") {
		t.Fatal("frontend restores startup playback without auto-starting")
	}
	if !strings.Contains(string(app), `if (!(await confirmAction("Unsubscribe and remove all downloaded episodes for this podcast?"))) return;`) {
		t.Fatal("unsubscribe action does not gate deletion on native confirmation")
	}
	if !strings.Contains(string(app), `data-refresh-podcast`) || !strings.Contains(string(app), `App.RefreshFeeds`) {
		t.Fatal("frontend is missing the per-feed refresh action")
	}
	if !strings.Contains(string(app), `data-settings-podcast`) || !strings.Contains(string(app), `App.SetPodcastUserAgent`) {
		t.Fatal("frontend is missing the podcast settings action")
	}
	if !strings.Contains(string(app), `data-copy-audio`) || !strings.Contains(string(app), `App.CopyToClipboard`) {
		t.Fatal("frontend is missing clipboard URL actions")
	}
	if !strings.Contains(string(app), `podcasts:download-complete`) || !strings.Contains(string(app), `Switched to local copy`) {
		t.Fatal("frontend does not handle completed-download handoff")
	}
	if !strings.Contains(string(app), `state.audioSource !== source`) {
		t.Fatal("frontend does not guard against stale metadata position restores")
	}
	if !strings.Contains(string(app), `const iconPaths`) || !strings.Contains(string(app), `icon-button`) {
		t.Fatal("frontend does not use compact icon actions")
	}
	if !strings.Contains(string(app), `const applyTheme`) || !strings.Contains(string(app), `podcasts3000.theme`) || !strings.Contains(string(app), `App.GetTheme`) || !strings.Contains(string(app), `App.SetTheme`) {
		t.Fatal("frontend does not persist the selected theme through the backend")
	}
	if !strings.Contains(string(app), `const restorePosition`) || !strings.Contains(string(app), `state.suppressProgress`) || !strings.Contains(string(app), `state.lastSavedPosition`) {
		t.Fatal("frontend does not guard saved playback positions from premature progress writes")
	}
	if !strings.Contains(string(index), `id="mark-selected-played" class="icon-button"`) || !strings.Contains(string(index), `id="mark-selected-unplayed" class="icon-button"`) || !strings.Contains(string(index), `id="clear-selection" class="icon-button"`) {
		t.Fatal("frontend is missing compact icon bulk played-state controls")
	}
	if !strings.Contains(string(app), `selectedEpisodeIDs`) || !strings.Contains(string(app), `data-select-episode`) || !strings.Contains(string(app), `select-all-episodes`) {
		t.Fatal("frontend does not support selecting episodes with checkboxes")
	}
	if !strings.Contains(string(app), `querySelectorAll(".episode-select")`) {
		t.Fatal("episode checkbox clicks are not handled on the label, so summary toggles can swallow them")
	}
	if !strings.Contains(string(app), `checkbox.onchange`) || !strings.Contains(string(app), `event.target === checkbox`) || !strings.Contains(string(app), `checkbox.click()`) {
		t.Fatal("episode checkboxes do not use native change events and label activation forwarding")
	}
	if strings.Contains(string(app), `checkbox.checked = !checkbox.checked`) {
		t.Fatal("episode checkbox handler still flips the native checked state a second time")
	}
	if !strings.Contains(string(css), `color-scheme: dark`) || !strings.Contains(string(css), `:root:not([data-theme="dark"]) .now-playing`) {
		t.Fatal("media player controls do not have improved light-theme contrast")
	}
	if !strings.Contains(string(app), `App.MarkEpisodesPlayed`) || !strings.Contains(string(app), `App.MarkEpisodesUnplayed`) {
		t.Fatal("frontend does not call bulk played-state bindings")
	}
	if !strings.Contains(string(app), `data-mark-podcast-unplayed`) || !strings.Contains(string(app), `App.MarkPodcastUnplayed`) {
		t.Fatal("frontend is missing the reset-podcast-unplayed action")
	}
	if strings.Contains(string(app), `data-note`) || strings.Contains(string(app), `data-save-note`) || strings.Contains(string(css), `.note-label`) {
		t.Fatal("frontend still exposes note-editing UI")
	}
	if !strings.Contains(source, "export async function SaveNote") {
		t.Fatal("removing note UI must keep the SaveNote binding available")
	}
	if !strings.Contains(string(app), `episodeColumns`) || !strings.Contains(string(css), `--episode-columns: 18px`) {
		t.Fatal("episode list does not use fixed aligned columns with a selection column")
	}
	if !strings.Contains(string(app), `class="podcast-description"`) || !strings.Contains(string(css), `.podcast-description[open]`) {
		t.Fatal("podcast description is not available in an expandable accordion")
	}
	if !strings.Contains(string(css), `sidebar-controls form input { flex: 2 1 0; }`) || !strings.Contains(string(css), `sidebar-controls form button { flex: 1 1 0; min-width: 84px; }`) {
		t.Fatal("sidebar subscription and search forms do not fill their containers")
	}
	if !strings.Contains(string(css), `font: 14px/1.4`) || !strings.Contains(string(css), `.episode-toolbar select`) {
		t.Fatal("frontend does not use the larger desktop font and compact sort control")
	}
	if !strings.Contains(string(app), `App.FeedDetails`) || !strings.Contains(string(app), `search-result-details`) || !strings.Contains(string(app), `searchDetailHTML`) {
		t.Fatal("iTunes search results do not expose expandable feed details")
	}
	if !strings.Contains(string(css), `.search-result-description`) || !strings.Contains(string(css), `.search-result-details summary`) {
		t.Fatal("iTunes search result details are not styled")
	}
}

func TestWebKitGCSignalSelection(t *testing.T) {
	t.Setenv("JSC_SIGNAL_FOR_GC", "")
	if got := webkitGCSignal(); got != webkitDefaultGCSignal {
		t.Fatalf("default signal = %d, want %d", got, webkitDefaultGCSignal)
	}
	t.Setenv("JSC_SIGNAL_FOR_GC", "31")
	if got := webkitGCSignal(); got != 31 {
		t.Fatalf("explicit signal = %d, want 31", got)
	}
	for _, value := range []string{"not-a-signal", "0", "-5"} {
		t.Setenv("JSC_SIGNAL_FOR_GC", value)
		if got := webkitGCSignal(); got != webkitDefaultGCSignal {
			t.Fatalf("signal for %q = %d, want %d", value, got, webkitDefaultGCSignal)
		}
	}
}
