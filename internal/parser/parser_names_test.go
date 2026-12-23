package parser_test

import (
	"reflect"
	"testing"

	"github.com/rdborg/mediarium/internal/parser"
)

// TestParseNameShapes pins names that look like something else: bit depth,
// years inside a title, several titles in one name, packs of seasons and
// episodes, runs of dots or spaces, and a website's name in front.
// The title, year, season, season range and episodes are always compared; the
// other fields only when a case names them.
func TestParseNameShapes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want parser.Release
	}{
		// 10bit is a bit depth, never episode 10 and never part of the title.
		{"10bit after the episode", "Show.Name.S01E05.1080p.10bit.x265-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 5, Episodes: []int{5}, Resolution: "1080p", Codec: "x265", Group: "GRP"}},
		{"10bit before the resolution", "Show.Name.10bit.1080p.BluRay.x265-GRP", parser.Release{Title: "Show Name", Resolution: "1080p", Source: "BluRay", Codec: "x265", Group: "GRP"}},
		{"10bit in a movie name", "Movie.Name.2020.1080p.BluRay.10bit.HEVC-GRP", parser.Release{Title: "Movie Name", Year: 2020, Resolution: "1080p", Codec: "x265", Group: "GRP"}},
		{"10bit in a season pack", "Show.Name.S01.1080p.10bit.BluRay.x265-GRP", parser.Release{Title: "Show Name", Season: 1, Resolution: "1080p", Source: "BluRay", Codec: "x265", Group: "GRP"}},
		{"10-bit with a dash", "Show Name 10-bit 1080p BluRay x265-GRP", parser.Release{Title: "Show Name", Resolution: "1080p", Source: "BluRay", Codec: "x265", Group: "GRP"}},
		{"Hi10P", "Show.Name.S02E03.Hi10P.1080p.BluRay.x264-GRP", parser.Release{Title: "Show Name", Season: 2, Episode: 3, Episodes: []int{3}, Resolution: "1080p", Source: "BluRay"}},

		// A year inside the title: the year before the quality tags is the release year.
		{"year in the title and a release year", "Blade.Runner.2049.2017.1080p.BluRay.x264-GRP", parser.Release{Title: "Blade Runner 2049", Year: 2017, Resolution: "1080p", Source: "BluRay", Codec: "x264", Group: "GRP"}},
		{"title that is a year", "1917.2019.1080p.BluRay.x264-GRP", parser.Release{Title: "1917", Year: 2019, Resolution: "1080p", Source: "BluRay"}},
		{"year-like word and a release year", "Wonder.Woman.1984.2020.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Wonder Woman 1984", Year: 2020, Resolution: "1080p", Source: "WEB-DL"}},
		{"year-like title with a year in brackets", "Wonder Woman 1984 (2020)", parser.Release{Title: "Wonder Woman 1984", Year: 2020}},
		{"title and year are both years", "2012.2009.1080p.BluRay.x264-GRP", parser.Release{Title: "2012", Year: 2009, Resolution: "1080p", Source: "BluRay"}},
		{"spaces and brackets", "Blade Runner 2049 (2017) 1080p BluRay", parser.Release{Title: "Blade Runner 2049", Year: 2017, Resolution: "1080p", Source: "BluRay"}},

		// More than one title in a name: the year and the tags still read right.
		{"AKA in dots", "Title.A.AKA.Title.B.2020.1080p.BluRay.x264-GRP", parser.Release{Title: "Title A AKA Title B", Year: 2020, Resolution: "1080p", Source: "BluRay", Codec: "x264", Group: "GRP"}},
		{"aka twice, lower case", "Title.A.aka.Title.B.aka.Title.C.2020.1080p.BluRay.x264-GRP", parser.Release{Title: "Title A aka Title B aka Title C", Year: 2020, Resolution: "1080p"}},
		{"AKA in a TV name", "Title.A.AKA.Title.B.S01E02.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Title A AKA Title B", Season: 1, Episode: 2, Episodes: []int{2}, Resolution: "1080p"}},
		{"titles split by slashes", "Title A / Title B / Title C (2020) BDRip 1080p", parser.Release{Title: "Title A / Title B / Title C", Year: 2020, Resolution: "1080p"}},

		// Packs of seasons and episodes
		{"S01-S03", "Show.Name.S01-S03.1080p.BluRay.x264-GRP", parser.Release{Title: "Show Name", Season: 1, SeasonTo: 3, Resolution: "1080p", Source: "BluRay"}},
		{"S01-03", "Show.Name.S01-03.1080p.BluRay.x264-GRP", parser.Release{Title: "Show Name", Season: 1, SeasonTo: 3, Resolution: "1080p"}},
		{"S01.S02", "Show.Name.S01.S02.1080p.BluRay.x264-GRP", parser.Release{Title: "Show Name", Season: 1, SeasonTo: 2, Resolution: "1080p"}},
		{"S01.S02.S03", "Show.Name.S01.S02.S03.1080p.BluRay.x264-GRP", parser.Release{Title: "Show Name", Season: 1, SeasonTo: 3, Resolution: "1080p", Source: "BluRay", Group: "GRP"}},
		{"Seasons 1-3", "Show.Name.Seasons.1-3.Complete.1080p", parser.Release{Title: "Show Name", Season: 1, SeasonTo: 3, Resolution: "1080p"}},
		{"S01E01-E03", "Show.Name.S01E01-E03.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 1, Episodes: []int{1, 2, 3}, Resolution: "1080p"}},
		{"S01E01-03", "Show.Name.S01E01-03.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 1, Episodes: []int{1, 2, 3}}},
		{"one season has no end", "Show.Name.S02.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Show Name", Season: 2, SeasonTo: 0}},

		// Runs of dots and spaces
		{"repeated dots in a TV name", "Show..Name...S01E02..1080p..WEB-DL.x264-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 2, Episodes: []int{2}, Resolution: "1080p", Source: "WEB-DL", Codec: "x264", Group: "GRP"}},
		{"repeated spaces", "Show   Name   S01E02   1080p   WEB-DL   x264-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 2, Episodes: []int{2}, Resolution: "1080p", Source: "WEB-DL", Codec: "x264", Group: "GRP"}},
		{"space before a dot", "Show.Name  .S01E02.1080p", parser.Release{Title: "Show Name", Season: 1, Episode: 2, Episodes: []int{2}}},
		{"repeated dots in a movie name", "Movie..Name...2020...1080p...BluRay.x264-GRP", parser.Release{Title: "Movie Name", Year: 2020, Resolution: "1080p", Source: "BluRay", Codec: "x264", Group: "GRP"}},

		// A website's name in front
		{"www prefix on a TV name", "www.site.com - Show.Name.S01E02.1080p.WEB-DL.x264-GRP", parser.Release{Title: "Show Name", Season: 1, Episode: 2, Episodes: []int{2}, Resolution: "1080p", Source: "WEB-DL", Group: "GRP"}},
		{"www prefix with many spaces", "www.Torrenting.com   -   Movie Name 2020 1080p BluRay x264-GRP", parser.Release{Title: "Movie Name", Year: 2020, Resolution: "1080p", Group: "GRP"}},
		{"www prefix on a folder name", "www.site.org - Movie Name (2020) 1080p", parser.Release{Title: "Movie Name", Year: 2020, Resolution: "1080p"}},
		{"www prefix in brackets", "[www.site.org] Movie.Name.2020.1080p.BluRay.x264-GRP", parser.Release{Title: "Movie Name", Year: 2020, Resolution: "1080p"}},
		{"a lone site name is kept, there is no title behind it", "www.site.com - ", parser.Release{Title: "www site com"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parser.Parse(tc.in)
			w := tc.want
			if got.Title != w.Title || got.Year != w.Year || got.Season != w.Season || got.SeasonTo != w.SeasonTo || got.Episode != w.Episode || !sameEpisodes(got.Episodes, w.Episodes) {
				t.Errorf("Parse(%q)\n got Title=%q Year=%d Season=%d-%d Episode=%d Episodes=%v\nwant Title=%q Year=%d Season=%d-%d Episode=%d Episodes=%v",
					tc.in, got.Title, got.Year, got.Season, got.SeasonTo, got.Episode, got.Episodes, w.Title, w.Year, w.Season, w.SeasonTo, w.Episode, w.Episodes)
			}
			for _, f := range []struct{ name, got, want string }{
				{"Resolution", got.Resolution, w.Resolution}, {"Source", got.Source, w.Source},
				{"Codec", got.Codec, w.Codec}, {"Group", got.Group, w.Group},
			} {
				if f.want != "" && f.got != f.want {
					t.Errorf("Parse(%q) %s = %q, want %q", tc.in, f.name, f.got, f.want)
				}
			}
		})
	}
}

func sameEpisodes(a, b []int) bool {
	return len(a) == 0 && len(b) == 0 || reflect.DeepEqual(a, b)
}
