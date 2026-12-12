package api

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/rdborg/mediarium/internal/parser"
)

func TestParseReleaseMatchesTheParserAndStaysBounded(t *testing.T) {
	name := "Some.Show.S02E05.1080p.WEB-DL.DDP5.1.x265-GRP"
	for i := 0; i < 2; i++ { // the second answer comes from memory
		if got, want := parseRelease(name), parser.Parse(name); !reflect.DeepEqual(got, want) {
			t.Fatalf("parseRelease = %+v, want %+v", got, want)
		}
	}
	for i := 0; i < parsedReleaseMax+10; i++ {
		parseRelease("Movie." + strconv.Itoa(i) + ".2020.1080p.BluRay.x264-GRP")
	}
	parsedReleases.Lock()
	n := len(parsedReleases.m)
	parsedReleases.Unlock()
	if n > parsedReleaseMax {
		t.Fatalf("%d names kept, want at most %d", n, parsedReleaseMax)
	}
}
