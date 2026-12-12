package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestBookSeriesRefusesDotDotKey(t *testing.T) {
	server, base, client := loginNewServer(t)
	server.TestSetOpenLibrary(newFakeOpenLibrary(t).URL)
	postJSONMethod[map[string]any](t, client, http.MethodPut, base+"/api/modules", map[string]any{"ebooks": true}, http.StatusOK)
	if status, _ := doStatus(t, client, http.MethodGet, base+"/api/book-works/OL1..W/series"); status != http.StatusBadRequest {
		t.Errorf("a key with .. gave %d, want 400", status)
	}
}

func TestLoggableNameHidesUnknownNames(t *testing.T) {
	server, _, _ := loginNewServer(t)
	secret := "hunter2-my-real-password"
	got := server.TestLoggableName(secret)
	if strings.Contains(got, secret) || strings.Contains(got, "hunter") {
		t.Errorf("the log would show the typed text: %q", got)
	}
	if again := server.TestLoggableName(secret); again != got {
		t.Errorf("the fingerprint is not stable: %q vs %q", got, again)
	}
	if other := server.TestLoggableName("hunter2-my-real-passworD"); other == got {
		t.Errorf("different text gave the same fingerprint")
	}
}
