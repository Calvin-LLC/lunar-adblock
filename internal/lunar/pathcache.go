package lunar

import (
	"os"
	"path/filepath"
	"strings"
)

// cacheFile is a short-lived reminder of a user-picked install path.
// Lives under the system temp dir so disk cleanup tools can remove it.
// Never written under %APPDATA% or install folders.
func cacheFile() string {
	return filepath.Join(os.TempDir(), "lunar-adblock-lunar-exe-path.txt")
}

// LoadCachedExe returns a previously saved path if the file still exists.
func LoadCachedExe() string {
	b, err := os.ReadFile(cacheFile())
	if err != nil {
		return ""
	}
	p := strings.TrimSpace(string(b))
	if p == "" {
		return ""
	}
	if st, err := os.Stat(p); err == nil && !st.IsDir() {
		return p
	}
	return ""
}

// SaveCachedExe persists a working Lunar exe path for the next run (temp only).
func SaveCachedExe(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	_ = os.WriteFile(cacheFile(), []byte(path+"\n"), 0o644)
}
