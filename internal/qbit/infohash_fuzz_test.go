package qbit

import (
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
)

// FuzzInfoHash covers the two things an indexer hands over for a torrent: a
// magnet link and a .torrent file. Neither may panic or hang the decoder, and
// the answer is either empty or a 40-character hash.
func FuzzInfoHash(f *testing.F) {
	file, err := bencode.Marshal(map[string]any{
		"announce": "http://t.example/a",
		"info": map[string]any{
			"name": "Movie.2020.1080p", "piece length": 16384, "length": 5,
			"pieces": strings.Repeat("a", 20),
		},
	})
	if err != nil {
		f.Fatal(err)
	}
	f.Add("", file)
	f.Add("", file[:len(file)/2])
	f.Add("", []byte("d4:infod4:name1:aee"))
	f.Add("", []byte(strings.Repeat("d1:a", 5000)))
	f.Add("magnet:?xt=urn:btih:c12fe1c06bba254a9dc9f519b335aa7c1367a88a&dn=A+B", []byte(nil))
	f.Add("MAGNET:?xt=urn:btih:c12fe1c06bba254a9dc9f519b335aa7c1367a88a", []byte(nil))
	f.Add("magnet:?xt=urn:btmh:1220cdd6bd7a5bbd0e0a8d3b41dc1c3e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e", []byte(nil))
	f.Add("magnet:?xt=urn:btih:%zz&dn=%", []byte(nil))
	f.Add("magnet:?xt=urn:btih:", []byte(nil))
	f.Fuzz(func(t *testing.T, magnet string, torrentFile []byte) {
		if h := InfoHash(magnet, torrentFile); h != "" && len(h) != 40 {
			t.Fatalf("InfoHash returned %q", h)
		}
	})
}
