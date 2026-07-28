package lunar

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindExe_explicit(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, ProcessName)
	if err := os.WriteFile(fake, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := FindExe(fake)
	if err != nil {
		t.Fatal(err)
	}
	if got != fake {
		t.Fatalf("got %q want %q", got, fake)
	}
}

func TestFindExe_missingExplicitPath(t *testing.T) {
	_, err := FindExe(filepath.Join(t.TempDir(), "nope.exe"))
	if err == nil {
		t.Fatal("FindExe() accepted a missing explicit path")
	}
}

func TestStart_rejectsInvalidPort(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		if _, err := Start("does-not-matter.exe", port, nil); err == nil {
			t.Fatalf("Start() accepted port %d", port)
		}
	}
}
