package api_test

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"testing"
)

func TestMyStatsAndPeopleStats(t *testing.T) {
	server, base, admin := loginNewServer(t)
	server.TestSetOpenLibrary(newFakeOpenLibrary(t).URL)
	postJSONMethod[map[string]any](t, admin, http.MethodPut, base+"/api/modules", map[string]any{"ebooks": true}, http.StatusOK)
	perms := map[string]any{"addDirect": false, "movies": true, "tv": true, "music": true, "books": true, "releases": false, "manage": true, "retry": true, "subtitles": true, "play": true}
	postJSON[map[string]any](t, admin, base+"/api/users", map[string]any{"username": "sam", "password": "sam-password-1", "role": "member", "permissions": perms}, http.StatusCreated)
	jar, _ := cookiejar.New(nil)
	sam := &http.Client{Jar: jar}
	postJSON[map[string]any](t, sam, base+"/api/auth/login", map[string]string{"username": "sam", "password": "sam-password-1"}, http.StatusOK)

	// Sam asks for two books: one is approved, one waits.
	postJSON[map[string]any](t, sam, base+"/api/books", map[string]any{"olKey": "OL1W", "title": "The Hobbit", "author": "J.R.R. Tolkien", "year": 1937, "ebook": true}, http.StatusAccepted)
	postJSON[map[string]any](t, sam, base+"/api/books", map[string]any{"olKey": "OL2W", "title": "Farmer Giles", "author": "J.R.R. Tolkien", "ebook": true}, http.StatusAccepted)
	reqs := getJSON[map[string]any](t, sam, base+"/api/requests")["requests"].([]any)
	first := reqs[len(reqs)-1].(map[string]any)["id"]
	postJSON[map[string]any](t, admin, fmt.Sprintf("%s/api/requests/%v/approve", base, first), nil, http.StatusOK)
	waitBackground(t, server)

	me := getJSON[map[string]any](t, sam, base+"/api/stats/me")
	rc := me["requests"].(map[string]any)
	if me["username"] != "sam" || rc["total"] != float64(2) || rc["pending"] != float64(1) || me["added"].(map[string]any)["books"] != float64(1) {
		t.Fatalf("my stats = %v", me)
	}
	if len(me["recent"].([]any)) != 2 {
		t.Fatalf("recent = %v", me["recent"])
	}

	// Only an administrator sees everyone, or one other person.
	if status, _ := doStatus(t, sam, http.MethodGet, base+"/api/stats/people"); status != http.StatusForbidden {
		t.Fatalf("a member read everyone's stats: %d", status)
	}
	all := getJSON[map[string]any](t, admin, base+"/api/stats/people")
	if len(all["people"].([]any)) != 2 || all["totals"].(map[string]any)["total"] != float64(2) {
		t.Fatalf("people = %v", all)
	}
	var samID any
	for _, p := range all["people"].([]any) {
		if p.(map[string]any)["username"] == "sam" {
			samID = p.(map[string]any)["userId"]
		}
	}
	one := getJSON[map[string]any](t, admin, fmt.Sprintf("%s/api/stats/people/%v", base, samID))
	if one["username"] != "sam" || len(one["recent"].([]any)) != 2 {
		t.Fatalf("one person = %v", one)
	}
	if status, _ := doStatus(t, admin, http.MethodGet, base+"/api/stats/people/9999"); status != http.StatusNotFound {
		t.Fatalf("unknown account: %d", status)
	}
}
