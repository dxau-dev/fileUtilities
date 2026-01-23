//go:build linux

package fileutilities

import (
	"syscall"
	"time"
)

func getCreatedTime(stat *syscall.Stat_t) time.Time {
	return time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec)
}

func getModifiedTime(stat *syscall.Stat_t) time.Time {
	return time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec)
}
