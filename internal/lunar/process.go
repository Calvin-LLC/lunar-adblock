// Package lunar locates and controls the Lunar Client process on Windows.
package lunar

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ProcessName is the Windows image name for tasklist/taskkill.
const ProcessName = "Lunar Client.exe"

// FindExe returns the path to Lunar Client.exe.
//
// Search order:
//  1. explicit path (caller / LUNAR_EXE)
//  2. %LOCALAPPDATA%\Programs\Lunar Client\
//  3. %ProgramFiles%\Lunar Client\ and %ProgramFiles(x86)%\...
//  4. shallow scan under %LOCALAPPDATA%\Programs (custom install folders)
func FindExe(explicit string) (string, error) {
	var candidates []string

	if explicit != "" {
		candidates = append(candidates, explicit)
	}

	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidates = append(candidates,
			filepath.Join(local, "Programs", "Lunar Client", ProcessName),
			filepath.Join(local, "Lunar Client", ProcessName),
		)
	}

	// Prefer env-based Program Files so non-C: system drives still work.
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if base := os.Getenv(env); base != "" {
			candidates = append(candidates, filepath.Join(base, "Lunar Client", ProcessName))
		}
	}

	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}

	// Last resort: look one level under %LOCALAPPDATA%\Programs\* for the exe.
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		programs := filepath.Join(local, "Programs")
		if entries, err := os.ReadDir(programs); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				p := filepath.Join(programs, e.Name(), ProcessName)
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					return p, nil
				}
			}
		}
	}

	return "", fmt.Errorf(
		"%s not found — install Lunar Client or set LUNAR_EXE to the full path",
		ProcessName,
	)
}

// StopAll force-kills the Electron process tree by image name.
// Needed so we can relaunch with our CDP flags; an already-running instance
// without debugging would leave us nothing to attach to.
func StopAll() {
	// /T kills child processes; /F forces. Ignore errors if nothing is running.
	_ = exec.Command("taskkill", "/F", "/T", "/IM", ProcessName).Run()
	// Brief settle so file locks / ports drop on slow disks / AV.
	time.Sleep(1500 * time.Millisecond)
}

// Running reports whether any Lunar Client.exe is in the process list.
func Running() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+ProcessName, "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), ProcessName)
}

// Start launches Lunar with Chromium remote-debugging enabled on port.
// Extra args are appended after the CDP flags (passthrough for the user).
// Working directory is set to the exe directory so relative resource loads work
// for non-standard installs.
func Start(exe string, cdpPort int, extraArgs []string) (*exec.Cmd, error) {
	args := append([]string{
		fmt.Sprintf("--remote-debugging-port=%d", cdpPort),
		"--remote-allow-origins=*", // recent Chromium requires this for non-browser CDP clients
	}, extraArgs...)

	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start Lunar: %w", err)
	}
	return cmd, nil
}
