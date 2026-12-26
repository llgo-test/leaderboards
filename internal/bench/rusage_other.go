//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd

package bench

import "os"

func extractMaxRSSKB(_ *os.ProcessState) int64 {
	return 0
}
