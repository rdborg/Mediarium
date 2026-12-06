package notify_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/notify"
)

func TestValidateWebhookHeaders(t *testing.T) {
	long := strings.Repeat("a", 2049)
	many := make([]string, 11)
	for i := range many {
		many[i] = `{"name":"X-H` + string(rune('a'+i)) + `","value":"v"}`
	}
	tests := []struct {
		name    string
		headers string
		wantErr string // part of the message; empty means valid
	}{
		{"none", "", ""},
		{"empty list", "[]", ""},
		{"bearer", `[{"name":"Authorization","value":"Bearer abc.def"}]`, ""},
		{"tab in value is fine", `[{"name":"X-A","value":"a\tb"}]`, ""},
		{"not json", `nope`, "could not be read"},
		{"no name", `[{"name":" ","value":"v"}]`, "no name"},
		{"space in name", `[{"name":"Bad Name","value":"v"}]`, "valid header name"},
		{"colon in name", `[{"name":"A:b","value":"v"}]`, "valid header name"},
		{"no value", `[{"name":"X-A","value":""}]`, "has no value"},
		{"line break", `[{"name":"X-A","value":"a\r\nInjected: 1"}]`, "line breaks"},
		{"newline", `[{"name":"X-A","value":"a\nb"}]`, "line breaks"},
		{"host", `[{"name":"host","value":"evil"}]`, "sets the host header"},
		{"content length", `[{"name":"Content-Length","value":"1"}]`, "itself"},
		{"transfer encoding", `[{"name":"Transfer-Encoding","value":"chunked"}]`, "itself"},
		{"connection", `[{"name":"Connection","value":"close"}]`, "itself"},
		{"content type", `[{"name":"Content-Type","value":"text/plain"}]`, "itself"},
		{"twice", `[{"name":"X-A","value":"1"},{"name":"x-a","value":"2"}]`, "twice"},
		{"value too long", `[{"name":"X-A","value":"` + long + `"}]`, "too long"},
		{"too many", "[" + strings.Join(many, ",") + "]", "at most 10"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := notify.Validate("webhook", map[string]string{"url": "https://example.com/hook", "headers": tc.headers})
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected valid, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want an error containing %q, got %v", tc.wantErr, err)
			}
			if strings.Contains(err.Error(), "Injected") || strings.Contains(err.Error(), "evil") {
				t.Fatalf("the error repeats a value: %v", err)
			}
		})
	}
}

func TestMergeHeadersKeepsBlankValues(t *testing.T) {
	saved := `[{"name":"Authorization","value":"Bearer old"},{"name":"X-Keep","value":"k"}]`
	tests := []struct {
		name, submitted string
		wantValues      map[string]string
		kept            bool
	}{
		{"all blank", `[{"name":"authorization","value":""},{"name":"X-Keep","value":""}]`, map[string]string{"authorization": "Bearer old", "X-Keep": "k"}, true},
		{"replaced", `[{"name":"Authorization","value":"Bearer new"}]`, map[string]string{"Authorization": "Bearer new"}, false},
		{"new header", `[{"name":"X-New","value":"n"}]`, map[string]string{"X-New": "n"}, false},
		{"blank unknown stays blank", `[{"name":"X-Other","value":""}]`, map[string]string{"X-Other": ""}, false},
		{"emptied", `[]`, map[string]string{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			list, err := notify.ParseHeaders(notify.MergeHeaders(tc.submitted, saved))
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, h := range list {
				got[h.Name] = h.Value
			}
			if len(got) != len(tc.wantValues) {
				t.Fatalf("got %v want %v", got, tc.wantValues)
			}
			for k, v := range tc.wantValues {
				if got[k] != v {
					t.Fatalf("got %v want %v", got, tc.wantValues)
				}
			}
			if notify.HeadersKeptFrom(tc.submitted, saved) != tc.kept {
				t.Fatalf("HeadersKeptFrom = %v, want %v", !tc.kept, tc.kept)
			}
		})
	}
}

func TestWebhookSendsCustomHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	for _, template := range []string{"", `{"text":"{{title}}"}`} {
		got = nil
		s, err := notify.NewSender(notify.Target{Type: notify.TargetWebhook, Config: map[string]string{
			"url":      srv.URL,
			"template": template,
			"headers":  `[{"name":"Authorization","value":"Bearer s3cret"},{"name":"X-Api-Key","value":"abc"}]`,
		}})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Send(context.Background(), notify.Event{Type: "test", Title: "t", Message: "m"}); err != nil {
			t.Fatalf("send (template %q): %v", template, err)
		}
		if got.Get("Authorization") != "Bearer s3cret" || got.Get("X-Api-Key") != "abc" || got.Get("Content-Type") != "application/json" {
			t.Fatalf("headers did not arrive (template %q): %v", template, got)
		}
	}
}

func TestWebhookHeadersAreStoredEncrypted(t *testing.T) {
	repo := newTestRepo(t)
	created, err := repo.Create(notify.Target{Name: "Hook", Type: notify.TargetWebhook, Config: map[string]string{
		"url": "https://example.com/hook", "headers": `[{"name":"Authorization","value":"Bearer s3cret-value"}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v := notify.HeaderValues(got.Config["headers"]); len(v) != 1 || v[0] != "Bearer s3cret-value" {
		t.Fatalf("the header did not round-trip: %q", got.Config["headers"])
	}
	// A blank "headers" on update keeps the stored list.
	got.Config = map[string]string{"url": "https://example.com/hook"}
	updated, err := repo.Update(got)
	if err != nil {
		t.Fatal(err)
	}
	if names := notify.HeaderNames(updated.Config["headers"]); len(names) != 1 || names[0] != "Authorization" {
		t.Fatalf("the headers were lost on update: %q", updated.Config["headers"])
	}
}
