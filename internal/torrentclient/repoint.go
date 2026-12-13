package torrentclient

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

// ErrNothingToRepoint is returned by Repoint when none of the torrent's files
// was moved to another place, so there is nothing to change.
var ErrNothingToRepoint = errors.New("none of the torrent's files was moved")

// ErrRepointChanged is returned by Repoint when the files in their new place
// do not match the torrent (a file was changed, cut short or is not the same
// data). The torrent then carries on from its old files, which are untouched.
var ErrRepointChanged = errors.New("the files in the library do not match the torrent")

// LibraryFile is one file a torrent is read from after Repoint: where it is
// and what it looked like when the torrent was pointed at it.
type LibraryFile struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Repointed says what Repoint did.
type Repointed struct {
	// Files are the files the torrent is read from now (the new places only).
	Files []LibraryFile
	// Removed is how many old copies were deleted from the old folder.
	Removed int
}

// Intact reports whether every file the torrent is read from is still where
// Repoint left it, with the same size and change time. A file that was moved,
// deleted, replaced or edited is an error: the torrent must stop, never send
// data that may no longer be what the torrent says.
func (r *Repointed) Intact() error {
	for _, f := range r.Files {
		info, err := os.Stat(f.Path)
		if err != nil {
			return fmt.Errorf("%s is gone: %w", filepath.Base(f.Path), err)
		}
		if !info.Mode().IsRegular() || info.Size() != f.Size || !info.ModTime().Equal(f.ModTime) {
			return fmt.Errorf("%s was changed", filepath.Base(f.Path))
		}
	}
	return nil
}

// fileKey is the path of a file inside the torrent's folder, the way the
// default file storage works it out.
func fileKey(info *metainfo.Info, fi *metainfo.FileInfo) string {
	var parts []string
	if info.BestName() != metainfo.NoName {
		parts = append(parts, info.BestName())
	}
	return filepath.Join(append(parts, fi.BestPath()...)...)
}

// commonDir is the folder that holds every path in paths. It fails when there
// is none (paths on different drives).
func commonDir(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", errors.New("no paths")
	}
	root := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		for {
			rel, err := filepath.Rel(root, p)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
				break
			}
			parent := filepath.Dir(root)
			if parent == root {
				return "", fmt.Errorf("%s and %s have no folder in common", paths[0], p)
			}
			root = parent
		}
	}
	return root, nil
}

// Repoint makes t, a torrent saved in workDir that has finished downloading,
// read its data from other places and keep seeding from there. moved maps the
// old path of a file (inside workDir) to the path it was imported to. Files
// that are not in moved stay where they are.
//
// Nothing is trusted: the torrent is started again on the new files and every
// piece is checked against its hash. Only when all of what t had is there
// again are the old copies deleted (a file that is the same file as its new
// one, a hardlink, is never touched). Otherwise the old files are untouched,
// the torrent goes back to them and ErrRepointChanged is returned together
// with the working torrent.
//
// Downloading is switched off on the new torrent, so a file that goes missing
// later is never written again. On success the old torrent is closed and the
// new one is returned; the caller carries on with that one. On an error other
// than nothing to do, the returned torrent (if any) is the one to carry on
// with too; a nil torrent means it could not be restarted at all.
func (c *Client) Repoint(ctx context.Context, t *torrent.Torrent, workDir string, moved map[string]string) (*torrent.Torrent, *Repointed, error) {
	info := t.Info()
	if info == nil {
		return t, nil, errors.New("the torrent has no file list yet")
	}
	if info.HasV2() && !info.HasV1() {
		return t, nil, errors.New("a version 2 only torrent can only be checked with its piece layers, so it keeps seeding from the download folder")
	}
	workDir = filepath.Clean(workDir)

	type mapping struct{ orig, dest string }
	maps := map[string]mapping{} // by file key
	var all []string             // where every file of the torrent will be read from
	clean := map[string]string{}
	for from, to := range moved {
		clean[filepath.Clean(from)] = filepath.Clean(to)
	}
	files := info.UpvertedFiles()
	for i := range files {
		fi := &files[i]
		key := fileKey(info, fi)
		orig := filepath.Join(workDir, key)
		target := orig
		if dest, ok := clean[orig]; ok {
			st, err := os.Stat(dest)
			same := false
			if o, oerr := os.Stat(orig); oerr == nil && err == nil {
				same = os.SameFile(o, st)
			}
			if err == nil && st.Mode().IsRegular() && st.Size() == fi.Length && !same {
				maps[key] = mapping{orig: orig, dest: dest}
				target = dest
			}
		}
		all = append(all, target)
	}
	if len(maps) == 0 {
		return t, nil, ErrNothingToRepoint
	}
	root, err := commonDir(all)
	if err != nil {
		return t, nil, fmt.Errorf("point the torrent at its new files: %w", err)
	}
	rels := map[string]string{}
	for i := range files {
		key := fileKey(info, &files[i])
		target := filepath.Join(workDir, key)
		if m, ok := maps[key]; ok {
			target = m.dest
		}
		rel, err := filepath.Rel(root, target)
		if err != nil {
			return t, nil, fmt.Errorf("point the torrent at its new files: %w", err)
		}
		rels[key] = rel
	}

	want := t.BytesCompleted()
	mi := t.Metainfo()
	// The piece layers of a BitTorrent v2 torrent are not needed to check a v1 or
	// hybrid torrent by its v1 hashes, and an empty set makes the engine insist on
	// roots a v1 file does not have.
	mi.PieceLayers = nil
	start := func(base string, pathFor func(key string) string) (*torrent.Torrent, error) {
		spec, err := torrent.TorrentSpecFromMetaInfoErr(&mi)
		if err != nil {
			return nil, fmt.Errorf("read the torrent again: %w", err)
		}
		st := storage.NewFileOpts(storage.NewFileClientOpts{
			ClientBaseDir:   base,
			TorrentDirMaker: func(baseDir string, _ *metainfo.Info, _ metainfo.Hash) string { return baseDir },
			FilePathMaker: func(o storage.FilePathMakerOpts) string {
				return pathFor(fileKey(o.Info, o.File))
			},
			PieceCompletion: storage.NewMapPieceCompletion(),
		})
		spec.Storage = st
		c.resolveTrackers(ctx, spec)
		nt, isNew, err := c.tc.AddTorrentSpec(spec)
		if err != nil {
			_ = st.Close()
			return nil, fmt.Errorf("add the torrent again: %w", err)
		}
		if !isNew {
			_ = st.Close()
			return nil, errors.New("the torrent is still running")
		}
		// Never write to these files, whatever is missing from them.
		nt.DisallowDataDownload()
		c.mu.Lock()
		c.storages[nt] = st
		c.mu.Unlock()
		return nt, nil
	}
	back := func() *torrent.Torrent {
		nt, err := start(workDir, func(key string) string { return key })
		if err != nil {
			slog.Error("torrent: could not go back to the download folder", "err", err)
			return nil
		}
		return nt
	}

	c.Remove(t)
	nt, err := start(root, func(key string) string { return rels[key] })
	if err != nil {
		return back(), nil, err
	}
	select {
	case <-nt.GotInfo():
	case <-ctx.Done():
		c.Remove(nt)
		return back(), nil, ctx.Err()
	}
	// The storage trusts a file of the right size; the hash check does not.
	if err := nt.VerifyDataContext(ctx); err != nil {
		c.Remove(nt)
		return back(), nil, fmt.Errorf("check the files: %w", err)
	}
	if nt.BytesCompleted() < want {
		c.Remove(nt)
		return back(), nil, ErrRepointChanged
	}

	res := &Repointed{}
	for _, m := range maps {
		st, err := os.Stat(m.dest)
		if err != nil {
			// Gone between the check and now: the old copy is all there is.
			c.Remove(nt)
			return back(), nil, fmt.Errorf("%s: %w", filepath.Base(m.dest), ErrRepointChanged)
		}
		res.Files = append(res.Files, LibraryFile{Path: m.dest, Size: st.Size(), ModTime: st.ModTime()})
	}
	for _, m := range maps {
		o, oerr := os.Stat(m.orig)
		d, derr := os.Stat(m.dest)
		if oerr != nil || derr != nil || os.SameFile(o, d) {
			continue
		}
		if err := os.Remove(m.orig); err != nil {
			slog.Warn("torrent: could not remove the old copy", "path", m.orig, "err", err)
			continue
		}
		res.Removed++
	}
	return nt, res, nil
}

// SeedLoop is SeedUntilGoalOf for a torrent that may be swapped for another
// while it seeds (see Repoint): uploaded says how much has been sent so far,
// in total, and intact (when not nil) is asked on every check. It returns
// met = true when the goal is reached, and an error as soon as intact fails;
// it returns (false, nil) when ctx ends. Nothing is stopped here.
func SeedLoop(ctx context.Context, size int64, startedAt time.Time, goal SeedGoal, interval time.Duration, uploaded func() int64, intact func() error) (met bool, err error) {
	check := func() (bool, error) {
		if intact != nil {
			if err := intact(); err != nil {
				return false, err
			}
		}
		return !goal.Unlimited() && goal.Met(uploaded(), size, time.Since(startedAt)), nil
	}
	if met, err := check(); met || err != nil {
		return met, err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, nil
		case <-ticker.C:
			if met, err := check(); met || err != nil {
				return met, err
			}
		}
	}
}
