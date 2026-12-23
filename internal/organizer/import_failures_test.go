package organizer_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rdborg/mediarium/internal/organizer"
)

// An import that cannot finish says so, leaves the source file exactly as it
// was, and leaves nothing half-written beside the destination.
func TestFailedImportLeavesTheSourceAndNoStrayFiles(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, root string) (dest string)
	}{
		{"the folder for the destination is a file", func(t *testing.T, root string) string {
			writeFile(t, filepath.Join(root, "lib", "Show"), "i am a file")
			return filepath.Join(root, "lib", "Show", "Season 1", "e.mkv")
		}},
		{"the destination is a folder", func(t *testing.T, root string) string {
			dest := filepath.Join(root, "lib", "e.mkv")
			if err := os.MkdirAll(filepath.Join(dest, "inner"), 0o755); err != nil {
				t.Fatal(err)
			}
			return dest
		}},
		{"the destination folder cannot be written to", func(t *testing.T, root string) string {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("folder permissions are not enforced here")
			}
			dir := filepath.Join(root, "lib", "ro")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(dir, 0o755) })
			return filepath.Join(dir, "e.mkv")
		}},
		{"the destination name has a null byte", func(t *testing.T, root string) string {
			return filepath.Join(root, "lib", "bad\x00name.mkv")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(root, "downloads", "release", "e.mkv")
			writeFile(t, src, "movie bytes")
			dest := tt.setup(t, root)
			if _, err := organizer.Import(src, dest, organizer.ConflictOverwrite, nil); err == nil {
				t.Fatal("the import said it worked")
			}
			if got := readFile(t, src); got != "movie bytes" {
				t.Errorf("the source changed: %q", got)
			}
			var stray []string
			filepath.Walk(filepath.Join(root, "lib"), func(p string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() && filepath.Base(p) != "Show" {
					stray = append(stray, p)
				}
				return nil
			})
			if len(stray) > 0 {
				t.Errorf("files left behind: %v", stray)
			}
		})
	}
}
