package importlists

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// StevenLuAddress is where Steven Lu's popular movies list is published, a
// plain JSON file that is refreshed every day. Radarr reads the same file.
const StevenLuAddress = "https://popular-movies-data.stevenlu.com/movies.json"

// ParseStevenLu reads the list's JSON: an array of movies, each with a title
// and its TMDB and IMDb ids. An entry with neither id is skipped.
func ParseStevenLu(body []byte) ([]Item, error) {
	var rows []struct {
		Title  string `json:"title"`
		TMDBID int    `json:"tmdb_id"`
		IMDBID string `json:"imdb_id"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, errors.New("That isn't Steven Lu's list. The address answered with something else")
	}
	out := make([]Item, 0, len(rows))
	for _, r := range rows {
		imdb := strings.TrimSpace(r.IMDBID)
		if r.TMDBID <= 0 && !strings.HasPrefix(imdb, "tt") {
			continue
		}
		if !strings.HasPrefix(imdb, "tt") {
			imdb = ""
		}
		out = append(out, Item{Kind: "movie", TMDBID: r.TMDBID, IMDBID: imdb, Title: strings.TrimSpace(r.Title)})
	}
	return out, nil
}

// StevenLuItems downloads the list from address and reads it. The address is
// a parameter so tests can use a local server.
func StevenLuItems(ctx context.Context, address string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("build list request: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := newClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("download Steven Lu's list: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxCSVBytes+1))
	if err != nil {
		return nil, fmt.Errorf("download Steven Lu's list: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, &RateLimitError{Service: "Steven Lu's list", RetryAfter: retryAfter(resp.Header)}
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("download Steven Lu's list: unexpected status %d", resp.StatusCode)
	case len(body) > MaxCSVBytes:
		return nil, errors.New("That file is too big to be a list")
	}
	return ParseStevenLu(body)
}
