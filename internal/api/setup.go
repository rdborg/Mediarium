package api

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"unicode"
)

// The first-run setup rule.
//
// Until the first administrator exists, whoever reaches the sign-up page
// first becomes the owner. On a home network that is the person who just
// started the container. On a server that is already reachable from the
// internet it could be a stranger, so the sign-up is only open without a
// code to someone on the home network (see httpsec.Proxies.FromHome), and never
// to a connection that came through the container's default gateway, where
// Docker's port forwarder makes a visitor from this computer and one from the
// internet look the same. Anyone
// else needs the one-time setup code Mediarium writes to its log every time
// it starts with no administrator (docker logs mediarium). The code lives only
// in memory, is new on every start and is worthless once the account exists.

// setupState holds the code for this run.
type setupState struct {
	mu   sync.Mutex
	code string
}

// setupCodeAlphabet has no 0/O or 1/I/L, so a code read off a log is hard to
// mistype.
const setupCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// setupCodeLength is 12 characters: about 59 bits, and sign-up attempts are
// rate limited on top.
const setupCodeLength = 12

// newSetupCode makes a code like "K7QM-XR2P-9DHT".
func newSetupCode() string {
	b := make([]byte, setupCodeLength)
	if _, err := rand.Read(b); err != nil {
		panic("api: no randomness for the setup code: " + err.Error())
	}
	var sb strings.Builder
	for i, x := range b {
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}
		// 256 is not a multiple of 31, so the first characters are a hair more
		// likely than the last: irrelevant next to 59 bits.
		sb.WriteByte(setupCodeAlphabet[int(x)%len(setupCodeAlphabet)])
	}
	return sb.String()
}

// setupCode returns this run's code, making it on first use.
func (s *Server) setupCode() string {
	st := &s.security.setup
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.code == "" {
		st.code = newSetupCode()
	}
	return st.code
}

// AnnounceSetup writes the setup code to the log when no administrator exists
// yet. main calls it once at start.
func (s *Server) AnnounceSetup() {
	needed, err := s.Auth.FirstRunNeeded()
	if err != nil || !needed {
		return
	}
	slog.Warn("first-run setup: no administrator account exists yet. Open Mediarium in a browser to create it. "+
		"From another device on the home network no code is needed. From anywhere else (a reverse proxy, or this same computer when Docker or Podman forwards the port) enter the one-time setup code shown here",
		"setup_code", s.setupCode())
}

// adminAPIKeyMin is the shortest MEDIARIUM_ADMIN_API_KEY that is accepted.
// Someone chose this key, so it has to be too long to guess.
const adminAPIKeyMin = 32

// CreateAdminFromEnv makes the first administrator from MEDIARIUM_ADMIN_USERNAME
// and MEDIARIUM_ADMIN_PASSWORD, and gives it MEDIARIUM_ADMIN_API_KEY when that is
// set, so an install can be set up without a browser. It does nothing once an
// account exists. A value that can't be used is named in the log, and the setup
// page stays open as if none were set. main calls it once at start, before the
// server listens.
func (s *Server) CreateAdminFromEnv() {
	// The key is sent in a header, and a header loses the spaces and line breaks
	// around its value on the way in, so a key kept with them (a .env file saved
	// with Windows line endings) could never match what a client sends.
	username, password, key := strings.TrimSpace(s.cfg.AdminUsername), s.cfg.AdminPassword, strings.TrimSpace(s.cfg.AdminAPIKey)
	if username == "" && password == "" && key == "" {
		return
	}
	if needed, err := s.Auth.FirstRunNeeded(); err != nil || !needed {
		return
	}
	problem := checkUsername(username)
	if problem == "" {
		problem = checkPassword(password, "Password")
	}
	if problem == "" && key != "" && len(key) < adminAPIKeyMin {
		problem = fmt.Sprintf("MEDIARIUM_ADMIN_API_KEY needs at least %d characters.", adminAPIKeyMin)
	}
	if problem == "" && strings.ContainsFunc(key, unicode.IsControl) {
		problem = "MEDIARIUM_ADMIN_API_KEY can't hold line breaks or other control characters, because a client could not send it in a header."
	}
	if problem != "" {
		slog.Warn("first-run setup: the MEDIARIUM_ADMIN_ variables were not used", "problem", problem)
		return
	}
	user, err := s.Auth.CreateFirstAdmin(username, password, "", "", "")
	if err != nil {
		slog.Error("first-run setup: could not make the administrator from the MEDIARIUM_ADMIN_ variables", "err", err)
		return
	}
	slog.Info("first-run setup: made the administrator from the MEDIARIUM_ADMIN_ variables", "username", user.Username)
	if key == "" {
		return
	}
	if err := s.Auth.AddAPIKey(user.ID, "MEDIARIUM_ADMIN_API_KEY", key); err != nil {
		slog.Error("first-run setup: could not save MEDIARIUM_ADMIN_API_KEY", "err", err)
	}
}

// setupNeedsCode reports whether the caller must give the setup code to create
// the first administrator.
func (s *Server) setupNeedsCode(r *http.Request) bool {
	return !s.sec().proxies.FromHome(r)
}

// setupCodeMatches compares what was typed with the code, ignoring case,
// spaces and dashes.
func (s *Server) setupCodeMatches(given string) bool {
	norm := func(v string) string {
		v = strings.ToUpper(v)
		return strings.NewReplacer("-", "", " ", "", "\t", "").Replace(v)
	}
	want := norm(s.setupCode())
	got := norm(given)
	if len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
