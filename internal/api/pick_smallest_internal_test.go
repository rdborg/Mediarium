package api

import (
	"testing"

	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/quality"
)

// "Prefer the smallest file" is the last rule of the ranking: it only settles
// releases that are equal in every other way.
func TestPreferSmallestIsTheLastRule(t *testing.T) {
	torrent, usenet := indexers.ProtocolTorrent, indexers.ProtocolUsenet
	mk := func(title string, prio int, proto indexers.Protocol, seeders int, size int64) indexers.Result {
		r := indexers.Result{Title: title, Priority: prio, Protocol: proto, SizeBytes: size, DownloadURL: "http://x/" + title}
		if proto == indexers.ProtocolTorrent {
			r.Seeders, r.SeedersKnown = seeders, true
		}
		return r
	}
	tests := []struct {
		name     string
		prefer   bool
		results  []indexers.Result
		wantName string
	}{
		{"off: the first of equal releases stays", false, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 25, usenet, 0, 8<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, usenet, 0, 4<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-A"},
		{"on: the smaller of equal releases wins", true, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 25, usenet, 0, 8<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, usenet, 0, 4<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-C", 25, usenet, 0, 6<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-B"},
		{"on: a better quality still wins over a smaller file", true, []indexers.Result{
			mk("Movie.2020.1080p.BluRay.x264-A", 25, usenet, 0, 12<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, usenet, 0, 3<<30),
		}, "Movie.2020.1080p.BluRay.x264-A"},
		{"on: the indexer priority still wins over a smaller file", true, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 10, usenet, 0, 8<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 40, usenet, 0, 2<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-A"},
		{"on: more seeders still win over a smaller file", true, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 25, torrent, 50, 8<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, torrent, 5, 2<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-A"},
		{"on: equal seeders, the smaller file wins", true, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 25, torrent, 20, 8<<30),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, torrent, 20, 2<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-B"},
		{"on: a release with no size is never taken over one with a size", true, []indexers.Result{
			mk("Movie.2020.1080p.WEB-DL.x264-A", 25, usenet, 0, 0),
			mk("Movie.2020.1080p.WEB-DL.x264-B", 25, usenet, 0, 5<<30),
		}, "Movie.2020.1080p.WEB-DL.x264-B"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			profile := quality.Presets()[quality.Preset1080p]
			profile.PreferSmallest = tc.prefer
			// Every order they can be found in gives the same answer.
			for shift := range tc.results {
				rs := append(append([]indexers.Result{}, tc.results[shift:]...), tc.results[:shift]...)
				got := pickBestFor(rs, profile, 0)
				if got == nil || got.Title != tc.wantName {
					t.Fatalf("shift %d: picked %v, want %s", shift, got, tc.wantName)
				}
				if !tc.prefer {
					break // off: the first one found stays, so the order matters
				}
			}
		})
	}
}

func TestRankStepNamesPreferSmallest(t *testing.T) {
	p := quality.Presets()[quality.Preset1080p]
	big := &indexers.Result{Title: "Movie.2024.1080p.WEB-DL.x264-A", SizeBytes: 8 << 30}
	small := &indexers.Result{Title: "Movie.2024.1080p.WEB-DL.x264-B", SizeBytes: 4 << 30}
	if step, _, _ := rankStepOf(p, small, big); step != stepFirst {
		t.Errorf("switch off: step %v, want stepFirst", step)
	}
	p.PreferSmallest = true
	if step, _, _ := rankStepOf(p, small, big); step != stepSmaller {
		t.Errorf("switch on, smaller file first: step %v, want stepSmaller", step)
	}
	if step, _, _ := rankStepOf(p, big, small); step != stepFirst {
		t.Errorf("switch on, bigger file first: step %v, want stepFirst", step)
	}
}
