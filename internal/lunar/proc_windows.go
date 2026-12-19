//go:build windows

package lunar

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func running() bool {
	return hasAnyProcess(ProcessName)
}

func gameRunning() bool {
	return hasAnyProcess("java.exe", "javaw.exe")
}

func walkProcesses(fn func(pe *windows.ProcessEntry32) bool) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return
	}
	for {
		if fn(&pe) {
			return
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			return
		}
	}
}

func hasAnyProcess(names ...string) bool {
	found := false
	walkProcesses(func(pe *windows.ProcessEntry32) bool {
		for _, name := range names {
			if matchExeName(pe.ExeFile[:], name) {
				found = true
				return true
			}
		}
		return false
	})
	return found
}

func findRunningPath() string {
	path := ""
	walkProcesses(func(pe *windows.ProcessEntry32) bool {
		if !matchExeName(pe.ExeFile[:], ProcessName) {
			return false
		}
		if p := processImagePath(pe.ProcessID); p != "" && fileExists(p) {
			path = p
			return true
		}
		return false
	})
	return path
}

func processImagePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	var buf [1024]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil || size == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func matchExeName(buf []uint16, target string) bool {
	if len(target) == 0 || len(target) >= len(buf) {
		return false
	}
	for i := 0; i < len(target); i++ {
		c := buf[i]
		if c == 0 {
			return false
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		t := target[i]
		if t >= 'A' && t <= 'Z' {
			t += 'a' - 'A'
		}
		if uint16(t) != c {
			return false
		}
	}
	return buf[len(target)] == 0
}
