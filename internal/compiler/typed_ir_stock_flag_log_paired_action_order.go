package compiler

// Prospective guarded action order after the pure mixed nomination. This
// must be separately qualified against actual archive task evidence before
// any provider consumes it. No registry or runtime hook is present.
import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sort"
)

type typedIRMixedFlagLogActionOrder struct {
	nomination  *typedIRMixedFlagLogNomination
	actions     []string
	fingerprint [32]byte // emitted stable identity
	custodyFingerprint [32]byte // private exact archive location identity
}

func prepareTypedIRMixedFlagLogActionOrder(r *typedIRMixedFlagLogNomination) (typedIRMixedFlagLogActionOrder, error) {
	bad := func(s string) (typedIRMixedFlagLogActionOrder, error) {
		return typedIRMixedFlagLogActionOrder{}, fmt.Errorf("unproved exact paired stock archive task order: %s", s)
	}
	if r == nil || r.program == nil || r.bindings == nil || !r.matches(r.program, r.bindings) {
		return bad("actual unchanged paired nomination")
	}
	p := r.program
	metadata := map[string]GoPackage{}
	deps := map[string][]string{}
	locals := map[string]IRPackageID{}
	add := func(path string, m GoPackage) bool {
		if path == "" || m.ImportPath != path {
			return false
		}
		if _, ok := metadata[path]; ok {
			return false
		}
		for a, b := range m.ImportMap {
			if a != b {
				return false
			}
		}
		names := map[string]bool{}
		for _, d := range m.Imports {
			if d == "" || names[d] {
				return false
			}
			names[d] = true
		}
		metadata[path] = m
		deps[path] = typedIRMixedFlagLogNames(names)
		return true
	}
	for _, path := range r.stock {
		m, ok := p.StockProfile.packages[path]
		if !ok || !m.Standard || !m.Goroot || m.ForTest != "" || !p.StockPaths[path] || !add(path, m) {
			return bad("actual selected stock metadata")
		}
	}
	if len(metadata) != len(p.StockProfile.packages) {
		return bad("incomplete actual selected roster")
	}
	mainPath := ""
	for i := 1; i < len(p.Packages); i++ {
		row := p.Packages[i]
		source := p.SourcePackage(row.ID)
		if row.ID != IRPackageID(i) || source == nil || source.Type == nil || !source.Type.Complete() || source.Type.Path() != row.Path || source.ImportPath != row.Path || source.Standard || source.Goroot || source.Module == nil || !source.Module.Main || source.Module.Dir == "" || source.ForTest != "" || p.packageIDs[source.Type] != row.ID || !add(row.Path, source.GoPackage) {
			return bad("actual generated local selected metadata")
		}
		if row.ID == r.entry.Package {
			if source.DepOnly || source.Name != "main" || source.Type.Name() != "main" {
				return bad("actual selected command")
			}
			mainPath = row.Path
		} else if !source.DepOnly {
			return bad("actual selected dependency")
		}
		locals[row.Path] = row.ID
	}
	if mainPath == "" {
		return bad("missing command task")
	}
	names := make([]string, 0, len(deps))
	for path, ds := range deps {
		names = append(names, path)
		for _, d := range ds {
			if _, ok := deps[d]; !ok {
				return bad("missing actual selected import edge")
			}
		}
	}
	sort.Strings(names)
	reached := map[string]bool{}
	var visit func(string)
	visit = func(path string) {
		if reached[path] {
			return
		}
		reached[path] = true
		for _, d := range deps[path] {
			visit(d)
		}
	}
	visit(mainPath)
	if len(reached) != len(deps) {
		return bad("unrelated selected row")
	}
	// Use the existing exact selected archive .inittask census, not raw
	// import path readiness. Preserve its taskless/carrier distinctions.
	tasks, ok := typedIRSelectedStartupTaskCensus(p, metadata, mainPath)
	if !ok || len(tasks) != len(deps) || tasks[mainPath].size <= 8 {
		return bad("actual selected archive task roster")
	}
	active := []string{}
	symbols := map[string]bool{}
	for path, ds := range deps {
		task, ok := tasks[path]
		if !ok {
			return bad("missing selected archive task")
		}
		if task.size > 0 {
			if symbols[task.symbol] {
				return bad("duplicate archive task symbol")
			}
			symbols[task.symbol] = true
			active = append(active, path)
		}
		for _, d := range ds {
			if task.size == 0 && tasks[d].size > 0 {
				return bad("taskless carrier dependency")
			}
		}
	}
	taskReach := func(root string) map[string]bool {
		seen := map[string]bool{}
		var walk func(string)
		walk = func(path string) {
			if seen[path] || tasks[path].size == 0 {
				return
			}
			seen[path] = true
			for _, d := range deps[path] {
				walk(d)
			}
		}
		walk(root)
		return seen
	}
	if tasks["runtime"].size < 8 || len(taskReach(mainPath)) != len(active) {
		return bad("actual runtime/command task closure")
	}
	for path := range taskReach("runtime") {
		if locals[path] != 0 {
			return bad("runtime task reaches generated source")
		}
	}
	for path, id := range locals {
		if id != r.entry.Package && tasks[path].size > 8 {
			return bad("actual earlier local archive has observable init")
		}
	}
	// The represented stock actions must each be an actual non-carrier
	// task, and may not execute before any dependency or after local main.
	wanted := map[string]bool{"iter": true, "flag": true, "log": true}
	for path := range wanted {
		if tasks[path].size <= 8 {
			return bad("missing represented non-carrier stock action " + path)
		}
	}
	sort.Slice(active, func(i, j int) bool { return tasks[active[i]].symbol < tasks[active[j]].symbol })
	seen := map[string]bool{}
	order := []string{}
	projected := []string{}
	for len(order) < len(active) {
		next := ""
		for _, path := range active {
			if seen[path] {
				continue
			}
			ready := true
			for _, d := range deps[path] {
				if tasks[d].size > 0 && !seen[d] {
					ready = false
					break
				}
			}
			if ready {
				next = path
				break
			}
		}
		if next == "" {
			return bad("cyclic selected archive readiness")
		}
		seen[next] = true
		order = append(order, next)
		if wanted[next] {
			projected = append(projected, next)
		}
		if next == mainPath && len(projected) != len(wanted) {
			return bad("represented stock action after actual command initializer")
		}
	}
	if len(projected) != len(wanted) || projected[0] != "iter" {
		return bad("different actual represented stock predecessor")
	}
	fingerprint, custody := typedIRMixedFlagLogFingerprints(names, locals, tasks, deps, order, r.order, projected)
	return typedIRMixedFlagLogActionOrder{nomination:r, actions:projected, fingerprint:fingerprint, custodyFingerprint:custody}, nil
}

// The archive census still checks exact host paths and physical bytes. Keep
// that path-sensitive custody seal private; receipts describe the ordered
// selected archive identities without leaking the cache root.
func typedIRMixedFlagLogFingerprints(names []string, locals map[string]IRPackageID, tasks map[string]typedIRSelectedStartupArchiveTask, deps map[string][]string, order []string, localOrder []IRPackageID, projected []string) ([32]byte, [32]byte) {
	var public, custody bytes.Buffer
	both := func(format string, args ...any) {
		fmt.Fprintf(&public, format, args...)
		fmt.Fprintf(&custody, format, args...)
	}
	for _, path := range names {
		task := tasks[path]
		fmt.Fprintf(&public, "row=%q local=%d bytes=%d digest=%x symbol=%q size=%d\n", path, locals[path], task.bytes, task.digest, task.symbol, task.size)
		fmt.Fprintf(&custody, "row=%q local=%d archive=%q bytes=%d digest=%x symbol=%q size=%d\n", path, locals[path], task.export, task.bytes, task.digest, task.symbol, task.size)
		for _, d := range deps[path] {
			both("edge=%q\n", d)
		}
	}
	for _, path := range order {
		both("ready=%q\n", path)
	}
	for _, id := range localOrder {
		both("local=%d\n", id)
	}
	for _, path := range projected {
		both("represented=%q\n", path)
	}
	return sha256.Sum256(public.Bytes()), sha256.Sum256(custody.Bytes())
}
