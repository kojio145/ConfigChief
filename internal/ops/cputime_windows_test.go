package ops

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getSystemTimes = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemTimes")

// cpuTimes gives the processor time this process has used so far on all its
// threads together, and the time the processors of the machine have stood
// idle (false = the system does not tell).
func cpuTimes() (used, idle time.Duration, ok bool) {
	ticks := func(f windows.Filetime) time.Duration { // of 100 ns
		return time.Duration(int64(f.HighDateTime)<<32|int64(f.LowDateTime)) * 100
	}
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &created, &exited, &kernel, &user); err != nil {
		return 0, 0, false
	}
	var sysIdle, sysKernel, sysUser windows.Filetime
	if r, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&sysIdle)), uintptr(unsafe.Pointer(&sysKernel)), uintptr(unsafe.Pointer(&sysUser))); r == 0 {
		return 0, 0, false
	}
	return ticks(kernel) + ticks(user), ticks(sysIdle), true
}
