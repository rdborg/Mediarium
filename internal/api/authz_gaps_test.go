package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
)

// newSearchGrabTMDB is newExtrasTMDB with the two searches a grab from the
// Search page makes to find the title behind a release name.
func newSearchGrabTMDB(t *testing.T) *httptest.Server {
	t.Helper()
	extras := newExtrasTMDB(t)
	target, err := url.Parse(extras.URL)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/search/movie", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{
			{"id": 603, "title": "Hard Movie", "release_date": "2001-05-01"},
			{"id": 604, "title": "Family Movie", "release_date": "2001-05-01"},
		}})
	})
	mux.HandleFunc("/search/tv", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{
			{"id": 1399, "name": "Fixture Show", "first_air_date": "2011-04-17"},
			{"id": 1400, "name": "Grown Up Show", "first_air_date": "2011-04-17"},
		}})
	})
	mux.Handle("/", httputil.NewSingleHostReverseProxy(target))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// An account's age limit holds on every way of adding a title, not only the
// Add button: picking a release in Search for a title that is not in the
// library adds that title, so it is checked the same way.
func TestAgeLimitHoldsWhenAGrabFromSearchAddsATitle(t *testing.T) {
	server, base, admin := loginNewServer(t)
	server.TestSetTMDBBaseURL("fixture-tmdb-key", newSearchGrabTMDB(t).URL)
	releases := []string{
		"Hard.Movie.2001.1080p.WEB-DL.x264-GRP",
		"Family.Movie.2001.1080p.WEB-DL.x264-GRP",
		"Grown.Up.Show.S01E01.1080p.WEB-DL.x264-GRP",
		"Fixture.Show.S01E01.1080p.WEB-DL.x264-GRP",
	}
	indexer := newTVIndexerWith(t, releases)
	postJSON[map[string]any](t, admin, base+"/api/indexers", map[string]any{
		"name": "Indexer", "definitionId": "fixture", "baseUrl": indexer.URL, "apiKey": "k",
	}, http.StatusCreated)
	kim, kimID := extrasMember(t, admin, base, "kim", false) // adds directly
	postJSONMethod[map[string]any](t, admin, http.MethodPut, base+"/api/requests/settings",
		map[string]any{"ageLimits": map[string]any{fmt.Sprint(kimID): map[string]any{"maxRating": "PG-13", "blockUnrated": false}}}, http.StatusOK)

	offered := map[string]string{} // release title -> the reference a search handed out
	for _, r := range getJSON[[]map[string]any](t, kim, base+"/api/search?q=movie") {
		offered[r["title"].(string)] = r["downloadUrl"].(string)
	}
	if len(offered) != len(releases) {
		t.Fatalf("the search should show every release, got %v", offered)
	}
	grab := func(release string) int {
		t.Helper()
		status, _ := doJSONStatus(t, kim, http.MethodPost, base+"/api/search/grab", map[string]any{
			"releaseTitle": release, "downloadUrl": offered[release], "sizeBytes": 1000,
		})
		return status
	}

	for _, release := range []string{"Hard.Movie.2001.1080p.WEB-DL.x264-GRP", "Grown.Up.Show.S01E01.1080p.WEB-DL.x264-GRP"} {
		if status := grab(release); status != http.StatusForbidden {
			t.Errorf("%s is above kim's age limit and was not refused: %d", release, status)
		}
	}
	if list := getJSON[[]map[string]any](t, admin, base+"/api/movies"); len(list) != 0 {
		t.Fatalf("a grab added a movie above the age limit: %v", list)
	}
	if list := getJSON[[]map[string]any](t, admin, base+"/api/series"); len(list) != 0 {
		t.Fatalf("a grab added a show above the age limit: %v", list)
	}

	// Titles within the limit still go through the same door.
	if status := grab("Family.Movie.2001.1080p.WEB-DL.x264-GRP"); status == http.StatusForbidden {
		t.Errorf("a title within the age limit was refused: %d", status)
	}
	if list := getJSON[[]map[string]any](t, admin, base+"/api/movies"); len(list) != 1 || list[0]["title"] != "Family Movie" {
		t.Fatalf("the movie within the limit should have been added: %v", list)
	}
	if status := grab("Fixture.Show.S01E01.1080p.WEB-DL.x264-GRP"); status == http.StatusForbidden {
		t.Errorf("a show within the age limit was refused: %d", status)
	}
	waitBackground(t, server)
}

// Adding a release to an artist is an add like any other: an account needs
// the music permission and "add titles themselves" for it, not only "manage".
func TestAddingAnAlbumNeedsTheRightToAdd(t *testing.T) {
	_, base, admin := loginNewServer(t)
	for _, tc := range []struct {
		name  string
		perms map[string]any
	}{
		{"has to ask", map[string]any{"addDirect": false, "music": true, "manage": true}},
		{"music is off", map[string]any{"addDirect": true, "music": false, "manage": true}},
		{"may not manage", map[string]any{"addDirect": true, "music": true, "manage": false}},
	} {
		perms := map[string]any{"addDirect": true, "movies": true, "tv": true, "music": true, "books": true, "releases": true, "manage": true, "retry": true, "subtitles": true, "play": true}
		for k, v := range tc.perms {
			perms[k] = v
		}
		name := strings.ReplaceAll(tc.name, " ", "")
		postJSON[map[string]any](t, admin, base+"/api/users", map[string]any{"username": name, "password": name + "-password-1", "role": "member", "permissions": perms}, http.StatusCreated)
		c := newJarClient()
		postJSON[map[string]any](t, c, base+"/api/auth/login", map[string]string{"username": name, "password": name + "-password-1"}, http.StatusOK)
		status, out := doJSONStatus(t, c, http.MethodPost, base+"/api/music/artists/1/albums", map[string]any{"mbid": "00000000-0000-0000-0000-000000000000"})
		if status != http.StatusForbidden {
			t.Errorf("%s: adding an album answered %d, not 403: %v", tc.name, status, out)
		}
	}
	// An account with all three rights gets past the permission check (the
	// artist does not exist, so it ends in 404).
	postJSON[map[string]any](t, admin, base+"/api/users", map[string]any{"username": "all", "password": "all-password-1", "role": "member"}, http.StatusCreated)
	c := newJarClient()
	postJSON[map[string]any](t, c, base+"/api/auth/login", map[string]string{"username": "all", "password": "all-password-1"}, http.StatusOK)
	if status, out := doJSONStatus(t, c, http.MethodPost, base+"/api/music/artists/1/albums", map[string]any{"mbid": "00000000-0000-0000-0000-000000000000"}); status == http.StatusForbidden {
		t.Errorf("an account with every right was refused: %v", out)
	}
}

// A key may be told that a calendar address or a Kobo address exists, never
// what it is: the address keeps working after the key is revoked.
func TestAPIKeyNeverReadsASecretAddress(t *testing.T) {
	e := newSignInEnv(t, nil)
	e.must(e.admin, "POST", "/api/calendar/feed", nil, http.StatusOK)
	e.must(e.admin, "POST", "/api/auth/ereader/kobo", nil, http.StatusOK)
	key := e.must(e.admin, "POST", "/api/auth/api-keys", map[string]any{"name": "script"}, http.StatusCreated)["key"].(string)
	anon := e.client()

	// The signed-in browser still sees both.
	if path, _ := e.must(e.admin, "GET", "/api/calendar/feed", nil, http.StatusOK)["path"].(string); path == "" {
		t.Fatal("the browser should see the calendar address")
	}
	if kobo, _ := e.must(e.admin, "GET", "/api/auth/ereader", nil, http.StatusOK)["kobo"].(map[string]any); kobo["path"] == nil || kobo["path"] == "" {
		t.Fatalf("the browser should see the Kobo address: %v", kobo)
	}

	feed := e.must(anon, "GET", "/api/calendar/feed", nil, http.StatusOK, "X-API-Key", key)
	if feed["on"] != true || feed["path"] != nil {
		t.Errorf("a key reads the calendar address: %v", feed["_raw"])
	}
	reader := e.must(anon, "GET", "/api/auth/ereader", nil, http.StatusOK, "X-API-Key", key)
	kobo, _ := reader["kobo"].(map[string]any)
	if kobo["on"] != true || kobo["path"] != nil {
		t.Errorf("a key reads the Kobo address: %v", reader["_raw"])
	}
}

// newJarClient is a browser that keeps its cookies.
func newJarClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}
