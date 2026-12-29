package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
)

// Capture before the first list so replacement around selection is visible
// on release. Only require this evidence for programs that use disk replay.
type typedIRStartupReplay struct {
	sdk     typedIRStartupSDK
	list    *exec.Cmd
	file    string
	release func() error
	err     error
}

func captureTypedIRStartupReplay(probe *exec.Cmd, profile typedIRGoEnvironment, list *exec.Cmd) *typedIRStartupReplay {
	s := &typedIRStartupReplay{list: list, sdk: captureTypedIRStartupSDK(profile.GOROOT)}
	s.file, s.release, s.err = freezeTypedIRStartupGOENV(probe, profile)
	return s
}

// Ordinary selection can reach GOENV through linked directories. Keep
// the reported directory entries stable while the existing freezer owns
// the physical file (or its nearest existing ancestor when absent).
func freezeTypedIRStartupGOENV(probe *exec.Cmd, profile typedIRGoEnvironment) (string, func() error, error) {
	path := profile.GOENV
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return typedIRInitializedLibraryDiagnosticFreezeGOENV(probe, profile)
	}
	type directory struct {
		path, resolved string
		entry, target  os.FileInfo
	}
	var dirs []directory
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		entry, err := os.Lstat(dir)
		if os.IsNotExist(err) && dir != filepath.Dir(dir) {
			continue
		}
		if err != nil {
			return "", nil, fmt.Errorf("could not inspect startup GOENV directory: %w", err)
		}
		if len(dirs) == 0 || entry.Mode()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(dir)
			if err != nil {
				return "", nil, fmt.Errorf("could not resolve startup GOENV directory: %w", err)
			}
			target, err := os.Lstat(resolved)
			if err != nil || !target.IsDir() {
				return "", nil, fmt.Errorf("invalid startup GOENV directory")
			}
			if len(dirs) == 0 {
				suffix, err := filepath.Rel(dir, path)
				if err != nil {
					return "", nil, err
				}
				profile.GOENV = filepath.Join(resolved, suffix)
			}
			dirs = append(dirs, directory{dir, resolved, entry, target})
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	stable := func() bool {
		for _, d := range dirs {
			entry, err := os.Lstat(d.path)
			if err != nil || !os.SameFile(entry, d.entry) {
				return false
			}
			resolved, err := filepath.EvalSymlinks(d.path)
			if err != nil || resolved != d.resolved {
				return false
			}
			target, err := os.Lstat(resolved)
			if err != nil || !os.SameFile(target, d.target) {
				return false
			}
		}
		return true
	}
	file, release, err := typedIRInitializedLibraryDiagnosticFreezeGOENV(probe, profile)
	if err != nil {
		return "", nil, err
	}
	if !stable() {
		_ = release()
		return "", nil, fmt.Errorf("startup GOENV identity changed during snapshot")
	}
	return file, func() error {
		unchanged := stable()
		err := release()
		if !unchanged {
			return fmt.Errorf("startup GOENV identity changed around selection")
		}
		return err
	}, nil
}

func (s *typedIRStartupReplay) close() error {
	if s.release != nil {
		s.err = s.release()
		s.release = nil
	}
	return s.err
}

func (s *typedIRStartupReplay) diskEnvironment(original []string) []string {
	var env []string
	for _, item := range original {
		key, _, _ := strings.Cut(item, "=")
		if key != "GOENV" && key != "GOCACHEPROG" {
			env = append(env, item)
		}
	}
	return append(env, "GOENV="+s.file, "GOCACHEPROG=")
}

// The first list precedes parsing. Even a disk cache can have a valid
// archive for older source at the same path. Re-list the parsed snapshot
// and compare build IDs before using any task symbols. Cache helpers own
// their files' lifetimes, so use the driver's disk cache for this replay.
func (p *IRProgram) bindLocalStartupExports(probe *exec.Cmd, profile typedIRGoEnvironment, envArgs []string, startup *typedIRStartupReplay, selected []byte, tests *typedIRTestSelection) error {
	if err := startup.sdk.check(profile.GOROOT); err != nil {
		return err
	}
	if startup.err != nil {
		return startup.err
	}
	file := startup.file
	// An empty override can fall back to a persisted setting. Strip
	// only this key and only from the private configuration snapshot.
	if file != "off" {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		var filtered bytes.Buffer
		for _, line := range bytes.SplitAfter(raw, []byte("\n")) {
			if !bytes.HasPrefix(line, []byte("GOCACHEPROG=")) {
				filtered.Write(line)
			}
		}
		if err := os.WriteFile(file, filtered.Bytes(), 0600); err != nil {
			return err
		}
	}
	local := typedIRFrozenGoCommand(probe, startup.diskEnvironment(probe.Env), envArgs...)
	raw, err := typedIRGoCommandOutput(local, "env")
	if err != nil {
		return err
	}
	var observed typedIRGoEnvironment
	if err = json.Unmarshal(raw, &observed); err != nil {
		return err
	}
	helper := profile.GOCACHEPROG != ""
	profile.GOCACHEPROG = ""
	profile.GOENV = file
	if file == "off" {
		profile.GOENV = ""
	}
	if observed != profile {
		return fmt.Errorf("different effective startup selection profile")
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	if err := startup.sdk.check(observed.GOROOT); err != nil {
		return err
	}
	list := startup.list
	fresh, err := typedIRGoCommandOutput(typedIRFrozenGoCommand(list, startup.diskEnvironment(list.Env), list.Args[1:]...), "list")
	if err != nil {
		return err
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	rows, err := typedIRMatchStartupExports(selected, fresh, tests, helper)
	if err != nil {
		return err
	}
	if err := p.bindOrdinaryStartup(rows, tests, observed, local, startup.sdk); err != nil {
		return err
	}
	return startup.close()
}

// The test launcher embeds its generated file path in its build ID.
// The helper owns the first launcher only until list exits. In that case
// compare the selected graph and variants, and use the disk launcher ID.
// Test roots are independently checked from the actual package sources.
func typedIRSameTestLauncher(a, b typedIRSelectedListPackage, helper bool) bool {
	if a.Name != "main" || b.Name != "main" || len(a.GoFiles) != 1 || len(b.GoFiles) != 1 {
		return false
	}
	// If -compiled includes the synthetic launcher, the only relocatable
	// entry is the exact generated file we compare below on each side.
	if len(a.CompiledGoFiles) != 0 || len(b.CompiledGoFiles) != 0 {
		if !reflect.DeepEqual(a.CompiledGoFiles, a.GoFiles) || !reflect.DeepEqual(b.CompiledGoFiles, b.GoFiles) {
			return false
		}
	}
	for _, name := range []string{a.GoFiles[0], b.GoFiles[0]} {
		if !filepath.IsAbs(name) || filepath.Clean(name) != name || strings.ContainsAny(name, "\x00\r\n\t") {
			return false
		}
	}
	read := func(name string) []byte {
		info, err := os.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 16<<20 {
			return nil
		}
		data, err := os.ReadFile(name)
		if err != nil || int64(len(data)) != info.Size() {
			return nil
		}
		return data
	}
	fresh := read(b.GoFiles[0])
	return len(fresh) > 0 && (helper || bytes.Equal(fresh, read(a.GoFiles[0])))
}

func typedIRMatchStartupExports(selected, fresh []byte, tests *typedIRTestSelection, helper bool) ([]typedIRSelectedListPackage, error) {
	old := map[string]typedIRSelectedListPackage{}
	var rows []typedIRSelectedListPackage
	for pass, input := range [][]byte{selected, fresh} {
		decoder := json.NewDecoder(bytes.NewReader(input))
		for {
			var row typedIRSelectedListPackage
			if err := decoder.Decode(&row); err == io.EOF {
				break
			} else if err != nil {
				return nil, err
			}
			id := row.ImportPath
			// A test-only package also has an empty ordinary metadata row.
			// Its augmented test variant owns the executable source.
			emptyBase := tests != nil && id == tests.base && tests.logical[id] == "" &&
				len(row.GoFiles) == 0 && row.Export == "" && row.BuildID == ""
			if id == "" || id != "unsafe" && !emptyBase && (row.Export == "" || row.BuildID == "") {
				return nil, fmt.Errorf("missing selected startup export: %s", id)
			}
			before, exists := old[id]
			if pass == 0 {
				if exists {
					return nil, fmt.Errorf("repeated startup export: %s", id)
				}
				old[id] = row
				continue
			}
			if !exists {
				return nil, fmt.Errorf("unexpected startup export: %s", id)
			}
			delete(old, id)
			before.Export = row.Export
			if tests != nil && id == tests.base+".test" {
				if !typedIRSameTestLauncher(before, row, helper) {
					return nil, fmt.Errorf("different generated test launcher: %s", id)
				}
				before.GoFiles, before.CompiledGoFiles, before.BuildID = row.GoFiles, row.CompiledGoFiles, row.BuildID
			}
			if !reflect.DeepEqual(before, row) {
				return nil, fmt.Errorf("different selected startup export: %s", id)
			}
			rows = append(rows, row)
		}
	}
	if len(old) != 0 || len(rows) == 0 {
		return nil, fmt.Errorf("incomplete selected startup exports")
	}
	return rows, nil
}
