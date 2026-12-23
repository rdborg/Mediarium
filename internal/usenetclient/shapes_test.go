package usenetclient_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rdborg/mediarium/internal/usenetclient"
)

// Programs that copy SABnzbd's API (AltMount, NzbDav and the like) do not always
// send the exact types: a number where SABnzbd sends text, text where it sends
// a number, a null. A job like that must still be listed, and must not look failed.
func TestSABnzbdListToleratesOddShapes(t *testing.T) {
	tests := []struct {
		name  string
		queue string
		hist  string
		want  map[string]usenetclient.State
	}{
		{"plain",
			`{"queue":{"slots":[{"nzo_id":"q1","filename":"A","status":"Downloading","mb":"100.5","mbleft":"50","percentage":"50"}]}}`,
			`{"history":{"slots":[{"nzo_id":"h1","name":"B","status":"Completed","bytes":1000,"storage":"/x/B"}]}}`,
			map[string]usenetclient.State{"q1": usenetclient.StateDownloading, "h1": usenetclient.StateCompleted}},
		{"numbers where text is sent",
			`{"queue":{"slots":[{"nzo_id":"q1","filename":"A","status":"Downloading","mb":100.5,"mbleft":50,"percentage":50,"timeleft":null}]}}`,
			`{"history":{"slots":[]}}`,
			map[string]usenetclient.State{"q1": usenetclient.StateDownloading}},
		{"text where numbers are sent",
			`{"queue":{"slots":[]}}`,
			`{"history":{"slots":[{"nzo_id":"h1","name":"B","status":"Completed","bytes":"1000","completed":"1700000000","storage":"/x/B"}]}}`,
			map[string]usenetclient.State{"h1": usenetclient.StateCompleted}},
		{"nulls and missing fields",
			`{"queue":{"slots":[{"nzo_id":"q1"}],"paused":null,"kbpersec":null}}`,
			`{"history":{"slots":[{"nzo_id":"h1","status":null}]}}`,
			map[string]usenetclient.State{"q1": usenetclient.StateQueued, "h1": usenetclient.StateProcessing}},
		{"no slots at all", `{"queue":{}}`, `{"history":{}}`, map[string]usenetclient.State{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Query().Get("mode") {
				case "queue":
					fmt.Fprint(w, tt.queue)
				case "history":
					fmt.Fprint(w, tt.hist)
				default:
					fmt.Fprint(w, `{"status":true}`)
				}
			}))
			defer srv.Close()
			jobs, err := usenetclient.NewAPI(usenetclient.SABnzbd, srv.URL, "key", "", "", srv.Client()).List(context.Background())
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			got := map[string]usenetclient.State{}
			for _, j := range jobs {
				got[j.ID] = j.State
				if j.State == usenetclient.StateFailed {
					t.Errorf("%s looks failed: %+v", j.ID, j)
				}
			}
			if len(got) != len(tt.want) {
				t.Fatalf("jobs %v, want %v", got, tt.want)
			}
			for id, st := range tt.want {
				if got[id] != st {
					t.Errorf("%s is %q, want %q", id, got[id], st)
				}
			}
		})
	}
}
