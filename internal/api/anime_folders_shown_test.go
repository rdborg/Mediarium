package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// The anime folders stay in use with the Anime module off (their shows keep
// their folder), so the warnings about them have to say which folders they
// are and lead to the page that has them (discussion #269).
func TestMissingAnimeFoldersSayWhatTheyAre(t *testing.T) {
	_, base, client := loginNewServer(t)
	putJSONStatus(t, client, base+"/api/settings", map[string]any{"tvPath": t.TempDir()}, http.StatusOK)
	putJSONStatus(t, client, base+"/api/settings/anime", map[string]any{"path": "/no-such-anime", "moviesPath": "/no-such-anime-films"}, http.StatusOK)

	h := healthByID(t, client, base)
	for id, title := range map[string]string{"anime-folder-missing": "Anime folder not found", "anime-movies-folder-missing": "Anime movies folder not found"} {
		it := h[id]
		if it == nil {
			t.Fatalf("no %s in %v", id, keysOf(h))
		}
		if !strings.HasPrefix(it["title"].(string), title) {
			t.Errorf("%s: title %q", id, it["title"])
		}
		if p := it["action"].(map[string]any)["path"]; p != "/settings/modules" {
			t.Errorf("%s leads to %v", id, p)
		}
	}
	keys := func() map[string]bool {
		out := map[string]bool{}
		for _, f := range getJSON[map[string]any](t, client, base+"/api/dashboard")["folders"].([]any) {
			out[f.(map[string]any)["key"].(string)] = true
		}
		return out
	}
	if k := keys(); !k["tv-extra-anime"] || !k["movies-extra-anime"] {
		t.Errorf("the Dashboard doesn't name the anime folders: %v", k)
	}

	// Emptying them ends the warnings, also with the module off.
	putJSONStatus(t, client, base+"/api/settings/anime", map[string]any{"path": "", "moviesPath": ""}, http.StatusOK)
	h = healthByID(t, client, base)
	if h["anime-folder-missing"] != nil || h["anime-movies-folder-missing"] != nil {
		t.Errorf("still warns: %v", keysOf(h))
	}
	if k := keys(); k["tv-extra-anime"] || k["movies-extra-anime"] {
		t.Errorf("still on the Dashboard: %v", k)
	}
}

// The look an administrator picks for new browsers is in the page itself, for
// people who aren't signed in too (discussion #267).
func TestDefaultLookIsInThePage(t *testing.T) {
	_, base, client := loginNewServer(t)
	page := func(path string) string {
		t.Helper()
		res, err := http.Get(base + path) // no session
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var b strings.Builder
		buf := make([]byte, 64<<10)
		for {
			n, err := res.Body.Read(buf)
			b.Write(buf[:n])
			if err != nil {
				return b.String()
			}
		}
	}
	if strings.Contains(page("/"), "mediarium-look") {
		t.Error("the standard look needs no tag")
	}
	for _, look := range []string{"simple", "light", "light simple"} {
		putJSONStatus(t, client, base+"/api/settings", map[string]any{"defaultLook": look}, http.StatusOK)
		want := `<meta name="mediarium-look" content="` + look + `" />`
		for _, p := range []string{"/", "/library", "/bookshelf"} {
			if !strings.Contains(page(p), want) {
				t.Errorf("%s with %q: no tag", p, look)
			}
		}
		if got := getJSON[map[string]any](t, client, base+"/api/settings")["defaultLook"]; got != look {
			t.Errorf("settings say %v, want %q", got, look)
		}
	}
	putJSONStatus(t, client, base+"/api/settings", map[string]any{"defaultLook": "pink"}, http.StatusBadRequest)
	putJSONStatus(t, client, base+"/api/settings", map[string]any{"defaultLook": ""}, http.StatusOK)
	if strings.Contains(page("/"), "mediarium-look") {
		t.Error("the tag stays after going back to the standard look")
	}
}
