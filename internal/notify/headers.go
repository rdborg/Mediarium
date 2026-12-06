package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Custom HTTP headers of a webhook target (issue #243). They usually carry a
// token (Authorization: Bearer ...), so the whole list is one secret field,
// "headers": a JSON list of {name, value} stored encrypted next to the URL. The
// API only ever shows the names. No message below holds a value.

const (
	maxHeaders        = 10
	maxHeaderNameLen  = 100
	maxHeaderValueLen = 2048
)

// Header is one custom header of a webhook.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// refusedHeaders are headers Mediarium sets itself or that belong to one
// connection (hop-by-hop), so a copy from the user would break the request.
var refusedHeaders = map[string]bool{
	"host": true, "content-length": true, "transfer-encoding": true, "connection": true,
	"content-type": true, "keep-alive": true, "te": true, "trailer": true, "upgrade": true,
	"proxy-authenticate": true, "proxy-authorization": true,
}

// ParseHeaders reads the stored or submitted JSON list. An empty string is no
// headers. Names are trimmed. Nothing is validated here (see ValidateHeaders).
func ParseHeaders(raw string) ([]Header, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var list []Header
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, errors.New("The custom headers could not be read. Reload the page and try again.")
	}
	for i := range list {
		list[i].Name = strings.TrimSpace(list[i].Name)
	}
	return list, nil
}

// EncodeHeaders is the JSON form of a list; "[]" for none, so an emptied list
// replaces the saved one instead of keeping it.
func EncodeHeaders(list []Header) string {
	if list == nil {
		list = []Header{}
	}
	b, _ := json.Marshal(list)
	return string(b)
}

// validHeaderName reports whether s is an RFC 9110 token.
func validHeaderName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// ValidateHeaders returns a sentence a person can act on, or nil. It names a
// header by its name and never repeats a value.
func ValidateHeaders(list []Header) error {
	if len(list) > maxHeaders {
		return fmt.Errorf("Add at most %d custom headers.", maxHeaders)
	}
	seen := map[string]bool{}
	for _, h := range list {
		if h.Name == "" {
			return errors.New("A custom header has no name. Fill in the name or remove the header.")
		}
		if len(h.Name) > maxHeaderNameLen || !validHeaderName(h.Name) {
			return fmt.Errorf("%q isn't a valid header name. Use letters, numbers and dashes, like Authorization or X-Api-Key.", clipPlain(h.Name, 40))
		}
		low := strings.ToLower(h.Name)
		if refusedHeaders[low] {
			return fmt.Errorf("Mediarium sets the %s header itself, so it can't be added here.", h.Name)
		}
		if seen[low] {
			return fmt.Errorf("The header %s is in the list twice.", h.Name)
		}
		seen[low] = true
		if h.Value == "" {
			return fmt.Errorf("The header %s has no value. Type the value, or remove the header.", h.Name)
		}
		if len(h.Value) > maxHeaderValueLen {
			return fmt.Errorf("The value of the header %s is too long (the limit is %d characters).", h.Name, maxHeaderValueLen)
		}
		for _, r := range h.Value {
			if r == '\r' || r == '\n' || r == 0 || (r < 0x20 && r != '\t') || r == 0x7f {
				return fmt.Errorf("The value of the header %s can't contain line breaks or control characters.", h.Name)
			}
		}
	}
	return nil
}

// HeaderNames lists the names in a stored or submitted list.
func HeaderNames(raw string) []string {
	list, _ := ParseHeaders(raw)
	var out []string
	for _, h := range list {
		if h.Name != "" {
			out = append(out, h.Name)
		}
	}
	return out
}

// HeaderValues lists the values, for blanking them out of a log.
func HeaderValues(raw string) []string {
	list, _ := ParseHeaders(raw)
	var out []string
	for _, h := range list {
		if h.Value != "" {
			out = append(out, h.Value)
		}
	}
	return out
}

// MergeHeaders fills a blank value in the submitted list from the saved list,
// by header name (not case sensitive): the edit form never gets the values back,
// so a blank one means "keep the saved one". A list that can't be read is
// returned as it is, for Validate to turn down.
func MergeHeaders(submitted, saved string) string {
	list, err := ParseHeaders(submitted)
	if err != nil || list == nil {
		return submitted
	}
	old, _ := ParseHeaders(saved)
	keep := map[string]string{}
	for _, h := range old {
		keep[strings.ToLower(h.Name)] = h.Value
	}
	for i := range list {
		if list[i].Value == "" {
			list[i].Value = keep[strings.ToLower(list[i].Name)]
		}
	}
	return EncodeHeaders(list)
}

// HeadersKeptFrom reports whether the submitted list relies on a saved value
// (a blank value whose name is saved), so a changed address can be refused.
func HeadersKeptFrom(submitted, saved string) bool {
	list, err := ParseHeaders(submitted)
	if err != nil {
		return false
	}
	old, _ := ParseHeaders(saved)
	have := map[string]bool{}
	for _, h := range old {
		have[strings.ToLower(h.Name)] = h.Value != ""
	}
	for _, h := range list {
		if h.Value == "" && have[strings.ToLower(h.Name)] {
			return true
		}
	}
	return false
}

// headerMap is the list as the sender wants it.
func headerMap(list []Header) map[string]string {
	if len(list) == 0 {
		return nil
	}
	m := make(map[string]string, len(list))
	for _, h := range list {
		m[h.Name] = h.Value
	}
	return m
}
