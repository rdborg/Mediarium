package api

import (
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/quality"
)

func TestUpgradeNote(t *testing.T) {
	p := quality.Presets()[quality.Preset1080p]
	p.Preferred = []quality.Preferred{{Term: "x265", Score: 100}}
	const web = "Movie.2024.1080p.WEB-DL.x264-GROUP"
	cases := []struct {
		name        string
		haveQuality string
		haveRelease string
		title       string
		reasons     []releaseReason
		wantNote    string // a part of the note; "" = no note
		wantScore   *int
	}{
		{"higher quality", string(quality.TierWebDL1080p), web, "Movie.2024.1080p.BluRay.x264-GROUP", nil, "ranks higher", ptr(0)},
		{"same quality, better score", string(quality.TierWebDL1080p), web, "Movie.2024.1080p.WEB-DL.x265-GROUP", nil, "(100 against 0)", ptr(0)},
		{"same quality, same score", string(quality.TierWebDL1080p), web, "Movie.2024.1080p.WEB-DL.x264-OTHER", nil, "", ptr(0)},
		{"lower quality", string(quality.TierBluray1080p), web, "Movie.2024.1080p.WEB-DL.x265-GROUP", nil, "", ptr(0)},
		{"an upgrade reason says it is not one", string(quality.TierWebDL1080p), web, "Movie.2024.1080p.BluRay.x264-GROUP", []releaseReason{{Kind: "upgrade", Text: "already at the profile cutoff"}}, "", ptr(0)},
		{"unknown file quality", "", web, "Movie.2024.1080p.BluRay.x264-GROUP", nil, "", nil},
		{"file's release not known: no score to compare", string(quality.TierWebDL1080p), "", "Movie.2024.1080p.WEB-DL.x265-GROUP", nil, "", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			note, score := upgradeNote(p, c.haveQuality, c.haveRelease, c.title, 0, c.reasons)
			if (c.wantNote == "") != (note == "") || !strings.Contains(note, c.wantNote) {
				t.Errorf("note %q, want it to contain %q", note, c.wantNote)
			}
			if (score == nil) != (c.wantScore == nil) || (score != nil && *score != *c.wantScore) {
				t.Errorf("score %v, want %v", score, c.wantScore)
			}
		})
	}
}
