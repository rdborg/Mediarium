package backup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rdborg/mediarium/internal/backup"
)

func TestBackupCarriesExtraFoldersAndRestoresThem(t *testing.T) {
	db, dir := newInstall(t, "extras")
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("indexer-definitions-custom/mine.yml", "id: mine")
	write("music-own-covers/42/front.jpg", "jpg")
	write("scripts/run.sh", "#!/bin/sh") // never part of a backup
	zipPath := writeBackupZip(t, db, dir)

	target := t.TempDir()
	if _, err := backup.Stage(target, zipPath); err != nil {
		t.Fatalf("stage: %v", err)
	}
	old := filepath.Join(target, "indexer-definitions-custom", "old.yml")
	_ = os.MkdirAll(filepath.Dir(old), 0o755)
	_ = os.WriteFile(old, []byte("old"), 0o644)
	if _, err := backup.ApplyPending(target, fixedNow); err != nil {
		t.Fatal(err)
	}
	if got := string(mustRead(t, filepath.Join(target, "indexer-definitions-custom", "mine.yml"))); got != "id: mine" {
		t.Fatalf("definition not restored: %q", got)
	}
	if string(mustRead(t, filepath.Join(target, "music-own-covers", "42", "front.jpg"))) != "jpg" {
		t.Fatal("cover not restored")
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatal("old definition still in the live folder")
	}
	if _, err := os.Stat(filepath.Join(target, "scripts")); err == nil {
		t.Fatal("scripts must not be restored")
	}
	if _, err := os.Stat(filepath.Join(target, "before-restore-20260928-143005", "indexer-definitions-custom", "old.yml")); err != nil {
		t.Fatalf("old folder not kept: %v", err)
	}
}

func TestOldBackupWithoutExtrasLeavesTheFoldersAlone(t *testing.T) {
	db, dir := newInstall(t, "old")
	zipPath := writeBackupZip(t, db, dir)
	target := t.TempDir()
	keep := filepath.Join(target, "music-own-covers", "1", "a.jpg")
	_ = os.MkdirAll(filepath.Dir(keep), 0o755)
	_ = os.WriteFile(keep, []byte("x"), 0o644)
	if _, err := backup.Stage(target, zipPath); err != nil {
		t.Fatal(err)
	}
	if _, err := backup.ApplyPending(target, fixedNow); err != nil {
		t.Fatal(err)
	}
	if string(mustRead(t, keep)) != "x" {
		t.Fatal("cover folder was touched")
	}
}

func TestStageRejectsUnsafeExtraEntries(t *testing.T) {
	good := []zipEntry{{name: "app.db", data: dbBytes(t, nil)}, {name: "secret.key", data: validKey(t)}}
	for _, name := range []string{
		"extras/../app.db", "extras/scripts/run.sh", "extras/music-own-covers/../../x",
		"extras/music-own-covers//x", `extras\music-own-covers\x`, "/extras/music-own-covers/x",
		"extras/music-own-covers", "extras/music-own-covers/a/b/c/d/e/f.jpg",
	} {
		z := buildZip(t, append(append([]zipEntry{}, good...), zipEntry{name: name, data: []byte("x")})...)
		if _, err := backup.Stage(t.TempDir(), z); err == nil {
			t.Errorf("%q was accepted", name)
		}
	}
}
