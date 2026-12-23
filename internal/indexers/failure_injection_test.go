package indexers_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/rdborg/mediarium/internal/indexers"
)

// An indexer that answers with rubbish costs the search that one indexer and
// nothing more: no panic, no hang, a recorded failure, and the good indexer's
// results still come back.
func TestSearchAllSurvivesBadIndexerReplies(t *testing.T) {
	huge := strings.Repeat("x", 1<<20)
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"empty body", func(w http.ResponseWriter, r *http.Request) {}},
		{"cut off before any item", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`<?xml version="1.0"?><rss><channel><ti`))
		}},
		{"html with status 200", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("<!DOCTYPE html><html><body>Maintenance</body></html>"))
		}},
		{"429 without Retry-After", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }},
		{"429 with Retry-After", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(429)
		}},
		{"503 with a date Retry-After", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))
			w.WriteHeader(503)
		}},
		{"503 with a nonsense Retry-After", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "-5")
			w.WriteHeader(503)
		}},
		{"500 with a huge body", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(500)
			for i := 0; i < 40; i++ {
				w.Write([]byte(huge))
			}
		}},
		{"redirect loop", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, r.URL.String(), http.StatusFound)
		}},
		{"json instead of xml", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"items":[]}`))
		}},
		{"binary garbage", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte{0, 1, 2, 0xff, 0xfe, 0x80, 0x00, '<', 0})
		}},
		{"gzip header with no body", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte{0x1f, 0x8b})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bad := httptest.NewServer(tt.handler)
			defer bad.Close()
			good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(fixtureRSS)) }))
			defer good.Close()

			clock := newClock()
			tr, list, _ := trackerWithIndexers(t, clock, "Bad", "Good")
			list[0].BaseURL, list[1].BaseURL = bad.URL, good.URL

			done := make(chan []indexers.Outcome, 1)
			go func() { done <- indexers.SearchAll(context.Background(), list, "matrix", nil) }()
			var out []indexers.Outcome
			select {
			case out = <-done:
			case <-time.After(20 * time.Second):
				t.Fatal("the search hung")
			}
			if len(out) != 2 {
				t.Fatalf("%d outcomes", len(out))
			}
			if out[0].Err == nil {
				t.Errorf("the bad indexer gave no error and %d results", len(out[0].Results))
			}
			if out[1].Err != nil || len(out[1].Results) != 1 {
				t.Errorf("the good indexer was hurt: %+v", out[1])
			}
			if h, ok := tr.Health(list[0].ID); !ok || h.Failures != 1 {
				t.Errorf("no failure recorded for the bad indexer: %+v, %v", h, ok)
			}
			if _, ok := tr.Health(list[1].ID); ok {
				t.Error("the good indexer got a failure")
			}
			if n := len(indexers.MergeResults(out)); n != 1 {
				t.Errorf("merged %d results, want 1", n)
			}
		})
	}
}

// A 429 or 503 that names a wait pauses the indexer for that wait.
func TestRetryAfterPausesTheIndexer(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header string
		min    time.Duration
	}{
		{"429 seconds", 429, "1800", 30 * time.Minute},
		{"503 seconds", 503, "3600", time.Hour},
		{"429 none still pauses", 429, "", 5 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.header != "" {
					w.Header().Set("Retry-After", tt.header)
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()
			clock := newClock()
			tr, list, _ := trackerWithIndexers(t, clock, "A")
			list[0].BaseURL = srv.URL
			indexers.SearchAll(context.Background(), list, "x", nil)
			until, paused := tr.PausedUntil(list[0].ID)
			if !paused || until.Sub(clock.t) < tt.min {
				t.Fatalf("paused=%v until=%v, want a pause of at least %v", paused, until, tt.min)
			}
		})
	}
}

// A feed that drips a byte at a time is cut off by the caller's deadline, and
// the cut is not counted against the indexer.
func TestSlowDripReplyIsCutOff(t *testing.T) {
	stop := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<?xml version="1.0"?><rss><channel>`))
		for {
			select {
			case <-r.Context().Done():
				return
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
				w.Write([]byte(" "))
				w.(http.Flusher).Flush()
			}
		}
	}))
	defer srv.Close()
	defer close(stop)
	clock := newClock()
	tr, list, _ := trackerWithIndexers(t, clock, "Drip")
	list[0].BaseURL = srv.URL
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	start := time.Now()
	out := indexers.SearchAll(ctx, list, "x", nil)
	if time.Since(start) > 5*time.Second {
		t.Fatalf("took %v", time.Since(start))
	}
	if out[0].Err == nil {
		t.Fatal("no error for a reply that never ends")
	}
	if _, ok := tr.Health(list[0].ID); ok {
		t.Error("a search the caller cut off counted as a failure")
	}
}

// Odd releases in an otherwise good feed are cleaned, not trusted.
func TestOddReleasesInAGoodFeed(t *testing.T) {
	item := func(title, size, url string) string {
		return fmt.Sprintf(`<item><title>%s</title><guid>g-%s</guid><enclosure url="%s" length="%s" type="application/x-nzb"/></item>`, title, title, url, size)
	}
	feed := feedWith(
		item("Zero.Size.2020.1080p-GRP", "0", "https://x.test/1.nzb") +
			item("Negative.Size.2020.1080p-GRP", "-5", "https://x.test/2.nzb") +
			item("Huge.Size.2020.1080p-GRP", "99999999999999999", "https://x.test/3.nzb") +
			item("Bad.Utf8.\xff\xfe.2020-GRP", "10", "https://x.test/4.nzb") +
			item("   ", "10", "https://x.test/5.nzb") +
			item("No.Url.2020.1080p-GRP", "10", ""))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(feed)) }))
	defer srv.Close()
	got, err := indexers.NewNewznabClient("Odd", srv.URL, "k").Search(context.Background(), "x", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range got {
		if r.SizeBytes < 0 || r.SizeBytes > 1<<50 {
			t.Errorf("%q has size %d", r.Title, r.SizeBytes)
		}
		if !utf8.ValidString(r.Title) {
			t.Errorf("title is not UTF-8: %q", r.Title)
		}
		_ = r.Parsed() // must not panic
	}
	merged := indexers.MergeResults([]indexers.Outcome{{Results: got}})
	if len(merged) != len(got) && len(merged) == 0 {
		t.Errorf("merge lost everything")
	}
}

// A search that is cancelled while every indexer hangs returns at once and
// leaves no goroutine behind.
func TestCancelledSearchFanOutLeavesNoGoroutines(t *testing.T) {
	release := make(chan struct{})
	var servers []*httptest.Server
	for i := 0; i < 8; i++ {
		servers = append(servers, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-release:
			}
		})))
	}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	clock := newClock()
	_, list, _ := trackerWithIndexers(t, clock, names...)
	for i := range list {
		list[i].BaseURL = servers[i].URL
	}
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { indexers.SearchAll(ctx, list, "x", nil); close(done) }()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the search did not stop after it was cancelled")
	}
	close(release)
	for _, s := range servers {
		s.CloseClientConnections()
		s.Close()
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before+2 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before+2 {
		buf := make([]byte, 1<<16)
		t.Fatalf("goroutines: %d before, %d after\n%s", before, after, buf[:runtime.Stack(buf, true)])
	}
}

// A release with nothing to download from is no use: an automatic search would
// pick it and the grab would fail on an empty address.
func TestReleaseWithoutADownloadLinkIsLeftOut(t *testing.T) {
	feed := feedWith(
		`<item><title>No.Link.2020.1080p-GRP</title><guid>x1</guid></item>` +
			`<item><title>Blank.Link.2020.1080p-GRP</title><guid>x2</guid><enclosure url="  " length="5" type="application/x-nzb"/></item>` +
			`<item><title>Has.Link.2020.1080p-GRP</title><guid>x3</guid><enclosure url="https://x.test/3.nzb" length="5" type="application/x-nzb"/></item>`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(feed)) }))
	defer srv.Close()
	got := searchOne(t, srv.URL)
	if len(got) != 1 || got[0].GUID != "x3" {
		t.Fatalf("got %+v, want only the release that has a link", got)
	}
}

func searchOne(t *testing.T, url string) []indexers.Result {
	t.Helper()
	_, list, _ := trackerWithIndexers(t, newClock(), "N")
	list[0].BaseURL = url
	out := indexers.SearchAll(context.Background(), list, "x", nil)
	if out[0].Err != nil {
		t.Fatal(out[0].Err)
	}
	return out[0].Results
}
