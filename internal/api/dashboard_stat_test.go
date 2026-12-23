package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatFileSizesKeepsTheOrder(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	var want []int64
	for i := 0; i < 50; i++ {
		p := filepath.Join(dir, "f"+string(rune('a'+i%26))+string(rune('a'+i/26)))
		if err := os.WriteFile(p, make([]byte, i*10), 0o644); err != nil {
			t.Fatal(err)
		}
		paths, want = append(paths, p), append(want, int64(i*10))
	}
	// An empty path and a file that is not there count as 0.
	paths, want = append(paths, "", filepath.Join(dir, "missing")), append(want, 0, 0)
	got := statFileSizes(paths)
	if len(got) != len(want) {
		t.Fatalf("got %d sizes, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("size %d (%q): got %d, want %d", i, paths[i], got[i], want[i])
		}
	}
	if got := statFileSizes(nil); len(got) != 0 {
		t.Fatalf("no paths gave %v", got)
	}
}
