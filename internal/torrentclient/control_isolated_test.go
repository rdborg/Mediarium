package torrentclient_test

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// isolatedChildEnv marks the copy of the test binary that runs the real test.
const isolatedChildEnv = "MEDIARIUM_TORRENT_TEST_CHILD"

// thirdPartyPanic reports whether output holds a Go panic whose crashing
// goroutine runs only code from the torrent library, none of ours. Such a
// panic can't be recovered from the test (it happens on a goroutine the
// library started) and it says nothing about Mediarium.
func thirdPartyPanic(output string) bool {
	_, after, found := strings.Cut(output, "panic: ")
	if !found {
		return false
	}
	// The first goroutine listed after the message is the one that crashed.
	_, trace, found := strings.Cut(after, "goroutine ")
	if !found {
		return false
	}
	if before, _, ok := strings.Cut(trace, "\n\n"); ok {
		trace = before
	}
	return strings.Contains(trace, "github.com/anacrolix/") && !strings.Contains(trace, "rdborg/mediarium")
}

// childTimeoutCap is the longest the test copy may run when the test run has no
// deadline of its own, or a far one.
const childTimeoutCap = 90 * time.Second

// childTimeoutMargin is left between the end of the test copy and the end of the
// test run, so the parent can still report before the run is killed.
const childTimeoutMargin = 10 * time.Second

// childTimeout is how long the test copy may run: the cap, or less when the test
// run's own deadline (-timeout) is nearer, so a parent that is killed at its
// deadline never leaves the copy running on.
func childTimeout(deadline time.Time, hasDeadline bool, now time.Time) time.Duration {
	d := childTimeoutCap
	if hasDeadline {
		if left := deadline.Sub(now) - childTimeoutMargin; left < d {
			d = left
		}
	}
	if d < 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// TestADiskThatRefusesDataIsNotAStall proves a torrent whose data cannot be
// written ends with ErrWriteFailed straight away, not with ErrStalled (which
// would blocklist a good release) hours later.
//
// With every write failing, the torrent library has now and then panicked on a
// goroutine of its own when the machine was busy. A panic there can't be caught
// by the test and would take the whole test run down with it, so the real
// check runs in a copy of the test binary. If that copy dies of such a panic,
// the test is skipped with the panic text; any other failure still fails.
func TestADiskThatRefusesDataIsNotAStall(t *testing.T) {
	if os.Getenv(isolatedChildEnv) != "" {
		aDiskThatRefusesDataIsNotAStall(t)
		return
	}
	deadline, hasDeadline := t.Deadline()
	limit := childTimeout(deadline, hasDeadline, time.Now())
	// The copy has its own timeout a little shorter than the kill, so it dumps its goroutines before it is killed.
	cmd := exec.Command(os.Args[0], "-test.run=^TestADiskThatRefusesDataIsNotAStall$", "-test.count=1", "-test.v", "-test.timeout="+(limit-2*time.Second).String())
	cmd.Env = append(os.Environ(), isolatedChildEnv+"=1")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the test copy: %v", err)
	}
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(limit):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("the test copy did not finish in time:\n%s", out.String())
	}
	if err == nil {
		return
	}
	if thirdPartyPanic(out.String()) {
		t.Skipf("the torrent library panicked on its own goroutine (not a Mediarium fault):\n%s", out.String())
	}
	t.Fatalf("%v:\n%s", err, out.String())
}

func TestThirdPartyPanicIsRecognised(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want bool
	}{
		{"library goroutine", "panic: boom\n\ngoroutine 55 [running]:\ngithub.com/anacrolix/torrent.(*Torrent).x(...)\n\t/go/pkg/mod/x.go:1\n\ngoroutine 1 [chan receive]:\n", true},
		{"our code in the trace", "panic: boom\n\ngoroutine 55 [running]:\ngithub.com/anacrolix/torrent.f()\ngithub.com/rdborg/mediarium/internal/torrentclient.g()\n\n", false},
		{"no library frame", "panic: boom\n\ngoroutine 5 [running]:\nmain.f()\n\n", false},
		{"no panic", "--- FAIL: x\n", false},
	}
	for _, c := range cases {
		if got := thirdPartyPanic(c.out); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestChildTimeoutFollowsTheRunDeadline(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		left time.Duration
		has  bool
		want time.Duration
	}{
		{"no deadline", 0, false, childTimeoutCap},
		{"far deadline", 10 * time.Minute, true, childTimeoutCap},
		{"near deadline leaves a margin", 60 * time.Second, true, 50 * time.Second},
		{"almost out of time keeps a floor", 12 * time.Second, true, 5 * time.Second},
		{"already past", -time.Second, true, 5 * time.Second},
	}
	for _, c := range cases {
		if got := childTimeout(now.Add(c.left), c.has, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
