package api

import (
	"testing"

	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/quality"
)

// The order of a pick is: language, quality (the profile's own order), then
// either the built-in quality and the score (the default) or the score and
// the built-in quality (ScoreBeforeSubQuality). Equal everything else is left
// to preferOver.
func TestPickScoreBeforeSubQuality(t *testing.T) {
	const (
		blu264  = "Movie.2024.1080p.BluRay.x264-GROUP"
		web265  = "Movie.2024.1080p.WEB-DL.x265-GROUP"
		web265b = "Movie.2024.1080p.WEB-DL.x265-OTHER"
		web720  = "Movie.2024.720p.WEB-DL.x265-GROUP"
	)
	base := quality.Presets()[quality.Preset1080p]
	base.Preferred = []quality.Preferred{{Term: "x265", Score: 100}}
	withFlag := base
	withFlag.ScoreBeforeSubQuality = true

	grouped, err := quality.Validate(quality.Profile{Name: "grouped", Cutoff: quality.TierBluray1080p, UpgradeAllowed: true, SkipBadReleases: true,
		Preferred: base.Preferred,
		QualityOrder: []quality.QualityItem{{Name: "1080p", Tiers: []quality.Tier{quality.TierBluray1080p, quality.TierWebDL1080p}},
			{Tiers: []quality.Tier{quality.TierWebDL720p}}}})
	if err != nil {
		t.Fatal(err)
	}
	groupedFlag := grouped
	groupedFlag.ScoreBeforeSubQuality = true

	cases := []struct {
		name    string
		profile quality.Profile
		titles  []string
		want    string
	}{
		{"off: built-in quality first, BluRay wins on a lower score", grouped, []string{web265, blu264}, blu264},
		{"on: score first, higher scored WEB-DL wins inside the group", groupedFlag, []string{blu264, web265}, web265},
		{"on: equal scores fall back to the built-in quality", groupedFlag, []string{web265b, web265, "Movie.2024.1080p.BluRay.x265-GROUP"}, "Movie.2024.1080p.BluRay.x265-GROUP"},
		{"on: a better quality item still wins over a higher score", groupedFlag, []string{web720, blu264}, blu264},
		{"on with the built-in order: the ladder is one group per tier, nothing changes across tiers", withFlag, []string{web265, blu264}, blu264},
		{"on: no scores at all behaves like off", func() quality.Profile { p := groupedFlag; p.Preferred = nil; return p }(), []string{web265, blu264}, blu264},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := pickFrom(c.profile, c.titles...); got != c.want {
				t.Errorf("picked %q, want %q", got, c.want)
			}
		})
	}
}

func TestRankStepNamesScoreBeforeSubQuality(t *testing.T) {
	p := quality.Presets()[quality.Preset1080p]
	p.Preferred = []quality.Preferred{{Term: "x265", Score: 100}}
	hi := &indexers.Result{Title: "Movie.2024.1080p.BluRay.x264-GROUP"}
	lo := &indexers.Result{Title: "Movie.2024.1080p.BluRay.x265-GROUP"}
	if step, _, _ := rankStepOf(p, lo, hi); step != stepScore {
		t.Errorf("same quality, higher score: step %v, want stepScore", step)
	}
}
