# Changelog

## Unreleased

- Added pure-Go SQLite storage with WAL, foreign keys, busy timeout, and normalized podcast schema.
- Added RSS/Atom subscription refresh, OPML import/export, explicit User-Agent handling, and iTunes search.
- Added safe media downloads with `.part` files and atomic handoff, HTTP range serving, cache purge, and playback persistence.
- Added favorites, notes, a small HTTP bridge, and a vanilla HTML/CSS/JavaScript interface.
- Fixed Wails IPC binding resolution for the `podcasts.App` package namespace and added tagged runtime smoke checks.
- Added iTunes podcast search and direct subscribe results.
- Added OPML import/export controls, episode starring and notes, and all/podcast/episode cache purge controls.
- Refined the Wails UI with isolated search results, compact episode actions, native OPML dialogs, artwork headers, and a fixed player bar.
- Added podcast unsubscribe actions that remove the subscription and all associated cached and partial media files.
- Fixed the empty-library state after removing the final podcast.
- Replaced browser alerts and confirmations with native Wails message dialogs.
- Fixed affirmative responses from native confirmation dialogs on Linux.
- Hardened feed loading for missing fields and SQLite date values.
- Converted HTML podcast and episode descriptions to readable plain text.
- Restored the last played episode and saved playback position when starting the application or switching episodes.
- Added sticky episode search, unplayed filtering, and name/publication-date sorting controls.
- Added a persistent status bar for progress, success, and failure feedback.
- Added episode publication dates, durations, and played-state controls.
- Populate episode durations from `itunes:duration` and confirm them from playback metadata.
- Prevent startup playback restoration from automatically starting audio.
- Added focused tests for downloads, range serving, cache purge scopes, playback completion, feed refresh, Atom parsing, date and duration parsing, OPML nesting, iTunes search, and SQLite pragmas.
- Added a download-complete event so remote playback switches to the cached file without losing position or play state.
- Wired the podcast settings dialog for per-podcast User-Agent overrides and added per-feed refresh plus clipboard copy actions for feed and audio enclosure URLs.
- Fixed Atom root title and subtitle parsing and support for RFC-822 dates with unpadded days.
- Replaced card-style layout with a compact, traditional desktop interface: dense podcast and episode rows, small icon actions, and neutral toolbars.
- Added light and dark themes with a persisted toggle and system-preference fallback.
- Preserved every existing action behind compact icon buttons with tooltips and accessible labels.
- Aligned episode rows into a fixed table-like grid with a header row and compacted the sort dropdown.
- Increased the interface font size and made podcast descriptions expandable in place.
- Made subscription and iTunes search forms fill the sidebar width.
- Fixed saved playback positions being overwritten with zero on startup and during the remote-to-local download handoff.
- Silenced the WebKitGTK GC signal-handler override warning on Linux.
- Reduced startup `SQLITE_BUSY` failures by applying busy timeout and foreign-key pragmas to every SQLite connection.
- Added a per-podcast reset that marks every episode unplayed and clears its saved position.
- Added episode checkboxes with select-all, clear-selection, and bulk mark-played/mark-unplayed actions. Bulk mark-played purges cached media for the selected episodes, matching the single-episode action.
