package judge

import (
	"io"
	"math"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/cores"
)

// sparing runs the rules one after another. What they work out about the whole project stays for the next rule, until it
// takes more than half of the memory there is: then it goes, and a rule that needs it works it out again.
func sparing(tasks []Task, room uint64, progress *cli.Progress, warn io.Writer) Judgement {
	progress.Start()
	mostHeld := room

	var judgement Judgement
	for _, task := range tasks {
		if heldNow() > mostHeld {
			for _, other := range tasks {
				other.Codebase.LetGo()
			}
			runtime.GC()
			// What is left is the project itself, which no rule can do without: only what grows on top of it can go.
			mostHeld = max(room, heldNow()+heldNow()/3)
		}
		result := try(task, warn)
		progress.Advance("")
		judgement.Findings = append(judgement.Findings, result.findings...)
		if result.skipped != "" {
			judgement.Skipped = append(judgement.Skipped, result.skipped)
		}
	}
	judgement.Findings = Twinned(judgement.Findings)

	return judgement
}

func roomForAnalyses(limit int64) uint64 {
	if limit <= 0 || limit == math.MaxInt64 {
		return math.MaxUint64
	}

	return uint64(limit) / 2
}

func heldNow() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

// tidyPercent is how much garbage may pile up on what is held before Go cleans up, against 100 where memory is no
// matter: a check of 6300 files then peaks at half of what it did (docs/memory.md).
const tidyPercent = 25

// roomyPercent is how much garbage may pile up where nothing limits the memory: a tenth less work than at 100, for half
// as much memory again.
const roomyPercent = 200

// tidyLess has Go clean up less often where nothing limits the memory and whoever started the run did not say.
func tidyLess(limited bool) {
	if !limited && os.Getenv("GOGC") == "" {
		debug.SetGCPercent(roomyPercent)
	}
}

// stayWithinTheContainer has Go clean up sooner in a container with a limit, and before it reaches that limit, unless
// whoever started it said how far it may go. The readers of the other languages run beside it and need the rest.
func stayWithinTheContainer() {
	limit, limited := cores.ContainerMemory()
	if !limited {
		tidyLess(limited)

		return
	}
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(tidyPercent)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(limit / 100 * 85)
	}
}
