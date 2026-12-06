package api

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/rdborg/mediarium/internal/indexers"
	"github.com/rdborg/mediarium/internal/library"
)

// Russian and Ukrainian trackers name a season pack "Сезон 3" or "Сезон: 3",
// and their text search does not match "S03". A season search is therefore also
// made with the word, on the indexers in those languages.

// russianSeasonQuery is a season search with the Russian word for season.
func russianSeasonQuery(title string, season int) string {
	return fmt.Sprintf("%s Сезон %d", indexerQuery(title), season)
}

func hasCyrillic(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) >= 0
}

// seasonWordInstances are the indexers that get the "Сезон" search: the ones
// whose definition is in Russian, Ukrainian or Belarusian, or all of them when
// the title being searched is itself written in Cyrillic.
func seasonWordInstances(instances []indexers.Instance, title string, language func(indexers.Instance) string) []indexers.Instance {
	all := hasCyrillic(title)
	var out []indexers.Instance
	for _, inst := range instances {
		if !inst.Enabled {
			continue
		}
		lang := strings.ToLower(language(inst))
		if all || strings.HasPrefix(lang, "ru") || strings.HasPrefix(lang, "uk") || strings.HasPrefix(lang, "be") {
			out = append(out, inst)
		}
	}
	return out
}

// searchSeasonWord runs the "Сезон" search for a season pack (episode 0); it
// returns nothing when no indexer needs it.
func searchSeasonWord(ctx context.Context, instances []indexers.Instance, series library.Series, season, episode int) []indexers.Outcome {
	if season <= 0 || episode > 0 || ctx.Err() != nil {
		return nil
	}
	ru := seasonWordInstances(instances, series.Title, indexers.Instance.Language)
	if len(ru) == 0 {
		return nil
	}
	return indexers.SearchAll(withSeriesIDs(ctx, series, season, episode), ru, russianSeasonQuery(series.Title, season), tvCategory)
}

// dailyNameQueries are the by-air-date searches ("Show 2026 12 03") for every
// name a show goes by, so an extra or localized name is searched the same way
// as the main title.
func dailyNameQueries(names []string, airDate string) []string {
	if len(airDate) != 10 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" || seen[strings.ToLower(n)] {
			continue
		}
		seen[strings.ToLower(n)] = true
		out = append(out, n+" "+strings.ReplaceAll(airDate, "-", " "))
	}
	return out
}

// absoluteNameQueries are the same for an anime's absolute episode number.
func absoluteNameQueries(names []string, absolute int) []string {
	if absolute <= 0 {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" || seen[strings.ToLower(n)] {
			continue
		}
		seen[strings.ToLower(n)] = true
		out = append(out, fmt.Sprintf("%s %02d", n, absolute))
	}
	return out
}

// seriesNames are every name a show is searched under: the title, its other
// titles and the extra search names from its custom numbering and names.
func (s *Server) seriesNames(series library.Series) []string {
	names := []string{series.Title}
	names = append(names, series.AltTitles...)
	if c := s.customFor(series); c != nil {
		names = append(names, c.Names...)
	}
	return names
}
