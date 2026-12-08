package api_test

import (
	"bytes"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/requests"
	"github.com/rdborg/mediarium/internal/totp"
)

func TestSeerrServerSecurityAndRequests(t *testing.T) {
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/movie/550":
			_, _ = w.Write([]byte(`{"id":550,"title":"Fight Club","release_date":"1999-10-15","poster_path":"/poster.jpg"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer tmdb.Close()

	server, base, admin := loginNewServer(t)
	server.TestSetTMDBBaseURL("test-tmdb-key", tmdb.URL)

	// 1. Member vs Admin: member signs in via /api/v1/auth/local, receives SameSite=Strict
	// connect.sid cookie, cannot enumerate /api/v1/user (403), while admin can (200).
	postJSON[map[string]any](t, admin, base+"/api/users", map[string]any{
		"username": "alice", "password": "long-enough-password", "role": "member", "email": "alice@example.com", "permissions": map[string]any{"addDirect": false, "movies": true, "tv": true},
	}, http.StatusCreated)

	jar, _ := cookiejar.New(nil)
	aliceClient := &http.Client{Jar: jar, Timeout: 20 * time.Second}
	loginResp := postJSON[map[string]any](t, aliceClient, base+"/api/v1/auth/local", map[string]string{
		"username": "alice",
		"password": "long-enough-password",
	}, http.StatusOK)
	if loginResp["displayName"] != "alice" {
		t.Fatalf("alice /api/v1/auth/local = %+v, want displayName alice", loginResp)
	}

	rawReq, _ := http.NewRequest(http.MethodPost, base+"/api/v1/auth/local", bytes.NewBufferString(`{"username":"alice","password":"long-enough-password"}`))
	rawReq.Header.Set("Content-Type", "application/json")
	rawResp, err := http.DefaultClient.Do(rawReq)
	if err != nil {
		t.Fatal(err)
	}
	rawResp.Body.Close()
	var hasSameSiteStrict bool
	for _, sc := range rawResp.Header.Values("Set-Cookie") {
		if strings.HasPrefix(sc, "connect.sid=") && strings.Contains(sc, "SameSite=Strict") {
			hasSameSiteStrict = true
		}
	}
	if !hasSameSiteStrict {
		t.Fatalf("connect.sid Set-Cookie missing SameSite=Strict: %v", rawResp.Header.Values("Set-Cookie"))
	}

	if st, _ := doStatus(t, aliceClient, http.MethodGet, base+"/api/v1/user"); st != http.StatusForbidden {
		t.Fatalf("member GET /api/v1/user = %d, want 403", st)
	}
	if st, _ := doStatus(t, admin, http.MethodGet, base+"/api/v1/user"); st != http.StatusOK {
		t.Fatalf("admin GET /api/v1/user = %d, want 200", st)
	}

	// 2. Single request store: member creates a pending request via POST /api/v1/request,
	// which is stored in s.Requests and reflects decline updates from Mediarium's queue.
	createdReq := postJSON[map[string]any](t, aliceClient, base+"/api/v1/request", map[string]any{
		"mediaType": "movie",
		"mediaId":   550,
	}, http.StatusCreated)
	reqID := int64(createdReq["id"].(float64))
	if createdReq["status"] != float64(1) {
		t.Fatalf("member POST /api/v1/request status = %v, want 1 (Pending)", createdReq["status"])
	}

	// Verify it exists in Mediarium's native s.Requests store
	if _, err := server.Requests.Get(reqID); err != nil {
		t.Fatalf("expected request %d in s.Requests: %v", reqID, err)
	}

	// Decline in Mediarium's native queue -> Seerr client immediately sees status 3 (Declined)
	postJSON[map[string]any](t, admin, base+"/api/requests/"+itoa(reqID)+"/decline", map[string]string{"note": "no"}, http.StatusOK)
	listResp := getJSON[map[string]any](t, aliceClient, base+"/api/v1/request")
	results := listResp["results"].([]any)
	if len(results) != 1 || results[0].(map[string]any)["status"] != float64(3) {
		t.Fatalf("declined request payload = %+v, want status 3", results)
	}
	_ = requests.Pending

	// 3. Read-only API key can authenticate on GET routes but is refused on mutations (403).
	roKey := postJSON[map[string]any](t, admin, base+"/api/auth/api-keys", map[string]any{
		"name":     "readonly-seerr",
		"readOnly": true,
	}, http.StatusCreated)["key"].(string)

	reqGet, _ := http.NewRequest(http.MethodGet, base+"/api/v1/auth/me", nil)
	reqGet.Header.Set("X-Api-Key", roKey)
	respGet, err := http.DefaultClient.Do(reqGet)
	if err != nil {
		t.Fatal(err)
	}
	respGet.Body.Close()
	if respGet.StatusCode != http.StatusOK {
		t.Fatalf("readonly key GET /api/v1/auth/me = %d, want 200", respGet.StatusCode)
	}

	reqPost, _ := http.NewRequest(http.MethodPost, base+"/api/v1/request", bytes.NewBufferString(`{"mediaType":"movie","mediaId":550}`))
	reqPost.Header.Set("Content-Type", "application/json")
	reqPost.Header.Set("X-Api-Key", roKey)
	respPost, err := http.DefaultClient.Do(reqPost)
	if err != nil {
		t.Fatal(err)
	}
	respPost.Body.Close()
	if respPost.StatusCode != http.StatusForbidden {
		t.Fatalf("readonly key POST /api/v1/request = %d, want 403", respPost.StatusCode)
	}

	// 4. Account with two-step sign-in enabled is refused on /api/v1/auth/local (403).
	postJSON[map[string]any](t, admin, base+"/api/users", map[string]any{
		"username": "bob", "password": "long-enough-password", "role": "member", "email": "bob@example.com",
	}, http.StatusCreated)
	bobJar, _ := cookiejar.New(nil)
	bobWeb := &http.Client{Jar: bobJar, Timeout: 20 * time.Second}
	postJSON[map[string]any](t, bobWeb, base+"/api/auth/login", map[string]string{
		"username": "bob", "password": "long-enough-password",
	}, http.StatusOK)
	setup := postJSON[map[string]any](t, bobWeb, base+"/api/auth/two-step/setup", nil, http.StatusOK)
	secret := strings.ReplaceAll(setup["secret"].(string), " ", "")
	code, _ := totp.Code(secret, time.Now())
	postJSON[map[string]any](t, bobWeb, base+"/api/auth/two-step/enable", map[string]string{"code": code}, http.StatusOK)

	bobSeerrReq, _ := http.NewRequest(http.MethodPost, base+"/api/v1/auth/local", bytes.NewBufferString(`{"username":"bob","password":"long-enough-password"}`))
	bobSeerrReq.Header.Set("Content-Type", "application/json")
	bobSeerrResp, err := http.DefaultClient.Do(bobSeerrReq)
	if err != nil {
		t.Fatal(err)
	}
	bobSeerrResp.Body.Close()
	if bobSeerrResp.StatusCode != http.StatusForbidden {
		t.Fatalf("2FA account /api/v1/auth/local = %d, want 403", bobSeerrResp.StatusCode)
	}

	// 5. Rate limiter blocks repeated wrong password guesses with 429 Too Many Requests.
	var gotRateLimited bool
	for i := 0; i < 20; i++ {
		badReq, _ := http.NewRequest(http.MethodPost, base+"/api/v1/auth/local", bytes.NewBufferString(`{"username":"alice","password":"wrong-password"}`))
		badReq.Header.Set("Content-Type", "application/json")
		badReq.Header.Set("X-Forwarded-For", "198.51.100.77")
		badResp, err := http.DefaultClient.Do(badReq)
		if err != nil {
			t.Fatal(err)
		}
		badResp.Body.Close()
		if badResp.StatusCode == http.StatusTooManyRequests {
			gotRateLimited = true
			break
		}
	}
	if !gotRateLimited {
		t.Fatalf("expected 429 Too Many Requests from login rate limiter after repeated failures")
	}
}
