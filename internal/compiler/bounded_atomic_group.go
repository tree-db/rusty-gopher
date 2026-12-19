package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

func atomVar(p *Package, s ast.Stmt, path, name string) *types.Var {
	d, ok := s.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	g, ok := d.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	v, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	o, ok := p.Info.Defs[v.Names[0]].(*types.Var)
	if !ok {
		return nil
	}
	n, ok := types.Unalias(o.Type()).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != path || n.Obj().Pkg().Scope().Lookup(name) != n.Obj() {
		return nil
	}
	return o
}
func atomCall(s ast.Stmt) *ast.CallExpr {
	if e, ok := s.(*ast.ExprStmt); ok {
		n, _ := ast.Unparen(e.X).(*ast.CallExpr)
		return n
	}
	return nil
}
func atomMethod(p *Package, call *ast.CallExpr, owner *types.Var, name string, arity int) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != arity {
		return false
	}
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok || p.Info.Uses[id] != owner {
		return false
	}
	method := p.Info.Selections[s]
	if method == nil || method.Kind() != types.MethodVal || len(method.Index()) != 1 {
		return false
	}
	f, ok := method.Obj().(*types.Func)
	if !ok || f.Name() != name {
		return false
	}
	sig := f.Type().(*types.Signature)
	return f.Pkg() == types.Unalias(owner.Type()).(*types.Named).Obj().Pkg() &&
		sig.Recv() != nil && types.Identical(sig.Recv().Type(), types.NewPointer(owner.Type()))
}
func atomLoop(p *Package, s ast.Stmt, max uint64) (uint64, *ast.BlockStmt) {
	r, ok := s.(*ast.RangeStmt)
	if !ok || r.Key != nil || r.Value != nil || r.Tok != token.ILLEGAL {
		return 0, nil
	}
	tv := p.Info.Types[ast.Unparen(r.X)]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, nil
	}
	n, ok := constant.Uint64Val(tv.Value)
	if !ok || n > max {
		return 0, nil
	}
	return n, r.Body
}

// Lower only a whole finite command with one owned group and counter;
// worker bodies have no other observations, captures, Panic or channels.
func (c *Compiler) collectBoundedAtomicGroup() {
	if len(c.pkgs) != 1 || !c.standardFmtErrors || !c.stockSync || !c.stockAtomic {
		return
	}
	for k, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			return
		}
		var main *ast.FuncDecl
		var stockImports = make(map[*ast.ImportSpec]bool)
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				return
			}
			for _, g := range file.Comments {
				for _, comment := range g.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return
					}
				}
			}
			for _, d := range file.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
					}
					for _, spec := range n.Specs {
						im := spec.(*ast.ImportSpec)
						path, err := strconv.Unquote(im.Path.Value)
						if err != nil || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
							return
						}
						switch path {
						case "sync", "sync/atomic":
							if c.pkgs[path] != nil {
								return
							}
							stockImports[im] = true
						case "fmt":
						default:
							return
						}
					}
				case *ast.FuncDecl:
					if main != nil || n.Name.Name != "main" || n.Recv != nil {
						return
					}
					main = n
				default:
					return
				}
			}
		}
		if main == nil || main.Body == nil {
			return
		}
		stmts := main.Body.List
		if len(stmts) < 5 {
			return
		}
		ops := atomVar(p, stmts[0], "sync/atomic", "Uint64")
		wg := atomVar(p, stmts[1], "sync", "WaitGroup")
		if ops == nil || wg == nil {
			return
		}
		jobs, body := atomLoop(p, stmts[2], 64)
		if body == nil || len(body.List) != 1 {
			return
		}
		spawn := atomCall(body.List[0])
		if !atomMethod(p, spawn, wg, "Go", 1) {
			return
		}
		worker, ok := ast.Unparen(spawn.Args[0]).(*ast.FuncLit)
		if !ok || worker.Type.Params.NumFields() != 0 || worker.Type.Results.NumFields() != 0 || len(worker.Body.List) != 1 {
			return
		}
		rounds, update := atomLoop(p, worker.Body.List[0], 4096)
		if update == nil || len(update.List) != 1 {
			return
		}
		add := atomCall(update.List[0])
		if !atomMethod(p, add, ops, "Add", 1) {
			return
		}
		tv := p.Info.Types[ast.Unparen(add.Args[0])]
		if tv.Value == nil || tv.Value.Kind() != constant.Int {
			return
		}
		delta, ok := constant.Uint64Val(tv.Value)
		if !ok {
			return
		}
		if !atomMethod(p, atomCall(stmts[3]), wg, "Wait", 0) {
			return
		}
		var output strings.Builder
		for _, s := range stmts[4:] {
			print := atomCall(s)
			if print == nil || print.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, print)) {
				return
			}
			output.WriteString("{ use std::io::Write as _; let mut _g_atomic_line = Vec::<u8>::new();")
			for i, arg := range print.Args {
				if i != 0 {
					output.WriteString("_g_atomic_line.push(b' ');")
				}
				x := ast.Unparen(arg)
				call, _ := x.(*ast.CallExpr)
				tv := p.Info.Types[x]
				if atomMethod(p, call, ops, "Load", 0) {
					output.WriteString("_g_atomic_line.extend_from_slice(_g_atomic_ops.load(std::sync::atomic::Ordering::SeqCst).to_string().as_bytes());")
				} else if tv.Value != nil && tv.Value.Kind() == constant.String &&
					(types.Identical(tv.Type, types.Typ[types.String]) || types.Identical(tv.Type, types.Typ[types.UntypedString])) {
					fmt.Fprintf(&output, "_g_atomic_line.extend_from_slice(%s);", rustByteLiteral(constant.StringVal(tv.Value)))
				} else {
					return
				}
			}
			output.WriteString("_g_atomic_line.push(b'\\n'); let _ = std::io::stdout().lock().write_all(&_g_atomic_line); }\n")
		}
		c.boundedAtomicImports = stockImports
		c.boundedAtomicGroupCode = map[*ast.FuncDecl]string{main: fmt.Sprintf(`pub fn g_main() {
let _g_atomic_ops = std::sync::atomic::AtomicU64::new(0);
std::thread::scope(|_g_group| {
    for _ in 0..%dusize {
        _g_group.spawn(|| {
            for _ in 0..%dusize {
                _g_atomic_ops.fetch_add(%du64, std::sync::atomic::Ordering::SeqCst);
            }
        });
    }
});
%s}
`, jobs, rounds, delta, output.String())}
	}
}
