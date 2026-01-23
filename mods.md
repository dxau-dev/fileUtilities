Changes Required for github.com/dxau-dev/fileUtilities Linux Compatibility

The package fails to compile on Linux because it uses Birthtimespec which is a macOS-specific field in syscall.Stat_t.

The Problem

In fileutilities.go around line 139, there's code like:

stat.Birthtimespec  // This field only exists on macOS/Darwin

On Linux, syscall.Stat_t has different fields:

macOS: Birthtimespec, Mtimespec, Atimespec, Ctimespec
Linux: Mtim, Atim, Ctim (no birth time - Linux filesystems generally don't track creation time)

The Fix

Use build tags to provide platform-specific implementations:

Option A: Separate files with build tags

Create fileutilities_darwin.go:

//go:build darwin

package fileutilities

import "syscall"

func getCreatedTime(stat *syscall.Stat_t) time.Time {
    return time.Unix(stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec)
}

func getModifiedTime(stat *syscall.Stat_t) time.Time {
    return time.Unix(stat.Mtimespec.Sec, stat.Mtimespec.Nsec)
}

Create fileutilities_linux.go:

//go:build linux

package fileutilities

import "syscall"

func getCreatedTime(stat *syscall.Stat_t) time.Time {
    // Linux doesn't track birth time, use modified time as fallback
    return time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec)
}

func getModifiedTime(stat *syscall.Stat_t) time.Time {
    return time.Unix(stat.Mtim.Sec, stat.Mtim.Nsec)
}
