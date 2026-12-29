package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/blocklist"
)

// Clearing the blocklist from the API must leave an activity entry recording
// when it happened, who triggered it and how many rows were removed, so an
// unexpected empty blocklist can be told apart from an explicit reset.
func TestClearBlocklistLogsActivity(t *testing.T) {
	server, httpSrv, client := newHuntTestServer(t)
	postJSON[map[string]any](t, client, httpSrv.URL+"/api/onboarding/admin", map[string]string{
		"username": "ryan", "password": "correct-horse-battery-staple", "firstName": "Ryan", "lastName": "Tester",
	}, http.StatusCreated)
	for _, title := range []string{"Release.A", "Release.B", "Release.C"} {
		if err := server.Blocklist.Add(blocklist.Entry{ReleaseTitle: title, Reason: "test"}); err != nil {
			t.Fatal(err)
		}
	}

	if code, _ := doJSONStatus(t, client, http.MethodDelete, httpSrv.URL+"/api/blocklist", nil); code != http.StatusOK {
		t.Fatalf("DELETE /api/blocklist = %d, want 200", code)
	}

	entries := getJSON[[]map[string]any](t, client, httpSrv.URL+"/api/activity?limit=100")
	found := false
	for _, e := range entries {
		msg, _ := e["message"].(string)
		if strings.Contains(msg, "blocklist") && strings.Contains(msg, "3") && strings.Contains(msg, "ryan") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("no activity entry for clearing 3 blocklist entries by ryan: %+v", entries)
	}
	if list, err := server.Blocklist.List(); err != nil || len(list) != 0 {
		t.Fatalf("blocklist should be empty after clear: %+v, %v", list, err)
	}
}
