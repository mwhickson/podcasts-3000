package podcasts

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type feedDocument struct {
	Channel  feedChannel `xml:"channel"`
	Title    string      `xml:"title"`
	Subtitle string      `xml:"subtitle"`
	Entry    []feedEntry `xml:"entry"`
}
type feedChannel struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	Summary     string `xml:"summary"`
	Links       []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
		Type string `xml:"type,attr"`
	} `xml:"link"`
	Image struct {
		Href string `xml:"href,attr"`
	} `xml:"image"`
	Artwork string     `xml:"-"`
	Items   []feedItem `xml:"item"`
}
type feedItem struct {
	GUID        string `xml:"guid"`
	Title       string `xml:"title"`
	Description string `xml:"description"`
	Summary     string `xml:"summary"`
	PubDate     string `xml:"pubDate"`
	Published   string `xml:"published"`
	Enclosure   struct {
		URL string `xml:"url,attr"`
	} `xml:"enclosure"`
	Links []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
		Type string `xml:"type,attr"`
	} `xml:"link"`
	Duration       string `xml:"duration"`
	ITunesDuration string `xml:"itunes:duration"`
}
type feedEntry struct {
	ID        string `xml:"id"`
	Title     string `xml:"title"`
	Summary   string `xml:"summary"`
	Published string `xml:"published"`
	Links     []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
		Type string `xml:"type,attr"`
	} `xml:"link"`
}

func (s *Store) fetch(ctx context.Context, feedURL, customUA string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create feed request: %w", err)
	}
	ua := DefaultUserAgent
	if strings.TrimSpace(customUA) != "" {
		ua = customUA
	}
	req.Header.Set("User-Agent", ua)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch feed: HTTP %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}

func parseDate(value string) *time.Time {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC822, "2 Jan 06 15:04 MST", "Mon, 2 Jan 2006 15:04:05 -0700"} {
		if t, err := time.Parse(layout, strings.TrimSpace(value)); err == nil {
			return &t
		}
	}
	return nil
}

func parseDuration(value string) int {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) == 0 {
		return 0
	}
	total := 0
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0
		}
		total = total*60 + n
	}
	return total
}

func htmlToText(value string) string {
	var text strings.Builder
	for i := 0; i < len(value); {
		if value[i] != '<' {
			text.WriteByte(value[i])
			i++
			continue
		}
		end := strings.IndexByte(value[i+1:], '>')
		if end < 0 {
			text.WriteString(value[i:])
			break
		}
		tag := strings.TrimSpace(value[i+1 : i+1+end])
		lowerTag := strings.ToLower(tag)
		switch {
		case strings.HasPrefix(lowerTag, "br"), strings.HasPrefix(lowerTag, "/p"), strings.HasPrefix(lowerTag, "p "),
			strings.HasPrefix(lowerTag, "p"), strings.HasPrefix(lowerTag, "/div"), strings.HasPrefix(lowerTag, "div "),
			strings.HasPrefix(lowerTag, "div"), strings.HasPrefix(lowerTag, "/li"), strings.HasPrefix(lowerTag, "li "),
			strings.HasPrefix(lowerTag, "li"):
			text.WriteByte('\n')
		}
		i += end + 2
	}
	decoded := strings.ReplaceAll(html.UnescapeString(text.String()), "\r\n", "\n")
	lines := strings.Split(decoded, "\n")
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			normalized = append(normalized, line)
		}
	}
	return strings.Join(normalized, "\n")
}

func parseFeed(data []byte) (Podcast, []Episode, error) {
	var doc feedDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return Podcast{}, nil, fmt.Errorf("parse feed XML: %w", err)
	}
	ch := doc.Channel
	description := ch.Description
	if description == "" {
		description = ch.Summary
	}
	if description == "" {
		description = doc.Subtitle
	}
	artwork := ch.Image.Href
	for _, link := range ch.Links {
		if artwork == "" && link.Rel == "image" {
			artwork = link.Href
		}
	}
	siteURL := ""
	for _, link := range ch.Links {
		if link.Rel == "" || link.Rel == "alternate" {
			siteURL = link.Href
			break
		}
	}
	title := strings.TrimSpace(ch.Title)
	if title == "" {
		title = strings.TrimSpace(doc.Title)
	}
	p := Podcast{Title: title, Description: htmlToText(description), SiteURL: siteURL, ArtworkURL: artwork}
	if p.Title == "" {
		p.Title = "Untitled podcast"
	}
	var episodes []Episode
	for _, item := range ch.Items {
		audio := strings.TrimSpace(item.Enclosure.URL)
		if audio == "" {
			for _, link := range item.Links {
				if link.Rel == "enclosure" || strings.HasPrefix(link.Type, "audio/") {
					audio = link.Href
					break
				}
			}
		}
		title := strings.TrimSpace(item.Title)
		if audio == "" || title == "" {
			continue
		}
		guid := strings.TrimSpace(item.GUID)
		if guid == "" {
			guid = audio
		}
		desc := htmlToText(item.Description)
		if desc == "" {
			desc = htmlToText(item.Summary)
		}
		date := item.PubDate
		if date == "" {
			date = item.Published
		}
		duration := item.Duration
		if strings.TrimSpace(duration) == "" {
			duration = item.ITunesDuration
		}
		episodes = append(episodes, Episode{GUID: guid, Title: title, Description: desc, AudioURL: audio, PubDate: parseDate(date), DurationSeconds: parseDuration(duration)})
	}
	if len(episodes) == 0 {
		for _, entry := range doc.Entry {
			audio := ""
			for _, link := range entry.Links {
				if link.Rel == "enclosure" || strings.HasPrefix(link.Type, "audio/") {
					audio = link.Href
					break
				}
			}
			title := strings.TrimSpace(entry.Title)
			if audio != "" && title != "" {
				guid := strings.TrimSpace(entry.ID)
				if guid == "" {
					guid = audio
				}
				episodes = append(episodes, Episode{GUID: guid, Title: title, Description: htmlToText(entry.Summary), AudioURL: audio, PubDate: parseDate(entry.Published)})
			}
		}
	}
	return p, episodes, nil
}

// FeedDetails fetches a feed without subscribing so search results can show a
// description and the most recent episode date before the user subscribes.
func (s *Store) FeedDetails(ctx context.Context, feedURL string) (SearchResult, error) {
	if _, err := url.ParseRequestURI(feedURL); err != nil {
		return SearchResult{}, fmt.Errorf("invalid feed URL: %w", err)
	}
	data, err := s.fetch(ctx, feedURL, "")
	if err != nil {
		return SearchResult{}, err
	}
	podcast, episodes, err := parseFeed(data)
	if err != nil {
		return SearchResult{}, err
	}
	result := SearchResult{
		FeedURL:     feedURL,
		Title:       podcast.Title,
		Description: podcast.Description,
		ArtworkURL:  podcast.ArtworkURL,
	}
	for _, episode := range episodes {
		if episode.PubDate == nil {
			continue
		}
		if result.ReleaseDate == nil || episode.PubDate.After(*result.ReleaseDate) {
			published := *episode.PubDate
			result.ReleaseDate = &published
		}
	}
	return result, nil
}

func (s *Store) Subscribe(ctx context.Context, feedURL string) (Podcast, error) {
	if _, err := url.ParseRequestURI(feedURL); err != nil {
		return Podcast{}, fmt.Errorf("invalid feed URL: %w", err)
	}
	data, err := s.fetch(ctx, feedURL, "")
	if err != nil {
		return Podcast{}, err
	}
	p, episodes, err := parseFeed(data)
	if err != nil {
		return Podcast{}, err
	}
	p.FeedURL = feedURL
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Podcast{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO podcasts(feed_url,title,description,site_url,artwork_url,last_refreshed_at) VALUES(?,?,?,?,?,CURRENT_TIMESTAMP) ON CONFLICT(feed_url) DO UPDATE SET title=excluded.title,description=excluded.description,site_url=excluded.site_url,artwork_url=excluded.artwork_url,last_refreshed_at=CURRENT_TIMESTAMP`, p.FeedURL, p.Title, p.Description, p.SiteURL, p.ArtworkURL)
	if err != nil {
		return Podcast{}, fmt.Errorf("save podcast: %w", err)
	}
	var customUserAgent sql.NullString
	if err = tx.QueryRowContext(ctx, `SELECT id, custom_user_agent FROM podcasts WHERE feed_url=?`, feedURL).Scan(&p.ID, &customUserAgent); err != nil {
		return Podcast{}, err
	}
	p.CustomUserAgent = customUserAgent.String
	for _, ep := range episodes {
		_, err = tx.ExecContext(ctx, `INSERT INTO episodes(podcast_id,guid,title,description,pub_date,audio_url,duration_seconds) VALUES(?,?,?,?,?,?,?) ON CONFLICT(podcast_id,guid) DO UPDATE SET title=excluded.title,description=excluded.description,pub_date=excluded.pub_date,audio_url=excluded.audio_url,duration_seconds=excluded.duration_seconds`, p.ID, ep.GUID, ep.Title, ep.Description, ep.PubDate, ep.AudioURL, ep.DurationSeconds)
		if err != nil {
			return Podcast{}, fmt.Errorf("save episode: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return Podcast{}, err
	}
	return p, nil
}

func (s *Store) RefreshFeeds(ctx context.Context, podcastID int64) error {
	var p Podcast
	var customUserAgent sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT id,feed_url,title,description,site_url,artwork_url,custom_user_agent FROM podcasts WHERE id=?`, podcastID).Scan(&p.ID, &p.FeedURL, &p.Title, &p.Description, &p.SiteURL, &p.ArtworkURL, &customUserAgent); err != nil {
		return err
	}
	p.CustomUserAgent = customUserAgent.String
	data, err := s.fetch(ctx, p.FeedURL, p.CustomUserAgent)
	if err != nil {
		return err
	}
	parsed, episodes, err := parseFeed(data)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `UPDATE podcasts SET title=?,description=?,site_url=?,artwork_url=?,last_refreshed_at=CURRENT_TIMESTAMP WHERE id=?`, parsed.Title, parsed.Description, parsed.SiteURL, parsed.ArtworkURL, podcastID)
	if err != nil {
		return err
	}
	for _, ep := range episodes {
		if _, err = tx.ExecContext(ctx, `INSERT INTO episodes(podcast_id,guid,title,description,pub_date,audio_url,duration_seconds) VALUES(?,?,?,?,?,?,?) ON CONFLICT(podcast_id,guid) DO UPDATE SET title=excluded.title,description=excluded.description,pub_date=excluded.pub_date,audio_url=excluded.audio_url,duration_seconds=excluded.duration_seconds`, podcastID, ep.GUID, ep.Title, ep.Description, ep.PubDate, ep.AudioURL, ep.DurationSeconds); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SetPodcastUserAgent(ctx context.Context, id int64, ua string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE podcasts SET custom_user_agent=? WHERE id=?`, strings.TrimSpace(ua), id)
	return err
}
func (s *Store) ListPodcasts(ctx context.Context) ([]Podcast, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.id,p.feed_url,p.title,COALESCE(p.description,''),COALESCE(p.site_url,''),COALESCE(p.artwork_url,''),COALESCE(p.artwork_local_path,''),COALESCE(p.custom_user_agent,''),p.last_refreshed_at,
		EXISTS(SELECT 1 FROM episodes e LEFT JOIN playback_state ps ON ps.episode_id=e.id WHERE e.podcast_id=p.id AND e.pub_date >= datetime('now','-1 month') AND COALESCE(ps.is_completed,0)=0),
		EXISTS(SELECT 1 FROM episodes e WHERE e.podcast_id=p.id AND e.is_downloaded=1 AND e.local_cache_path IS NOT NULL AND e.local_cache_path != '')
		FROM podcasts p ORDER BY p.title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Podcast, 0)
	for rows.Next() {
		var p Podcast
		var refreshedAt nullableTime
		if err := rows.Scan(&p.ID, &p.FeedURL, &p.Title, &p.Description, &p.SiteURL, &p.ArtworkURL, &p.ArtworkLocalPath, &p.CustomUserAgent, &refreshedAt, &p.HasRecentUnplayed, &p.HasCachedEpisodes); err != nil {
			return nil, err
		}
		p.LastRefreshedAt = refreshedAt.value
		result = append(result, p)
	}
	return result, rows.Err()
}
