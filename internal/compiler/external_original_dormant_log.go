package compiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// The Go 1.26.3 log constructor stores the preexisting stderr handle on
// its own fresh default logger and installs a lazy buffer pool. Its explicit
// init also writes log/internal.DefaultOutput, so absence of calls to log
// alone is not sufficient. The stock bridge's entire selected import census
// and both physical package sources must be closed before omitting it.
func externalUnitDormantLogGraph(listed map[string]GoPackage, existing map[string]bool, external string) bool {
	log, bridge := listed["log"], listed["log/internal"]
	if external == "" || !log.Goroot || !log.Standard || log.ImportPath != "log" || log.ForTest != "" ||
		!bridge.Goroot || !bridge.Standard || bridge.ImportPath != "log/internal" || bridge.ForTest != "" ||
		len(bridge.Imports) != 0 || len(log.Imports) != 8 {
		return false
	}
	want := map[string]bool{"fmt": true, "io": true, "log/internal": true, "os": true,
		"runtime": true, "sync": true, "sync/atomic": true, "time": true}
	for _, imp := range log.Imports {
		if !want[imp] || imp != "log/internal" && !existing[imp] {
			return false // no new initialization outside the verified bridge itself
		}
		delete(want, imp)
	}
	var externalImports, bridgeImports int
	for key, p := range listed {
		for _, name := range p.Imports {
			actual := p.ImportMap[name]
			if actual == "" {
				actual = name
			}
			switch {
			case name == "log" || actual == "log":
				if key != external || p.ImportPath != external || name != actual {
					return false
				}
				externalImports++
			case name == "log/internal" || actual == "log/internal":
				if key != "log" || p.ImportPath != "log" || name != actual {
					return false // e.g. the real log/slog initializer reads the bridge
				}
				bridgeImports++
			}
		}
	}
	return externalImports == 1 && bridgeImports == 1
}

func externalUnitReadRegular(path string) ([]byte, bool) {
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Size() > 1<<20 {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	at, err := f.Stat()
	if err != nil || !os.SameFile(before, at) {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	after, check := f.Stat()
	current, still := os.Lstat(path)
	return raw, err == nil && check == nil && still == nil && current.Mode().IsRegular() &&
		len(raw) <= 1<<20 && int64(len(raw)) == before.Size() && after.Size() == before.Size() &&
		current.Size() == before.Size() && after.ModTime() == before.ModTime() &&
		current.ModTime() == before.ModTime() && os.SameFile(before, after) && os.SameFile(before, current)
}

func externalUnitStockLogSources(goroot string, listed map[string]GoPackage) bool {
	for _, s := range []struct{ id, name, sha string }{
		{"log", "log.go", "57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0"},
		{"log/internal", "internal.go", "8b55b6f684fde5bec66a1717b2475de06a050dca76aa0bdaf914a781e526eea0"},
	} {
		p := listed[s.id]
		wanted := filepath.Join(goroot, "src", filepath.FromSlash(s.id))
		if goroot == "" || filepath.Clean(p.Dir) != wanted || len(p.GoFiles) != 1 || p.GoFiles[0] != s.name ||
			externalUnitOpaqueFiles(p) {
			return false
		}
		body, ok := externalUnitReadRegular(filepath.Join(wanted, s.name))
		if !ok || fmt.Sprintf("%x", sha256.Sum256(body)) != s.sha {
			return false
		}
	}
	return true
}

func externalUnitOpaqueFiles(p GoPackage) bool {
	return len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+len(p.CXXFiles)+
		len(p.MFiles)+len(p.HFiles)+len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)+len(p.SysoFiles) != 0
}

// A Go package may reference a symbol without an import using a linkname or
// assembler/C code. Check the complete non-stock selected source closure,
// including the external test package before any roots were removed.
func externalUnitNoHiddenLogObserver(listed map[string]GoPackage, testMain string) bool {
	var total int
	for id, p := range listed {
		if p.Standard && p.Goroot {
			continue // the same pinned Go test driver and its stock closure
		}
		if id == testMain && p.ImportPath == testMain && p.Name == "main" && len(p.GoFiles) == 1 &&
			filepath.Base(p.GoFiles[0]) == "_testmain.go" && !externalUnitOpaqueFiles(p) {
			continue // the Go driver's private generated test harness
		}
		if p.Dir == "" || p.ImportPath != id || externalUnitOpaqueFiles(p) {
			return false
		}
		for _, file := range p.GoFiles {
			if file != filepath.Base(file) || !strings.HasSuffix(file, ".go") {
				return false
			}
			raw, ok := externalUnitReadRegular(filepath.Join(p.Dir, file))
			total += len(raw)
			if !ok || total > 16<<20 || bytes.Contains(raw, []byte("//go:linkname")) ||
				bytes.Contains(raw, []byte("//go:cgo_")) {
				return false
			}
		}
	}
	return true
}

func (c *Compiler) prepareExternalUnitDormantLog(q *externalOriginalUnitSelection) map[*ast.ImportSpec]*types.PkgName {
	listed := q.originalListed
	if c.heapProfileName != heapMode || len(listed) == 0 ||
		!externalUnitDormantLogGraph(listed, c.omittedUnitHarness, q.external.ImportPath) ||
		!externalUnitStockLogSources(c.heapGoRoot, listed) ||
		!externalUnitNoHiddenLogObserver(listed, q.primary.ImportPath+".test") {
		return nil
	}
	var stock *types.Package
	for _, p := range q.external.Type.Imports() {
		if p.Path() == "log" {
			if stock != nil {
				return nil
			}
			stock = p
		}
	}
	if stock == nil {
		return nil
	}
	out := map[*ast.ImportSpec]*types.PkgName{}
	for _, f := range q.external.Files {
		for _, im := range f.Imports {
			binding := checkedInitImport(q.external, im)
			if binding == nil || binding.Imported() != stock {
				continue
			}
			if inherited := externalUnitDormantImport(q.external, im, map[*types.Package]bool{stock: true}); inherited != nil {
				out[im] = inherited
			} else {
				return nil // one observer makes the stock log state live throughout the package
			}
		}
	}
	return out
}
