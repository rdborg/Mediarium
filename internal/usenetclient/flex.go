package usenetclient

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// Programs that copy SABnzbd's API do not always send the type SABnzbd does: a
// number where SABnzbd writes text, text where it writes a number, a null. These
// two types read either, so one odd field does not make the whole list unreadable.

// flexText reads a text, a number or null as text.
type flexText string

func (f *flexText) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	var s string
	switch {
	case len(b) == 0 || string(b) == "null":
	case b[0] == '"':
		if err := json.Unmarshal(b, &s); err != nil {
			return nil
		}
	case b[0] == '-' || (b[0] >= '0' && b[0] <= '9'):
		s = string(b)
	}
	*f = flexText(s)
	return nil
}

// flexNumber reads a number, a number in quotes or null as a whole number.
type flexNumber int64

func (f *flexNumber) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	s := strings.Trim(string(b), `"`)
	if n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
		*f = flexNumber(n)
	} else if x, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && x > -1e18 && x < 1e18 {
		*f = flexNumber(int64(x))
	} else {
		*f = 0
	}
	return nil
}
