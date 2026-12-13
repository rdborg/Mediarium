package api

import (
	"fmt"

	"github.com/rdborg/mediarium/internal/parser"
	"github.com/rdborg/mediarium/internal/quality"
)

// upgradeNote says in plain words why a release counts as an upgrade over the
// file a title has now, for the side-by-side comparison shown before a file is
// replaced. haveQuality is the stored quality of the file and haveRelease the
// release it came from ("" when unknown). reasons are the reasons the release
// already has: when one of them is of the kind "upgrade", the release does not
// count as one and the note stays empty. haveScore is the score of the file's
// release when the profile scores anything and the release name is known.
func upgradeNote(profile quality.Profile, haveQuality, haveRelease, title string, size int64, reasons []releaseReason) (note string, haveScore *int) {
	if !tierKnown(haveQuality) {
		return "", nil
	}
	scored := len(profile.Formats) > 0 || len(profile.Preferred) > 0
	newScore := 0
	if scored {
		newScore = profile.ScoreSized(title, size)
		if haveRelease != "" {
			s := profile.Score(haveRelease)
			haveScore = &s
		}
	}
	for _, r := range reasons {
		if r.Kind == "upgrade" {
			return "", haveScore
		}
	}
	have := quality.Tier(haveQuality)
	tier := quality.Classify(parser.Parse(title))
	switch {
	case profile.TierRank(tier) > profile.TierRank(have):
		return fmt.Sprintf("It counts as an upgrade: %s ranks higher than %s in this profile.", tier, have), haveScore
	case haveScore != nil && newScore > *haveScore && profile.TierRank(tier) == profile.TierRank(have):
		return fmt.Sprintf("It counts as an upgrade: the quality is the same rank, and its custom-format score is higher (%d against %d).", newScore, *haveScore), haveScore
	}
	return "", haveScore
}
