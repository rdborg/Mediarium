package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/rdborg/mediarium/internal/blocklist"
	"github.com/rdborg/mediarium/internal/cleanup"
	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/music"
	"github.com/rdborg/mediarium/internal/musicbrainz"
	"github.com/rdborg/mediarium/internal/notify"
	"github.com/rdborg/mediarium/internal/organizer"
	"github.com/rdborg/mediarium/internal/origin"
	"github.com/rdborg/mediarium/internal/plainerror"
	"github.com/rdborg/mediarium/internal/quality"
	"github.com/rdborg/mediarium/internal/queue"
	"github.com/rdborg/mediarium/internal/settings"
)

// The album download pipeline: the same queue, downloaders, PAR2 repair and
// unpacking as movies and shows (prepareDownload), then the album's own
// import: find the audio files, match them to the album's tracklist, name
// and place them in <music>/<Artist>/<Album> (<Year>)/, keep the cover art,
// and mark the album downloaded.

// musicTagReader reads embedded audio tags while matching files. It only
// reads: nothing in a user's files is ever rewritten.
var musicTagReader music.TagReader = music.FileTagReader{}

// albumLabel is "Artist – Album" for messages.
func albumLabel(artist music.Artist, album music.Album) string {
	return artist.Name + " – " + album.Title
}

// grabAlbum puts a release for an album in the download line, where it starts
// when a place is free. One download per album: a grab by hand while another
// runs is refused with 409, an automatic one with errAlreadyGrabbed. An
// automatic grab of a release on the blocklist (everywhere, or for this album)
// is refused with errBlocklisted, as for movies and shows: the search that
// picked it may have started before the release was blocked. by is who asked
// for it (see grabOrigin).
func (s *Server) grabAlbum(artist music.Artist, album music.Album, releaseTitle, downloadURL string, sizeBytes int64, protocol indexers.Protocol, kind grabKind, by origin.Origin) (int64, error) {
	if protocol == indexers.ProtocolTorrent && !s.torrentReleasesOn() {
		return 0, errTorrentsDisabled
	}
	s.grabMu.Lock()
	running, err := s.albumDownloadInProgress(album.ID)
	if err != nil {
		s.grabMu.Unlock()
		return 0, err
	}
	if running != "" {
		s.grabMu.Unlock()
		if kind.refusesDuplicates() {
			return 0, errAlreadyGrabbed
		}
		return 0, alreadyDownloadingError{release: running}
	}
	if err := s.grabRefused(kind, releaseTitle, downloadURL, sizeBytes, blocklist.Scope{AlbumID: album.ID}); err != nil {
		s.grabMu.Unlock()
		return 0, err
	}
	current, err := s.MusicRepo.GetAlbum(album.ID)
	if err != nil {
		s.grabMu.Unlock()
		return 0, err
	}
	restore := music.StatusMissing
	if current.Status == music.StatusDownloaded {
		restore = music.StatusDownloaded // an upgrade that fails leaves the old files
	}
	if err := s.MusicRepo.SetAlbumStatus(album.ID, music.StatusDownloading); err != nil {
		s.grabMu.Unlock()
		return 0, err
	}
	queueID, err := s.QueueRepo.Enqueue(queue.Item{
		AlbumID: album.ID, ReleaseTitle: releaseTitle, NZBURL: downloadURL, SizeBytes: sizeBytes, Protocol: queue.Protocol(protocol), Priority: kind.priority(),
		Origin: s.grabOrigin(kind, by, ""),
	})
	if err != nil {
		_ = s.MusicRepo.SetAlbumStatus(album.ID, restore)
		s.grabMu.Unlock()
		return 0, err
	}
	s.grabMu.Unlock()

	label := albumLabel(artist, album)
	grabbed := s.grabbedMessage(releaseTitle, label)
	_ = s.QueueRepo.LogItemEvent(queue.ItemEvent{AlbumID: album.ID, Kind: "grabbed", Message: grabbed})
	grabbedItem := notify.Item{
		Media: "album", Title: label, Year: album.Year(), Quality: string(music.ParseRelease(releaseTitle).Tier()), SizeBytes: sizeBytes,
		Release: releaseTitle, LinkPath: fmt.Sprintf("/music/artist/%d", artist.ID),
	}
	s.releaseDetails(&grabbedItem, quality.Profile{}, releaseTitle, downloadURL)
	s.notifyItem("grabbed", grabbedItem)

	s.dispatch.Kick()
	return queueID, nil
}

// albumDownloadInProgress returns the release title of a download of the
// album that is still running, "" when there is none.
func (s *Server) albumDownloadInProgress(albumID int64) (string, error) {
	items, err := s.QueueRepo.List()
	if err != nil {
		return "", fmt.Errorf("check downloads in progress: %w", err)
	}
	for _, it := range items {
		if it.AlbumID == albumID && downloadOpen(it.Status) {
			return it.ReleaseTitle, nil
		}
	}
	return "", nil
}

// runMusicPipeline downloads, unpacks and imports one album release.
// restore is the status the album goes back to when it fails.
func (s *Server) runMusicPipeline(queueID, artistID, albumID int64, restore music.Status, releaseTitle, downloadURL string, protocol indexers.Protocol) error {
	return s.runMusicPipelineFrom(queueID, artistID, albumID, restore, releaseTitle, downloadURL, protocol, "")
}

// runMusicPipelineFrom is runMusicPipeline that, given the folder of files
// that are already downloaded, skips the download and only imports them (an
// import that had to wait for MusicBrainz, see music_import_wait.go). It
// answers errMusicWaiting when it left the album waiting for MusicBrainz.
func (s *Server) runMusicPipelineFrom(queueID, artistID, albumID int64, restore music.Status, releaseTitle, downloadURL string, protocol indexers.Protocol, readyDir string) error {
	ctx, run := s.pipelines.begin(queueID)
	defer s.pipelines.end(queueID, run)
	if s.pausedBeforeStart(queueID) {
		return errPaused
	}

	label := releaseTitle
	fail := func(stepErr error) error {
		if run.cancelled.Load() {
			_ = s.QueueRepo.SetStatus(queueID, queue.StatusFailed, errRemovedFromLibrary.Error())
			return errRemovedFromLibrary
		}
		if handled, err := s.settleInterrupted(queueID, run); handled {
			return err // paused or stopped by a person: not a failure
		}
		if dup := asDuplicate(stepErr); dup != nil {
			s.settleDuplicate(queueID, dup)
			if !dup.holdsTitle() {
				_ = s.MusicRepo.SetAlbumStatus(albumID, restore)
			}
			return stepErr
		}
		// The person reads this message; the raw error goes to the log only
		// (noteDownloadFailure keeps it as the technical detail).
		plain := plainerror.Message(stepErr)
		_ = s.QueueRepo.SetStatus(queueID, queue.StatusFailed, plain)
		noteDownloadFailure(queueID, label, fmt.Sprintf("/music/artist/%d", artistID), stepErr)
		s.doctorNoteFailure(queueID, stepErr)
		blocklisted := isBadRelease(stepErr) && s.blocklistAlbumRelease(queueID, albumID, releaseTitle, protocol, stepErr)
		_ = s.MusicRepo.SetAlbumStatus(albumID, restore)
		message := fmt.Sprintf("%s: %s", label, plain)
		_ = s.QueueRepo.LogItemEvent(queue.ItemEvent{AlbumID: albumID, Kind: "failed", Level: queue.LevelError, Message: message})
		tell := func() {}
		if s.failureNotifyWanted(stepErr, downloadURL, releaseTitle) {
			tell = func() {
				s.notifyItem("failed", notify.Item{Media: "album", Title: label, Reason: plain, Release: releaseTitle, LinkPath: fmt.Sprintf("/music/artist/%d", artistID)})
			}
		}
		if blocklisted {
			s.tellUnlessReplaced(tell, func() bool { return s.retryAlbum(albumID) })
		} else {
			tell()
		}
		return stepErr
	}

	artist, err := s.MusicRepo.GetArtist(artistID)
	if err != nil {
		return fail(fmt.Errorf("couldn't look up the artist: %w", err))
	}
	album, err := s.MusicRepo.GetAlbum(albumID)
	if err != nil {
		return fail(fmt.Errorf("couldn't look up the album: %w", err))
	}
	label = albumLabel(artist, album)

	dir := readyDir
	if readyDir == "" {
		if err := s.QueueRepo.SetStatus(queueID, queue.StatusDownloading, ""); err != nil {
			return fail(err)
		}
		if protocol == indexers.ProtocolSoulseek {
			dir, err = s.downloadSoulseek(ctx, queueID, downloadURL)
		} else {
			dir, err = s.prepareDownload(ctx, queueID, downloadURL, protocol)
		}
		if err != nil {
			return fail(err)
		}
	} else {
		if !fileExists(readyDir) {
			return fail(errors.New("the downloaded files are no longer there. Press Retry to download them again"))
		}
		if err := s.QueueRepo.SetStatus(queueID, queue.StatusImporting, ""); err != nil {
			return fail(err)
		}
	}
	if ctx.Err() != nil {
		return fail(ctx.Err()) // cancelled: never import for an artist that was removed
	}
	res, err := s.importAlbumFiles(ctx, artist, album, dir, releaseTitle)
	if err != nil {
		if errors.Is(err, musicbrainz.ErrUnavailable) && ctx.Err() == nil {
			// MusicBrainz would not give the track list. The files are fine:
			// keep them and try the import again later, never the download.
			wait := musicWait{queueID: queueID, artistID: artistID, albumID: albumID, restore: restore,
				releaseTitle: releaseTitle, downloadURL: downloadURL, protocol: protocol, dir: dir}
			if s.holdForMusicBrainz(wait, label, err) {
				return errMusicWaiting
			}
			return fail(errors.New(musicWaitGaveUp))
		}
		return fail(err)
	}
	if err := s.QueueRepo.SetStatus(queueID, queue.StatusCompleted, ""); err != nil {
		return fail(err)
	}
	s.cleanupWorkDir(dir, protocol)
	message := fmt.Sprintf("%s imported to %s: %s", label, res.folder, res.summary())
	_ = s.QueueRepo.LogItemEvent(queue.ItemEvent{AlbumID: albumID, Kind: "imported", Message: message})
	s.notifyItem("imported", notify.Item{
		Media: "album", Title: label, Year: album.Year(), Quality: string(res.tier), SizeBytes: fileSize(res.dests...),
		Path: res.folder, Release: releaseTitle, LinkPath: fmt.Sprintf("/music/artist/%d", artistID),
	})
	s.musicImported(res.dests...)
	return nil
}

// blocklistAlbumRelease blocklists a release that failed through its own
// fault and records it in the album's log (and the activity feed).
func (s *Server) blocklistAlbumRelease(queueID, albumID int64, releaseTitle string, protocol indexers.Protocol, cause error) bool {
	if err := s.Blocklist.Add(blocklist.Entry{ReleaseTitle: releaseTitle, Protocol: string(protocol), Reason: cause.Error(), AlbumID: albumID, ReleaseID: s.queueReleaseID(queueID)}); err != nil {
		slog.Warn("music: blocklist release", "release", releaseTitle, "err", err)
		return false
	}
	_ = s.QueueRepo.LogItemEvent(queue.ItemEvent{AlbumID: albumID, Kind: "blocklisted", Level: queue.LevelWarn,
		Message: "Blocklisted \"" + releaseTitle + "\": " + cause.Error()})
	return true
}

// albumImport is what one album import did.
type albumImport struct {
	folder    string
	dests     []string // the files placed in the library
	tier      music.Tier
	imported  int // tracks placed in the library
	skipped   int // tracks whose file was already there (conflict policy)
	unmatched int // audio files that fit no track
	missing   int // wanted tracks the release did not have
	unwanted  int // files of tracks that are not wanted, left out
}

func (a albumImport) summary() string {
	parts := []string{plural(a.imported, "track")}
	if a.skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d already there", a.skipped))
	}
	if a.missing > 0 {
		parts = append(parts, fmt.Sprintf("%d missing from the release", a.missing))
	}
	if a.unmatched > 0 {
		parts = append(parts, fmt.Sprintf("%s not imported", plural(a.unmatched, "extra file")))
	}
	if a.unwanted > 0 {
		parts = append(parts, fmt.Sprintf("%s left out (not wanted)", plural(a.unwanted, "track")))
	}
	return strings.Join(parts, ", ") + " (" + string(a.tier) + ")"
}

// ensureTracks returns an album's tracklist, fetching it from MusicBrainz
// (the canonical release of the release group) the first time.
func (s *Server) ensureTracks(ctx context.Context, album music.Album) ([]music.Track, error) {
	tracks, err := s.MusicRepo.ListTracks(album.ID)
	if err != nil || len(tracks) > 0 {
		return tracks, err
	}
	if album.Manual() {
		// Added by hand: MusicBrainz has no tracklist for it. The tracks are made
		// from the files when they arrive (see tracksForManual).
		return nil, nil
	}
	rel, err := s.MusicBrainz().CanonicalTracklist(ctx, album.MBID)
	if err != nil {
		return nil, fmt.Errorf("couldn't get the track list for %q from the music database: %w", album.Title, err)
	}
	list := rel.Tracklist()
	fresh := make([]music.Track, len(list))
	for i, t := range list {
		fresh[i] = music.Track{Disc: t.Disc, Position: t.Position, Title: t.Title, LengthMs: t.LengthMs}
	}
	if err := s.MusicRepo.ReplaceTracks(album.ID, fresh); err != nil {
		return nil, err
	}
	if err := s.MusicRepo.SetAlbumRelease(album.ID, rel.ID); err != nil {
		return nil, err
	}
	// An album added for one song: now that the tracks are known, only that
	// one is wanted (when no track has the song's name, every track stays wanted).
	if wanted, err := s.MusicRepo.ApplyOnlySong(album.ID); err != nil {
		slog.Warn("music: apply the wanted song", "album", album.Title, "err", err)
	} else if wanted < len(fresh) {
		s.albumEvent(album.ID, "tracks", queue.LevelInfo, fmt.Sprintf("Added for one song: %d of %d tracks are wanted, the rest are not imported.", wanted, len(fresh)))
	}
	return s.MusicRepo.ListTracks(album.ID)
}

// importAlbumFiles places a finished download's audio files in the music
// library: matched to the tracklist, named "NN - Title.ext" (or
// "D-NN - Title.ext" on a several-disc album) in <Artist>/<Album> (<Year>)/,
// hardlinked when possible and copied otherwise, with the cover art beside
// them. A release whose files match no track is the release's fault.
func (s *Server) importAlbumFiles(ctx context.Context, artist music.Artist, album music.Album, dir, releaseTitle string) (albumImport, error) {
	files, err := music.FindAudioFiles(dir)
	if err != nil {
		return albumImport{}, err
	}
	if len(files) == 0 {
		return albumImport{}, badRelease(errors.New("no audio files found in the download"))
	}
	root := s.musicRoot()
	if root == "" {
		return albumImport{}, fmt.Errorf("the music folder isn't set. Choose one in Settings > Library and files > Folders")
	}
	// A busy MusicBrainz is waited out for a few minutes here (nobody is
	// watching a page); if it is still busy the caller keeps the files and
	// tries the import again later.
	tracks, err := s.ensureTracks(musicbrainz.Patient(ctx), album)
	if err != nil {
		return albumImport{}, err
	}
	infos := make([]music.FileInfo, len(files))
	for i, f := range files {
		infos[i] = music.IdentifyFile(f, musicTagReader)
	}
	if tracks, err = s.tracksForManual(album, tracks, infos); err != nil {
		return albumImport{}, err
	}
	if len(tracks) == 0 {
		return albumImport{}, fmt.Errorf("the music database lists no tracks for %q", album.Title)
	}

	slots := make([]music.TrackSlot, len(tracks))
	multiDisc := false
	for i, t := range tracks {
		slots[i] = music.TrackSlot{Disc: t.Disc, Position: t.Position, Title: t.Title}
		multiDisc = multiDisc || t.Disc > 1
	}
	matches, unmatched := music.MatchTracks(infos, slots)
	if len(matches) == 0 {
		return albumImport{}, badRelease(fmt.Errorf("none of the %d audio files could be matched to the %d tracks of %q", len(files), len(tracks), album.Title))
	}
	// Tracks that are not wanted (an album added for one song) keep their
	// place on the tracklist but their files stay in the download folder.
	matches, unwanted := keepWantedMatches(matches, tracks)
	if len(matches) == 0 {
		return albumImport{}, badRelease(fmt.Errorf("this release has no file for the wanted track of %q", album.Title))
	}

	// The quality is what the files' headers say; only when they cannot be
	// read does the release name (then the file extension) decide.
	matched := make([]string, len(matches))
	for i, m := range matches {
		matched[i] = files[m.File]
	}
	tier := music.AlbumTier(matched)
	if tier == music.TierUnknown {
		tier = music.ParseRelease(releaseTitle).Tier()
	}
	if tier == music.TierUnknown {
		tier = music.TierForExtension(filepath.Ext(matched[0]))
	}
	clean := music.Sanitizer(s.musicSanitizer())
	// Another band of the same name, or a single of the album's name and year,
	// would have the same folder; the second one gets a folder of its own.
	var taken []music.Album
	if all, err := s.MusicRepo.ListAllAlbums(); err == nil {
		taken = all
	}
	folder := music.UniqueAlbumPath(root, artist, album, taken, clean)
	policy, isBetter := s.musicConflictPolicy(album, tier)

	res := albumImport{folder: folder, tier: tier, unmatched: len(unmatched), missing: wantedTracks(tracks) - len(matches), unwanted: unwanted}
	for _, m := range matches {
		if ctx.Err() != nil {
			return albumImport{}, ctx.Err()
		}
		track := tracks[m.Slot]
		src := files[m.File]
		dest := filepath.Join(folder, music.TrackFileName(track.Disc, track.Position, track.Title, multiDisc, filepath.Ext(src), clean))
		out, err := s.importDownloaded(src, dest, policy, isBetter)
		if err != nil {
			return albumImport{}, fmt.Errorf("import %s: %w", filepath.Base(src), err)
		}
		if out.Skipped {
			res.skipped++
			if track.FilePath == "" {
				_ = s.MusicRepo.SetTrackFile(track.ID, dest) // the file there is this track's
			}
			continue
		}
		if err := s.MusicRepo.SetTrackFile(track.ID, dest); err != nil {
			return albumImport{}, err
		}
		if track.FilePath != "" && track.FilePath != dest {
			s.removeReplacedTrack(root, track.FilePath) // an upgrade in another format
		}
		res.imported++
		res.dests = append(res.dests, dest)
	}
	if res.imported == 0 {
		return albumImport{}, fmt.Errorf("the files of this release already exist in %s, so nothing was imported", folder)
	}

	art, err := music.FindArtwork(dir)
	if err != nil {
		slog.Warn("music: look for cover art", "dir", dir, "err", err)
	}
	for _, a := range art {
		if _, err := s.importDownloaded(a, filepath.Join(folder, strings.ToLower(filepath.Base(a))), organizer.ConflictSkip, nil); err != nil {
			slog.Warn("music: keep cover art", "file", a, "err", err)
		}
	}
	s.saveAlbumCover(ctx, album, folder)
	if err := s.MusicRepo.SetAlbumImported(album.ID, tier, folder); err != nil {
		return albumImport{}, err
	}
	return res, nil
}

// keepWantedMatches drops the matches of tracks that are not wanted and says
// how many it dropped.
func keepWantedMatches(matches []music.Match, tracks []music.Track) ([]music.Match, int) {
	kept := matches[:0:0]
	for _, m := range matches {
		if tracks[m.Slot].Monitored {
			kept = append(kept, m)
		}
	}
	return kept, len(matches) - len(kept)
}

// wantedTracks counts the tracks that are wanted.
func wantedTracks(tracks []music.Track) int {
	n := 0
	for _, t := range tracks {
		if t.Monitored {
			n++
		}
	}
	return n
}

// musicConflictPolicy decides what happens when a track's file name is
// already taken: a real upgrade of a downloaded album replaces the album's
// own files; otherwise the import conflict policy applies ("always ask"
// acts as "skip": there is no per-file review for albums).
func (s *Server) musicConflictPolicy(album music.Album, incoming music.Tier) (organizer.ConflictPolicy, func() bool) {
	current := albumCurrentTier(album)
	if current != "" && music.Rank(incoming) > music.Rank(current) {
		return organizer.ConflictOverwrite, nil
	}
	v, _ := s.Settings.Get(settings.KeyImportConflictPolicy)
	switch v {
	case "overwrite":
		return organizer.ConflictOverwrite, nil
	case "overwrite_if_better":
		return organizer.ConflictOverwriteIfBetter, func() bool { return current != "" && music.Rank(incoming) > music.Rank(current) }
	}
	return organizer.ConflictSkip, nil
}

// removeReplacedTrack deletes a track's old file after an upgrade put a new
// one (in another format) in its place. Only a file inside the music folder
// is ever removed.
func (s *Server) removeReplacedTrack(root, path string) {
	if _, err := cleanup.InsideRoot(root, path); err != nil {
		slog.Warn("music: old track file left in place", "path", path, "err", err)
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("music: remove replaced track file", "path", path, "err", err)
	}
}
