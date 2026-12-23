package mediaservers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// fakeTofa answers the way the tofa API documents it (docs.tofa.tv/api-spec.json):
// /api/v1 routes, "Authorization: Bearer tofa_…", and {"error","message"} for errors.
type fakeTofa struct {
	*httptest.Server
	mu    sync.Mutex
	tried int      // scan requests that reached the server, allowed or not
	scans []string // "scoped:<lib>:<paths>" or "full:<lib>"
	// readOnly makes the key a read only one: it may read but not scan.
	readOnly bool
	// seenKey is the Authorization header of the last request that needed one.
	seenAuth string
	// noAuthHeaderOnStatus is set when /auth/status got an Authorization header.
	statusGotAuth bool
}

func (f *fakeTofa) attempts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tried
}

func (f *fakeTofa) scanned() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.scans...)
}

func newFakeTofa(t *testing.T) *fakeTofa {
	t.Helper()
	f := &fakeTofa{}
	fail := func(w http.ResponseWriter, code int, msg string) {
		w.WriteHeader(code)
		fmt.Fprintf(w, `{"error":"error","message":%q}`, msg)
	}
	auth := func(w http.ResponseWriter, r *http.Request, write bool) bool {
		f.mu.Lock()
		f.seenAuth = r.Header.Get("Authorization")
		f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer tofa_secret" {
			fail(w, http.StatusUnauthorized, "Invalid or expired token")
			return false
		}
		if write {
			f.mu.Lock()
			f.tried++
			f.mu.Unlock()
		}
		if write && f.readOnly {
			fail(w, http.StatusForbidden, "This API key is read only")
			return false
		}
		return true
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/auth/status", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.statusGotAuth = r.Header.Get("Authorization") != ""
		f.mu.Unlock()
		fmt.Fprint(w, `{"claimed":true,"claim_pending":false,"server_id":"5f0c6c0e-0000-4000-8000-000000000001","connect_url":"https://connect.example"}`)
	})
	mux.HandleFunc("GET /api/v1/system/info", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r, false) {
			fmt.Fprint(w, `{"version":"0.14.2","api_version":14,"capabilities":["auth.api_key_metadata_scope"],"server_id":"5f0c6c0e-0000-4000-8000-000000000001","library_count":3}`)
		}
	})
	mux.HandleFunc("GET /api/v1/libraries", func(w http.ResponseWriter, r *http.Request) {
		if auth(w, r, false) {
			fmt.Fprint(w, `[
				{"id":"11111111-1111-4111-8111-111111111111","name":"Movies","media_type":"movie","path":"/data/Movies","paths":["/data/Movies","/data/Movies 4K"]},
				{"id":"22222222-2222-4222-8222-222222222222","name":"TV","media_type":"tv","path":"/data/TV","paths":null},
				{"id":"33333333-3333-4333-8333-333333333333","name":"Home videos","media_type":"other","paths":["/data/Movies/Home"]}
			]`)
		}
	})
	mux.HandleFunc("POST /api/v1/libraries/{id}/scan", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r, true) {
			return
		}
		f.mu.Lock()
		f.scans = append(f.scans, "full:"+r.PathValue("id")[:2])
		f.mu.Unlock()
		fmt.Fprint(w, `{"status":"started"}`)
	})
	mux.HandleFunc("POST /api/v1/libraries/{id}/scan/scoped", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r, true) {
			return
		}
		var req struct {
			Paths []string `json:"paths"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Paths) == 0 {
			fail(w, http.StatusBadRequest, "paths is required")
			return
		}
		f.mu.Lock()
		f.scans = append(f.scans, "scoped:"+r.PathValue("id")[:2]+":"+strings.Join(req.Paths, "|"))
		f.mu.Unlock()
		fmt.Fprint(w, `{"status":"started"}`)
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func tofaServer(f *fakeTofa, token string) Server {
	return Server{Kind: KindTofa, BaseURL: f.URL, Token: token}
}

func TestTofaTestListsLibraries(t *testing.T) {
	f := newFakeTofa(t)
	c := &Client{HTTP: f.Client(), Version: "test"}
	res, err := c.Test(context.Background(), tofaServer(f, "tofa_secret"))
	if err != nil {
		t.Fatal(err)
	}
	if res.ServerName != "tofa" || res.Version != "0.14.2" || res.ServerID != "5f0c6c0e-0000-4000-8000-000000000001" || len(res.Libraries) != 3 {
		t.Fatalf("result = %+v", res)
	}
	if got := res.Libraries[0].Locations; !reflect.DeepEqual(got, []string{"/data/Movies", "/data/Movies 4K"}) {
		t.Fatalf("locations of the first library = %v", got)
	}
	// A library with only "path" still has a location.
	if got := res.Libraries[1].Locations; !reflect.DeepEqual(got, []string{"/data/TV"}) || res.Libraries[1].Type != "tv" {
		t.Fatalf("second library = %+v", res.Libraries[1])
	}
	if f.statusGotAuth {
		t.Fatal("the key was sent to /auth/status, which needs none")
	}
	if f.seenAuth != "Bearer tofa_secret" {
		t.Fatalf("Authorization = %q", f.seenAuth)
	}
}

func TestTofaTestErrors(t *testing.T) {
	f := newFakeTofa(t)
	notTofa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/") {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><html><body>Sign in</body></html>")
			return
		}
		http.NotFound(w, r)
	}))
	defer notTofa.Close()
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()

	tests := []struct {
		name   string
		server Server
		client *http.Client
		want   []string
		not    []string
	}{
		{"wrong key", tofaServer(f, "tofa_wrong"), f.Client(), []string{"refused the API key", "tofa said", "Invalid or expired token", "tofa_"}, []string{"tofa_wrong"}},
		{"no key", tofaServer(f, ""), f.Client(), []string{"needs an API key"}, nil},
		{"a web page", Server{Kind: KindTofa, BaseURL: notTofa.URL, Token: "tofa_secret"}, notTofa.Client(), []string{"does not look like a tofa server"}, nil},
		{"another server", Server{Kind: KindTofa, BaseURL: other.URL, Token: "tofa_secret"}, other.Client(), []string{"does not look like a tofa server"}, nil},
		{"nothing there", Server{Kind: KindTofa, BaseURL: "http://127.0.0.1:1", Token: "tofa_secret"}, f.Client(), []string{"Could not reach tofa"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &Client{HTTP: tc.client, Version: "test"}
			_, err := c.Test(context.Background(), tc.server)
			if err == nil {
				t.Fatal("no error")
			}
			var ue *UserError
			if !errors.As(err, &ue) {
				t.Fatalf("not a user error: %v", err)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%q is missing %q", err, w)
				}
			}
			for _, w := range tc.not {
				if strings.Contains(err.Error(), w) {
					t.Errorf("%q must not contain %q", err, w)
				}
			}
		})
	}
}

func TestTofaAddressForms(t *testing.T) {
	f := newFakeTofa(t)
	c := &Client{HTTP: f.Client(), Version: "test"}
	for _, suffix := range []string{"", "/", "/api", "/api/v1", "/api/v1/", "/API/V1"} {
		t.Run("suffix "+suffix, func(t *testing.T) {
			s := tofaServer(f, "tofa_secret")
			s.BaseURL = f.URL + suffix
			if _, err := c.Test(context.Background(), s); err != nil {
				t.Fatal(err)
			}
		})
	}
	if got, err := tofaBase(Server{BaseURL: "192.168.1.50:33333/api/v1/"}); err != nil || got != "http://192.168.1.50:33333" {
		t.Fatalf("tofaBase = %q, %v", got, err)
	}
}

func TestTofaScansTheFoldersThatChanged(t *testing.T) {
	m, tv := "11", "22"
	tests := []struct {
		name    string
		kind    MediaKind
		folders []string
		pathMap []PathMapping
		want    []string
	}{
		{"one movie folder, mapped", MediaMovie, []string{"/movies/Some Film (2008)", "/movies/Some Film (2008)"},
			[]PathMapping{{From: "/movies", To: "/data/Movies"}}, []string{"scoped:" + m + ":/data/Movies/Some Film (2008)"}},
		{"two folders of one library go in one scan", MediaMovie, []string{"/data/Movies/A (2001)", "/data/Movies 4K/B (2002)"},
			nil, []string{"scoped:" + m + ":/data/Movies/A (2001)|/data/Movies 4K/B (2002)"}},
		{"folders of two libraries", MediaTV, []string{"/data/TV/Show (2010)", "/data/Movies/C (2003)"},
			nil, []string{"scoped:22:/data/TV/Show (2010)", "scoped:11:/data/Movies/C (2003)"}},
		{"the most specific library wins", MediaMovie, []string{"/data/Movies/Home/clip"},
			nil, []string{"scoped:33:/data/Movies/Home/clip"}},
		{"a folder outside every library scans all of them", MediaTV, []string{"/elsewhere/Show (2010)"},
			nil, []string{"full:11", "full:22", "full:33"}},
		{"...but not for a book", MediaBook, []string{"/books/Someone/A Book"}, nil, nil},
		{"a prefix of a folder name is not inside it", MediaMovie, []string{"/data/MoviesExtra/X (2000)"},
			nil, []string{"full:11", "full:22", "full:33"}},
		{"a library folder is scanned as it is", MediaTV, []string{"/data/TV"}, nil, []string{"scoped:" + tv + ":/data/TV"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeTofa(t)
			c := &Client{HTTP: f.Client(), Version: "test"}
			s := tofaServer(f, "tofa_secret")
			s.PathMap = tc.pathMap
			if _, err := c.RefreshFolders(context.Background(), s, tc.kind, tc.folders); err != nil {
				t.Fatal(err)
			}
			if got := f.scanned(); !reflect.DeepEqual(got, tc.want) && !(len(got) == 0 && len(tc.want) == 0) {
				t.Fatalf("scans = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTofaRefreshAllScansEveryLibrary(t *testing.T) {
	f := newFakeTofa(t)
	c := &Client{HTTP: f.Client(), Version: "test"}
	if err := c.RefreshAll(context.Background(), tofaServer(f, "tofa_secret")); err != nil {
		t.Fatal(err)
	}
	if got := f.scanned(); !reflect.DeepEqual(got, []string{"full:11", "full:22", "full:33"}) {
		t.Fatalf("scans = %v", got)
	}
}

// A key that may read but not scan passes Test and then fails a scan. The
// message of that failure carries tofa's own text, so it can be told from a
// wrong key.
func TestTofaReadOnlyKeyIsExplainedOnScan(t *testing.T) {
	f := newFakeTofa(t)
	f.readOnly = true
	c := &Client{HTTP: f.Client(), Version: "test"}
	s := tofaServer(f, "tofa_secret")
	if _, err := c.Test(context.Background(), s); err != nil {
		t.Fatalf("a read only key can still be tested: %v", err)
	}
	for name, run := range map[string]func() error{
		"folders": func() error {
			_, err := c.RefreshFolders(context.Background(), s, MediaMovie, []string{"/data/Movies/A (2001)"})
			return err
		},
		"refresh now": func() error { return c.RefreshAll(context.Background(), s) },
	} {
		err := run()
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, w := range []string{"403", "This API key is read only", "full access"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q is missing %q", name, err, w)
			}
		}
		if strings.Contains(err.Error(), "tofa_secret") {
			t.Errorf("%s: the key is in the message: %q", name, err)
		}
	}
	if got := f.scanned(); len(got) != 0 {
		t.Fatalf("scans = %v", got)
	}
}

func TestTofaHasNoTitleLookup(t *testing.T) {
	f := newFakeTofa(t)
	c := &Client{HTTP: f.Client(), Version: "test"}
	if _, found, err := c.Find(context.Background(), tofaServer(f, "tofa_secret"), MediaMovie, 10378); found || err != nil {
		t.Fatalf("found = %v, err = %v", found, err)
	}
}

func TestTofaKind(t *testing.T) {
	for _, in := range []string{"tofa", " TOFA ", "Tofa"} {
		if k, ok := ParseKind(in); !ok || k != KindTofa || k.Label() != "tofa" {
			t.Errorf("ParseKind(%q) = %q, %v", in, k, ok)
		}
	}
}

// A copy and paste often brings a space or a line break along. They are cut off
// before the key goes into the header; a line break inside the key is refused
// with a clear message instead of a failed request.
func TestTofaKeyIsTrimmedAndCheckedForControlCharacters(t *testing.T) {
	cases := []struct {
		name    string
		token   string
		wantErr string
	}{
		{"plain", "tofa_secret", ""},
		{"spaces around", "  tofa_secret  ", ""},
		{"windows line break after", "tofa_secret\r\n", ""},
		{"line break before", "\ntofa_secret", ""},
		{"tab around", "\ttofa_secret\t", ""},
		{"line break inside", "tofa_\nsecret", "control character"},
		{"nul inside", "tofa_\x00secret", "control character"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeTofa(t)
			c := &Client{HTTP: f.Client(), Version: "test"}
			_, err := c.Test(context.Background(), tofaServer(f, tc.token))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

// One library that cannot be scanned does not stop the others. The first
// failure is the one returned.
func TestTofaRefreshAllScansTheOthersWhenOneFails(t *testing.T) {
	f := newFakeTofa(t)
	// The key may read but not scan, so every scan fails; all three are still tried.
	f.readOnly = true
	c := &Client{HTTP: f.Client(), Version: "test"}
	err := c.RefreshAll(context.Background(), tofaServer(f, "tofa_secret"))
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("err = %v, want the first scan failure", err)
	}
	if got := f.attempts(); got != 3 {
		t.Fatalf("scan attempts = %d, want 3", got)
	}
}
