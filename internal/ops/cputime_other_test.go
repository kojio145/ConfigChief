//go:build !windows

package ops

import "time"

// cpuTimes gives the processor time this process has used and the time the
// processors of the machine have stood idle. Not told here: the test of the
// times then goes by the clock alone.
func cpuTimes() (used, idle time.Duration, ok bool) { return 0, 0, false }
