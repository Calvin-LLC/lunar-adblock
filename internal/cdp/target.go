package cdp

import (
	"strings"
)

// Target is one entry from Chromium's /json/list HTTP endpoint.
type Target struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

// Key uniquely identifies a target for "already armed" tracking.
func (t Target) Key() string {
	if t.ID != "" {
		return t.ID
	}
	return t.WebSocketDebuggerURL
}

// Label is a short human-readable name for logs.
func (t Target) Label() string {
	if t.Title != "" {
		return t.Title
	}
	if len(t.URL) > 80 {
		return t.URL[:80] + "..."
	}
	return t.URL
}

// ShouldInject returns whether this target is worth arming.
// Home and Mission Control are separate BrowserWindows (main.html /
// mission-control.html); both show up as type "page".
func (t Target) ShouldInject() bool {
	if t.WebSocketDebuggerURL == "" {
		return false
	}
	u := strings.ToLower(t.URL + " " + t.Title)
	switch t.Type {
	case "page", "webview":
		// Skip blank/devtools chrome noise if any.
		if strings.HasPrefix(u, "devtools://") || strings.HasPrefix(u, "chrome://") {
			return false
		}
		return true
	default:
		return strings.Contains(u, "lunar") ||
			strings.Contains(u, "overwolf") ||
			strings.Contains(u, "owepm") ||
			strings.Contains(u, "adview") ||
			strings.Contains(u, "mission")
	}
}
