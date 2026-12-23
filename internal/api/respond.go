package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rdborg/mediarium/internal/logbuf"
	"github.com/rdborg/mediarium/internal/plainerror"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil && !errors.Is(err, http.ErrHandlerTimeout) { // a late reply to a page that was already told the app is busy
		log.Printf("api: encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	if status >= http.StatusInternalServerError {
		// Most server errors arrive here as a raw err.Error(). The page shows
		// this text, so raw network and database wording is swapped for a
		// sentence; the original goes to the log (scrubbed of keys).
		if plain, changed := plainerror.ForResponse(message); changed {
			log.Printf("api: server error shown as %q: %s", plain, logbuf.Scrub(message))
			message = plain
		}
	}
	body := map[string]string{"error": message}
	if code := errorCodeFor(message); code != "" {
		body["code"] = code
	}
	writeJSON(w, status, body)
}

// maxJSONBody is the largest JSON request body any endpoint accepts. Real
// requests are a few KB; the cap stops one huge body from eating memory.
const maxJSONBody = 8 << 20

// decodeJSON reads the request body as JSON. A request without any body (an
// internal call, a test) counts as an empty body and gives io.EOF, the same
// as an empty one, instead of crashing.
func decodeJSON(r *http.Request, v any) error {
	if r.Body == nil || r.Body == http.NoBody {
		return io.EOF
	}
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxJSONBody)).Decode(v)
}

// decodeJSONKept is decodeJSON that also hands back the body, for a handler
// that has to tell a field that was left out from one sent empty.
func decodeJSONKept(r *http.Request, v any) ([]byte, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return nil, io.EOF
	}
	defer r.Body.Close()
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxJSONBody))
	if err != nil {
		return nil, err
	}
	return body, json.NewDecoder(bytes.NewReader(body)).Decode(v)
}

// problemText turns a wrapped error such as "invalid quality profile: name
// must be 1-64 characters" into the sentence a person should read: the part
// after the sentinel's own text, starting with a capital and ending with a
// full stop.
func problemText(err, sentinel error) string {
	text := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if text == "" {
		return err.Error()
	}
	r, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToUpper(r)) + text[size:]
	if !strings.HasSuffix(text, ".") {
		text += "."
	}
	return text
}
