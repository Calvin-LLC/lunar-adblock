package lunar

import (
	"testing"
)

func TestStart_rejectsInvalidPort(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		if _, err := Start("does-not-matter.exe", port, nil, nil); err == nil {
			t.Fatalf("Start() accepted port %d", port)
		}
	}
}
