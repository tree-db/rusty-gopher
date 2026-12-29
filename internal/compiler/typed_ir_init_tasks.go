package compiler

// A stock import with a forwarding task can delay an otherwise ready
// package. Only the selected Go exports decide which tasks exist.
import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var typedIRExecutableInitPins = map[string]string{
	"src/cmd/compile/internal/pkginit/init.go": "fe4ca81decad5b2b7c20719db41a867915d4c0e0ee8af8600daad06e5ffa34e9",
	"src/cmd/internal/objabi/path.go":          "ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
	"src/cmd/nm/nm.go":                         "9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
}

// The pinned compiler emits R_INITORDER edges only to imports with an
// init task. Its linker compares the entire encoded task name, including
// the suffix, even for a forwarding task with no init functions.
func typedIRExecutableInitTasks(rows map[string]typedIRSelectedListPackage, edges map[string][]string, launcher string,
	canonical func(string) string, profile typedIRGoEnvironment, probe *exec.Cmd) (map[string]string, error) {
	if launcher == "" {
		return nil, fmt.Errorf("missing executable launcher")
	}
	return typedIRSelectedInitTasks(rows, edges, launcher, canonical, profile, probe)
}

// A production library has no launcher. Its selected root keeps its own
// package symbol, and only its actual import closure belongs to the graph.
func typedIRSelectedInitTasks(rows map[string]typedIRSelectedListPackage, edges map[string][]string, launcher string,
	canonical func(string) string, profile typedIRGoEnvironment, probe *exec.Cmd) (map[string]string, error) {
	for name, digest := range typedIRExecutableInitPins {
		raw, err := externalSourceReadCache(profile.GOROOT, name, 512<<10)
		if err != nil || externalSHA(raw) != digest {
			return nil, fmt.Errorf("different pinned Go executable init-task source: %s", name)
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
			return nil, fmt.Errorf("missing or ambiguous executable export: %s", id)
		}
		info, err := os.Lstat(filename)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 128<<20 {
			return nil, fmt.Errorf("unproved executable export archive: %s", id)
		}
		symbol := typedIRNativeInitExpectedSymbol(canonical(id), launcher)
		if symbolOwners[symbol] != "" {
			return nil, fmt.Errorf("ambiguous executable init-task symbol: %s", id)
		}
		symbols[id], symbolOwners[symbol] = symbol, id
		owners[filename] = id
		args = append(args, filename)
	}
	if len(owners) < 2 {
		return nil, fmt.Errorf("missing executable init-task exports")
	}
	cmd := typedIRFrozenGoCommand(probe, probe.Env, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("start executable init-task inspection: %w", err)
	}
	tasks, err := readTypedIRExecutableInitTasks(bufio.NewScanner(stdout), owners, symbols)
	if err != nil {
		_ = cmd.Process.Kill()
	}
	wait := cmd.Wait()
	if err != nil {
		return nil, err
	}
	if wait != nil {
		return nil, fmt.Errorf("inspect executable init tasks: %w", wait)
	}
	if launcher != "" && (tasks["runtime"] == "" || tasks[launcher] == "") {
		return nil, fmt.Errorf("missing actual executable runtime or launcher init task")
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
				return nil, fmt.Errorf("missing executable init task forwarding %s -> %s", id, dep)
			}
		}
	}
	return tasks, nil
}

func readTypedIRExecutableInitTasks(output *bufio.Scanner, owners, symbols map[string]string) (map[string]string, error) {
	tasks := make(map[string]string)
	output.Buffer(nil, 16<<20)
	for output.Scan() {
		if !bytes.HasSuffix(output.Bytes(), []byte("..inittask")) {
			continue
		}
		line := output.Text()
		file, declaration, ok := strings.Cut(line, ":\t")
		if !ok {
			return nil, fmt.Errorf("different executable init-task symbol listing")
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
			return nil, fmt.Errorf("different executable defined init task: %s", line)
		}
		tasks[owner] = fields[2]
	}
	if err := output.Err(); err != nil {
		return nil, fmt.Errorf("read executable init tasks: %w", err)
	}
	return tasks, nil
}
