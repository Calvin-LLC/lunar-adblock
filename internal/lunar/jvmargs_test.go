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
	raw, _ := os.ReadFile(path)
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	args, _ := cfg["settings"].(map[string]any)["jvmArgs"].(string)
	if !strings.Contains(args, "preferIPv4Stack") {
		t.Fatalf("jvmArgs = %q, want preferIPv4Stack", args)
	}
	if ensureJVMArgsIn(path) {
		t.Fatal("second call should be a no-op")
	}
}
