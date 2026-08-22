package config

import (
	"testing"
)

func TestResolvePort_allocatesLoopbackPort(t *testing.T) {
	settings := Settings{CDPHost: "127.0.0.1"}
	if err := settings.ResolvePort(); err != nil {
		t.Fatal(err)
	}
	if settings.CDPPort < 1 || settings.CDPPort > 65535 {
		t.Fatalf("allocated invalid port %d", settings.CDPPort)
	}
}
