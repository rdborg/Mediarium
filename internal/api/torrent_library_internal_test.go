package api

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
)

func libraryRegistry(dir string, on bool) (*torrentRegistry, *torrentJob) {
	job := &torrentJob{queueID: 7, dir: filepath.Clean(dir), cancel: func() {}}
	if on {
		job.lib = libraryState{on: true, ctx: context.Background(), moved: map[string]string{}}
	}
	return &torrentRegistry{jobs: map[int64]*torrentJob{7: job}}, job
}

func TestNoteImportedOnlyRemembersFilesOfTorrentsThatSeedFromTheLibrary(t *testing.T) {
	root := filepath.Join(t.TempDir(), "incomplete", "queue-7")
	tests := []struct {
		name string
		on   bool
		src  string
		want map[string]string
	}{
		{"a file of the torrent", true, filepath.Join(root, "Release", "movie.mkv"), map[string]string{filepath.Join(root, "Release", "movie.mkv"): "/lib/Film.mkv"}},
		{"the option was off", false, filepath.Join(root, "Release", "movie.mkv"), nil},
		{"another download's file", true, filepath.Join(filepath.Dir(root), "queue-8", "movie.mkv"), map[string]string{}},
		{"the folder itself", true, root, map[string]string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, job := libraryRegistry(root, tc.on)
			r.noteImported(tc.src, "/lib/Film.mkv")
			if !reflect.DeepEqual(job.lib.moved, tc.want) {
				t.Fatalf("moved = %v, want %v", job.lib.moved, tc.want)
			}
		})
	}
}

func TestTakeRepointClaimsTheJobOnce(t *testing.T) {
	root := filepath.Join(t.TempDir(), "queue-7")
	r, job := libraryRegistry(root, true)

	if j, _, _ := r.takeRepoint(root); j != nil {
		t.Fatal("nothing was imported and there is no torrent yet: nothing to do")
	}
	job.t = nil
	r.noteImported(filepath.Join(root, "a.mkv"), "/lib/a.mkv")
	if j, _, _ := r.takeRepoint(root); j != nil {
		t.Fatal("a job without a torrent can't be pointed anywhere")
	}
	if job.lib.started {
		t.Fatal("it must not be claimed when it can't be done")
	}
	if j, _, _ := r.takeRepoint(filepath.Join(root, "other")); j != nil {
		t.Fatal("another folder is another download")
	}
}

func TestLibraryIntactIsTrueWithoutARepoint(t *testing.T) {
	r, job := libraryRegistry(t.TempDir(), true)
	if err := r.libraryIntact(job); err != nil {
		t.Fatalf("intact = %v", err)
	}
	if got := r.uploadedBytes(job); got != 0 {
		t.Fatalf("uploaded = %d, want 0", got)
	}
}
