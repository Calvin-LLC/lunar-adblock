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

type wrapperFlags struct {
	autoLaunch bool
}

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

	extraBlock := update.FetchBlocklist()
	fmt.Printf("Starting Lunar (runtime hook %s:%d)...\n", cfg.CDPHost, cfg.CDPPort)
	cmd, err := lunar.Start(exe, cfg.CDPPort, lunarArgs)
	if err != nil {
		exitErr(err)
	}

	client := cdp.NewClient(cfg.CDPHost, cfg.CDPPort)
	target, err := client.WaitNodeTarget(cfg.StartTimeout)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		exitErr(err)
	}

	hookJS := script.BuildMainHook(lunar.BlockedHosts(extraBlock))
	if err := cdp.InspectAndResume(target.WebSocketDebuggerURL, hookJS); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		exitErr(err)
	}
	_ = cmd.Process.Release()

	fmt.Println("In-app ad-block hook active (inspector closing, zero files patched).")

	if cfg.AutoLaunch {
		logf := func(format string, args ...any) { fmt.Printf(format+"\n", args...) }
		lunar.AutoLaunch(exe, logf)
		fmt.Println("Lunar closed.")
		return
	}

	fmt.Println("Exiting wrapper.")
}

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
