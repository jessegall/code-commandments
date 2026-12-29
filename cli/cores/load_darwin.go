package cores

import (
	"encoding/binary"
	"syscall"
)

// loadNow is how many processes wanted a core over the last minute, on average. The system answers the kernel's
// loadavg record: three averages of four bytes, and at byte 16 the number that stands for one.
func loadNow() float64 {
	const oneAt = 16
	raw, err := syscall.Sysctl("vm.loadavg")
	if err != nil || len(raw) < oneAt+4 {
		return 0
	}
	one := binary.LittleEndian.Uint32([]byte(raw[oneAt : oneAt+4]))
	if one == 0 {
		return 0
	}

	return float64(binary.LittleEndian.Uint32([]byte(raw[:4]))) / float64(one)
}
