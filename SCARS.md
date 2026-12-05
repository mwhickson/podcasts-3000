# Synthetic Scars Log - Podcasts 3000

This document tracks mistakes, edge cases, build failures, and invalid technical decisions encountered during the development of Podcasts 3000. 

All AI agents working on this codebase MUST read this log prior to executing any phase or writing new code, and MUST append new entries whenever a failure or regression occurs.

---

## [2026-11-03] Database Driver Selection & CGO Dependencies
- Issue: Attempting to use `github.com/mattn/go-sqlite3` caused cross-compilation errors on Windows targets lacking a full CGO toolchain environment.
- Root Cause: `mattn/go-sqlite3` relies on C bindings via CGO.
- Prevention Rule: Always use `modernc.org/sqlite` as the pure-Go SQLite driver. Never import standard CGO SQLite packages.

## [2026-11-03] Database Concurrency & File Locking
- Issue: Background feed refreshing threw `database is locked` errors while the UI attempted to read playback history.
- Root Cause: SQLite default journal mode (delete) locks the entire database during write transactions.
- Prevention Rule: Always execute `PRAGMA journal_mode = WAL;` and `PRAGMA busy_timeout = 5000;` on every database connection open event in Go.

## [2026-11-03] HTML5 Audio Media File Paths
- Issue: Loading downloaded audio files via direct local file URIs (`file:///path/to/file.mp3`) was blocked by webview security contexts on Linux WebKitGTK.
- Root Cause: Browser engines restrict local filesystem access from frontend application origins.
- Prevention Rule: Route all local media file playback through the Go internal HTTP asset server with explicit `Accept-Ranges: bytes` headers. Never pass raw `file://` URIs to the frontend HTML5 `<audio>` element.

## [2026-11-03] External HTTP User-Agent Rejections
- Issue: Standard HTTP GET requests to third-party RSS feeds were returning HTTP 403 Forbidden responses during automated parsing tests.
- Root Cause: Standard Go HTTP client headers (`Go-http-client/1.1`) are actively blocked by CDN feed providers (e.g., Cloudflare, Imperva).
- Prevention Rule: Every HTTP client request originating from Go must explicitly define an app-identifying User-Agent string or respect the per-podcast custom User-Agent override stored in SQLite.

## [2026-11-03] Incomplete Audio Download Handoffs
- Issue: Directing the HTML5 player to a partially downloaded local file caused playback to terminate early when the player reached the temporary file's end boundary.
- Root Cause: The app pointed to the cached file before the background HTTP download completed.
- Prevention Rule: Downloads must be saved with a `.part` extension until completed 100%. Only switch the frontend `<audio>` target to the local file URL after an atomic file rename from `.part` to `.mp3` occurs.

## [2026-11-03] Feed XML Model and Null Database Values
- Issue: Initial feed parsing conflicted on repeated XML link elements, and scanning nullable custom User-Agent values into strings failed.
- Root Cause: `encoding/xml` requires distinct field paths for repeated tags, and SQLite NULL cannot scan directly into a Go string.
- Prevention Rule: Model repeated XML elements with one slice and scan nullable database columns through `sql.NullString` or `COALESCE`.

## [2026-11-03] JSON and XML Struct Tags
- Issue: Initial grouped struct tags caused `go vet` failures because one tag was applied to several fields.
- Root Cause: Go struct tags are per-field and cannot be safely grouped when fields have different names.
- Prevention Rule: Declare explicit tags on every serialized field and run `go vet ./...` after model changes.

## [2026-11-03] Desktop Shell Integration
- Issue: The first executable exposed the application through a local HTTP server, which did not satisfy the required Wails desktop architecture.
- Root Cause: The initial implementation prioritized quickly exercising the backend and browser UI before wiring the desktop lifecycle.
- Prevention Rule: Treat the Wails entrypoint, embedded assets, bound methods, startup lifecycle, and platform options as required deliverables rather than optional packaging work.

## [2026-11-03] Wails Linux Build Tags
- Issue: Running the application without build tags produced `Wails applications will not build without the correct build tags`.
- Root Cause: Wails intentionally uses a guard implementation when neither `dev` nor `production` is selected; Linux WebKitGTK integration also requires the matching `webkit2_41` tag.
- Prevention Rule: Run Linux Wails applications with `go run -tags 'production webkit2_41' ./cmd/podcasts3000` or use the repository `make run` target. Use the relative `./cmd/podcasts3000` package path, and ensure `/usr/local/go/bin` is on `PATH`.

## [2026-11-03] Wails Binding Initialization Race
- Issue: The frontend called `window.go.main.App` immediately during module evaluation and displayed `TypeError: undefined is not an object` when Wails had not injected bindings yet.
- Root Cause: The bound value is `podcasts.App`, so Wails exposes it at `window.go.podcasts.App`; the frontend also needed to tolerate asynchronous runtime initialization.
- Prevention Rule: Resolve Wails bindings lazily and wait for `globalThis.go.podcasts.App` before invoking methods. Validate the embedded frontend namespace with `make runtime-test`. Treat `go run` as a temporary executable workflow; use `make build` for a persistent binary.

## [2026-11-03] Wails Frontend Source Location
- Issue: The root `web/` directory appeared to be the active frontend location even though Wails embedded `cmd/podcasts3000/frontend`.
- Root Cause: The initial HTTP proof of concept used root-level web assets before the Wails migration; the directory was left empty after assets moved.
- Prevention Rule: Keep Wails HTML, CSS, JavaScript, and generated binding wrappers under `cmd/podcasts3000/frontend`; do not maintain a second root-level frontend tree.

## [2026-11-04] Native Wails File Dialogs
- Issue: The UI initially requested raw OPML filesystem paths in a text input, which bypassed native desktop file selection.
- Root Cause: Wails v2.10.2 exposes `OpenFileDialog` and `SaveFileDialog` through the Go runtime package, not as JavaScript `window.runtime` methods.
- Prevention Rule: Bind Go methods that invoke `github.com/wailsapp/wails/v2/pkg/runtime` dialogs and keep OPML path entry out of the frontend. Native dialogs provide platform path handling, including home-directory navigation.

## [2026-11-04] Podcast Unsubscribe Cache Cleanup
- Issue: The initial unsubscribe method deleted only the podcast database row and left downloaded media on disk.
- Root Cause: Unsubscribe bypassed the cache lifecycle helpers and issued a direct SQL delete.
- Prevention Rule: Podcast deletion must enumerate and remove final and `.part` episode cache files before deleting the subscription, then verify both database cascade and filesystem cleanup in tests.

## [2026-11-04] Empty Podcast List Serialization
- Issue: After unsubscribing the final podcast, the frontend received `null` and failed with `TypeError: null is not an object (evaluating 'podcasts.map')`.
- Root Cause: A nil Go slice serializes through Wails as JSON `null` rather than an empty array.
- Prevention Rule: Collection-returning backend methods must initialize empty slices, and frontend collection consumers must normalize unexpected null responses to `[]`.

## [2026-11-04] Native Wails Messageboxes
- Issue: Browser `alert()` and `confirm()` calls produced inconsistent webview messageboxes instead of native desktop dialogs.
- Root Cause: Frontend code used browser globals even though Wails provides platform-native message dialogs through `runtime.MessageDialog`.
- Prevention Rule: Use Wails-native UI APIs whenever possible. Route confirmations, errors, and informational messages through bound Go methods backed by `runtime.MessageDialog`; do not add browser `alert`, `confirm`, or `prompt` calls.

## [2026-11-04] Native Confirmation Response Labels
- Issue: Unsubscribe stopped after replacing browser `confirm()` with a native Wails question dialog.
- Root Cause: Linux Wails question dialogs return `"Yes"`/`"No"` regardless of the custom button labels, while the binding only treated `"OK"` as affirmative.
- Prevention Rule: For native question dialogs, use platform-standard Yes/No response handling and accept the documented affirmative response (`"Yes"`; retain `"OK"` compatibility where applicable).

## [2026-11-04] SQLite Date Value Compatibility
- Issue: Some feeds failed to display because SQLite returned `pub_date` as a string while the driver could not scan it directly into `*time.Time`.
- Root Cause: SQLite DATETIME columns can contain NULL, text, bytes, or native time values depending on how data was written.
- Prevention Rule: Scan stored dates through a tolerant nullable-date adapter, treating missing or malformed values as absent. Feed parsing must also supply safe title, GUID, description, and duration defaults when source fields are missing.

## [2026-11-04] HTML Feed Descriptions
- Issue: Feed descriptions containing HTML markup were displayed with raw tags.
- Root Cause: RSS and Atom descriptions are commonly HTML or CDATA content, but were stored and rendered as plain strings.
- Prevention Rule: Convert feed descriptions and summaries to plain text during parsing using the standard library, preserving text and basic block spacing without adding a dependency.

## [2026-11-04] Playback State Restoration
- Issue: The application loaded subscriptions but did not restore the last played episode or its saved position.
- Root Cause: The Wails frontend did not call the existing `GetLastPlayed` binding, and playback tracked the current episode by title instead of ID.
- Prevention Rule: Restore playback by episode ID from `playback_state`, apply the saved position after audio metadata loads, and fall back to the default player state on errors. `GetAudioSource` must remain responsible for initiating a recoverable download when cached media is unavailable.

## [2026-11-04] Episode Filter State
- Issue: Episode search, played-state filtering, and sorting need to remain scoped to the currently selected podcast.
- Prevention Rule: Keep these controls in a sticky episode toolbar, reset them on startup and podcast selection, prefer title matches over description matches, and default to newest publication date first.

## [2026-11-04] Status Bar Action Feedback
- Issue: Network and other variable-length actions appeared inactive while the application was working.
- Root Cause: Informational and error feedback relied on modal messageboxes or was absent during asynchronous operations.
- Prevention Rule: Use the persistent status bar for progress, success, and failure messages. Reserve native dialogs for destructive confirmations.

## [2026-11-04] Episode Played State Controls
- Issue: Users could filter unplayed episodes but could not directly change an episode's played state.
- Prevention Rule: Episode cards must show safe publication/duration fallbacks and use `SaveProgress` to mark episodes played or unplayed so the unplayed filter updates immediately.

## [2026-11-04] Episode Duration Sources
- Issue: Episode durations were often displayed as unknown even when podcast feeds supplied them.
- Root Cause: Many feeds use the namespaced `itunes:duration` element, while playback metadata was not persisted back to the episode record.
- Prevention Rule: Parse standard and `itunes:duration` feed values, retain unknown as zero, and update positive durations from confirmed audio metadata during playback.

## [2026-11-04] Startup Playback Autostart
- Issue: Restoring the last played episode started audio automatically when the application opened.
- Root Cause: Startup restoration reused the normal playback action, which calls the browser audio `play()` method.
- Prevention Rule: Startup may restore the source and saved position, but must pass an explicit no-autostart path. User-initiated playback remains the only action that starts audio.

## [2026-11-29] Atom Feed Title and Subtitle
- Issue: New Atom parsing coverage produced "Untitled podcast" even though the feed contained a root `<title>` element.
- Root Cause: `parseFeed` read the title exclusively from the RSS `<channel>` element and had no fallback to the Atom `<feed>` root fields.
- Prevention Rule: Map both RSS channel fields and Atom root fields (`title`, `subtitle`) in `feedDocument`, and fall back to the Atom root when channel values are empty.

## [2026-11-29] RFC-822 Date With Unpadded Day
- Issue: A valid feed date in the form `3 Feb 24 04:05 UTC` failed `parseDate` and was discarded.
- Root Cause: `time.RFC822` expects a zero-padded day (`02`), while real feeds often omit the leading zero.
- Prevention Rule: Try an unpadded RFC-822 layout (`2 Jan 06 15:04 MST`) in addition to the standard layouts, and cover both forms with table-driven tests.

## [2026-11-29] HTTP Range Test Off-By-One
- Issue: The new range-serving test expected bytes 3-6 from `bytes=2-5` against `01234567`.
- Root Cause: HTTP byte ranges are inclusive and zero-indexed, so `2-5` selects `2345`, not `3456`.
- Prevention Rule: When asserting range responses, write the source as `01234567` and verify the inclusive zero-based slice explicitly instead of mentally shifting indices.

## [2026-11-29] Unwired Podcast Settings Dialog
- Issue: `index.html` contained a settings dialog and User-Agent input, but no frontend code opened it, populated it, or called the existing `SetPodcastUserAgent` binding.
- Root Cause: An earlier UI increment added markup without matching generated-binding exports and event handlers, and the embedded-assets smoke test only checked that markup existed.
- Prevention Rule: Every interactive element must have a wired handler and a matching embedded-assets assertion. When adding a bound Go method, update the generated frontend wrapper and assert both the wrapper export and its call site.

## [2026-11-29] Stale loadedmetadata Position Restore
- Issue: A pending `loadedmetadata` listener from playback startup could fire after a local-cache handoff and reset the playhead to the original saved position.
- Root Cause: Both startup and handoff restored their own captured positions without checking that the audio source was still the one they expected.
- Prevention Rule: Guard position restoration with the expected source URL so metadata events from superseded audio sources are ignored.

## [2026-11-29] Mobile-Style Density and Low-Contrast Accents
- Issue: Card-style controls and blue-on-dark accents consumed content area and reduced legibility in a desktop-only application.
- Root Cause: Mobile-friendly padding and saturated selection styling were carried into a Wails desktop player used primarily with a mouse and large window.
- Prevention Rule: Prefer dense neutral desktop panels, compact icon actions with accessible labels, and explicit light and dark palettes. Reserve accent color for selection and status rather than large surfaces.

## [2026-11-29] Saved Position Overwritten at Startup
- Issue: Reloading the application reset an episode's saved timestamp because `timeupdate` wrote position `0` to the database before the restored position was applied; the download-complete handoff repeated the same write when it reset the audio source.
- Root Cause: Progress persistence was unconditional, fired for every multiple of five seconds including zero, and had no suppression state covering source transitions.
- Prevention Rule: Suppress progress writes while a new source loads, seed the last-saved position from the restored value, ignore non-positive positions, and reuse a single source-guarded restore helper for startup, manual play, and cache handoff.

## [2026-11-29] Misaligned Episode Column Grid
- Issue: Episode rows did not line up like a table because the actions column used `auto` width, so downloaded episodes with an extra Purge icon shifted every other column.
- Root Cause: Per-row CSS grid templates with content-dependent column sizes cannot align across sibling rows.
- Prevention Rule: Define one shared fixed-width grid template as a CSS custom property for table-like lists, add an explicit header row, and use inset box-shadow instead of left borders for row accents so content never shifts.

## [2026-11-29] WebKit GC Signal Handler Warning
- Issue: Startup logged `Overriding existing handler for signal 10` before the Wails window appeared.
- Root Cause: Go's runtime installs handlers for most signals before WebKitGTK initializes, so WebKit's JSC GC thread-suspension signal already had a non-default handler.
- Prevention Rule: On Linux, reset the signal WebKit will use (default SIGUSR1/10, or an explicit `JSC_SIGNAL_FOR_GC`) to `SIG_DFL` immediately before `wails.Run`. Leave `JSC_SIGNAL_FOR_GC` unset in normal startup to avoid JSC options parsing logging `ERROR: invalid option`.

## [2026-11-29] Connection-Scoped SQLite Pragmas Applied Once
- Issue: Startup feed refresh still failed intermittently with `SQLITE_BUSY` even though `busy_timeout = 5000` was configured in `OpenStore`.
- Root Cause: `PRAGMA busy_timeout` and `PRAGMA foreign_keys` are per-connection settings; a single `db.Exec` configured only whichever pooled connection served that call, leaving other connections with the zero-millisecond default.
- Prevention Rule: Put connection-scoped pragmas in the `modernc.org/sqlite` DSN so every new or replacement pooled connection inherits them, and keep database-wide `journal_mode = WAL` as a separate one-time pragma.

## [2026-11-29] Checkbox Inside Episode Summary
- Issue: A native checkbox placed in an episode `<summary>` would also toggle the details row because the summary activation behavior still runs even when the click event propagation is stopped.
- Root Cause: `<summary>` responds to descendant clicks as part of the event's default action, so handling only `change` leaves the row expanding or collapsing unexpectedly.
- Prevention Rule: Handle checkbox clicks explicitly with `preventDefault()` plus `stopPropagation()`, flip the checkbox state manually, and keep selection in application state so re-renders restore checked rows.

## [2026-11-29] Checkbox Handler Bound to Input Instead of Label
- Issue: Episode checkboxes still appeared unclickable; clicking the cell expanded the details row instead of selecting the episode.
- Root Cause: The handler was bound to the `<input>`, so clicking the surrounding `<label>` produced a separate synthetic click on the checkbox; `preventDefault()` on that synthetic event did not prevent the original click's `<summary>` activation behavior.
- Prevention Rule: Bind the click handler to the wrapping `<label>` and call `preventDefault()` plus `stopPropagation()` there, then flip the nested checkbox manually. This covers both direct checkbox clicks and label-area clicks with one event and suppresses label forwarding and summary toggling.

## [2026-11-29] Note Editor Was Clutter Rather Than a Useful Control
- Issue: The expanded episode note textarea did not fill its container, and the feature itself was judged not worth the row space.
- Root Cause: `.note-label` capped the editor at 520px while the episode body was wider, so the control looked misaligned; the underlying persistence path was still worth retaining.
- Prevention Rule: When an exposed control is rejected as clutter, remove its markup, event handlers, note-specific CSS, and unused icon paths, but leave the bound backend method and schema intact so the feature can return without migration or binding work.

## [2026-11-29] Fixed Footer Required a Padding Hack
- Issue: The player and status bar were `position: fixed`, so the podcast and episode panes filled the whole viewport underneath them and needed 72px of bottom padding to avoid being covered; content taller than the guess was still clipped.
- Root Cause: Fixed-position elements are removed from the body's flex column, so the main region could not reserve their height automatically.
- Prevention Rule: Place persistent window chrome in a normal-flow container as a sibling of the main panes with `flex: 0 0 auto`, let each pane own its own scrolling, and never reserve space with hardcoded padding for overlays whose height can change.

## [2026-11-29] Smoke Assertion Before Fixture Declaration
- Issue: `go test ./...` failed to compile after adding stylesheet assertions ahead of the `css` fixture read in `main_test.go`.
- Root Cause: Embedded fixtures are read partway through the test function, so assertions inserted at an earlier index check referenced an undeclared variable.
- Prevention Rule: Read all embedded fixtures near the top of the smoke test, or place new assertions after the fixture they use is declared, then run `go test ./...` before continuing.

## [2026-12-05] Theme Preference Lost Across Restarts
- Issue: Selecting dark mode in the application still reopened in light mode on Windows 11 when the operating system used a mixed light/dark configuration.
- Root Cause: The only durable copy of the preference was webview `localStorage`, which can be unavailable, partitioned, or reset independently of the SQLite data directory, so startup silently fell back to `prefers-color-scheme`.
- Prevention Rule: Persist explicit user preferences in the SQLite `preferences` table, expose a bound getter and setter, and apply a valid stored value after the local/system theme bootstrap so it always overrides the system default.

## [2026-12-05] Episode Checkbox Double Toggle
- Issue: Individual episode checkboxes still appeared unclickable even after moving the handler to the wrapping label; select-all worked.
- Root Cause: For a direct checkbox click the browser toggles the native checked state before the click event reaches the label, and the handler then inverted it again, returning it to the original value.
- Prevention Rule: Let the native `change` event own checkbox state. In the label click handler, return immediately when `event.target` is the checkbox, and only forward label-area clicks with `preventDefault()`, `stopPropagation()`, and a synthetic `checkbox.click()`.

## [2026-12-05] iTunes Search Lacks Descriptions
- Issue: Search results could show only the podcast title because the iTunes Search API did not include `collectionDescription`, even though it supplied a release date and feed URL.
- Root Cause: The search endpoint returns catalog metadata but omits podcast descriptions, which live in the RSS feed rather than the lookup payload.
- Prevention Rule: Show the metadata present in search results immediately, and fetch and parse the feed on demand for descriptions and authoritative latest-episode dates instead of issuing one feed request per result.

## [2026-12-05] GStreamer Plugin Scanner Critical Is External
- Issue: Running the app from the terminal printed `** (gst-plugin-scanner:...): CRITICAL **: _dma_fmt_to_dma_drm_fmts: assertion 'fmt != GST_VIDEO_FORMAT_UNKNOWN' failed`, which looks like an application failure.
- Root Cause: GStreamer's `gst-plugin-scanner` rebuilds the plugin registry by loading every installed plugin; the Intel Media SDK plugin (`libgstmsdk.so` from `gstreamer1.0-plugins-bad` 1.24.2) calls its own `g_return_val_if_fail` guard for a format string it does not recognize. The guard emits a GLib CRITICAL and returns, so the warning is harmless and comes from a separate process with no application code involved.
- Prevention Rule: Do not add application-level scanner workarounds. Reproduce with `GST_REGISTRY=/tmp/gst-test.bin GST_REGISTRY_UPDATE=yes gst-inspect-1.0 --version`; excluding `libgstmsdk.so` removes the warning. It only appears when the GStreamer registry is regenerated (upgrade or cache deletion), not on normal app runs.
