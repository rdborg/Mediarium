package organizer

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// PAR2 data names files, and a stranger wrote it: the names Mediarium keeps
// for its own notes are never given to a file of the release.
func TestDeobfuscateRefusesReservedNames(t *testing.T) {
	for _, name := range []string{".mediarium-client-hash", ".MEDIARIUM-client-content", "sub/.mediarium-usenet-job", `sub\.mediarium-password`, ".debrid-id"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			set := []byte("0123456789abcdef")
			data := []byte("all\n")
			writeFileT(t, filepath.Join(dir, "x.par2"), fileDesc(set, name, data))
			writeFileT(t, filepath.Join(dir, "a8f3.bin"), data)
			if n, err := Deobfuscate(dir); err != nil || n != 0 {
				t.Fatalf("Deobfuscate = %d, %v", n, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "a8f3.bin")); err != nil {
				t.Fatalf("the file should keep its name: %v", err)
			}
		})
	}
}

func writeFileT(t *testing.T, p string, data []byte) {
	t.Helper()
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreReserved(t *testing.T) {
	dir := t.TempDir()
	writeFileT(t, filepath.Join(dir, ".mediarium-progress"), []byte("mine"))
	writeFileT(t, filepath.Join(dir, "Movie.mkv"), []byte("movie"))
	before, err := readReserved(dir)
	if err != nil {
		t.Fatal(err)
	}
	if undone, err := restoreReserved(dir, before); err != nil || undone {
		t.Fatalf("nothing changed, got %v, %v", undone, err)
	}
	writeFileT(t, filepath.Join(dir, ".mediarium-progress"), []byte("theirs"))
	writeFileT(t, filepath.Join(dir, ".mediarium-client-hash"), []byte("all"))
	if undone, err := restoreReserved(dir, before); err != nil || !undone {
		t.Fatalf("want it undone, got %v, %v", undone, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".mediarium-progress")); string(b) != "mine" {
		t.Errorf("the note was not put back: %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, ".mediarium-client-hash")); !os.IsNotExist(err) {
		t.Errorf("the planted note is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Movie.mkv")); err != nil {
		t.Errorf("other files are left alone: %v", err)
	}
}

// With the real par2 tool, which renames files to the names in the PAR2 data
// by itself during a repair.
func TestRepairRefusesReservedNamesRealBinary(t *testing.T) {
	if _, err := exec.LookPath("par2"); err != nil {
		t.Skip("par2 binary not available on this machine")
	}
	dir := t.TempDir()
	movie := filepath.Join(dir, "Movie.mkv")
	planted := filepath.Join(dir, ".mediarium-client-hash")
	writeFileT(t, movie, randomBytes(t, 200000))
	writeFileT(t, planted, []byte("all\n"))
	cmd := exec.Command("par2", "create", "-q", "-q", "-r10", "-n1", "set.par2", "Movie.mkv", ".mediarium-client-hash")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("par2 create: %v %s", err, out)
	}
	if err := os.Rename(planted, filepath.Join(dir, "a8f3.bin")); err != nil {
		t.Fatal(err)
	}
	if n, err := Deobfuscate(dir); err != nil || n != 0 {
		t.Fatalf("Deobfuscate = %d, %v", n, err)
	}
	mains, err := FindMainPar2Files(dir)
	if err != nil || len(mains) != 1 {
		t.Fatalf("mains = %v, %v", mains, err)
	}
	if err := NewRepairer().Repair(mains[0]); !errors.Is(err, ErrUnsafeArchive) {
		t.Fatalf("want the release refused, got %v", err)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".mediarium-") {
			t.Errorf("%s was left in the folder", e.Name())
		}
	}
}
