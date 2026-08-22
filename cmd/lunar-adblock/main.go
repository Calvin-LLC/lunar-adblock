// Command lunar-adblock launches Lunar Client with ads blocked.
// Lunar install files are not modified.
package main

import (
	"fmt"
	"os"

	"github.com/Calvin-LLC/lunar-adblock/internal/cdp"
	"github.com/Calvin-LLC/lunar-adblock/internal/config"
	"github.com/Calvin-LLC/lunar-adblock/internal/lunar"
	"github.com/Calvin-LLC/lunar-adblock/internal/script"
	"github.com/Calvin-LLC/lunar-adblock/internal/update"
)

// version is stamped at build time (-X main.version=v1.2.3). "dev" builds
// never self-update.
var version = "dev"

func main() {
	if restarted, err := update.Check(version); err == nil && restarted {
		return
	}

	cfg := config.Load()
	if err := cfg.ResolvePort(); err != nil {
		exitErr(err)
	}

	wrapperArgs, lunarArgs := splitOwnFlags(os.Args[1:])
	if wrapperArgs.autoLaunch {
		cfg.AutoLaunch = true
	}

	fmt.Println("lunar-adblock")
	fmt.Println()

	exe, err := lunar.ResolveExe()
	if err != nil {
		exitErr(err)
	}
	fmt.Println("Lunar:", exe)
	if cfg.AutoLaunch {
		fmt.Println("Auto-launch: ON  (launching the default profile via deeplink)")
	}

	if pd := lunar.ProfileDir(); pd != "" && lunar.ClearCachedAds(pd, exe) {
		fmt.Println("Cleared cached ad content.")
	}

	fmt.Println("Stopping any running Lunar Client...")
	if err := lunar.StopAll(); err != nil {
		exitErr(err)
	}

	if lunar.EnsureJVMArgs() {
		fmt.Println("Enabled game JVM IPv4 workaround (broken IPv6).")
	}

	fmt.Printf("Starting Lunar (CDP %s:%d)...\n", cfg.CDPHost, cfg.CDPPort)
	extraBlock := update.FetchBlocklist()
	cmd, err := lunar.Start(exe, cfg.CDPPort, lunarArgs, extraBlock)
	if err != nil {
		exitErr(err)
	}

	client := cdp.NewClient(cfg.CDPHost, cfg.CDPPort)
	if err := client.WaitReady(cfg.StartTimeout); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		exitErr(err)
	}
	fmt.Println("CDP ready.")

	if cfg.AutoLaunch {
		go lunar.AutoLaunch(exe, func(format string, args ...any) { fmt.Printf(format+"\n", args...) })
	}

	logf := func(format string, args ...any) { fmt.Printf(format+"\n", args...) }

	fmt.Println()
	fmt.Println("Use Lunar as normal. Close Lunar when done.")
	fmt.Println()

	rootDone := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(rootDone)
	}()

	client.Watch([]string{script.Kill}, logf, cfg.PollInterval, lunar.Running, rootDone)
	fmt.Println("Lunar closed.")
}

// wrapperFlags holds flags this wrapper consumes itself (not forwarded to Lunar).
type wrapperFlags struct {
	autoLaunch bool
}

// splitOwnFlags pulls wrapper-owned flags out of argv and returns the rest to
// be forwarded to Lunar Client. Accepts both --auto-launch and -auto-launch
// (Go/Chromium single-dash long form).
func splitOwnFlags(argv []string) (wrapperFlags, []string) {
	var w wrapperFlags
	rest := make([]string, 0, len(argv))
	for _, a := range argv {
		switch a {
		case "--auto-launch", "-auto-launch":
			w.autoLaunch = true
		default:
			rest = append(rest, a)
		}
	}
	return w, rest
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	if info, statErr := os.Stdin.Stat(); statErr == nil && info.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprintln(os.Stderr, "Press Enter to exit...")
		_, _ = fmt.Fscanln(os.Stdin)
	}
	os.Exit(1)
}
