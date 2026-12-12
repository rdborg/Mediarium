package bencsafe_test

import (
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/bencsafe"
)

// FuzzPrefix feeds the checker arbitrary bytes, the way an indexer, an upload
// or a peer would. It must never panic or hang, and when it says a value is
// well formed the length it reports has to lie inside the input.
func FuzzPrefix(f *testing.F) {
	for _, seed := range []string{
		"", "i0e", "i-0e", "i42e", "4:spam", "0:", "le", "de", "l4:spami42ee",
		"d3:cow3:moo4:spam4:eggse", "d4:infod6:lengthi1e4:name1:aee",
		"d8:announce3:url4:infod6:lengthi5e4:name1:a12:piece lengthi16384e6:pieces20:aaaaaaaaaaaaaaaaaaaaee",
		"99999999999999999999:x", "i99999999999999999999999e", "-1:x", "d1:ae", "d i1e e",
		strings.Repeat("l", 300) + strings.Repeat("e", 300),
		strings.Repeat("d1:a", 300),
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		n, err := bencsafe.Prefix(data)
		if err == nil && (n <= 0 || n > len(data)) {
			t.Fatalf("Prefix reported %d bytes for an input of %d", n, len(data))
		}
		if (bencsafe.Check(data) == nil) != (err == nil) {
			t.Fatal("Check and Prefix disagree")
		}
		_ = bencsafe.LooksLikeNestingBomb(data)
	})
}
