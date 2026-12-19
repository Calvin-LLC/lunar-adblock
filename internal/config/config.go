package config

import (
	"fmt"
	"net"
	"time"
)

type Settings struct {
	CDPHost      string
	CDPPort      int
	StartTimeout time.Duration
	AutoLaunch   bool
}

func Load() Settings {
	return Settings{
		CDPHost:      "127.0.0.1",
		CDPPort:      0,
		StartTimeout: 90 * time.Second,
	}
}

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
