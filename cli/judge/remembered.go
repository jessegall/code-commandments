package judge

import (
	"path/filepath"
	"time"

	"github.com/jessegall/code-commandments/bridge"
	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/rule"
)

const (
	pluginData = workspace.PluginDataVariable

	rememberedDetectorsFile = "detector-memories.json"
)

// Remembered is what one run keeps for the next in its project's own folder, good only for the build that wrote it: what every detector answered for each file's contents. It lives at the journal of the project root when the journal drives the project, and under the user's cache otherwise: one folder per project that all its worktrees share, so the plugin's runs, queued runs and runs started by hand remember together and claim the same project. Finding it also hands on how long and how large the project lets the cache be, so the run and every bridge it starts keep to them, and brings the caches of all projects under that size.
type Remembered struct {
	Memories rule.MemoryFile
}

func RememberedFor(project string, warn func(...string)) (Remembered, bool) {
	if chosen, err := config.Load(project); err == nil {
		cache.KeepFor(chosen.CacheHours)
		cache.LimitTo(chosen.CacheGigabytes)
	}
	cache.KeepWithinLimit(time.Now())

	folder := rememberedFolder(project)
	if folder == "" {
		return Remembered{}, false
	}

	if space := workspace.At(project, ""); space.IsJournalDriven() {
		cache.KeepIn(folder)
	}

	return Remembered{
		Memories: rule.MemoryFile{Memories: rule.EveryMemory(), Path: filepath.Join(folder, rememberedDetectorsFile), Build: bridge.Build(), Warn: warn},
	}, true
}

func rememberedFolder(project string) string {
	return workspace.SharedFolder(project)
}

func (r Remembered) Load() {
	r.Memories.Load()
}

func (r Remembered) Save() {
	r.Memories.Save()
}
