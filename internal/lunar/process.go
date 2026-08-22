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
//  1. %LOCALAPPDATA%\Programs\Lunar Client\
//  2. %ProgramFiles%\Lunar Client\ and %ProgramFiles(x86)%\...
//  3. shallow scan under %LOCALAPPDATA%\Programs (custom install folders)
func FindExe() (string, error) {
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

	return "", fmt.Errorf("%s not found - install Lunar Client, or a file dialog will ask you to locate it", ProcessName)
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
func Start(exe string, cdpPort int, extraArgs []string, extraBlock []string) (*exec.Cmd, error) {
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

	// Block the Overwolf/Google ad network at DNS level. This reaches every
	// window including the launcher UI (which Lunar hides from CDP), so ads
	// cannot load even when DOM injection can't reach the page.
	args = append(args, "--host-rules="+hostRules(extraBlock))

	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start Lunar: %w", err)
	}
	return cmd, nil
}

// TriggerLaunch asks the running Lunar instance to start the default profile
// by handing it a lunarclient://launch deeplink via a throwaway second
// instance. Electron's single-instance lock forwards the URL to the running
// app, which handles it without needing CDP access to the launcher window.
func TriggerLaunch(exe string) error {
	return exec.Command(exe, launchArgs()...).Start()
}

// launchArgs is the deeplink invocation pinned by TestLaunchArgs.
func launchArgs() []string {
	return []string{"lunarclient://launch"}
}

// AutoLaunch is the single auto-launch interface: it fires the
// lunarclient://launch deeplink until the game's JVM appears, then watches
// the JVM and re-fires if the launcher comes back without a game (crash
// relaunch). Never fire the deeplink after the launcher has exited: a
// throwaway second instance with no parent would start Lunar without CDP
// or the network block.
func AutoLaunch(exe string, logf func(string, ...any)) {
	const attempts = 4
	launchUntilGame(exe, attempts)
	started := GameRunning()
	if logf != nil && started {
		logf("Auto-launch: game started")
	}

	for Running() {
		if !GameRunning() {
			if started && logf != nil {
				logf("Auto-launch: relaunching after crash")
			}
			launchUntilGame(exe, attempts)
			if !started && GameRunning() {
				started = true
				if logf != nil {
					logf("Auto-launch: game started")
				}
			}
		}
		if !Running() {
			return
		}
		time.Sleep(5 * time.Second)
	}
}

// launchUntilGame fires the deeplink until the JVM appears, the launcher
// exits, or attempts is exhausted. Lunar drops early URLs while its
// deeplink module is still loading, so a miss is retried.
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

// GameRunning reports whether the Minecraft JVM is up. The game is the only
// java.exe/javaw.exe process Lunar spawns on the wrapper's watch, so its
// presence means the launch succeeded.
func GameRunning() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq java.exe", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	if strings.Contains(string(out), "java.exe") {
		return true
	}
	out, err = exec.Command("tasklist", "/FI", "IMAGENAME eq javaw.exe", "/FO", "CSV", "/NH").Output()
	return err == nil && strings.Contains(string(out), "javaw.exe")
}

// hostRules returns the Chromium --host-rules value used to block ad
// delivery: the Overwolf ad SDK + adview page (overwolf.com), Google AdSense
// (googlesyndication.com) and DFP/creative hosts (doubleclick.net,
// googleadservices.com). extra holds domains from the remote blocklist.
func hostRules(extra []string) string {
	// Lunar serves its house ads / CRN creatives (banner + tiles + promo
	// videos) from its own ad CDN: assets.lunarclientprod.com and
	// launcherassets.lunarclientprod.com. api.lunarclientprod.com (game info,
	// launch config) and everything on *.lunarclientcdn.com stay open.
	rules := []string{
		"MAP *.overwolf.com 0.0.0.0",
		"MAP *.googlesyndication.com 0.0.0.0",
		"MAP *.doubleclick.net 0.0.0.0",
		"MAP *.googleadservices.com 0.0.0.0",
		"MAP assets.lunarclientprod.com 0.0.0.0",
		"MAP launcherassets.lunarclientprod.com 0.0.0.0",
	}
	for _, d := range extra {
		d = strings.TrimSpace(d)
		if d == "" || strings.ContainsAny(d, " \t,") {
			continue
		}
		rules = append(rules, "MAP "+d+" 0.0.0.0")
	}
	return strings.Join(rules, ", ")
}
