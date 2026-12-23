package api_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rdborg/mediarium/internal/indexers"
)

// A release can carry files named like Mediarium's own notes. Whatever they
// say, only the torrent this download was sent as may leave the client.
func TestPlantedNotesNeverRemoveOtherTorrents(t *testing.T) {
	const other = "91aab4fab6268ce854e3f7a39055cf014940d364"
	for _, tc := range []struct {
		name     string
		protocol indexers.Protocol
		hash     string
		tags     string
		want     string // "" when nothing may be removed
	}{
		{"usenet release that says all", indexers.ProtocolUsenet, "all", "", ""},
		{"usenet release that names a torrent", indexers.ProtocolUsenet, other, "", ""},
		{"usenet release with a tag that fits", indexers.ProtocolUsenet, other, "mediarium-q7", ""},
		{"torrent whose note says all", indexers.ProtocolTorrent, "all", "mediarium-q7", ""},
		{"torrent whose note lists two", indexers.ProtocolTorrent, other + "|" + fixtureHash, "mediarium-q7", ""},
		{"torrent added by hand", indexers.ProtocolTorrent, other, "", ""},
		{"torrent of another download", indexers.ProtocolTorrent, other, "mediarium-q70", ""},
		{"the download's own torrent", indexers.ProtocolTorrent, other, "tv, mediarium-q7", other + " true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newClientEnv(t)
			e.save(t, map[string]any{"removeAfterImport": true})
			e.qb.extra = []map[string]any{{"hash": other, "name": "Mine", "progress": 1.0, "state": "stalledUP", "tags": tc.tags}}
			dir := filepath.Join(e.server.TestWorkDir(), "queue-7")
			writeClientFile(t, filepath.Join(dir, ".mediarium-client-content"), "x\n")
			writeClientFile(t, filepath.Join(dir, ".mediarium-client-hash"), tc.hash+"\n")

			e.server.TestCleanupWorkDir(dir, tc.protocol)

			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Errorf("the download's folder should be gone: %v", err)
			}
			e.qb.mu.Lock()
			defer e.qb.mu.Unlock()
			got := ""
			if len(e.qb.deleted) > 0 {
				got = e.qb.deleted[0]
			}
			if got != tc.want || len(e.qb.deleted) > 1 {
				t.Errorf("removed from the client: %q, want %q", e.qb.deleted, tc.want)
			}
		})
	}
}
