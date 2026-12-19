package lunar

import (
	"slices"
	"strings"
	"testing"
)

func TestBlockedHosts_defaults(t *testing.T) {
	got := BlockedHosts(nil)
	for _, want := range []string{
		"*.overwolf.com",
		"*.googlesyndication.com",
		"*.doubleclick.net",
		"*.googleadservices.com",
		"assets.lunarclientprod.com",
		"launcherassets.lunarclientprod.com",
	} {
		if !slices.Contains(got, want) {
			t.Fatalf("BlockedHosts() missing %q: %v", want, got)
		}
	}
}

func TestBlockedHosts_extraAndWildcard(t *testing.T) {
	got := BlockedHosts([]string{"ads.example.com", "*.cdn.example.net"})
	if !slices.Contains(got, "ads.example.com") || !slices.Contains(got, "*.cdn.example.net") {
		t.Fatalf("BlockedHosts() missing extra hosts: %v", got)
	}
}

func TestBlockedHosts_skipsJunk(t *testing.T) {
	got := BlockedHosts([]string{"", "  ", "MAP evil.com 0.0.0.0", "ok.example.com"})
	if !slices.Contains(got, "ok.example.com") {
		t.Fatalf("BlockedHosts() dropped valid host: %v", got)
	}
	for _, h := range got {
		if strings.Contains(h, "evil.com") || strings.Contains(h, "MAP") {
			t.Fatalf("BlockedHosts() accepted junk host %q", h)
		}
	}
}
