package cli

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var signals = regexp.MustCompile("(?m)^\x1b\\]9;4;(\\d);(\\d+)\x07\n")

func TestARunSignalsHowFarItIsAndOnlyGoesUp(t *testing.T) {
	var out bytes.Buffer
	signal := SignalProgress(&out)
	at := time.Unix(0, 0)
	signal.now = func() time.Time {
		at = at.Add(2 * time.Second)

		return at
	}
	progress := NewProgress(signal.Stream())
	progress.Status("starting")
	progress.Plan(1840)
	reading := progress.Phase("reading")
	for done := 0; done <= 1840; done += 20 {
		reading(done, 1840)
	}
	again := progress.Phase("reading what they read")
	again(1, 4)
	progress.Restart(151)
	progress.Start()
	for range 151 {
		progress.Advance("")
	}
	progress.Finish()
	signal.Done()

	written := signals.FindAllStringSubmatch(out.String(), -1)
	if first, last := written[0], written[len(written)-1]; first[1] != "3" || last[1] != "0" || last[2] != "0" {
		t.Errorf("the run opens with %q and ends with %q", first, last)
	}
	before := -1
	for _, one := range written[1 : len(written)-1] {
		percent, _ := strconv.Atoi(one[2])
		if one[1] != "1" || percent <= before || percent > 100 {
			t.Errorf("%q comes after %d%%", one, before)
		}
		before = percent
	}
	if before != 100 {
		t.Errorf("the last number is %d%%", before)
	}
	for _, line := range []string{"Reading 1,840 files\n", "Judging by 151 rules\n"} {
		if strings.Count(out.String(), line) != 1 {
			t.Errorf("the output lacks %q: %q", line, out.String())
		}
	}
	if strings.Contains(out.String(), "detector ") || strings.Contains(out.String(), "reading 20/") {
		t.Errorf("the plain lines came along: %q", out.String())
	}
}

func TestASignalComesAtMostOnceASecond(t *testing.T) {
	var out bytes.Buffer
	signal := SignalProgress(&out)
	at := time.Unix(100, 0)
	signal.now = func() time.Time {
		at = at.Add(100 * time.Millisecond)

		return at
	}
	for done := 1; done <= 100; done++ {
		signal.read("reading " + strconv.Itoa(done) + "/100")
	}
	if sent := strings.Count(out.String(), "9;4;1;"); sent < 8 || sent > 11 {
		t.Errorf("ten seconds gave %d signals", sent)
	}
}

func TestWhatElseARunSaysPassesAsItIs(t *testing.T) {
	var out bytes.Buffer
	signal := SignalProgress(&out)
	signal.Stream().Write([]byte("⚠ a warning 1/2\n"))
	if !strings.HasSuffix(out.String(), "⚠ a warning 1/2\n") {
		t.Errorf("got %q", out.String())
	}
}
