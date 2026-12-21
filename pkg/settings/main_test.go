package settings

import (
	"os"
	"testing"
)

// TestMain pins the locale to en_US so translated messages stay deterministic
// regardless of the developer's LANG environment.
func TestMain(m *testing.M) {
	os.Setenv("LANG", "en_US.UTF-8")
	os.Setenv("LC_ALL", "en_US.UTF-8")
	os.Setenv("LC_MESSAGES", "en_US.UTF-8")
	os.Exit(m.Run())
}
