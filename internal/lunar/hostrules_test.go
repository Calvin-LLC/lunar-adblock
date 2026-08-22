package lunar

import (
	"strings"
	"testing"
)

func TestHostRules_defaults(t *testing.T) {
	r := hostRules(nil)
	for _, want := range []string{"overwolf.com", "googlesyndication.com", "doubleclick.net", "googleadservices.com"} {
		if !strings.Contains(r, want) {
			t.Fatalf("hostRules() missing %q: %s", want, r)
		}
	}
}

func TestHostRules_extraDomains(t *testing.T) {
	r := hostRules([]string{"ads.example.com", "cdn.ads.example.net"})
	if !strings.Contains(r, "MAP ads.example.com 0.0.0.0") || !strings.Contains(r, "MAP cdn.ads.example.net 0.0.0.0") {
		t.Fatalf("hostRules() missing extra domains: %s", r)
	}
}

func TestHostRules_remoteWildcard(t *testing.T) {
	r := hostRules([]string{"*.example.com"})
	if !strings.Contains(r, "MAP *.example.com 0.0.0.0") {
		t.Fatalf("hostRules() dropped remote wildcard: %s", r)
	}
}

func TestHostRules_skipsJunk(t *testing.T) {
	r := hostRules([]string{"", "  ", "MAP evil.com 0.0.0.0", "ok.example.com"})
	if !strings.Contains(r, "MAP ok.example.com 0.0.0.0") {
		t.Fatalf("hostRules() dropped a valid extra host: %s", r)
	}
	if strings.Contains(r, "evil.com") || strings.Contains(r, "MAP MAP") {
		t.Fatalf("hostRules() accepted junk extra: %s", r)
	}
}
