package lunar

import "os"

// ResolveExe finds Lunar Client.exe: running process, temp cache, common
// install paths, then a Windows file-open dialog.
func ResolveExe() (string, error) {
	if running := FindRunningPath(); running != "" {
		SaveCachedExe(running)
		return running, nil
	}

	if cached := LoadCachedExe(); cached != "" {
		return cached, nil
	}

	if found, err := FindExe(); err == nil {
		SaveCachedExe(found)
		return found, nil
	}

	picked, err := PickExe()
	if err != nil {
		return "", err
	}
	SaveCachedExe(picked)
	return picked, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
