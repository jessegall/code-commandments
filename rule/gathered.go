package rule

import (
	"slices"

	"github.com/jessegall/code-commandments/engine"
)

const lookedForGroup = "group"

const itsGroups = "\x00groups"

// Gathering is a rule that puts what it reads in each file into groups over the whole tree, and answers for a file from
// the groups that file has a part in. It is asked again only for the files that share a group with a changed one.
type Gathering interface {
	GathersGroups() bool
	Gather(codebase *engine.Codebase, remembered *engine.Remembered) (engine.LookingFind, func(lookup uint64) uint64)
}

// GathersGroups says whether the rule reads its rows file by file, groups them once, and reports a node of the file a
// row came from: then a file's answer hangs on its own rows and on the other rows of their groups alone.
func (r Rule) GathersGroups() bool {
	written := r.read.Find
	if written.From == nil || len(written.Relations) > 0 || r.readsMoreThanItNames() {
		return false
	}
	for _, name := range written.From {
		_, isProgram := programRelations[name]
		if isProgram || name == commentSource || name == importsSource {
			return false
		}
	}
	grouped := -1
	for at, step := range written.Pipeline {
		switch {
		case step.GroupBy != nil && grouped < 0:
			grouped = at
		case step.GroupBy != nil, step.Join != "", step.OrderBy != nil, step.FirstBy != nil, step.Limit != nil:
			return false
		case grouped < 0 && step.Distinct != nil:
			return false
		}
	}

	return grouped >= 0 && r.reportsWhereItRead(grouped)
}

// reportsWhereItRead says whether what the pipeline emits is the node a row started from, or one written around it.
func (r Rule) reportsWhereItRead(grouped int) bool {
	written := r.read.Find
	emit := written.Pipeline[len(written.Pipeline)-1].Emit
	if emit == nil || !emit.IsReference() {
		return false
	}
	path := emit.Reference
	if path[0] == "row" {
		path = path[1:]
	}
	if len(path) != 1 {
		return false
	}
	name := path[0]
	for at, step := range slices.Backward(written.Pipeline) {
		projected, isProjected := step.Project[name]
		if !isProjected {
			continue
		}
		if at > grouped || !projected.IsReference() {
			return false
		}
		if projected.Name() == name && len(projected.Reference) == 1 {
			continue
		}

		return projected.Name() == written.As && !slices.ContainsFunc(projected.Reference[1:], func(role string) bool { return role != "parent" })
	}

	return name == written.As
}

// grouping is one rule's groups over the files a codebase reports.
type grouping struct {
	rule   Rule
	asked  file
	run    rows
	split  int
	scope  []*engine.File
	parts  map[string]engine.Looked
	shared map[uint64][]string
	rows   map[string][]row
}

// Gather is how the rule finds what it reports from its groups, and what each lookup of it gives, once it knows which
// groups every file has a part in: from what it remembers, and by reading the files it does not know.
func (r Rule) Gather(codebase *engine.Codebase, remembered *engine.Remembered) (engine.LookingFind, func(lookup uint64) uint64) {
	part := r.JudgedIn(codebase)
	asked := r.compiled()
	evaluating := evaluation{definitions: asked.Definitions, parameters: r.parameters(), codebase: part, kept: keepingAnswers(asked.Definitions), walks: &fileWalks{}, looked: &lookups{codebase: part}}
	g := &grouping{rule: r, asked: asked, scope: part.Reported(), shared: map[uint64][]string{}, rows: map[string][]row{}}
	g.run = rows{evaluating, part, asked.Find.Relations, map[string][]value{}}
	g.run.evaluation.relations = g.run.relationRows
	g.split = slices.IndexFunc(asked.Find.Pipeline, func(step stage) bool { return step.GroupBy != nil })

	named := whatLookupsGive(r, codebase)
	g.parts = remembered.Parts(part, g.partsIn, named)
	for _, file := range g.scope {
		for _, group := range g.parts[file.Path].Keys {
			g.shared[group] = append(g.shared[group], file.Path)
		}
	}
	standing, _ := codebase.PrintAcross()
	prints := make(map[string]uint64, len(g.scope))
	for _, file := range g.scope {
		prints[file.Path], _ = standing(file)
	}

	// Every file with a part in a group asks what it gives, so it is worked out once: a group may hold most of the tree.
	gave := map[uint64]uint64{}

	return g.find, func(lookup uint64) uint64 {
		holding, isGroup := g.shared[lookup]
		if !isGroup {
			return named(lookup)
		}
		if print, known := gave[lookup]; known {
			return print
		}
		given := make([]uint64, len(holding))
		for at, path := range holding {
			given[at] = prints[path]
		}

		gave[lookup] = engine.PrintOfAll(given)

		return gave[lookup]
	}
}

// partsIn reads the rows of some files and says which groups each has a part in.
func (g *grouping) partsIn(paths []string) map[string]engine.Looked {
	defer g.run.evaluation.walks.count()
	parts := make(map[string]engine.Looked, len(paths))
	started := map[string][]row{}
	if len(paths) > 0 {
		for _, name := range g.asked.Find.From {
			kinds, _ := selected([]string{name})
			for _, site := range g.run.codebase.Reporting(paths...).WhereKind(kinds...).Get() {
				started[site.File()] = append(started[site.File()], row{}.with(g.asked.Find.As, known(site)))
			}
		}
	}
	for _, path := range paths {
		looked := g.run.evaluation.looked
		looked.begin()
		read := g.run.stages(started[path], g.asked.Find.Pipeline[:g.split])
		g.rows[path] = g.run.grouped(read, *g.asked.Find.Pipeline[g.split].GroupBy)
		part := engine.Looked{Up: looked.end()}
		for _, each := range g.rows[path] {
			part.Keys = append(part.Keys, g.groupOf(each))
		}
		parts[path] = part
	}

	return parts
}

func (g *grouping) keyed(each row) string {
	key, _ := each.named(groupName(*g.asked.Find.Pipeline[g.split].GroupBy))

	return key.String()
}

func (g *grouping) groupOf(each row) uint64 {
	return lookup(g.run.codebase, lookedForGroup, g.keyed(each))
}

// find answers for the files a codebase reports, from every row of the groups they have a part in.
func (g *grouping) find(codebase *engine.Codebase) ([]engine.Match, map[string][]uint64) {
	defer g.run.evaluation.walks.count()
	looked := map[string][]uint64{}
	wanted, needed := map[uint64]bool{}, map[string]bool{}
	for _, file := range g.rule.JudgedIn(codebase).Reported() {
		part := g.parts[file.Path]
		looked[file.Path] = append(looked[file.Path], part.Up...)
		for _, group := range part.Keys {
			wanted[group] = true
			for _, path := range g.shared[group] {
				needed[path] = true
			}
		}
	}
	var unread []string
	for _, file := range g.scope {
		if _, read := g.rows[file.Path]; needed[file.Path] && !read {
			unread = append(unread, file.Path)
		}
	}
	g.partsIn(unread)

	var groups []row
	var members [][]value
	at, name := map[string]int{}, groupName(*g.asked.Find.Pipeline[g.split].GroupBy)
	for _, file := range g.scope {
		if !needed[file.Path] {
			continue
		}
		for _, each := range g.rows[file.Path] {
			if !wanted[g.groupOf(each)] {
				continue
			}
			key := g.keyed(each)
			more, _ := each.named("rows")
			joining, _ := listOf(more)
			met, isMet := at[key]
			if !isMet {
				met = len(groups)
				at[key] = met
				groups, members = append(groups, each), append(members, nil)
			}
			members[met] = append(members[met], joining...)
		}
	}
	for met, group := range groups {
		value, _ := group.named(name)
		groups[met] = row{}.with(name, value).with("rows", known(members[met]))
	}

	var emitted []row
	for _, group := range groups {
		g.run.evaluation.looked.begin()
		emitted = append(emitted, g.run.stages([]row{group}, g.asked.Find.Pipeline[g.split+1:])...)
		print := g.groupOf(group)
		made := append(g.run.evaluation.looked.end(), print)
		for _, path := range g.shared[print] {
			if up, isAsked := looked[path]; isAsked {
				looked[path] = append(up, made...)
			}
		}
	}
	for path, up := range looked {
		slices.Sort(up)
		looked[path] = slices.Clip(slices.Compact(up))
	}

	return reported(g.asked, emitted).Found, looked
}
