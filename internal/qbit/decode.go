package qbit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Programs that copy the qBittorrent API do not always send the exact types:
// a whole number with a fraction, a number in quotes, a null. One torrent like
// that must not hide the healthy ones, so a torrent that does not read as
// sent is cleaned up field by field, and one that still does not is left out.
var (
	whole = map[string]bool{"size": true, "num_seeds": true, "dlspeed": true, "upspeed": true, "num_leechs": true,
		"num_complete": true, "num_incomplete": true, "eta": true, "added_on": true, "last_activity": true,
		"downloaded": true, "uploaded": true}
	fractional = map[string]bool{"progress": true, "ratio": true}
	texts      = map[string]bool{"hash": true, "name": true, "state": true, "content_path": true, "save_path": true,
		"tags": true, "category": true}
)

// decodeTorrents reads the answer of torrents/info.
func decodeTorrents(data []byte) ([]Torrent, error) {
	var raws []json.RawMessage
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, fmt.Errorf("the download client sent a torrent list Mediarium couldn't read: %w", err)
	}
	list := make([]Torrent, 0, len(raws))
	for _, raw := range raws {
		var t Torrent
		if err := json.Unmarshal(raw, &t); err != nil {
			fixed, ok := tidyTorrent(raw)
			if !ok || json.Unmarshal(fixed, &t) != nil {
				continue
			}
		}
		list = append(list, t)
	}
	return list, nil
}

// tidyTorrent drops or converts the fields of one torrent that have the wrong type.
func tidyTorrent(raw json.RawMessage) ([]byte, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil || m == nil {
		return nil, false
	}
	for k, v := range m {
		switch {
		case whole[k]:
			if n, ok := wholeNumber(v); ok {
				m[k] = n
			} else {
				delete(m, k)
			}
		case fractional[k]:
			if f, ok := fraction(v); ok {
				m[k] = f
			} else {
				delete(m, k)
			}
		case texts[k]:
			if _, ok := v.(string); !ok {
				delete(m, k)
			}
		}
	}
	out, err := json.Marshal(m)
	return out, err == nil
}

func fraction(v any) (float64, bool) {
	var s string
	switch x := v.(type) {
	case json.Number:
		s = x.String()
	case string:
		s = strings.TrimSpace(x)
	default:
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

func wholeNumber(v any) (int64, bool) {
	if n, ok := v.(json.Number); ok {
		if i, err := n.Int64(); err == nil {
			return i, true
		}
	}
	f, ok := fraction(v)
	if !ok || f < math.MinInt64/2 || f > math.MaxInt64/2 {
		return 0, false
	}
	return int64(f), true
}
