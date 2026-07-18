// Package config holds runtime defaults and environment overrides.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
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
	}
	if p := os.Getenv("LUNAR_CDP_PORT"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			s.CDPPort = n
		}
	}
	return s
}

// ResolvePort picks a free TCP port on loopback when CDPPort is 0.
// Avoids hard-failing on machines where 9333 is already taken.
func (s *Settings) ResolvePort() error {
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
