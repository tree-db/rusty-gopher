package compiler

import (
	"fmt"
	"os/exec"
	"reflect"
	"slices"
)

const (
	typedIRArchivedUnitDriver    = "src/cmd/go/internal/load/test.go"
	typedIRArchivedUnitDriverSHA = "eda795c8e745df03c8265b9f030dc057900104dfa2df89cfc5112fc77b0dc42e"
)

type typedIRArchivedUnitSource struct {
	base, external string
	defaultGODEBUG string
	runtimeRoots   *typedIRArchivedRuntimeRoots
	initTasks      map[string]string
}

// The pinned driver emits both an ordinary package row and the test
// executable's concrete variants. The existing test selector admits source
// from the real original roots. The synthetic launcher contributes only
// linker metadata to the startup schedule, never bytes, imports for the
// source checker, or a generated command.
func prepareTypedIRArchivedUnitSource(input []typedIRSelectedListPackage, dir string, profile typedIRGoEnvironment, probe *exec.Cmd) (*typedIRArchivedUnitSource, []typedIRSelectedListPackage, error) {
	all := make(map[string]typedIRSelectedListPackage, len(input))
	list := make([]GoPackage, 0, len(input))
	for _, row := range input {
		all[row.ImportPath] = row
		list = append(list, row.GoPackage)
	}
	selection, err := prepareTypedIRTestSelection(list, dir)
	if err != nil {
		return nil, nil, err
	}
	base := all[selection.base]
	launcher := all[selection.base+".test"]
	if base.Module == nil || !base.Module.Main || base.Module.Replace != nil ||
		launcher.ImportPath == "" || launcher.ForTest != "" || launcher.Dir != base.Dir ||
		launcher.Standard || launcher.Goroot || !reflect.DeepEqual(launcher.Module, base.Module) {
		return nil, nil, fmt.Errorf("different actual archived original unit module or launcher")
	}
	unit := &typedIRArchivedUnitSource{base: selection.base, defaultGODEBUG: launcher.DefaultGODEBUG}
	if len(selection.roots) == 2 {
		unit.external = unit.base + "_test"
	}
	tag := " [" + launcher.ImportPath + "]"
	same := selection.roots[0]
	if same != unit.base && same != unit.base+tag ||
		unit.external != "" && selection.roots[1] != unit.external+tag {
		return nil, nil, fmt.Errorf("different actual archived original unit variant identities")
	}
	// The pinned driver imports a package with ordinary Go sources even
	// for external-only tests, using a blank import when needed. Keep
	// only the variant actually linked by the launcher.
	if same != base.ImportPath {
		delete(all, base.ImportPath)
	} else if !slices.Contains(launcher.Imports, same) {
		return nil, nil, fmt.Errorf("missing ordinary package in archived original test launcher: %s", same)
	}
	edges := make(map[string][]string, len(all))
	for _, row := range input {
		id := row.ImportPath
		if id == base.ImportPath && id != same {
			continue
		}
		direct, err := typedIRArchivedDirect(row, all)
		if err != nil {
			return nil, nil, err
		}
		edges[id] = direct
		if id == launcher.ImportPath {
			continue
		}
		if row.Standard && row.Goroot && row.Module == nil && row.ForTest == "" && len(row.ImportMap) == 0 {
			continue
		}
		if _, ok := selection.source[id]; !ok {
			return nil, nil, fmt.Errorf("different actual archived original unit source closure: %s", id)
		}
		logical := selection.logical[id]
		if row.ForTest != "" && (logical != unit.base && logical != unit.external ||
			!reflect.DeepEqual(row.Module, base.Module) || row.Dir != base.Dir) {
			return nil, nil, fmt.Errorf("unsupported archived original unit dependency variant: %s", id)
		}
		// Only the external variant's import of the augmented base
		// changes spelling. Replacements and other mappings do not
		// become ordinary dependency grants.
		for from, to := range row.ImportMap {
			if logical != unit.external || same == unit.base || from != unit.base || to != same ||
				!slices.Contains(row.Imports, to) && !slices.Contains(row.Imports, from) {
				return nil, nil, fmt.Errorf("unsupported archived original unit import remap: %s", id)
			}
		}
	}
	canonical := func(id string) string {
		if name := selection.logical[id]; name != "" {
			return name
		}
		return id
	}
	unit.initTasks, err = typedIRExecutableInitTasks(all, edges, launcher.ImportPath, canonical, profile, probe, captureTypedIRStartupSDK(profile.GOROOT))
	if err != nil {
		return nil, nil, err
	}
	roots, err := typedIRArchivedRuntimeRootPlanWithPriorities(all, edges, launcher.ImportPath, unit.initTasks)
	if err != nil {
		return nil, nil, err
	}
	for _, order := range [][]string{roots.MainOrder, roots.EffectiveOrder} {
		for i, id := range order {
			order[i] = canonical(id)
		}
	}
	unit.runtimeRoots = roots
	view := make([]typedIRSelectedListPackage, 0, len(all)-1)
	for _, row := range input {
		id := row.ImportPath
		if id == launcher.ImportPath || id == base.ImportPath && id != same {
			continue
		}
		if _, ok := selection.source[id]; ok {
			row.ImportPath = canonical(id)
			row.DepOnly = id != same
			row.ForTest = ""
			row.ImportMap = nil
			row.Imports = make([]string, 0, len(edges[id]))
			for _, dep := range edges[id] {
				row.Imports = append(row.Imports, canonical(dep))
			}
		}
		view = append(view, row)
	}
	return unit, view, nil
}

// The ordinary stock inventory helper intentionally excludes tests. This
// path already matched the original local variants and requires the pinned
// Go compiler to use exactly those files, with no generated sources.
func (unit *typedIRArchivedUnitSource) matchesLocalFiles(row typedIRSelectedListPackage) bool {
	if unit == nil || row.ImportPath != unit.base && row.ImportPath != unit.external {
		return false
	}
	if !slices.Equal(row.GoFiles, row.CompiledGoFiles) || len(row.GoFiles) == 0 {
		return false
	}
	for _, name := range row.GoFiles {
		if !typedIRArchiveVisibleGoMember(name) {
			return false
		}
	}
	return true
}
