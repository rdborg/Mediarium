package api

import (
	"sync"

	"github.com/rdborg/mediarium/internal/parser"
)

// The download list is asked for every few seconds by every open page, and
// each row's release name is read by the parser (a dozen patterns) each time.
// A name always gives the same result, so the last results are kept. Callers
// only read the Release they get back; they must not change its slices.
const parsedReleaseMax = 4096

var parsedReleases = struct {
	sync.Mutex
	m map[string]parser.Release
}{m: map[string]parser.Release{}}

// parseRelease is parser.Parse with a bounded memory of earlier answers.
func parseRelease(name string) parser.Release {
	parsedReleases.Lock()
	rel, ok := parsedReleases.m[name]
	parsedReleases.Unlock()
	if ok {
		return rel
	}
	rel = parser.Parse(name)
	parsedReleases.Lock()
	if len(parsedReleases.m) >= parsedReleaseMax {
		clear(parsedReleases.m) // simple and bounded; the next call refills what is in use
	}
	parsedReleases.m[name] = rel
	parsedReleases.Unlock()
	return rel
}
