package qbit

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Clients that copy the qBittorrent API do not always send the exact types:
// a number that has a fraction, a number in quotes, a null. One odd torrent
// must not hide the healthy ones, and a healthy one must not look failed.
func TestTorrentListToleratesOddShapes(t *testing.T) {
	good := `{"hash":"good","name":"Good","progress":0.5,"state":"downloading","size":1000,"category":"mediarium"}`
	tests := []struct {
		name      string
		body      string
		wantHash  []string
		wantState string // of the first torrent
		wantErr   bool
	}{
		{"plain", `[` + good + `]`, []string{"good"}, "downloading", false},
		{"empty list", `[]`, nil, "", false},
		{"null", `null`, nil, "", false},
		{"integer sent with a fraction", `[{"hash":"a","name":"A","state":"downloading","size":1000.0,"dlspeed":2.5e3,"eta":60.0,"added_on":1.7e9}]`, []string{"a"}, "downloading", false},
		{"numbers in quotes", `[{"hash":"a","name":"A","state":"uploading","progress":"1","size":"1000","num_seeds":"3"}]`, []string{"a"}, "uploading", false},
		{"null fields", `[{"hash":"a","name":null,"state":"pausedDL","progress":null,"size":null,"tags":null}]`, []string{"a"}, "pausedDL", false},
		{"one torrent with a bad field next to a good one", `[` + good + `,{"hash":"bad","name":["x"],"state":7,"size":{}}]`, []string{"good", "bad"}, "downloading", false},
		{"missing fields", `[{"hash":"a"}]`, []string{"a"}, "", false},
		{"an object instead of a list", `{"torrents":[]}`, nil, "", true},
		{"a list of strings", `["a","b"]`, nil, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake("u", "p")
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v2/torrents/info" {
					fmt.Fprint(w, tt.body)
					return
				}
				f.ServeHTTP(w, r)
			}))
			defer srv.Close()
			c := New(srv.URL, "u", "p", srv.Client())
			list, err := c.List(context.Background(), "")
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error: %v", err, tt.wantErr)
			}
			var got []string
			for _, x := range list {
				got = append(got, x.Hash)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.wantHash) {
				t.Fatalf("got torrents %v, want %v", got, tt.wantHash)
			}
			if len(list) > 0 && tt.wantState != "" && list[0].State != tt.wantState {
				t.Errorf("state = %q, want %q", list[0].State, tt.wantState)
			}
			for _, x := range list {
				if x.Failed() {
					t.Errorf("%s looks failed: %+v", x.Hash, x)
				}
			}
		})
	}
}
