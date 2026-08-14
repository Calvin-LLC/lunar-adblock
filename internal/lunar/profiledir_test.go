package lunar

import (
	"os"
	"path/filepath"
	"testing"
)

// TestProfileEvidence_usedOutscoresFresh checks that the evidence heuristic
// ranks a real Lunar profile (many leveldb files) above a fresh Chromium
// profile (tiny Preferences, empty leveldb).
func TestProfileEvidence_usedOutscoresFresh(t *testing.T) {
	fresh := t.TempDir()
	if err := os.WriteFile(filepath.Join(fresh, "Preferences"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	used := t.TempDir()
	ldb := filepath.Join(used, "Local Storage", "leveldb")
	if err := os.MkdirAll(ldb, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if err := os.WriteFile(filepath.Join(ldb, "00000"+string(rune('a'+i))+".ldb"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if got := profileEvidence(t.TempDir()); got != 0 {
		t.Fatalf("empty dir scored %d, want 0", got)
	}
	if usedScore, freshScore := profileEvidence(used), profileEvidence(fresh); usedScore <= freshScore {
		t.Fatalf("used dir (%d) should outscore fresh dir (%d)", usedScore, freshScore)
	}
}

func TestProfileDir_envOverride(t *testing.T) {
	old, had := os.LookupEnv("LUNAR_PROFILE_DIR")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("LUNAR_PROFILE_DIR", old)
		} else {
			_ = os.Unsetenv("LUNAR_PROFILE_DIR")
		}
	})
	_ = os.Setenv("LUNAR_PROFILE_DIR", `C:\custom\profile`)
	if got := ProfileDir(); got != `C:\custom\profile` {
		t.Fatalf("ProfileDir() = %q, want env override", got)
	}
}
