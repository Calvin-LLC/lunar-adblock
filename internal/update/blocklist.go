package update

import (
	"io"
	"net/http"
	"strings"
	"time"
)

func blocklistURL() string {
	return "https://raw.githubusercontent.com/Calvin-LLC/lunar-adblock/main/blocklist.txt"
}

func FetchBlocklist() []string {
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get(blocklistURL())
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil
	}
	return parseBlocklist(string(body))
}

func parseBlocklist(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(s, "\n") {
		d := strings.TrimSpace(line)
		if d == "" || strings.HasPrefix(d, "#") || !validBlockHost(d) {
			continue
		}
		if seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out
}

func validBlockHost(d string) bool {
	if len(d) > 128 {
		return false
	}
	name := strings.TrimPrefix(d, "*.")
	if name == "" || strings.ContainsAny(name, " \t,;|*") {
		return false
	}
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '-'
		if !ok {
			return false
		}
	}
	return true
}
