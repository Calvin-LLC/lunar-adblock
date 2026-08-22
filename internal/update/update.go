// Package update keeps the wrapper current: it checks GitHub Releases for a
// newer binary and swaps itself in, and it fetches the remote ad-domain
// blocklist so new ad networks are blocked without rebuilding.
//
// Everything is fail-soft: any error (offline, rate limit, private repo,
// corrupt download) means "run with what we have".
package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// releaseURL is the GitHub API endpoint for the latest release.
func releaseURL() string {
	return "https://api.github.com/repos/Calvin-LLC/lunar-adblock/releases/latest"
}

// assetURL is where the release's Windows binary is downloaded from.
func assetURL(tag, name string) string {
	return "https://github.com/Calvin-LLC/lunar-adblock/releases/download/" + tag + "/" + name
}

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		Size int    `json:"size"`
	} `json:"assets"`
}

// Check updates the running binary to the latest GitHub release when one is
// newer. It returns true when the current process should exit (the swap
// helper will relaunch it). A "dev" build never updates itself.
func Check(current string) (bool, error) {
	if current == "" || current == "dev" {
		return false, nil
	}

	exePath, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(exePath), "lunar-adblock.exe") {
		return false, nil // dev runs (go run) use a temp path; never swap those
	}
	if !dirWritable(filepath.Dir(exePath)) {
		fmt.Println("update: exe folder is read-only; keeping current version")
		return false, nil
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(releaseURL())
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("release check: HTTP %s", resp.Status)
	}

	var rel release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return false, err
	}
	if !newerThan(rel.TagName, current) {
		return false, nil
	}

	var assetName string
	for _, a := range rel.Assets {
		if a.Name == "lunar-adblock.exe" && a.Size > 1<<20 {
			assetName = a.Name
			break
		}
	}
	if assetName == "" {
		return false, fmt.Errorf("release %s has no lunar-adblock.exe asset", rel.TagName)
	}

	newPath := exePath + ".new"
	fmt.Printf("update: %s -> %s\n", current, rel.TagName)
	if err := download(client, assetURL(rel.TagName, assetName), newPath); err != nil {
		return false, err
	}

	// Remember the original args so the relaunched process behaves the same.
	argsFile := exePath + ".args"
	if err := writeJSON(argsFile, os.Args[1:]); err != nil {
		return false, err
	}

	if err := spawnSwapper(os.Getpid(), exePath, argsFile); err != nil {
		return false, err
	}
	return true, nil
}

// newerThan reports whether tag "a" is a higher semver than "b" ("v" prefix
// optional, missing parts are 0). Unparseable versions compare as equal.
func newerThan(a, b string) bool {
	ma, oka := parseVer(a)
	mb, okb := parseVer(b)
	if !oka || !okb {
		return false
	}
	for i := 0; i < 3; i++ {
		if ma[i] != mb[i] {
			return ma[i] > mb[i]
		}
	}
	return false
}

func parseVer(s string) ([3]int, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return [3]int{}, false
	}
	var v [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		v[i] = n
	}
	return v, true
}

// download streams url to path, verifying it looks like a Windows binary.
func download(client *http.Client, url, path string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: HTTP %s", resp.Status)
	}
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, resp.Body); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	st, err := os.Stat(tmp)
	if err != nil || st.Size() < 1<<20 {
		return fmt.Errorf("download: suspicious size %v", st)
	}
	f, err := os.Open(tmp)
	if err != nil {
		return err
	}
	magic := make([]byte, 2)
	_, _ = io.ReadFull(f, magic)
	f.Close()
	if string(magic) != "MZ" {
		return fmt.Errorf("download: not a Windows executable")
	}
	return os.Rename(tmp, path)
}

// dirWritable probes whether files can be created in dir.
func dirWritable(dir string) bool {
	probe, err := os.CreateTemp(dir, "lunar-adblock-write-test-*")
	if err != nil {
		return false
	}
	probe.Close()
	os.Remove(probe.Name())
	return true
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// spawnSwapper detaches a PowerShell process that waits for us to exit, then
// swaps the new binary into place and relaunches with the original args.
// PowerShell (not the new exe) does the file moves because Windows locks a
// running executable against rename.
func spawnSwapper(pid int, exePath, argsFile string) error {
	esc := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
	script := fmt.Sprintf(`
$target = %d
while (Get-Process -Id $target -ErrorAction SilentlyContinue) { Start-Sleep -Milliseconds 200 }
$exe = '%s'
$old = $exe + '.old'
Remove-Item -Force $old -ErrorAction SilentlyContinue
Move-Item -Force $exe $old
Move-Item -Force ($exe + '.new') $exe
$argList = @((Get-Content '%s' -Raw | ConvertFrom-Json) | ForEach-Object { '"' + $_ + '"' })
if ($argList.Count -gt 0) {
  Start-Process -FilePath $exe -WorkingDirectory (Split-Path $exe) -ArgumentList $argList
} else {
  Start-Process -FilePath $exe -WorkingDirectory (Split-Path $exe)
}
`, pid, esc(exePath), esc(argsFile))

	return exec.Command(
		"powershell.exe",
		"-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-Command", script,
	).Start()
}
