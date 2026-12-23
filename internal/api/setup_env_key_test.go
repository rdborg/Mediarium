package api_test

import (
	"net/http"
	"testing"
)

// A key saved with spaces or a line break around it (a .env file with Windows
// line endings) is used without them, the way a header arrives.
func TestAdminKeyFromEnvIsTrimmed(t *testing.T) {
	for _, padded := range []string{envKey + "\r\n", "  " + envKey + " ", "\t" + envKey + "\n"} {
		base, stop := startWith(t, t.TempDir(), "ryan", "correct-horse-battery", padded)
		if got := statusWithKey(t, base, envKey); got != http.StatusOK {
			t.Errorf("key %q: the trimmed key answered %d", padded, got)
		}
		stop()
	}
}

func TestAdminKeyWithAControlCharacterIsRefused(t *testing.T) {
	base, stop := startWith(t, t.TempDir(), "ryan", "correct-horse-battery", envKey+"\nsecond-line-of-a-file")
	defer stop()
	if needed, _ := setupStatus(t, base, nil); !needed {
		t.Fatal("an account was made with a key that cannot be sent")
	}
}
