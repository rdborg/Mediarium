package music_test

import (
	"path/filepath"
	"testing"

	"github.com/rdborg/mediarium/internal/music"
	"github.com/rdborg/mediarium/internal/organizer"
)

func TestCleanFolderName(t *testing.T) {
	clean := cleaner(organizer.SanitizeStrip)
	tests := []struct {
		name, in, want string
		bad            bool
	}{
		{"empty goes back to the name", "", "", false},
		{"spaces only", "   ", "", false},
		{"plain", "Ankor (Death Metal)", "Ankor (Death Metal)", false},
		{"trimmed", "  Ankor (USA) ", "Ankor (USA)", false},
		{"forward slash", "Ankor/USA", "", true},
		{"backslash", `Ankor\USA`, "", true},
		{"dot", ".", "", true},
		{"dot dot", "..", "", true},
		{"illegal characters are cleaned", "Ankor: USA?", "Ankor USA", false},
		{"only dots and spaces", " . ", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := music.CleanFolderName(tt.in, clean)
			if (err != nil) != tt.bad || got != tt.want {
				t.Errorf("got %q, %v; want %q (bad=%v)", got, err, tt.want, tt.bad)
			}
		})
	}
}

func TestArtistFolderNameIsUsedForAlbumPaths(t *testing.T) {
	clean := cleaner(organizer.SanitizeStrip)
	root := "music"
	first := music.Artist{ID: 1, MBID: "aaaaaaaa-1", Name: "Ankor"}
	second := music.Artist{ID: 2, MBID: "bbbbbbbb-2", Name: "Ankor", FolderName: "Ankor (Death Metal)"}
	album := music.Album{ID: 20, ArtistID: 2, MBID: "rg-20", Title: "Demo", Type: "album", ReleaseDate: "2020-01-01"}
	held := music.Album{ID: 10, ArtistID: 1, Title: "Demo", Path: filepath.Join(root, "Ankor", "Demo (2020)")}
	tests := []struct {
		name   string
		artist music.Artist
		taken  []music.Album
		want   string
	}{
		{"no override: the name", first, nil, filepath.Join(root, "Ankor", "Demo (2020)")},
		{"the override", second, nil, filepath.Join(root, "Ankor (Death Metal)", "Demo (2020)")},
		{"the override beside the other band", second, []music.Album{held}, filepath.Join(root, "Ankor (Death Metal)", "Demo (2020)")},
		{"blank override counts as none", music.Artist{ID: 2, Name: "Ankor", FolderName: "  "}, nil, filepath.Join(root, "Ankor", "Demo (2020)")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := music.UniqueAlbumPath(root, tt.artist, album, tt.taken, clean); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestArtistFolderNameIsStoredAndFound(t *testing.T) {
	r := newRepo(t)
	a, _, err := r.AddArtist(music.Artist{MBID: "mb-1", Name: "Ankor"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := r.AddArtist(music.Artist{MBID: "mb-2", Name: "Ankor", FolderName: "Ankor (Death Metal)"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.FolderName != "" || b.FolderName != "Ankor (Death Metal)" {
		t.Fatalf("folder names %q, %q", a.FolderName, b.FolderName)
	}
	tests := []struct {
		name, folder string
		want         int64
	}{
		{"exact", "Ankor (Death Metal)", b.ID},
		{"other letters", "ANKOR (death metal)", b.ID},
		{"the plain name is nobody's own folder", "Ankor", 0},
		{"empty", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := r.GetArtistByFolderName(tt.folder)
			if err != nil || ok != (tt.want != 0) || got.ID != tt.want {
				t.Errorf("got %d, %v, %v; want %d", got.ID, ok, err, tt.want)
			}
		})
	}
	if err := r.SetArtistFolderName(a.ID, "Ankor (Poland)"); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetArtist(a.ID); got.FolderName != "Ankor (Poland)" {
		t.Errorf("after set: %q", got.FolderName)
	}
	if err := r.SetArtistFolderName(a.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetArtist(a.ID); got.FolderName != "" {
		t.Errorf("after clear: %q", got.FolderName)
	}
	if err := r.SetArtistFolderName(9999, "x"); err == nil {
		t.Error("an unknown artist should fail")
	}
}
