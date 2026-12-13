package api

import (
	"strings"

	"github.com/rdborg/mediarium/internal/metadata"
	"github.com/rdborg/mediarium/internal/parser"
	"github.com/rdborg/mediarium/internal/quality"
	"github.com/rdborg/mediarium/internal/settings"
)

// preferredLanguage is the audio language wanted (Settings > Library and files >
// Quality). English until it is changed.
func (s *Server) preferredLanguage() string {
	if v, _ := s.Settings.Get(settings.KeyQualityLanguage); v != "" {
		return v
	}
	return quality.DefaultLanguage
}

// searchLanguages are the extra languages whose titles are searched for
// (Settings > Finding releases > Quality > Also search titles in), as names
// like "Russian". Empty until some are chosen.
func (s *Server) searchLanguages() string {
	v, _ := s.Settings.Get(settings.KeySearchLanguages)
	return strings.Join(quality.ParseLanguages(v), ",")
}

// languageOnly is the switch "Only take releases in these languages" (off
// until it is turned on): a release has to say it is in a wanted language.
func (s *Server) languageOnly() bool {
	return s.settingOn(settings.KeyQualityLanguageOnly, false)
}

// languageIgnoreExtra is the switch "Extra languages don't change the
// ranking" (off until it is turned on).
func (s *Server) languageIgnoreExtra() bool {
	return s.settingOn(settings.KeyQualityLanguageIgnoreExtra, false)
}

// infoLanguage is the language titles, plots, genres and posters are read in
// (Settings > Library and files > Movie and show info). English until
// it is changed.
func (s *Server) infoLanguage() string {
	if v, _ := s.Settings.Get(settings.KeyInfoLanguage); metadata.IsInfoLanguage(v) {
		return v
	}
	return metadata.DefaultLanguage
}

// displayTMDB is the TMDB client for what is read on screen: Discover, search
// results and title pages, in the chosen language. New movie and show folders
// and file names use that title too (folder_title.go). The titles searched
// for on indexers use TMDB() instead, which always asks in English, so
// choosing another language never re-searches anything.
func (s *Server) displayTMDB() *metadata.Client {
	return s.TMDB().Localized(s.infoLanguage())
}

// maxSearchLanguages is how many extra title languages can be chosen. Each one
// adds names to look for, and a search never uses more than a few of them.
const maxSearchLanguages = 6

// normalizeSearchLanguages reads the list a person chose under "Also search
// titles in": language names ("Russian"), two-letter codes ("ru") or
// "Original", separated by commas. It returns the names, each once, and a
// message for the person when something in it is not a language.
func normalizeSearchLanguages(in string) (string, string) {
	var out []string
	for _, l := range quality.ParseLanguages(in) {
		switch {
		case strings.EqualFold(l, quality.OriginalLanguage):
			l = quality.OriginalLanguage
		case quality.LanguageName(l) != "":
			l = quality.LanguageName(l)
		default:
			found := ""
			for _, n := range parser.LanguageNames() {
				if strings.EqualFold(n, l) {
					found = n
				}
			}
			if found == "" {
				return "", "Choose languages from the list."
			}
			l = found
		}
		out = append(out, l)
	}
	out = quality.ParseLanguages(strings.Join(out, ","))
	if len(out) > maxSearchLanguages {
		return "", "That is too many languages to search titles in."
	}
	return strings.Join(out, ","), ""
}
