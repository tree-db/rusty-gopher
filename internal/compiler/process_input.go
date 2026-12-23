package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const processInputFeature = "closed Unix process input"

type processInputPlan struct {
	args          map[*ast.SelectorExpr]bool
	getenv        map[*ast.CallExpr]bool
	environ       map[*ast.SelectorExpr]*preparedProcessEnvironValue
	readFileText  map[*ast.AssignStmt]*preparedTextFileRead
	readFileCasts map[*ast.CallExpr]*preparedTextFileRead
	nativeFiles   *preparedNativeCommandFiles
	discardCloses *preparedNativeCommandCloses
	imports       map[*ast.ImportSpec]bool
}

func (c *Compiler) processInputGraph() bool { return c.processInput != nil }

// This profile only admits one
// command with no source goroutine, foreign link or load, subprocess, file,
// network or other os operation. Import identity is checked for every use.
func (c *Compiler) collectProcessInput() {
	if c.borrowedProcessIO != nil && c.processInput != nil {
		return // already installed with the closed native process plan
	}
	if !c.stockProcessOS || c.pkgs["os"] != nil {
		return
	}
	if len(c.pkgs) != 1 {
		plan := c.planCrossPackageArgv()
		if plan != nil {
			var first token.Pos
			for call := range plan.args {
				if !first.IsValid() || call.Pos() < first {
					first = call.Pos()
				}
			}
			if c.heapProfileName != "" || !c.literalNumericProfile() {
				c.bad(first, "unsupported", processInputFeature+" argv requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
			}
			c.processInput = plan
		}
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
		args: map[*ast.SelectorExpr]bool{}, imports: map[*ast.ImportSpec]bool{},
	}
	bindings := map[*types.PkgName]*ast.ImportSpec{}
	approved := map[*ast.Ident]bool{}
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
			default:
				return
			}
		}
	}
	if len(bindings) == 0 {
		return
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
	if !c.literalNumericProfile() {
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

func (e Emitter) processInputExpr(x ast.Expr, want types.Type) string {
	p := e.c.processInput
	if p == nil || !e.production() || e.genericName != "" {
		return ""
	}
	if code := e.preparedNativeOpenedReader(p.nativeFiles, x, want); code != "" {
		return code
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.SelectorExpr:
		if out := e.preparedProcessEnvironExpr(n); out != "" {
			return out
		}
		if p.args[n] {
			e.c.usesSlice = true
			return "crate::go_process_input::args()"
		}
	case *ast.CallExpr:
		if site := p.readFileCasts[n]; site != nil && site.contents.Pkg() == e.p.Type {
			want = e.actualType(want)
			if code := e.ordinaryAnyBox(x, want); code != "" {
				return code
			}
			if code := e.recursiveAnyBox(x, want); code != "" {
				return code
			}
			return e.renderPreparedTextReadConversion(site, n)
		}
		if p.getenv[n] {
			// This adapter supplies a Go string. For a supported interface
			// destination, the existing boxing helpers evaluate it once with
			// its concrete string type before wrapping the dynamic value.
			want = e.actualType(want)
			if code := e.ordinaryAnyBox(x, want); code != "" {
				return code
			}
			if code := e.recursiveAnyBox(x, want); code != "" {
				return code
			}
			return "crate::go_process_input::getenv(" + e.eval(n.Args[0], types.Typ[types.String]) + ")"
		}
	}
	return ""
}

func (p *processInputPlan) runtime() string {
	out := processInputRuntime
	if len(p.getenv) != 0 {
		out += processInputGetenvRuntime
	}
	if len(p.environ) != 0 {
		out += processInputEnvironRuntime
	}
	return out
}

const processInputGetenvRuntime = `
pub(crate) fn getenv(key: Str) -> Str {
    use std::os::unix::ffi::OsStrExt;
    let raw = key.bytes();
    if raw.is_empty() || raw.contains(&0) || raw.contains(&b'=') {
        return Str::default();
    }
    std::env::var_os(std::ffi::OsStr::from_bytes(raw))
        .map_or_else(Str::default, |value| Str::new(&value.into_vec()))
}
`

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
