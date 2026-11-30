package importlists

import "testing"

func TestParseStevenLu(t *testing.T) {
	items, err := ParseStevenLu([]byte(`[{"title":"A","tmdb_id":5,"imdb_id":"tt1"},{"title":"B","tmdb_id":0,"imdb_id":"tt2"},{"title":"C","tmdb_id":7,"imdb_id":""},{"title":"D"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].TMDBID != 5 || items[0].IMDBID != "tt1" || items[1].IMDBID != "tt2" || items[2].TMDBID != 7 || items[2].IMDBID != "" {
		t.Fatalf("items = %+v", items)
	}
	if _, err := ParseStevenLu([]byte(`<html>`)); err == nil {
		t.Fatal("html accepted")
	}
}
