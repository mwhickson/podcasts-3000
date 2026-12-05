import * as App from "./wailsjs/go/podcasts/App.js";

const state = {
  podcast: null,
  episodes: [],
  episode: null,
  audioSource: "",
  suppressProgress: false,
  lastSavedPosition: -1,
  selectedEpisodeIDs: new Set(),
  settingsPodcastID: null,
  filters: { search: "", showAll: false, sort: "pub-desc" },
};
const sidebarWidth = { min: 220, max: 560, default: 310 };
const $ = (selector) => document.querySelector(selector);
const iconPaths = {
  refresh: '<path d="M13 3v3h-3"/><path d="M12.6 6A5 5 0 1 0 13 10"/>',
  settings: '<circle cx="8" cy="8" r="2.2"/><path d="M8 1.8v1.6M8 12.6v1.6M1.8 8h1.6M12.6 8h1.6M3.7 3.7l1.1 1.1M11.2 11.2l1.1 1.1M12.3 3.7l-1.1 1.1M4.8 11.2l-1.1 1.1"/>',
  played: '<path d="M3 8.5l3 3 7-7"/>',
  unplayed: '<circle cx="8" cy="8" r="5.6"/>',
  favorite: '<path d="M8 2l1.6 3.3 3.6.5-2.6 2.5.6 3.6L8 10.6 4.8 11.9l.6-3.6L2.8 5.8l3.6-.5z"/>',
  copy: '<rect x="5.5" y="5.5" width="8" height="8" rx="1"/><path d="M3 10.5V3h7.5"/>',
  purge: '<path d="M2.5 4h11M6 4V2.5h4V4M4.5 4l.7 9.5h5.6L11.5 4"/>',
  remove: '<path d="M4 4l8 8M12 4l-8 8"/>',
  play: '<path d="M5 3l8 5-8 5z"/>',
};
const icon = (name, active = false) => `<svg class="icon${active ? " is-active" : ""}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${iconPaths[name] || ""}</svg>`;
const restorePosition = (audio, source, position, afterRestore) => {
  let restored = false;
  const apply = () => {
    if (restored || state.audioSource !== source || audio.readyState === 0) return;
    restored = true;
    if (position > 0) {
      audio.currentTime = Number.isFinite(audio.duration) && audio.duration > 0
        ? Math.min(position, audio.duration)
        : position;
    }
    state.lastSavedPosition = Math.floor(position);
    state.suppressProgress = false;
    if (afterRestore) afterRestore();
  };
  audio.addEventListener("loadedmetadata", apply, { once: true });
  apply();
};
const escapeHTML = (value) => {
  const element = document.createElement("div");
  element.textContent = value || "";
  return element.innerHTML;
};
const messageText = (error) => error instanceof Error ? error.message : String(error);
const setStatus = (message, type = "") => {
  const status = $("#status-bar");
  status.textContent = message;
  status.className = `status-bar${type ? ` ${type}` : ""}`;
};
const showError = (error) => {
  console.error(error);
  setStatus(`Error: ${messageText(error)}`, "error");
};
const confirmAction = (message) => App.Confirm(message).catch((error) => {
  console.error(error);
  showError(error);
  return false;
});
const waitForRuntime = (timeout = 10000) => new Promise((resolve, reject) => {
  const started = Date.now();
  const check = () => {
    if (globalThis.runtime?.EventsOn) {
      resolve(globalThis.runtime);
      return;
    }
    if (Date.now() - started >= timeout) {
      reject(new Error("Wails runtime was not initialized"));
      return;
    }
    setTimeout(check, 25);
  };
  check();
});
const copyText = async (text, label) => {
  try {
    await App.CopyToClipboard(text);
    setStatus(`${label} copied to clipboard`, "success");
  } catch (error) { showError(error); }
};
const validTheme = (theme) => theme === "light" || theme === "dark";
const storedTheme = () => {
  try {
    return localStorage.getItem("podcasts3000.theme");
  } catch (error) {
    console.warn("Local theme storage is unavailable.", error);
    return "";
  }
};
const systemTheme = () => globalThis.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
const applyTheme = (theme, persist = false) => {
  const next = theme === "light" ? "dark" : "light";
  document.documentElement.dataset.theme = theme;
  if (persist) {
    try {
      localStorage.setItem("podcasts3000.theme", theme);
    } catch (error) {
      console.warn("Local theme storage is unavailable.", error);
    }
  }
  $("#theme-toggle").textContent = next === "dark" ? "Dark" : "Light";
  $("#theme-toggle").title = `Switch to ${next} theme`;
};
const initializeTheme = async () => {
  const localTheme = storedTheme();
  applyTheme(validTheme(localTheme) ? localTheme : systemTheme());
  try {
    const persistedTheme = await App.GetTheme();
    if (validTheme(persistedTheme)) {
      applyTheme(persistedTheme);
    } else if (validTheme(localTheme)) {
      await App.SetTheme(localTheme);
    }
  } catch (error) {
    console.warn("Saved theme preference is unavailable.", error);
  }
};
$("#theme-toggle").onclick = () => {
  const theme = document.documentElement.dataset.theme === "light" ? "dark" : "light";
  applyTheme(theme, true);
  App.SetTheme(theme).catch(showError);
};
const resetEpisodeFilters = () => {
  state.filters = { search: "", showAll: false, sort: "pub-desc" };
  state.selectedEpisodeIDs.clear();
  $("#episode-search").value = "";
  $("#unplayed-only").checked = false;
  $("#episode-sort").value = "pub-desc";
};
const filteredEpisodes = () => {
  const query = state.filters.search.trim().toLocaleLowerCase();
  return state.episodes
    .map((episode) => {
      const titleMatch = query !== "" && episode.title.toLocaleLowerCase().includes(query);
      const descriptionMatch = query !== "" && episode.description.toLocaleLowerCase().includes(query);
      return { episode, matchRank: query === "" ? 0 : titleMatch ? 0 : descriptionMatch ? 1 : -1 };
    })
    .filter(({ episode, matchRank }) => matchRank >= 0 && (state.filters.showAll || !episode.isCompleted))
    .sort((left, right) => {
      if (left.matchRank !== right.matchRank) return left.matchRank - right.matchRank;
      if (state.filters.sort.startsWith("name")) {
        const direction = state.filters.sort === "name-asc" ? 1 : -1;
        return left.episode.title.localeCompare(right.episode.title) * direction;
      }
      const leftDate = left.episode.pubDate ? Date.parse(left.episode.pubDate) || 0 : 0;
      const rightDate = right.episode.pubDate ? Date.parse(right.episode.pubDate) || 0 : 0;
      const direction = state.filters.sort === "pub-asc" ? 1 : -1;
      return (leftDate - rightDate) * direction;
    })
    .map(({ episode }) => episode);
};
const updateSelectionUI = () => {
  const count = state.selectedEpisodeIDs.size;
  $("#selection-count").textContent = `${count} selected`;
  $("#mark-selected-played").disabled = count === 0;
  $("#mark-selected-unplayed").disabled = count === 0;
  $("#clear-selection").disabled = count === 0;
  const selectAll = $("#select-all-episodes");
  if (selectAll) {
    const visible = filteredEpisodes();
    selectAll.checked = visible.length > 0 && visible.every((episode) => state.selectedEpisodeIDs.has(episode.id));
    selectAll.indeterminate = visible.some((episode) => state.selectedEpisodeIDs.has(episode.id)) && !selectAll.checked;
  }
};
const clearEpisodeSelection = () => {
  state.selectedEpisodeIDs.clear();
  updateSelectionUI();
};
const formatDate = (value) => value ? new Date(value).toLocaleDateString() : "Publication date unknown";
const formatDuration = (seconds) => {
  const total = Math.max(0, Number(seconds) || 0);
  return total ? `${Math.floor(total / 60)}m ${String(total % 60).padStart(2, "0")}s` : "Duration unknown";
};
const episodeColumns = `<div class="episode-columns"><span><input id="select-all-episodes" type="checkbox" title="Select all visible episodes" aria-label="Select all visible episodes"></span><span>Title</span><span>Published</span><span>Length</span><span>Actions</span></div>`;
const renderEpisodes = () => {
  const episodes = filteredEpisodes();
  $("#episodes").innerHTML = episodes.length ? episodeColumns + episodes.map((episode) =>
    `<details class="episode ${episode.isCompleted ? "played" : ""} ${state.selectedEpisodeIDs.has(episode.id) ? "selected" : ""} ${state.episode?.id === episode.id ? "playing" : ""}" data-episode="${episode.id}"><summary><label class="episode-select"><input type="checkbox" data-select-episode="${episode.id}" ${state.selectedEpisodeIDs.has(episode.id) ? "checked" : ""} aria-label="Select ${escapeHTML(episode.title)}"></label><span class="episode-title">${episode.isFavorite ? icon("favorite", true) + " " : ""}${escapeHTML(episode.title)}</span><span class="episode-date">${formatDate(episode.pubDate)}</span><span class="episode-duration">${formatDuration(episode.durationSeconds)}</span><span class="episode-actions"><button class="icon-button" data-play="${episode.id}" title="Play" aria-label="Play">${icon("play")}</button><button class="icon-button${episode.isCompleted ? " is-active" : ""}" data-played="${episode.id}" title="${episode.isCompleted ? "Mark unplayed" : "Mark played"}" aria-label="${episode.isCompleted ? "Mark unplayed" : "Mark played"}">${icon("played", episode.isCompleted)}</button><button class="icon-button${episode.isFavorite ? " is-active" : ""}" data-favorite="${episode.id}" title="${episode.isFavorite ? "Unstar" : "Star"}" aria-label="${episode.isFavorite ? "Unstar" : "Star"}">${icon("favorite", episode.isFavorite)}</button><button class="icon-button" data-copy-audio="${episode.id}" title="Copy audio URL" aria-label="Copy audio URL">${icon("copy")}</button>${episode.isDownloaded ? `<button class="icon-button" data-purge-episode="${episode.id}" title="Purge download" aria-label="Purge download">${icon("purge")}</button>` : ""}</span></summary><div class="episode-body"><p>${escapeHTML(episode.description)}</p></div></details>`
  ).join("") : `<p class="muted">${state.episodes.length ? "No episodes match the current filters." : "No episodes found in this feed."}</p>`;
  updateSelectionUI();
};
const updatePlayingPodcast = () => {
  document.querySelectorAll(".podcast").forEach((element) => {
    const podcastID = Number(element.dataset.id);
    element.classList.toggle("playing", state.episode?.podcastId === podcastID);
  });
};
const setSidebarWidth = (width) => {
  const clamped = Math.min(sidebarWidth.max, Math.max(sidebarWidth.min, Math.round(width)));
  document.documentElement.style.setProperty("--sidebar-width", `${clamped}px`);
  $("#pane-resizer").setAttribute("aria-valuenow", String(clamped));
  localStorage.setItem("podcasts3000.sidebar-width", String(clamped));
};
const resizeLayout = () => {
  document.documentElement.style.setProperty("--viewport-height", `${window.innerHeight}px`);
  if (state.podcast) {
    renderEpisodes();
    bindEpisodeActions(state.podcast.id);
  }
};
const initializeLayout = () => {
  const savedWidth = Number(localStorage.getItem("podcasts3000.sidebar-width"));
  setSidebarWidth(Number.isFinite(savedWidth) && savedWidth > 0 ? savedWidth : sidebarWidth.default);
  resizeLayout();
  const resizer = $("#pane-resizer");
  let dragging = false;
  const stopDragging = () => {
    dragging = false;
    document.body.classList.remove("resizing-panes");
  };
  resizer.addEventListener("pointerdown", (event) => {
    dragging = true;
    resizer.setPointerCapture(event.pointerId);
    document.body.classList.add("resizing-panes");
    event.preventDefault();
  });
  resizer.addEventListener("pointermove", (event) => {
    if (dragging) setSidebarWidth(event.clientX);
  });
  resizer.addEventListener("pointerup", stopDragging);
  resizer.addEventListener("pointercancel", stopDragging);
  resizer.addEventListener("keydown", (event) => {
    if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
      setSidebarWidth(Number(getComputedStyle(document.documentElement).getPropertyValue("--sidebar-width").replace("px", "")) + (event.key === "ArrowLeft" ? -10 : 10));
      event.preventDefault();
    }
  });
  window.addEventListener("resize", resizeLayout);
};
const bindEpisodeActions = (podcastID) => {
  document.querySelectorAll(".episode-actions button").forEach((button) => {
    button.onclick = (event) => event.stopPropagation();
  });
  document.querySelectorAll(".episode-select").forEach((label) => {
    const checkbox = label.querySelector("input[data-select-episode]");
    if (!checkbox) return;
    const syncSelection = () => {
      const episodeID = Number(checkbox.dataset.selectEpisode);
      if (checkbox.checked) state.selectedEpisodeIDs.add(episodeID);
      else state.selectedEpisodeIDs.delete(episodeID);
      label.closest(".episode")?.classList.toggle("selected", checkbox.checked);
      updateSelectionUI();
    };
    checkbox.onchange = syncSelection;
    label.onclick = (event) => {
      // A direct checkbox click already toggles natively and fires change.
      // Only clicks on the surrounding label need to be forwarded manually.
      if (event.target === checkbox) return;
      event.preventDefault();
      event.stopPropagation();
      checkbox.click();
      syncSelection();
    };
  });
  const selectAll = $("#select-all-episodes");
  if (selectAll) {
    selectAll.onclick = (event) => event.stopPropagation();
    selectAll.onchange = () => {
      filteredEpisodes().forEach((episode) => {
        if (selectAll.checked) state.selectedEpisodeIDs.add(episode.id);
        else state.selectedEpisodeIDs.delete(episode.id);
      });
      renderEpisodes();
      bindEpisodeActions(podcastID);
    };
  }
  document.querySelectorAll("[data-play]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      const episode = state.episodes.find((item) => item.id === Number(button.dataset.play));
      if (episode) return play(episode.id, Math.max(0, episode.positionSeconds || 0));
    };
  });
  document.querySelectorAll("[data-favorite]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      try {
        await App.ToggleFavorite(Number(button.dataset.favorite));
        setStatus("Favorite updated", "success");
        await selectPodcast(podcastID);
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-copy-audio]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      const episode = state.episodes.find((item) => item.id === Number(button.dataset.copyAudio));
      if (episode?.audioUrl) copyText(episode.audioUrl, "Audio URL");
    };
  });
  document.querySelectorAll("[data-played]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      const episode = state.episodes.find((item) => item.id === Number(button.dataset.played));
      if (!episode) return;
      try {
        await App.SaveProgress(episode.id, episode.isCompleted ? 0 : Math.max(0, episode.durationSeconds || 0), !episode.isCompleted);
        episode.isCompleted = !episode.isCompleted;
        renderEpisodes();
        bindEpisodeActions(podcastID);
        setStatus(episode.isCompleted ? "Episode marked played" : "Episode marked unplayed", "success");
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-purge-episode]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      if (!(await confirmAction("Delete this downloaded episode?"))) return;
      try {
        setStatus("Purging episode download…");
        await App.PurgeCache("episode", Number(button.dataset.purgeEpisode));
        setStatus("Episode download purged", "success");
        await selectPodcast(podcastID);
      } catch (error) { showError(error); }
    };
  });
  updateSelectionUI();
};

async function loadPodcasts() {
  setStatus("Loading subscriptions…");
  const podcasts = (await App.ListPodcasts()) || [];
  $("#podcasts").innerHTML = podcasts.map((podcast) =>
    `<div class="podcast ${state.podcast?.id === podcast.id ? "active" : ""} ${state.episode?.podcastId === podcast.id ? "playing" : ""} ${podcast.hasRecentUnplayed ? "recent-unplayed" : ""}" data-id="${podcast.id}"><span class="podcast-name">${escapeHTML(podcast.title)}</span><span class="podcast-actions"><button class="icon-button" data-refresh-podcast="${podcast.id}" title="Refresh this feed" aria-label="Refresh this feed">${icon("refresh")}</button><button class="icon-button" data-settings-podcast="${podcast.id}" title="Podcast settings" aria-label="Podcast settings">${icon("settings")}</button><button class="icon-button" data-mark-podcast-played="${podcast.id}" title="Mark all episodes played" aria-label="Mark all episodes played">${icon("played")}</button><button class="icon-button" data-mark-podcast-unplayed="${podcast.id}" title="Mark all episodes unplayed and clear saved positions" aria-label="Mark all episodes unplayed and clear saved positions">${icon("unplayed")}</button>${podcast.hasCachedEpisodes ? `<button class="icon-button" data-purge-podcast="${podcast.id}" title="Purge this podcast's downloads" aria-label="Purge this podcast's downloads">${icon("purge")}</button>` : ""}<button class="icon-button" data-unsubscribe="${podcast.id}" title="Unsubscribe from this podcast" aria-label="Unsubscribe from this podcast">${icon("remove")}</button></span></div>`
  ).join("");
  document.querySelectorAll(".podcast").forEach((element) => {
    element.onclick = () => selectPodcast(Number(element.dataset.id));
  });
  document.querySelectorAll("[data-purge-podcast]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      if (!(await confirmAction("Delete downloads for this podcast?"))) return;
      try {
        setStatus("Purging podcast downloads…");
        await App.PurgeCache("podcast", Number(button.dataset.purgePodcast));
        await loadPodcasts();
        if (state.podcast?.id === Number(button.dataset.purgePodcast)) await selectPodcast(state.podcast.id);
        setStatus("Podcast downloads purged", "success");
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-mark-podcast-played]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      try {
        await App.MarkPodcastPlayed(Number(button.dataset.markPodcastPlayed));
        state.selectedEpisodeIDs.clear();
        await loadPodcasts();
        if (state.podcast?.id === Number(button.dataset.markPodcastPlayed)) await selectPodcast(state.podcast.id);
        setStatus("All podcast episodes marked played", "success");
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-mark-podcast-unplayed]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      const podcastID = Number(button.dataset.markPodcastUnplayed);
      if (!(await confirmAction("Mark every episode in this podcast unplayed and clear saved positions?"))) return;
      try {
        setStatus("Resetting podcast episodes…");
        await App.MarkPodcastUnplayed(podcastID);
        state.selectedEpisodeIDs.clear();
        if (state.podcast?.id === podcastID) {
          state.episodes.forEach((episode) => {
            episode.isCompleted = false;
            episode.positionSeconds = 0;
          });
          renderEpisodes();
          bindEpisodeActions(podcastID);
        }
        await loadPodcasts();
        setStatus("All podcast episodes marked unplayed", "success");
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-refresh-podcast]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      const podcastID = Number(button.dataset.refreshPodcast);
      try {
        setStatus("Refreshing feed…");
        await App.RefreshFeeds(podcastID);
        if (state.podcast?.id === podcastID) await selectPodcast(podcastID);
        else await loadPodcasts();
        setStatus("Feed refreshed", "success");
      } catch (error) { showError(error); }
    };
  });
  document.querySelectorAll("[data-settings-podcast]").forEach((button) => {
    button.onclick = (event) => {
      event.stopPropagation();
      openSettings(Number(button.dataset.settingsPodcast)).catch(showError);
    };
  });
  document.querySelectorAll("[data-unsubscribe]").forEach((button) => {
    button.onclick = async (event) => {
      event.stopPropagation();
      const podcastID = Number(button.dataset.unsubscribe);
      if (!(await confirmAction("Unsubscribe and remove all downloaded episodes for this podcast?"))) return;
      try {
        setStatus("Unsubscribing…");
        await App.Unsubscribe(podcastID);
        if (state.podcast?.id === podcastID) {
          state.podcast = null;
          state.episodes = [];
          state.episode = null;
          $("#episode-toolbar").hidden = true;
          $("#active-podcast").replaceChildren();
          $("#episodes").innerHTML = `<p class="muted">Select a podcast to browse episodes.</p>`;
        }
        await loadPodcasts();
        setStatus("Podcast unsubscribed", "success");
      } catch (error) {
        showError(error);
      }
    };
  });
  if (!state.podcast && podcasts.length) await selectPodcast(podcasts[0].id);
  setStatus("Subscriptions loaded", "success");
  return podcasts;
}

async function selectPodcast(id) {
  resetEpisodeFilters();
  setStatus("Loading episodes…");
  const podcasts = (await App.ListPodcasts()) || [];
  state.podcast = podcasts.find((podcast) => podcast.id === id);
  if (!state.podcast) {
    state.episodes = [];
    state.episode = null;
    $("#episode-toolbar").hidden = true;
    $("#active-podcast").replaceChildren();
    $("#episodes").innerHTML = `<p class="muted">Select a podcast to browse episodes.</p>`;
    return;
  }
  state.episodes = (await App.ListEpisodes(id)) || [];
  setStatus(`${state.episodes.length} episode${state.episodes.length === 1 ? "" : "s"} loaded`, "success");
  $("#episode-toolbar").hidden = false;
  $("#active-podcast").innerHTML = `<div class="active-podcast-header">${state.podcast.artworkUrl ? `<img src="${escapeHTML(state.podcast.artworkUrl)}" alt="" class="artwork">` : `<div class="artwork artwork-placeholder">P</div>`}<div class="podcast-heading"><h2>${escapeHTML(state.podcast.title)}</h2></div><div class="active-podcast-actions"><button id="copy-active-feed" class="icon-button" type="button" title="Copy feed URL" aria-label="Copy feed URL">${icon("copy")}</button></div></div>${state.podcast.description ? `<details class="podcast-description"><summary><span class="description-text">${escapeHTML(state.podcast.description)}</span></summary></details>` : ""}`;
  $("#copy-active-feed").onclick = () => {
    if (state.podcast?.feedUrl) copyText(state.podcast.feedUrl, "Feed URL");
  };
  renderEpisodes();
  bindEpisodeActions(id);
  await loadPodcasts();
}

$("#episode-search").addEventListener("input", (event) => {
  state.filters.search = event.target.value;
  clearEpisodeSelection();
  renderEpisodes();
  bindEpisodeActions(state.podcast?.id);
});
$("#unplayed-only").addEventListener("change", (event) => {
  state.filters.showAll = event.target.checked;
  clearEpisodeSelection();
  renderEpisodes();
  bindEpisodeActions(state.podcast?.id);
});
$("#episode-sort").addEventListener("change", (event) => {
  state.filters.sort = event.target.value;
  clearEpisodeSelection();
  renderEpisodes();
  bindEpisodeActions(state.podcast?.id);
});

const applyBulkPlayedState = (episodeIDs, completed) => {
  state.episodes.forEach((episode) => {
    if (!episodeIDs.has(episode.id)) return;
    episode.isCompleted = completed;
    episode.positionSeconds = completed ? Math.max(0, episode.durationSeconds || 0) : 0;
    if (completed) episode.isDownloaded = false;
  });
};
const runBulkPlayedAction = async (completed) => {
  const episodeIDs = new Set(state.selectedEpisodeIDs);
  if (!episodeIDs.size) return;
  const count = episodeIDs.size;
  try {
    setStatus(`Marking ${count} episode${count === 1 ? "" : "s"} ${completed ? "played" : "unplayed"}…`);
    const ids = Array.from(episodeIDs);
    if (completed) await App.MarkEpisodesPlayed(ids);
    else await App.MarkEpisodesUnplayed(ids);
    applyBulkPlayedState(episodeIDs, completed);
    clearEpisodeSelection();
    renderEpisodes();
    bindEpisodeActions(state.podcast?.id);
    await loadPodcasts();
    setStatus(`${count} episode${count === 1 ? "" : "s"} marked ${completed ? "played" : "unplayed"}`, "success");
  } catch (error) { showError(error); }
};
$("#mark-selected-played").onclick = () => runBulkPlayedAction(true);
$("#mark-selected-unplayed").onclick = () => runBulkPlayedAction(false);
$("#clear-selection").onclick = () => {
  clearEpisodeSelection();
  setStatus("Episode selection cleared");
};

async function play(id, position = 0, autoStart = true) {
  const episode = state.episodes.find((item) => item.id === id);
  if (!episode) return;
  try {
    setStatus("Buffering episode…");
    const source = await App.GetAudioSource(id);
    state.episode = episode;
    renderEpisodes();
    bindEpisodeActions(episode.podcastId);
    updatePlayingPodcast();
    state.suppressProgress = true;
    state.lastSavedPosition = -1;
    state.audioSource = source;
    $("#audio").src = source;
    $("#now-playing").disabled = false;
    $("#now-playing").textContent = `${state.podcast?.title || "Podcast"} — ${episode.title}`;
    restorePosition($("#audio"), source, position, () => {
      const audio = $("#audio");
      if (Number.isFinite(audio.duration) && audio.duration > 0) {
        const duration = Math.floor(audio.duration);
        episode.durationSeconds = duration;
        App.UpdateDuration(episode.id, duration).catch(showError);
      }
    });
    if (autoStart) {
      await $("#audio").play().catch((error) => {
        console.warn("Audio autoplay was not permitted; playback is ready to start.", error);
      });
      setStatus(`Playing: ${episode.title}`, "success");
    } else {
      setStatus(`Ready to play: ${episode.title}`, "success");
    }
  } catch (error) {
    state.episode = null;
    state.audioSource = "";
    state.suppressProgress = false;
    state.lastSavedPosition = -1;
    $("#audio").removeAttribute("src");
    $("#audio").load();
    $("#now-playing").disabled = true;
    $("#now-playing").textContent = "Nothing playing";
    throw error;
  }
}

$("#now-playing").onclick = async () => {
  if (!state.episode) return;
  try {
    await selectPodcast(state.episode.podcastId);
    const episodeElement = document.querySelector(`[data-episode="${state.episode.id}"]`);
    if (episodeElement) {
      episodeElement.open = true;
      episodeElement.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }
  } catch (error) { showError(error); }
};

$("#subscribe").onsubmit = async (event) => {
  event.preventDefault();
  try {
    setStatus("Subscribing and retrieving episodes…");
    await App.Subscribe($("#feed-url").value);
    $("#feed-url").value = "";
    await loadPodcasts();
    setStatus("Podcast subscribed", "success");
  } catch (error) {
    showError(error);
  }
};

$("#refresh-all").onclick = async () => {
  try {
    setStatus("Refreshing subscriptions…");
    await App.RefreshAllFeeds();
    await loadPodcasts();
    if (state.podcast) await selectPodcast(state.podcast.id);
    setStatus("Subscriptions refreshed", "success");
  } catch (error) { showError(error); }
};
$("#purge-all").onclick = async () => {
  if (!(await confirmAction("Delete all downloaded media?"))) return;
  try {
    setStatus("Purging all downloads…");
    await App.PurgeCache("all", 0);
    setStatus("All downloads purged", "success");
  } catch (error) { showError(error); }
};
const searchMeta = (result) => {
  const parts = [];
  if (result.artistName) parts.push(escapeHTML(result.artistName));
  if (result.primaryGenre) parts.push(escapeHTML(result.primaryGenre));
  if (result.trackCount) parts.push(`${result.trackCount} episode${result.trackCount === 1 ? "" : "s"}`);
  if (result.releaseDate) parts.push(`Last updated ${formatDate(result.releaseDate)}`);
  return parts.join(" · ");
};
const searchDetailHTML = (result) => {
  const description = result.description
    ? `<p class="search-result-description">${escapeHTML(result.description)}</p>`
    : `<p class="muted">No description available.</p>`;
  const updated = result.releaseDate ? `Last updated ${formatDate(result.releaseDate)}` : "Last updated date unknown";
  return `${description}<p class="search-result-meta">${updated}</p>`;
};
$("#itunes-search").onsubmit = async (event) => {
  event.preventDefault();
  try {
    setStatus("Searching iTunes…");
    const results = await App.SearchITunes($("#search-query").value);
    $("#search-view").hidden = false;
    $("#podcasts").hidden = true;
    $("#search-results").innerHTML = results.length ? results.map((result, index) => {
      const meta = searchMeta(result);
      return `<div class="search-result" data-search-result="${index}"><div class="search-result-header"><strong>${escapeHTML(result.title)}</strong><button data-search-subscribe="${index}">Subscribe</button></div>${meta ? `<p class="search-result-meta">${meta}</p>` : ""}<details class="search-result-details" data-search-details="${index}"><summary>Description and last update</summary><div class="search-result-body"><p class="muted">Loading details…</p></div></details></div>`;
    }).join("") : `<p class="muted">No podcasts found.</p>`;
    document.querySelectorAll("[data-search-subscribe]").forEach((button) => {
      button.onclick = async () => {
        const result = results[Number(button.dataset.searchSubscribe)];
        if (!result) return;
        try {
          setStatus("Subscribing and retrieving episodes…");
          await App.Subscribe(result.feedUrl);
          $("#search-results").replaceChildren();
          await loadPodcasts();
          setStatus("Podcast subscribed", "success");
        } catch (error) { showError(error); }
      };
    });
    document.querySelectorAll("[data-search-details]").forEach((details) => {
      details.addEventListener("toggle", async () => {
        if (!details.open || details.dataset.loaded === "true" || details.dataset.loading === "true") return;
        const result = results[Number(details.dataset.searchDetails)];
        const body = details.querySelector(".search-result-body");
        if (!result || !body) return;
        details.dataset.loading = "true";
        body.innerHTML = `<p class="muted">Loading details…</p>`;
        try {
          const feedDetails = await App.FeedDetails(result.feedUrl);
          details.dataset.loaded = "true";
          body.innerHTML = searchDetailHTML(feedDetails);
        } catch (error) {
          body.innerHTML = `<p class="muted">Unable to load details: ${escapeHTML(messageText(error))}</p>`;
        } finally {
          details.dataset.loading = "false";
        }
      });
    });
    setStatus(`${results.length} search result${results.length === 1 ? "" : "s"} found`, "success");
  } catch (error) { showError(error); }
};
$("#close-search").onclick = () => { $("#search-view").hidden = true; $("#podcasts").hidden = false; $("#search-results").replaceChildren(); $("#search-query").value = ""; };
$("#import-opml").onclick = async () => {
  try {
    setStatus("Importing subscriptions…");
    const results = await App.ImportOPMLDialog();
    await loadPodcasts();
    const failures = (results || []).filter((result) => result.error);
    if (failures.length) {
      const details = failures.map((result) => `${result.feedUrl}: ${result.error}`).join(" | ");
      setStatus(`Imported ${results.length - failures.length} subscription${results.length - failures.length === 1 ? "" : "s"}; ${failures.length} failed: ${details}`, "error");
    } else {
      setStatus(`Imported ${results?.length || 0} subscription${results?.length === 1 ? "" : "s"}`, "success");
    }
  } catch (error) { showError(error); }
};
$("#export-opml").onclick = async () => { try { setStatus("Exporting subscriptions…"); await App.ExportOPMLDialog(); setStatus("Subscriptions exported", "success"); } catch (error) { showError(error); } };

$("#audio").addEventListener("timeupdate", () => {
  const episode = state.episode;
  const audio = $("#audio");
  if (!episode || state.suppressProgress || audio.readyState === 0) return;
  const seconds = Math.floor(audio.currentTime);
  if (seconds <= 0 || Math.abs(seconds - state.lastSavedPosition) < 5) return;
  state.lastSavedPosition = seconds;
  App.SaveProgress(episode.id, seconds, false).catch(showError);
});
$("#audio").addEventListener("ended", async () => {
  const episode = state.episode;
  if (!episode) return;
  try {
    const duration = Math.floor($("#audio").duration);
    state.suppressProgress = false;
    state.lastSavedPosition = duration;
    await App.SaveProgress(episode.id, duration, true);
    episode.isCompleted = true;
    episode.isDownloaded = false;
    renderEpisodes();
    bindEpisodeActions(episode.podcastId);
    await loadPodcasts();
    setStatus("Episode completed and download purged", "success");
  } catch (error) { showError(error); }
});

async function restoreLastPlayed() {
  try {
    const lastPlayed = await App.GetLastPlayed();
    if (!lastPlayed?.id) return;
    await selectPodcast(lastPlayed.podcastId);
    await play(lastPlayed.id, Math.max(0, lastPlayed.positionSeconds || 0), false);
  } catch (error) {
    console.warn("Unable to restore last played episode; using default player state.", error);
    state.episode = null;
    state.audioSource = "";
    state.suppressProgress = false;
    state.lastSavedPosition = -1;
    $("#audio").removeAttribute("src");
    $("#audio").load();
    $("#now-playing").disabled = true;
    $("#now-playing").textContent = "Nothing playing";
  }
}

async function openSettings(podcastID) {
  const podcasts = (await App.ListPodcasts()) || [];
  const podcast = podcasts.find((item) => item.id === podcastID);
  if (!podcast) return;
  state.settingsPodcastID = podcastID;
  $("#settings-podcast").textContent = podcast.title;
  $("#custom-ua").value = podcast.customUserAgent || "";
  $("#copy-feed-url").onclick = () => copyText(podcast.feedUrl, "Feed URL");
  $("#settings").showModal();
}

$("#save-settings").onclick = async () => {
  if (state.settingsPodcastID === null) return;
  const podcastID = state.settingsPodcastID;
  try {
    await App.SetPodcastUserAgent(podcastID, $("#custom-ua").value.trim());
    $("#settings").close();
    setStatus("Podcast settings saved", "success");
    if (state.podcast?.id === podcastID) await selectPodcast(podcastID);
    else await loadPodcasts();
  } catch (error) { showError(error); }
};
$("#cancel-settings").onclick = () => $("#settings").close();

async function watchDownloads() {
  try {
    const runtime = await waitForRuntime();
    runtime.EventsOn("podcasts:download-complete", async (episodeID) => {
      const episode = state.episode;
      if (!episode || episode.id !== Number(episodeID)) return;
      if (state.audioSource !== episode.audioUrl) return;
      const audio = $("#audio");
      const position = audio.currentTime;
      const wasPlaying = !audio.paused;
      try {
        const localSource = await App.GetAudioSource(episode.id);
        if (localSource === state.audioSource) return;
        state.suppressProgress = true;
        state.lastSavedPosition = -1;
        state.audioSource = localSource;
        audio.src = localSource;
        audio.load();
        restorePosition(audio, localSource, position, () => {
          if (wasPlaying) {
            audio.play().catch((error) => console.warn("Unable to resume after local handoff.", error));
          }
          setStatus("Switched to local copy", "success");
        });
      } catch (error) { showError(error); }
    });
  } catch (error) {
    console.warn("Download-complete events are unavailable.", error);
  }
}

initializeTheme();
resetEpisodeFilters();
initializeLayout();
watchDownloads();
loadPodcasts().then(restoreLastPlayed).catch((error) => {
  $("#episodes").innerHTML = `<p class="muted">${escapeHTML(messageText(error))}</p>`;
  showError(error);
});
