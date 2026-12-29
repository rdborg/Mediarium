package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/library"
	"github.com/rdborg/mediarium/internal/notify"
)

// A broken release that is followed by another one sends no message. Only the
// end counts: "ready to watch" when a release works, and one "failed" when
// there is no other release left.
func TestFailedMessageOnlyWhenNoOtherReleaseTakesOver(t *testing.T) {
	video := map[string]nntpArticle{"good@x": {fileName: "Fixture.Movie.2001.mkv", content: []byte("video-bytes")}}
	for _, tc := range []struct {
		name     string
		onServer map[string]nntpArticle
		want     []string
	}{
		{"the next release works", video, []string{"imported"}},
		{"every release is broken", map[string]nntpArticle{}, []string{"failed"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, httpSrv, client := newHuntTestServer(t)
			postJSON[map[string]any](t, client, httpSrv.URL+"/api/onboarding/admin", map[string]string{
				"username": "ryan", "password": "correct-horse-battery-staple", "firstName": "Ryan", "lastName": "Tester",
			}, http.StatusCreated)
			moviesRoot := filepath.Join(t.TempDir(), "movies")
			if err := os.MkdirAll(moviesRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			putJSONStatus(t, client, httpSrv.URL+"/api/settings", map[string]any{"moviesPath": moviesRoot, "namingPreset": "plex"}, http.StatusOK)
			host, port := newArticleNNTPServer(t, tc.onServer)
			postJSON[map[string]any](t, client, httpSrv.URL+"/api/usenet-servers", map[string]any{
				"name": "Usenet", "host": host, "port": port, "useSsl": false, "connections": 1,
			}, http.StatusCreated)
			postJSON[map[string]any](t, client, httpSrv.URL+"/api/indexers", map[string]any{
				"name": "Idx", "definitionId": "fixture", "baseUrl": newBlocklistIndexer(t, video).URL, "apiKey": "k",
			}, http.StatusCreated)

			type message struct{ event, text string }
			got := make(chan message, 20)
			hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var m map[string]any
				_ = json.NewDecoder(r.Body).Decode(&m)
				event, _ := m["event"].(string)
				text, _ := json.Marshal(m)
				got <- message{event, string(text)}
			}))
			t.Cleanup(hook.Close)
			if _, err := server.NotifyRepo.Create(notify.Target{
				Name: "hook", Type: notify.TargetWebhook, Events: []string{notify.EventFailed, notify.EventImported}, Config: map[string]string{"url": hook.URL},
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := server.MovieRepo.Add(library.Movie{TMDBID: 1, Title: "Fixture Movie", Year: 2001, Monitored: true}); err != nil {
				t.Fatal(err)
			}

			server.TestHunt(context.Background())

			var msgs []message
			select {
			case m := <-got:
				msgs = append(msgs, m)
			case <-time.After(30 * time.Second):
				t.Fatal("no message came")
			}
			for quiet := time.After(700 * time.Millisecond); ; {
				select {
				case m := <-got:
					msgs = append(msgs, m)
					continue
				case <-quiet:
				}
				break
			}
			var events []string
			for _, m := range msgs {
				events = append(events, m.event)
			}
			if strings.Join(events, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("messages %v, want %v", events, tc.want)
			}
			if !strings.Contains(msgs[0].text, goodRelease) && tc.want[0] == "failed" {
				t.Errorf("the message should be about the last release tried: %s", msgs[0].text)
			}
		})
	}
}
