package fsx

import "syscall"

func kindOfErrno(e syscall.Errno) string {
	switch e {
	case 32, 33: // sharing violation, lock violation
		return Busy
	case 5, 19: // access denied, write protected
		return Denied
	case 2, 3: // file not found, path not found
		return Missing
	case 39, 112: // handle disk full, disk full
		return Full
	case 206: // filename exceeds range
		return TooLong
	}
	return ""
}
