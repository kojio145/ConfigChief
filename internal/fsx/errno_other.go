//go:build !windows

package fsx

import "syscall"

func kindOfErrno(e syscall.Errno) string {
	switch e {
	case syscall.ETXTBSY, syscall.EBUSY:
		return Busy
	case syscall.EACCES, syscall.EPERM, syscall.EROFS:
		return Denied
	case syscall.ENOENT:
		return Missing
	case syscall.ENOSPC:
		return Full
	case syscall.ENAMETOOLONG:
		return TooLong
	}
	return ""
}
