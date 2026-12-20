package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const processInputFeature = "closed Unix process input"

type processInputPlan struct {
	args        map[*ast.SelectorExpr]bool
	imports     map[*ast.ImportSpec]bool
	jsonIndexes map[*ast.IndexExpr]bool
}

func (c *Compiler) processInputGraph() bool { return c.processInput != nil }

// This profile only admits one
// command with no source goroutine, foreign link or load, subprocess, file,
// network or other os operation. Import identity is checked for every use.
func (c *Compiler) collectProcessInput() {
	if !c.stockProcessOS || c.pkgs["os"] != nil || len(c.pkgs) != 1 {
		return
	}
	var p *Package
	for k, selected := range c.pkgs {
		if selected.Name != "main" || selected.ForTest != "" || c.testOnly[k] {
			return
		}
		p = selected
	}
	plan := &processInputPlan{
		args: map[*ast.SelectorExpr]bool{}, imports: map[*ast.ImportSpec]bool{}, jsonIndexes: map[*ast.IndexExpr]bool{},
	}
	bindings := map[*types.PkgName]*ast.ImportSpec{}
	approved := map[*ast.Ident]bool{}
	experiment := ""
	for _, f := range p.Files {
		if phys := c.fs.File(f.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
			return
		}
		for _, comments := range f.Comments {
			for _, comment := range comments.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		for _, im := range f.Imports {
			binding := testImportObject(p, im)
			if binding == nil || binding.Name() == "_" || binding.Name() == "." {
				return
			}
			switch binding.Imported().Path() {
			case "os":
				bindings[binding] = im
			case "fmt", "strings":
			case jsonV2BufferPath:
				// Admit process arguments only with the already fenced, stock JSON v2 import.
				if c.jsonV2Buffer == nil || !c.jsonV2Buffer.imports[im] {
					return
				}
				experiment = "jsonv2"
			default:
				return
			}
		}
	}
	if len(bindings) == 0 {
		return
	}
	// The decoder runtime supplies the Go-compatible terminal bounds path.
	// A Marshal-only graph has no such runtime; a defer/recover/goroutine
	// graph cannot turn a potentially recoverable Go panic into exit(2).
	jsonCheckedIndex := false
	if experiment == "jsonv2" && c.jsonV2TerminalPanicSafe() {
		jsonCheckedIndex = len(c.jsonV2Buffer.anyStmts) != 0
		for _, site := range c.jsonV2Buffer.sites {
			jsonCheckedIndex = jsonCheckedIndex || site.decode != nil
		}
	}
	isOS := func(s *ast.SelectorExpr) (*ast.Ident, *types.Package) {
		id, _ := ast.Unparen(s.X).(*ast.Ident)
		if id != nil {
			if pkg, ok := p.Info.ObjectOf(id).(*types.PkgName); ok && bindings[pkg] != nil {
				return id, pkg.Imported()
			}
		}
		return nil, nil
	}
	valid := true
	var first token.Pos
	for _, f := range p.Files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fn.Body == nil {
				return // External declarations are not a closed process.
			}
			parents := map[ast.Node]ast.Node{}
			stack := []ast.Node{}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				if len(stack) != 0 {
					parents[n] = stack[len(stack)-1]
				}
				stack = append(stack, n)
				if _, goStmt := n.(*ast.GoStmt); goStmt {
					valid = false
				}
				return true
			})
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if _, nested := n.(*ast.FuncLit); nested {
					return false
				}
				if s, ok := n.(*ast.SelectorExpr); ok && s.Sel.Name == "Args" {
					if id, pkg := isOS(s); id != nil {
						v, ok := p.Info.Uses[s.Sel].(*types.Var)
						if ok && v == pkg.Scope().Lookup("Args") && processStringSliceType(v.Type()) && processArgsRead(s, parents) {
							if experiment == "jsonv2" {
								idx, ok := jsonV2ProcessArgvUse(p, s, parents)
								if !ok {
									c.bad(s.Pos(), "unsupported", "JSON v2 argv requires direct len or a checked read without aliasing or mutation")
								}
								if idx != nil {
									if !jsonCheckedIndex || fn.Type.TypeParams != nil || fn.Recv != nil {
										c.bad(s.Pos(), "unsupported", "JSON v2 indexed argv requires a closed decode command without defer, recover or goroutines")
									}
									plan.jsonIndexes[idx] = true
								}
							}
							approved[id], plan.args[s] = true, true
							if !first.IsValid() {
								first = s.Pos()
							}
						}
					}
				}
				return true
			})
		}
	}
	if !valid || !first.IsValid() {
		return
	}
	for id, obj := range p.Info.Uses {
		if pkg, ok := obj.(*types.PkgName); ok && bindings[pkg] != nil && !approved[id] {
			return
		}
	}
	for _, im := range bindings {
		plan.imports[im] = true
	}
	if c.heapProfileName != "" {
		c.bad(first, "unsupported", processInputFeature+" argv requires the default append profile")
	}
	if !c.literalNumericProfileExperiment(experiment) {
		c.bad(first, "unsupported", processInputFeature+" requires pinned Go1.26.3 Linux amd64-v1")
	}
	c.processInput = plan
}

func processStringSliceType(t types.Type) bool {
	sl, ok := types.Unalias(t).(*types.Slice)
	return ok && types.Identical(sl.Elem(), types.Typ[types.String])
}

// No rebinding or taking the address of the os.Args header; ordinary local
// copies and reslices use native Slice backing and keep their shared entries.
func processArgsRead(sel *ast.SelectorExpr, parents map[ast.Node]ast.Node) bool {
	var x ast.Node = sel
	for op := parents[x]; op != nil; x, op = op, parents[op] {
		switch n := op.(type) {
		case *ast.ParenExpr:
			continue
		case *ast.UnaryExpr:
			return n.Op != token.AND
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				if l == x {
					return false
				}
			}
			return true
		default:
			return true
		}
	}
	return true
}

// JSON is new in the process allowlist. Keep argv as an unaliased source:
// only stock len and direct checked element reads are proved in this graph.
// An alias or reslice could escape into unchecked generic slice indexing.
func jsonV2ProcessArgvUse(p *Package, sel *ast.SelectorExpr, parents map[ast.Node]ast.Node) (*ast.IndexExpr, bool) {
	x := fixtureOuter(sel, parents)
	switch n := parents[x].(type) {
	case *ast.CallExpr:
		if len(n.Args) == 1 && n.Args[0] == x && !n.Ellipsis.IsValid() {
			id, _ := ast.Unparen(n.Fun).(*ast.Ident)
			if id != nil && p.Info.Uses[id] == types.Universe.Lookup("len") {
				return nil, true
			}
		}
	case *ast.IndexExpr:
		if n.X != x {
			break
		}
		outer := fixtureOuter(n, parents)
		switch use := parents[outer].(type) {
		case *ast.AssignStmt:
			for _, lhs := range use.Lhs {
				if lhs == outer {
					return nil, false
				}
			}
		case *ast.RangeStmt:
			if use.Key == outer || use.Value == outer {
				return nil, false
			}
		case *ast.UnaryExpr:
			if use.Op == token.AND {
				return nil, false
			}
		}
		return n, true
	}
	return nil, false
}

func (e Emitter) processInputExpr(x ast.Expr) string {
	p := e.c.processInput
	if p == nil || !e.production() || e.genericName != "" {
		return ""
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.SelectorExpr:
		if p.args[n] {
			e.c.usesSlice = true
			return "crate::go_process_input::args()"
		}
	case *ast.IndexExpr:
		if p.jsonIndexes[n] {
			e.checkNamedPanicOperands([]ast.Expr{n.X, n.Index}, "indexed read mixes calls with potentially trapping operands")
			// The Go frontend already proved this is a slice index. i128
			// preserves its sign and every pinned 64-bit unsigned value.
			e.c.usesSlice = true
			return "crate::go_json_v2_record_decode::checked_strings_index(crate::go_process_input::args(), (" + e.eval(n.Index, nil) + ") as i128)"
		}
	}
	return ""
}

const processInputRuntime = `
#[cfg(not(all(target_os="linux",target_arch="x86_64")))]
compile_error!("closed process argv requires Linux x86_64");
use std::os::unix::ffi::OsStringExt;
use crate::{go_slice::Slice,go_string::Str};
thread_local! {
    static ARGS: Slice<Str> = Slice::literal(std::env::args_os().map(|s|Str::new(&s.into_vec())).collect());
}
pub(crate) fn args() -> Slice<Str> { ARGS.with(Clone::clone) }
`
