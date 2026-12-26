//go:build darwin || linux || freebsd || openbsd || netbsd

package bench

import (
	"os"
	"runtime"
	"syscall"
)

func extractMaxRSSKB(ps *os.ProcessState) int64 {
	if ps == nil {
		return 0
	}
	ru, ok := ps.SysUsage().(*syscall.Rusage)
	if !ok || ru == nil {
		return 0
	}
	if runtime.GOOS == "darwin" {
		// macOS reports ru_maxrss in bytes.
		return int64(ru.Maxrss) / 1024
	}
	// Linux and BSD report ru_maxrss in kilobytes.
	return int64(ru.Maxrss)
}
