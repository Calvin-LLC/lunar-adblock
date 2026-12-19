package lunar

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const ProcessName = "Lunar Client.exe"

func FindExe() (string, error) {
	for _, c := range exeCandidates() {
		if fileExists(c) {
			return c, nil
		}
	}
	if p := findInPrograms(); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("%s not found. Install Lunar Client, or a file dialog will ask you to locate it", ProcessName)
}

func exeCandidates() []string {
	var candidates []string
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidates = append(candidates,
			filepath.Join(local, "Programs", "Lunar Client", ProcessName),
			filepath.Join(local, "Lunar Client", ProcessName),
		)
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if base := os.Getenv(env); base != "" {
			candidates = append(candidates, filepath.Join(base, "Lunar Client", ProcessName))
		}
	}
	return candidates
}

func findInPrograms() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	programs := filepath.Join(local, "Programs")
	entries, err := os.ReadDir(programs)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(programs, e.Name(), ProcessName)
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func StopAll() error {
	if !Running() {
		return nil
	}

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

func Running() bool {
	return running()
}

func Start(exe string, inspectPort int, extraArgs []string) (*exec.Cmd, error) {
	if inspectPort < 1 || inspectPort > 65535 {
		return nil, fmt.Errorf("inspect port must be between 1 and 65535 (got %d)", inspectPort)
	}

	flag := fmt.Sprintf("--inspect-brk=127.0.0.1:%d", inspectPort)
	args := make([]string, 0, len(extraArgs)+1)
	args = append(args, extraArgs...)
	args = append(args, flag)

	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start Lunar: %w", err)
	}
	return cmd, nil
}

func TriggerLaunch(exe string) error {
	return exec.Command(exe, launchArgs()...).Start()
}

func launchArgs() []string {
	return []string{"lunarclient://launch"}
}

func AutoLaunch(exe string, logf func(string, ...any)) {
	const attempts = 4
	launchUntilGame(exe, attempts)
	started := GameRunning()
	if logf != nil && started {
		logf("Auto-launch: game started")
	}

	for Running() {
		started = relaunchIfDown(exe, attempts, started, logf)
		if !Running() {
			return
		}
		time.Sleep(5 * time.Second)
	}
}

func relaunchIfDown(exe string, attempts int, started bool, logf func(string, ...any)) bool {
	if GameRunning() {
		return started
	}
	if started && logf != nil {
		logf("Auto-launch: relaunching after crash")
	}
	launchUntilGame(exe, attempts)
	if !started && GameRunning() {
		if logf != nil {
			logf("Auto-launch: game started")
		}
		return true
	}
	return started
}

func launchUntilGame(exe string, attempts int) {
	for i := 0; i < attempts && Running() && !GameRunning(); i++ {
		if err := TriggerLaunch(exe); err != nil {
			return
		}
		deadline := time.Now().Add(45 * time.Second)
		for time.Now().Before(deadline) && Running() && !GameRunning() {
			time.Sleep(3 * time.Second)
		}
	}
}

func GameRunning() bool {
	return gameRunning()
}

func BlockedHosts(extra []string) []string {
	hosts := []string{
		"*.overwolf.com",
		"*.googlesyndication.com",
		"*.doubleclick.net",
		"*.googleadservices.com",
		"assets.lunarclientprod.com",
		"launcherassets.lunarclientprod.com",
	}
	for _, d := range extra {
		d = strings.TrimSpace(d)
		if d == "" || strings.ContainsAny(d, " \t,") {
			continue
		}
		hosts = append(hosts, d)
	}
	return hosts
}
