# Development Log

## 2026-11-03

- Read `SCARS.md` before implementation and followed its storage, media, and User-Agent constraints.
- Implemented Phase 1: schema migrations, RSS/Atom parsing, subscription refresh, OPML support, iTunes lookup, and tests.
- Implemented Phase 2: media cache lifecycle, atomic `.part` downloads, range-capable local serving, playback state, favorites, and notes.
- Implemented Phase 3 and 4 baseline: application bridge methods and a node-free browser interface served by the Go executable.
- Verified with `go test ./...` and `go vet ./...`.
- Replaced the HTTP proof-of-concept entrypoint with a Wails v2 desktop application.
- Embedded the frontend in the binary, bound application methods through Wails IPC, added startup feed refresh, and retained a loopback range-serving media endpoint for cached audio.
- Verified the Wails application with `go build ./cmd/podcasts3000`, `go test ./...`, and `go vet ./...`.
- Confirmed direct Linux execution requires `production webkit2_41` tags and documented the tagged run target.
- Diagnosed subscription binding failures: the bound type is `podcasts.App`, not `main.App`; aligned the frontend wrapper and generated-binding path with that namespace.
- Added `make runtime-test`, an embedded-frontend binding test, and a short graphical Wails startup smoke test.
- Implemented the next application phase: iTunes search UI, OPML path controls, episode favorites and notes, and scoped cache purge controls.
- Refactored the frontend UX: search results now use a closable sidebar sub-view, episode actions are compact pill controls, OPML uses native Wails dialogs, and active podcast artwork plus a fixed player bar are presented consistently.
- Added individual podcast unsubscribe with cache and `.part` file cleanup, cascading database deletion, UI confirmation, and focused tests.
- Fixed final-unsubscribe empty-list handling by returning and consuming empty arrays instead of null.
- Replaced all frontend messageboxes with native Wails confirmation, error, and information dialogs.
- Fixed native confirmation response handling so unsubscribe and purge actions proceed on Linux Wails dialogs.
- Hardened feed defaults and tolerant SQLite date scanning for incomplete or legacy feed data.
- Converted HTML and CDATA feed descriptions to plain text without adding dependencies.
- Added startup and episode-switch playback restoration from SQLite playback state, with safe fallback and cache download recovery.
- Added resettable episode search, unplayed filtering, and configurable name/publication-date sorting.
- Replaced informational/error messageboxes with status-bar feedback and added progress messages for retrieval and playback buffering.
- Added episode metadata display and mark played/unplayed controls integrated with the unplayed filter.
- Added `itunes:duration` parsing and persistence of confirmed audio durations during playback.
- Adjusted startup playback restoration to select and seek without auto-starting audio.

## 2026-11-29

- Read `SCARS.md` before implementation and preserved the pure-Go SQLite, explicit User-Agent, and `.part`-to-final handoff constraints.
- Added a thread-safe download-completion listener to `Store` and emitted a Wails event from `App.Startup` when a cached download commits.
- Made iTunes search endpoint injection explicit for deterministic tests without changing the production URL.
- Expanded Go tests across database pragmas, downloads, range requests, purge scopes, completion cleanup, feed refresh, Atom parsing, OPML nesting, and the bound frontend contract.
- Fixed Atom root title/subtitle extraction and added an unpadded RFC-822 date layout after new tests exposed both gaps.
- Wired the previously inert settings dialog to `SetPodcastUserAgent`, added per-feed refresh, and added clipboard bindings for feed and enclosure URLs.
- Added frontend handling for `podcasts:download-complete` to switch from the remote enclosure to the loopback media URL while preserving position and play state.
- Verified with `go test ./...`, `go vet ./...`, and `make runtime-test` before committing each increment.

## UI density and theme revamp

- Reworked the stylesheet around neutral light and dark palettes, thin borders, compact controls, and dense list rows instead of padded cards.
- Replaced verbose text actions with accessible inline SVG icon buttons and retained all existing `data-*` action hooks and element IDs.
- Added a persisted theme toggle with an early inline bootstrap to avoid a flash of the wrong palette, falling back to the operating system preference when unset.
- Extended the embedded-frontend smoke test to assert the theme toggle, both theme palettes, icon actions, and saved theme state.

## Desktop table layout and position restoration

- Read `SCARS.md` first and traced the reported position reset to unconditional `timeupdate` writes at zero during startup and download handoff, not to the Go persistence layer.
- Introduced a single source-guarded `restorePosition` helper and a suppression flag, seeded from the restored position, used by startup, manual play, and local-cache handoff.
- Replaced the fluid episode grid with a shared fixed-width column template and an explicit header row; playing rows now use an inset accent so content stays aligned.
- Raised the base font to 14px, compacted the sort dropdown, added an in-place description accordion, and made sidebar forms stretch to their container.
- Extended the embedded-frontend smoke test for the new restoration guards, aligned columns, description accordion, form sizing, and typography.
- Verified with `go test ./...`, `go vet ./...`, `make runtime-test`, and `git diff --check`.

## Runtime startup hardening

- Read `SCARS.md` first and traced the WebKit warning to Go's runtime signal handlers being installed before WebKitGTK's JSC GC handler.
- Added a Linux-only pre-`wails.Run` step that resets the GC signal to its default disposition without setting `JSC_SIGNAL_FOR_GC`, avoiding both the override warning and JSC's "invalid option" log.
- Moved `busy_timeout` and `foreign_keys` into the SQLite DSN so every pooled and replacement connection has them; WAL remains a one-time database-level pragma.
- Added focused tests for signal selection, per-connection pragmas, and progress writes waiting on a concurrent database writer.
- Verified with a graphical startup smoke test showing no WebKit signal warning, plus `go test ./...`, `go vet ./...`, `make runtime-test`, and `git diff --check`.

## Bulk played-state management

- Read `SCARS.md` first and kept the existing save-progress, filter, and playback-restoration paths intact.
- Added store and bound methods for resetting a whole podcast to unplayed (deleting playback state, including saved positions) and for marking explicit episode ID sets played or unplayed in one transaction.
- Bulk mark-played purges cached media for the selected episodes so it behaves like the existing single-episode mark-played action; bulk mark-unplayed leaves downloads alone.
- Added a checkbox column, select-all header control, selection count, clear-selection action, and bulk played/unplayed buttons to the episode toolbar.
- Added a per-podcast "mark all episodes unplayed" icon beside the existing mark-all-played action, gated by a native confirmation.
- Kept selection in application state so re-renders and resizing preserve it, while filter, sort, and podcast changes clear it to avoid acting on hidden episodes.
- Added Go tests for bulk state changes, unrelated-episode isolation, empty ID lists, cache purging, and whole-podcast reset, plus embedded-frontend assertions for the new bindings and controls.
- Verified with `go test ./...`, `go vet ./...`, and a graphical startup smoke test.

## Episode selection and player contrast refinements

- Read `SCARS.md` first and traced the unclickable checkboxes to the handler being bound to the `<input>` rather than the wrapping `<label>` inside `<summary>`; a label click produced a separate synthetic checkbox click, leaving the original summary activation un-prevented.
- Moved the selection handler to `.episode-select` so one event handles direct checkbox clicks and label-area clicks, preventing both label forwarding and summary toggling while flipping the checkbox manually.
- Replaced the three bulk-action text buttons with icon buttons reusing the podcast-list played, unplayed, and remove glyphs, keeping tooltips and accessible labels.
- Forced dark `color-scheme` on the native `<audio>` controls and added a border for definition; added a light-theme-only border to the now-playing button and strengthened its hover border.
- Extended the embedded-frontend smoke test for the label-bound handler, compact icon controls, and player contrast rules.
- Verified with `go test ./...`, `go vet ./...`, `make runtime-test`, and a graphical startup smoke test.

## Notes UI removal

- Read `SCARS.md` first and traced every note reference across the frontend, generated bindings, and embedded smoke assertions before editing.
- Removed the note label, textarea, save button, their click handler, the unused note icon path, and the now-dead `.note-label` and `.text-button` styles.
- Kept the `SaveNote` store method, Wails binding, and database column untouched so notes can return without schema or binding changes.
- Extended the embedded-frontend smoke test to assert the note UI is absent while the `SaveNote` binding remains.
- Verified with `go test ./...`, `go vet ./...`, `make runtime-test`, and a graphical startup smoke test.

## In-flow window footer

- Read `SCARS.md` first and traced the reported clipped content to `position: fixed` on the player and status bar, compensated for by 72px of bottom padding on the episode pane.
- Wrapped the player and status bar in a single `<footer id="window-footer">` sibling after `<main>`, removed both fixed-position rules, and gave the wrapper `flex: 0 0 auto` so the layout reserves its real height.
- Removed the hardcoded 72px bottom padding from the desktop and mobile `.content` rules; the podcast and episode panes now scroll within the space left by the footer.
- Extended the embedded-frontend smoke test to assert the footer container exists, is an in-flow flex sibling, and that no fixed-overlay padding remains.
- Verified with `go test ./...`, `go vet ./...`, `make runtime-test`, and a graphical startup smoke test.

## 2026-12-05 Theme, checkbox, and search-detail hardening

- Read `SCARS.md` first and preserved the native-dialog, playback-restoration, theme, and episode-selection constraints.
- Moved theme persistence from webview localStorage alone into a SQLite `preferences` table, exposed `GetTheme` and `SetTheme` bindings, validated stored values, and made the explicit backend preference win over the system preference at startup.
- Kept localStorage as a fast first-paint cache with safe failure handling, but stopped persisting system-derived fallback values so an unset preference still follows the operating system on later launches.
- Reproduced the individual-checkbox failure in a browser harness: a native checkbox toggles before the click event runs, so the existing handler's manual flip cancelled the click.
- Reworked episode selection so the native `change` event owns state, direct checkbox clicks pass through untouched, and clicks on the surrounding label are forwarded with `preventDefault` plus `stopPropagation` before a synthetic checkbox click.
- Added iTunes result metadata decoding for artist, genre, episode count, and release date, plus an on-demand `FeedDetails` binding that fetches the feed description and latest episode date only when a result is expanded.
- Added Go tests for theme persistence and validation, iTunes metadata decoding, feed-detail fetching, and invalid detail URLs, plus embedded-frontend assertions for the new bindings and handlers.
- Verified with `go test ./...`, `go vet ./...`, a browser harness for direct, label-area, and keyboard checkbox toggles, and `git diff --check`.
