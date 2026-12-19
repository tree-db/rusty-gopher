package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const privateIntSnapshotFeature = "closed private integer slice snapshots"

type privateIntSnapshot struct {
	src, dst *types.Var
}

func snapshotShortDecl(info *types.Info, stmt ast.Stmt) (*types.Var, ast.Expr) {
	a, ok := stmt.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	v, _ := info.Defs[id].(*types.Var)
	if v == nil || v.Name() == "_" {
		return nil, nil
	}
	return v, ast.Unparen(a.Rhs[0])
}

func snapshotBuiltin(info *types.Info, x ast.Expr, name string, count int) *ast.CallExpr {
	n, _ := x.(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != count {
		return nil
	}
	id, _ := n.Fun.(*ast.Ident)
	if id == nil || info.Uses[id] != types.Universe.Lookup(name) {
		return nil
	}
	return n
}

func snapshotUse(info *types.Info, x ast.Expr) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := info.Uses[id].(*types.Var)
	return id, v
}

func snapshotIntConst(info *types.Info, x ast.Expr, max int64) bool {
	v := info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	n, ok := constant.Int64Val(v)
	return ok && n >= 0 && n <= max
}

func (c *Compiler) collectPrivateIntSnapshots() {
	if c.heapClasses != "" {
		return // Never change the explicit capacity profiles.
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				f, _ := d.(*ast.FuncDecl)
				if f == nil || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				c.planPrivateIntSnapshots(p, f)
			}
		}
	}
}

func (c *Compiler) planPrivateIntSnapshots(p *Package, f *ast.FuncDecl) {
	info := p.Info
	rows := types.NewSlice(types.NewSlice(types.Typ[types.Int]))
	sources, stores := map[*types.Var]bool{}, map[*types.Var]bool{}
	for _, stmt := range f.Body.List {
		v, rhs := snapshotShortDecl(info, stmt)
		if v == nil {
			continue
		}
		if types.Identical(v.Type(), rows) {
			n := snapshotBuiltin(info, rhs, "make", 3)
			stores[v] = n != nil && info.Types[n.Args[0]].IsType() &&
				snapshotIntConst(info, n.Args[1], 0) && snapshotIntConst(info, n.Args[2], 4096)
		}
		if plainIntSliceType(v.Type()) {
			n := snapshotBuiltin(info, rhs, "make", 2)
			sources[v] = n != nil && info.Types[n.Args[0]].IsType()
		}
		fn, _ := rhs.(*ast.FuncLit)
		if fn == nil || len(fn.Body.List) != 3 || fn.Type.Params.NumFields() != 0 || fn.Type.Results.NumFields() != 0 {
			continue
		}
		row, rowExpr := snapshotShortDecl(info, fn.Body.List[0])
		mk := snapshotBuiltin(info, rowExpr, "make", 2)
		if row == nil || !plainIntSliceType(row.Type()) || mk == nil || !info.Types[mk.Args[0]].IsType() {
			continue
		}
		length := snapshotBuiltin(info, ast.Unparen(mk.Args[1]), "len", 1)
		if length == nil {
			continue
		}
		_, src := snapshotUse(info, length.Args[0])
		copyStmt, _ := fn.Body.List[1].(*ast.ExprStmt)
		if !sources[src] || copyStmt == nil {
			continue
		}
		cp := snapshotBuiltin(info, ast.Unparen(copyStmt.X), "copy", 2)
		if cp == nil {
			continue
		}
		_, to := snapshotUse(info, cp.Args[0])
		_, from := snapshotUse(info, cp.Args[1])
		set, _ := fn.Body.List[2].(*ast.AssignStmt)
		if to != row || from != src || set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
			continue
		}
		ap := snapshotBuiltin(info, ast.Unparen(set.Rhs[0]), "append", 2)
		if ap == nil {
			continue
		}
		_, dst := snapshotUse(info, set.Lhs[0])
		_, appendDst := snapshotUse(info, ap.Args[0])
		_, appendRow := snapshotUse(info, ap.Args[1])
		if !stores[dst] || appendDst != dst || appendRow != row {
			continue
		}
		c.auditPrivateIntSnapshots(p, f, stmt, fn, v, privateIntSnapshot{src, dst})
	}
}

func (c *Compiler) auditPrivateIntSnapshots(p *Package, f *ast.FuncDecl, decl ast.Stmt, lit *ast.FuncLit, fn *types.Var, plan privateIntSnapshot) {
	info := p.Info
	// The checker retains the package's file/function scopes even
	// when the optional per-node Info.Scopes map is not requested.
	scope := p.Type.Scope()
	proved := map[*ast.Ident]bool{}
	var sites []*ast.ExprStmt
	var forbidden bool
	ast.Inspect(f.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			// The second scan will detect all hidden capture/call uses.
			return false
		case *ast.BranchStmt:
			forbidden = forbidden || n.Tok == token.GOTO
		case *ast.ExprStmt:
			call, _ := ast.Unparen(n.X).(*ast.CallExpr)
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 || call.Pos() < decl.End() {
				break
			}
			id, v := snapshotUse(info, call.Fun)
			if v != fn {
				break
			}
			local := scope.Innermost(call.Pos())
			if local == nil {
				break
			}
			_, src := local.LookupParent(plan.src.Name(), call.Pos())
			_, dst := local.LookupParent(plan.dst.Name(), call.Pos())
			if src != plan.src || dst != plan.dst {
				break // Never use an unrelated same-spelling Rust local.
			}
			proved[id] = true
			sites = append(sites, n)
		case *ast.AssignStmt:
			// The outer header remains private. Only taking a row header
			// by value may reach its backing; no outer-slot address or view.
			bound, x := snapshotShortDecl(info, n)
			index, _ := x.(*ast.IndexExpr)
			if bound == nil || !plainIntSliceType(bound.Type()) || index == nil {
				break
			}
			if id, v := snapshotUse(info, index.X); v == plan.dst {
				proved[id] = true
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				_, v := snapshotUse(info, n.X)
				forbidden = forbidden || v == plan.src
			}
		}
		return true
	})
	if forbidden || len(sites) == 0 {
		return
	}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if forbidden || node == lit {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			// No second closure or goroutine can observe the backing
			// through a separately captured slice alias.
			forbidden = true
			return false
		case *ast.Ident:
			_, v := snapshotUse(info, n)
			if (v == fn || v == plan.dst) && !proved[n] {
				forbidden = true
			}
		}
		return !forbidden
	})
	if forbidden {
		return
	}
	if c.privateIntSnapshotDecls == nil {
		c.privateIntSnapshotDecls = map[ast.Stmt]bool{}
		c.privateIntSnapshotCalls = map[*ast.ExprStmt]privateIntSnapshot{}
	}
	c.privateIntSnapshotDecls[decl] = true
	for _, stmt := range sites {
		c.privateIntSnapshotCalls[stmt] = plan
	}
}

func (e Emitter) emitPrivateIntSnapshot(stmt *ast.ExprStmt) string {
	p, ok := e.c.privateIntSnapshotCalls[stmt]
	if !ok {
		return ""
	}
	e.c.usesSlice = true
	return "crate::go_slice::push_private_int_snapshot(&mut " + e.object(p.dst, p.dst.Name()) +
		", &" + e.object(p.src, p.src.Name()) + ");\n"
}

const privateIntSnapshotRust = `
// The checked owner never exposes its outer header or spare capacity.
// Finish the source copy before taking even a short mutable backing borrow.
pub(crate) fn push_private_int_snapshot(dst: &mut Slice<Slice<i64>>, src: &Slice<i64>) {
    let copied = Slice::literal(src.to_vec());
    let mut rows = dst.store.as_ref().expect("proved fresh snapshot backing").borrow_mut();
    if dst.len == rows.len() {
        rows.push(copied);
    } else {
        rows[dst.len] = copied;
    }
    dst.len += 1;
    dst.cap = rows.len();
}
`
