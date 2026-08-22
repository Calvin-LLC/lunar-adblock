package update

import (
	"testing"
)

func TestNewerThan(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.0.0", "v1.0.0", false},
		{"v1.0.1", "v1.0.0", true},
		{"v1.1.0", "v1.0.9", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.0.0", "v1.0.1", false},
		{"v1.0", "v1.0.0", false},
		{"v1.1", "v1.0.9", true},
		{"1.0.0", "v1.0.0", false}, // equal after v-prefix normalization
		{"garbage", "v1.0.0", false},
		{"v1.0.0", "garbage", false},
	}
	for _, c := range cases {
		if got := newerThan(c.a, c.b); got != c.want {
			t.Errorf("newerThan(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestParseBlocklist(t *testing.T) {
	in := "# comment\n\n  \nads.example.com\n*.cdn.ads.example.net\nads.example.com\ntoolong.example.com\nMAP evil.com 0.0.0.0\nfoo.com, MAP bar.com\n"
	got := parseBlocklist(in)
	want := []string{"ads.example.com", "*.cdn.ads.example.net", "toolong.example.com"}
	if len(got) != len(want) {
		t.Fatalf("parseBlocklist() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseBlocklist() = %v, want %v", got, want)
		}
	}
}
