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

// The first list precedes parsing. Even a disk cache can have a valid
// archive for older source at the same path. Re-list the parsed snapshot
// and compare build IDs before using any task symbols. Cache helpers own
// their files' lifetimes, so use the driver's disk cache for this replay.
func (p *IRProgram) bindLocalStartupExports(probe *exec.Cmd, profile typedIRGoEnvironment, envArgs, listArgs []string, selected []byte, tests *typedIRTestSelection) error {
	file, cleanup, err := typedIRFreezeGoEnvironmentFile(probe, profile)
	if err != nil {
		return err
	}
	defer cleanup()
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
	var env []string
	for _, item := range probe.Env {
		key, _, _ := strings.Cut(item, "=")
		if key != "GOENV" && key != "GOCACHEPROG" {
			env = append(env, item)
		}
	}
	env = append(env, "GOENV="+file, "GOCACHEPROG=")
	local := typedIRFrozenGoCommand(probe, env, envArgs...)
	raw, err := typedIRGoCommandOutput(local, "env")
	if err != nil {
		return err
	}
	var observed typedIRGoEnvironment
	if err = json.Unmarshal(raw, &observed); err != nil {
		return err
	}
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
	fresh, err := typedIRGoCommandOutput(typedIRFrozenGoCommand(probe, env, listArgs...), "list")
	if err != nil {
		return err
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	rows, err := typedIRMatchStartupExports(selected, fresh, tests)
	if err != nil {
		return err
	}
	return p.bindOrdinaryStartup(rows, tests, observed, local)
}

type typedIRStartupExport struct {
	typedIRSelectedListPackage
	BuildID string
}

// The test launcher embeds its generated file path in its build ID.
// Check the generated source itself across the two cache paths.
func typedIRSameTestLauncher(a, b typedIRStartupExport) bool {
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
	read := func(name string) []byte {
		if !filepath.IsAbs(name) || filepath.Clean(name) != name {
			return nil
		}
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
	old := read(a.GoFiles[0])
	return len(old) > 0 && bytes.Equal(old, read(b.GoFiles[0]))
}

func typedIRMatchStartupExports(selected, fresh []byte, tests *typedIRTestSelection) ([]typedIRSelectedListPackage, error) {
	old := map[string]typedIRStartupExport{}
	var rows []typedIRSelectedListPackage
	for pass, input := range [][]byte{selected, fresh} {
		decoder := json.NewDecoder(bytes.NewReader(input))
		for {
			var row typedIRStartupExport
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
				if !typedIRSameTestLauncher(before, row) {
					return nil, fmt.Errorf("different generated test launcher: %s", id)
				}
				before.GoFiles, before.CompiledGoFiles, before.BuildID = row.GoFiles, row.CompiledGoFiles, row.BuildID
			}
			if !reflect.DeepEqual(before, row) {
				return nil, fmt.Errorf("different selected startup export: %s", id)
			}
			rows = append(rows, row.typedIRSelectedListPackage)
		}
	}
	if len(old) != 0 || len(rows) == 0 {
		return nil, fmt.Errorf("incomplete selected startup exports")
	}
	return rows, nil
}
