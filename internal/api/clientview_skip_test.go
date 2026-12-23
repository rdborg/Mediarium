package api

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// One subfolder that can't be read must not fail the whole import. The walk is
// given by the test, because a folder that can't be read is hard to make on
// every system the tests run on.
func TestBuildClientViewSkipsUnreadableSubfolders(t *testing.T) {
	content := t.TempDir()
	if err := os.MkdirAll(filepath.Join(content, "good"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(content, "bad"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(content, "good", "movie.mkv")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	entry := func(p string) fs.DirEntry {
		fi, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		return fs.FileInfoToDirEntry(fi)
	}
	denied := errors.New("permission denied")
	// walkOf makes a walk that reports the given steps in order.
	type step struct {
		path string
		d    fs.DirEntry
		err  error
	}
	walkOf := func(steps ...step) func(string, fs.WalkDirFunc) error {
		return func(_ string, fn fs.WalkDirFunc) error {
			for _, s := range steps {
				if err := fn(s.path, s.d, s.err); err != nil {
					return err
				}
			}
			return nil
		}
	}
	linksWork := func() bool {
		probe := filepath.Join(t.TempDir(), "probe")
		if err := os.Symlink(file, probe); err != nil {
			return false
		}
		return true
	}()

	tests := []struct {
		name      string
		steps     []step
		needsLink bool
		wantN     int
		wantErr   bool
	}{
		{
			name: "an unreadable subfolder is skipped and the rest is linked",
			steps: []step{
				{content, entry(content), nil},
				{filepath.Join(content, "bad"), entry(filepath.Join(content, "bad")), nil},
				{filepath.Join(content, "bad"), entry(filepath.Join(content, "bad")), denied},
				{filepath.Join(content, "good"), entry(filepath.Join(content, "good")), nil},
				{file, entry(file), nil},
			},
			needsLink: true,
			wantN:     1,
		},
		{
			name: "nothing readable is an error",
			steps: []step{
				{content, entry(content), nil},
				{filepath.Join(content, "bad"), entry(filepath.Join(content, "bad")), nil},
				{filepath.Join(content, "bad"), entry(filepath.Join(content, "bad")), denied},
			},
			wantErr: true,
		},
		{
			name:    "the folder itself unreadable is an error",
			steps:   []step{{content, nil, denied}},
			wantErr: true,
		},
		{
			name:  "an empty folder is no error, the caller reports it",
			steps: []step{{content, entry(content), nil}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.needsLink && !linksWork {
				t.Skip("this system does not let the test make links")
			}
			view := t.TempDir()
			n, err := buildClientViewWith(content, view, walkOf(tt.steps...))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if n != tt.wantN {
				t.Errorf("linked %d files, want %d", n, tt.wantN)
			}
			if tt.wantErr && !errors.Is(err, denied) {
				t.Errorf("err = %v, want the read error", err)
			}
		})
	}
}

// With the real walk, a normal folder is linked as before.
func TestBuildClientViewReadsAFolder(t *testing.T) {
	content := t.TempDir()
	if err := os.MkdirAll(filepath.Join(content, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(content, "sub", "a.mkv"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	view := t.TempDir()
	n, err := buildClientView(content, view)
	if err != nil {
		if _, lerr := os.Stat(filepath.Join(view, "sub")); lerr == nil {
			t.Skipf("this system does not let the test make links: %v", err)
		}
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("linked %d files, want 1", n)
	}
}
