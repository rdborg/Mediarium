package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/blocklist"
	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/music"
	"github.com/rdborg/mediarium/internal/queue"
	"github.com/rdborg/mediarium/internal/settings"
	"github.com/rdborg/mediarium/internal/slskd"
)

// sharedFolder is a Soulseek user's folder with n songs of 9 MB, as slskd
// lists it in the answer to a search.
func sharedFolder(user, dir, ext string, n int, free bool) map[string]any {
	var files []map[string]any
	for i := 1; i <= n; i++ {
		f := map[string]any{"filename": fmt.Sprintf(`Share\%s\%02d Song.%s`, dir, i, ext), "size": 9000000}
		if ext == "mp3" {
			f["bitRate"] = 320
		}
		files = append(files, f)
	}
	return map[string]any{"username": user, "hasFreeUploadSlot": free, "files": files}
}

// autoFixture is a server with a wanted album of three songs, a Newznab indexer
// that has it as MP3 320 and an slskd that answers with shares.
type autoFixture struct {
	s       *Server
	artist  music.Artist
	album   music.Album
	profile music.Profile

	mu       sync.Mutex
	shares   []map[string]any
	offline  bool
	searches int // asks to slskd
}

func newAutoFixture(t *testing.T, shares ...map[string]any) *autoFixture {
	t.Helper()
	f := &autoFixture{s: newAuditServer(t), shares: shares}
	s := f.s
	s.dispatch.Stop() // only what the download line records
	// A grab sends its notification in the background. It must be done before
	// the database and the temporary folder go away.
	t.Cleanup(s.bg.Wait)
	sl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/api/v0")
		switch {
		case p == "/server" && f.offline:
			_, _ = w.Write([]byte(slskdOffline))
		case p == "/server":
			_, _ = w.Write([]byte(slskdOnline))
		case p == "/searches" && r.Method == http.MethodPost:
			f.searches++
			_, _ = w.Write([]byte(`{"id":"s","isComplete":true}`))
		case strings.HasSuffix(p, "/responses"):
			_ = json.NewEncoder(w).Encode(f.shares)
		case strings.HasPrefix(p, "/searches/"):
			_, _ = w.Write([]byte(`{"id":"s","isComplete":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(sl.Close)
	for k, v := range map[string]string{settings.KeyModulesMusic: "1", settings.KeySoulseekURL: sl.URL, settings.KeySoulseekFolder: t.TempDir(), settings.KeySoulseekAuto: "1"} {
		f.set(t, k, v)
	}
	if err := s.Settings.Set(settings.KeySoulseekAPIKey, "key", true); err != nil {
		t.Fatal(err)
	}
	idx := newOriginIndexer(t)
	if _, err := s.IndexerRepo.Create(indexers.Instance{Name: "Fixture", BaseURL: idx.URL, APIKey: "k", Protocol: indexers.ProtocolUsenet, Kind: indexers.KindNewznab, Enabled: true}, nil); err != nil {
		t.Fatal(err)
	}
	artist, albums, err := s.MusicRepo.AddArtist(music.Artist{MBID: "mb-1", Name: "Fixture Band", Monitored: true}, []music.Album{{MBID: "rg-1", Title: "Fixture Album", Type: "album", ReleaseDate: "2001-01-01", Monitored: true}})
	if err != nil {
		t.Fatal(err)
	}
	f.artist, f.album = artist, albums[0]
	if err := s.MusicRepo.ReplaceTracks(f.album.ID, []music.Track{{Disc: 1, Position: 1, Title: "One"}, {Disc: 1, Position: 2, Title: "Two"}, {Disc: 1, Position: 3, Title: "Three"}}); err != nil {
		t.Fatal(err)
	}
	lossy := music.Profile{ID: 91, Name: "lossy", Allowed: []music.Tier{music.TierMP3320}, Cutoff: music.TierMP3320}
	f.profile = music.Profile{ID: 90, Name: "both", Allowed: []music.Tier{music.TierMP3320, music.TierFLAC}, Cutoff: music.TierFLAC, FallbackProfiles: []music.Profile{lossy}}
	return f
}

func (f *autoFixture) set(t *testing.T, key, value string) {
	t.Helper()
	if err := f.s.Settings.Set(key, value, false); err != nil {
		t.Fatal(err)
	}
}

// hunt runs one automatic search and answers the protocol and the name of what
// it put in the download line ("" for nothing).
func (f *autoFixture) hunt(t *testing.T, withIndexers bool) (queue.Protocol, string) {
	t.Helper()
	var instances []indexers.Instance
	if withIndexers {
		var err error
		if instances, err = f.s.searchableIndexers(); err != nil || len(instances) != 1 {
			t.Fatalf("indexers: %v %v", instances, err)
		}
	}
	grabbed := f.s.huntAlbum(context.Background(), f.artist, f.album, f.profile, instances, f.s.searchSkipKeys(), false)
	items, err := f.s.QueueRepo.List()
	if err != nil || (len(items) == 1) != grabbed {
		t.Fatalf("grabbed = %v with %d items in the line, %v", grabbed, len(items), err)
	}
	if !grabbed {
		return "", ""
	}
	return items[0].Protocol, items[0].ReleaseTitle
}

const albumDir = "Fixture Band - Fixture Album (2001)"

// Which source an automatic search takes an album from.
func TestAutomaticSoulseekSearch(t *testing.T) {
	flac := sharedFolder("alice", albumDir, "flac", 3, true)
	mp3 := sharedFolder("alice", albumDir, "mp3", 3, true)
	cases := []struct {
		name       string
		shares     []map[string]any
		order      string
		off        bool // the switch is off
		offline    bool // slskd is not logged in
		noIndexers bool
		want       queue.Protocol
		noSearch   bool // Soulseek must not be asked
	}{
		{name: "off: only the indexers", shares: []map[string]any{flac}, off: true, want: queue.ProtocolUsenet, noSearch: true},
		{name: "best quality is on Soulseek", shares: []map[string]any{flac}, want: queue.ProtocolSoulseek},
		{name: "the same quality: the indexer is kept", shares: []map[string]any{mp3}, want: queue.ProtocolUsenet},
		{name: "Soulseek first", shares: []map[string]any{mp3}, order: "soulseek,usenet,torrent", want: queue.ProtocolSoulseek},
		{name: "Soulseek first but it has nothing", order: "soulseek,usenet,torrent", want: queue.ProtocolUsenet},
		{name: "Soulseek first but slskd is not connected", shares: []map[string]any{mp3}, order: "soulseek,usenet,torrent", offline: true, want: queue.ProtocolUsenet, noSearch: true},
		{name: "Usenet first, so Soulseek is not asked", shares: []map[string]any{flac}, order: "usenet,torrent,soulseek", want: queue.ProtocolUsenet, noSearch: true},
		{name: "torrents first, none there, then Soulseek", shares: []map[string]any{flac}, order: "torrent,soulseek,usenet", want: queue.ProtocolSoulseek},
		{name: "no indexers at all", shares: []map[string]any{mp3}, noIndexers: true, want: queue.ProtocolSoulseek},
		{name: "a folder with a song missing", shares: []map[string]any{sharedFolder("alice", albumDir, "flac", 2, true)}, noIndexers: true},
		{name: "a folder with far more than the album", shares: []map[string]any{sharedFolder("alice", albumDir, "flac", 40, true)}, noIndexers: true},
		{name: "another album", shares: []map[string]any{sharedFolder("alice", "Fixture Band - Other Songs (2001)", "flac", 3, true)}, noIndexers: true},
		{name: "a quality the profile doesn't take", shares: []map[string]any{sharedFolder("alice", albumDir, "ogg", 3, true)}, noIndexers: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f := newAutoFixture(t, c.shares...)
			f.offline = c.offline
			f.set(t, settings.KeyMusicSourceOrder, c.order)
			if c.off {
				f.set(t, settings.KeySoulseekAuto, "")
			}
			if got, title := f.hunt(t, !c.noIndexers); got != c.want {
				t.Errorf("took %q (%s), want %q", got, title, c.want)
			}
			if c.noSearch != (f.searches == 0) {
				t.Errorf("Soulseek was asked %d times", f.searches)
			}
		})
	}
}

// The folder's name is written in many ways; the album is recognised in the
// usual ones.
func TestAutomaticSoulseekFolderNames(t *testing.T) {
	for _, dir := range []string{albumDir, `Fixture Band\Fixture Album`, `Fixture Band\Fixture Album (2001)`, `Fixture Band\2001 - Fixture Album`, `Fixture Band\(2001) Fixture Album`, `Fixture Band\[2001] Fixture Album`, `Fixture Band - 2001 - Fixture Album`, `Fixture Band\Fixture Album [FLAC]`} {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			f := newAutoFixture(t, sharedFolder("alice", dir, "flac", 3, true))
			if got, _ := f.hunt(t, false); got != queue.ProtocolSoulseek {
				t.Errorf("the folder %q was not taken", dir)
			}
		})
	}
}

// A user who fails is left out, another with the very same folder is tried, and
// after three users the search moves on to the next source.
func TestAutomaticSoulseekMovesOnAfterThreeUsers(t *testing.T) {
	var shares []map[string]any
	for _, u := range []string{"alice", "bob", "carol", "dave"} {
		shares = append(shares, sharedFolder(u, albumDir, "flac", 3, true))
	}
	f := newAutoFixture(t, shares...)
	f.set(t, settings.KeyMusicSourceOrder, "soulseek,usenet,torrent")
	var users []string
	for i := 0; i < 4; i++ {
		protocol, title := f.hunt(t, true)
		items, _ := f.s.QueueRepo.List()
		if i == 3 {
			if protocol != queue.ProtocolUsenet {
				t.Fatalf("after %v failed, %q was taken, want Usenet", users, protocol)
			}
			break
		}
		if protocol != queue.ProtocolSoulseek {
			t.Fatalf("try %d took %q (%s)", i+1, protocol, title)
		}
		g, err := decodeSoulseek(items[0].NZBURL)
		if err != nil {
			t.Fatal(err)
		}
		users = append(users, g.User)
		if !f.s.blocklistAlbumRelease(items[0].ID, f.album.ID, title, indexers.ProtocolSoulseek, fmt.Errorf("%s couldn't send the files", g.User)) {
			t.Fatal("not blocklisted")
		}
		if err := f.s.QueueRepo.Delete(items[0].ID); err != nil {
			t.Fatal(err)
		}
		if err := f.s.MusicRepo.SetAlbumStatus(f.album.ID, music.StatusMissing); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(users, ",") != "alice,bob,carol" {
		t.Errorf("users tried: %v", users)
	}
}

func TestParseMusicSourceOrder(t *testing.T) {
	for v, ok := range map[string]bool{"": true, "soulseek,usenet,torrent": true, " torrent , usenet , soulseek ": true, "soulseek": false, "soulseek,usenet": false, "soulseek,soulseek,usenet": false, "soulseek,usenet,ftp": false, "soulseek,usenet,torrent,usenet": false} {
		if _, got := parseMusicSourceOrder(v); got != ok {
			t.Errorf("%q: ok = %v, want %v", v, got, ok)
		}
	}
}

func TestCheckSoulseekAuto(t *testing.T) {
	num, text := func(n int) *int { return &n }, func(s string) *string { return &s }
	cases := []struct {
		order   *string
		minutes *int
		bad     bool
	}{{nil, nil, false}, {text(""), num(10), false}, {text("usenet,soulseek,torrent"), num(2880), false}, {text("usenet"), nil, true}, {nil, num(9), true}, {nil, num(2881), true}, {nil, num(-5), true}}
	for i, c := range cases {
		if got := checkSoulseekAuto(c.order, c.minutes); (got != "") != c.bad {
			t.Errorf("case %d: %q", i, got)
		}
	}
}

func TestWaitText(t *testing.T) {
	for d, want := range map[time.Duration]string{time.Hour: "1 hour", 6 * time.Hour: "6 hours", 30 * time.Minute: "30 minutes", 90 * time.Minute: "90 minutes"} {
		if got := waitText(d); got != want {
			t.Errorf("%v = %q, want %q", d, got, want)
		}
	}
}

// Two users share the same folder: one of them on the blocklist says nothing
// about the other.
func TestSoulseekBlocklistIsPerUser(t *testing.T) {
	files := []slskd.Want{{Filename: `a\1.flac`, Size: 5}}
	alice, bob := encodeSoulseek(soulseekGrab{User: "Alice", Files: files}), encodeSoulseek(soulseekGrab{User: "bob", Files: files})
	s := newBareServer(t)
	ids, _ := soulseekReleaseIDs(alice)
	if err := s.Blocklist.Add(blocklist.Entry{ReleaseTitle: "Album [FLAC]", Protocol: "soulseek", Reason: "x", ReleaseID: firstID(ids)}); err != nil {
		t.Fatal(err)
	}
	keys, err := s.Blocklist.Keys()
	if err != nil {
		t.Fatal(err)
	}
	if !soulseekBlocked(keys, "Album [FLAC]", alice, 1) || soulseekBlocked(keys, "Album [FLAC]", bob, 1) {
		t.Errorf("alice blocked = %v, bob blocked = %v", soulseekBlocked(keys, "Album [FLAC]", alice, 1), soulseekBlocked(keys, "Album [FLAC]", bob, 1))
	}
}

// Giving up on a user takes the waiting files off slskd's list, and a refusal
// from the user counts against the user only while slskd itself is connected.
func TestSoulseekGivingUp(t *testing.T) {
	oldPoll, oldQueued := soulseekPoll, soulseekQueuedFor
	soulseekPoll, soulseekQueuedFor = 20*time.Millisecond, 200*time.Millisecond
	defer func() { soulseekPoll, soulseekQueuedFor = oldPoll, oldQueued }()
	files := []slskd.Want{{Filename: `Share\Album\01 One.flac`, Size: 10}, {Filename: `Share\Album\02 Two.flac`, Size: 10}}
	for _, c := range []struct {
		name, server string
		refuse       bool
		wantBad      bool
		wantCancel   string
	}{
		{"waited too long", slskdOnline, false, true, "2"},
		{"the user refuses", slskdOnline, true, true, ""},
		{"slskd is not connected", slskdOffline, true, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			var mu sync.Mutex
			var cancelled []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := strings.TrimPrefix(r.URL.Path, "/api/v0")
				switch {
				case p == "/server":
					_, _ = w.Write([]byte(c.server))
				case p == "/transfers/downloads/batches" && c.refuse:
					w.WriteHeader(http.StatusInternalServerError)
				case p == "/transfers/downloads/batches":
					w.WriteHeader(http.StatusCreated)
				case r.Method == http.MethodDelete:
					mu.Lock()
					cancelled = append(cancelled, p[strings.LastIndex(p, "/")+1:])
					mu.Unlock()
					w.WriteHeader(http.StatusNoContent)
				case p == "/transfers/downloads/carol":
					_ = json.NewEncoder(w).Encode(map[string]any{"directories": []any{map[string]any{"files": []any{
						map[string]any{"id": "1", "filename": files[0].Filename, "size": 10, "state": "Completed, Succeeded", "bytesTransferred": 10},
						map[string]any{"id": "2", "filename": files[1].Filename, "size": 10, "state": "Queued, Remotely"},
					}}}})
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()
			s := newBareServer(t)
			for k, v := range map[string]string{settings.KeyModulesMusic: "1", settings.KeySoulseekURL: srv.URL, settings.KeySoulseekFolder: t.TempDir()} {
				if err := s.Settings.Set(k, v, false); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Settings.Set(settings.KeySoulseekAPIKey, "key", true); err != nil {
				t.Fatal(err)
			}
			want := files
			if c.refuse {
				want = []slskd.Want{{Filename: `Share\Album\09 New.flac`, Size: 10}} // not on slskd's list yet, so it is asked for
			}
			link := encodeSoulseek(soulseekGrab{User: "carol", Files: want})
			id, err := s.QueueRepo.Enqueue(queue.Item{ReleaseTitle: "Album", NZBURL: link, Protocol: queue.ProtocolSoulseek})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_, err = s.downloadSoulseek(ctx, id, link)
			if err == nil || isBadRelease(err) != c.wantBad {
				t.Errorf("error %v, the user's fault = %v, want %v", err, isBadRelease(err), c.wantBad)
			}
			mu.Lock()
			defer mu.Unlock()
			if got := strings.Join(cancelled, ","); got != c.wantCancel {
				t.Errorf("cancelled %q, want %q", got, c.wantCancel)
			}
		})
	}
}
