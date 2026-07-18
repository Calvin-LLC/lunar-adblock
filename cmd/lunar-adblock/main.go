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

	"github.com/h6nja/lunar-adblock/internal/cdp"
	"github.com/h6nja/lunar-adblock/internal/config"
	"github.com/h6nja/lunar-adblock/internal/lunar"
	"github.com/h6nja/lunar-adblock/internal/script"
)

func main() {
	cfg := config.Load()
	if err := cfg.ResolvePort(); err != nil {
		exitErr(err)
	}

	fmt.Println("lunar-adblock")
	fmt.Println()

	exe, err := lunar.ResolveExe(cfg.LunarExe)
	if err != nil {
		exitErr(err)
	}
	fmt.Println("Lunar:", exe)

	fmt.Println("Stopping any running Lunar Client...")
	lunar.StopAll()

	fmt.Printf("Starting Lunar (CDP %s:%d)...\n", cfg.CDPHost, cfg.CDPPort)
	cmd, err := lunar.Start(exe, cfg.CDPPort, os.Args[1:])
	if err != nil {
		exitErr(err)
	}

	client := cdp.NewClient(cfg.CDPHost, cfg.CDPPort)
	if err := client.WaitReady(cfg.StartTimeout); err != nil {
		_ = cmd.Process.Kill()
		exitErr(err)
	}
	fmt.Println("CDP ready.")

	armed := make(map[string]bool)
	logf := func(format string, args ...any) { fmt.Printf(format+"\n", args...) }
	client.InjectScript(script.Kill, armed, logf)

	fmt.Println()
	fmt.Println("Use Lunar as normal. Close Lunar when done.")
	fmt.Println()

	// Track root process exit; Electron children may linger briefly after.
	rootDone := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(rootDone)
	}()

	runUntilLunarExits(client, armed, logf, cfg.PollInterval, rootDone)
	fmt.Println("Lunar closed.")
}

// runUntilLunarExits keeps re-injecting until the process tree is gone.
func runUntilLunarExits(
	client *cdp.Client,
	armed map[string]bool,
	logf func(string, ...any),
	poll time.Duration,
	rootDone <-chan struct{},
) {
	rootExited := false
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

		client.InjectScript(script.Kill, armed, logf)

		if rootExited {
			// Root is gone; a few more polls then quit even if a stray process remains.
			for i := 0; i < 10; i++ {
				if !lunar.Running() {
					return
				}
				client.InjectScript(script.Kill, armed, logf)
				time.Sleep(poll)
			}
			return
		}

		time.Sleep(poll)
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	// Double-click users often have no console history — pause so they can read.
	fmt.Fprintln(os.Stderr, "Press Enter to exit...")
	_, _ = fmt.Scanln()
	os.Exit(1)
}
