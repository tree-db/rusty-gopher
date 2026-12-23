package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The original compiler temporarily hides its variable names while
// building nested functions. Saving a length, replacing empty with nil,
// or recomputing the saved headers at function exit is not equivalent.
type nativeCompilerHeaderRestore struct {
	p        *Package
	method   *types.Func
	receiver *types.Var
	start    *ast.DeferStmt
	clear    *ast.AssignStmt
	scopes   *types.Var
	vars     *types.Var
	uses     map[*ast.SelectorExpr]bool
}

func prepareNativeCompilerHeaderRestore(p *Package, owner *types.Named, vars *types.Var) *nativeCompilerHeaderRestore {
	if p == nil || p.Info == nil || p.Type == nil || owner == nil || vars == nil || owner.Obj().Pkg() != p.Type ||
		!ordinaryRetainedStringHeader(vars.Type()) {
		return nil
	}
	var found *nativeCompilerHeaderRestore
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv == nil {
				continue
			}
			fn, _ := p.Info.Defs[d.Name].(*types.Func)
			if fn == nil || fn.Pkg() != p.Type || fn.Exported() {
				continue
			}
			s := fn.Type().(*types.Signature)
			if s.Recv() == nil || !types.Identical(s.Recv().Type(), types.NewPointer(owner)) {
				continue
			}
			for i, stmt := range d.Body.List {
				deferAt, _ := stmt.(*ast.DeferStmt)
				if deferAt == nil || i+1 >= len(d.Body.List) {
					continue
				}
				next, _ := d.Body.List[i+1].(*ast.AssignStmt)
				x := nativeCompilerHeaderRestoreSites(p, fn, s.Recv(), vars, deferAt, next)
				if x == nil {
					continue
				}
				if found != nil || !nativeCompilerHeaderStableReceiver(p, d.Body, s.Recv()) {
					return nil
				}
				found = x
			}
		}
	}
	return found
}

func nativeCompilerHeaderRestoreSites(p *Package, method *types.Func, recv, vars *types.Var,
	at *ast.DeferStmt, clear *ast.AssignStmt) *nativeCompilerHeaderRestore {
	call := at.Call
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 || nativeVMEntryDirectField(p, call.Args[1], recv) != vars {
		return nil
	}
	scopes := nativeVMEntryDirectField(p, call.Args[0], recv)
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if scopes == nil || scopes == vars || lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
		return nil
	}
	t, _ := types.Unalias(scopes.Type()).(*types.Slice)
	if t == nil {
		return nil
	}
	ptr, _ := types.Unalias(t.Elem()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	frame, _ := types.Unalias(ptr.Elem()).(*types.Named)
	sig, _ := p.Info.TypeOf(lit).(*types.Signature)
	restore := nativeVMF64Assignment(lit.Body.List[0], token.ASSIGN, 2, 2)
	if frame == nil || frame.Obj().Pkg() != p.Type || sig == nil || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 0 || restore == nil ||
		!types.Identical(scopes.Type(), sig.Params().At(0).Type()) || !types.Identical(vars.Type(), sig.Params().At(1).Type()) ||
		nativeVMEntryDirectField(p, restore.Lhs[0], recv) != scopes || nativeVMEntryDirectField(p, restore.Lhs[1], recv) != vars ||
		!nativeVMWireStackRef(p, restore.Rhs[0], sig.Params().At(0)) || !nativeVMWireStackRef(p, restore.Rhs[1], sig.Params().At(1)) ||
		clear == nil || clear.Tok != token.ASSIGN || len(clear.Lhs) != 1 || len(clear.Rhs) != 1 ||
		nativeVMEntryDirectField(p, clear.Lhs[0], recv) != vars {
		return nil
	}
	slice, _ := ast.Unparen(clear.Rhs[0]).(*ast.SliceExpr)
	if slice == nil || slice.Low == nil || slice.High != nil || slice.Max != nil || slice.Slice3 ||
		nativeVMEntryDirectField(p, slice.X, recv) != vars {
		return nil
	}
	length := nativeCLIArgBuiltin(p, slice.Low, "len", 1)
	if length == nil || nativeVMEntryDirectField(p, length.Args[0], recv) != vars {
		return nil
	}
	uses := map[*ast.SelectorExpr]bool{}
	for _, node := range []ast.Expr{call.Args[1], restore.Lhs[1], clear.Lhs[0], slice.X, length.Args[0]} {
		a, _ := ast.Unparen(node).(*ast.SelectorExpr)
		if a == nil || uses[a] {
			return nil
		}
		uses[a] = true
	}
	return &nativeCompilerHeaderRestore{p, method, recv, at, clear, scopes, vars, uses}
}

func nativeCompilerHeaderStableReceiver(p *Package, body ast.Node, recv *types.Var) bool {
	for n := range ast.Preorder(body) {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				if nativeVMWireStackRef(p, lhs, recv) {
					return false
				}
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND && nativeVMWireStackRef(p, x.X, recv) {
				return false
			}
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN &&
				(nativeVMWireStackRef(p, x.Key, recv) || nativeVMWireStackRef(p, x.Value, recv)) {
				return false
			}
		}
	}
	return true
}

type nativeCompilerHeaderRestoreReady struct {
	source *nativeCompilerHeaderRestore
	c      *Compiler
	init   *closedPackageInitPlan
}

// Same nonnil compiler owner and existing exact nontrapping LIFO defer
// scheduler (including the two lazy defers in the actual function).
// Registering a source-shaped closure alone cannot certify unwinding.
func (q *nativeCompilerHeaderRestore) finish(c *Compiler, init *closedPackageInitPlan,
	ready func(*Package, *types.Func, *ast.DeferStmt, *types.Var, *ast.AssignStmt) bool) *nativeCompilerHeaderRestoreReady {
	if q == nil || c == nil || init == nil || ready == nil ||
		!ready(q.p, q.method, q.start, q.receiver, q.clear) {
		return nil
	}
	return &nativeCompilerHeaderRestoreReady{q, c, init}
}

func (q *nativeCompilerHeaderRestoreReady) emit(e Emitter, d *ast.DeferStmt) string {
	if q == nil || e.c != q.c || e.c.closedPackageInit != q.init || e.p != q.source.p ||
		e.test || e.genericName != "" || !e.staticDefers || d != q.source.start ||
		e.slots[q.source.receiver] || e.ptrElem(q.source.receiver.Type()) == nil {
		return ""
	}
	e.c.usesPtr = true
	o, s, v := e.object(q.source.receiver, q.source.receiver.Name()),
		name(q.source.scopes.Name()), name(q.source.vars.Name())
	return "{ let _g_owner = " + o + ".clone(); " +
		"let (_g_scopes, _g_vars) = _g_owner.with(|c| (c." + s + ".clone(), c." + v + ".clone())); " +
		"_g_defers.push(move || _g_owner.with_mut(|c| { c." + s + " = _g_scopes; c." + v + " = _g_vars; })); }\n"
}
