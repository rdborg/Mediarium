package api

import (
	"context"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rdborg/mediarium/internal/blocklist"
	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/music"
	"github.com/rdborg/mediarium/internal/settings"
)

// Soulseek in automatic music searches (#264, thepixlpirate), off until it is
// switched on. An automatic search has nobody to look at the result, so it is
// stricter than Choose a release: only a folder that is clearly this album and
// holds all of it is taken. When a user cannot send the files, the release goes
// on the blocklist for that user and the search runs again, as for any other
// bad release; after soulseekUserTries users it moves on to the other sources.

const (
	// soulseekUserTries is how many Soulseek users may fail for one album in a
	// day before automatic searches leave Soulseek out for it.
	soulseekUserTries = 3
	// maxMusicSearchesWithSoulseek is maxMusicSearchesPerHunt while Soulseek is
	// asked too: a Soulseek search takes up to a minute, and the network blocks
	// people who search too much.
	maxMusicSearchesWithSoulseek = 10

	minSoulseekQueueMinutes = 10
	maxSoulseekQueueMinutes = 2880
)

// soulseekAutoOn reports whether automatic music searches ask Soulseek.
func (s *Server) soulseekAutoOn() bool {
	if v, _ := s.Settings.Get(settings.KeySoulseekAuto); v != "1" {
		return false
	}
	return s.musicEnabled() && s.soulseekConfig().on()
}

// canSearchMusic reports whether an automatic music search has anything to ask.
func (s *Server) canSearchMusic(instances []indexers.Instance) bool {
	return len(instances) > 0 || s.soulseekAutoOn()
}

// parseMusicSourceOrder reads the order the sources are tried in. "" means no
// order: the best quality wins, whatever the source. Anything that does not name
// each source once is refused.
func parseMusicSourceOrder(v string) ([]indexers.Protocol, bool) {
	if v = strings.TrimSpace(v); v == "" {
		return nil, true
	}
	var out []indexers.Protocol
	for _, part := range strings.Split(v, ",") {
		p := indexers.Protocol(strings.TrimSpace(part))
		switch p {
		case indexers.ProtocolSoulseek, indexers.ProtocolUsenet, indexers.ProtocolTorrent:
		default:
			return nil, false
		}
		if slices.Contains(out, p) {
			return nil, false
		}
		out = append(out, p)
	}
	return out, len(out) == 3
}

// soulseekQueueWait is how long a download may wait in a Soulseek user's queue.
func (s *Server) soulseekQueueWait() time.Duration {
	v, _ := s.Settings.Get(settings.KeySoulseekQueueMinutes)
	if n, err := strconv.Atoi(v); err == nil && n >= minSoulseekQueueMinutes && n <= maxSoulseekQueueMinutes {
		return time.Duration(n) * time.Minute
	}
	return soulseekQueuedFor
}

// waitText writes a wait the way a person says it: "6 hours", "30 minutes".
func waitText(d time.Duration) string {
	if d >= time.Hour && d%time.Hour == 0 {
		return plural(int(d/time.Hour), "hour")
	}
	return plural(int(d/time.Minute), "minute")
}

// soulseekReleaseIDs are the ids a Soulseek release is on the blocklist under:
// its user. Two users often share the same folder, with the same name and size,
// and one of them failing says nothing about the other.
func soulseekReleaseIDs(downloadURL string) ([]string, bool) {
	if !strings.HasPrefix(downloadURL, soulseekURLPrefix) {
		return nil, false
	}
	g, err := decodeSoulseek(downloadURL)
	if err != nil {
		return nil, true
	}
	return []string{soulseekURLPrefix + strings.ToLower(g.User)}, true
}

// soulseekOffer is one user's folder as an automatic search judges it.
type soulseekOffer struct {
	res         indexers.Result
	files, want int
}

// refusal says why automation leaves the folder alone, "" when it may be taken.
func (o soulseekOffer) refusal() string {
	switch {
	case o.want == 0:
		return "from Soulseek (the album's track list isn't known yet)"
	case o.files < o.want:
		return "without all the tracks"
	case o.files > 2*o.want+2:
		return "with much more than this album in the folder"
	}
	return ""
}

// soulseekFailedUsers counts the Soulseek users that failed for the album in the
// last retry window.
func (s *Server) soulseekFailedUsers(albumID int64) int {
	entries, err := s.Blocklist.List()
	if err != nil {
		return 0
	}
	since := time.Now().Add(-retryWindow)
	n := 0
	for _, e := range entries {
		if e.AlbumID == albumID && e.Protocol == string(indexers.ProtocolSoulseek) && e.CreatedAt.After(since) {
			n++
		}
	}
	return n
}

// pickSoulseek asks Soulseek for an album and picks the best folder automation
// may take.
func (s *Server) pickSoulseek(ctx context.Context, artist music.Artist, album music.Album, profile music.Profile, current music.Tier, blocked map[string]bool) (*indexers.Result, searchVerdict) {
	if _, err := s.ensureTracks(ctx, album); err != nil {
		slog.Info("soulseek: get the album's track list first", "album", album.Title, "err", err)
	}
	run := s.soulseekAlbumRun(ctx, artist, album, profile)
	var (
		results []indexers.Result
		refused searchVerdict
	)
	for _, o := range run.offers {
		if why := o.refusal(); why != "" {
			refused.total++
			refused.reject(why)
			continue
		}
		results = append(results, o.res)
	}
	best, v := pickMusicRelease(results, blocked, sourcesBoth, artist, album, profile, current)
	v.merge(refused)
	if run.Line.Status == searchFailed {
		v.failedIndexers = append(v.failedIndexers, soulseekRowName)
	}
	return best, v
}

// merge adds another search's tally to this one.
func (v *searchVerdict) merge(o searchVerdict) {
	v.total += o.total
	v.acceptable += o.acceptable
	v.fallbackOnly += o.fallbackOnly
	for why, n := range o.reasons {
		if v.reasons == nil {
			v.reasons = map[string]int{}
		}
		v.reasons[why] += n
	}
	v.failedIndexers = append(v.failedIndexers, o.failedIndexers...)
}

// pickAlbumRelease searches the sources for an album and picks the release to
// take. Without Soulseek it is one search of the indexers. With it, the sources
// are tried in the chosen order and the first with a release the profile accepts
// wins; without an order the best quality of all of them does.
func (s *Server) pickAlbumRelease(ctx context.Context, artist music.Artist, album music.Album, profile music.Profile, current music.Tier, instances []indexers.Instance, blocked map[string]bool) (*indexers.Result, searchVerdict) {
	if !s.soulseekAutoOn() {
		results, v := s.searchAlbumIndexers(ctx, artist, album, instances)
		best, picked := pickMusicRelease(results, blocked, s.sourcesFor(""), artist, album, profile, current)
		picked.merge(v)
		return best, picked
	}
	useSoulseek := s.soulseekFailedUsers(album.ID) < soulseekUserTries
	saved, _ := s.Settings.Get(settings.KeyMusicSourceOrder)
	order, _ := parseMusicSourceOrder(saved)

	if len(order) == 0 {
		results, total := s.searchAlbumIndexers(ctx, artist, album, instances)
		best, v := pickMusicRelease(results, blocked, s.sourcesFor(""), artist, album, profile, current)
		total.merge(v)
		if useSoulseek {
			other, v := s.pickSoulseek(ctx, artist, album, profile, current, blocked)
			total.merge(v)
			if other != nil && (best == nil || betterMusic(*best, *other, artist, profile, current)) {
				best = other
			}
		}
		return best, total
	}

	var (
		total   searchVerdict
		results []indexers.Result
		asked   bool
	)
	for _, source := range order {
		if ctx.Err() != nil {
			break
		}
		if source == indexers.ProtocolSoulseek {
			if !useSoulseek {
				continue
			}
			best, v := s.pickSoulseek(ctx, artist, album, profile, current, blocked)
			total.merge(v)
			if best != nil {
				return best, total
			}
			continue
		}
		if !asked {
			var v searchVerdict
			results, v = s.searchAlbumIndexers(ctx, artist, album, instances)
			total.merge(v)
			asked = true
		}
		var own []indexers.Result
		for _, r := range results {
			if r.Protocol == source {
				own = append(own, r)
			}
		}
		best, v := pickMusicRelease(own, blocked, s.sourcesFor(""), artist, album, profile, current)
		total.merge(v)
		if best != nil {
			return best, total
		}
	}
	return nil, total
}

// betterMusic reports whether b has a better quality than a for the profile:
// accepted by an earlier profile of the chain, or a higher tier within one. Equal
// means no, so a release from an indexer is kept over the same from Soulseek.
func betterMusic(a, b indexers.Result, artist music.Artist, profile music.Profile, current music.Tier) bool {
	rank := func(r indexers.Result) (int, int) {
		tier := music.ParseReleaseFor(r.Title, artist.Name).Tier()
		if current == "" {
			for i, p := range profile.Chain() {
				if p.Accepts(tier) {
					return i, music.Rank(tier)
				}
			}
		}
		return 0, music.Rank(tier)
	}
	chainA, tierA := rank(a)
	chainB, tierB := rank(b)
	if chainA != chainB {
		return chainB < chainA
	}
	return tierB > tierA
}

// searchAlbumIndexers asks the indexers for an album. The verdict holds what
// was dropped before the releases are judged.
func (s *Server) searchAlbumIndexers(ctx context.Context, artist music.Artist, album music.Album, instances []indexers.Instance) ([]indexers.Result, searchVerdict) {
	var v searchVerdict
	if len(instances) == 0 {
		return nil, v
	}
	asked, _ := indexers.SplitByCategories(ctx, instances, musicCategories)
	outcomes := searchAlbumQueries(ctx, asked, albumQueries(artist, album))
	results, expired := s.freshResults(indexers.MergeResults(outcomes))
	results, thin := s.keepSeeded(ctx, results)
	v.addExpired(expired, s.retentionDays())
	v.addThin(thin)
	v.failedIndexers = failedIndexers(outcomes)
	return results, v
}

// soulseekBlocked reports whether this user's folder is on the blocklist.
func soulseekBlocked(set map[string]bool, title, downloadURL string, albumID int64) bool {
	ids, _ := soulseekReleaseIDs(downloadURL)
	return blocklist.BlockedAny(set, title, ids, blocklist.Scope{AlbumID: albumID})
}

// checkSoulseekAuto refuses an order or a wait that makes no sense, with the
// sentence the person reads.
func checkSoulseekAuto(order *string, minutes *int) string {
	if order != nil {
		if _, ok := parseMusicSourceOrder(*order); !ok {
			return "The order must name soulseek, usenet and torrent once each, or be empty."
		}
	}
	if minutes != nil && (*minutes < minSoulseekQueueMinutes || *minutes > maxSoulseekQueueMinutes) {
		return "The longest wait must be between 10 minutes and 48 hours."
	}
	return ""
}
