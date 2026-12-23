package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
)

type localEnvDormantOrigins struct {
	already     map[string]bool
	testAlready map[string]bool
	logSource   GoPackage
	logState    GoPackage
}

// Only named ordered examples use this. Every reachable dormant alias is
// checked separately; a package appearing in Go's normal dependency graph
// does not by itself authorize substituting or ignoring any active API.
func collectLocalEnvDormantOrigins(primary *Package, listed map[string]GoPackage) *localEnvDormantOrigins {
	osPkg, fmtPkg := listed["os"], listed["fmt"]
	if !filepath.IsAbs(osPkg.Dir) || !filepath.IsAbs(fmtPkg.Dir) {
		return nil
	}
	root := filepath.Dir(osPkg.Dir)
	stock := func(path string) bool {
		p := listed[path]
		return p.ImportPath == path && p.ForTest == "" && p.Standard && p.Goroot &&
			p.DepOnly && p.Module == nil && len(p.ImportMap) == 0 &&
			filepath.Clean(p.Dir) == filepath.Join(root, filepath.FromSlash(path))
	}
	queue, graph := []string{"os", "fmt"}, map[string]bool{}
	for len(queue) > 0 {
		if len(graph) > 256 {
			return nil
		}
		p := queue[0]
		queue = queue[1:]
		if graph[p] {
			continue
		}
		if !stock(p) {
			return nil
		}
		graph[p] = true
		queue = append(queue, listed[p].Imports...)
	}
	out := &localEnvDormantOrigins{already: graph}
	if stock("log") && stock("log/internal") {
		logger, store := listed["log"], listed["log/internal"]
		untracked := false
		for _, p := range logger.Imports {
			if p != "log/internal" && !graph[p] {
				untracked = true
			}
		}
		if !untracked && slices.Contains(logger.Imports, "log/internal") && len(store.Imports) == 0 &&
			slices.Equal(logger.GoFiles, []string{"log.go"}) && slices.Equal(store.GoFiles, []string{"internal.go"}) &&
			!exampleNativeInputs(logger) && !exampleNativeInputs(store) {
			out.logSource, out.logState = logger, store
		}
	}
	// These three packages are only extra roots when translating Examples.
	// Go's generated test main unconditionally initializes testing, and
	// pinned stock testing.go already imports them, even if the original
	// test file used them only from omitted bodies.
	if primary != nil && primary.Module != nil && stock("testing") {
		main := listed[primary.ImportPath+".test"]
		testing := listed["testing"]
		if main.ImportPath == primary.ImportPath+".test" && main.Name == "main" && main.Dir == primary.Dir &&
			!main.Standard && !main.Goroot && main.ForTest == "" && main.Module != nil && main.Module.Main &&
			main.Module.Dir == primary.Module.Dir && len(main.GoFiles) == 1 &&
			slices.Contains(main.Imports, "testing") && slices.Contains(testing.GoFiles, "testing.go") &&
			localEnvExactGoFile(testing.Dir, "testing.go", 90780,
				"bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce") {
			harness := nativeGoTestHarnessPackages(listed)
			out.testAlready = make(map[string]bool, 3)
			for _, path := range []string{"bytes", "errors", "path/filepath"} {
				out.testAlready[path] = stock(path) && harness[path] && slices.Contains(testing.Imports, path)
			}
		}
	}
	return out
}

func localEnvExactGoFile(dir, leaf string, size int64, pin string) bool {
	if dir == "" || !filepath.IsAbs(dir) {
		return false
	}
	path := filepath.Join(dir, leaf)
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Size() != size {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(before, info) || info.Size() != size {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(f, size+1))
	if err != nil || int64(len(raw)) != size {
		return false
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:]) == pin
}

func (q *localEnvDormantOrigins) unused(p *Package, v *types.PkgName) bool {
	if q == nil || v == nil || v.Name() == "." || v.Name() == "_" {
		return false
	}
	for _, used := range p.Info.Uses {
		if used == v {
			return false
		}
	}
	switch v.Imported().Path() {
	case "io/fs", "sync", "time":
		return q.already[v.Imported().Path()]
	case "bytes", "errors", "path/filepath":
		return q.testAlready[v.Imported().Path()]
	case "log":
		// Go 1.26.3 log's sole extra init only constructs its
		// private default Logger and installs log/internal's callback.
		// Its dependencies are already in the real fmt/os closure.
		// The admitted root has no live logger selector or callback.
		return localEnvExactGoFile(q.logSource.Dir, "log.go", 13840,
			"57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0") &&
			localEnvExactGoFile(q.logState.Dir, "internal.go", 487,
				"8b55b6f684fde5bec66a1717b2475de06a050dca76aa0bdaf914a781e526eea0")
	default:
		return false
	}
}
