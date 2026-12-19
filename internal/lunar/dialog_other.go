//go:build !windows

package lunar

import "fmt"

func PickExe() (string, error) {
	return "", fmt.Errorf("interactive file picker is only available on Windows")
}
