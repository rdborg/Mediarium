package organizer_test

import (
	"strings"
	"testing"

	"github.com/rdborg/mediarium/internal/organizer"
)

// Names that come from a download folder or a release: runs of spaces, a
// website's name in front, dots and spaces at the end, very long names.
func TestSourceNamesStaySafe(t *testing.T) {
	long := strings.Repeat("Very Long Name ", 40) + "S01E02"
	cases := []struct {
		name    string
		release string
		want    string // the name ReleaseFileName gives for a .mkv video; "" means ok is false
	}{
		{"repeated spaces become one", "Show  Name   S01E02   1080p", "Show Name S01E02 1080p.mkv"},
		{"a www prefix is dropped", "www.site.org - Show.Name.S01E02.1080p-GRP", "Show.Name.S01E02.1080p-GRP.mkv"},
		{"a www prefix with many spaces", "www.Torrenting.com    -    Movie Name 2020 1080p", "Movie Name 2020 1080p.mkv"},
		{"a www prefix with nothing behind it is kept as a name", "www.site.org -", "www.site.org -.mkv"},
		{"a site name that is not a prefix stays", "Visit.www.site.org.Show.S01E02-GRP", "Visit.www.site.org.Show.S01E02-GRP.mkv"},
		{"dots at the end", "Show.Name.S01E02...", "Show.Name.S01E02.mkv"},
		{"spaces at the end", "Show Name S01E02   ", "Show Name S01E02.mkv"},
		{"dots and spaces at the end", "Show Name S01E02 . . ", "Show Name S01E02.mkv"},
		{"spaces and dots at the start", "  ..Show Name S01E02", "Show Name S01E02.mkv"},
		{"a removed character does not leave two spaces", "Show : Name S01E02", "Show Name S01E02.mkv"},
		{"a device name is not left as it is", "CON.S01E02", "CON_.S01E02.mkv"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := organizer.ReleaseFileName(tc.release, "/w/abc.mkv", organizer.SanitizeStrip, "")
			if got != tc.want || !ok {
				t.Errorf("ReleaseFileName(%q) = %q, %v; want %q, true", tc.release, got, ok, tc.want)
			}
			if strings.HasSuffix(strings.TrimSuffix(got, ".mkv"), " ") || strings.HasSuffix(strings.TrimSuffix(got, ".mkv"), ".") {
				t.Errorf("ReleaseFileName(%q) = %q: the name part ends in a dot or a space", tc.release, got)
			}
		})
	}

	t.Run("a very long name is cut and still valid", func(t *testing.T) {
		got, ok := organizer.ReleaseFileName(long, "/w/abc.mkv", organizer.SanitizeStrip, "")
		if !ok || len(got) > 255 || !strings.HasSuffix(got, ".mkv") {
			t.Fatalf("ReleaseFileName(long) = %d bytes, %v", len(got), ok)
		}
		if name := strings.TrimSuffix(got, ".mkv"); strings.HasSuffix(name, " ") || strings.HasSuffix(name, ".") {
			t.Errorf("the cut name ends in a dot or a space: %q", name)
		}
	})
}

// Sanitize is what library names go through: the end of the name is never a
// dot or a space (Windows and SMB shares drop them), however it got there.
func TestSanitizeTrailingDotsAndSpaces(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Name.", "Name"},
		{"Name...", "Name"},
		{"Name . ", "Name"},
		{"Name  ", "Name"},
		{"  Name", "Name"},
		{"Show  Name", "Show  Name"}, // a run of spaces inside is the caller's to collapse
		{"Name .?", "Name"},          // the "?" goes first, then the dot and the space
		{"Name:. ", "Name"},
		{". . .", "_"},
	}
	for _, tc := range cases {
		if got := organizer.Sanitize(tc.in, organizer.SanitizeStrip, ""); got != tc.want {
			t.Errorf("Sanitize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// A name that is too long is cut, and the cut never leaves a trailing dot or space.
	for _, filler := range []string{"a ", "a.", "é ", "日 "} {
		got := organizer.Sanitize(strings.Repeat(filler, 300), organizer.SanitizeStrip, "")
		if len(got) > organizer.MaxNameBytes || strings.HasSuffix(got, " ") || strings.HasSuffix(got, ".") {
			t.Errorf("Sanitize(%q x300) = %d bytes ending %q", filler, len(got), got[max(0, len(got)-3):])
		}
	}
}
