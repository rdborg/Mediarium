package torrentclient

import (
	"net/url"
	"regexp"
	"strings"
)

// trackerInBlob finds a real announce address inside a value that is not
// itself an address. Some sites put a PHP-serialized list in one magnet tr
// parameter (a:N:{s:LEN:"udp://host:port/announce";...}) instead of one
// tracker per tr.
var trackerInBlob = regexp.MustCompile(`(?i)(?:https?|udp4|udp6|udp)://[^\s"'<>]+`)

// usableTrackers returns the tiers the engine can announce to. A tracker
// whose scheme the engine does not know (wss, or a whole serialized list
// stored as the address) makes the engine panic and fails the download.
// Real addresses buried in that list are kept; anything else is left out.
func usableTrackers(tiers [][]string) [][]string {
	out := make([][]string, 0, len(tiers))
	for _, tier := range tiers {
		kept := make([]string, 0, len(tier))
		seen := map[string]struct{}{}
		for _, raw := range tier {
			for _, u := range trackerURLs(raw) {
				if _, ok := seen[u]; ok {
					continue
				}
				seen[u] = struct{}{}
				kept = append(kept, u)
			}
		}
		if len(kept) > 0 {
			out = append(out, kept)
		}
	}
	return out
}

func trackerURLs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if supportedTracker(raw) {
		return []string{raw}
	}
	var found []string
	for _, m := range trackerInBlob.FindAllString(raw, -1) {
		m = strings.TrimRight(m, ".,);")
		if supportedTracker(m) {
			found = append(found, m)
		}
	}
	return found
}

// supportedTracker reports whether the torrent engine can announce to raw.
// It accepts http, https, udp, udp4 and udp6, and nothing else.
func supportedTracker(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	switch u.Scheme {
	case "http", "https", "udp", "udp4", "udp6":
		return true
	default:
		return false
	}
}
