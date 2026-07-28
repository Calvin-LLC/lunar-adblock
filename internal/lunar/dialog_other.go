//go:build !windows

package lunar

import "fmt"

// PickExe is unavailable on non-Windows platforms.
func PickExe() (string, error) {
	return "", fmt.Errorf("interactive file picker is only available on Windows — set LUNAR_EXE instead")
}
