package store_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/rdborg/mediarium/internal/store"
)

// Starting the app again and again (a restart loop, a crash after the
// migrations ran) runs no migration twice, changes no data, and still opens.
func TestOpeningTheSameDatabaseManyTimesChangesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	snapshot := func() string {
		db, err := store.Open(path)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer db.Close()
		var n int
		var last, schema string
		if err := db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(applied_at), ''), COALESCE(MAX(version), '') FROM schema_migrations`).Scan(&n, &last, &schema); err != nil {
			t.Fatal(err)
		}
		var tables int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master`).Scan(&tables); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT OR IGNORE INTO settings (key, value) VALUES ('keep', 'me')`); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(n, " ", last, " ", schema, " ", tables)
	}
	first := snapshot()
	for i := 0; i < 3; i++ {
		if got := snapshot(); got != first {
			t.Fatalf("open %d: %q, first open: %q", i+2, got, first)
		}
	}
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = 'keep'`).Scan(&v); err != nil || v != "me" {
		t.Fatalf("setting = %q, %v", v, err)
	}
	var check string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity_check = %q, %v", check, err)
	}
}
