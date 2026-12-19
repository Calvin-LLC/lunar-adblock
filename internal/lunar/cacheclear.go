package lunar

import (
	"fmt"
	"os"
	"path/filepath"
)

func ClearCachedAds(profileDir, exePath string) bool {
	st, err := os.Stat(exePath)
	if err != nil {
		return false
	}
	marker := filepath.Join(os.TempDir(),
		fmt.Sprintf("lunar-adblock-cache-%d-%d.txt", st.ModTime().UnixNano(), st.Size()))
	if _, err := os.Stat(marker); err == nil {
		return false
	}
	for _, dir := range cacheDirs(profileDir) {
		_ = os.RemoveAll(dir)
	}
	_ = os.WriteFile(marker, []byte("cleared\n"), 0o644)
	return true
}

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
		dirs = append(dirs, filepath.Join(p, "Cache"), filepath.Join(p, "Code Cache"))
	}
	return dirs
}
