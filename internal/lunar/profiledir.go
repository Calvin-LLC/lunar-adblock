package lunar

import (
	"os"
	"path/filepath"
)

// ProfileDir returns the Chromium profile directory Lunar actually uses.
//
// Chromium 136+ refuses to start the remote-debugging server when no explicit
// --user-data-dir is passed, so the wrapper must hand Lunar its own profile
// dir — never a throwaway copy, which would log the user out.
//
// Lunar picks its profile dir in its own JS (app.setPath), not in any
// documented config, so we score the candidates by real-usage evidence and
// fall back to the dir current builds use.
func ProfileDir() string {
	if p := os.Getenv("LUNAR_PROFILE_DIR"); p != "" {
		return p
	}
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

// profileCandidates are the profile dirs Lunar has used across versions.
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

// profileEvidence scores how much real Lunar usage a directory shows.
// A fresh Chromium profile has a tiny Preferences and ~3 leveldb files;
// a used one accumulates hundreds of leveldb files.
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
