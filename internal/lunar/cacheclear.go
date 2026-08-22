package lunar

import (
	"fmt"
	"os"
	"path/filepath"
)

// ClearCachedAds wipes Lunar's HTTP caches once per Lunar build so ad
// creatives and campaign data cached before the network block existed cannot
// resurrect. Login and settings live in Local Storage / leveldb and are
// untouched. Returns true when caches were cleared.
func ClearCachedAds(profileDir, exePath string) bool {
	st, err := os.Stat(exePath)
	if err != nil {
		return false
	}
	marker := filepath.Join(os.TempDir(),
		fmt.Sprintf("lunar-adblock-cache-%d-%d.txt", st.ModTime().UnixNano(), st.Size()))
	if _, err := os.Stat(marker); err == nil {
		return false // already cleared for this Lunar build
	}
	for _, dir := range cacheDirs(profileDir) {
		_ = os.RemoveAll(dir)
	}
	_ = os.WriteFile(marker, []byte("cleared\n"), 0o644)
	return true
}

// cacheDirs returns every HTTP/JS cache directory under the profile,
// including the Overwolf (owepm) partition caches.
func cacheDirs(profileDir string) []string {
	dirs := []string{
		filepath.Join(profileDir, "Cache"),
		filepath.Join(profileDir, "Code Cache"),
	}
	partitions, err := filepath.Glob(filepath.Join(profileDir, "Partitions", "*"))
	if err != nil {
		return dirs
	}
	for _, p := range partitions {
		dirs = append(dirs,
			filepath.Join(p, "Cache"),
			filepath.Join(p, "Code Cache"))
	}
	return dirs
}
