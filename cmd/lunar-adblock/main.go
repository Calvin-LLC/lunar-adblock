// Command lunar-adblock launches Lunar Client and injects a DOM ad-killer via CDP.
//
// Flow:
//  1. Resolve Lunar Client.exe (any common Windows install path)
//  2. Kill any existing instance (must relaunch with debug port)
//  3. Start Lunar with --remote-debugging-port on a free loopback port
//  4. Wait for Chromium CDP HTTP, inject kill script into UI targets
//  5. Poll until Lunar exits, re-arming new targets as they appear
//
// No Lunar install files are modified.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Calvin-LLC/lunar-adblock/internal/cdp"
	"github.com/Calvin-LLC/lunar-adblock/internal/config"
	"github.com/Calvin-LLC/lunar-adblock/internal/lunar"
	"github.com/Calvin-LLC/lunar-adblock/internal/script"
)

func main() {
	cfg := config.Load()
	if err := cfg.ResolvePort(); err != nil {
		exitErr(err)
	}

	// Consume our own flags before anything is forwarded to Chromium; unknown
	// flags on the Chromium side are logged but harmless, we strip anyway so
	// the exe's arg list is exactly what Lunar expects.
	wrapperArgs, lunarArgs := splitOwnFlags(os.Args[1:])
	if wrapperArgs.autoLaunch {
		cfg.AutoLaunch = true
	}

	fmt.Println("lunar-adblock")
	fmt.Println()

	exe, err := lunar.ResolveExe(cfg.LunarExe)
	if err != nil {
		exitErr(err)
	}
	fmt.Println("Lunar:", exe)
	if cfg.AutoLaunch {
		fmt.Println("Auto-launch: ON  (clicking LAUNCH GAME on the Launchpad tab)")
	}

	fmt.Println("Stopping any running Lunar Client...")
	if err := lunar.StopAll(); err != nil {
		exitErr(err)
	}

	fmt.Printf("Starting Lunar (CDP %s:%d)...\n", cfg.CDPHost, cfg.CDPPort)
	cmd, err := lunar.Start(exe, cfg.CDPPort, lunarArgs)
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

	armed := make(map[string]bool)
	armedLaunch := make(map[string]bool)
	logf := func(format string, args ...any) { fmt.Printf(format+"\n", args...) }
	client.InjectScript(script.Kill, armed, logf)
	if cfg.AutoLaunch {
		client.InjectScript(script.AutoLaunch, armedLaunch, logf)
	}

	fmt.Println()
	fmt.Println("Use Lunar as normal. Close Lunar when done.")
	fmt.Println()

	// Track root process exit; Electron children may linger briefly after.
	rootDone := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(rootDone)
	}()

	runUntilLunarExits(client, armed, armedLaunch, cfg.AutoLaunch, logf, cfg.PollInterval, rootDone)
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

// runUntilLunarExits keeps re-injecting until the process tree is gone.
func runUntilLunarExits(
	client *cdp.Client,
	armed map[string]bool,
	armedLaunch map[string]bool,
	autoLaunch bool,
	logf func(string, ...any),
	poll time.Duration,
	rootDone <-chan struct{},
) {
	rootExited := false
	inject := func() {
		client.InjectScript(script.Kill, armed, logf)
		if autoLaunch {
			client.InjectScript(script.AutoLaunch, armedLaunch, logf)
		}
	}
	for {
		select {
		case <-rootDone:
			rootExited = true
		default:
		}

		if !lunar.Running() {
			// Avoid racing a brief gap between kill and child spawn.
			time.Sleep(2 * time.Second)
			if !lunar.Running() {
				return
			}
		}

		inject()

		if rootExited {
			// Root is gone; a few more polls then quit even if a stray process remains.
			for i := 0; i < 10; i++ {
				if !lunar.Running() {
					return
				}
				inject()
				time.Sleep(poll)
			}
			return
		}

		time.Sleep(poll)
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	if info, statErr := os.Stdin.Stat(); statErr == nil && info.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprintln(os.Stderr, "Press Enter to exit...")
		_, _ = fmt.Fscanln(os.Stdin)
	}
	os.Exit(1)
}
