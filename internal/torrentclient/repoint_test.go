package torrentclient_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anacrolix/torrent"

	mediarium "github.com/rdborg/mediarium/internal/torrentclient"
)

// downloaded is a torrent that has finished downloading only its movie file
// (the nfo and the sample were left out), as a real download does.
type downloaded struct {
	sw     *swarm
	engine *mediarium.Client
	tr     *torrent.Torrent
	dir    string // the download folder
	movie  string // movie.mkv in the download folder
}

func finishedDownload(t *testing.T) *downloaded {
	t.Helper()
	sw := newSwarm(t, swarmFiles(), 0)
	engine, tr, dir := sw.leech(t, true)
	ctl := mediarium.NewControl(tr)
	if err := ctl.SetSkipped([]string{"Release/movie.nfo", "Release/Sample/sample.mkv"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := ctl.Download(ctx, 0, nil); err != nil {
		t.Fatalf("download: %v", err)
	}
	return &downloaded{sw: sw, engine: engine, tr: tr, dir: dir, movie: filepath.Join(dir, "Release", "movie.mkv")}
}

// copyTo copies the downloaded movie to a library path (what an import does
// when a hardlink is not possible) and returns that path.
func (d *downloaded) copyTo(t *testing.T, rel string) string {
	t.Helper()
	dest := filepath.Join(t.TempDir(), filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(d.movie)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dest
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func TestRepointSeedsFromTheLibraryAndRemovesTheCopy(t *testing.T) {
	d := finishedDownload(t)
	lib := d.copyTo(t, "Movies/Film (2020)/Film (2020) 1080p.mkv")
	before := d.tr.BytesCompleted()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	nt, rep, err := d.engine.Repoint(ctx, d.tr, d.dir, map[string]string{d.movie: lib})
	if err != nil {
		t.Fatalf("repoint: %v", err)
	}
	if nt == d.tr {
		t.Fatal("the torrent should have been started again on the new files")
	}
	if nt.BytesCompleted() != before {
		t.Fatalf("completed %d bytes, want %d", nt.BytesCompleted(), before)
	}
	if rep.Removed != 1 || len(rep.Files) != 1 || rep.Files[0].Path != lib {
		t.Fatalf("result = %+v", rep)
	}
	if exists(d.movie) {
		t.Fatal("the extra copy in the download folder should be gone")
	}
	if !exists(lib) {
		t.Fatal("the library file must stay")
	}
	if d.engine.Torrents() != 1 {
		t.Fatalf("engine runs %d torrents, want 1", d.engine.Torrents())
	}
	if err := rep.Intact(); err != nil {
		t.Fatalf("intact: %v", err)
	}

	// A new peer gets the movie from the library file.
	leech, ltr, ldir := d.sw.leech(t, false)
	_ = leech
	addrs := d.engine.ListenAddrs()
	if len(addrs) == 0 {
		t.Fatal("engine has no listen address")
	}
	ltr.AddPeers([]torrent.PeerInfo{{Addr: addrString(addrs[0])}})
	lctl := mediarium.NewControl(ltr)
	if err := lctl.SetSkipped([]string{"Release/movie.nfo", "Release/Sample/sample.mkv"}); err != nil {
		t.Fatal(err)
	}
	// The original seeder must not be the source: only the repointed engine is.
	if err := lctl.Download(ctx, 20*time.Second, nil); err != nil {
		t.Fatalf("download from the repointed torrent: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(ldir, "Release", "movie.mkv"))
	if err != nil || !bytes.Equal(got, d.sw.files["movie.mkv"]) {
		t.Fatalf("the copy from the repointed torrent is wrong: %v", err)
	}
}

func TestRepointRefusesFilesThatAreNotTheTorrent(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, lib string)
		wantErr error
	}{
		{"one byte changed", func(t *testing.T, lib string) {
			b, _ := os.ReadFile(lib)
			b[len(b)/2] ^= 0xff
			if err := os.WriteFile(lib, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}, mediarium.ErrRepointChanged},
		{"a different size", func(t *testing.T, lib string) {
			if err := os.WriteFile(lib, []byte("short"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, mediarium.ErrNothingToRepoint},
		{"gone", func(t *testing.T, lib string) {
			if err := os.Remove(lib); err != nil {
				t.Fatal(err)
			}
		}, mediarium.ErrNothingToRepoint},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := finishedDownload(t)
			lib := d.copyTo(t, "Film.mkv")
			tc.prepare(t, lib)
			libBefore, _ := os.ReadFile(lib)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			nt, rep, err := d.engine.Repoint(ctx, d.tr, d.dir, map[string]string{d.movie: lib})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if rep != nil {
				t.Fatalf("no result expected, got %+v", rep)
			}
			if nt == nil {
				t.Fatal("the torrent must carry on")
			}
			if !exists(d.movie) {
				t.Fatal("the download's own file must not be deleted")
			}
			if exists(lib) {
				after, _ := os.ReadFile(lib)
				if !bytes.Equal(after, libBefore) {
					t.Fatal("the library file must not be touched")
				}
			}
			if d.engine.Torrents() != 1 {
				t.Fatalf("engine runs %d torrents, want 1", d.engine.Torrents())
			}
			// Still seeding what it had.
			waitUntil(t, "the torrent to know its data again", func() bool { return nt.BytesCompleted() >= 700_000-2*testPieceLen })
		})
	}
}

func TestRepointLeavesAHardlinkAlone(t *testing.T) {
	d := finishedDownload(t)
	lib := filepath.Join(t.TempDir(), "Film.mkv")
	if err := os.Link(d.movie, lib); err != nil {
		t.Skipf("no hardlinks here: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	nt, _, err := d.engine.Repoint(ctx, d.tr, d.dir, map[string]string{d.movie: lib})
	if !errors.Is(err, mediarium.ErrNothingToRepoint) {
		t.Fatalf("error = %v, want nothing to do", err)
	}
	if nt != d.tr {
		t.Fatal("a hardlinked file needs no change")
	}
	if !exists(d.movie) || !exists(lib) {
		t.Fatal("both names must stay")
	}
}

func TestRepointedNeverWritesToTheLibraryAndNoticesChanges(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, lib string)
		bad    bool
	}{
		{"untouched", func(*testing.T, string) {}, false},
		{"deleted", func(t *testing.T, lib string) {
			if err := os.Remove(lib); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"moved", func(t *testing.T, lib string) {
			if err := os.Rename(lib, lib+".moved"); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"edited", func(t *testing.T, lib string) {
			if err := os.WriteFile(lib, []byte("something else entirely"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"same size, new time", func(t *testing.T, lib string) {
			later := time.Now().Add(2 * time.Hour)
			if err := os.Chtimes(lib, later, later); err != nil {
				t.Fatal(err)
			}
		}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := finishedDownload(t)
			lib := d.copyTo(t, "Film.mkv")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_, rep, err := d.engine.Repoint(ctx, d.tr, d.dir, map[string]string{d.movie: lib})
			if err != nil {
				t.Fatal(err)
			}
			tc.change(t, lib)
			if got := rep.Intact(); (got != nil) != tc.bad {
				t.Fatalf("Intact = %v, want an error: %v", got, tc.bad)
			}
			if tc.name == "deleted" || tc.name == "moved" {
				// Nothing may ever be written to where the file was.
				time.Sleep(300 * time.Millisecond)
				if exists(lib) {
					t.Fatal("the torrent wrote into the library")
				}
			}
		})
	}
}

func TestSeedLoop(t *testing.T) {
	boom := errors.New("a library file changed")
	tests := []struct {
		name     string
		goal     mediarium.SeedGoal
		uploaded int64
		intact   func() error
		wantMet  bool
		wantErr  error
	}{
		{"ratio reached", mediarium.SeedGoal{Ratio: 1}, 100, nil, true, nil},
		{"do not seed", mediarium.SeedGoal{NoSeed: true}, 0, nil, true, nil},
		{"a changed file ends it before the goal", mediarium.SeedGoal{Ratio: 1}, 100, func() error { return boom }, false, boom},
		{"unlimited waits for the context", mediarium.SeedGoal{}, 1 << 30, nil, false, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			met, err := mediarium.SeedLoop(ctx, 100, time.Now(), tc.goal, 10*time.Millisecond, func() int64 { return tc.uploaded }, tc.intact)
			if met != tc.wantMet || !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Fatalf("SeedLoop = %v, %v; want %v, %v", met, err, tc.wantMet, tc.wantErr)
			}
		})
	}
}

func TestSeedLoopSeesAFileChangeLater(t *testing.T) {
	var bad atomic.Bool
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() { time.Sleep(60 * time.Millisecond); bad.Store(true) }()
	_, err := mediarium.SeedLoop(ctx, 100, time.Now(), mediarium.SeedGoal{}, 10*time.Millisecond, func() int64 { return 0 }, func() error {
		if bad.Load() {
			return errors.New("gone")
		}
		return nil
	})
	if err == nil {
		t.Fatal("a file that went missing while seeding must end the loop")
	}
}
