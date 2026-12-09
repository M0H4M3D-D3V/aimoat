// Package detect reads facts about this computer. It changes nothing.
package detect

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"

	"aimoat/internal/model"
)

// Facts about the computer running the generator.
type Facts struct {
	System   string // default system for the setup
	IsWSL    bool
	UID, GID int // -1 where not applicable
}

// Detect reads the facts.
func Detect() Facts {
	f := Facts{UID: os.Getuid(), GID: os.Getgid()}
	switch runtime.GOOS {
	case "windows":
		f.System = model.Windows
	case "darwin":
		f.System = model.MacOS
	default:
		f.System = model.Linux
		if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil &&
			strings.Contains(strings.ToLower(string(b)), "microsoft") {
			f.IsWSL = true
			f.System = model.WindowsWSL
		}
	}
	return f
}

// Label describes the computer.
func (f Facts) Label() string {
	name := map[string]string{"windows": "Windows", "darwin": "macOS", "linux": "Linux"}[runtime.GOOS]
	if f.IsWSL {
		name += " (WSL)"
	}
	return fmt.Sprintf("%s, %s", name, runtime.GOARCH)
}

// PortFree reports whether a port on 127.0.0.1 is free right now.
func PortFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = l.Close()
	return true
}

// NextFree returns the first free port from start that isn't taken.
func NextFree(start int, taken map[int]bool) int {
	for p := start; p < 65535; p++ {
		if p != 3128 && !taken[p] && PortFree(p) {
			return p
		}
	}
	return start
}
