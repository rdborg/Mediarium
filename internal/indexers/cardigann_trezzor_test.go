package indexers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCardigannTrezzorTest runs the connection test against a site shaped like
// the TreZzoR definition (#247): the sign-in works, the results page has rows.
func TestCardigannTrezzorTest(t *testing.T) {
	const page = `<html><body><a href="logout.php">out</a><table>
<tr><th>x</th></tr>
<tr class="torrenty_lista"><td><a href="torrents.php?onlycat=31"><img></a></td>
<td><a href="details.php?slug=abc" title="Zobrazit detaily: Some Movie 2024 1080p"><b>Some Movie 2024 1080p</b></a> <a href="download.php?slug=abc">dl</a></td>
<td>x</td><td>y</td><td>z</td><td>31/10/2026 20:15</td><td>1.5 GB</td><td><a>12</a></td><td><a>3</a></td><td>44</td></tr>
<tr class="torrenty_lista"><td><a href="torrents.php?onlycat=14"><img></a></td>
<td><a href="details.php?slug=def" title="Zobrazit detaily: Some Game"><b>Some Game</b></a> <a href="download.php?slug=def">dl</a></td>
<td>x</td><td>y</td><td>z</td><td>31/10/2026 20:15</td><td>9 GB</td><td><a>2</a></td><td><a>1</a></td><td>4</td></tr>
</table></body></html>`
	onlyGame := `<a href="logout.php">out</a><table><tr class="torrenty_lista"><td><a href="torrents.php?onlycat=14"></a></td>
<td><a href="details.php?slug=def" title="Zobrazit detaily: Some Game"><b>Some Game</b></a> <a href="download.php?slug=def">dl</a></td>
<td>x</td><td>y</td><td>z</td><td>31/10/2026 20:15</td><td>9 GB</td><td><a>2</a></td><td><a>1</a></td><td>4</td></tr></table>`
	for name, tc := range map[string]struct {
		body string
		want int
	}{
		"movie and game row":      {page, 1},
		"only a game in the list": {onlyGame, 1},
		"empty page":              {`<a href="logout.php">out</a>`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/prihlasenie.php", "/index.php", "/torrents.php":
					io.WriteString(w, tc.body)
				}
			}))
			defer srv.Close()
			m := fixtureManager(t, "trezzor")
			inst := Instance{ID: 3, Name: "TreZzoR", Kind: KindCardigann, DefinitionID: "trezzor", BaseURL: srv.URL,
				Settings: map[string]string{"username": "u", "password": "p"}}
			res, err := m.Test(context.Background(), inst)
			if err != nil {
				t.Fatal(err)
			}
			if res.Releases != tc.want {
				t.Errorf("releases = %d, want %d", res.Releases, tc.want)
			}
		})
	}
}
