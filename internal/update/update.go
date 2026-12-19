package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		Size int    `json:"size"`
	} `json:"assets"`
}

func releaseURL() string {
	return "https://api.github.com/repos/Calvin-LLC/lunar-adblock/releases/latest"
}

func assetURL(tag, name string) string {
	return "https://github.com/Calvin-LLC/lunar-adblock/releases/download/" + tag + "/" + name
}

func Check(current string) (bool, error) {
	if current == "" || current == "dev" {
		return false, nil
	}

	exePath, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(exePath), "lunar-adblock.exe") {
		return false, nil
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

	argsFile := exePath + ".args"
	if err := writeJSON(argsFile, os.Args[1:]); err != nil {
		return false, err
	}

	if err := spawnSwapper(os.Getpid(), exePath, argsFile); err != nil {
		return false, err
	}
	return true, nil
}

func newerThan(a, b string) bool {
	va, vb := normalizeSemver(a), normalizeSemver(b)
	if !semver.IsValid(va) || !semver.IsValid(vb) {
		return false
	}
	return semver.Compare(va, vb) > 0
}

func normalizeSemver(s string) string {
	s = strings.TrimSpace(s)
	if s != "" && !strings.HasPrefix(s, "v") {
		return "v" + s
	}
	return s
}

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
	if _, err := io.ReadFull(f, magic); err != nil {
		f.Close()
		return fmt.Errorf("download: read executable header: %w", err)
	}
	f.Close()
	if string(magic) != "MZ" {
		return fmt.Errorf("download: not a Windows executable")
	}
	return os.Rename(tmp, path)
}

func dirWritable(dir string) bool {
	probe, err := os.CreateTemp(dir, "lunar-adblock-write-test-*")
	if err != nil {
		return false
	}
	probe.Close()
	os.Remove(probe.Name())
	return true
}

func writeJSON(path string, args []string) error {
	b, err := json.Marshal(args)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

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
