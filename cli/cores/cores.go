// Package cores says how many cores a run may take: more when the computer has them to spare, fewer when others keep it
// busy or a container limits its memory.
package cores

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// containerLimit is where a container says how much memory it may use.
const containerLimit = "/sys/fs/cgroup/memory.max"

const (
	// sparedCores is how many cores a run takes when no one says and the computer has them to spare.
	sparedCores = 4

	// scarceCores is how many it takes when others keep the computer busy, or a container limits its memory.
	scarceCores = 2
)

// ToSpare is how many cores a run takes when neither the command line nor the config says.
func ToSpare() int {
	_, limited := ContainerMemory()

	return sparedOf(runtime.GOMAXPROCS(0), loadNow(), limited)
}

// sparedOf counts the cores a run may take: load is how many cores the computer keeps busy on average.
func sparedOf(cores int, load float64, limited bool) int {
	if limited || load+sparedCores > float64(cores) {
		return min(scarceCores, cores)
	}

	return sparedCores
}

// ContainerMemory is how much memory the container may use, and whether there is one that limits it.
func ContainerMemory() (int64, bool) {
	written, err := os.ReadFile(containerLimit)
	if err != nil {
		return 0, false
	}
	limit, err := strconv.ParseInt(strings.TrimSpace(string(written)), 10, 64)

	return limit, err == nil
}
