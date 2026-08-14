// Package lunar locates and controls the Lunar Client process on Windows.
package lunar

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	if explicit != "" {
		cleaned := filepath.Clean(explicit)
		if st, err := os.Stat(cleaned); err == nil && !st.IsDir() {
			return cleaned, nil
		}
		return "", fmt.Errorf("explicit Lunar Client path does not exist: %s", explicit)
	}

	var candidates []string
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

	return "", fmt.Errorf("%s not found - install Lunar Client or set LUNAR_EXE to the full path", ProcessName)
}

// StopAll force-kills the Electron process tree by image name.
// Needed so we can relaunch with our CDP flags; an already-running instance
// without debugging would leave us nothing to attach to.
func StopAll() error {
	if !Running() {
		return nil
	}

	// /T kills child processes; /F forces. The wrapper owns the relaunch, so
	// starting before the old tree is gone can attach to the wrong CDP server.
	if err := exec.Command("taskkill", "/F", "/T", "/IM", ProcessName).Run(); err != nil && Running() {
		return fmt.Errorf("stop running %s: %w", ProcessName, err)
	}

	deadline := time.Now().Add(10 * time.Second)
	for Running() && time.Now().Before(deadline) {
		time.Sleep(250 * time.Millisecond)
	}
	if Running() {
		return fmt.Errorf("timed out waiting for %s to exit", ProcessName)
	}
	return nil
}

// Running reports whether any Lunar Client.exe is in the process list.
func Running() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+ProcessName, "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}

	reader := csv.NewReader(strings.NewReader(string(out)))
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return false
		}
		if err != nil || len(record) < 2 {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(record[0]), ProcessName) {
			continue
		}
		// A CSV record with a valid PID is a real process row. This avoids
		// matching localized tasklist status text or a similarly named image.
		if _, err := strconv.ParseUint(strings.TrimSpace(record[1]), 10, 32); err == nil {
			return true
		}
	}
}

// Start launches Lunar with Chromium remote-debugging enabled on port.
// Extra args are passed through before the wrapper-owned CDP flags.
// Working directory is set to the exe directory so relative resource loads work
// for non-standard installs.
func Start(exe string, cdpPort int, extraArgs []string) (*exec.Cmd, error) {
	if cdpPort < 1 || cdpPort > 65535 {
		return nil, fmt.Errorf("CDP port must be between 1 and 65535 (got %d)", cdpPort)
	}

	// Keep the CDP listener loopback-only and prevent passthrough args from
	// silently overriding the port or bind address.
	args := append([]string{}, extraArgs...)
	args = append(args,
		fmt.Sprintf("--remote-debugging-port=%d", cdpPort),
		"--remote-debugging-address=127.0.0.1",
		"--remote-allow-origins=*")

	// Chromium 136+ disables remote debugging when no explicit --user-data-dir
	// is passed (Lunar 3.7.x ships Chromium 142, so the CDP flags were being
	// silently dropped). Hand Lunar its own profile so debugging comes up
	// without logging the user out.
	if udd := ProfileDir(); udd != "" {
		args = append(args, "--user-data-dir="+udd)
	}

	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start Lunar: %w", err)
	}
	return cmd, nil
}
