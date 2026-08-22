package lunar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// jvmArgsFlag is forced onto the game JVM command line. On machines with a
// broken IPv6 stack, every java outbound connect fails with EACCES and the
// game bootstrap crashes fetching the version manifest; preferIPv4Stack
// routes around it and is a no-op where IPv6 works. The JAVA_TOOL_OPTIONS
// env route is dead because Lunar's game spawn overwrites it with
// -XX:+DisableAttachMechanism (anti-attach tamper protection).
const jvmArgsFlag = "-Djava.net.preferIPv4Stack=true"

// EnsureJVMArgs writes jvmArgsFlag into Lunar's global JVM arguments setting
// (settings.jvmArgs in the launcher settings file), so it lands on the game
// JVM's command line. Idempotent; returns true when it wrote.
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
		return false // already set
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
