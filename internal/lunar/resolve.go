package lunar

import (
	"fmt"
	"os"
	"path/filepath"
)

// ResolveExe finds Lunar Client.exe using, in order:
//  1. explicit path (LUNAR_EXE) if it still exists
//  2. path from a currently running Lunar process
//  3. last user-picked path in %TEMP% (optional cache)
//  4. common install locations (FindExe)
//  5. Windows file-open dialog (then cache under %TEMP%)
//
// Nothing here is machine-specific beyond env vars Windows provides.
func ResolveExe(explicit string) (string, error) {
	if explicit != "" {
		cleaned := filepath.Clean(explicit)
		if !fileExists(cleaned) {
			return "", fmt.Errorf("LUNAR_EXE does not point to a file: %s", cleaned)
		}
		SaveCachedExe(cleaned)
		return cleaned, nil
	}

	if running := FindRunningPath(); running != "" {
		SaveCachedExe(running)
		return running, nil
	}

	if cached := LoadCachedExe(); cached != "" {
		return cached, nil
	}

	if found, err := FindExe(""); err == nil {
		SaveCachedExe(found)
		return found, nil
	}

	picked, err := PickExe()
	if err != nil {
		return "", fmt.Errorf("%w\n(or set LUNAR_EXE to the full path of Lunar Client.exe)", err)
	}
	SaveCachedExe(picked)
	return picked, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
