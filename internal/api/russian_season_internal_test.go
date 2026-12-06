package api

import (
	"reflect"
	"testing"

	"github.com/rdborg/mediarium/internal/indexers"
)

func TestDailyNameQueriesUseTheAirDateForEveryName(t *testing.T) {
	for _, tt := range []struct {
		name  string
		names []string
		date  string
		want  []string
	}{
		{"main title only", []string{"Show Name"}, "2026-12-03", []string{"Show Name 2026 12 03"}},
		{"extra and alternative names", []string{"Show Name", "Der Show", "Show Extra"}, "2026-12-03", []string{"Show Name 2026 12 03", "Der Show 2026 12 03", "Show Extra 2026 12 03"}},
		{"repeated and empty names", []string{"Show Name", "show name", " ", ""}, "2026-12-03", []string{"Show Name 2026 12 03"}},
		{"no air date", []string{"Show Name"}, "", nil},
	} {
		if got := dailyNameQueries(tt.names, tt.date); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestAbsoluteNameQueriesCoverEveryName(t *testing.T) {
	got := absoluteNameQueries([]string{"Show", "Extra Name"}, 7)
	if want := []string{"Show 07", "Extra Name 07"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := absoluteNameQueries([]string{"Show"}, 0); got != nil {
		t.Errorf("no absolute number: got %q, want none", got)
	}
}

func TestRussianSeasonQuery(t *testing.T) {
	for _, tt := range []struct {
		title  string
		season int
		want   string
	}{
		{"Show Name", 3, "Show Name Сезон 3"},
		{"Law & Order", 12, "Law Order Сезон 12"},
		{"Название", 1, "Название Сезон 1"},
	} {
		if got := russianSeasonQuery(tt.title, tt.season); got != tt.want {
			t.Errorf("russianSeasonQuery(%q, %d) = %q, want %q", tt.title, tt.season, got, tt.want)
		}
	}
}

func TestSeasonWordInstances(t *testing.T) {
	inst := func(name string, enabled bool) indexers.Instance {
		return indexers.Instance{Name: name, Enabled: enabled}
	}
	langs := map[string]string{"rutracker": "ru-RU", "toloka": "uk-UA", "iptorrents": "en-US", "off": "ru-RU", "api": ""}
	lang := func(i indexers.Instance) string { return langs[i.Name] }
	all := []indexers.Instance{inst("rutracker", true), inst("toloka", true), inst("iptorrents", true), inst("off", false), inst("api", true)}
	names := func(in []indexers.Instance) []string {
		var out []string
		for _, i := range in {
			out = append(out, i.Name)
		}
		return out
	}
	for _, tt := range []struct {
		title string
		want  []string
	}{
		{"Show Name", []string{"rutracker", "toloka"}},
		{"Название сериала", []string{"rutracker", "toloka", "iptorrents", "api"}},
	} {
		if got := names(seasonWordInstances(all, tt.title, lang)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("title %q: got %v, want %v", tt.title, got, tt.want)
		}
	}
	if got := seasonWordInstances([]indexers.Instance{inst("iptorrents", true)}, "Show Name", lang); len(got) != 0 {
		t.Errorf("an English indexer must not get the Russian search, got %v", got)
	}
}
