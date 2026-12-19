package lunar

import (
	"os"
	"path/filepath"
	"strings"
)

func cacheFile() string {
	return filepath.Join(os.TempDir(), "lunar-adblock-lunar-exe-path.txt")
}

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

func SaveCachedExe(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	_ = os.WriteFile(cacheFile(), []byte(path+"\n"), 0o644)
}
