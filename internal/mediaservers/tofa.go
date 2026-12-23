package mediaservers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// KindTofa is tofa (tofa.tv), a self-hosted media server. Mediarium talks to
// its REST API at the address you open it at, with an API key (created in
// the admin area, in the API section, starting with "tofa_") sent as
// "Authorization: Bearer tofa_…". The API is documented at
// https://docs.tofa.tv/api.html and its machine-readable form at
// https://docs.tofa.tv/api-spec.json.
//
// What is used (all under /api/v1):
//   - GET  /auth/status: no key needed; says whether this is a tofa server.
//   - GET  /system/info: version and server id (needs the key).
//   - GET  /libraries: each library with its folders ("paths").
//   - POST /libraries/{id}/scan/scoped with {"paths": [...]}: scans just the
//     given folders, which must be inside the library's folders.
//   - POST /libraries/{id}/scan: scans the whole library.
//
// The scans are marked "Requires an admin account's token" in the docs. A key
// limited to Read only (or Read only plus stopping streams, or metadata and
// artwork edits) is refused with 403, so the key needs full access. Keys also
// only work on a direct connection to the server, not through tofa's relay.
//
// tofa has no lookup by TMDB id that is documented for API keys, so there are
// no "Watch in tofa" links, no tags and no watched sync.
const KindTofa Kind = "tofa"

type tofaLibrary struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	MediaType string   `json:"media_type"`
	Path      string   `json:"path"`
	Paths     []string `json:"paths"`
}

// locations are the folders of the library: "paths", or the single "path" of
// a library that has only that.
func (l tofaLibrary) locations() []string {
	var out []string
	for _, p := range l.Paths {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 && strings.TrimSpace(l.Path) != "" {
		out = []string{strings.TrimSpace(l.Path)}
	}
	return out
}

// tofaAPIPath matches the end of an address that already names the API.
var tofaAPIPath = regexp.MustCompile(`(?i)/api(?:/v1)?/?$`)

// tofaBase is the server's address without a trailing slash and without
// /api/v1, so both "http://host:33333" and "http://host:33333/api/v1" work.
func tofaBase(s Server) (string, error) {
	base, err := NormalizeURL(s.BaseURL)
	if err != nil {
		return "", userErr(err, "The server address is not valid: %v", err)
	}
	return strings.TrimRight(tofaAPIPath.ReplaceAllString(base, ""), "/"), nil
}

// tofaError is an error answer of tofa: the status and what the server said.
type tofaError struct {
	code    int
	message string
}

func (e *tofaError) Error() string {
	if e.message == "" {
		return fmt.Sprintf("HTTP %d", e.code)
	}
	return fmt.Sprintf("HTTP %d: %s", e.code, e.message)
}

// tofaToken is the API key as it goes into the Authorization header: without
// the spaces or line breaks a copy and paste can add around it. A key that
// still holds a control character inside could not be sent in a header at all.
func tofaToken(s Server) (string, error) {
	token := strings.TrimSpace(s.Token)
	for _, r := range token {
		if r < 0x20 || r == 0x7f {
			return "", userErr(nil, "The tofa API key holds a line break or another control character. Copy it again, as one line, and save.")
		}
	}
	return token, nil
}

// tofaDo sends one request to the tofa API (path starts with /api/v1) and
// decodes the JSON answer into out when it is not nil. Unlike do, it keeps the
// server's own error text, so a refused scan says why. The key travels in a
// header only, never in the URL.
func (c *Client) tofaDo(ctx context.Context, s Server, method, path string, auth bool, body, out any) error {
	base, err := tofaBase(s)
	if err != nil {
		return err
	}
	req, err := newRequest(ctx, s.Kind, method, base, path, nil, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mediarium/"+c.Version)
	if auth {
		token, err := tofaToken(s)
		if err != nil {
			return err
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return unreachable(s, base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
		var msg struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		te := &tofaError{code: resp.StatusCode}
		if json.Unmarshal(raw, &msg) == nil {
			te.message = strings.TrimSpace(msg.Message)
			if te.message == "" {
				te.message = strings.TrimSpace(msg.Error)
			}
			if len(te.message) > 300 {
				te.message = te.message[:300]
			}
		}
		return te
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil
	}
	limit := c.MaxBytes
	if limit <= 0 {
		limit = maxAnswerBytes
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return fmt.Errorf("read %s response: %w", s.Kind.Label(), err)
	}
	if head := strings.ToLower(string(bytes.TrimSpace(data[:min(len(data), 512)]))); strings.Contains(head, "<html") || strings.HasPrefix(head, "<!doctype html") {
		return fmt.Errorf("%w: a web page", errUnrecognised)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%w: %v", errUnrecognised, err)
	}
	return nil
}

// tofaExplain turns an error from tofaDo into the message people see. A 401 or
// 403 keeps what tofa said, so a key that is too limited can be told from a
// key that is wrong.
func tofaExplain(s Server, err error) error {
	var te *tofaError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &te):
		said := ""
		if te.message != "" {
			said = ` tofa said: "` + strings.TrimRight(te.message, ". ") + `".`
		}
		switch te.code {
		case http.StatusUnauthorized:
			if strings.TrimSpace(s.Token) == "" {
				return userErr(err, "tofa needs an API key. Add it and test again.")
			}
			return userErr(err, "tofa refused the API key (401).%s Check that it was copied completely (it starts with tofa_), is not revoked or expired, and that you use the address of the server itself, not tofa's remote access.", said)
		case http.StatusForbidden:
			return userErr(err, "tofa refused this request (403).%s The API key needs full access: a key limited to Read only, or to metadata and artwork edits, cannot start scans. Create a new key without a limit in the admin area of tofa, in the API section.", said)
		case http.StatusNotFound:
			return userErr(err, "That address answered, but it does not look like a tofa server. Check the address and port (and the server type).")
		}
		return userErr(err, "tofa answered with an error (HTTP %d).%s Check the server's own logs.", te.code, said)
	case errors.Is(err, errUnrecognised):
		return userErr(err, "That address answered, but it does not look like a tofa server. Check the address and port (and the server type).")
	}
	return explain(s, err)
}

func (c *Client) tofaLibraries(ctx context.Context, s Server) ([]tofaLibrary, error) {
	var libs []tofaLibrary
	if err := c.tofaDo(ctx, s, http.MethodGet, "/api/v1/libraries", true, nil, &libs); err != nil {
		return nil, tofaExplain(s, err)
	}
	return libs, nil
}

func (c *Client) tofaTest(ctx context.Context, s Server) (TestResult, error) {
	var status struct {
		Claimed  bool   `json:"claimed"`
		ServerID string `json:"server_id"`
	}
	// No key is sent here: this tells a tofa server from any other address.
	if err := c.tofaDo(ctx, s, http.MethodGet, "/api/v1/auth/status", false, nil, &status); err != nil {
		var te *tofaError
		switch {
		case errors.As(err, &te) && te.code != http.StatusNotFound:
			return TestResult{}, tofaExplain(s, err)
		case errors.As(err, &te), errors.Is(err, errUnrecognised):
			return TestResult{}, userErr(err, "That address answered, but it does not look like a tofa server. Use the address you open tofa at in your browser (port 33333 unless you changed it).")
		}
		return TestResult{}, err // the server could not be reached
	}
	if strings.TrimSpace(s.Token) == "" {
		return TestResult{}, userErr(nil, "tofa needs an API key. Add it and test again.")
	}
	if _, err := tofaToken(s); err != nil {
		return TestResult{}, err
	}
	var info struct {
		Version  string `json:"version"`
		ServerID string `json:"server_id"`
	}
	if err := c.tofaDo(ctx, s, http.MethodGet, "/api/v1/system/info", true, nil, &info); err != nil {
		return TestResult{}, tofaExplain(s, err)
	}
	libs, err := c.tofaLibraries(ctx, s)
	if err != nil {
		return TestResult{}, err
	}
	res := TestResult{ServerName: "tofa", Version: info.Version, ServerID: info.ServerID, Libraries: []Library{}}
	if res.ServerID == "" {
		res.ServerID = status.ServerID
	}
	for _, l := range libs {
		locs := l.locations()
		if locs == nil {
			locs = []string{}
		}
		res.Libraries = append(res.Libraries, Library{ID: l.ID, Title: l.Name, Type: l.MediaType, Locations: locs})
	}
	return res, nil
}

// tofaScanLibrary scans a whole library.
func (c *Client) tofaScanLibrary(ctx context.Context, s Server, id string) error {
	return tofaExplain(s, c.tofaDo(ctx, s, http.MethodPost, "/api/v1/libraries/"+url.PathEscape(id)+"/scan", true, nil, nil))
}

// tofaScanPaths scans only the given folders of one library.
func (c *Client) tofaScanPaths(ctx context.Context, s Server, id string, paths []string) error {
	return tofaExplain(s, c.tofaDo(ctx, s, http.MethodPost, "/api/v1/libraries/"+url.PathEscape(id)+"/scan/scoped", true, map[string]any{"paths": paths}, nil))
}

func (c *Client) tofaRefreshAll(ctx context.Context, s Server) error {
	libs, err := c.tofaLibraries(ctx, s)
	if err != nil {
		return err
	}
	// A library that fails does not stop the others: they are all scanned, and the first failure is returned.
	var first error
	for _, l := range libs {
		if err := c.tofaScanLibrary(ctx, s, l.ID); err != nil {
			if first == nil {
				first = err
			} else {
				slog.Warn("media server: a library could not be scanned", "server", s.Name, "library", l.Name, "error", err)
			}
		}
	}
	return first
}

// tofaLibraryFor finds the library whose folder holds path, taking the most
// specific folder when several do. It returns "" when none does.
func tofaLibraryFor(libs []tofaLibrary, path string) string {
	best, bestLen := "", -1
	for _, l := range libs {
		for _, loc := range l.locations() {
			if _, ok := within(path, loc); ok && len(comparable(loc)) > bestLen {
				best, bestLen = l.ID, len(comparable(loc))
			}
		}
	}
	return best
}

// tofaRefreshFolders asks tofa to scan just the folders that changed, one
// scoped scan per library. A movie or show folder outside every library gets
// a scan of all of them instead, as with Silo: tofa would refuse the folder
// and the new title would never show up. Book folders outside every library
// are left alone.
func (c *Client) tofaRefreshFolders(ctx context.Context, s Server, kind MediaKind, folders []string) ([]string, error) {
	libs, err := c.tofaLibraries(ctx, s)
	if err != nil {
		return nil, err
	}
	var order []string // library ids in the order they were first needed
	byLib := map[string][]string{}
	seen := map[string]bool{}
	outside := ""
	for _, f := range folders {
		p := MapPath(f, s.PathMap)
		if seen[p] {
			continue
		}
		seen[p] = true
		id := tofaLibraryFor(libs, p)
		if id == "" {
			if outside == "" {
				outside = p
			}
			continue
		}
		if _, ok := byLib[id]; !ok {
			order = append(order, id)
		}
		byLib[id] = append(byLib[id], p)
	}
	var done []string
	for _, id := range order {
		if err := c.tofaScanPaths(ctx, s, id, byLib[id]); err != nil {
			return done, err
		}
		done = append(done, byLib[id]...)
	}
	if outside != "" && kind != MediaBook {
		slog.Warn("media server: a new folder is not inside any of the server's libraries, so the whole library is scanned. Add a folder mapping for it in the media server settings.", "server", s.Name, "folder", outside)
		if err := c.tofaRefreshAll(ctx, s); err != nil {
			return done, err
		}
		done = append(done, "whole library (a new folder is not inside any of this server's libraries)")
	}
	return done, nil
}
