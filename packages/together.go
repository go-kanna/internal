package packages

import (
	"path/filepath"
	"slices"
	"sync"
)

type group struct {
	dirs  []string
	loads map[kind]*Set // nil where each directory has to be loaded by itself
}

type kind struct {
	tags                   string
	tests, typesInfo, deps bool
}

var (
	groupsMu sync.Mutex
	groups   = make(map[string]*group) // by directory
)

// Together has every Load of the package in one of dirs, given by absolute path, load those of all of them once and
// take its own from there, until release is called. The files have to stay as they are until then, and the loads have
// to come one after the other.
//
// A package with an error is for its own Load to report, and to set aside what is stale in it, so with an error in any
// of the packages, each is loaded by itself.
func Together(dirs []string) (release func()) {
	g := &group{dirs: slices.Compact(slices.Sorted(slices.Values(dirs))), loads: make(map[kind]*Set)}
	groupsMu.Lock()
	defer groupsMu.Unlock()
	for _, dir := range g.dirs {
		groups[dir] = g
	}
	return func() {
		groupsMu.Lock()
		defer groupsMu.Unlock()
		for _, dir := range g.dirs {
			delete(groups, dir)
		}
	}
}

func loadTogether(patterns []string, cfg Config) (Set, bool) {
	dir, err := filepath.Abs(cfg.Dir)
	if err != nil || cfg.Overlay != nil || len(patterns) > 1 || len(patterns) == 1 && patterns[0] != "." {
		return Set{}, false
	}
	groupsMu.Lock()
	g := groups[dir]
	groupsMu.Unlock()
	if g == nil || len(g.dirs) < 2 {
		return Set{}, false
	}

	k := kind{tags: cfg.Tags, tests: cfg.Tests, typesInfo: cfg.TypesInfo, deps: cfg.Deps}
	all, ok := g.loads[k]
	if !ok {
		all = g.load(cfg)
		g.loads[k] = all
	}
	if all == nil {
		return Set{}, false
	}
	own := slices.DeleteFunc(slices.Clone(all.Packages), func(p *Package) bool { return dirOf(p) != dir })
	return Set{Packages: own, Fset: all.Fset}, len(own) > 0
}

// load loads the packages of g as cfg says, or returns nil if one of them has to be loaded by itself.
func (g *group) load(cfg Config) *Set {
	cfg.Dir = g.dirs[0]
	set, err := load(g.dirs, cfg, nil)
	if err != nil || len(set.Diags) > 0 ||
		slices.ContainsFunc(set.Packages, func(p *Package) bool { return dirOf(p) == "" }) {
		return nil
	}
	return &set
}

func dirOf(p *Package) string {
	if len(p.GoFiles) == 0 {
		return ""
	}
	return filepath.Dir(p.GoFiles[0])
}
