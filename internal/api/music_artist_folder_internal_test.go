package api

import (
	"testing"

	"github.com/rdborg/mediarium/internal/music"
)

func TestSameNameInLibrary(t *testing.T) {
	list := []music.ArtistSummary{{Artist: music.Artist{Name: "Ankor"}}, {Artist: music.Artist{Name: "Björk"}}}
	tests := []struct {
		name, in string
		want     bool
	}{
		{"same", "Ankor", true},
		{"other letters", "ankor", true},
		{"accent folded", "Bjork", true},
		{"different", "Ankora", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sameNameInLibrary(tt.in, list); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}
