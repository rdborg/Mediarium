package api_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/api"
	"github.com/rdborg/mediarium/internal/config"
	"github.com/rdborg/mediarium/internal/crypto"
	"github.com/rdborg/mediarium/internal/store"
)

const envKey = "0123456789abcdef0123456789abcdef"

// startWith starts Mediarium on dir with the MEDIARIUM_ADMIN_ variables given,
// the way main does.
func startWith(t *testing.T, dir, username, password, key string) (string, func()) {
	t.Helper()
	db, err := store.Open(filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	box, err := crypto.LoadOrCreateKey(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{ConfigDir: dir, AdminUsername: username, AdminPassword: password, AdminAPIKey: key}
	server, err := api.New(db, cfg, box, "", "test")
	if err != nil {
		t.Fatal(err)
	}
	server.CreateAdminFromEnv()
	ts := httptest.NewServer(server.Routes())
	return ts.URL, func() { ts.Close(); db.Close() }
}

func statusWithKey(t *testing.T, base, key string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/api/users", nil)
	req.Header.Set("X-Api-Key", key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func loginStatus(t *testing.T, base, username, password string) int {
	t.Helper()
	resp, err := http.Post(base+"/api/auth/login", "application/json",
		strings.NewReader(`{"username":"`+username+`","password":"`+password+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestAdminFromEnvCanSignInAndUseTheKey(t *testing.T) {
	base, stop := startWith(t, t.TempDir(), "ryan", "correct-horse-battery", envKey)
	defer stop()
	if needed, _ := setupStatus(t, base, nil); needed {
		t.Fatal("the setup page is still open")
	}
	if got := loginStatus(t, base, "ryan", "correct-horse-battery"); got != http.StatusOK {
		t.Fatalf("sign-in answered %d", got)
	}
	if got := statusWithKey(t, base, envKey); got != http.StatusOK {
		t.Fatalf("the key answered %d on an admin route", got)
	}
}

func TestAdminFromEnvWithoutAKeyMakesNone(t *testing.T) {
	base, stop := startWith(t, t.TempDir(), "ryan", "correct-horse-battery", "")
	defer stop()
	if needed, _ := setupStatus(t, base, nil); needed {
		t.Fatal("the setup page is still open")
	}
	if got := statusWithKey(t, base, ""); got != http.StatusUnauthorized {
		t.Fatalf("an empty key answered %d", got)
	}
}

func TestAdminFromEnvDoesNothingOnceAnAccountExists(t *testing.T) {
	dir := t.TempDir()
	_, stop := startWith(t, dir, "ryan", "correct-horse-battery", "")
	stop()
	base, stop := startWith(t, dir, "mallory", "another-long-password", envKey)
	defer stop()
	if got := loginStatus(t, base, "mallory", "another-long-password"); got == http.StatusOK {
		t.Fatal("a second account was made")
	}
	if got := loginStatus(t, base, "ryan", "correct-horse-battery"); got != http.StatusOK {
		t.Fatalf("the first account answered %d", got)
	}
	if got := statusWithKey(t, base, envKey); got != http.StatusUnauthorized {
		t.Fatalf("a key was added to an existing install, it answered %d", got)
	}
}

func TestAdminFromEnvLeavesTheSetupPageOpenWhenAValueCannotBeUsed(t *testing.T) {
	tests := []struct{ name, username, password, key string }{
		{"no username", "", "correct-horse-battery", ""},
		{"no password", "ryan", "", ""},
		{"short password", "ryan", "short", ""},
		{"bad username", "ry an", "correct-horse-battery", ""},
		{"short key", "ryan", "correct-horse-battery", "too-short"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, stop := startWith(t, t.TempDir(), tc.username, tc.password, tc.key)
			defer stop()
			if needed, _ := setupStatus(t, base, nil); !needed {
				t.Fatal("an account was made anyway")
			}
		})
	}
}
