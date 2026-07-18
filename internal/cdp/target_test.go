package cdp

import "testing"

func TestShouldInject(t *testing.T) {
	cases := []struct {
		name string
		t    Target
		want bool
	}{
		{
			name: "home page",
			t:    Target{Type: "page", WebSocketDebuggerURL: "ws://x", Title: "Home - Lunar Client"},
			want: true,
		},
		{
			name: "webview",
			t:    Target{Type: "webview", WebSocketDebuggerURL: "ws://x", URL: "https://overwolf.com/adview"},
			want: true,
		},
		{
			name: "missing ws",
			t:    Target{Type: "page"},
			want: false,
		},
		{
			name: "unrelated worker",
			t:    Target{Type: "worker", WebSocketDebuggerURL: "ws://x", URL: "chrome-extension://abc"},
			want: false,
		},
		{
			name: "overwolf other type",
			t:    Target{Type: "other", WebSocketDebuggerURL: "ws://x", URL: "owepm://index.html"},
			want: true,
		},
		{
			name: "mission control page",
			t: Target{
				Type:                 "page",
				WebSocketDebuggerURL: "ws://x",
				Title:                "Mission Control - Lunar Client",
				URL:                  "file:///C:/somewhere/mission-control.html",
			},
			want: true,
		},
		{
			name: "satellite page",
			t: Target{
				Type:                 "page",
				WebSocketDebuggerURL: "ws://x",
				URL:                  "file:///x/satellite.html",
			},
			want: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.t.ShouldInject(); got != tc.want {
				t.Fatalf("ShouldInject()=%v want %v", got, tc.want)
			}
		})
	}
}
