package backup

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// ExtrasPrefix is the folder inside a backup zip (and inside restore-pending)
// that holds the extra config folders listed in ExtraFolders.
const ExtrasPrefix = "extras"

// ExtraFolders are the folders inside the config folder that people fill
// through the app and that are saved next to the database: custom indexer
// definitions and the album covers uploaded by hand. The scripts folder is
// deliberately not here: scripts are put there by hand only, and a restore
// that could write them would let an uploaded zip plant a program.
var ExtraFolders = []string{"indexer-definitions-custom", "music-own-covers"}

// Caps on what is saved and what a restore accepts, so a huge folder cannot
// bloat the zip and a zip cannot expand to fill the disk.
const (
	maxExtraFileBytes  int64 = 20 << 20
	maxExtraTotalBytes int64 = 200 << 20
	maxExtraFiles            = 5000
	maxExtraDepth            = 4
	maxExtraNameLen          = 200
)

func isExtraFolder(name string) bool {
	for _, f := range ExtraFolders {
		if f == name {
			return true
		}
	}
	return false
}

// addExtras writes the files of ExtraFolders into the zip, skipping links,
// anything that is not a regular file, files above the per-file cap, and
// everything past the total caps. A problem with one file never fails the
// backup.
func addExtras(zw *zip.Writer, configDir string, now time.Time) {
	var total int64
	var count int
	skipped := 0
	for _, folder := range ExtraFolders {
		root := filepath.Join(configDir, folder)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, relErr := filepath.Rel(configDir, p)
			if relErr != nil {
				return nil
			}
			name := ExtrasPrefix + "/" + filepath.ToSlash(rel)
			info, err := d.Info()
			if err != nil || !info.Mode().IsRegular() || strings.HasPrefix(d.Name(), ".") ||
				info.Size() > maxExtraFileBytes || total+info.Size() > maxExtraTotalBytes ||
				count >= maxExtraFiles || validExtraName(name) != nil {
				skipped++
				return nil
			}
			f, err := os.Open(p)
			if err != nil {
				skipped++
				return nil
			}
			defer f.Close()
			hdr := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: now}
			hdr.SetMode(0o644)
			w, err := zw.CreateHeader(hdr)
			if err != nil {
				skipped++
				return nil
			}
			// Copy at most the size seen above, so a file that grows while
			// it is read cannot go past the caps.
			n, err := io.Copy(w, io.LimitReader(f, info.Size()))
			if err != nil {
				skipped++
			}
			total += n
			count++
			return nil
		})
	}
	if skipped > 0 {
		log.Printf("backup: %d file(s) in the config folders were left out of the backup (links, hidden files or over the size limits)", skipped)
	}
}

// validExtraName checks an entry name of the form extras/<folder>/<path>:
// forward slashes only, already clean, no way out of the folder, a known
// folder, and sane length and depth.
func validExtraName(name string) error {
	if len(name) > maxExtraNameLen || strings.ContainsAny(name, "\\\x00:") || path.Clean(name) != name || path.IsAbs(name) {
		return errors.New("bad name")
	}
	parts := strings.Split(name, "/")
	if len(parts) < 3 || len(parts) > 2+maxExtraDepth || parts[0] != ExtrasPrefix || !isExtraFolder(parts[1]) {
		return errors.New("bad name")
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return errors.New("bad name")
		}
	}
	return nil
}

// extrasLimiter tracks the running totals while a restore unpacks entries.
type extrasLimiter struct {
	total int64
	count int
}

// extractExtra validates one extras/ entry and writes it under dir. Folders
// in the zip are ignored (they are made as needed), links are refused.
func (l *extrasLimiter) extractExtra(f *zip.File, dir string) error {
	if f.FileInfo().IsDir() {
		return nil
	}
	if err := validExtraName(f.Name); err != nil {
		return invalidf("This backup contains an unexpected entry (%q). Only %s, %s and %s are allowed.", displayName(f.Name), DBFile, KeyFile, ManifestFile)
	}
	switch {
	case f.Mode()&os.ModeType != 0:
		return invalidf("The %s in this backup is not a regular file.", displayName(f.Name))
	case f.Flags&0x1 != 0:
		return invalidf("The %s in this backup is password protected, but Mediarium backups never are.", displayName(f.Name))
	case f.UncompressedSize64 > uint64(maxExtraFileBytes):
		return invalidf("The %s in this backup is too large.", displayName(f.Name))
	}
	l.count++
	l.total += int64(f.UncompressedSize64)
	if l.count > maxExtraFiles || l.total > maxExtraTotalBytes {
		return invalidf("This backup holds too many extra files.")
	}
	dest := filepath.Join(dir, filepath.FromSlash(f.Name))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("create folder for %s: %w", f.Name, err)
	}
	return extractEntry(f, dest, maxExtraFileBytes)
}

// applyExtras swaps the extra folders found in pending/extras into the config
// folder. Only folders present in the backup are touched, so an older backup
// without them leaves what is there alone. The folder being replaced is moved
// into before, never deleted. It reports what could not be done; the restore
// of the database has already succeeded by then.
func applyExtras(configDir, pending, before string) []string {
	var problems []string
	for _, folder := range ExtraFolders {
		src := filepath.Join(pending, ExtrasPrefix, folder)
		if fi, err := os.Lstat(src); err != nil || !fi.IsDir() {
			continue
		}
		live := filepath.Join(configDir, folder)
		if _, err := os.Lstat(live); err == nil {
			if err := os.Rename(live, filepath.Join(before, folder)); err != nil {
				problems = append(problems, folder+" could not be moved aside: "+err.Error())
				continue
			}
		}
		if err := os.Rename(src, live); err != nil {
			// Put the old one back so nothing is lost.
			_ = os.Rename(filepath.Join(before, folder), live)
			problems = append(problems, folder+" could not be put in place: "+err.Error())
		}
	}
	return problems
}
