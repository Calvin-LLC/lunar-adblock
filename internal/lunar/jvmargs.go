package lunar

import (
	"encoding/json"
	"fmt"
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
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "warning: parse %s: %v\n", path, err)
		return false
	}
	var settings map[string]json.RawMessage
	if rawSettings, ok := cfg["settings"]; ok {
		if err := json.Unmarshal(rawSettings, &settings); err != nil {
			fmt.Fprintf(os.Stderr, "warning: parse settings in %s: %v\n", path, err)
			return false
		}
	}
	if settings == nil {
		settings = map[string]json.RawMessage{}
	}
	var cur string
	if rawArgs, ok := settings["jvmArgs"]; ok {
		if err := json.Unmarshal(rawArgs, &cur); err != nil {
			fmt.Fprintf(os.Stderr, "warning: parse settings.jvmArgs in %s: %v\n", path, err)
			return false
		}
	}
	if strings.Contains(cur, "preferIPv4Stack") {
		return false
	}
	if cur != "" {
		cur += " " + jvmArgsFlag
	} else {
		cur = jvmArgsFlag
	}
	encodedArgs, err := json.Marshal(cur)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: encode settings.jvmArgs: %v\n", err)
		return false
	}
	settings["jvmArgs"] = encodedArgs
	encodedSettings, err := json.Marshal(settings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: encode settings for %s: %v\n", path, err)
		return false
	}
	cfg["settings"] = encodedSettings
	out, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: encode %s: %v\n", path, err)
		return false
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "warning: write %s: %v\n", path, err)
		return false
	}
	return true
}
