package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeInputFileBinding struct {
	spec          *ast.ImportSpec
	binding       *types.PkgName
	open          *nativeInputFileOpenSite
	fileTypeViews map[*ast.StarExpr]bool
	closes        map[*ast.IfStmt]*nativeInputFileCloseSite
}

type nativeInputFileOpenSite struct {
	call        *ast.CallExpr
	path        *ast.Ident
	guard       *ast.IfStmt
	store       *ast.AssignStmt
	owner       *types.Var
	field       *types.Var
	file, err   *types.Var
	stockImport *types.PkgName
}

type nativeInputFileCloseSite struct {
	statement   *ast.IfStmt
	assertion   *ast.TypeAssertExpr
	call        *ast.CallExpr
	owner       *types.Var
	file, stdin *types.Var
}

func nativeInputIdent(x ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id
}

func nativeInputUse(p *Package, x ast.Expr) *types.Var {
	v, _ := p.Info.Uses[nativeInputIdent(x)].(*types.Var)
	return v
}

func nativeInputDef(p *Package, x ast.Expr) *types.Var {
	v, _ := p.Info.Defs[nativeInputIdent(x)].(*types.Var)
	return v
}

func nativeInputCanonical(t types.Type, path, name string) *types.Named {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != path ||
		n.Obj().Pkg().Scope().Lookup(name) != n.Obj() {
		return nil
	}
	return n
}

func nativeInputOwner(p *Package, fn *ast.FuncDecl) (*types.Signature, *types.Var) {
	if p == nil || p.Type == nil || p.Info == nil || fn == nil || fn.Body == nil || fn.Recv == nil {
		return nil, nil
	}
	f, _ := p.Info.Defs[fn.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return nil, nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.RecvTypeParams().Len() != 0 {
		return nil, nil
	}
	owner := sig.Recv()
	ptr, _ := types.Unalias(owner.Type()).(*types.Pointer)
	if ptr == nil {
		return nil, nil
	}
	named, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if named == nil || named.Obj().Pkg() != p.Type || named.Obj().Parent() != p.Type.Scope() {
		return nil, nil
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return nil, nil
	}
	return sig, owner
}

func nativeInputReaderField(p *Package, x ast.Expr, owner *types.Var) *types.Var {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || nativeInputUse(p, s.X) != owner {
		return nil
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.FieldVal || len(m.Index()) != 1 || !m.Indirect() ||
		!types.Identical(m.Recv(), owner.Type()) {
		return nil
	}
	f, _ := m.Obj().(*types.Var)
	if f == nil || f.Exported() || nativeInputCanonical(f.Type(), "io", "Reader") == nil {
		return nil
	}
	return f
}

func nativeInputOwnNode(body *ast.BlockStmt, site ast.Node) bool {
	inside := false
	ast.Inspect(body, func(node ast.Node) bool {
		if node == site {
			inside = true
		}
		_, literal := node.(*ast.FuncLit)
		return !inside && !literal
	})
	return inside
}

// Prove the narrow source sequence in the selected typed method. This
// does not grant either the stock os binding or the destination's whole
// file-origin census. Preserve the failure as its real error value.
func planNativeInputFileOpen(p *Package, fn *ast.FuncDecl, block *ast.BlockStmt, at int, binding *types.PkgName) *nativeInputFileOpenSite {
	sig, owner := nativeInputOwner(p, fn)
	if owner == nil || binding == nil || binding.Pkg() != p.Type ||
		binding.Name() == "." || binding.Name() == "_" || binding.Imported() == nil ||
		binding.Imported().Path() != "os" || block == nil ||
		at < 0 || at+2 >= len(block.List) || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("any").Type()) ||
		!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
		return nil
	}
	a, _ := block.List[at].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil
	}
	file, err := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	errType := types.Universe.Lookup("error").Type()
	if file == nil || err == nil || file.Name() == "_" || err.Name() == "_" || !types.Identical(err.Type(), errType) {
		return nil
	}
	ptr, _ := types.Unalias(file.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	fType := nativeInputCanonical(ptr.Elem(), "os", "File")
	if fType == nil || fType.Obj().Pkg() != binding.Imported() {
		return nil
	}
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	target, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if target == nil || p.Info.Selections[target] != nil ||
		p.Info.Uses[nativeInputIdent(target.X)] != binding {
		return nil
	}
	open, _ := p.Info.Uses[target.Sel].(*types.Func)
	if open == nil || open != binding.Imported().Scope().Lookup("Open") || open.Origin() != open ||
		!nativeInputOwnNode(fn.Body, block) {
		return nil
	}
	if s, _ := open.Type().(*types.Signature); s == nil ||
		!exactCallSignatureTypes(s, []types.Type{types.Typ[types.String]}, []types.Type{ptr, errType}) {
		return nil
	}
	path := nativeInputIdent(call.Args[0])
	pathVar := nativeInputUse(p, path)
	if pathVar == nil || pathVar.Pkg() != p.Type || pathVar.Parent() == p.Type.Scope() ||
		!types.Identical(pathVar.Type(), types.Typ[types.String]) {
		return nil
	}

	guard, _ := block.List[at+1].(*ast.IfStmt)
	if guard == nil || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.NEQ ||
		p.Info.Uses[nativeInputIdent(cmp.Y)] != types.Universe.Lookup("nil") || nativeInputUse(p, cmp.X) != err {
		return nil
	}
	ret, _ := guard.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 2 || nativeInputUse(p, ret.Results[0]) != err {
		return nil
	}
	cv := p.Info.Types[ret.Results[1]].Value
	if cv == nil || cv.Kind() != constant.Bool || !constant.BoolVal(cv) {
		return nil
	}
	store, _ := block.List[at+2].(*ast.AssignStmt)
	if store == nil || store.Tok != token.ASSIGN || len(store.Lhs) != 1 || len(store.Rhs) != 1 ||
		nativeInputUse(p, store.Rhs[0]) != file {
		return nil
	}
	field := nativeInputReaderField(p, store.Lhs[0], owner)
	if field == nil {
		return nil
	}
	for id, used := range p.Info.Uses {
		if used == file && id != nativeInputIdent(store.Rhs[0]) ||
			used == err && id != nativeInputIdent(cmp.X) && id != nativeInputIdent(ret.Results[0]) {
			return nil
		}
	}
	return &nativeInputFileOpenSite{call: call, path: path, guard: guard, store: store, owner: owner,
		field: field, file: file, err: err, stockImport: binding}
}

// This shape alone does not prove file identity. An activated holder must
// already cover nil, the exact inherited stdin lease and real opened files.
func planNativeInputFileClose(p *Package, fn *ast.FuncDecl, guard *ast.IfStmt) *nativeInputFileCloseSite {
	_, owner := nativeInputOwner(p, fn)
	if owner == nil || guard == nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	a, _ := guard.Init.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil
	}
	closer, okVar := nativeInputDef(p, a.Lhs[0]), nativeInputDef(p, a.Lhs[1])
	as, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	if closer == nil || okVar == nil || as == nil || as.Type == nil {
		return nil
	}
	if nativeInputCanonical(p.Info.TypeOf(as.Type), "io", "Closer") == nil ||
		!types.Identical(closer.Type(), p.Info.TypeOf(as.Type)) {
		return nil
	}
	arm, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if arm == nil || arm.Op != token.LAND || nativeInputUse(p, arm.X) != okVar {
		return nil
	}
	notSame, _ := ast.Unparen(arm.Y).(*ast.BinaryExpr)
	if notSame == nil || notSame.Op != token.NEQ {
		return nil
	}
	file := nativeInputReaderField(p, as.X, owner)
	stdin := nativeInputReaderField(p, notSame.Y, owner)
	if file == nil || stdin == nil || file == stdin || nativeInputReaderField(p, notSame.X, owner) != file {
		return nil
	}
	effect, _ := guard.Body.List[0].(*ast.ExprStmt)
	if effect == nil {
		return nil
	}
	call, _ := ast.Unparen(effect.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	x, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if x == nil || nativeInputUse(p, x.X) != closer {
		return nil
	}
	m := p.Info.Selections[x]
	iface, _ := closer.Type().Underlying().(*types.Interface)
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || iface == nil ||
		iface.NumMethods() != 1 || m.Obj() != iface.Method(0) || m.Obj().Name() != "Close" ||
		!nativeInputOwnNode(fn.Body, guard) {
		return nil
	}
	for use, v := range p.Info.Uses {
		if v == closer && use != nativeInputIdent(x.X) || v == okVar && use != nativeInputIdent(arm.X) {
			return nil
		}
	}
	return &nativeInputFileCloseSite{statement: guard, assertion: as, call: call, owner: owner,
		file: file, stdin: stdin}
}

// Census one physical stock os import in an original Go file. The type
// views only attest syntax and identity; the separate Reader holder must
// prove every use of those values before this is any import authority.
func proposeNativeInputFileBinding(p *Package, f *ast.File, spec *ast.ImportSpec) *nativeInputFileBinding {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || spec == nil {
		return nil
	}
	physical := false
	for _, candidate := range p.Files {
		if candidate == f {
			for _, imported := range f.Imports {
				physical = physical || imported == spec
			}
		}
	}
	if !physical {
		return nil
	}
	binding := testImportObject(p, spec)
	if binding == nil || binding.Pkg() != p.Type || binding.Name() == "." || binding.Name() == "_" ||
		binding.Imported() == nil || binding.Imported().Path() != "os" {
		return nil
	}
	out := &nativeInputFileBinding{spec: spec, binding: binding,
		fileTypeViews: map[*ast.StarExpr]bool{}, closes: map[*ast.IfStmt]*nativeInputFileCloseSite{}}
	for _, decl := range f.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		if _, owner := nativeInputOwner(p, fn); owner == nil {
			continue
		}
		ambiguous := false
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if _, nested := node.(*ast.FuncLit); nested || ambiguous {
				return false
			}
			if block, ok := node.(*ast.BlockStmt); ok {
				for at := range block.List {
					site := planNativeInputFileOpen(p, fn, block, at, binding)
					if site == nil {
						continue
					}
					if out.open != nil {
						ambiguous = true
						return false
					}
					out.open = site
				}
			}
			return true
		})
		if ambiguous {
			return nil
		}
	}
	if out.open == nil {
		return nil
	}
	for _, decl := range f.Decls {
		fn, _ := decl.(*ast.FuncDecl)
		if _, owner := nativeInputOwner(p, fn); owner == nil ||
			!types.Identical(owner.Type(), out.open.owner.Type()) {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if _, nested := node.(*ast.FuncLit); nested {
				return false
			}
			if branch, ok := node.(*ast.IfStmt); ok {
				if close := planNativeInputFileClose(p, fn, branch); close != nil && close.file == out.open.field {
					out.closes[branch] = close
				}
			}
			return true
		})
	}
	if len(out.closes) == 0 {
		return nil
	}
	parents := parentNodes(f)
	seenOpen := false
	provider := binding.Imported()
	for ident, obj := range p.Info.Uses {
		if obj != binding {
			continue
		}
		sel, _ := parents[ident].(*ast.SelectorExpr)
		if sel == nil || sel.X != ident {
			return nil
		}
		used := p.Info.Uses[sel.Sel]
		switch used {
		case provider.Scope().Lookup("Open"):
			if seenOpen || ast.Unparen(out.open.call.Fun) != sel {
				return nil
			}
			seenOpen = true
		case provider.Scope().Lookup("File"):
			host := fixtureOuter(sel, parents)
			ptr, _ := parents[host].(*ast.StarExpr)
			if ptr == nil || ptr.X != host || !p.Info.Types[sel].IsType() || !p.Info.Types[ptr].IsType() {
				return nil
			}
			out.fileTypeViews[ptr] = true
		default:
			return nil
		}
	}
	if !seenOpen {
		return nil
	}
	return out
}
