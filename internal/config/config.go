// Package config holds runtime defaults.
package config

import (
	"fmt"
	"net"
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
	// AutoLaunch starts the game via the lunarclient://launch deeplink
	// (initial start and after a crash). Set via the --auto-launch flag.
	AutoLaunch bool
}

// Load returns defaults. CDPPort may still be 0 (auto); call ResolvePort
// before starting Lunar.
func Load() Settings {
	return Settings{
		CDPHost:      "127.0.0.1",
		CDPPort:      0,
		StartTimeout: 90 * time.Second,
		PollInterval: 750 * time.Millisecond,
	}
}

// ResolvePort picks a free TCP port on loopback when CDPPort is 0.
func (s *Settings) ResolvePort() error {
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
