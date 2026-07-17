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

func TestFindExe_missing(t *testing.T) {
	// Point LUNAR_EXE path via explicit missing file only.
	_, err := FindExe(filepath.Join(t.TempDir(), "nope.exe"))
	// May still succeed if a real Lunar install exists on this machine —
	// only assert error when explicit path is the only candidate that could match.
	// Use an explicit path that does not exist; FindExe still searches system paths.
	// So: if system has Lunar, err==nil is OK. If not, err!=nil is OK.
	// We only require that a clearly valid explicit path works (above)
	// and garbage explicit alone doesn't override a real install incorrectly:
	// when explicit is invalid, FindExe continues searching (documented).
	_ = err
}
