package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/anacrolix/torrent"

	"github.com/rdborg/mediarium/internal/queue"
	"github.com/rdborg/mediarium/internal/settings"
	"github.com/rdborg/mediarium/internal/torrentclient"
)

// torrentSeedFromLibrary: after the import, a built-in torrent keeps seeding
// from the files in the library instead of the downloads folder. Off unless
// switched on.
func (s *Server) torrentSeedFromLibrary() bool {
	return s.settingIsOne(settings.KeyTorrentSeedLibrary)
}

// libraryState is what a torrent that may seed from the library needs to
// remember. It lives in the torrentJob and is guarded by the registry's lock.
type libraryState struct {
	on        bool              // the option was on when the torrent was added
	ctx       context.Context   // ends when the job stops
	moved     map[string]string // imported files: path in the download folder -> path in the library
	started   bool              // a re-point was started (it is done once per torrent)
	uploaded  int64             // sent by torrents this one replaced
	repointed *torrentclient.Repointed
}

// enableLibrarySeed turns seeding from the library on for job.
func (r *torrentRegistry) enableLibrarySeed(job *torrentJob, ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job.lib = libraryState{on: true, ctx: ctx, moved: map[string]string{}}
}

// noteImported remembers that the file src of a download was imported to dest,
// when src belongs to a torrent that may seed from the library.
func (r *torrentRegistry) noteImported(src, dest string) {
	src, dest = filepath.Clean(src), filepath.Clean(dest)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, job := range r.jobs {
		if job.lib.on && !job.lib.started && !job.stopped && isWithin(job.dir, src) {
			job.lib.moved[src] = dest
			return
		}
	}
}

// takeRepoint claims the one re-point of the torrent saved in dir, and hands
// back what it needs. It returns nil when there is nothing to do (the option
// was off, nothing was imported as a separate copy, or it was claimed already).
func (r *torrentRegistry) takeRepoint(dir string) (*torrentJob, *torrent.Torrent, map[string]string) {
	dir = filepath.Clean(dir)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, job := range r.jobs {
		if job.dir != dir || !job.lib.on || job.lib.started || job.stopped || job.t == nil || len(job.lib.moved) == 0 {
			continue
		}
		job.lib.started = true
		moved := job.lib.moved
		job.lib.moved = nil
		return job, job.t, moved
	}
	return nil, nil, nil
}

// uploadedBytes is everything the job's torrent has sent, also by the torrents
// it replaced.
func (r *torrentRegistry) uploadedBytes(job *torrentJob) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := job.lib.uploaded
	if job.t != nil {
		st := job.t.Stats()
		n += st.BytesWrittenData.Int64()
	}
	return n
}

// libraryIntact says whether the library files a torrent seeds from are still
// as they were. A torrent that does not seed from the library always is.
func (r *torrentRegistry) libraryIntact(job *torrentJob) error {
	r.mu.Lock()
	rep := job.lib.repointed
	r.mu.Unlock()
	if rep == nil {
		return nil
	}
	return rep.Intact()
}

// swapTorrent puts nt in place of old as the job's torrent after a re-point.
func (r *torrentRegistry) swapTorrent(job *torrentJob, old, nt *torrent.Torrent, rep *torrentclient.Repointed) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if job.stopped {
		if nt != nil {
			job.engine.tc.Remove(nt)
		}
		return
	}
	if nt == nil {
		r.stopLocked(job)
		return
	}
	st := old.Stats()
	job.lib.uploaded += st.BytesWrittenData.Int64()
	job.t = nt
	job.lib.repointed = rep
	prev := job.ctl
	ctl := torrentclient.NewControl(nt)
	ctl.SeedOnly()
	if prev != nil {
		_ = ctl.SetSkipped(prev.Skipped())
		_, up := prev.Limits()
		ctl.SetLimits(0, up)
	}
	job.ctl = ctl
	go ctl.Run(job.lib.ctx)
}

// repointAfterImport is called once a download is imported. When its torrent
// may seed from the library, it is pointed at the imported files and the extra
// copies in the downloads folder go. The check of every piece can take a while
// on a big torrent, so it runs in the background.
func (s *Server) repointAfterImport(dir string) {
	job, t, moved := s.torrents.takeRepoint(dir)
	if job == nil {
		return
	}
	go func() {
		ctx := job.lib.ctx
		nt, rep, err := job.engine.tc.Repoint(ctx, t, job.dir, moved)
		s.torrents.swapTorrent(job, t, nt, rep)
		item, ierr := s.QueueRepo.Get(job.queueID)
		note := func(msg string) {
			if ierr == nil {
				_ = s.QueueRepo.LogActivity(item.MovieID, "cleanup", msg)
			}
		}
		switch {
		case err == nil:
			slog.Info("torrent: seeding from the library", "queueId", job.queueID, "files", len(rep.Files), "removed", rep.Removed)
			if ierr == nil {
				note(fmt.Sprintf("Seeding %q from your library now: %d file(s), the extra copy in the downloads folder was removed", item.ReleaseTitle, len(rep.Files)))
			}
		case errors.Is(err, torrentclient.ErrNothingToRepoint):
			slog.Debug("torrent: nothing to seed from the library", "queueId", job.queueID)
		case errors.Is(err, torrentclient.ErrRepointChanged):
			slog.Warn("torrent: the library files do not match the torrent, seeding from the downloads folder", "queueId", job.queueID)
			note("The files in your library are not the same data as the torrent, so it keeps seeding from the downloads folder")
		default:
			slog.Warn("torrent: could not seed from the library, carrying on from the downloads folder", "queueId", job.queueID, "err", err)
		}
	}()
}

// seedingLost is called when a torrent that seeded from the library stops
// because one of its files was moved, replaced or deleted. Nothing is deleted
// from the library; what is left of the download goes.
func (s *Server) seedingLost(queueID int64, dir string, why error) {
	slog.Info("torrent: stopped seeding, a library file changed", "queueId", queueID, "reason", why.Error())
	item, err := s.QueueRepo.Get(queueID)
	if err != nil {
		return
	}
	_ = s.QueueRepo.LogActivity(item.MovieID, "cleanup", fmt.Sprintf("Stopped seeding %q: %s. Your library files were not touched", item.ReleaseTitle, why.Error()))
	if item.Status == queue.StatusCompleted {
		s.removeWorkDir(dir)
	}
}
