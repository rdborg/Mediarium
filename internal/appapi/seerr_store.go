package appapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func pageParam(r *http.Request) int {
	if v, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && v > 0 {
		return v
	}
	return 1
}

// parseStrictSeerrSeasons parses the "seasons" field of a TV request.
// A missing, empty, or malformed value returns an error rather than
// silently downloading every season.
func parseStrictSeerrSeasons(raw json.RawMessage) ([]int, bool, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, false, errors.New("seasons is required for tv requests")
	}
	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		if strings.EqualFold(strings.TrimSpace(asStr), "all") {
			return nil, true, nil
		}
		return nil, false, errors.New(`seasons must be an array of season numbers or "all"`)
	}
	var asSlice []int
	if err := json.Unmarshal(raw, &asSlice); err != nil {
		return nil, false, errors.New(`seasons must be an array of season numbers or "all"`)
	}
	out := make([]int, 0, len(asSlice))
	for _, sn := range asSlice {
		if sn <= 0 {
			return nil, false, errors.New("season numbers must be positive integers")
		}
		out = append(out, sn)
	}
	if len(out) == 0 {
		return nil, false, errors.New("at least one season number is required")
	}
	return out, false, nil
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("empty body")
	}
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"message": msg, "error": msg})
}

func writeUpstreamError(w http.ResponseWriter, action string, err error) {
	slog.Warn("seerr: upstream request failed", "action", action, "err", err)
	writeError(w, http.StatusBadGateway, "Failed to "+action+". Try again later.")
}
