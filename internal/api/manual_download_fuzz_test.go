package api

import (
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
)

// FuzzInspectRelease is what the "add a download by hand" box does with an
// uploaded file: an NZB (XML) or a .torrent (bencode) from anyone. It must
// answer or refuse, never panic or hang.
func FuzzInspectRelease(f *testing.F) {
	torrent, err := bencode.Marshal(map[string]any{
		"info": map[string]any{
			"name": "Movie.2020.1080p", "piece length": 16384,
			"files":  []any{map[string]any{"length": 5, "path": []any{"a", "b.mkv"}}},
			"pieces": strings.Repeat("a", 20),
		},
	})
	if err != nil {
		f.Fatal(err)
	}
	f.Add(torrent)
	f.Add(torrent[:len(torrent)/2])
	f.Add([]byte(`<?xml version="1.0"?><nzb xmlns="http://www.newzbin.com/DTD/2003/nzb"><file poster="a" date="1" subject="x &quot;a.mkv&quot; (1/1)"><groups><group>alt.binaries.x</group></groups><segments><segment bytes="100" number="1">id@x</segment></segments></file></nzb>`))
	f.Add([]byte("<nzb><file><segments><segment bytes=\"-5\" number=\"0\"></segment></segments></file></nzb>"))
	f.Add([]byte("\xef\xbb\xbf  <!DOCTYPE x [<!ENTITY a \"aaaa\">]><nzb>&a;&a;</nzb>"))
	f.Add([]byte("d4:infod5:filesld6:lengthi-1e4:pathl0:eeee"))
	f.Add([]byte(strings.Repeat("d1:a", 4000)))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = inspectRelease(data)
	})
}
