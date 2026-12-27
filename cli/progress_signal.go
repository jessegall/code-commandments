package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ProgressFlag asks a run to say how far it is in the sequence terminals know for it, so a program can show it.
const ProgressFlag = "progress"

// readingShare is the part of the percentage that the reading of the files fills; the rules fill the rest. Reading takes a
// third of the time in a first run and nearly all of it in a later one, whose answers are remembered, so it is between the two.
// docs/memory.md holds the run it was measured on.
const readingShare = 50

// ProgressSignal writes how far a run is as a percentage, and a line for each phase it enters. The number counts work
// that is done, files read and then rules answered, and never goes back. Each number ends its line, as a container's log
// is handed on by whole lines.
type ProgressSignal struct {
	mu     sync.Mutex
	stream io.Writer
	now    func() time.Time
	last   signalled
	phase  string
}

// signalled is the last percentage that was written, and when.
type signalled struct {
	percent int
	at      time.Time
}

// SignalProgress says that a run has begun and cannot tell yet how far it is.
func SignalProgress(stream io.Writer) *ProgressSignal {
	signal := &ProgressSignal{stream: stream, now: time.Now, last: signalled{percent: -1}}
	signal.write(3, 0)

	return signal
}

// Stream is where the run writes: its progress becomes the signal, and everything else passes as it is.
func (s *ProgressSignal) Stream() io.Writer {
	return ProgressRelay{Writer: s.stream, Send: s.read}
}

// Done says that the run is over, however it ended.
func (s *ProgressSignal) Done() {
	s.write(0, 0)
}

func (s *ProgressSignal) read(line string) {
	at := strings.LastIndex(line, " ")
	if at < 0 {
		return
	}
	_, done, total, isProgress := PlainProgressOf("at " + line[at+1:])
	if !isProgress || total == 0 {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	percent := done * readingShare / total
	if line[:at] == counting("judging") {
		percent = readingShare + done*(100-readingShare)/total
		s.enter("judging", "Judging by "+amount(total, "rule"))
	} else {
		s.enter("reading", "Reading "+amount(total, "file"))
	}
	if moment := s.now(); percent > s.last.percent && moment.Sub(s.last.at) >= time.Second {
		s.last = signalled{percent, moment}
		s.write(1, percent)
	}
}

func (s *ProgressSignal) enter(phase, says string) {
	if s.phase != phase {
		s.phase = phase
		fmt.Fprintln(s.stream, says)
	}
}

// write is the sequence of a state and a percentage: 1 is busy, 3 is busy without a number, 0 is over.
func (s *ProgressSignal) write(state, percent int) {
	fmt.Fprintf(s.stream, "\x1b]9;4;%d;%d\x07\n", state, percent)
}

// amount is a number of things as a person reads it, such as 8,602 files.
func amount(number int, thing string) string {
	written := strconv.Itoa(number)
	for at := len(written) - 3; at > 0; at -= 3 {
		written = written[:at] + "," + written[at:]
	}
	if number == 1 {
		return written + " " + thing
	}

	return written + " " + thing + "s"
}
