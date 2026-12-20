package organizer

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rdborg/mediarium/internal/mediainfo/mediainfotest"
)

func TestRecoverExtensionlessVideos(t *testing.T) {
	dir := t.TempDir()
	video := mediainfotest.MKV(1200)
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"randomname":       video,
		"nested/episode":   video,
		"already.mkv":      video,
		"collision":        video,
		"collision.mkv":    []byte("keep existing file"),
		"archive":          []byte("Rar!\x1a\x07\x00archive"),
		"randomdata":       []byte("not a video file at all"),
		".hidden":          video,
		"wrong.bin":        video,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A link to valid video must not be inspected or recovered.
	_ = os.Symlink(filepath.Join(dir, "randomname"), filepath.Join(dir, "link"))
	count, err := RecoverExtensionlessVideos(context.Background(), dir)
	if err != nil || count != 2 {
		t.Fatalf("recovered %d files, want 2; err = %v", count, err)
	}
	for _, name := range []string{"randomname.mkv", "nested/episode.mkv"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(data, video) {
			t.Fatalf("%s: incorrect contents or error: %v", name, err)
		}
	}
	for name, want := range files {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(data, want) {
			t.Fatalf("original %s was changed: %v", name, err)
		}
	}
	for _, name := range []string{"archive.mkv", "randomdata.mkv", ".hidden.mkv", "wrong.bin.mkv", "link.mkv"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected recovered file %s: %v", name, err)
		}
	}
	count, err = RecoverExtensionlessVideos(context.Background(), dir)
	if err != nil || count != 0 {
		t.Fatalf("retry recovered %d more files: %v", count, err)
	}
	got, err := FindVideoFiles(dir)
	want := []string{filepath.Join(dir, "already.mkv"), filepath.Join(dir, "collision.mkv"), filepath.Join(dir, "nested", "episode.mkv"), filepath.Join(dir, "randomname.mkv")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("FindVideoFiles = %v, %v; want %v", got, err, want)
	}
}

func TestRecoverExtensionlessVideosLargest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "obfuscated")
	if err := os.WriteFile(path, mediainfotest.MKV(5400), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := FindLargestVideoFile(dir); err == nil {
		t.Fatal("extensionless video unexpectedly recognized before recovery")
	}
	if _, err := RecoverExtensionlessVideos(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
	got, err := FindLargestVideoFile(dir)
	if err != nil || got != path+".mkv" {
		t.Fatalf("got %q, %v; want %q", got, err, path+".mkv")
	}
}

func TestRecoverExtensionlessVideosCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RecoverExtensionlessVideos(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
