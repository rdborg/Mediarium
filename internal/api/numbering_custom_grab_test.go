package api_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// A release the show's own numbering maps ("library S01 is release S08") is
// accepted at grab time and must start downloading too: the queue reads the
// name through the same rules, not as S08 of a show that has no season 8 (#233).
func TestGrabOfAMappedReleaseStartsToDownload(t *testing.T) {
	var specs []episodeSpec
	for e := 1; e <= 8; e++ {
		specs = append(specs, episodeSpec{season: 1, episode: e, airDate: "2026-01-01"})
	}
	env := newTVAutoEnv(t, nil, specs)
	t.Cleanup(env.release)
	putJSONStatus(t, env.client, fmt.Sprintf("%s/api/series/%d/numbering/custom", env.baseURL, env.seriesID), map[string]any{
		"rules": []map[string]any{{"librarySeason": 1, "releaseSeason": 8}},
	}, http.StatusOK)

	postJSON[map[string]any](t, env.client, fmt.Sprintf("%s/api/series/%d/grab", env.baseURL, env.seriesID), map[string]any{
		"releaseTitle": "Fixture.Show.S08E06.1080p.WEB-DL.x264-GRP", "downloadUrl": "http://127.0.0.1:1/e.nzb", "season": 1, "episode": 6,
	}, http.StatusAccepted)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, it := range env.queued(t) {
			// The download address in this test is dead on purpose, so the item
			// may fail to fetch the file; it must not fail to find its episode.
			if msg, _ := it["error"].(string); msg == "Those episodes are already in your library." {
				t.Fatalf("the download could not find its episode: %v", it)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if it := env.queued(t); len(it) != 1 || it[0]["subtitle"] != "S01E06" {
		t.Fatalf("the grab should be library S01E06: %v", it)
	}
}
