package quality

import "testing"

func TestFixScoreRecognisesNumberedFixes(t *testing.T) {
	p := Profile{SkipBadReleases: true}
	cases := []struct {
		title string
		want  int
	}{
		{"Movie.2020.1080p.WEB-DL-GRP", 0},
		{"Movie.2020.PROPER.1080p.WEB-DL-GRP", fixBonus},
		{"Movie.2020.PROPER2.1080p.WEB-DL-GRP", fixBonus},
		{"Movie.2020.REPACK.1080p.WEB-DL-GRP", fixBonus},
		{"Movie.2020.REPACK2.1080p.WEB-DL-GRP", fixBonus},
		{"Movie.2020.RERIP.1080p.WEB-DL-GRP", fixBonus},
		{"Movie.2020.REPACKAGE.1080p.WEB-DL-GRP", 0},
	}
	for _, c := range cases {
		if got := p.fixScore(c.title); got != c.want {
			t.Errorf("%s: got %d, want %d", c.title, got, c.want)
		}
	}
	if got := (Profile{}).fixScore("Movie.2020.REPACK.1080p"); got != 0 {
		t.Errorf("a profile that keeps bad releases gives no bonus, got %d", got)
	}
}
