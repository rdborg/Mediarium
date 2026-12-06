package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// headerRecorder is a webhook endpoint that remembers the headers of the last
// request it got.
type headerRecorder struct {
	mu    sync.Mutex
	last  http.Header
	count int
}

func newHeaderRecorder(t *testing.T) (*httptest.Server, *headerRecorder) {
	t.Helper()
	rec := &headerRecorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.last = r.Header.Clone()
		rec.count++
		rec.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

func (h *headerRecorder) header(name string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.last.Get(name)
}

func TestWebhookCustomHeadersAreSecretAndSent(t *testing.T) {
	_, base, client := loginNewServer(t)
	srv, rec := newHeaderRecorder(t)
	const secret = "Bearer top-secret-token-123"
	hdrs := func(value string) string {
		return `[{"name":"Authorization","value":"` + value + `"},{"name":"X-Api-Key","value":"key-value-456"}]`
	}

	// Bad headers are refused with a sentence, and nothing is stored.
	for name, h := range map[string]string{
		"host":       `[{"name":"Host","value":"x"}]`,
		"bad name":   `[{"name":"A B","value":"x"}]`,
		"line break": `[{"name":"X-A","value":"a\r\nb"}]`,
		"no value":   `[{"name":"X-A","value":""}]`,
	} {
		got := postJSON[map[string]any](t, client, base+"/api/notifications", map[string]any{
			"type": "webhook", "config": map[string]string{"url": srv.URL, "headers": h},
		}, http.StatusBadRequest)
		if got["error"] == nil {
			t.Fatalf("%s: expected an error, got %+v", name, got)
		}
	}

	// The Test button sends the headers, and the log never shows a value.
	res := postJSON[map[string]any](t, client, base+"/api/notifications/test", map[string]any{
		"type": "webhook", "config": map[string]string{"url": srv.URL, "headers": hdrs(secret)},
	}, http.StatusOK)
	if res["sent"] != true || rec.header("Authorization") != secret || rec.header("X-Api-Key") != "key-value-456" {
		t.Fatalf("test did not carry the headers: %+v / %v", res, rec.last)
	}
	if raw := toJSON(t, res); strings.Contains(raw, "top-secret-token-123") || strings.Contains(raw, "key-value-456") {
		t.Fatalf("a header value leaked into the test log: %s", raw)
	}

	created := postJSON[map[string]any](t, client, base+"/api/notifications", map[string]any{
		"name": "Hook", "type": "webhook", "config": map[string]string{"url": srv.URL, "headers": hdrs(secret)},
	}, http.StatusCreated)
	id := itoa(int64(created["id"].(float64)))

	// Only names come back.
	list := getJSON[[]map[string]any](t, client, base+"/api/notifications")
	raw := toJSON(t, list)
	if strings.Contains(raw, "top-secret-token-123") || strings.Contains(raw, "key-value-456") {
		t.Fatalf("a header value leaked into the list: %s", raw)
	}
	headers := list[0]["headers"].([]any)
	if len(headers) != 2 || headers[0].(map[string]any)["name"] != "Authorization" || headers[0].(map[string]any)["set"] != true {
		t.Fatalf("unexpected headers listing: %+v", headers)
	}
	if list[0]["hasSecrets"].(map[string]any)["headers"] != true {
		t.Fatalf("hasSecrets should say headers are set: %+v", list[0]["hasSecrets"])
	}
	if list[0]["config"].(map[string]any)["headers"] != nil {
		t.Fatalf("headers must not be in the public config: %+v", list[0]["config"])
	}

	// Testing the saved target sends them too.
	postJSON[map[string]any](t, client, base+"/api/notifications/test", map[string]any{"id": created["id"]}, http.StatusOK)
	if rec.header("Authorization") != secret {
		t.Fatalf("the saved test did not carry the header: %v", rec.last)
	}

	// Edit: a blank value keeps the stored one; a new one replaces it.
	putJSONStatus(t, client, base+"/api/notifications/"+id, map[string]any{
		"config": map[string]string{"url": srv.URL, "headers": `[{"name":"authorization","value":""},{"name":"X-Api-Key","value":"new-key-789"}]`},
	}, http.StatusOK)
	postJSON[map[string]any](t, client, base+"/api/notifications/test", map[string]any{"id": created["id"]}, http.StatusOK)
	if rec.header("Authorization") != secret || rec.header("X-Api-Key") != "new-key-789" {
		t.Fatalf("blank should keep and new should replace: %v", rec.last)
	}

	// Leaving headers out of the request (the on/off switch does) keeps them all.
	putJSONStatus(t, client, base+"/api/notifications/"+id, map[string]any{"enabled": true, "config": map[string]string{"url": srv.URL}}, http.StatusOK)
	postJSON[map[string]any](t, client, base+"/api/notifications/test", map[string]any{"id": created["id"]}, http.StatusOK)
	if rec.header("Authorization") != secret {
		t.Fatalf("headers were dropped by an edit that didn't mention them: %v", rec.last)
	}

	// A saved value is only sent to the address it was saved for.
	got := putJSONStatus(t, client, base+"/api/notifications/"+id, map[string]any{
		"config": map[string]string{"url": "http://hooks.example.net/other", "headers": `[{"name":"Authorization","value":""}]`},
	}, http.StatusBadRequest)
	if got["error"] == nil {
		t.Fatalf("moving the address with a kept header value should be refused: %+v", got)
	}

	// An empty list removes them all.
	updated := putJSONStatus(t, client, base+"/api/notifications/"+id, map[string]any{
		"config": map[string]string{"url": srv.URL, "headers": `[]`},
	}, http.StatusOK)
	if updated["headers"] != nil || updated["hasSecrets"].(map[string]any)["headers"] != false {
		t.Fatalf("headers should be gone: %+v", updated)
	}
	postJSON[map[string]any](t, client, base+"/api/notifications/test", map[string]any{"id": created["id"]}, http.StatusOK)
	if rec.header("Authorization") != "" {
		t.Fatalf("the header was still sent after removal: %v", rec.last)
	}
}
