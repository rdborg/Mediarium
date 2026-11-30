package api

import (
	"encoding/json"
	"strings"
	"testing"
)

// Apps such as Arrmatey refuse a Radarr file without qualityCutoffNotMet and a
// Lidarr artist or album without ratings (#215).
func TestArrFieldsApplicationsRequire(t *testing.T) {
	for name, v := range map[string]any{"moviefile": arrMovieFile{}, "artist": arrArtist{}, "album": arrAlbum{}} {
		b, _ := json.Marshal(v)
		want := "qualityCutoffNotMet"
		if name != "moviefile" {
			want = `"ratings"`
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s has no %s: %s", name, want, b)
		}
	}
}
