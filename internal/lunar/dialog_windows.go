package lunar

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// PickExe opens a native Windows "Open File" dialog so the user can point
// at Lunar Client.exe when auto-detect fails.
//
// Uses WinForms via PowerShell (-STA). That ships with Windows and needs no
// extra Go/C dependencies; the dialog is a real OS file picker, not a console prompt.
func PickExe() (string, error) {
	initial := ""
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		cand := filepath.Join(local, "Programs", "Lunar Client")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			initial = cand
		} else {
			initial = filepath.Join(local, "Programs")
		}
	}

	// Escape single quotes for PowerShell single-quoted string.
	esc := func(s string) string {
		return strings.ReplaceAll(s, "'", "''")
	}

	// PowerShell script prints only the selected path on success (exit 0),
	// or exits 1 if the user cancels.
	ps := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms | Out-Null
$d = New-Object System.Windows.Forms.OpenFileDialog
$d.Title = 'Select Lunar Client.exe'
$d.Filter = 'Lunar Client|Lunar Client.exe|Executables (*.exe)|*.exe|All files (*.*)|*.*'
$d.FileName = 'Lunar Client.exe'
$d.CheckFileExists = $true
$d.Multiselect = $false
$init = '%s'
if ($init -and (Test-Path -LiteralPath $init)) { $d.InitialDirectory = $init }
$r = $d.ShowDialog()
if ($r -ne [System.Windows.Forms.DialogResult]::OK) { exit 1 }
[Console]::Out.Write($d.FileName)
`, esc(initial))

	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-STA", // WinForms requires a single-threaded apartment
		"-ExecutionPolicy", "Bypass",
		"-Command", ps,
	)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("file picker cancelled or failed")
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return "", fmt.Errorf("file picker returned no path")
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		return "", fmt.Errorf("selected path is not a file: %s", path)
	}
	return path, nil
}
