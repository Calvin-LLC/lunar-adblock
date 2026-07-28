// Package config holds runtime defaults and environment overrides.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Settings for the wrapper process.
type Settings struct {
	// CDPHost is always loopback; CDP must not be exposed on the LAN.
	CDPHost string
	// CDPPort is passed to Lunar as --remote-debugging-port.
	// Zero means "pick an unused local port at startup".
	CDPPort int
	// StartTimeout is how long we wait for CDP after launching Lunar.
	StartTimeout time.Duration
	// PollInterval is how often we re-scan CDP targets while Lunar runs.
	PollInterval time.Duration
	// LunarExe overrides auto-discovery when non-empty (from LUNAR_EXE).
	LunarExe string
	// AutoLaunch injects a Launchpad script that clicks LAUNCH GAME as soon
	// as it becomes enabled (initial start and after a crash). Set via the
	// --auto-launch flag or LUNAR_AUTOLAUNCH=1.
	AutoLaunch bool

	portErr error
}

// Load returns settings with defaults, then env overrides.
// CDPPort may still be 0 (auto); call ResolvePort before starting Lunar.
func Load() Settings {
	s := Settings{
		CDPHost:      "127.0.0.1",
		CDPPort:      0, // auto free port unless LUNAR_CDP_PORT is set
		StartTimeout: 90 * time.Second,
		// Faster than 2s so Mission Control / satellite windows get armed quickly.
		PollInterval: 750 * time.Millisecond,
		LunarExe:     os.Getenv("LUNAR_EXE"),
		AutoLaunch:   isTruthy(os.Getenv("LUNAR_AUTOLAUNCH")),
	}
	if p := os.Getenv("LUNAR_CDP_PORT"); p != "" {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 65535 {
			s.portErr = fmt.Errorf("LUNAR_CDP_PORT must be an integer from 1 to 65535 (got %q)", p)
		} else {
			s.CDPPort = n
		}
	}
	return s
}

// isTruthy accepts the common shell/env boolean strings without pulling in
// strconv.ParseBool (which would reject "yes" / "on").
func isTruthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "t", "yes", "y", "on":
		return true
	}
	return false
}

// ResolvePort picks a free TCP port on loopback when CDPPort is 0.
func (s *Settings) ResolvePort() error {
	if s.portErr != nil {
		return s.portErr
	}
	if s.CDPPort < 0 || s.CDPPort > 65535 {
		return fmt.Errorf("CDP port must be between 0 and 65535 (got %d)", s.CDPPort)
	}
	if s.CDPPort > 0 {
		return nil
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(s.CDPHost, "0"))
	if err != nil {
		return fmt.Errorf("allocate CDP port: %w", err)
	}
	defer ln.Close()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok || addr.Port <= 0 {
		return fmt.Errorf("allocate CDP port: unexpected addr %v", ln.Addr())
	}
	s.CDPPort = addr.Port
	return nil
}
