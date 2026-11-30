package indexers_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rdborg/mediarium/internal/indexers"
)

// An indexer with a grab limit counts the releases grabbed from it today, is
// left out of automatic searches once the limit is reached (a search a person
// starts still asks it), and starts again after midnight (UTC).
func TestGrabLimitLeavesTheIndexerOutOfAutomaticSearches(t *testing.T) {
	clock := newClock()
	tr, list, _ := trackerWithIndexers(t, clock, "Limited")
	id := list[0].ID
	restore := indexers.SetSearchGaps(0, 0)
	defer restore()
	srv, hits := limitServer(t, http.StatusOK, `<?xml version="1.0"?><rss version="2.0"><channel></channel></rss>`)
	inst := list[0]
	inst.BaseURL, inst.GrabsPerDay = srv.URL, 2

	tr.RecordSearch(id, []indexers.Result{{DownloadURL: "http://x/1.nzb"}, {DownloadURL: "http://x/2.nzb"}, {DownloadURL: "http://x/3.nzb"}}, nil)
	if q := inst.GrabQuota(); q.Used != 0 || q.Reached || q.Limit != 2 {
		t.Fatalf("nothing grabbed yet: %+v", q)
	}
	tr.NoteGrab("http://x/1.nzb", 10)
	if q := inst.GrabQuota(); q.Used != 1 || q.Reached {
		t.Fatalf("one of two: %+v", q)
	}
	tr.NoteGrab("http://x/2.nzb", 10)
	q := inst.GrabQuota()
	if q.Used != 2 || !q.Reached {
		t.Fatalf("two of two: %+v", q)
	}
	if got, want := q.Message(nil), "Grab limit of 2 reached. It is used again after midnight (UTC)."; got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}

	// Automatic searches skip it without asking.
	hits.Store(0)
	out := indexers.SearchAll(context.Background(), []indexers.Instance{inst}, "anything", nil)
	if len(out) != 1 || !out[0].Skipped || !strings.Contains(out[0].LimitNote, "Grab limit of 2") || hits.Load() != 0 {
		t.Fatalf("an automatic search should leave it alone: %+v (asked %d times)", out, hits.Load())
	}
	// A search a person started still asks.
	out = indexers.SearchAll(indexers.AsManual(context.Background()), []indexers.Instance{inst}, "anything", nil)
	if len(out) != 1 || out[0].Skipped || hits.Load() == 0 {
		t.Fatalf("a manual search should ask it: %+v (asked %d times)", out, hits.Load())
	}

	// An indexer set to be used by hand only is left out of automatic searches
	// the same way, and still asked by a person's own search.
	byHand := inst
	byHand.GrabsPerDay, byHand.ManualOnly = 0, true
	hits.Store(0)
	out = indexers.SearchAll(context.Background(), []indexers.Instance{byHand}, "anything", nil)
	if len(out) != 1 || !out[0].Skipped || out[0].LimitNote != indexers.ManualOnlyNote || hits.Load() != 0 {
		t.Fatalf("a hand-only indexer should be left alone by an automatic search: %+v (asked %d times)", out, hits.Load())
	}
	out = indexers.SearchAll(indexers.AsManual(context.Background()), []indexers.Instance{byHand}, "anything", nil)
	if len(out) != 1 || out[0].Skipped || hits.Load() == 0 {
		t.Fatalf("a manual search should ask a hand-only indexer: %+v", out)
	}

	// Without a limit nothing is held back, and a new day starts again.
	none := inst
	none.GrabsPerDay = 0
	if q := none.GrabQuota(); q.Reached || q.Limit != 0 {
		t.Fatalf("no limit: %+v", q)
	}
	clock.advance(12*time.Hour + time.Minute)
	if q := inst.GrabQuota(); q.Used != 0 || q.Reached {
		t.Fatalf("after midnight: %+v", q)
	}
	if indexers.ClampGrabsPerDay(-4) != 0 || indexers.ClampGrabsPerDay(1<<30) != 100000 {
		t.Error("the limit is clamped to 0 .. 100000")
	}
}
