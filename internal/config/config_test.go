package config

import (
	"os"
	"testing"
)

func TestLoad_rejectsInvalidPort(t *testing.T) {
	old, had := os.LookupEnv("LUNAR_CDP_PORT")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("LUNAR_CDP_PORT", old)
		} else {
			_ = os.Unsetenv("LUNAR_CDP_PORT")
		}
	})

	for _, value := range []string{"nope", "0", "65536", "-4"} {
		t.Run(value, func(t *testing.T) {
			if err := os.Setenv("LUNAR_CDP_PORT", value); err != nil {
				t.Fatal(err)
			}
			settings := Load()
			if err := settings.ResolvePort(); err == nil {
				t.Fatalf("ResolvePort() accepted %q", value)
			}
		})
	}
}

func TestLoad_autoLaunchFromEnv(t *testing.T) {
	old, had := os.LookupEnv("LUNAR_AUTOLAUNCH")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("LUNAR_AUTOLAUNCH", old)
		} else {
			_ = os.Unsetenv("LUNAR_AUTOLAUNCH")
		}
	})

	cases := map[string]bool{
		"":      false,
		"0":     false,
		"false": false,
		"no":    false,
		"1":     true,
		"true":  true,
		"TRUE":  true,
		"yes":   true,
		"on":    true,
		" 1 ":   true,
	}
	for value, want := range cases {
		t.Run("v="+value, func(t *testing.T) {
			if value == "" {
				_ = os.Unsetenv("LUNAR_AUTOLAUNCH")
			} else if err := os.Setenv("LUNAR_AUTOLAUNCH", value); err != nil {
				t.Fatal(err)
			}
			if got := Load().AutoLaunch; got != want {
				t.Fatalf("AutoLaunch for %q = %v, want %v", value, got, want)
			}
		})
	}
}

func TestResolvePort_allocatesLoopbackPort(t *testing.T) {
	settings := Settings{CDPHost: "127.0.0.1"}
	if err := settings.ResolvePort(); err != nil {
		t.Fatal(err)
	}
	if settings.CDPPort < 1 || settings.CDPPort > 65535 {
		t.Fatalf("allocated invalid port %d", settings.CDPPort)
	}
}
