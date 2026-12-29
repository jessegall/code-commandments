// Package caches is `cache`: what every project on this computer keeps between runs, how much it takes, and clearing it.
package caches

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/workspace"
)

// Command is `cache`.
type Command struct{}

func (Command) Names() []string {
	return []string{"cache"}
}

func (c Command) Help() help.Help {
	return help.Of("Show what every project on this computer keeps between runs, or clear it.").
		Form("cache", "the size of each project's cache, when it was last used, and the limit they share").
		Form("cache clear [--all]", "remove this project's cache; the next run reads every file again").
		Option("--all", "with `clear`, remove the cache of every project").
		Note("`cache_hours` in .commandments/config.json says how long an unused cache is kept, and `cache_gigabytes` " +
			"the most all projects hold together. Clear while no check is running: one that is may miss files it had counted on.")
}

func (c Command) Run(in *cli.Input, console cli.Console) (int, error) {
	root, err := os.Getwd()
	if err != nil {
		return 0, err
	}
	project := workspace.ConsumerRoot(root)
	if chosen, err := config.Load(project); err == nil {
		cache.KeepFor(chosen.CacheHours)
		cache.LimitTo(chosen.CacheGigabytes)
	}

	switch verb, named := in.FirstArgument(); {
	case !named:
		return show(console), nil
	case verb == "clear":
		return clear(workspace.SharedFolder(project), in.HasFlag("all"), console)
	default:
		return help.Usage(console.Err, c, "cache knows no `"+verb+"`"), nil
	}
}

type holding struct {
	cache.Place
	size int64
	used time.Time
}

func show(console cli.Console) int {
	var held []holding
	var total int64
	for _, place := range cache.Places() {
		if size, used := place.Holds(); size > 0 {
			held = append(held, holding{place, size, used})
			total += size
		}
	}
	slices.SortFunc(held, func(a, b holding) int { return cmp.Compare(b.size, a.size) })
	for _, each := range held {
		console.Say(fmt.Sprintf("%9s  %s, last used %s", written(each.size), each.Project, each.used.Format("2006-01-02 15:04")))
	}

	limit := "cache_gigabytes"
	if _, chosen := cache.ChosenLimit(); !chosen {
		limit = "follows the free disk space"
	}
	console.Say(fmt.Sprintf("%9s  in all, of at most %s (%s); what goes unused for %g hours is removed",
		written(total), written(cache.Limit(total)), limit, cache.KeptFor().Hours()))

	return 0
}

func clear(shared string, all bool, console cli.Console) (int, error) {
	var freed int64
	for _, place := range cache.Places() {
		if !all && place.Folder != shared {
			continue
		}
		size, _ := place.Holds()
		if err := place.Clear(); err != nil {
			return 0, err
		}
		freed += size
	}
	console.Say("Cleared " + written(freed) + ".")

	return 0, nil
}

func written(bytes int64) string {
	const megabyte = 1 << 20
	if bytes >= cache.Gigabyte {
		return fmt.Sprintf("%.1f GB", float64(bytes)/cache.Gigabyte)
	}

	return fmt.Sprintf("%.1f MB", float64(bytes)/megabyte)
}
