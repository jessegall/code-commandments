//go:build !darwin

package cores

import (
	"os"
	"strconv"
	"strings"
)

// loadNow is how many processes wanted a core over the last minute, on average, and nought where the system keeps no
// such number.
func loadNow() float64 {
	written, _ := os.ReadFile("/proc/loadavg")
	lastMinute, _, _ := strings.Cut(string(written), " ")
	load, _ := strconv.ParseFloat(lastMinute, 64)

	return load
}
