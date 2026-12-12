package queue_test

import (
	"strings"
	"testing"
)

// The Activity page's list only reads the lines made for it (item_only = 0),
// from the index that holds just those, not the whole table of per-title lines.
func TestActivityListUsesItsOwnIndex(t *testing.T) {
	db := openDB(t)
	rows, err := db.Query(`EXPLAIN QUERY PLAN SELECT a.id FROM activity a WHERE a.item_only = 0 AND (? = '' OR a.message LIKE '%' || ? || '%' ESCAPE '\') ORDER BY a.created_at DESC LIMIT ?`, "", "", 100)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if got := strings.Join(plan, "\n"); !strings.Contains(got, "idx_activity_feed") {
		t.Fatalf("the Activity list does not use idx_activity_feed:\n%s", got)
	}
}
