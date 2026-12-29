package compiler

// A stock import with a forwarding task can delay an otherwise ready
// package. Only the selected Go exports decide which tasks exist.
import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var typedIRExecutableInitPins = map[string]string{
	"src/cmd/internal/buildid/buildid.go":      "1eff2e4edf98e48bb6c7a97558fa139697c2528380350da7cd754df744de8fb1",
	"src/cmd/compile/internal/pkginit/init.go": "fe4ca81decad5b2b7c20719db41a867915d4c0e0ee8af8600daad06e5ffa34e9",
	"src/cmd/internal/objabi/path.go":          "ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
	"src/cmd/nm/nm.go":                         "9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
}

// The pinned gc archive starts with the package definition. Inspect its
// build ID within the same 1024-byte prefix used by cmd/internal/buildid.
func typedIRInitArchiveID(prefix []byte, selected string) bool {
	lines := bytes.SplitN(prefix, []byte{'\n'}, 5)
	return selected != "" && len(lines) == 5 && string(lines[0]) == "!<arch>" &&
		bytes.HasPrefix(lines[1], []byte("__.PKGDEF ")) && bytes.HasPrefix(lines[2], []byte("go object ")) &&
		string(lines[3]) == "build id "+strconv.Quote(selected)
}

// nm must inspect the bytes we checked. Never reopen a cache path after
// validating its ID or hard-link a mutable cache entry into the snapshot.
func snapshotTypedIRInitArchive(row typedIRSelectedListPackage, id, dest string, remaining int64) (int64, error) {
	info, err := os.Lstat(row.Export)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 128<<20 || info.Size() > remaining {
		return 0, fmt.Errorf("unproved executable export archive: %s", id)
	}
	src, err := os.Open(row.Export)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	same := func() bool {
		now, err := src.Stat()
		return err == nil && os.SameFile(info, now) && now.Size() == info.Size() && now.ModTime().Equal(info.ModTime())
	}
	if !same() {
		return 0, fmt.Errorf("changed executable export archive: %s", id)
	}
	out, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, io.LimitReader(src, info.Size()+1))
	var prefix [1024]byte
	size, readErr := out.ReadAt(prefix[:], 0)
	closeErr := out.Close()
	if copyErr != nil || n != info.Size() || !same() || readErr != nil && readErr != io.EOF || closeErr != nil {
		return 0, fmt.Errorf("could not snapshot executable export archive: %s", id)
	}
	if !typedIRInitArchiveID(prefix[:size], row.BuildID) {
		return 0, fmt.Errorf("different executable export build ID: %s", id)
	}
	return n, nil
}

// The pinned compiler emits R_INITORDER edges only to imports with an
// init task. Its linker compares the entire encoded task name, including
// the suffix, even for a forwarding task with no init functions.
func typedIRExecutableInitTasks(rows map[string]typedIRSelectedListPackage, edges map[string][]string, launcher string,
	canonical func(string) string, profile typedIRGoEnvironment, probe *exec.Cmd, sdk typedIRStartupSDK) (map[string]string, error) {
	if launcher == "" {
		return nil, fmt.Errorf("missing executable launcher")
	}
	return typedIRSelectedInitTasks(rows, edges, launcher, canonical, profile, probe, sdk)
}

// A production library has no launcher. Its selected root keeps its own
// package symbol, and only its actual import closure belongs to the graph.
func typedIRSelectedInitTasks(rows map[string]typedIRSelectedListPackage, edges map[string][]string, launcher string,
	canonical func(string) string, profile typedIRGoEnvironment, probe *exec.Cmd, sdk typedIRStartupSDK) (map[string]string, error) {
	if err := sdk.check(profile.GOROOT); err != nil {
		return nil, err
	}
	if err := sdk.checkTaskPins(); err != nil {
		return nil, err
	}
	ids := typedIRArchivedMapKeys(rows)
	slices.Sort(ids)
	dir, err := os.MkdirTemp("", "go2rust-startup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	remaining := int64(1 << 30)
	seen := make(map[string]bool, len(rows))
	owners := make(map[string]string, len(rows))
	symbols := make(map[string]string, len(rows))
	symbolOwners := make(map[string]string, len(rows))
	args := []string{"tool", "nm", "-sort", "none"}
	for i, id := range ids {
		row := rows[id]
		if id == "unsafe" && row.Standard && row.Goroot && row.Export == "" {
			continue // the pinned compiler supplies this pseudo-package
		}
		filename := row.Export
		if !filepath.IsAbs(filename) || filepath.Clean(filename) != filename || !in(profile.GOCACHE, filename) ||
			strings.ContainsAny(filename, "\r\n\t") || seen[filename] {
			return nil, fmt.Errorf("missing or ambiguous executable export: %s", id)
		}
		seen[filename] = true
		private := filepath.Join(dir, strconv.Itoa(i)+".a")
		n, err := snapshotTypedIRInitArchive(row, id, private, remaining)
		if err != nil {
			return nil, err
		}
		remaining -= n
		symbol := typedIRNativeInitExpectedSymbol(canonical(id), launcher)
		if symbolOwners[symbol] != "" {
			return nil, fmt.Errorf("ambiguous executable init-task symbol: %s", id)
		}
		symbols[id], symbolOwners[symbol] = symbol, id
		owners[private] = id
		args = append(args, private)
	}
	if len(owners) < 2 {
		return nil, fmt.Errorf("missing executable init-task exports")
	}
	if err := sdk.check(profile.GOROOT); err != nil {
		return nil, err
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
	if err := sdk.check(profile.GOROOT); err != nil {
		return nil, err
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
