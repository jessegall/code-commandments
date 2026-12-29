package cores

import (
	"math"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

func TestTheLoadIsWhatTheSystemSaysItIs(t *testing.T) {
	said, err := exec.Command("sysctl", "-n", "vm.loadavg").Output()
	if err != nil {
		t.Skip("no sysctl here")
	}
	want, err := strconv.ParseFloat(strings.Fields(string(said))[1], 64)
	if err != nil {
		t.Fatal(err)
	}
	if got := loadNow(); math.Abs(got-want) > 1+want/4 {
		t.Errorf("the load is read as %.2f, the system says %.2f", got, want)
	}
}
