package compiler

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
	// The ordinary companion of the augmented source is not linked.
	// Every other nonstock row must be reachable from the original
	// variants. Launcher-only stock metadata grants no lowered behavior.
	delete(all, base.ImportPath)
	if same == base.ImportPath {
		all[same] = base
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
	unit.initTasks, err = typedIRArchivedUnitInitTasks(all, edges, launcher.ImportPath, canonical, profile, probe)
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

var typedIRArchivedUnitInitPins = map[string]string{
	"src/cmd/compile/internal/pkginit/init.go": "fe4ca81decad5b2b7c20719db41a867915d4c0e0ee8af8600daad06e5ffa34e9",
	"src/cmd/internal/objabi/path.go":          "ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
	"src/cmd/nm/nm.go":                         "9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
}

// The pinned compiler emits R_INITORDER edges only to imports with an
// init task. Its linker compares the entire encoded task name, including
// the suffix, even for a forwarding task with no init functions.
func typedIRArchivedUnitInitTasks(rows map[string]typedIRSelectedListPackage, edges map[string][]string, launcher string,
	canonical func(string) string, profile typedIRGoEnvironment, probe *exec.Cmd) (map[string]string, error) {
	for name, digest := range typedIRArchivedUnitInitPins {
		raw, err := externalSourceReadCache(profile.GOROOT, name, 512<<10)
		if err != nil || externalSHA(raw) != digest {
			return nil, fmt.Errorf("different pinned Go original unit init-task source: %s", name)
		}
	}
	ids := typedIRArchivedMapKeys(rows)
	slices.Sort(ids)
	owners := make(map[string]string, len(rows))
	symbols := make(map[string]string, len(rows))
	symbolOwners := make(map[string]string, len(rows))
	args := []string{"tool", "nm", "-sort", "none"}
	for _, id := range ids {
		row := rows[id]
		if id == "unsafe" && row.Standard && row.Goroot && row.Export == "" {
			continue // the pinned compiler supplies this pseudo-package
		}
		filename := row.Export
		if !filepath.IsAbs(filename) || filepath.Clean(filename) != filename || !in(profile.GOCACHE, filename) ||
			strings.ContainsAny(filename, "\r\n\t") || owners[filename] != "" {
			return nil, fmt.Errorf("missing or ambiguous archived original unit export: %s", id)
		}
		info, err := os.Lstat(filename)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 128<<20 {
			return nil, fmt.Errorf("unproved archived original unit export archive: %s", id)
		}
		symbol := typedIRNativeInitExpectedSymbol(canonical(id), launcher)
		if symbolOwners[symbol] != "" {
			return nil, fmt.Errorf("ambiguous archived original unit init-task symbol: %s", id)
		}
		symbols[id], symbolOwners[symbol] = symbol, id
		owners[filename] = id
		args = append(args, filename)
	}
	if len(owners) < 2 {
		return nil, fmt.Errorf("missing archived original unit init-task exports")
	}
	cmd := typedIRFrozenGoCommand(probe, probe.Env, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("start archived original unit init-task inspection: %w", err)
	}
	tasks, err := readTypedIRArchivedUnitInitTasks(bufio.NewScanner(stdout), owners, symbols)
	if err != nil {
		_ = cmd.Process.Kill()
	}
	wait := cmd.Wait()
	if err != nil {
		return nil, err
	}
	if wait != nil {
		return nil, fmt.Errorf("inspect archived original unit init tasks: %w", wait)
	}
	if tasks["runtime"] == "" || tasks[launcher] == "" {
		return nil, fmt.Errorf("missing actual archived original unit runtime or launcher init task")
	}
	// Taskless packages form a closed dependency set. Keep every source
	// and stock identity in the receipt, but schedule that set before any
	// ready task so it cannot impose a dependency missing from the linker.
	for _, id := range ids {
		if tasks[id] != "" {
			continue
		}
		for _, dep := range edges[id] {
			if tasks[dep] != "" {
				return nil, fmt.Errorf("missing archived original unit init task forwarding %s -> %s", id, dep)
			}
		}
	}
	return tasks, nil
}

func readTypedIRArchivedUnitInitTasks(output *bufio.Scanner, owners, symbols map[string]string) (map[string]string, error) {
	tasks := make(map[string]string)
	output.Buffer(nil, 16<<20)
	for output.Scan() {
		if !bytes.HasSuffix(output.Bytes(), []byte("..inittask")) {
			continue
		}
		line := output.Text()
		file, declaration, ok := strings.Cut(line, ":\t")
		if !ok {
			return nil, fmt.Errorf("different archived original unit init-task symbol listing")
		}
		owner := owners[file]
		if owner == "" {
			owner = owners[strings.TrimSuffix(file, "(_go_.o)")]
		}
		fields := strings.Fields(declaration)
		if len(fields) == 2 && fields[0] == "U" {
			continue // a reference from an importing archive
		}
		if owner == "" || len(fields) != 3 || fields[2] != symbols[owner] || tasks[owner] != "" ||
			fields[1] != "D" && fields[1] != "B" {
			return nil, fmt.Errorf("different archived original unit defined init task: %s", line)
		}
		tasks[owner] = fields[2]
	}
	if err := output.Err(); err != nil {
		return nil, fmt.Errorf("read archived original unit init tasks: %w", err)
	}
	return tasks, nil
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
