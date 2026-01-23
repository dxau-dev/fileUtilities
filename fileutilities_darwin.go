//go:build darwin

package fileutilities

import (
	"syscall"
	"time"
)

func getCreatedTime(stat *syscall.Stat_t) time.Time {
	return time.Unix(stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec)
}

func getModifiedTime(stat *syscall.Stat_t) time.Time {
	return time.Unix(stat.Mtimespec.Sec, stat.Mtimespec.Nsec)
}
