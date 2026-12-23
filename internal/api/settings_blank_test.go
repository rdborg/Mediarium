package api_test

import (
	"net/http"
	"testing"
)

// A required folder sent empty is refused with a message that says what to
// do. A field that is left out still means "keep what is saved".
func TestSettingsRefuseEmptyRequiredFolders(t *testing.T) {
	_, base, client := loginNewServer(t)
	url := base + "/api/settings"
	wantOK(t, client, http.MethodPut, url, map[string]any{"tvPath": t.TempDir()}) // a TV folder to lose

	for _, tc := range []struct {
		name string
		body map[string]any
		want string
	}{
		{"movies folder empty", map[string]any{"moviesPath": ""}, "Pick a folder for movies."},
		{"movies folder only spaces", map[string]any{"moviesPath": "   "}, "Pick a folder for movies."},
		{"TV folder empty", map[string]any{"tvPath": ""}, "Pick a folder for TV shows."},
		{"downloads folder empty", map[string]any{"downloadsPath": ""}, "Pick a folder for downloads."},
		{"hours zero", map[string]any{"huntIntervalHours": 0}, "Use a whole number of hours from 1 to 168."},
		{"hours too many", map[string]any{"huntIntervalHours": 169}, "Use a whole number of hours from 1 to 168."},
		{"minutes zero", map[string]any{"releaseCheckMinutes": 0}, "Use a whole number of minutes from 5 to 1440."},
		{"downloads at once zero", map[string]any{"downloadsAtOnce": 0}, "Downloads at the same time"},
		{"backups kept zero", map[string]any{"backupKeep": 0}, "Keep between 1 and 60 backups."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantBad(t, client, http.MethodPut, url, tc.body, tc.want)
		})
	}

	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{"nothing about folders", map[string]any{"onboardingDone": true}},
		{"music folder empty (module off)", map[string]any{"musicPath": ""}},
		{"hours in range", map[string]any{"huntIntervalHours": 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantOK(t, client, http.MethodPut, url, tc.body)
		})
	}
}
