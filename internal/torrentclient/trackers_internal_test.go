package torrentclient

import "testing"

func TestUsableTrackersKeepsAddressesTheEngineCanAnnounceTo(t *testing.T) {
	got := usableTrackers([][]string{{
		"https://tracker.example/announce",
		"udp://tracker.example:6969/announce",
		"wss://tracker.example/announce",
		"not a tracker",
	}})
	want := []string{
		"https://tracker.example/announce",
		"udp://tracker.example:6969/announce",
	}
	if len(got) != 1 || !sameStrings(got[0], want) {
		t.Fatalf("trackers = %#v, want one tier %v", got, want)
	}
}

func TestUsableTrackersUnpacksASerializedTrackerList(t *testing.T) {
	// One tr value, as some sites write it: a PHP array of announce
	// addresses, not an address. The engine panics if this is handed over
	// whole (unknown scheme).
	blob := `a:2:{s:41:"udp://tracker.example:6969/announce";a:3:{s:5:"seeds";i:2;}s:36:"https://tracker.example/announce";a:3:{s:5:"seeds";i:1;}}`
	got := usableTrackers([][]string{{blob, "wss://ignored.example/announce"}})
	want := []string{
		"udp://tracker.example:6969/announce",
		"https://tracker.example/announce",
	}
	if len(got) != 1 || !sameStrings(got[0], want) {
		t.Fatalf("trackers = %#v, want one tier %v", got, want)
	}
}

func TestUsableTrackersDropsAnEmptyTier(t *testing.T) {
	got := usableTrackers([][]string{{"wss://tracker.example/announce"}, {"udp4://tracker.example:6969/announce"}})
	if len(got) != 1 || len(got[0]) != 1 || got[0][0] != "udp4://tracker.example:6969/announce" {
		t.Fatalf("trackers = %#v", got)
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
