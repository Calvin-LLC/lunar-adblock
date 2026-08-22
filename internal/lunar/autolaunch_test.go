package lunar

import "testing"

func TestLaunchArgs(t *testing.T) {
	got := launchArgs()
	if len(got) != 1 || got[0] != "lunarclient://launch" {
		t.Fatalf("TriggerLaunch args = %q, want exactly [lunarclient://launch]", got)
	}
}
