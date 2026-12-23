package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
)

// In an explicitly selected stdout example, turn an exact log.Fatal(error)
// failure arm into a failed native test. This is not a general logger or
// process-exit adapter. In particular, we may not unwind a Go defer following
// log.Fatal, and may not skip effects by hiding a call in a nested literal.
func (c *Compiler) collectExampleFatalCalls() {
	legacyScope := c.stdoutExampleSelection || len(c.exampleStreamCloses) != 0
	mixedScope := c.unitExamplesSelection && c.stockClassicLog
	if !legacyScope && !mixedScope {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, _ := p.Info.Defs[fn.Name].(*types.Func)
				if _, ok := c.testExamples[obj]; !ok {
					continue
				}
				hasDefer := false
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, yes := n.(*ast.DeferStmt); yes {
						hasDefer = true
					}
					return !hasDefer
				})
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					s, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, ok := ast.Unparen(s.X).(*ast.CallExpr)
					if !ok {
						return true
					}
					f := c.standardImportedFunc(p, call)
					if f == nil || f.Pkg().Path() != "log" || f.Name() != "Fatal" {
						return true
					}
					if hasDefer {
						if legacyScope {
							c.bad(call.Pos(), "example", "log.Fatal example failure cannot unwind a Go defer")
						}
						return true
					}
					if call.Ellipsis.IsValid() || len(call.Args) != 1 || !goError(p.Info.TypeOf(call.Args[0])) {
						if legacyScope {
							c.bad(call.Pos(), "example", "log.Fatal example failure requires exactly one builtin error")
						}
						return true
					}
					if c.exampleFatalCalls == nil {
						c.exampleFatalCalls = make(map[*ast.CallExpr]bool)
					}
					c.exampleFatalCalls[call] = true
					return true
				})
			}
		}
	}
}

func testImportObject(p *Package, im *ast.ImportSpec) *types.PkgName {
	var o types.Object
	if im.Name == nil {
		o = p.Info.Implicits[im]
	} else {
		o = p.Info.Defs[im.Name]
	}
	v, _ := o.(*types.PkgName)
	return v
}

func (e Emitter) stdoutExampleImport(file *ast.File, im *ast.ImportSpec, path string) bool {
	if !e.test {
		return false
	}
	if !e.c.stdoutExampleSelection && len(e.c.exampleStreamCloses) == 0 {
		return path == "log" && e.c.unitExamplesSelection && e.c.stockClassicLog &&
			e.closedMixedExampleFatalImport(file, im)
	}
	switch path {
	case "unsafe":
		q := e.c.stockByteReplacerExample
		return q != nil && q.pkg == e.p && q.file == file && q.dormant == im
	case base64Path:
		return e.c.dormantExampleBase64Imports[im]
	case "sync":
		return e.exampleOnceSyncImport(file, im)
	case "log":
		if e.c.nativeAppendFloatDormantLog == im {
			return true
		}
		if q := e.c.nativeAppendIntegerExample; q != nil && q.pkg == e.p && q.log == im {
			return true
		}
		for call := range e.c.exampleFatalCalls {
			if file.Pos() <= call.Pos() && call.End() <= file.End() {
				return true
			}
		}
	case "os":
		if e.c.exactExampleStdoutImport(e.p, im) {
			return true
		}
		if !e.c.stdoutExampleSelection {
			return false
		}
		// A removed Example can be the only identifier use of os. Do
		// not enable any os API or drop the import from the Go graph.
		// Permit an unused alias only if the exact fmt adapter already
		// carries this same verified stdlib dependency in this file.
		o := testImportObject(e.p, im)
		if o == nil || !e.c.exampleFmtImportsOS || e.c.pkgs["fmt"] != nil {
			return false
		}
		for _, use := range e.p.Info.Uses {
			if use == o {
				return false
			}
		}
		for _, in := range file.Imports {
			if v := testImportObject(e.p, in); v != nil && v.Imported().Path() == "fmt" {
				return true
			}
		}
	}
	return false
}

// A unit in a mixed external test build must not gain log methods merely
// because a separate Example has a fatal branch. Admit only the exact
// import identifier uses of already proved direct Example statements.
func (e Emitter) closedMixedExampleFatalImport(file *ast.File, im *ast.ImportSpec) bool {
	o := testImportObject(e.p, im)
	if o == nil || o.Name() == "_" || o.Name() == "." || o.Imported().Path() != "log" {
		return false
	}
	checked := map[*ast.Ident]bool{}
	for call := range e.c.exampleFatalCalls {
		if call.Pos() < file.Pos() || call.End() > file.End() {
			continue
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			continue
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if ok && e.p.Info.Uses[id] == o {
			checked[id] = true
		}
	}
	if len(checked) == 0 {
		return false
	}
	for id, obj := range e.p.Info.Uses {
		if obj == o && !checked[id] {
			return false
		}
	}
	return true
}

func (e Emitter) exampleFatal(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.example || !e.c.exampleFatalCalls[n] {
		return ""
	}
	// Evaluate the error exactly once. The host unit harness must
	// report failure, not successful stdout or kill unrelated tests.
	return "{ let _g_example_fatal = " + e.eval(n.Args[0], nil) +
		"; match &_g_example_fatal { Some(err) => panic!(\"Go Example called log.Fatal: {}\", " +
		"String::from_utf8_lossy(" + e.errorByteView("err") +
		")), None => panic!(\"Go Example called log.Fatal: <nil>\") }; }\n"
}

// All retained uses of this Go package alias must be the exact stdout
// identifiers already proved for selected stream Example roots.
func (c *Compiler) exactExampleStdoutImport(p *Package, im *ast.ImportSpec) bool {
	o := testImportObject(p, im)
	if o == nil {
		return false
	}
	seen := false
	for id, use := range p.Info.Uses {
		if use != o {
			continue
		}
		if !c.exampleStdoutUses[id] {
			return false
		}
		seen = true
	}
	return seen
}

// This is the exact original BigInt dormant-log byte check. The caller
// separately proves that a retained Go package cannot observe that init.
func pinnedDormantStdLog(root string) bool {
	return filepath.IsAbs(root) && pinnedDormantSource(
		filepath.Join(root, "src", "log", "log.go"), 13840,
		"57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0")
}

func pinnedDormantSource(path string, size int64, digest string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != size {
		return false
	}
	input, err := os.Open(path)
	if err != nil {
		return false
	}
	before, statErr := input.Stat()
	raw, readErr := io.ReadAll(io.LimitReader(input, size+1))
	closeErr := input.Close()
	return statErr == nil && os.SameFile(info, before) && readErr == nil && closeErr == nil &&
		fmt.Sprintf("%x", sha256.Sum256(raw)) == digest
}

func exactUnusedExampleLog(p *Package, im *ast.ImportSpec) bool {
	pkg := testImportObject(p, im)
	if pkg == nil || pkg.Pkg() != p.Type || pkg.Name() == "_" || pkg.Name() == "." ||
		pkg.Imported() == nil || pkg.Imported().Path() != "log" {
		return false
	}
	for _, obj := range p.Info.Uses {
		if obj == pkg {
			return false
		}
	}
	return true
}
