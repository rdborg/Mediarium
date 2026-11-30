package api

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/rdborg/mediarium/internal/blocklist"
	"github.com/rdborg/mediarium/internal/library"
)

// errAlreadyGrabbed is what an automatic grab is refused with when what it
// is for is already being downloaded by another grab. Automation runs (the
// hunt, RSS sync, the retry after a bad release, the search after adding a
// title) can overlap; without this check two of them could both see an
// episode as missing and grab it twice, or grab a season pack and then its
// single episodes as well.
var errAlreadyGrabbed = errors.New("already being downloaded")

// errBlocklisted is what an automatic grab is refused with when the release
// went on the blocklist after the search that found it.
var errBlocklisted = errors.New("on the blocklist")

// releaseBlocklisted looks the release up in the blocklist as it is right
// now, for the title sc it is meant for. An automation run builds its view of the blocklist when it starts; a
// download that fails while the run is still going puts its release there
// afterwards, and the run must not grab it again. Call with grabMu held.
func (s *Server) releaseBlocklisted(releaseTitle, releaseID string, sc blocklist.Scope) bool {
	if releaseID == "" {
		return s.releaseBlocklistedAny(releaseTitle, nil, sc)
	}
	return s.releaseBlocklistedAny(releaseTitle, []string{releaseID}, sc)
}

// releaseBlocklistedAny is releaseBlocklisted for an upload known by several
// ids (see blocklist.ReleaseIDs).
func (s *Server) releaseBlocklistedAny(releaseTitle string, releaseIDs []string, sc blocklist.Scope) bool {
	keys, err := s.Blocklist.Keys()
	return err == nil && blocklist.BlockedAny(keys, releaseTitle, releaseIDs, sc)
}

// errNZBLinkHeld is what a grab that is not a person's own pick is refused
// with while the release is held back (see nzb_link_hold.go). It counts as
// blocklisted for the callers that only check for that.
var errNZBLinkHeld = fmt.Errorf("held back for a few hours because its indexer sent a web page instead of the NZB file: %w", errBlocklisted)

// errGrabLimit is what an automatic grab is refused with when the indexer that
// has the release has used up its daily grab limit. It counts as blocklisted
// for the callers that only check for that: the release is left, not failed.
var errGrabLimit = fmt.Errorf("its indexer has reached its daily grab limit or is only used by hand: %w", errBlocklisted)

// indexerGrabLimitReached says whether the indexer that gave the release at
// downloadURL (a search in the last day found it) has no automatic grabs left
// today.
func (s *Server) indexerGrabLimitReached(downloadURL string) bool {
	tr := s.IndexerRepo.Tracker()
	id, ok := tr.SourceOf(downloadURL)
	if !ok {
		return false
	}
	inst, err := s.IndexerRepo.Get(id)
	return err == nil && (inst.ManualOnly || inst.GrabQuota().Reached)
}

// grabRefused says why a grab of this kind may not take the release now:
// it is on the blocklist, or held back after its link sent no NZB. A release
// a person picked is never refused here. Call with grabMu held.
func (s *Server) grabRefused(kind grabKind, releaseTitle, downloadURL string, sizeBytes int64, sc blocklist.Scope) error {
	if !kind.refusesDuplicates() {
		return nil
	}
	if s.releaseBlocklistedAny(releaseTitle, s.downloadReleaseIDs(downloadURL, sizeBytes), sc) {
		return errBlocklisted
	}
	if s.nzbLinkHeld(downloadURL, releaseTitle) {
		return errNZBLinkHeld
	}
	if s.indexerGrabLimitReached(downloadURL) {
		return errGrabLimit
	}
	return nil
}

// The scheduled loops (the hunt and the RSS sync) may not add more than this
// many downloads to the download line in any hour. A person grabbing by hand,
// adding a title or pressing "search now" is never held back, and does not
// count. How many run at once is the job of the line itself (dispatch.go):
// what the automatic searches add waits its turn. Without the hourly limit, an
// app that has just been given a big library, or restarted with a long wanted
// list, would fill the line with hundreds of downloads in its first minutes.
const (
	maxAutoDownloadsPerHr = 10
	// maxAutoInLine is how many downloads the automatic searches may have in the
	// line at once, waiting or running. It keeps the line from growing faster
	// than it empties on a slow disk.
	maxAutoInLine = 10
)

// autoGrabRoom reports whether a scheduled loop may add another download to
// the line now. It counts from the database, so a restart does not reset it.
func (s *Server) autoGrabRoom() bool {
	open, err := s.QueueRepo.CountAutomaticOpen()
	if err != nil || open >= maxAutoInLine {
		return false
	}
	recent, err := s.QueueRepo.CountAutomaticAddedSince(time.Now().Add(-time.Hour))
	return err == nil && recent < maxAutoDownloadsPerHr
}

// holdBack says (once per run) that a scheduled loop stopped because it has
// added as many downloads as it may for now.
func holdBack(job string) {
	log.Printf("automation: %s: holding back new downloads for now (at most %d an hour, and %d in the line at once)", job, maxAutoDownloadsPerHr, maxAutoInLine)
}

// background runs fn as tracked background work (a download pipeline or an
// automatic retry), so tests can wait for all of it to finish.
//
// A crash in the work is logged and ends that work only: these run in their
// own goroutines, where a panic nobody catches would stop the whole app.
func (s *Server) background(fn func()) {
	s.bg.Go(func() {
		defer logTaskPanic("a background task")
		fn()
	})
}

// logTaskPanic is deferred at the top of a goroutine to keep a panic in it
// from ending the program: it writes the panic and where it came from to the
// log and lets the goroutine finish.
func logTaskPanic(what string) {
	if p := recover(); p != nil {
		slog.Error("a task crashed and was stopped", "task", what, "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
	}
}

// claimMovie reports whether an automatic grab for movieID may go ahead:
// not while another download for it is still running. Call with grabMu held.
func (s *Server) claimMovie(movieID int64) error {
	busy, err := s.QueueRepo.HasActiveForMovie(movieID)
	if err != nil {
		return err
	}
	if busy {
		return errAlreadyGrabbed
	}
	return nil
}

// claimEpisodes marks the episodes a TV grab will deliver as downloading,
// before the grab's pipeline starts, so every automation run that looks
// after this sees them as taken. For an automatic grab it first refuses
// when any of them is already being downloaded. Call with grabMu held.
func (s *Server) claimEpisodes(targets []library.Episode, auto bool) error {
	if auto {
		for _, ep := range targets {
			if ep.Status == library.StatusDownloading {
				return errAlreadyGrabbed
			}
		}
	}
	for _, ep := range targets {
		if err := s.MovieRepo.SetEpisodeStatus(ep.ID, library.StatusDownloading, "", ""); err != nil {
			return fmt.Errorf("mark episode S%02dE%02d as downloading: %w", ep.Season, ep.Episode, err)
		}
	}
	return nil
}
