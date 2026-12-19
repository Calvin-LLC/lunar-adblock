package lunar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureJVMArgs_writesAndIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launcher.json")
	orig := `{"settings":{"allocatedMemory":3072}}`
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	if !ensureJVMArgsIn(path) {
		t.Fatal("first call should write the flag")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Settings struct {
			AllocatedMemory int    `json:"allocatedMemory"`
			JVMArgs         string `json:"jvmArgs"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if cfg.Settings.AllocatedMemory != 3072 {
		t.Fatalf("allocatedMemory = %d, want 3072", cfg.Settings.AllocatedMemory)
	}
	if !strings.Contains(cfg.Settings.JVMArgs, "preferIPv4Stack") {
		t.Fatalf("jvmArgs = %q, want preferIPv4Stack", cfg.Settings.JVMArgs)
	}
	if ensureJVMArgsIn(path) {
		t.Fatal("second call should be a no-op")
	}
}
