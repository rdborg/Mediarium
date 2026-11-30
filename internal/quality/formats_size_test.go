package quality

import (
	"testing"

	"github.com/rdborg/mediarium/internal/parser"
)

// A format with only a size condition scores a release by its size, in GB, and
// matches nothing while the size is not known (#222).
func TestSizeConditionsScoreByTheReleaseSize(t *testing.T) {
	small := &CustomFormat{ID: 1, Name: "Under 3 GB", Specs: []FormatSpec{{Name: "Size", Kind: SpecSize, Required: true, Max: 3}}}
	mid := &CustomFormat{ID: 2, Name: "3 to 5 GB", Specs: []FormatSpec{{Name: "Size", Kind: SpecSize, Required: true, Min: 3, Max: 5}}}
	p := Profile{Name: "p", Formats: []ScoredFormat{{Format: small, Score: 20}, {Format: mid, Score: 10}}}
	const title = "Movie.2024.1080p.WEB-DL.x265-GRP"
	const gb = int64(1) << 30
	for _, tc := range []struct {
		size int64
		want int
	}{
		{0, 0}, // not known
		{gb * 14 / 10, 20},
		{gb * 4, 10},
		{gb * 50, 0},
	} {
		if got, _ := p.FormatScoreSized(title, tc.size); got != tc.want {
			t.Errorf("size %d: score %d, want %d", tc.size, got, tc.want)
		}
		if got := p.ScoreSized(title, tc.size); got != tc.want {
			t.Errorf("size %d: ScoreSized %d, want %d", tc.size, got, tc.want)
		}
		if got, hits := p.FormatBreakdownSized(title, tc.size); got != tc.want || (tc.want > 0) != (len(hits) > 0) {
			t.Errorf("size %d: breakdown %d %v, want %d", tc.size, got, hits, tc.want)
		}
	}
	// The minimum score counts the size too.
	strict := p
	strict.MinFormatScore = 15
	if ok, _ := strict.TitleAllowedRelSized(title, parser.Parse(title), gb*14/10); !ok {
		t.Error("a small release reaching the minimum score was refused")
	}
	if ok, _ := strict.TitleAllowedRelSized(title, parser.Parse(title), gb*50); ok {
		t.Error("a big release below the minimum score was allowed")
	}
}
