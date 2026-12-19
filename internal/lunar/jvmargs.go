package lunar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const jvmArgsFlag = "-Djava.net.preferIPv4Stack=true"

func EnsureJVMArgs() bool {
	return ensureJVMArgsIn(filepath.Join(os.Getenv("USERPROFILE"), ".lunarclient", "settings", "launcher.json"))
}

func ensureJVMArgsIn(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return false
	}
	settings, _ := cfg["settings"].(map[string]any)
	if settings == nil {
		settings = map[string]any{}
		cfg["settings"] = settings
	}
	cur, _ := settings["jvmArgs"].(string)
	if strings.Contains(cur, "preferIPv4Stack") {
		return false
	}
	if cur != "" {
		settings["jvmArgs"] = cur + " " + jvmArgsFlag
	} else {
		settings["jvmArgs"] = jvmArgsFlag
	}
	out, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return false
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return false
	}
	return true
}
