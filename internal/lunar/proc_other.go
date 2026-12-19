//go:build !windows

package lunar

func running() bool {
	return false
}

func gameRunning() bool {
	return false
}

func findRunningPath() string {
	return ""
}
