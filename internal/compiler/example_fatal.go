package compiler

import (
	"go/ast"
	"go/types"
)

// In an explicitly selected stdout example, turn an exact log.Fatal(error)
// failure arm into a failed native test. This is not a general logger or
// process-exit adapter. In particular, we may not unwind a Go defer following
// log.Fatal, and may not skip effects by hiding a call in a nested literal.
func (c *Compiler) collectExampleFatalCalls() {
	if !c.stdoutExampleSelection && len(c.exampleStreamCloses) == 0 {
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
						c.bad(call.Pos(), "example", "log.Fatal example failure cannot unwind a Go defer")
					}
					if call.Ellipsis.IsValid() || len(call.Args) != 1 || !goError(p.Info.TypeOf(call.Args[0])) {
						c.bad(call.Pos(), "example", "log.Fatal example failure requires exactly one builtin error")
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
	if !e.test || !e.c.stdoutExampleSelection && len(e.c.exampleStreamCloses) == 0 {
		return false
	}
	switch path {
	case base64Path:
		return e.c.dormantExampleBase64Imports[im]
	case "sync":
		return e.exampleOnceSyncImport(file, im)
	case "log":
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
