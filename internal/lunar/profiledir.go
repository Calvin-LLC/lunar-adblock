package lunar

import (
	"os"
	"path/filepath"
)

func ProfileDir() string {
	best, bestScore := "", -1
	for _, c := range profileCandidates() {
		if s := profileEvidence(c); s > bestScore {
			best, bestScore = c, s
		}
	}
	if best != "" {
		return best
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "lunarclient")
	}
	return ""
}

func profileCandidates() []string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return nil
	}
	return []string{
		filepath.Join(appData, "lunarclient"),
		filepath.Join(appData, ".lunarclient"),
		filepath.Join(appData, "Lunar Client"),
	}
}

func profileEvidence(dir string) int {
	n := 0
	if entries, err := os.ReadDir(filepath.Join(dir, "Local Storage", "leveldb")); err == nil {
		n += len(entries)
	}
	if st, err := os.Stat(filepath.Join(dir, "Preferences")); err == nil && st.Size() > 100 {
		n++
	}
	return n
}
