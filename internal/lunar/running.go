package lunar

import (
	"os/exec"
	"strings"
)

// FindRunningPath returns the full path of a live Lunar Client.exe, if any.
// Useful when the install is non-standard but the app is (or was) running —
// works on any machine without hardcoding drive letters.
func FindRunningPath() string {
	// PowerShell is available on supported Windows versions Lunar runs on.
	// Path is the main module path for that process.
	ps := `Get-Process -Name 'Lunar Client' -ErrorAction SilentlyContinue | ` +
		`Select-Object -ExpandProperty Path -First 1`
	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps).Output()
	if err != nil {
		return ""
	}
	p := strings.TrimSpace(string(out))
	if p == "" || !fileExists(p) {
		return ""
	}
	return p
}
