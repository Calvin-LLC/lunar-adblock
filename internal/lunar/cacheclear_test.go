package lunar

import (
	"os"
	"path/filepath"
	"testing"
)

// TestClearCachedAds_clearsOncePerBuild checks that the cache is wiped on the
// first run for a given exe and skipped on later runs (same marker).
func TestClearCachedAds_clearsOncePerBuild(t *testing.T) {
	profile := t.TempDir()
	cache := filepath.Join(profile, "Cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "ad.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), "Lunar Client.exe")
	if err := os.WriteFile(exe, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !ClearCachedAds(profile, exe) {
		t.Fatal("first call should clear the cache")
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("cache dir should be removed, err=%v", err)
	}
	if ClearCachedAds(profile, exe) {
		t.Fatal("second call should be a no-op (same build)")
	}
	// Touching the exe (a Lunar update) clears again.
	old := exe + ".old"
	_ = os.Rename(exe, old)
	if err := os.WriteFile(exe, []byte("MZ2"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(old)
	if !ClearCachedAds(profile, exe) {
		t.Fatal("changed exe should clear again")
	}
}
